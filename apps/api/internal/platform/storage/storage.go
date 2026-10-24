// Package storage defines private object storage used by platform modules.
// Domain modules depend on this narrow interface and never construct provider
// URLs or access the filesystem directly.
package storage

import (
	"context"
	"io"
)

// ObjectStore stores private, opaque-key objects outside the database.
type ObjectStore interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
}
