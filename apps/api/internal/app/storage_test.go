package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type testStorageOrgs []uuid.UUID

func (o testStorageOrgs) ListOrgIDs(context.Context) ([]uuid.UUID, error) { return o, nil }

type testStorageCleaner struct {
	objects   []storageobjects.Object
	recovered []string
	orgs      []uuid.UUID
	deleted   int
	fail      error
	entered   chan struct{}
}

func (c *testStorageCleaner) ListObjects(ctx context.Context, _ uuid.UUID, _ int32) ([]storageobjects.Object, error) {
	c.orgs = append(c.orgs, tenancy.MustOrg(ctx))
	if c.entered != nil {
		close(c.entered)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return c.objects, c.fail
}

func (c *testStorageCleaner) Recover(_ context.Context, ticket storageobjects.Ticket, minimumAge time.Duration) (bool, error) {
	if minimumAge < time.Hour {
		panic("unsafe recovery age")
	}
	c.recovered = append(c.recovered, ticket.State)
	return true, nil
}

func (c *testStorageCleaner) ProcessDeletes(context.Context, int) (int, error) {
	c.deleted++
	return 1, nil
}

func TestStorageCleanupScopesTenantsAndKeepsRetainedEvidence(t *testing.T) {
	orgID := uuid.New()
	cleaner := &testStorageCleaner{}
	for _, state := range []string{"reserved", "uploading", "uploaded", "retained", "quarantined", "pending_delete", "deleted"} {
		cleaner.objects = append(cleaner.objects, storageobjects.Object{Ticket: storageobjects.Ticket{State: state}})
	}
	if err := storageCleanupPass(context.Background(), testStorageOrgs{uuid.Nil, orgID}, cleaner); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cleaner.orgs, []uuid.UUID{orgID}) {
		t.Fatalf("cleanup tenants = %v", cleaner.orgs)
	}
	if !reflect.DeepEqual(cleaner.recovered, []string{"reserved", "uploading", "uploaded"}) {
		t.Fatalf("recovery states = %v", cleaner.recovered)
	}
	if cleaner.deleted != 1 {
		t.Fatalf("deletion batches = %d", cleaner.deleted)
	}
}

func TestStorageCleanupStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cleaner := &testStorageCleaner{entered: make(chan struct{})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		runStorageCleanup(ctx, testStorageOrgs{uuid.New()}, cleaner, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	select {
	case <-cleaner.entered:
	case <-time.After(time.Second):
		t.Fatal("cleanup did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cleanup did not stop")
	}
	if cleaner.deleted != 0 {
		t.Fatal("canceled cleanup started provider deletion")
	}
}

func TestStorageCleanupPreservesInventoryErrors(t *testing.T) {
	failure := errors.New("inventory unavailable")
	cleaner := &testStorageCleaner{fail: failure}
	if err := storageCleanupPass(context.Background(), testStorageOrgs{uuid.New()}, cleaner); !errors.Is(err, failure) {
		t.Fatalf("cleanup error = %v", err)
	}
	if cleaner.deleted != 0 {
		t.Fatal("failed inventory scan started deletion")
	}
}
