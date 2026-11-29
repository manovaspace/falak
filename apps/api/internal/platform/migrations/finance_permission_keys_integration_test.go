package migrations

import (
	"context"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	"github.com/pressly/goose/v3"
)

func TestFinancePermissionKeysMigrationRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 56); err != nil {
		t.Fatalf("migrate to 00056: %v", err)
	}

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.roles (org_id, key, name, system) VALUES ($1, 'legacy-bookkeeper', 'Legacy', false)`, testutil.OrgID); err != nil {
		t.Fatalf("insert role: %v", err)
	}
	legacy := []string{
		"expenses" + ".read",
		"expenses" + ".write",
		"expenses" + ".export",
		"expenses" + ".payments.record",
		"expenses" + ".categories.manage",
		"expenses" + ".history.read",
		"expenses" + ".history.restore",
		"finance.entries.read", // duplicate to verify conflict-safe cleanup
	}
	for _, perm := range legacy {
		if _, err := db.ExecContext(ctx, `INSERT INTO identity.role_permissions (org_id, role_key, permission) VALUES ($1, 'legacy-bookkeeper', $2)`, testutil.OrgID, perm); err != nil {
			t.Fatalf("insert role permission %s: %v", perm, err)
		}
	}

	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("migrate up to 00057: %v", err)
	}

	var legacyCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.role_permissions WHERE permission LIKE 'expenses.%'`).Scan(&legacyCount); err != nil {
		t.Fatalf("count legacy permissions: %v", err)
	}
	if legacyCount != 0 {
		t.Fatalf("legacy count after 00057 = %d, want 0", legacyCount)
	}

	var canonicalCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.role_permissions WHERE org_id = $1 AND role_key = 'legacy-bookkeeper' AND permission LIKE 'finance.%'`, testutil.OrgID).Scan(&canonicalCount); err != nil {
		t.Fatalf("count canonical permissions: %v", err)
	}
	if canonicalCount != 7 {
		t.Fatalf("canonical count = %d, want 7", canonicalCount)
	}

	if err := goose.DownTo(db, ".", 56); err != nil {
		t.Fatalf("migrate down to 00056: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity.role_permissions WHERE org_id = $1 AND role_key = 'legacy-bookkeeper' AND permission LIKE 'expenses.%'`, testutil.OrgID).Scan(&legacyCount); err != nil {
		t.Fatalf("count restored legacy permissions: %v", err)
	}
	if legacyCount != 7 {
		t.Fatalf("legacy count after down = %d, want 7", legacyCount)
	}
}
