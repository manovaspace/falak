package storage

import (
	"context"
	"strings"
	"testing"
)

func TestDisabledStoreReturnsReasonOnAllOperations(t *testing.T) {
	const reason = "object storage not configured in local dev"
	store := NewDisabledStore(reason)

	if err := store.Ping(context.Background()); err == nil || err.Error() != reason {
		t.Fatalf("Ping() err = %v, want %q", err, reason)
	}
	if err := store.Put(context.Background(), "key", strings.NewReader("data"), 4, "text/plain"); err == nil || err.Error() != reason {
		t.Fatalf("Put() err = %v, want %q", err, reason)
	}
	if rc, err := store.Get(context.Background(), "key"); err == nil || err.Error() != reason || rc != nil {
		t.Fatalf("Get() = (%v, %v), want (nil, %q)", rc, err, reason)
	}
	if err := store.Delete(context.Background(), "key"); err == nil || err.Error() != reason {
		t.Fatalf("Delete() err = %v, want %q", err, reason)
	}
}
