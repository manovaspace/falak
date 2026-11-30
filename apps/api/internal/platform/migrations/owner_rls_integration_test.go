package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestMigrationsAfter57RunAsNonSuperuserOwnerWithoutBypassRLS reproduces the
// production/demo deploy setup where migrations 00058+ run as a database owner
// role that is NOT a superuser and has NO BYPASSRLS, on a database already at
// version 57 with real tenant rows and app.org_id left as ” on the session.
//
// Earlier historical migrations (00028, 00031, 00036, 00038) created
// SECURITY DEFINER ... SET row_security = off functions which PostgreSQL forbids
// for non-BYPASSRLS roles, so 00001..00057 are applied as superuser first and
// ownership of the database and all non-extension objects is transferred to the
// dedicated non-superuser owner role before seeding data and running 00058+.
func TestMigrationsAfter57RunAsNonSuperuserOwnerWithoutBypassRLS(t *testing.T) {
	configureGoose(t)
	db := testutil.OpenPostgresAsOwner(t, map[string]string{
		"falak.default_org_id": testutil.OrgID.String(),
	}, func(adminDB *sql.DB) error {
		return goose.UpTo(adminDB, ".", 57)
	})
	ctx := context.Background()

	var isSuper, bypassRLS bool
	if err := db.QueryRowContext(ctx, `
		SELECT rolsuper, rolbypassrls
		FROM pg_roles
		WHERE rolname = current_user`).Scan(&isSuper, &bypassRLS); err != nil {
		t.Fatalf("inspect current_user role flags: %v", err)
	}
	if isSuper || bypassRLS {
		t.Fatalf("current_user role flags = (rolsuper=%t, rolbypassrls=%t), want (false, false)", isSuper, bypassRLS)
	}

	orgID := uuid.New()
	orgBID := uuid.New()
	loc1ID := uuid.New()
	loc2ID := uuid.New()
	locBID := uuid.New()
	catID := uuid.New()
	expenseID := uuid.New()
	paymentID := uuid.New()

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
		VALUES ($1, 'test', 'Demo Org', 'demo-org')`, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org: %v", err)
	}
	for _, loc := range []struct {
		id   uuid.UUID
		code string
		path string
	}{
		{loc1ID, "LOC-1", "loc_1"},
		{loc2ID, "LOC-2", "loc_2"},
	} {
		if _, err := seedTx.ExecContext(ctx, `
			INSERT INTO inventory.locations (id, org_id, code, name_fa, name_en, type, path, is_active, is_facility, zone_slug, class_slug)
			VALUES ($1, $2, $3, $3, $3, 'STORE', text2ltree($4), TRUE, FALSE, 'inventory_storage', 'perishable')`,
			loc.id, orgID, loc.code, loc.path); err != nil {
			_ = seedTx.Rollback()
			t.Fatalf("seed location %s: %v", loc.code, err)
		}
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO identity.roles (org_id, key, name, system)
		VALUES ($1, 'cashier', 'Cashier', TRUE)`, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed role: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expense_categories (id, org_id, slug, name_fa, name_en, sort_order)
		VALUES
			($1, $2, 'ops', 'عملیات', 'Operations', 1),
			(gen_random_uuid(), $2, 'ingredients', 'مواد اولیه', 'Ingredients', 2),
			(gen_random_uuid(), $2, 'equipment', 'تجهیزات', 'Equipment', 3)`, catID, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed expense category: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (id, org_id, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject)
		VALUES ($1, $2, 'Demo Expense', $3, 'IRR', 'toman', '100', '1000', now(), 'sub-1')`,
		expenseID, orgID, catID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed expense: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expense_payments (id, org_id, expense_id, entered_amount, amount_minor_units, paid_at, method, recorded_by_subject, idempotency_key)
		VALUES ($1, $2, $3, '50', '500', now(), 'cash', 'sub-1', 'idem-58')`,
		paymentID, orgID, expenseID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed expense payment: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgBID.String()); err != nil {
		_ = seedTx.Rollback()
		t.Fatal(err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO inventory.locations (id, org_id, code, name_fa, name_en, type, path, is_active, is_facility, zone_slug, class_slug)
		VALUES ($1, $2, 'LOC-B', 'انبار ب', 'Loc B', 'STORE', text2ltree('loc_b'), TRUE, FALSE, 'inventory_storage', 'perishable')`,
		locBID, orgBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B location: %v", err)
	}
	if err := seedTx.Commit(); err != nil {
		t.Fatal(err)
	}

	// Ensure app.org_id is '' on the pinned session, matching what a prior
	// transaction using SET LOCAL leaves behind.
	var currentOrg sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT current_setting('app.org_id', true)`).Scan(&currentOrg); err != nil {
		t.Fatal(err)
	}
	if !currentOrg.Valid || currentOrg.String != "" {
		t.Fatalf("app.org_id = %+v after commit, want empty string", currentOrg)
	}

	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("migrate 58..latest as non-superuser owner: %v", err)
	}

	// Verify every seeded location received its org's initial site, and that
	// FORCE ROW LEVEL SECURITY remains enabled on all affected tables.
	verifyTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = verifyTx.Rollback() }()
	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
		t.Fatal(err)
	}

	var siteID uuid.UUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT id FROM structure.sites WHERE org_id = $1 AND name = 'مرکز اصلی'`, orgID).Scan(&siteID); err != nil {
		t.Fatalf("read backfilled site: %v", err)
	}

	var visibleSites int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM structure.sites`).Scan(&visibleSites); err != nil {
		t.Fatalf("count visible sites under org A RLS: %v", err)
	}
	if visibleSites != 1 {
		t.Fatalf("visible sites under org A RLS = %d, want 1", visibleSites)
	}

	var matchedLocations int
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM inventory.locations WHERE org_id = $1 AND site_id = $2`,
		orgID, siteID).Scan(&matchedLocations); err != nil {
		t.Fatalf("count backfilled locations: %v", err)
	}
	if matchedLocations != 2 {
		t.Fatalf("locations with backfilled site_id = %d, want 2", matchedLocations)
	}

	var unlinkedLocations int
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM inventory.locations WHERE org_id = $1 AND site_id IS NULL`, orgID).Scan(&unlinkedLocations); err != nil {
		t.Fatalf("count unlinked locations: %v", err)
	}
	if unlinkedLocations != 0 {
		t.Fatalf("locations with NULL site_id = %d, want 0", unlinkedLocations)
	}

	for slug, wantNature := range map[string]string{
		"ops":         "operating",
		"ingredients": "cost_of_sales",
		"equipment":   "assets",
	} {
		var gotNature string
		if err := verifyTx.QueryRowContext(ctx, `
			SELECT nature FROM expenses.expense_categories WHERE org_id = $1 AND slug = $2`,
			orgID, slug).Scan(&gotNature); err != nil {
			t.Fatalf("read backfilled category %s nature: %v", slug, err)
		}
		if gotNature != wantNature {
			t.Fatalf("category %s nature = %q, want %q", slug, gotNature, wantNature)
		}
	}

	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgBID.String()); err != nil {
		t.Fatal(err)
	}
	var siteBID uuid.UUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT id FROM structure.sites WHERE org_id = $1 AND name = 'مرکز اصلی'`, orgBID).Scan(&siteBID); err != nil {
		t.Fatalf("read backfilled site for org B: %v", err)
	}
	var locBSiteID uuid.UUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT site_id FROM inventory.locations WHERE id = $1`, locBID).Scan(&locBSiteID); err != nil {
		t.Fatalf("read org B location site_id: %v", err)
	}
	if locBSiteID != siteBID {
		t.Fatalf("org B location site_id = %s, want %s", locBSiteID, siteBID)
	}

	for _, tbl := range []string{
		"structure.sites",
		"inventory.locations",
		"identity.roles",
		"expenses.expenses",
		"expenses.expense_categories",
		"expenses.expense_payments",
		"expenses.expense_revisions",
		"expenses.expense_audit",
		"expenses.org_field_configs",
	} {
		var rlsEnabled, rlsForced bool
		if err := verifyTx.QueryRowContext(ctx, `
			SELECT relrowsecurity, relforcerowsecurity
			FROM pg_class
			WHERE oid = $1::regclass`, tbl).Scan(&rlsEnabled, &rlsForced); err != nil {
			t.Fatalf("check RLS flags on %s: %v", tbl, err)
		}
		if !rlsEnabled || !rlsForced {
			t.Fatalf("%s RLS flags = (enabled=%t, forced=%t), want (true, true)", tbl, rlsEnabled, rlsForced)
		}
	}
	_ = verifyTx.Rollback()

	// Verify DownTo 57 and re-Up to latest also succeed as the owner role with
	// app.org_id left as ''.
	if err := goose.DownTo(db, ".", 57); err != nil {
		t.Fatalf("migrate down to 57 as owner role: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("re-apply 58..latest as owner role: %v", err)
	}
}
