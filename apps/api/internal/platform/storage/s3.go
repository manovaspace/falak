package storage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// S3Config contains the credentials and bucket endpoint for one environment.
type S3Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
}

// S3Store is an S3-compatible private object store (including Cloudflare R2).
type S3Store struct {
	client *s3.Client
	bucket string
}

// NewS3Store constructs a path-style client suitable for S3-compatible
// services. The caller is responsible for supplying a bucket-scoped key.
func NewS3Store(ctx context.Context, cfg S3Config) (*S3Store, error) {
	region := cfg.Region
	if region == "" {
		region = "auto"
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load S3 configuration: %w", err)
	}
	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(cfg.Endpoint)
		options.UsePathStyle = true
	})
	return &S3Store{client: client, bucket: cfg.Bucket}, nil
}

// Put uploads an object without making it publicly readable.
func (s *S3Store) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	input := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key), Body: body,
		ContentLength: aws.Int64(size), ContentType: aws.String(contentType),
	}
	// A retry can leave an earlier PUT active after this call returns success.
	// The lifecycle must quarantine an uncertain write instead of repeating it.
	if _, err := s.client.PutObject(ctx, input, func(options *s3.Options) {
		options.RetryMaxAttempts = 1
	}); err != nil {
		return fmt.Errorf("put object: %w", err)
	}
	return nil
}

// Get opens a private object for the authenticated API to stream to its caller.
func (s *S3Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		var missing *types.NoSuchKey
		if errors.As(err, &missing) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get object: %w", err)
	}
	return output.Body, nil
}

// Delete removes an object, for example when its metadata insert fails.
func (s *S3Store) Delete(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("delete object: %w", err)
	}
	return nil
}

var (
	_ Inspector = (*S3Store)(nil)
	_ Lister    = (*S3Store)(nil)
	_ Presigner = (*S3Store)(nil)
)

// Head reads an object's metadata without downloading its payload.
func (s *S3Store) Head(ctx context.Context, key string) (ObjectInfo, error) {
	output, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(key),
		ChecksumMode: types.ChecksumModeEnabled,
	})
	if err != nil {
		var missing *types.NotFound
		var missingKey *types.NoSuchKey
		var apiError smithy.APIError
		if errors.As(err, &missing) || errors.As(err, &missingKey) ||
			errors.As(err, &apiError) && (apiError.ErrorCode() == "NotFound" || apiError.ErrorCode() == "NoSuchKey") {
			// HEAD can return the same generic 404 for a missing bucket and key.
			// Report object absence only after checking that the bucket is reachable.
			if bucketErr := s.Ping(ctx); bucketErr != nil {
				return ObjectInfo{}, fmt.Errorf("head object: %w", bucketErr)
			}
			return ObjectInfo{}, ErrNotFound
		}
		return ObjectInfo{}, fmt.Errorf("head object: %w", err)
	}
	if output.ContentLength == nil || *output.ContentLength < 0 {
		return ObjectInfo{}, errors.New("head object: provider returned an invalid content length")
	}
	info := ObjectInfo{
		Key: key, SizeBytes: *output.ContentLength, MediaType: aws.ToString(output.ContentType),
		LastModified: aws.ToTime(output.LastModified),
	}
	// A composite checksum describes multipart aggregation, not the payload.
	// Without an explicit full-object marker, the checksum remains unknown.
	if output.ChecksumType == types.ChecksumTypeFullObject {
		digest, decodeErr := base64.StdEncoding.DecodeString(aws.ToString(output.ChecksumSHA256))
		if decodeErr == nil && len(digest) == sha256.Size {
			info.SHA256 = hex.EncodeToString(digest)
		}
	}
	return info, nil
}

// List reads one object page. A missing bucket remains a provider error.
func (s *S3Store) List(ctx context.Context, prefix, cursor string, limit int32) (ObjectPage, error) {
	if limit < 1 || limit > 1000 {
		return ObjectPage{}, errors.New("list objects: limit must be between 1 and 1000")
	}
	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket), Prefix: aws.String(prefix), MaxKeys: aws.Int32(limit),
		EncodingType: types.EncodingTypeUrl,
	}
	if cursor != "" {
		input.ContinuationToken = aws.String(cursor)
	}
	output, err := s.client.ListObjectsV2(ctx, input)
	if err != nil {
		return ObjectPage{}, fmt.Errorf("list objects: %w", err)
	}
	if len(output.Contents) > int(limit) {
		return ObjectPage{}, errors.New("list objects: provider exceeded the page limit")
	}
	page := ObjectPage{Objects: make([]ObjectInfo, 0, len(output.Contents))}
	for _, object := range output.Contents {
		if object.Key == nil || object.Size == nil || *object.Size < 0 {
			return ObjectPage{}, errors.New("list objects: provider returned invalid object metadata")
		}
		key := *object.Key
		if output.EncodingType == types.EncodingTypeUrl {
			key, err = url.PathUnescape(key)
			if err != nil {
				return ObjectPage{}, fmt.Errorf("list objects: decode object key: %w", err)
			}
		}
		page.Objects = append(page.Objects, ObjectInfo{
			Key: key, SizeBytes: *object.Size, LastModified: aws.ToTime(object.LastModified),
		})
	}
	if aws.ToBool(output.IsTruncated) {
		page.NextCursor = aws.ToString(output.NextContinuationToken)
		if page.NextCursor == "" || page.NextCursor == cursor {
			return ObjectPage{}, errors.New("list objects: provider returned an invalid continuation token")
		}
	}
	return page, nil
}

// Ping verifies that this environment's bucket is reachable.
func (s *S3Store) Ping(ctx context.Context) error {
	if _, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)}); err != nil {
		return fmt.Errorf("check S3 bucket: %w", err)
	}
	return nil
}

// PresignPut issues a short-lived pre-signed PUT URL scoped to key, contentType, and sizeBytes.
func (s *S3Store) PresignPut(ctx context.Context, key, contentType string, sizeBytes int64, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	presigner := s3.NewPresignClient(s.client)
	out, err := presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(sizeBytes),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("presign put object: %w", err)
	}
	return out.URL, nil
}
