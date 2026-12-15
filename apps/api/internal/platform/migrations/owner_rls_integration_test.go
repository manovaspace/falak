package migrations

import (
	"context"
	"database/sql"
	"fmt"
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
	providerID := uuid.New()
	providerBID := uuid.New()
	catBID := uuid.New()
	expenseBID := uuid.New()
	paymentBID := uuid.New()
	account1ID := uuid.New()
	account2ID := uuid.New()
	account3ID := uuid.New()
	expenseID := uuid.New()
	fileExpenseID := uuid.New()
	fileExpenseBID := uuid.New()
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
		INSERT INTO expenses.providers (id, org_id, name, description, phone)
		VALUES ($1, $2, 'Pegah Protein', 'Chicken supplier', '021-88776655')`,
		providerID, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed provider: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.accounts (id, org_id, holder_name, bank_name, account_ref)
		VALUES
			($1, $4, 'رستوران فرایتو', 'سامان', '6105-1'),
			($2, $4, 'رستوران فرایتو', 'ملت', '6104-2'),
			($3, $4, 'مدیر مجموعه', 'ملی', '6037-3')`,
		account1ID, account2ID, account3ID, orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed accounts: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO people.org_state (org_id, version, state, updated_by)
		VALUES ($1, 1, '{"schemaVersion":1,"employees":[{"id":"emp-57","name":"Ali Emp","nameFa":"علی کارمند","position":"Cook","positionFa":"آشپز","subject":"emp-sub-57","active":true},{"id":"emp-58","name":"Cash Staff","active":false}],"categories":[],"evaluations":[]}'::jsonb, 'seed-actor')`,
		orgID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed people org_state: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (id, org_id, title, category_id, provider_id, account_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject)
		VALUES ($1, $2, 'Demo Expense', $3, $4, $5, 'IRR', 'toman', '100', '1000', now(), 'sub-1')`,
		expenseID, orgID, catID, providerID, account1ID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed expense: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (id, org_id, title, category_id, provider_id, account_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject, original_filename, media_type, file_size, object_key)
		VALUES ($1, $2, 'Demo File Expense', $3, $4, $5, 'IRR', 'toman', '150', '1500', now(), 'sub-1', 'org-a-receipt.pdf', 'application/pdf', 321, $6)`,
		fileExpenseID, orgID, catID, providerID, account1ID, "receipts/"+fileExpenseID.String()); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed file expense: %v", err)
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
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.providers (id, org_id, name)
		VALUES ($1, $2, 'Org B Provider')`,
		providerBID, orgBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B provider: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expense_categories (id, org_id, slug, name_fa, name_en, sort_order)
		VALUES ($1, $2, 'ops-b', 'عملیات ب', 'Operations B', 1)`,
		catBID, orgBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B category: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (id, org_id, title, category_id, provider_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject)
		VALUES ($1, $2, 'Org B Expense', $3, $4, 'IRR', 'toman', '25', '250', now(), 'sub-b')`,
		expenseBID, orgBID, catBID, providerBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B expense: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expenses (id, org_id, title, category_id, provider_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject, original_filename, media_type, file_size, object_key)
		VALUES ($1, $2, 'Org B File Expense', $3, $4, 'IRR', 'toman', '35', '350', now(), 'sub-b', 'org-b-receipt.png', 'image/png', 654, $5)`,
		fileExpenseBID, orgBID, catBID, providerBID, "receipts/"+fileExpenseBID.String()); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B file expense: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO expenses.expense_payments (id, org_id, expense_id, entered_amount, amount_minor_units, paid_at, method, recorded_by_subject, idempotency_key)
		VALUES ($1, $2, $3, '25', '250', now(), 'card', 'sub-b', 'idem-b-58')`,
		paymentBID, orgBID, expenseBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B expense payment: %v", err)
	}
	if _, err := seedTx.ExecContext(ctx, `
		INSERT INTO people.org_state (org_id, version, state, updated_by)
		VALUES ($1, 1, '{"schemaVersion":1,"employees":[{"id":"emp-b-1","name":"Org B Emp","nameFa":"کارمند ب","position":"Driver","positionFa":"راننده","subject":"emp-sub-b1","active":true}],"categories":[],"evaluations":[]}'::jsonb, 'seed-actor')`,
		orgBID); err != nil {
		_ = seedTx.Rollback()
		t.Fatalf("seed org B people org_state: %v", err)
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

	// 00063 has backfilled the employees seeded above. Stop before 00090, then
	// save one more employee per organization the way a People save does after
	// 00063: the document changes but no party exists yet. 00090 must create
	// those parties under each organization's own RLS context.
	if err := goose.UpTo(db, ".", 89); err != nil {
		t.Fatalf("migrate 58..89 as non-superuser owner: %v", err)
	}
	for _, org := range []struct {
		id    uuid.UUID
		state string
	}{
		{orgID, `{"schemaVersion":1,"employees":[{"id":"emp-57","name":"Ali Emp","nameFa":"علی کارمند","position":"Cook","positionFa":"آشپز","subject":"emp-sub-57","active":true},{"id":"emp-58","name":"Cash Staff","active":false},{"id":"late-a","name":"Late A","nameFa":"دیرهنگام الف","positionFa":"سرآشپز","subject":"late-sub-a","active":true}],"categories":[],"evaluations":[]}`},
		{orgBID, `{"schemaVersion":1,"employees":[{"id":"emp-b-1","name":"Org B Emp","nameFa":"کارمند ب","position":"Driver","positionFa":"راننده","subject":"emp-sub-b1","active":true},{"id":"late-b","name":"Late B","active":true},{"id":"late-b2","name":"Late B Two","subject":"late-sub-b2","active":false}],"categories":[],"evaluations":[]}`},
	} {
		saveTx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := saveTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, org.id.String()); err != nil {
			_ = saveTx.Rollback()
			t.Fatal(err)
		}
		if _, err := saveTx.ExecContext(ctx, `UPDATE people.org_state SET state = $2::jsonb, version = version + 1 WHERE org_id = $1`, org.id, org.state); err != nil {
			_ = saveTx.Rollback()
			t.Fatalf("save people document after 00063: %v", err)
		}
		if err := saveTx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("migrate 90..latest as non-superuser owner: %v", err)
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

	// Verify parties backfill under org A RLS:
	// - provider kept same id, role supplier, and expense still joins to provider
	// - 3 accounts with 2 distinct holders produced 2 holder parties
	// - 2 People employees produced 2 staff parties, 2 engagements, and 2 mappings
	var migratedProviderName string
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT p.display_name
		FROM parties.parties p
		JOIN parties.party_roles r ON r.org_id = p.org_id AND r.party_id = p.id AND r.role = 'supplier'
		JOIN expenses.expenses e ON e.org_id = p.org_id AND e.provider_id = p.id
		WHERE e.id = $1`, expenseID).Scan(&migratedProviderName); err != nil {
		t.Fatalf("verify migrated provider party + expense ref: %v", err)
	}
	if migratedProviderName != "Pegah Protein" {
		t.Fatalf("migrated provider display_name = %q, want Pegah Protein", migratedProviderName)
	}

	var holderParties int
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM parties.parties
		WHERE org_id = $1 AND display_name IN ('رستوران فرایتو', 'مدیر مجموعه')`, orgID).Scan(&holderParties); err != nil {
		t.Fatalf("count migrated account holder parties: %v", err)
	}
	if holderParties != 2 {
		t.Fatalf("migrated account holder parties = %d, want 2 (deduplicated from 3 accounts)", holderParties)
	}

	// Verify expenses.accounts migrated in place with preserved IDs, kind='bank_card',
	// currency='IRR', is_tip_box=false, and holder_party_id linked to the 2 holder parties.
	var fritoPartyID, ceoPartyID uuid.UUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT id FROM parties.parties WHERE org_id = $1 AND display_name = 'رستوران فرایتو'`, orgID).Scan(&fritoPartyID); err != nil {
		t.Fatalf("read frito holder party: %v", err)
	}
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT id FROM parties.parties WHERE org_id = $1 AND display_name = 'مدیر مجموعه'`, orgID).Scan(&ceoPartyID); err != nil {
		t.Fatalf("read ceo holder party: %v", err)
	}
	for _, wantAcc := range []struct {
		id            uuid.UUID
		holderPartyID uuid.UUID
		bankName      string
	}{
		{account1ID, fritoPartyID, "سامان"},
		{account2ID, fritoPartyID, "ملت"},
		{account3ID, ceoPartyID, "ملی"},
	} {
		var kind, currency, label, bankName string
		var isTipBox bool
		var gotHolderParty uuid.NullUUID
		if err := verifyTx.QueryRowContext(ctx, `
			SELECT kind, currency, is_tip_box, label, bank_name, holder_party_id
			FROM expenses.accounts
			WHERE org_id = $1 AND id = $2`, orgID, wantAcc.id).Scan(
			&kind, &currency, &isTipBox, &label, &bankName, &gotHolderParty,
		); err != nil {
			t.Fatalf("read migrated account %s: %v", wantAcc.id, err)
		}
		if kind != "bank_card" || currency != "IRR" || isTipBox {
			t.Fatalf("account %s = (kind=%q, currency=%q, is_tip_box=%t), want (bank_card, IRR, false)",
				wantAcc.id, kind, currency, isTipBox)
		}
		if !gotHolderParty.Valid || gotHolderParty.UUID != wantAcc.holderPartyID {
			t.Fatalf("account %s holder_party_id = %+v, want %s", wantAcc.id, gotHolderParty, wantAcc.holderPartyID)
		}
		if label == "" || bankName != wantAcc.bankName {
			t.Fatalf("account %s label=%q bank_name=%q, want non-empty / %q", wantAcc.id, label, bankName, wantAcc.bankName)
		}
	}
	var resolvedAccID uuid.UUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT a.id
		FROM expenses.expenses e
		JOIN expenses.accounts a ON a.org_id = e.org_id AND a.id = e.account_id
		WHERE e.org_id = $1 AND e.id = $2`, orgID, expenseID).Scan(&resolvedAccID); err != nil {
		t.Fatalf("verify expense.account_id still resolves: %v", err)
	}
	if resolvedAccID != account1ID {
		t.Fatalf("expense resolved account_id = %s, want %s", resolvedAccID, account1ID)
	}

	var migratedEntryID uuid.UUID
	var migratedEntryType string
	var migratedCounterparty uuid.NullUUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT id, type, counterparty_party_id
		FROM expenses.expenses
		WHERE org_id = $1 AND id = $2`, orgID, expenseID).Scan(&migratedEntryID, &migratedEntryType, &migratedCounterparty); err != nil {
		t.Fatalf("read migrated expense entry %s: %v", expenseID, err)
	}
	if migratedEntryID != expenseID || migratedEntryType != "out" || !migratedCounterparty.Valid || migratedCounterparty.UUID != providerID {
		t.Fatalf("migrated expense = (id=%s, type=%q, counterparty=%+v), want (%s, out, %s)",
			migratedEntryID, migratedEntryType, migratedCounterparty, expenseID, providerID)
	}

	var empPartyID, empEngagementID uuid.UUID
	var empSubject sql.NullString
	var empPosition sql.NullString
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT m.party_id, m.engagement_id, p.user_subject, eg.position
		FROM people.employee_parties m
		JOIN parties.parties p ON p.org_id = m.org_id AND p.id = m.party_id
		JOIN parties.party_roles pr ON pr.org_id = m.org_id AND pr.party_id = m.party_id AND pr.role = 'staff'
		JOIN parties.engagements eg ON eg.org_id = m.org_id AND eg.id = m.engagement_id
		WHERE m.org_id = $1 AND m.employee_id = 'emp-57'`, orgID).Scan(&empPartyID, &empEngagementID, &empSubject, &empPosition); err != nil {
		t.Fatalf("verify migrated people employee emp-57: %v", err)
	}
	if !empSubject.Valid || empSubject.String != "emp-sub-57" || !empPosition.Valid || empPosition.String != "آشپز" {
		t.Fatalf("migrated emp-57 = (subject=%+v, position=%+v), want emp-sub-57 / آشپز", empSubject, empPosition)
	}

	var totalOrgAParties int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM parties.parties`).Scan(&totalOrgAParties); err != nil {
		t.Fatalf("count org A visible parties: %v", err)
	}
	if totalOrgAParties != 6 {
		t.Fatalf("org A visible parties = %d, want 6 (1 provider + 2 holders + 2 employees from 00063 + 1 employee from 00090)", totalOrgAParties)
	}
	var lateAParty uuid.UUID
	var lateAEngagements int
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT m.party_id FROM people.employee_parties m
		WHERE m.org_id = $1 AND m.employee_id = 'late-a'`, orgID).Scan(&lateAParty); err != nil {
		t.Fatalf("org A employee late-a has no party link after 00090: %v", err)
	}
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM parties.engagements eg
		JOIN people.employee_parties m ON m.org_id = eg.org_id AND m.engagement_id = eg.id
		JOIN parties.party_roles pr ON pr.org_id = m.org_id AND pr.party_id = m.party_id AND pr.role = 'staff'
		JOIN parties.parties p ON p.org_id = m.org_id AND p.id = m.party_id AND p.user_subject = 'late-sub-a'
		WHERE m.org_id = $1 AND m.employee_id = 'late-a' AND eg.party_id = $2 AND eg.type = 'full_time'`,
		orgID, lateAParty).Scan(&lateAEngagements); err != nil {
		t.Fatalf("verify late-a party and engagement: %v", err)
	}
	if lateAEngagements != 1 {
		t.Fatalf("late-a full_time engagements with staff role and subject = %d, want 1", lateAEngagements)
	}

	var orgAPayments, orgAAllocations int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.payments`).Scan(&orgAPayments); err != nil {
		t.Fatalf("count org A visible payments: %v", err)
	}
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.payment_allocations`).Scan(&orgAAllocations); err != nil {
		t.Fatalf("count org A visible payment_allocations: %v", err)
	}
	if orgAPayments != 1 || orgAAllocations != 1 {
		t.Fatalf("org A visible (payments=%d, allocations=%d), want (1, 1)", orgAPayments, orgAAllocations)
	}
	var gotPayDir, gotPayMethod, gotAllocAmt string
	var gotPayAcc, gotPayCP, gotAllocEntry uuid.NullUUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT p.direction, p.method, p.money_account_id, p.counterparty_party_id, pa.entry_id, pa.amount_minor_units::text
		FROM expenses.payments p
		JOIN expenses.payment_allocations pa ON pa.org_id = p.org_id AND pa.payment_id = p.id
		WHERE p.id = $1`, paymentID).Scan(&gotPayDir, &gotPayMethod, &gotPayAcc, &gotPayCP, &gotAllocEntry, &gotAllocAmt); err != nil {
		t.Fatalf("read backfilled org A payment + allocation: %v", err)
	}
	if gotPayDir != "out" || gotPayMethod != "cash" || !gotPayAcc.Valid || gotPayAcc.UUID != account1ID || !gotPayCP.Valid || gotPayCP.UUID != providerID || !gotAllocEntry.Valid || gotAllocEntry.UUID != expenseID || gotAllocAmt != "500" {
		t.Fatalf("org A backfilled payment = (dir=%q, method=%q, acc=%+v, cp=%+v, entry=%+v, amt=%q)",
			gotPayDir, gotPayMethod, gotPayAcc, gotPayCP, gotAllocEntry, gotAllocAmt)
	}

	var orgAAttachments int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.attachments`).Scan(&orgAAttachments); err != nil {
		t.Fatalf("count org A visible attachments: %v", err)
	}
	if orgAAttachments != 1 {
		t.Fatalf("org A visible attachments = %d, want 1", orgAAttachments)
	}
	var gotAFilename string
	var gotAObjKey sql.NullString
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT a.original_filename, e.object_key
		FROM expenses.attachments a
		JOIN expenses.expenses e ON e.org_id = a.org_id AND e.id = a.owner_id
		WHERE a.owner_id = $1`, fileExpenseID).Scan(&gotAFilename, &gotAObjKey); err != nil {
		t.Fatalf("read backfilled org A attachment: %v", err)
	}
	if gotAFilename != "org-a-receipt.pdf" || gotAObjKey.Valid {
		t.Fatalf("org A attachment = (%q, legacy object_key=%v), want (org-a-receipt.pdf, NULL)", gotAFilename, gotAObjKey)
	}

	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgBID.String()); err != nil {
		t.Fatal(err)
	}
	var orgBParties, orgBLinks int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM parties.parties WHERE display_name IN ('کارمند ب', 'Late B', 'Late B Two', 'Org B Provider')`).Scan(&orgBParties); err != nil {
		t.Fatalf("count org B visible parties: %v", err)
	}
	if orgBParties != 4 {
		t.Fatalf("org B visible parties = %d, want 4 (provider + 3 employees)", orgBParties)
	}
	// An inactive employee with a subject gets an active party (00090 rule):
	// only the staff engagement follows the employee's active flag.
	var lateBTwoActive bool
	var lateBTwoEngagementActive bool
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT p.is_active, eg.is_active FROM people.employee_parties m
		JOIN parties.parties p ON p.org_id = m.org_id AND p.id = m.party_id
		JOIN parties.engagements eg ON eg.org_id = m.org_id AND eg.id = m.engagement_id
		WHERE m.org_id = $1 AND m.employee_id = 'late-b2'`, orgBID).Scan(&lateBTwoActive, &lateBTwoEngagementActive); err != nil {
		t.Fatalf("read late-b2 party: %v", err)
	}
	if !lateBTwoActive || lateBTwoEngagementActive {
		t.Fatalf("late-b2 party active=%t engagement active=%t, want party active and engagement inactive", lateBTwoActive, lateBTwoEngagementActive)
	}
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM people.employee_parties`).Scan(&orgBLinks); err != nil {
		t.Fatalf("count org B visible employee links: %v", err)
	}
	if orgBLinks != 3 {
		t.Fatalf("org B visible employee links = %d, want 3", orgBLinks)
	}
	var orgBAttachments int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.attachments`).Scan(&orgBAttachments); err != nil {
		t.Fatalf("count org B visible attachments: %v", err)
	}
	if orgBAttachments != 1 {
		t.Fatalf("org B visible attachments = %d, want 1", orgBAttachments)
	}
	var orgBPayments, orgBAllocations int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.payments`).Scan(&orgBPayments); err != nil {
		t.Fatalf("count org B visible payments: %v", err)
	}
	var orgBValuationUnits int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.org_valuation_units`).Scan(&orgBValuationUnits); err != nil {
		t.Fatalf("count org B visible org_valuation_units: %v", err)
	}
	if orgBValuationUnits != 2 {
		t.Fatalf("org B visible org_valuation_units = %d, want 2", orgBValuationUnits)
	}
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM expenses.payment_allocations`).Scan(&orgBAllocations); err != nil {
		t.Fatalf("count org B visible payment_allocations: %v", err)
	}
	if orgBPayments != 1 || orgBAllocations != 1 {
		t.Fatalf("org B visible (payments=%d, allocations=%d), want (1, 1)", orgBPayments, orgBAllocations)
	}
	var gotBDir, gotBMethod, gotBAllocAmt string
	var gotBAcc, gotBCP, gotBEntry uuid.NullUUID
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT p.direction, p.method, p.money_account_id, p.counterparty_party_id, pa.entry_id, pa.amount_minor_units::text
		FROM expenses.payments p
		JOIN expenses.payment_allocations pa ON pa.org_id = p.org_id AND pa.payment_id = p.id
		WHERE p.id = $1`, paymentBID).Scan(&gotBDir, &gotBMethod, &gotBAcc, &gotBCP, &gotBEntry, &gotBAllocAmt); err != nil {
		t.Fatalf("read backfilled org B payment + allocation: %v", err)
	}
	if gotBDir != "out" || gotBMethod != "card_to_card" || gotBAcc.Valid || !gotBCP.Valid || gotBCP.UUID != providerBID || !gotBEntry.Valid || gotBEntry.UUID != expenseBID || gotBAllocAmt != "250" {
		t.Fatalf("org B backfilled payment = (dir=%q, method=%q, acc=%+v, cp=%+v, entry=%+v, amt=%q)",
			gotBDir, gotBMethod, gotBAcc, gotBCP, gotBEntry, gotBAllocAmt)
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

	// Verify seeded sales.channels (dine_in «سالن» and takeaway «بیرون‌بر») for both orgs under RLS.
	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
		t.Fatal(err)
	}
	var orgAChannels int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sales.channels`).Scan(&orgAChannels); err != nil {
		t.Fatalf("count org A visible sales.channels: %v", err)
	}
	if orgAChannels != 2 {
		t.Fatalf("org A visible sales.channels = %d, want 2", orgAChannels)
	}
	for kind, wantName := range map[string]string{"dine_in": "سالن", "takeaway": "بیرون‌بر"} {
		var gotName string
		var active bool
		if err := verifyTx.QueryRowContext(ctx, `
			SELECT name, is_active FROM sales.channels WHERE org_id = $1 AND kind = $2`, orgID, kind).Scan(&gotName, &active); err != nil {
			t.Fatalf("read seeded org A channel %s: %v", kind, err)
		}
		if gotName != wantName || !active {
			t.Fatalf("org A channel %s = (%q, active=%t), want (%q, true)", kind, gotName, active, wantName)
		}
	}
	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgBID.String()); err != nil {
		t.Fatal(err)
	}
	var orgBChannels int
	if err := verifyTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sales.channels`).Scan(&orgBChannels); err != nil {
		t.Fatalf("count org B visible sales.channels: %v", err)
	}
	if orgBChannels != 2 {
		t.Fatalf("org B visible sales.channels = %d, want 2", orgBChannels)
	}

	for _, tbl := range []string{
		"structure.sites",
		"inventory.locations",
		"identity.roles",
		"expenses.expenses",
		"expenses.expense_lines",
		"expenses.entry_allocations",
		"expenses.attachments",
		"expenses.accounts",
		"expenses.expense_categories",
		"expenses.expense_payments",
		"expenses.payments",
		"expenses.payment_allocations",
		"expenses.expense_revisions",
		"expenses.expense_audit",
		"expenses.org_field_configs",
		"expenses.org_valuation_units",
		"expenses.valuations",
		"expenses.reconciliations",
		"expenses.cheques",
		"expenses.cheque_events",
		"expenses.cheque_books",
		"parties.parties",
		"parties.party_roles",
		"parties.party_payment_details",
		"parties.engagements",
		"parties.party_revisions",
		"identity.invite_parties",
		"people.employee_parties",
		"sales.channels",
		"sales.payment_method_accounts",
		"sales.day_closes",
		"sales.day_close_lines",
		"sales.day_close_tips",
		"sales.day_close_revisions",
		"discrepancies.discrepancies",
		"discrepancies.discrepancy_refs",
		"discrepancies.tolerances",
		"assets.asset_classes",
		"assets.assets",
		"assets.asset_events",
		"assets.asset_revisions",
		"assets.asset_counts",
		"assets.asset_count_lines",
		"assets.processed_events",
		"assets.voided_bill_lines",
		"assets.asset_drafts",
		"assets.links",
		"assets.code_counters",
		"notifications.notifications",
		"expenses.receive_allocations",
		"expenses.processed_events",
		"inventory.processed_events",
		"inventory.voided_purchase_lines",
		"inventory.links",
		"expenses.unbilled_receipts",
		"expenses.unbilled_receipt_lines",
		"expenses.voided_receipts",
		"expenses.receipt_links",
		"expenses.asset_disposal_tombstones",
		"people.payslips",
		"people.payslip_lines",
		"people.payslip_revisions",
		"people.work_logs",
		"people.engagement_rates",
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

	// 00090 is idempotent: rolling it back is a no-op, and applying it again
	// over the same data creates no parties, engagements or links.
	countPeopleParties := func() map[string][3]int {
		counts := map[string][3]int{}
		for name, id := range map[string]uuid.UUID{"A": orgID, "B": orgBID} {
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, id.String()); err != nil {
				_ = tx.Rollback()
				t.Fatal(err)
			}
			var c [3]int
			if err := tx.QueryRowContext(ctx, `
				SELECT (SELECT COUNT(*) FROM parties.parties),
				       (SELECT COUNT(*) FROM parties.engagements),
				       (SELECT COUNT(*) FROM people.employee_parties)`).Scan(&c[0], &c[1], &c[2]); err != nil {
				_ = tx.Rollback()
				t.Fatalf("count people parties for org %s: %v", name, err)
			}
			_ = tx.Rollback()
			counts[name] = c
		}
		return counts
	}
	beforeRerun := countPeopleParties()
	if err := goose.DownTo(db, ".", 89); err != nil {
		t.Fatalf("roll back 00090 as owner role: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("re-apply 00090 as owner role: %v", err)
	}
	if afterRerun := countPeopleParties(); fmt.Sprint(afterRerun) != fmt.Sprint(beforeRerun) {
		t.Fatalf("re-running 00090 changed people parties: before %v, after %v", beforeRerun, afterRerun)
	}

	// Verify DownTo 57 and re-Up to latest also succeed as the owner role with
	// app.org_id left as ''.
	if err := goose.DownTo(db, ".", 57); err != nil {
		t.Fatalf("migrate down to 57 as owner role: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("re-apply 58..latest as owner role: %v", err)
	}
}
