package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestBeginTxSetsLocalOrg(t *testing.T) {
	db := testutil.OpenPostgres(t)
	orgID := uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
	ctx := tenancy.WithOrg(context.Background(), orgID)

	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	var current string
	if err := tx.QueryRowContext(ctx, `SELECT current_setting('app.org_id', true)`).Scan(&current); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if current != orgID.String() {
		_ = tx.Rollback()
		t.Fatalf("app.org_id = %q, want %q", current, orgID)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// TestPoolQueriesCarryOrganization proves a read outside an explicit
// transaction still sees the request organization. Row-level security uses the
// same setting, so a store read that forgets to open a transaction is still
// scoped instead of leaking every tenant.
func TestPoolQueriesCarryOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	orgID := uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
	ctx := tenancy.WithOrg(context.Background(), orgID)

	var current string
	if err := db.QueryRowContext(ctx, `SELECT current_setting('app.org_id', true)`).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != orgID.String() {
		t.Fatalf("pool app.org_id = %q, want %q", current, orgID)
	}

	if err := db.QueryRowContext(context.Background(), `SELECT COALESCE(current_setting('app.org_id', true), '')`).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != "" {
		t.Fatalf("pool app.org_id without an organization = %q, want empty", current)
	}
}

func TestBeginTxRequiresOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if _, err := database.BeginTx(context.Background(), db, nil); !errors.Is(err, tenancy.ErrOrgRequired) {
		t.Fatalf("error = %v, want ErrOrgRequired", err)
	}
}
