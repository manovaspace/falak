package migrations

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// TestAccountProviderRenameRoundTripKeepsRevisionKeys applies 00051 to a
// database that holds an expense with two revisions, one naming both references
// and one clearing the account. Up stores the snapshot and change entries under
// account_id and provider_id, Down restores payer_account_id and receiver_id,
// and a second Up matches the first. The revision rows are never appended.
func TestAccountProviderRenameRoundTripKeepsRevisionKeys(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 50); err != nil {
		t.Fatalf("apply revision 50: %v", err)
	}

	orgID := testutil.OrgID
	accountID := uuid.NewString()
	providerID := uuid.NewString()
	expenseID := uuid.NewString()
	if _, err := db.ExecContext(ctx, `INSERT INTO expenses.bank_accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'Ali Rezaei','Mellat')`, accountID, orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO expenses.receivers(id,org_id,name) VALUES($1,$2,'Warehouse')`, providerID, orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject,payer_account_id,receiver_id,version)
		VALUES($1,$2,'rename expense','c1111111-1111-1111-1111-111111111111','IRR','toman','100','1000',now(),'rename-actor',$3,$4,2)`,
		expenseID, orgID, accountID, providerID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO expenses.expense_revisions(id,org_id,expense_id,revision,parent_revision,action,actor_subject,snapshot,changes)
		VALUES($1,$2,$3,1,NULL,'created','rename-actor',
		'{"title":"rename expense","payer_account_id":null,"receiver_id":null,"extras":{},"lines":[]}',
		'[]')`, uuid.NewString(), orgID, expenseID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO expenses.expense_revisions(id,org_id,expense_id,revision,parent_revision,action,actor_subject,snapshot,changes)
		VALUES($1,$2,$3,2,1,'updated','rename-actor',
		jsonb_build_object('title','rename expense','payer_account_id',$4::text,'receiver_id',$5::text,'extras','{}'::jsonb,'lines','[]'::jsonb),
		jsonb_build_array(
			jsonb_build_object('field','payer_account_id','before',NULL,'after',$4::text),
			jsonb_build_object('field','receiver_id','before',NULL,'after',$5::text)))`,
		uuid.NewString(), orgID, expenseID, accountID, providerID); err != nil {
		t.Fatal(err)
	}

	// Up: the keys and change fields carry the new names, the references do not change.
	if err := goose.UpTo(db, ".", 51); err != nil {
		t.Fatalf("apply revision 51: %v", err)
	}
	assertRevisionKeys(t, db, expenseID, "account_id", "provider_id", accountID, providerID)
	assertObjectNames(t, db, true)

	// Down: the 00044 names come back with the same values.
	if err := goose.DownTo(db, ".", 50); err != nil {
		t.Fatalf("roll back revision 51: %v", err)
	}
	assertRevisionKeys(t, db, expenseID, "payer_account_id", "receiver_id", accountID, providerID)
	assertObjectNames(t, db, false)

	// Up again: identical to the first Up.
	if err := goose.UpTo(db, ".", 51); err != nil {
		t.Fatalf("re-apply revision 51: %v", err)
	}
	assertRevisionKeys(t, db, expenseID, "account_id", "provider_id", accountID, providerID)

	var revisions int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expense_revisions WHERE expense_id=$1`, expenseID).Scan(&revisions); err != nil {
		t.Fatal(err)
	}
	if revisions != 2 {
		t.Fatalf("revision rows = %d, want 2 (the migration rewrites rows and appends none)", revisions)
	}
}

// assertRevisionKeys checks revision 2 of the expense: the snapshot keys and the
// change fields use accountKey and providerKey, the old names are gone, and the
// values are the account and provider IDs.
func assertRevisionKeys(t *testing.T, db *sql.DB, expenseID, accountKey, providerKey, accountID, providerID string) {
	t.Helper()
	ctx := context.Background()
	var snapshotAccount, snapshotProvider string
	var accountPresent, providerPresent, oldKeys bool
	if err := db.QueryRowContext(ctx, `SELECT snapshot->>$2, snapshot->>$3, snapshot ? $2, snapshot ? $3,
		snapshot ? 'payer_account_id' OR snapshot ? 'receiver_id'
		FROM expenses.expense_revisions WHERE expense_id=$1 AND revision=2`, expenseID, accountKey, providerKey).
		Scan(&snapshotAccount, &snapshotProvider, &accountPresent, &providerPresent, &oldKeys); err != nil {
		t.Fatal(err)
	}
	if snapshotAccount != accountID || snapshotProvider != providerID || !accountPresent || !providerPresent {
		t.Fatalf("snapshot %s = %q, %s = %q; want %s and %s", accountKey, snapshotAccount, providerKey, snapshotProvider, accountID, providerID)
	}
	// Up (account_id keys) leaves no old key; Down (payer_account_id keys) has no new one.
	if wantOld := accountKey != "account_id"; oldKeys != wantOld {
		t.Fatalf("snapshot has old keys = %v, want %v for %s", oldKeys, wantOld, accountKey)
	}
	var changeFields int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expense_revisions r, jsonb_array_elements(r.changes) e
		WHERE r.expense_id=$1 AND r.revision=2 AND e->>'field' IN ($2, $3)`, expenseID, accountKey, providerKey).Scan(&changeFields); err != nil {
		t.Fatal(err)
	}
	if changeFields != 2 {
		t.Fatalf("change entries named %s or %s = %d, want 2", accountKey, providerKey, changeFields)
	}
	var column string
	if err := db.QueryRowContext(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_schema='expenses' AND table_name='expenses' AND column_name IN ('account_id','payer_account_id')`).Scan(&column); err != nil {
		t.Fatal(err)
	}
	if column != accountKey {
		t.Fatalf("expenses column = %s, want %s", column, accountKey)
	}
}

// assertObjectNames checks the names the rename must leave behind. renamed is
// true after Up (accounts, providers and the new names) and false after Down
// (bank_accounts, receivers and the 00043 and 00044 names). Policies and grants
// follow the table rename and are checked through tenant_isolation.
func assertObjectNames(t *testing.T, db *sql.DB, renamed bool) {
	t.Helper()
	ctx := context.Background()
	tableAccount, tableProvider := "bank_accounts", "receivers"
	constraintAccount := []string{"bank_accounts_pkey", "bank_accounts_org_id_id_key"}
	constraintProvider := []string{"receivers_pkey", "receivers_org_id_id_key"}
	indexes := []string{"bank_accounts_org_active_holder_idx", "receivers_org_active_name_idx", "expenses_payer_account_id_idx", "expenses_receiver_id_idx"}
	fks := []string{"expenses_org_payer_account_fkey", "expenses_org_receiver_fkey"}
	columns := []string{"payer_account_id", "receiver_id"}
	if renamed {
		tableAccount, tableProvider = "accounts", "providers"
		constraintAccount = []string{"accounts_pkey", "accounts_org_id_id_key"}
		constraintProvider = []string{"providers_pkey", "providers_org_id_id_key"}
		indexes = []string{"accounts_org_active_holder_idx", "providers_org_active_name_idx", "expenses_account_id_idx", "expenses_provider_id_idx"}
		fks = []string{"expenses_org_account_fkey", "expenses_org_provider_fkey"}
		columns = []string{"account_id", "provider_id"}
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, name := range []string{tableAccount, tableProvider} {
		if n := count(`SELECT count(*) FROM information_schema.tables WHERE table_schema='expenses' AND table_name=$1`, name); n != 1 {
			t.Fatalf("table expenses.%s present = %d, want 1", name, n)
		}
	}
	for _, name := range append(append(append([]string{}, constraintAccount...), constraintProvider...), fks...) {
		if n := count(`SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid=c.connamespace WHERE n.nspname='expenses' AND c.conname=$1`, name); n != 1 {
			t.Fatalf("constraint %s present = %d, want 1", name, n)
		}
	}
	for _, name := range indexes {
		if n := count(`SELECT count(*) FROM pg_class i JOIN pg_namespace n ON n.oid=i.relnamespace WHERE n.nspname='expenses' AND i.relkind='i' AND i.relname=$1`, name); n != 1 {
			t.Fatalf("index %s present = %d, want 1", name, n)
		}
	}
	for _, name := range columns {
		if n := count(`SELECT count(*) FROM information_schema.columns WHERE table_schema='expenses' AND table_name='expenses' AND column_name=$1`, name); n != 1 {
			t.Fatalf("expenses.%s present = %d, want 1", name, n)
		}
	}
	// No object in the expenses schema keeps the other generation's prefix.
	stale := `^(accounts|providers)_`
	if renamed {
		stale = `^(bank_accounts|receivers)_`
	}
	if n := count(`SELECT count(*) FROM pg_constraint c JOIN pg_namespace n ON n.oid=c.connamespace WHERE n.nspname='expenses' AND c.conname ~ $1`, stale); n != 0 {
		t.Fatalf("%d constraints match %s", n, stale)
	}
	if n := count(`SELECT count(*) FROM pg_class i JOIN pg_namespace n ON n.oid=i.relnamespace WHERE n.nspname='expenses' AND i.relkind='i' AND i.relname ~ $1`, stale); n != 0 {
		t.Fatalf("%d indexes match %s", n, stale)
	}
	if n := count(`SELECT count(*) FROM pg_policies WHERE schemaname='expenses' AND tablename=$1 AND policyname='tenant_isolation'`, tableAccount); n != 1 {
		t.Fatalf("tenant_isolation on %s = %d, want 1", tableAccount, n)
	}
	if n := count(`SELECT count(*) FROM pg_policies WHERE schemaname='expenses' AND tablename=$1 AND policyname='tenant_isolation'`, tableProvider); n != 1 {
		t.Fatalf("tenant_isolation on %s = %d, want 1", tableProvider, n)
	}
}
