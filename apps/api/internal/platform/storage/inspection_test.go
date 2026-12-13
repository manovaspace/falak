package storage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func inspectionStore(t *testing.T, handler http.HandlerFunc) (*S3Store, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	store, err := NewS3Store(context.Background(), S3Config{
		Endpoint: server.URL, Region: "us-east-1", Bucket: "private-test",
		AccessKeyID: "test-access", SecretAccessKey: "test-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	store.client = s3.New(store.client.Options(), func(options *s3.Options) {
		options.RetryMaxAttempts = 1
	})
	return store, server
}

func TestS3HeadMetadata(t *testing.T) {
	digest := sha256.Sum256([]byte("payload"))
	modified := time.Date(2026, 12, 12, 10, 20, 30, 0, time.UTC)
	key := "objects/org/a +?%/عکس.png"
	for _, test := range []struct {
		name, checksum, checksumType, wantSHA string
	}{
		{"full object", base64.StdEncoding.EncodeToString(digest[:]), "FULL_OBJECT", hex.EncodeToString(digest[:])},
		{"composite", base64.StdEncoding.EncodeToString(digest[:]), "COMPOSITE", ""},
		{"unspecified type", base64.StdEncoding.EncodeToString(digest[:]), "", ""},
		{"malformed digest", "not base64", "FULL_OBJECT", ""},
		{"short digest", base64.StdEncoding.EncodeToString([]byte("short")), "FULL_OBJECT", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodHead || r.URL.Path != "/private-test/"+key || r.URL.RawQuery != "" {
					t.Errorf("request = %s %s", r.Method, r.URL)
				}
				if r.Header.Get("X-Amz-Checksum-Mode") != "ENABLED" {
					t.Error("checksum mode is not enabled")
				}
				w.Header().Set("Content-Length", "7")
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Last-Modified", modified.Format(http.TimeFormat))
				w.Header().Set("X-Amz-Checksum-Sha256", test.checksum)
				w.Header().Set("X-Amz-Checksum-Type", test.checksumType)
			})
			got, err := store.Head(context.Background(), key)
			if err != nil {
				t.Fatal(err)
			}
			if got.Key != key || got.SizeBytes != 7 || got.MediaType != "image/png" || got.SHA256 != test.wantSHA || !got.LastModified.Equal(modified) {
				t.Fatalf("Head() = %+v", got)
			}
		})
	}
}

func TestS3HeadErrors(t *testing.T) {
	for _, test := range []struct {
		name    string
		status  int
		code    string
		missing bool
	}{
		{"absent object", 404, "", true},
		{"absent key", 404, "NoSuchKey", true},
		{"absent bucket", 404, "NoSuchBucket", false},
		{"forbidden", 403, "AccessDenied", false},
		{"provider failure", 503, "ServiceUnavailable", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/private-test" && test.name != "absent bucket" {
					w.WriteHeader(http.StatusOK)
					return
				}
				if test.code != "" {
					w.Header().Set("X-Amz-Error-Code", test.code)
				}
				w.WriteHeader(test.status)
			})
			_, err := store.Head(context.Background(), "object")
			if err == nil || errors.Is(err, ErrNotFound) != test.missing {
				t.Fatalf("Head() error = %v, want missing %t", err, test.missing)
			}
		})
	}
}

func TestS3HeadMissingObjectRequiresReachableBucket(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/private-test" {
					w.WriteHeader(status)
					return
				}
				w.WriteHeader(http.StatusNotFound)
			})
			if _, err := store.Head(context.Background(), "missing"); err == nil || errors.Is(err, ErrNotFound) {
				t.Fatalf("Head() with inaccessible bucket = %v", err)
			}
		})
	}
}

func TestS3InspectionTransportAndCancellationErrors(t *testing.T) {
	store, server := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("cancelled request reached the server")
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Head(ctx, "key"); !errors.Is(err, context.Canceled) || errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled Head() = %v", err)
	}
	if _, err := store.List(ctx, "", "", 1); !errors.Is(err, context.Canceled) || errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled List() = %v", err)
	}
	server.Close()
	if _, err := store.Head(context.Background(), "key"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("transport Head() = %v", err)
	}
	if _, err := store.List(context.Background(), "", "", 1); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("transport List() = %v", err)
	}
}

func TestS3ListPagination(t *testing.T) {
	prefix := "objects/a +?%/عکس/"
	token := "opaque+/=?&% token"
	keys := []string{prefix + "first+ file.png", prefix + "second%20.pdf"}
	modified := time.Date(2026, 12, 12, 10, 20, 30, 0, time.UTC)
	requests := 0
	store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != "/private-test" || query.Get("list-type") != "2" || query.Get("prefix") != prefix || query.Get("max-keys") != "1" || query.Get("encoding-type") != "url" {
			t.Errorf("list request = %s %s", r.Method, r.URL)
		}
		requests++
		w.Header().Set("Content-Type", "application/xml")
		switch query.Get("continuation-token") {
		case "":
			if query.Has("continuation-token") {
				t.Error("first page includes an empty continuation token")
			}
			_, _ = fmt.Fprintf(w, `<ListBucketResult><EncodingType>url</EncodingType><IsTruncated>true</IsTruncated><NextContinuationToken>opaque+/=?&amp;%% token</NextContinuationToken><Contents><Key>%s</Key><Size>12</Size><LastModified>%s</LastModified></Contents></ListBucketResult>`, url.PathEscape(keys[0]), modified.Format(time.RFC3339))
		case token:
			_, _ = fmt.Fprintf(w, `<ListBucketResult><EncodingType>url</EncodingType><IsTruncated>false</IsTruncated><Contents><Key>%s</Key><Size>0</Size></Contents></ListBucketResult>`, url.PathEscape(keys[1]))
		default:
			t.Errorf("unexpected token %q", query.Get("continuation-token"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	first, err := store.List(context.Background(), prefix, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if first.NextCursor != token || len(first.Objects) != 1 || first.Objects[0].Key != keys[0] || first.Objects[0].SizeBytes != 12 || !first.Objects[0].LastModified.Equal(modified) || first.Objects[0].SHA256 != "" || first.Objects[0].MediaType != "" {
		t.Fatalf("first page = %+v", first)
	}
	second, err := store.List(context.Background(), prefix, first.NextCursor, 1)
	if err != nil {
		t.Fatal(err)
	}
	if second.NextCursor != "" || len(second.Objects) != 1 || second.Objects[0].Key != keys[1] || second.Objects[0].SizeBytes != 0 || requests != 2 {
		t.Fatalf("second page = %+v, requests = %d", second, requests)
	}
}

func TestS3ListRejectsInvalidLimits(t *testing.T) {
	store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid limit reached the provider")
	})
	for _, limit := range []int32{-1, 0, 1001} {
		if _, err := store.List(context.Background(), "", "", limit); err == nil {
			t.Errorf("List(limit=%d) accepted", limit)
		}
	}
}

func TestS3ListProviderFailures(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
	}{
		{"missing bucket", 404, `<Error><Code>NoSuchBucket</Code></Error>`},
		{"forbidden", 403, `<Error><Code>AccessDenied</Code></Error>`},
		{"unavailable", 503, `<Error><Code>ServiceUnavailable</Code></Error>`},
		{"invalid XML", 200, `<ListBucketResult><broken`},
		{"missing token", 200, `<ListBucketResult><IsTruncated>true</IsTruncated></ListBucketResult>`},
		{"repeated token", 200, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>prior</NextContinuationToken></ListBucketResult>`},
		{"invalid encoding", 200, `<ListBucketResult><EncodingType>url</EncodingType><Contents><Key>bad%zz</Key><Size>1</Size></Contents></ListBucketResult>`},
		{"negative size", 200, `<ListBucketResult><Contents><Key>key</Key><Size>-1</Size></Contents></ListBucketResult>`},
		{"missing size", 200, `<ListBucketResult><Contents><Key>key</Key></Contents></ListBucketResult>`},
		{"missing key", 200, `<ListBucketResult><Contents><Size>1</Size></Contents></ListBucketResult>`},
		{"excess objects", 200, `<ListBucketResult><Contents><Key>a</Key><Size>1</Size></Contents><Contents><Key>b</Key><Size>1</Size></Contents></ListBucketResult>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(test.status)
				_, _ = fmt.Fprint(w, test.body)
			})
			_, err := store.List(context.Background(), "", "prior", 1)
			if err == nil || errors.Is(err, ErrNotFound) {
				t.Fatalf("List() error = %v", err)
			}
		})
	}
}

func TestS3ListEmptyAndUnencodedKeys(t *testing.T) {
	for _, body := range []string{
		`<ListBucketResult><IsTruncated>false</IsTruncated></ListBucketResult>`,
		`<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>literal%20+key</Key><Size>5</Size></Contents></ListBucketResult>`,
	} {
		store, _ := inspectionStore(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = fmt.Fprint(w, body)
		})
		page, err := store.List(context.Background(), "", "", 1000)
		if err != nil || page.Objects == nil || page.NextCursor != "" {
			t.Fatalf("List() = %+v, %v", page, err)
		}
		if strings.Contains(body, "<Contents>") && (len(page.Objects) != 1 || page.Objects[0].Key != "literal%20+key") {
			t.Fatalf("unencoded page = %+v", page)
		}
	}
}
