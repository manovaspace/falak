package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// runtimeGrantSchemas are the schemas the runtime role can use after every
// migration. 00037 granted the receipts schema, and 00050 renames it to expenses
// and grants the same privileges on the new name; the list must match the schema
// lists in 00037 and 00050 as they stand after the rename.
var runtimeGrantSchemas = []string{
	"expenses", "inventory", "identity", "entitlements", "provisioning", "branding", "metering", "people", "structure", "parties", "rates", "sales", "discrepancies", "notifications", "storageobjects", "itemlogos",
}

// runtimeReadOnlyTables are the tables the runtime role only reads. 00039 grants
// SELECT on the plan catalog and revokes its write rights; operators change it
// through a migration, not through the API. 00047 grants SELECT on the stock
// balances and revokes writes: the ledger trigger, which runs as the owner,
// maintains them.
var runtimeReadOnlyTables = map[string]bool{
	"entitlements.plans":           true,
	"expenses.standard_categories": true,
	"inventory.stock_balances":     true,
	"rates.reference_units":        true,
}

// runtimeAppendOnlyTables are the tables the runtime role reads and inserts but
// never updates or deletes. 00048 grants SELECT and INSERT on the receipt
// version history and revokes the rest, so the history cannot be rewritten.
var runtimeAppendOnlyTables = map[string]bool{
	"expenses.expense_revisions": true,
	"expenses.expense_audit":     true,
	"parties.party_revisions":    true,
	"rates.rate_quotes":          true,
	"sales.day_close_revisions":  true,
}

// TestRuntimeRoleGrantsCoverOutboxAndFenceDDL runs every migration as the owner
// with falak.app_role set to a fresh non-owner role, then proves that role can
// do its work and cannot change the schema. It also proves tenant isolation
// still holds for that role.
func TestRuntimeRoleGrantsCoverOutboxAndFenceDDL(t *testing.T) {
	role := "falak_app_it_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	db := testutil.OpenPostgresWithRuntimeParams(t, map[string]string{
		"falak.app_role":       role,
		"falak.default_org_id": testutil.OrgID.String(),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// The role is cluster-wide, so it is created on the connection the test
	// database uses. This cleanup is registered after OpenPostgres's, so it runs
	// first, while the database still exists: privileges are dropped with
	// DROP OWNED BY, then the role.
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role)); err != nil {
		t.Fatalf("create runtime role: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(fmt.Sprintf(`DROP OWNED BY "%s"`, role)); err != nil {
			t.Errorf("drop owned by runtime role: %v", err)
		}
		if _, err := db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role)); err != nil {
			t.Errorf("drop runtime role: %v", err)
		}
	})

	configureGoose(t)
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply migrations as owner: %v", err)
	}

	schemaList := "'" + strings.Join(runtimeGrantSchemas, "','") + "'"

	// a. Every ordinary or partitioned table in the runtime schemas, plus the
	// outbox, is readable and writable by the role. goose_db_version is checked
	// separately below.
	tableRows, err := db.QueryContext(ctx, `
		SELECT n.nspname || '.' || c.relname, has_table_privilege($1::name, c.oid, 'SELECT,INSERT,UPDATE,DELETE')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p')
		  AND (n.nspname IN (`+schemaList+`) OR (n.nspname = 'public' AND c.relname = 'outbox_events'))`, role)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	tables := map[string]bool{}
	for tableRows.Next() {
		var name string
		var ok bool
		if err := tableRows.Scan(&name, &ok); err != nil {
			_ = tableRows.Close()
			t.Fatal(err)
		}
		tables[name] = true
		if runtimeReadOnlyTables[name] || runtimeAppendOnlyTables[name] {
			continue
		}
		if !ok {
			t.Errorf("runtime role lacks SELECT,INSERT,UPDATE,DELETE on %s", name)
		}
	}
	if err := tableRows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = tableRows.Close()
	for name := range runtimeReadOnlyTables {
		var selectOK, writeOK bool
		if err := db.QueryRowContext(ctx, `
			SELECT has_table_privilege($1::name, $2::regclass, 'SELECT'),
			       has_table_privilege($1::name, $2::regclass, 'INSERT')
			    OR has_table_privilege($1::name, $2::regclass, 'UPDATE')
			    OR has_table_privilege($1::name, $2::regclass, 'DELETE')`, role, name).
			Scan(&selectOK, &writeOK); err != nil {
			t.Fatalf("read privileges on %s: %v", name, err)
		}
		if !selectOK || writeOK {
			t.Errorf("runtime role on %s: SELECT=%t write=%t, want SELECT only", name, selectOK, writeOK)
		}
	}
	for name := range runtimeAppendOnlyTables {
		var selectOK, insertOK, updateOK, deleteOK bool
		if err := db.QueryRowContext(ctx, `
			SELECT has_table_privilege($1::name, $2::regclass, 'SELECT'),
			       has_table_privilege($1::name, $2::regclass, 'INSERT'),
			       has_table_privilege($1::name, $2::regclass, 'UPDATE'),
			       has_table_privilege($1::name, $2::regclass, 'DELETE')`, role, name).
			Scan(&selectOK, &insertOK, &updateOK, &deleteOK); err != nil {
			t.Fatalf("read privileges on %s: %v", name, err)
		}
		if !selectOK || !insertOK || updateOK || deleteOK {
			t.Errorf("runtime role on %s: SELECT=%t INSERT=%t UPDATE=%t DELETE=%t, want SELECT and INSERT only", name, selectOK, insertOK, updateOK, deleteOK)
		}
	}
	if !tables["public.outbox_events"] {
		t.Fatal("public.outbox_events was not listed; the outbox check did not run")
	}
	if len(tables) < 2 {
		t.Fatalf("only %d tables listed; the table check did not run", len(tables))
	}

	var selectOK, insertOK, updateOK, deleteOK bool
	if err := db.QueryRowContext(ctx, `
		SELECT has_table_privilege($1::name, 'public.goose_db_version'::regclass, 'SELECT'),
		       has_table_privilege($1::name, 'public.goose_db_version'::regclass, 'INSERT'),
		       has_table_privilege($1::name, 'public.goose_db_version'::regclass, 'UPDATE'),
		       has_table_privilege($1::name, 'public.goose_db_version'::regclass, 'DELETE')`, role).
		Scan(&selectOK, &insertOK, &updateOK, &deleteOK); err != nil {
		t.Fatal(err)
	}
	if !selectOK || insertOK || updateOK || deleteOK {
		t.Fatalf("goose_db_version privileges: SELECT=%t INSERT=%t UPDATE=%t DELETE=%t, want SELECT only",
			selectOK, insertOK, updateOK, deleteOK)
	}

	// b. Every sequence in the runtime schemas and the outbox sequence is usable.
	seqRows, err := db.QueryContext(ctx, `
		SELECT n.nspname || '.' || c.relname, has_sequence_privilege($1::name, c.oid, 'USAGE')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'S'
		  AND (n.nspname IN (`+schemaList+`) OR (n.nspname = 'public' AND c.relname = 'outbox_events_id_seq'))`, role)
	if err != nil {
		t.Fatalf("list sequences: %v", err)
	}
	sequences := map[string]bool{}
	for seqRows.Next() {
		var name string
		var ok bool
		if err := seqRows.Scan(&name, &ok); err != nil {
			_ = seqRows.Close()
			t.Fatal(err)
		}
		sequences[name] = true
		if !ok {
			t.Errorf("runtime role lacks USAGE on sequence %s", name)
		}
	}
	if err := seqRows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = seqRows.Close()
	if !sequences["public.outbox_events_id_seq"] {
		t.Fatal("public.outbox_events_id_seq was not listed; the sequence check did not run")
	}

	// c. Under the role, schema changes, policy changes, truncation and new
	// objects are refused with insufficient_privilege. Each statement runs in its
	// own transaction on the same connection, so one refusal cannot hide the next.
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatalf("set runtime role: %v", err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `RESET ROLE`) }()

	for _, statement := range []string{
		`ALTER TABLE inventory.items DISABLE ROW LEVEL SECURITY`,
		`ALTER TABLE inventory.items NO FORCE ROW LEVEL SECURITY`,
		`DROP POLICY tenant_isolation ON inventory.items`,
		`TRUNCATE inventory.items`,
		`CREATE TABLE identity.should_fail (id int)`,
		`ALTER TABLE storageobjects.objects DISABLE ROW LEVEL SECURITY`,
		`ALTER TABLE itemlogos.objects NO FORCE ROW LEVEL SECURITY`,
		`TRUNCATE storageobjects.org_accounts`,
		`INSERT INTO public.goose_db_version (version_id, is_applied) VALUES (999999, true)`,
	} {
		assertInsufficientPrivilege(ctx, t, conn, statement)
	}

	// d. Tenant isolation still applies to the role. It writes one row per
	// organization, each under its own app.org_id, and then sees only its own.
	orgA := testutil.OrgID
	orgB := uuid.New()
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	slugA := "rt-a-" + suffix
	slugB := "rt-b-" + suffix
	for _, row := range []struct {
		org  uuid.UUID
		slug string
	}{{orgA, slugA}, {orgB, slugB}} {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, row.org.String()); err != nil {
			_ = tx.Rollback()
			t.Fatalf("set app.org_id for %s: %v", row.slug, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.categories(id,org_id,slug,name_fa,name_en,path)
			VALUES($1,$2,$3,$3,$3,text2ltree($4))`, uuid.New(), row.org, row.slug, strings.ReplaceAll(row.slug, "-", "_")); err != nil {
			_ = tx.Rollback()
			t.Fatalf("insert %s as runtime role: %v", row.slug, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgA.String()); err != nil {
		t.Fatal(err)
	}
	var visible int
	var visibleSlug string
	if err := tx.QueryRowContext(ctx, `SELECT count(*), COALESCE(min(slug), '') FROM inventory.categories WHERE slug IN ($1, $2)`, slugA, slugB).
		Scan(&visible, &visibleSlug); err != nil {
		t.Fatalf("count categories as organization A: %v", err)
	}
	if visible != 1 || visibleSlug != slugA {
		t.Fatalf("organization A sees %d of its test categories (slug %q), want only %q", visible, visibleSlug, slugA)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	// Storage ownership remains tenant-scoped under the runtime role.
	for _, orgID := range []uuid.UUID{orgA, orgB} {
		storageTx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := storageTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgID.String()); err != nil {
			_ = storageTx.Rollback()
			t.Fatal(err)
		}
		if _, err := storageTx.ExecContext(ctx, `INSERT INTO storageobjects.org_accounts(org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			_ = storageTx.Rollback()
			t.Fatal(err)
		}
		if _, err := storageTx.ExecContext(ctx, `INSERT INTO itemlogos.objects(org_id, slug, object_key) VALUES ($1, 'runtime-logo', $2)`, orgID, orgID.String()+"/logo"); err != nil {
			_ = storageTx.Rollback()
			t.Fatal(err)
		}
		if err := storageTx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"storageobjects.org_accounts", "itemlogos.objects"} {
		storageTx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := storageTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgA.String()); err != nil {
			_ = storageTx.Rollback()
			t.Fatal(err)
		}
		var count int
		if err := storageTx.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE org_id IN ($1, $2)`, orgA, orgB).Scan(&count); err != nil {
			_ = storageTx.Rollback()
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("%s exposes %d organizations, want 1", table, count)
		}
		if err := storageTx.Rollback(); err != nil {
			t.Fatal(err)
		}
	}

	// d2. Under the runtime role with app.org_id set, UPDATE and DELETE on
	// append-only tables are refused with insufficient_privilege (42501).
	for _, statement := range []string{
		`UPDATE expenses.expense_revisions SET action = 'updated'`,
		`DELETE FROM expenses.expense_revisions`,
		`UPDATE expenses.expense_audit SET action = 'draft.deleted'`,
		`DELETE FROM expenses.expense_audit`,
		`UPDATE parties.party_revisions SET action = 'updated'`,
		`DELETE FROM parties.party_revisions`,
		`UPDATE sales.day_close_revisions SET action = 'updated'`,
		`DELETE FROM sales.day_close_revisions`,
	} {
		txAppend, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := txAppend.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgA.String()); err != nil {
			_ = txAppend.Rollback()
			t.Fatal(err)
		}
		_, err = txAppend.ExecContext(ctx, statement)
		_ = txAppend.Rollback()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: err = %v, want SQLSTATE 42501 (insufficient_privilege)", statement, err)
		}
	}

	// e. The staff console reads provisioning.orgs without an organization. The
	// transactions above leave app.org_id as '' on this connection, not NULL, and
	// the policy must read that as unset too.
	var setting sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT current_setting('app.org_id', true)`).Scan(&setting); err != nil {
		t.Fatal(err)
	}
	if !setting.Valid || setting.String != "" {
		t.Fatalf("app.org_id = %+v after a transaction, want an empty string", setting)
	}
	if _, err := conn.ExecContext(ctx, `SELECT org_id FROM provisioning.orgs`); err != nil {
		t.Fatalf("read provisioning.orgs with an empty app.org_id: %v", err)
	}

	// f. The reset maintenance function is executable by the runtime role, not
	// PUBLIC, and deletes only the matching organization's guarded rows.
	var resetExec bool
	if err := conn.QueryRowContext(ctx, `
		SELECT has_function_privilege($1::name, 'public.reset_org_rows(uuid,text[])', 'EXECUTE')`, role).Scan(&resetExec); err != nil {
		t.Fatalf("check reset function grant: %v", err)
	}
	if !resetExec {
		t.Fatal("runtime role lacks EXECUTE on public.reset_org_rows")
	}
	var publicExec bool
	if err := conn.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_proc p,
			     aclexplode(coalesce(p.proacl, acldefault('f', p.proowner))) a
			WHERE p.oid = 'public.reset_org_rows(uuid,text[])'::regprocedure
			  AND a.grantee = 0
			  AND a.privilege_type = 'EXECUTE'
		)`).Scan(&publicExec); err != nil {
		t.Fatalf("check reset function PUBLIC grant: %v", err)
	}
	if publicExec {
		t.Fatal("PUBLIC has EXECUTE on public.reset_org_rows")
	}
	auditA, auditB := uuid.New(), uuid.New()
	for _, row := range []struct {
		org   uuid.UUID
		audit uuid.UUID
	}{{orgA, auditA}, {orgB, auditB}} {
		insertTx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := insertTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, row.org.String()); err != nil {
			_ = insertTx.Rollback()
			t.Fatal(err)
		}
		if _, err := insertTx.ExecContext(ctx, `
			INSERT INTO expenses.expense_audit(org_id, actor_subject, action, target_type, target_id)
			VALUES ($1, 'runtime-test', 'draft.deleted', 'expense_draft', $2)`, row.org, row.audit); err != nil {
			_ = insertTx.Rollback()
			t.Fatalf("insert audit row for %s: %v", row.org, err)
		}
		if err := insertTx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	mismatchTx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mismatchTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
		_ = mismatchTx.Rollback()
		t.Fatal(err)
	}
	_, mismatchErr := mismatchTx.ExecContext(ctx, `SELECT public.reset_org_rows($1, ARRAY['expenses.expense_audit']::text[])`, orgA)
	_ = mismatchTx.Rollback()
	var mismatchPgErr *pgconn.PgError
	if !errors.As(mismatchErr, &mismatchPgErr) || mismatchPgErr.Code != "42501" {
		t.Fatalf("mismatched reset_org_rows error = %v, want SQLSTATE 42501", mismatchErr)
	}

	resetTx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resetTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgA.String()); err != nil {
		_ = resetTx.Rollback()
		t.Fatal(err)
	}
	if _, err := resetTx.ExecContext(ctx, `SELECT public.reset_org_rows($1, ARRAY['expenses.expense_audit']::text[])`, orgA); err != nil {
		_ = resetTx.Rollback()
		t.Fatalf("reset_org_rows as runtime role: %v", err)
	}
	if err := resetTx.Commit(); err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		org  uuid.UUID
		want int
	}{{orgA, 0}, {orgB, 1}} {
		readTx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, check.org.String()); err != nil {
			_ = readTx.Rollback()
			t.Fatal(err)
		}
		var count int
		if err := readTx.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expense_audit`).Scan(&count); err != nil {
			_ = readTx.Rollback()
			t.Fatal(err)
		}
		_ = readTx.Rollback()
		if count != check.want {
			t.Errorf("expense_audit rows for %s = %d, want %d", check.org, count, check.want)
		}
	}

	var triggerEnabled string
	if err := conn.QueryRowContext(ctx, `
		SELECT tgenabled
		FROM pg_trigger
		WHERE tgrelid = 'expenses.expense_audit'::regclass
		  AND tgname = 'expense_audit_append_only'`).Scan(&triggerEnabled); err != nil {
		t.Fatalf("read append-only trigger state: %v", err)
	}
	if triggerEnabled != "O" {
		t.Fatalf("expense_audit_append_only tgenabled = %q, want O (origin)", triggerEnabled)
	}
	if _, err := conn.ExecContext(ctx, `RESET ROLE`); err != nil {
		t.Fatalf("reset role for trigger verification: %v", err)
	}
	for _, statement := range []string{
		`DELETE FROM expenses.expense_audit`,
		`UPDATE expenses.expense_audit SET action = 'draft.deleted'`,
	} {
		directTx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := directTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
			_ = directTx.Rollback()
			t.Fatal(err)
		}
		_, triggerErr := directTx.ExecContext(ctx, statement)
		_ = directTx.Rollback()
		if triggerErr == nil || !strings.Contains(triggerErr.Error(), "append-only") {
			t.Errorf("%s after reset error = %v, want append-only trigger refusal", statement, triggerErr)
		}
	}
}

// assertInsufficientPrivilege runs one statement as the current role in its own
// transaction and requires SQLSTATE 42501.
func assertInsufficientPrivilege(ctx context.Context, t *testing.T, conn *sql.Conn, statement string) {
	t.Helper()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, statement)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("%s: err = %v, want SQLSTATE 42501 (insufficient_privilege)", statement, err)
	}
}
