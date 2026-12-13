package metering_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func storageTransaction(t *testing.T, db *sql.DB, ctx context.Context, apply func(*sql.Tx) error) {
	t.Helper()
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := apply(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func storageTotal(t *testing.T, store *metering.PostgresStore, ctx context.Context, org uuid.UUID, want int64) {
	t.Helper()
	projection, err := store.GetProjection(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	if projection.StorageBytes != want {
		t.Fatalf("storage bytes = %d, want %d", projection.StorageBytes, want)
	}
}

func TestStorageEventStableIdentity(t *testing.T) {
	db, store := setupDB(t)
	org := uuid.New()
	ctx := tenancy.WithOrg(context.Background(), org)
	for range 2 {
		storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
			return metering.RecordStorageEventTx(ctx, tx, org, "object-1", "object-1:retained", 64)
		})
	}
	storageTotal(t, store, ctx, org, 64)
	var events, outbox int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM metering.processed_events WHERE org_id=$1 AND meter=$2`, org, metering.MeterStorageBytes).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.outbox_events WHERE envelope->>'id'=$1`, uuid.NewSHA1(org, []byte("storage:event:object-1:retained")).String()).Scan(&outbox); err != nil {
		t.Fatal(err)
	}
	if events != 1 || outbox != 1 {
		t.Fatalf("event rows = %d, outbox rows = %d, want 1 each", events, outbox)
	}

	// Different tenants may use the same operation identity without a collision.
	other := uuid.New()
	otherCtx := tenancy.WithOrg(context.Background(), other)
	storageTransaction(t, db, otherCtx, func(tx *sql.Tx) error {
		return metering.RecordStorageEventTx(otherCtx, tx, other, "object-1", "object-1:retained", 32)
	})
	storageTotal(t, store, otherCtx, other, 32)
	storageTotal(t, store, ctx, org, 64)
}

func TestStorageBaselineReconcilesAndReplays(t *testing.T) {
	db, store := setupDB(t)
	org := uuid.New()
	ctx := tenancy.WithOrg(context.Background(), org)
	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.RecordStorageEventTx(ctx, tx, org, "old-object", "old-object:retained", 30)
	})
	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.SetStorageBaselineTx(ctx, tx, org, "import-v1", 100)
	})
	storageTotal(t, store, ctx, org, 100)

	var envelope struct {
		Payload struct {
			Baseline bool  `json:"baseline"`
			Total    int64 `json:"total_bytes"`
			Delta    int64 `json:"delta"`
		} `json:"payload"`
	}
	var raw []byte
	if err := db.QueryRowContext(ctx, `SELECT envelope FROM public.outbox_events WHERE envelope->>'id'=$1`, uuid.NewSHA1(org, []byte("storage:baseline:import-v1")).String()).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.Payload.Baseline || envelope.Payload.Total != 100 || envelope.Payload.Delta != 70 {
		t.Fatalf("baseline payload = %+v", envelope.Payload)
	}

	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.RecordStorageEventTx(ctx, tx, org, "new-object", "new-object:retained", 25)
	})
	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.SetStorageBaselineTx(ctx, tx, org, "import-v1", 100)
	})
	storageTotal(t, store, ctx, org, 125)

	// A different baseline can reduce an existing projection.
	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.SetStorageBaselineTx(ctx, tx, org, "import-v2", 20)
	})
	storageTotal(t, store, ctx, org, 20)
}

func TestStorageBaselineInitialZeroAndRollback(t *testing.T) {
	db, store := setupDB(t)
	org := uuid.New()
	ctx := tenancy.WithOrg(context.Background(), org)
	storageTransaction(t, db, ctx, func(tx *sql.Tx) error {
		return metering.SetStorageBaselineTx(ctx, tx, org, "empty-v1", 0)
	})
	storageTotal(t, store, ctx, org, 0)

	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := metering.RecordStorageEventTx(ctx, tx, org, "object-1", "object-1:retained", 48); err != nil {
		t.Fatal(err)
	}
	if err := metering.SetStorageBaselineTx(ctx, tx, org, "rolled-back", 90); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	storageTotal(t, store, ctx, org, 0)
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM metering.processed_events WHERE org_id=$1`, org).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("processed events after rollback = %d, want initial baseline only", count)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.outbox_events WHERE envelope->'payload'->>'org_id'=$1`, org.String()).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("outbox rows after rollback = %d, want initial baseline only", count)
	}
}

func TestStorageHelpersRejectInvalidTenantAndIdentity(t *testing.T) {
	org := uuid.New()
	ctx := tenancy.WithOrg(context.Background(), org)
	// Validation must reject these requests before the transaction is accessed.
	dummyTx := new(sql.Tx)
	for _, otherCtx := range []context.Context{context.Background(), tenancy.WithOrg(context.Background(), uuid.New())} {
		if err := metering.RecordStorageEventTx(otherCtx, dummyTx, org, "object", "retained", 1); !errors.Is(err, metering.ErrInvalidOrg) {
			t.Fatalf("event tenant mismatch error = %v", err)
		}
		if err := metering.SetStorageBaselineTx(otherCtx, dummyTx, org, "baseline", 1); !errors.Is(err, metering.ErrInvalidOrg) {
			t.Fatalf("baseline tenant mismatch error = %v", err)
		}
	}
	for _, id := range []string{"", " ", "id\nvalue", " padded", strings.Repeat("x", 513)} {
		if err := metering.RecordStorageEventTx(ctx, dummyTx, org, "object", id, 1); !errors.Is(err, metering.ErrInvalidStorageEvent) {
			t.Fatalf("event ID %q error = %v", id, err)
		}
		if err := metering.RecordStorageEventTx(ctx, dummyTx, org, id, "retained", 1); !errors.Is(err, metering.ErrInvalidStorageEvent) {
			t.Fatalf("resource ID %q error = %v", id, err)
		}
		if err := metering.SetStorageBaselineTx(ctx, dummyTx, org, id, 1); !errors.Is(err, metering.ErrInvalidStorageEvent) {
			t.Fatalf("baseline ID %q error = %v", id, err)
		}
	}
	if err := metering.SetStorageBaselineTx(ctx, dummyTx, org, "baseline", -1); !errors.Is(err, metering.ErrInvalidStorageEvent) {
		t.Fatalf("negative baseline error = %v", err)
	}
	if err := metering.RecordStorageEventTx(ctx, nil, org, "object", "retained", 1); !errors.Is(err, metering.ErrInvalidStorageEvent) {
		t.Fatalf("nil transaction error = %v", err)
	}
}
