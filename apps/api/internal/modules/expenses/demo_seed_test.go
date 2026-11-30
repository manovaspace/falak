package expenses

import (
	"context"
	"database/sql"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestSeedDemoExpensesIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SeedDemoExpenses(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first := demoSeedSnapshot(ctx, t, db)
	wantExpenseIDs := make([]string, 0, len(demoExpenses))
	for _, item := range demoAllSeededExpenses() {
		wantExpenseIDs = append(wantExpenseIDs, demoSeedID("expense", item.key).String())
	}
	sort.Strings(wantExpenseIDs)
	if !reflect.DeepEqual(first.expenses, wantExpenseIDs) {
		t.Fatalf("expense IDs = %d rows, want the stable demo IDs of %d rows", len(first.expenses), len(wantExpenseIDs))
	}
	wantPayments := 0
	for _, item := range demoAllSeededExpenses() {
		wantPayments += len(item.payments)
	}
	if got := len(first.payments); got != wantPayments {
		t.Fatalf("payments = %d, want %d", got, wantPayments)
	}
	if !reflect.DeepEqual(first.subjects, []string{demoSeedSubject, demoFinanceSubject}) {
		t.Fatalf("seed subjects = %v, want %q and %q", first.subjects, demoSeedSubject, demoFinanceSubject)
	}
	for subject, wantName := range map[string]string{
		demoSeedSubject:    demoSeedSubjectName,
		demoFinanceSubject: demoFinanceSubjectName,
	} {
		var subjectName string
		if err := db.QueryRowContext(ctx, `SELECT display_name FROM access_subjects WHERE subject_id=$1`, subject).Scan(&subjectName); err != nil {
			t.Fatalf("read seed subject: %v", err)
		}
		if subjectName != wantName {
			t.Fatalf("subject %s display name = %q, want %q", subject, subjectName, wantName)
		}
	}

	if err := SeedDemoExpenses(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if second := demoSeedSnapshot(ctx, t, db); !reflect.DeepEqual(second, first) {
		t.Fatalf("second seed changed rows:\nbefore %+v\nafter  %+v", first, second)
	}
}

// demoAllSeededExpenses returns the pinned cases followed by the report
// corpus, in the order the seed inserts them.
func demoAllSeededExpenses() []demoExpenseCase {
	all := make([]demoExpenseCase, 0, len(demoExpenses)+380)
	all = append(all, demoExpenses...)
	return append(all, demoCorpusExpenses()...)
}

// TestSeedDemoExpensesCorpusIsDeterministic pins the generator: building the
// corpus twice must produce identical rows, and the corpus must be a year of
// data, not a handful of samples.
func TestSeedDemoExpensesCorpusIsDeterministic(t *testing.T) {
	first := demoCorpusExpenses()
	second := demoCorpusExpenses()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("two corpus builds differ: %d vs %d rows", len(first), len(second))
	}
	if len(first) < 300 {
		t.Fatalf("corpus rows = %d, want at least 300 for the finance reports", len(first))
	}
	payments := 0
	for _, item := range first {
		payments += len(item.payments)
		if item.total == "" || item.title == "" || item.category == "" {
			t.Fatalf("corpus row %q is incomplete", item.key)
		}
	}
	if payments < 300 {
		t.Fatalf("corpus payments = %d, want at least 300", payments)
	}
}

// TestSeedDemoExpensesCorpusCoversReportCases seeds a database once and
// verifies the corpus from the tables: a year of calendar months, every
// category, every payment method, the rare ledger shapes the charts and
// screens must render, and the reference lists the payee reports read.
func TestSeedDemoExpensesCorpusCoversReportCases(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SeedDemoExpenses(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("seed: %v", err)
	}
	all := demoAllSeededExpenses()

	demoSeedCount(t, db, "expenses", len(all))
	wantPayments := 0
	for _, item := range all {
		wantPayments += len(item.payments)
	}
	demoSeedCount(t, db, "payments", wantPayments)
	demoSeedCount(t, db, "payment_allocations", wantPayments)
	demoSeedCountAtLeast(t, db, `SELECT count(DISTINCT to_char(purchase_at AT TIME ZONE 'Asia/Tehran', 'YYYY-MM')) FROM expenses`, 12, "purchase months")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses WHERE quantity IS NOT NULL`, 150, "expenses with a quantity")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses WHERE provider_id IS NOT NULL`, 150, "expenses with a provider")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses WHERE account_id IS NOT NULL`, 80, "expenses with a account account")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM payments WHERE voided_at IS NOT NULL`, 2, "voided payments")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM providers`, 8, "providers")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM accounts`, 3, "accounts")

	// Every category and every payment method is in use.
	demoSeedCountExact(t, db, `SELECT count(DISTINCT c.slug) FROM expenses e JOIN expense_categories c ON c.id = e.category_id`, 6, "categories in use")
	demoSeedCountExact(t, db, `SELECT count(DISTINCT method) FROM payments WHERE voided_at IS NULL`, 5, "payment methods in use")

	// The payment states and the overdue flags the finance screens render.
	openSum := `(SELECT coalesce(sum(pa.amount_minor_units), 0) FROM payment_allocations pa JOIN payments p ON p.id = pa.payment_id WHERE pa.entry_id = e.id AND p.voided_at IS NULL)`
	today := `(now() AT TIME ZONE 'Asia/Tehran')::date`
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE `+openSum+` >= e.amount_minor_units`, 200, "fully paid expenses")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE `+openSum+` > 0 AND `+openSum+` < e.amount_minor_units`, 40, "partially paid expenses")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE `+openSum+` = 0`, 40, "unpaid expenses")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE e.due_on IS NOT NULL AND e.due_on < `+today+` AND `+openSum+` < e.amount_minor_units`, 3, "overdue expenses")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE e.due_on IS NOT NULL AND e.due_on > `+today+` AND `+openSum+` = 0`, 3, "unpaid expenses due in the future")
	demoSeedCountAtLeast(t, db, `SELECT count(*) FROM expenses e WHERE e.due_on IS NOT NULL AND e.due_on = `+today, 1, "expenses due today")
}

// demoSeedCount asserts the seeded row count of one table.
func demoSeedCount(t *testing.T, db *sql.DB, table string, want int) {
	t.Helper()
	demoSeedCountExact(t, db, "SELECT count(*) FROM "+table, want, table+" rows")
}

func demoSeedCountExact(t *testing.T, db *sql.DB, query string, want int, what string) {
	t.Helper()
	var got int
	if err := db.QueryRowContext(context.Background(), query).Scan(&got); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if got != want {
		t.Fatalf("%s = %d, want %d", what, got, want)
	}
}

func demoSeedCountAtLeast(t *testing.T, db *sql.DB, query string, want int, what string) {
	t.Helper()
	var got int
	if err := db.QueryRowContext(context.Background(), query).Scan(&got); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if got < want {
		t.Fatalf("%s = %d, want at least %d", what, got, want)
	}
}

func TestSeedDemoExpensesCoversPaymentStates(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SeedDemoExpenses(ctx, db, identity.NewClient(identity.NewPostgresAccessStore(db))); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// The states the expenses screens render, pinned by key. Due dates are
	// offsets from the purchase day, so the assertion does not depend on the
	// test day.
	cases := []struct {
		key                             string
		purchaseDay                     int
		entered, minor, paid, remaining string
		status                          string
		dueOffset                       *int
		overdue                         bool
		payments                        int
	}{
		{"paid", 8, "4500000", "45000000", "45000000", "0", statusPaid, nil, false, 1},
		{"unpaid", 2, "10000000", "100000000", "0", "100000000", statusUnpaid, demoDayOffset(7), false, 0},
		{"partial", 12, "10000000", "100000000", "30000000", "70000000", statusPartial, demoDayOffset(14), false, 2},
		{"overdue", 20, "6000000", "60000000", "24000000", "36000000", statusPartial, demoDayOffset(-5), true, 1},
	}
	for _, want := range cases {
		item, _, err := loadExpense(ctx, db, demoSeedID("expense", want.key).String())
		if err != nil {
			t.Fatalf("%s: load: %v", want.key, err)
		}
		if trimDecimalZeros(item.EnteredAmount) != want.entered || item.AmountMinorUnits != want.minor {
			t.Errorf("%s total = %q / %q, want %q / %q", want.key, item.EnteredAmount, item.AmountMinorUnits, want.entered, want.minor)
		}
		if item.PaidMinorUnits != want.paid || item.RemainingMinorUnits != want.remaining {
			t.Errorf("%s paid/remaining = %q / %q, want %q / %q", want.key, item.PaidMinorUnits, item.RemainingMinorUnits, want.paid, want.remaining)
		}
		if item.Status != want.status || item.IsOverdue != want.overdue {
			t.Errorf("%s status/overdue = %q / %v, want %q / %v", want.key, item.Status, item.IsOverdue, want.status, want.overdue)
		}
		if len(item.Payments) != want.payments {
			t.Errorf("%s payments = %d, want %d", want.key, len(item.Payments), want.payments)
		}
		wantDue := ""
		if want.dueOffset != nil {
			if err := db.QueryRowContext(ctx, `SELECT (((now() AT TIME ZONE 'Asia/Tehran')::date - $1::int) + $2::int)::text`, want.purchaseDay, *want.dueOffset).Scan(&wantDue); err != nil {
				t.Fatalf("%s: expected due date: %v", want.key, err)
			}
		}
		gotDue := ""
		if item.DueOn != nil {
			gotDue = *item.DueOn
		}
		if gotDue != wantDue {
			t.Errorf("%s due_on = %q, want %q", want.key, gotDue, wantDue)
		}
	}
}

type demoSeedRows struct {
	expenses, payments, subjects []string
}

// demoSeedSnapshot records the demo rows by ID so a second seed can be compared
// with the first without depending on row order.
func demoSeedSnapshot(ctx context.Context, t *testing.T, db *sql.DB) demoSeedRows {
	t.Helper()
	return demoSeedRows{
		expenses: demoSeedColumn(ctx, t, db, `SELECT id::text FROM expenses ORDER BY id`),
		payments: demoSeedColumn(ctx, t, db, `SELECT id::text FROM payments ORDER BY id`),
		subjects: demoSeedColumn(ctx, t, db, `SELECT subject_id FROM access_subjects WHERE subject_id LIKE 'seed-%' ORDER BY subject_id`),
	}
}

func demoSeedColumn(ctx context.Context, t *testing.T, db *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer func() { _ = rows.Close() }()
	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("scan %q: %v", query, err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows %q: %v", query, err)
	}
	return values
}

// trimDecimalZeros compares an entered numeric with the values the cases use;
// the column renders at its declared scale, so "4500000" reads back with
// trailing zeros.
func trimDecimalZeros(value string) string {
	value = strings.TrimRight(value, "0")
	return strings.TrimSuffix(value, ".")
}
