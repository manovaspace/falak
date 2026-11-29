package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

const stockBalancesMigration = "00047_stock_balances.sql"

// stockFixture is one organization's catalog: one category, two items and three
// locations. The random suffix keeps every fixture unique across organizations
// and tests.
type stockFixture struct {
	org              uuid.UUID
	item1, item2     uuid.UUID
	loc1, loc2, loc3 uuid.UUID
}

func seedStockFixture(t *testing.T, ctx context.Context, db *sql.DB, org uuid.UUID) stockFixture {
	t.Helper()
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	f := stockFixture{
		org:   org,
		item1: uuid.New(), item2: uuid.New(),
		loc1: uuid.New(), loc2: uuid.New(), loc3: uuid.New(),
	}
	category := uuid.New()
	mustExecStock(t, ctx, db, `INSERT INTO inventory.categories(id,org_id,slug,name_fa,name_en,path)
		VALUES($1,$2,$3,$3,$3,text2ltree($4))`, category, org, "bal-"+suffix, "bal_"+suffix)
	var hasSiteID bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='inventory' AND table_name='locations' AND column_name='site_id')`).Scan(&hasSiteID); err != nil {
		t.Fatalf("check inventory.locations.site_id: %v", err)
	}
	var siteID uuid.UUID
	if hasSiteID {
		err := db.QueryRowContext(ctx, `SELECT id FROM structure.sites WHERE org_id=$1 ORDER BY created_at, id LIMIT 1`, org).Scan(&siteID)
		if errors.Is(err, sql.ErrNoRows) {
			siteID = uuid.New()
			mustExecStock(t, ctx, db, `INSERT INTO structure.sites(id,org_id,name,type,active) VALUES($1,$2,'مرکز اصلی','branch',TRUE)`, siteID, org)
		} else if err != nil {
			t.Fatalf("lookup structure site: %v", err)
		}
	}
	for i, loc := range []uuid.UUID{f.loc1, f.loc2, f.loc3} {
		if hasSiteID {
			mustExecStock(t, ctx, db, `INSERT INTO inventory.locations(id,org_id,site_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
				VALUES($1,$2,$3,$4,$4,$4,'STORAGE',text2ltree($5),TRUE,FALSE,'inventory_storage','perishable','ambient')`,
				loc, org, siteID, fmt.Sprintf("BAL-%s-L%d", suffix, i+1), fmt.Sprintf("bal_%s_l%d", suffix, i+1))
		} else {
			mustExecStock(t, ctx, db, `INSERT INTO inventory.locations(id,org_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
				VALUES($1,$2,$3,$3,$3,'STORAGE',text2ltree($4),TRUE,FALSE,'inventory_storage','perishable','ambient')`,
				loc, org, fmt.Sprintf("BAL-%s-L%d", suffix, i+1), fmt.Sprintf("bal_%s_l%d", suffix, i+1))
		}
	}
	for i, item := range []uuid.UUID{f.item1, f.item2} {
		name := fmt.Sprintf("Balance item %d", i+1)
		mustExecStock(t, ctx, db, `INSERT INTO inventory.items(id,org_id,category_id,sku,name_fa,name_en,storage_requirement)
			VALUES($1,$2,$3,$4,$5,$5,'ambient')`, item, org, category, fmt.Sprintf("BAL-%s-I%d", suffix, i+1), name)
	}
	return f
}

// insertMovement writes one ledger row. A negative quantity is an outbound
// movement, anything else inbound. It returns the movement id.
func insertMovement(t *testing.T, ctx context.Context, db *sql.DB, org, item, loc uuid.UUID, quantity string, at time.Time) uuid.UUID {
	t.Helper()
	id := uuid.New()
	movementType := "INBOUND"
	if strings.HasPrefix(quantity, "-") {
		movementType = "OUTBOUND"
	}
	mustExecStock(t, ctx, db, `INSERT INTO inventory.stock_movements(id,org_id,item_id,location_id,movement_type,quantity,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,$4,$5,$6::numeric,'balance-test','Balance Test',$7)`,
		id, org, item, loc, movementType, quantity, at)
	return id
}

func mustExecStock(t *testing.T, ctx context.Context, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(ctx, query, args...); err != nil {
		t.Fatalf("exec %q: %v", firstLine(query), err)
	}
}

func firstLine(s string) string {
	return strings.TrimSpace(strings.SplitN(strings.TrimSpace(s), "\n", 2)[0])
}

// assertStockBalance requires the balance row to exist with exactly want, as
// PostgreSQL prints numeric(18,3).
func assertStockBalance(t *testing.T, ctx context.Context, db *sql.DB, label string, org, item, loc uuid.UUID, want string) {
	t.Helper()
	var got string
	err := db.QueryRowContext(ctx, `SELECT quantity::text FROM inventory.stock_balances WHERE org_id=$1 AND item_id=$2 AND location_id=$3`,
		org, item, loc).Scan(&got)
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("%s: no balance row, want %s", label, want)
	}
	if err != nil {
		t.Fatalf("%s: read balance: %v", label, err)
	}
	if got != want {
		t.Fatalf("%s: balance = %s, want %s", label, got, want)
	}
}

func assertNoStockBalance(t *testing.T, ctx context.Context, db *sql.DB, label string, org, item, loc uuid.UUID) {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_balances WHERE org_id=$1 AND item_id=$2 AND location_id=$3`,
		org, item, loc).Scan(&n); err != nil {
		t.Fatalf("%s: count balance: %v", label, err)
	}
	if n != 0 {
		t.Fatalf("%s: balance row still exists, want none", label)
	}
}

// assertNoStockDrift requires stock_balance_drift() to return no rows. It runs
// as the superuser connection, so both organizations are visible.
func assertNoStockDrift(t *testing.T, ctx context.Context, db *sql.DB, label string) {
	t.Helper()
	rows, err := db.QueryContext(ctx, `SELECT org_id::text, item_id::text, location_id::text, ledger_quantity::text, balance_quantity::text
		FROM inventory.stock_balance_drift()`)
	if err != nil {
		t.Fatalf("%s: stock_balance_drift: %v", label, err)
	}
	defer func() { _ = rows.Close() }()
	var drift []string
	for rows.Next() {
		var org, item, loc, ledger, balance string
		if err := rows.Scan(&org, &item, &loc, &ledger, &balance); err != nil {
			t.Fatal(err)
		}
		drift = append(drift, fmt.Sprintf("%s/%s/%s ledger=%s balance=%s", org, item, loc, ledger, balance))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(drift) > 0 {
		t.Fatalf("%s: stock_balance_drift() returned %d rows: %v", label, len(drift), drift)
	}
}

// stockBalanceSnapshot returns every balance row as text, in key order, so two
// states can be compared for equality.
func stockBalanceSnapshot(t *testing.T, ctx context.Context, db *sql.DB) []string {
	t.Helper()
	rows, err := db.QueryContext(ctx, `SELECT org_id::text||'|'||item_id::text||'|'||location_id::text||'|'||quantity::text||'|'||last_movement_at::text
		FROM inventory.stock_balances ORDER BY org_id, item_id, location_id`)
	if err != nil {
		t.Fatalf("snapshot balances: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// gooseSectionStatements returns the statements of one goose section in order.
// Unlike migrationSection, it keeps each StatementBegin/StatementEnd block (a
// plpgsql body with its own semicolons) as one statement, as goose does, and it
// drops comment lines. The section ends at the next goose marker.
func gooseSectionStatements(t *testing.T, path, section string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var statements []string
	var buf strings.Builder
	inSection, inBlock := false, false
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if !inSection {
			if trimmed == "-- +goose "+section {
				inSection = true
			}
			continue
		}
		switch trimmed {
		case "-- +goose StatementBegin":
			inBlock = true
			buf.Reset()
			continue
		case "-- +goose StatementEnd":
			inBlock = false
			statements = append(statements, strings.TrimSpace(buf.String()))
			buf.Reset()
			continue
		}
		if inBlock {
			buf.WriteString(line)
			buf.WriteString("\n")
			continue
		}
		if strings.HasPrefix(trimmed, "-- +goose ") {
			break
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		buf.WriteString(line)
		buf.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			statements = append(statements, strings.TrimSuffix(strings.TrimSpace(buf.String()), ";"))
			buf.Reset()
		}
	}
	if strings.TrimSpace(buf.String()) != "" {
		t.Fatalf("%s section %s ends without a semicolon: %q", path, section, buf.String())
	}
	return statements
}

// TestStockBalancesBackfillAsNonSuperuserOwner is the regression for the 00044
// incident. Existing ledger rows exist for two organizations; the 00047 Up
// section then runs as a NOSUPERUSER owner that owns the inventory objects it
// touches. Without the NO FORCE ROW LEVEL SECURITY around the backfill, the
// owner would see no rows (app.org_id is unset during migrations) and the
// balances would be wrong or the insert would fail.
func TestStockBalancesBackfillAsNonSuperuserOwner(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 46); err != nil {
		t.Fatalf("apply migrations up to 46: %v", err)
	}

	orgA, orgB := uuid.New(), uuid.New()
	fa := seedStockFixture(t, ctx, db, orgA)
	fb := seedStockFixture(t, ctx, db, orgB)
	base := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	// Organization A: item1 at loc1 nets to 12, item1 at loc2 nets to 0 (the
	// zero-net pair), item2 at loc1 nets to 7.
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc1, "10", base)
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc1, "5", base.Add(time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc1, "-3", base.Add(2*time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc2, "4", base.Add(3*time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc2, "-4", base.Add(4*time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item2, fa.loc1, "7", base.Add(5*time.Hour))
	// Organization B: item1 at loc1 nets to 2.000.
	insertMovement(t, ctx, db, orgB, fb.item1, fb.loc1, "2.5", base)
	insertMovement(t, ctx, db, orgB, fb.item1, fb.loc1, "-0.5", base.Add(time.Hour))

	// The owner needs ownership of every object the migration reads or alters.
	// The schema is owned too, so the owner can create the table, the functions
	// and the triggers. REFERENCES on items and locations comes with ownership.
	owner := "stock_owner_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	mustExecStock(t, ctx, db, fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN NOSUPERUSER`, owner))
	t.Cleanup(func() {
		// The objects are reassigned back before DROP OWNED, so the drop does
		// not remove the inventory schema or its tables.
		bg := context.Background()
		if _, err := db.ExecContext(bg, fmt.Sprintf(`REASSIGN OWNED BY "%s" TO CURRENT_USER`, owner)); err != nil {
			t.Errorf("reassign owned by stock owner: %v", err)
		}
		if _, err := db.ExecContext(bg, fmt.Sprintf(`DROP OWNED BY "%s"`, owner)); err != nil {
			t.Errorf("drop owned by stock owner: %v", err)
		}
		if _, err := db.ExecContext(bg, fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, owner)); err != nil {
			t.Errorf("drop stock owner: %v", err)
		}
	})
	for _, stmt := range []string{
		fmt.Sprintf(`ALTER SCHEMA inventory OWNER TO "%s"`, owner),
		fmt.Sprintf(`ALTER TABLE inventory.categories OWNER TO "%s"`, owner),
		fmt.Sprintf(`ALTER TABLE inventory.locations OWNER TO "%s"`, owner),
		fmt.Sprintf(`ALTER TABLE inventory.items OWNER TO "%s"`, owner),
		fmt.Sprintf(`ALTER TABLE inventory.stock_movements OWNER TO "%s"`, owner),
	} {
		mustExecStock(t, ctx, db, stmt)
	}

	// Run the Up section on one dedicated connection, as the owner, inside one
	// transaction the way goose runs a migration. SET ROLE is transaction-scoped
	// on rollback, so a failing statement cannot leave the role set.
	statements := gooseSectionStatements(t, stockBalancesMigration, "Up")
	if len(statements) == 0 {
		t.Fatal("no Up statements parsed from 00047")
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, owner)); err != nil {
		_ = tx.Rollback()
		t.Fatalf("set role %s: %v", owner, err)
	}
	for _, stmt := range statements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			_ = tx.Rollback()
			t.Fatalf("00047 Up as %s failed on %q: %v", owner, firstLine(stmt), err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit 00047 Up as %s: %v", owner, err)
	}
	if _, err := conn.ExecContext(ctx, `RESET ROLE`); err != nil {
		t.Fatalf("reset role: %v", err)
	}
	// The test pool holds one connection, so the dedicated connection goes back
	// to the pool before the assertions query through db.
	_ = conn.Close()

	var tableOwner string
	if err := db.QueryRowContext(ctx, `SELECT tableowner FROM pg_tables WHERE schemaname='inventory' AND tablename='stock_balances'`).Scan(&tableOwner); err != nil {
		t.Fatal(err)
	}
	if tableOwner != owner {
		t.Fatalf("stock_balances owner = %q, want the non-superuser owner %q", tableOwner, owner)
	}

	assertNoStockDrift(t, ctx, db, "after backfill")
	assertStockBalance(t, ctx, db, "org A item1/loc1", orgA, fa.item1, fa.loc1, "12.000")
	assertStockBalance(t, ctx, db, "org A item1/loc2 zero-net", orgA, fa.item1, fa.loc2, "0.000")
	assertStockBalance(t, ctx, db, "org A item2/loc1", orgA, fa.item2, fa.loc1, "7.000")
	assertStockBalance(t, ctx, db, "org B item1/loc1", orgB, fb.item1, fb.loc1, "2.000")

	var rowsA, rowsB int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_balances WHERE org_id=$1`, orgA).Scan(&rowsA); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_balances WHERE org_id=$1`, orgB).Scan(&rowsB); err != nil {
		t.Fatal(err)
	}
	if rowsA != 3 || rowsB != 1 {
		t.Fatalf("balance rows: org A = %d (want 3, zero-net pair included), org B = %d (want 1)", rowsA, rowsB)
	}
}

// TestStockBalancesTriggerKeepsBalancesExact applies inserts, a delete, a
// quantity update, a location update and a truncate to the ledger after 00047,
// and checks the balances and the drift check after each step.
func TestStockBalancesTriggerKeepsBalancesExact(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 47); err != nil {
		t.Fatalf("apply migrations up to 47: %v", err)
	}
	f := seedStockFixture(t, ctx, db, testutil.OrgID)
	base := time.Date(2026, 2, 1, 8, 0, 0, 0, time.UTC)

	// Inserts: item1 at loc1 gets +10, +5 and -3; a transfer moves -4 out of
	// loc1 and +4 into loc2.
	insertMovement(t, ctx, db, f.org, f.item1, f.loc1, "10", base)
	m2 := insertMovement(t, ctx, db, f.org, f.item1, f.loc1, "5", base.Add(time.Hour))
	m3 := insertMovement(t, ctx, db, f.org, f.item1, f.loc1, "-3", base.Add(2*time.Hour))
	insertMovement(t, ctx, db, f.org, f.item1, f.loc1, "-4", base.Add(3*time.Hour))
	m5 := insertMovement(t, ctx, db, f.org, f.item1, f.loc2, "4", base.Add(3*time.Hour))
	assertNoStockDrift(t, ctx, db, "after inserts")
	assertStockBalance(t, ctx, db, "loc1 after inserts", f.org, f.item1, f.loc1, "8.000")
	assertStockBalance(t, ctx, db, "loc2 after inserts", f.org, f.item1, f.loc2, "4.000")

	// Delete the +5 row: loc1 becomes 3.
	mustExecStock(t, ctx, db, `DELETE FROM inventory.stock_movements WHERE id=$1`, m2)
	assertNoStockDrift(t, ctx, db, "after delete")
	assertStockBalance(t, ctx, db, "loc1 after delete", f.org, f.item1, f.loc1, "3.000")

	// Change the -3 row to -2: loc1 becomes 4.
	mustExecStock(t, ctx, db, `UPDATE inventory.stock_movements SET quantity=-2 WHERE id=$1`, m3)
	assertNoStockDrift(t, ctx, db, "after quantity update")
	assertStockBalance(t, ctx, db, "loc1 after quantity update", f.org, f.item1, f.loc1, "4.000")

	// Move the +4 row from loc2 to loc3. loc2 has no movements left, so its row
	// goes; loc3 gets 4.
	mustExecStock(t, ctx, db, `UPDATE inventory.stock_movements SET location_id=$2 WHERE id=$1`, m5, f.loc3)
	assertNoStockDrift(t, ctx, db, "after location update")
	assertNoStockBalance(t, ctx, db, "loc2 after location update", f.org, f.item1, f.loc2)
	assertStockBalance(t, ctx, db, "loc3 after location update", f.org, f.item1, f.loc3, "4.000")

	// A zero-net pair keeps its row with quantity 0.
	insertMovement(t, ctx, db, f.org, f.item2, f.loc1, "1", base.Add(4*time.Hour))
	insertMovement(t, ctx, db, f.org, f.item2, f.loc1, "-1", base.Add(5*time.Hour))
	assertNoStockDrift(t, ctx, db, "after zero-net pair")
	assertStockBalance(t, ctx, db, "item2 loc1 zero-net", f.org, f.item2, f.loc1, "0.000")

	// TRUNCATE on the ledger clears the balances. No foreign key references
	// inventory.stock_movements, so the truncate is not blocked.
	mustExecStock(t, ctx, db, `TRUNCATE inventory.stock_movements`)
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_balances`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("balances after truncate = %d rows, want 0", n)
	}
}

// TestStockBalancesDownThenUpRebuildsIdentically rolls 00047 back and forward
// again. The ledger rows survive the Down, and the Up rebuilds the same balance
// rows from them.
func TestStockBalancesDownThenUpRebuildsIdentically(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 47); err != nil {
		t.Fatalf("apply migrations up to 47: %v", err)
	}
	orgA, orgB := uuid.New(), uuid.New()
	fa := seedStockFixture(t, ctx, db, orgA)
	fb := seedStockFixture(t, ctx, db, orgB)
	base := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc1, "6", base)
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc1, "-1.5", base.Add(time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc2, "3", base.Add(2*time.Hour))
	insertMovement(t, ctx, db, orgA, fa.item1, fa.loc2, "-3", base.Add(3*time.Hour))
	insertMovement(t, ctx, db, orgB, fb.item2, fb.loc3, "9", base.Add(4*time.Hour))

	before := stockBalanceSnapshot(t, ctx, db)
	if len(before) == 0 {
		t.Fatal("no balances before Down")
	}
	var ledgerBefore int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_movements`).Scan(&ledgerBefore); err != nil {
		t.Fatal(err)
	}

	if err := goose.DownTo(db, ".", 46); err != nil {
		t.Fatalf("roll back 00047: %v", err)
	}
	if n := relationCount(t, ctx, db, "inventory.stock_balances"); n != 0 {
		t.Fatalf("stock_balances exists after Down")
	}
	var triggers int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_trigger WHERE tgname IN ('stock_movements_apply_balance','stock_movements_clear_balances') AND NOT tgisinternal`).Scan(&triggers); err != nil {
		t.Fatal(err)
	}
	if triggers != 0 {
		t.Fatalf("%d balance triggers remain after Down", triggers)
	}
	var ledgerAfterDown int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_movements`).Scan(&ledgerAfterDown); err != nil {
		t.Fatal(err)
	}
	if ledgerAfterDown != ledgerBefore {
		t.Fatalf("ledger rows after Down = %d, want %d", ledgerAfterDown, ledgerBefore)
	}

	if err := goose.UpTo(db, ".", 47); err != nil {
		t.Fatalf("re-apply 00047: %v", err)
	}
	after := stockBalanceSnapshot(t, ctx, db)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("balances after Down+Up differ:\nbefore: %v\nafter:  %v", before, after)
	}
	assertNoStockDrift(t, ctx, db, "after Down+Up")
}

// TestStockBalanceTriggerRunsForRuntimeRole proves the ledger trigger keeps the
// balances exact when the runtime role writes the ledger, and that the runtime
// role can read the balances but cannot write them.
func TestStockBalanceTriggerRunsForRuntimeRole(t *testing.T) {
	role := "falak_balance_it_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	db := testutil.OpenPostgresWithRuntimeParams(t, map[string]string{
		"falak.app_role":       role,
		"falak.default_org_id": testutil.OrgID.String(),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// The role exists before the migrations run, so 00047 grants it SELECT on
	// the balances and revokes its write rights. The cleanup order follows the
	// runtime role test.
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
		t.Fatalf("apply migrations: %v", err)
	}
	org := testutil.OrgID
	f := seedStockFixture(t, ctx, db, org)
	base := time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)

	// The pool may hand this connection to later queries, so the role and the
	// organization setting are reset before it goes back to the pool.
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	release := func() {
		bg := context.Background()
		_, _ = conn.ExecContext(bg, `RESET ROLE`)
		_, _ = conn.ExecContext(bg, `RESET app.org_id`)
		_ = conn.Close()
	}
	defer release()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatalf("set runtime role: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `SELECT set_config('app.org_id', $1, false)`, org.String()); err != nil {
		t.Fatalf("set app.org_id: %v", err)
	}

	// The runtime role writes two ledger rows. The trigger runs as the owner and
	// applies both to the balance: 7.250 - 2.125 = 5.125.
	if _, err := conn.ExecContext(ctx, `INSERT INTO inventory.stock_movements(id,org_id,item_id,location_id,movement_type,quantity,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,$4,'INBOUND',$5::numeric,'balance-test','Balance Test',$6)`,
		uuid.New(), org, f.item1, f.loc1, "7.250", base); err != nil {
		t.Fatalf("insert inbound movement as runtime role: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO inventory.stock_movements(id,org_id,item_id,location_id,movement_type,quantity,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,$4,'OUTBOUND',$5::numeric,'balance-test','Balance Test',$6)`,
		uuid.New(), org, f.item1, f.loc1, "-2.125", base.Add(time.Hour)); err != nil {
		t.Fatalf("insert outbound movement as runtime role: %v", err)
	}

	var seen string
	if err := conn.QueryRowContext(ctx, `SELECT quantity::text FROM inventory.stock_balances WHERE org_id=$1 AND item_id=$2 AND location_id=$3`,
		org, f.item1, f.loc1).Scan(&seen); err != nil {
		t.Fatalf("read balance as runtime role: %v", err)
	}
	if seen != "5.125" {
		t.Fatalf("balance as runtime role = %s, want 5.125", seen)
	}

	// Direct writes to the balances are refused for the runtime role.
	assertInsufficientPrivilege(ctx, t, conn, fmt.Sprintf(
		`INSERT INTO inventory.stock_balances(org_id,item_id,location_id,quantity,last_movement_at) VALUES ('%s','%s','%s',1,now())`,
		org, f.item2, f.loc2))
	assertInsufficientPrivilege(ctx, t, conn, fmt.Sprintf(
		`UPDATE inventory.stock_balances SET quantity=0 WHERE org_id='%s' AND item_id='%s' AND location_id='%s'`,
		org, f.item1, f.loc1))

	// Release the single pooled connection before the superuser checks run.
	release()
	assertStockBalance(t, ctx, db, "item1/loc1 after runtime role writes", org, f.item1, f.loc1, "5.125")
	assertNoStockDrift(t, ctx, db, "after runtime role writes")
}

// relationCount returns 1 when the relation exists, 0 otherwise.
func relationCount(t *testing.T, ctx context.Context, db *sql.DB, name string) int {
	t.Helper()
	var regclass sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT to_regclass($1)::text`, name).Scan(&regclass); err != nil {
		t.Fatal(err)
	}
	if regclass.Valid {
		return 1
	}
	return 0
}
