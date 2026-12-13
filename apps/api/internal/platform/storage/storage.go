// Package storage defines private object storage used by platform modules.
// Domain modules depend on this narrow interface and never construct provider
// URLs or access the filesystem directly.
package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNotFound reports that no object exists under the requested key.
var ErrNotFound = errors.New("object not found")

// ObjectInfo describes an object's stored payload. SHA256 is lowercase hex when
// the provider supplies a full-object digest. An empty digest means unknown.
// List results can omit MediaType and SHA256 when the provider does not return them.
type ObjectInfo struct {
	Key          string
	SizeBytes    int64
	MediaType    string
	SHA256       string
	LastModified time.Time
}

// ObjectPage contains one listing page. NextCursor is empty on the final page.
type ObjectPage struct {
	Objects    []ObjectInfo
	NextCursor string
}

// Inspector reads object metadata without downloading its payload.
// ErrNotFound means the provider reports absence. Access failures remain errors.
type Inspector interface {
	Head(ctx context.Context, key string) (ObjectInfo, error)
}

// Lister enumerates objects under a prefix. Cursor is an opaque provider token.
// Limit must be between 1 and 1000, inclusive.
type Lister interface {
	List(ctx context.Context, prefix, cursor string, limit int32) (ObjectPage, error)
}

// Presigner issues short-lived pre-signed PUT URLs for direct client uploads.
type Presigner interface {
	PresignPut(ctx context.Context, key, contentType string, sizeBytes int64, ttl time.Duration) (string, error)
}

// ObjectStore stores private, opaque-key objects outside the database.
type ObjectStore interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
}
