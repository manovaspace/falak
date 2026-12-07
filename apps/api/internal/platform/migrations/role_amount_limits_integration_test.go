package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestMigration00108RoleAmountLimitsAndDown proves the data migration: a cashier
// row holding the old constant inherits, any other stored value stays explicit,
// every organization gets the cashier default, and Down removes the table and
// the columns.
func TestMigration00108RoleAmountLimitsAndDown(t *testing.T) {
	db := testutil.OpenPostgres(t)
	configureGoose(t)
	if err := goose.UpTo(db, ".", 107); err != nil {
		t.Fatalf("migrate up to 107: %v", err)
	}

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, testutil.OrgID.String()); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.roles (org_id, key, name, system)
		VALUES ($1, 'cashier', 'Cashier', true)
		ON CONFLICT (org_id, key) DO NOTHING`, testutil.OrgID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.role_assignments (org_id, subject, role_key, max_amount_minor_units)
		VALUES ($1, 'inherit-108', 'cashier', 100000000),
		       ($1, 'explicit-108', 'cashier', 5000),
		       ($1, 'nolimit-108', 'cashier', NULL)
		ON CONFLICT DO NOTHING`, testutil.OrgID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 108); err != nil {
		t.Fatalf("migrate up to 108: %v", err)
	}

	check := func(label string, fn func(*sql.Tx) error) {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, testutil.OrgID.String()); err != nil {
			t.Fatal(err)
		}
		if err := fn(tx); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	check("sources", func(tx *sql.Tx) error {
		want := map[string]string{
			"inherit-108":  "org_default",
			"explicit-108": "explicit",
			"nolimit-108":  "explicit",
		}
		for subject, source := range want {
			var got string
			if err := tx.QueryRowContext(ctx, `SELECT max_amount_source FROM identity.role_assignments WHERE org_id=$1 AND subject=$2`, testutil.OrgID, subject).Scan(&got); err != nil {
				return err
			}
			if got != source {
				t.Errorf("%s max_amount_source = %q, want %q", subject, got, source)
			}
		}
		return nil
	})
	check("seed", func(tx *sql.Tx) error {
		var value sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT max_amount_minor_units FROM identity.role_amount_limits WHERE org_id=$1 AND role_key='cashier'`, testutil.OrgID).Scan(&value); err != nil {
			return err
		}
		if !value.Valid || value.Int64 != 100000000 {
			t.Errorf("seeded cashier default = %v, want 100000000", value)
		}
		var forced bool
		if err := tx.QueryRowContext(ctx, `SELECT relforcerowsecurity FROM pg_class WHERE oid = 'identity.role_amount_limits'::regclass`).Scan(&forced); err != nil {
			return err
		}
		if !forced {
			t.Error("identity.role_amount_limits is not forced under row-level security")
		}
		return nil
	})

	if err := goose.DownTo(db, ".", 107); err != nil {
		t.Fatalf("migrate down to 107: %v", err)
	}
	var columns int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'identity' AND column_name = 'max_amount_source'
		  AND table_name IN ('role_assignments', 'invite_roles')`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatalf("max_amount_source columns after down = %d, want 0", columns)
	}
	var table sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('identity.role_amount_limits')::text`).Scan(&table); err != nil {
		t.Fatal(err)
	}
	if table.Valid {
		t.Fatalf("identity.role_amount_limits still exists after down: %s", table.String)
	}
	if err := goose.UpTo(db, ".", 108); err != nil {
		t.Fatalf("migrate up to 108 again: %v", err)
	}
}
