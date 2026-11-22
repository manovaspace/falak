package migrations

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestInviteRolesMigrationRoundTrip proves migration 00052 adds the invitation
// role table with forced row-level security, and that its down step removes the
// table again and a second up step restores it.
func TestInviteRolesMigrationRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 51); err != nil {
		t.Fatalf("migrate to 51: %v", err)
	}
	if tableExists(t, ctx, db) {
		t.Fatal("identity.invite_roles exists before migration 52")
	}

	if err := goose.UpTo(db, ".", 52); err != nil {
		t.Fatalf("migrate to 52: %v", err)
	}
	var forced, enabled bool
	if err := db.QueryRowContext(ctx, `
		SELECT relrowsecurity, relforcerowsecurity FROM pg_class
		WHERE oid = 'identity.invite_roles'::regclass`).Scan(&enabled, &forced); err != nil {
		t.Fatalf("read row security flags: %v", err)
	}
	if !enabled || !forced {
		t.Fatalf("row security enabled=%v forced=%v; want both true", enabled, forced)
	}

	if err := goose.DownTo(db, ".", 51); err != nil {
		t.Fatalf("down to 51: %v", err)
	}
	if tableExists(t, ctx, db) {
		t.Fatal("identity.invite_roles still exists after the down step")
	}

	if err := goose.UpTo(db, ".", 52); err != nil {
		t.Fatalf("up again to 52: %v", err)
	}
	if !tableExists(t, ctx, db) {
		t.Fatal("identity.invite_roles missing after the second up step")
	}
}

func tableExists(t *testing.T, ctx context.Context, db *sql.DB) bool {
	t.Helper()
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('identity.invite_roles') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatalf("check table: %v", err)
	}
	return exists
}
