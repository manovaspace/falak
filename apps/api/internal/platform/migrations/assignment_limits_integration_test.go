package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

func TestMigration00071AssignmentLimitsAndDown(t *testing.T) {
	db := testutil.OpenPostgres(t)
	configureGoose(t)
	if err := goose.UpTo(db, ".", 70); err != nil {
		t.Fatalf("migrate up to 70: %v", err)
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
		VALUES ($1, 'cashier', 'Cashier', true), ($1, 'staff', 'Staff', true)
		ON CONFLICT (org_id, key) DO NOTHING`, testutil.OrgID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.role_assignments (org_id, subject, role_key)
		VALUES ($1, 'cashier-pre71', 'cashier'), ($1, 'staff-pre71', 'staff')
		ON CONFLICT DO NOTHING`, testutil.OrgID); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 71); err != nil {
		t.Fatalf("UpTo(71): %v", err)
	}
	version, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version < 71 {
		t.Fatalf("latestVersion() = %d, want >= 71", version)
	}

	checkTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, testutil.OrgID.String()); err != nil {
		_ = checkTx.Rollback()
		t.Fatal(err)
	}
	var cashierMax, staffMax sql.NullString
	if err := checkTx.QueryRowContext(ctx, `SELECT max_amount_minor_units FROM identity.role_assignments WHERE org_id=$1 AND subject='cashier-pre71'`, testutil.OrgID).Scan(&cashierMax); err != nil {
		_ = checkTx.Rollback()
		t.Fatalf("read cashier limit: %v", err)
	}
	if !cashierMax.Valid || cashierMax.String != "100000000" {
		_ = checkTx.Rollback()
		t.Fatalf("backfilled cashier max_amount_minor_units = %+v, want 100000000", cashierMax)
	}
	if err := checkTx.QueryRowContext(ctx, `SELECT max_amount_minor_units FROM identity.role_assignments WHERE org_id=$1 AND subject='staff-pre71'`, testutil.OrgID).Scan(&staffMax); err != nil {
		_ = checkTx.Rollback()
		t.Fatalf("read staff limit: %v", err)
	}
	if staffMax.Valid {
		_ = checkTx.Rollback()
		t.Fatalf("staff max_amount_minor_units = %q, want NULL", staffMax.String)
	}
	// Negative amount limit check constraint must reject negative values.
	if _, err := checkTx.ExecContext(ctx, `INSERT INTO identity.role_assignments (org_id, subject, role_key, max_amount_minor_units) VALUES ($1, 'neg', 'staff', -1)`, testutil.OrgID); err == nil {
		_ = checkTx.Rollback()
		t.Fatal("negative max_amount_minor_units allowed by CHECK constraint")
	}
	_ = checkTx.Rollback()

	// Down must cleanly remove columns and index.
	if err := goose.DownTo(db, ".", 70); err != nil {
		t.Fatalf("DownTo(70): %v", err)
	}
	var colCount int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'identity'
		  AND ((table_name = 'role_assignments' AND column_name IN ('expires_at', 'max_amount_minor_units', 'expired_audited_at'))
		    OR (table_name = 'invite_roles' AND column_name IN ('expires_at', 'max_amount_minor_units')))`,
	).Scan(&colCount); err != nil {
		t.Fatal(err)
	}
	if colCount != 0 {
		t.Fatalf("remaining columns after DownTo(70) = %d, want 0", colCount)
	}

	// Re-apply Up so test DB finishes clean.
	if err := Up(db); err != nil {
		t.Fatalf("re-Up(): %v", err)
	}
	_ = uuid.Nil
}
