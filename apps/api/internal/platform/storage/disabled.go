package storage

import (
	"context"
	"errors"
	"io"
)

// DisabledStore is an ObjectStore used when object storage is not configured
// in local development. Every operation fails with a clear error instead of
// preventing the server from starting.
type DisabledStore struct {
	err error
}

var _ ObjectStore = (*DisabledStore)(nil)

// NewDisabledStore constructs a disabled ObjectStore whose operations all fail
// with reason.
func NewDisabledStore(reason string) *DisabledStore {
	if reason == "" {
		reason = "object storage not configured"
	}
	return &DisabledStore{err: errors.New(reason)}
}

// Put rejects uploads when object storage is disabled.
func (s *DisabledStore) Put(context.Context, string, io.Reader, int64, string) error {
	return s.err
}

// Get rejects downloads when object storage is disabled.
func (s *DisabledStore) Get(context.Context, string) (io.ReadCloser, error) {
	return nil, s.err
}

// Delete rejects deletions when object storage is disabled.
func (s *DisabledStore) Delete(context.Context, string) error {
	return s.err
}

// Ping reports that object storage is disabled.
func (s *DisabledStore) Ping(context.Context) error {
	return s.err
}
