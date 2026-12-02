package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

func TestStructureSitesMigrationBackfillAndRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := context.Background()

	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 57); err != nil {
		t.Fatalf("migrate up to 57: %v", err)
	}

	orgID := uuid.New()
	locID := uuid.New()
	seedTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seedTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
		_ = seedTx.Rollback()
		t.Fatal(err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO provisioning.orgs (org_id, source, name, slug)
		VALUES ($1, 'test', 'Existing Org', 'existing-org')`, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO inventory.locations (id, org_id, code, name_fa, name_en, type, path, is_active, is_facility, zone_slug, class_slug)
		VALUES ($1, $2, 'LOC-58', 'انبار قدیم', 'Legacy Loc', 'STORE', text2ltree('loc_58'), TRUE, FALSE, 'inventory_storage', 'perishable')`,
		locID, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed legacy location: %v", err)
	}
	if err := seedTx.Commit(); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 58); err != nil {
		t.Fatalf("migrate up to 58: %v", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
		t.Fatal(err)
	}

	var siteID uuid.UUID
	var siteName, siteType string
	var active bool
	if err := tx.QueryRowContext(ctx, `
		SELECT id, name, type, active FROM structure.sites WHERE org_id = $1`, orgID).Scan(&siteID, &siteName, &siteType, &active); err != nil {
		t.Fatalf("read backfilled site: %v", err)
	}
	if siteName != "مرکز اصلی" || siteType != "branch" || !active {
		t.Fatalf("backfilled site = (%q, %q, %v), want (مرکز اصلی, branch, true)", siteName, siteType, active)
	}

	var locSiteID uuid.UUID
	if err := tx.QueryRowContext(ctx, `
		SELECT site_id FROM inventory.locations WHERE id = $1 AND org_id = $2`, locID, orgID).Scan(&locSiteID); err != nil {
		t.Fatalf("read backfilled location site_id: %v", err)
	}
	if locSiteID != siteID {
		t.Fatalf("location site_id = %s, want %s", locSiteID, siteID)
	}
	_ = tx.Rollback()

	if err := goose.DownTo(db, ".", 57); err != nil {
		t.Fatalf("migrate down to 57: %v", err)
	}
	if err := goose.UpTo(db, ".", 58); err != nil {
		t.Fatalf("re-apply migration 58: %v", err)
	}
}

func TestBusinessDayCutoffMigrationRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := context.Background()

	configureGoose(t)
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO structure.org_settings (org_id) VALUES ($1)`, orgID); err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert default org_settings: %v", err)
	}
	var cutoff string
	if err := tx.QueryRowContext(ctx, `SELECT to_char(business_day_cutoff, 'HH24:MI:SS') FROM structure.org_settings WHERE org_id = $1`, orgID).Scan(&cutoff); err != nil {
		_ = tx.Rollback()
		t.Fatalf("read default org_settings: %v", err)
	}
	if cutoff != "04:00:00" {
		_ = tx.Rollback()
		t.Fatalf("default business_day_cutoff = %q, want 04:00:00", cutoff)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO structure.org_settings (org_id, business_day_cutoff) VALUES ($1, '04:00:30')`, uuid.New()); err == nil {
		_ = tx.Rollback()
		t.Fatal("non-zero seconds accepted by structure.org_settings check constraint")
	}
	_ = tx.Rollback()

	if err := goose.DownTo(db, ".", 68); err != nil {
		t.Fatalf("migrate down to 68: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("re-apply migration 70: %v", err)
	}
}
