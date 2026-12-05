package expenses

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestBillJournalFollowsPayableReduction checks manovaspace/falak#693 on the Fryto fixture:
// the journal of a bill carries the payable (total less the received shortfall), and every
// move of the shortfall re-posts it. After each step the bill has one live posting, the net
// of account 2101 over the bill's journal equals total minus reduction, every entry balances,
// and the generation moves once per real change. The steps reduce, reduce again, return to
// zero, pass the total (the payable is then zero), and void the bill.
func TestBillJournalFollowsPayableReduction(t *testing.T) {
	db := testutil.OpenPostgres(t)
	env := seedFrytoTestEnv(t, db)
	store := env.expStore.WithLedgerReposter(NewLedgerJournalReposter())
	orgID := testutil.OrgID
	ctx := tenancy.WithOrg(context.Background(), orgID)

	var billID uuid.UUID
	var total int64
	if err := db.QueryRowContext(ctx, `
SELECT e.id, e.amount_minor_units::bigint
FROM expenses.expenses e
JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
WHERE e.org_id = $1 AND e.type = 'out' AND e.record_status = 'posted'
  AND e.counterparty_party_id IS NOT NULL AND c.nature::text = 'cost_of_sales'
  AND e.amount_minor_units > 1000
  AND NOT EXISTS (SELECT 1 FROM expenses.payment_allocations pa WHERE pa.entry_id = e.id)
ORDER BY e.id LIMIT 1`, orgID).Scan(&billID, &total); err != nil {
		t.Fatalf("find posted bill: %v", err)
	}
	var generation int32
	if err := db.QueryRowContext(ctx, `SELECT payable_ledger_generation FROM expenses.expenses WHERE org_id=$1 AND id=$2`,
		orgID, billID).Scan(&generation); err != nil {
		t.Fatal(err)
	}

	setReduction := func(t *testing.T, reduction int64) {
		t.Helper()
		tx, err := database.BeginTx(ctx, db, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.applyPayableReductionTx(ctx, tx, orgID, billID, reduction); err != nil {
			_ = tx.Rollback()
			t.Fatalf("apply reduction %d: %v", reduction, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	check := func(t *testing.T, step string, reduction int64, changed bool) {
		t.Helper()
		stored := reduction
		if stored > total {
			stored = total
		}
		wantPayable := total - stored
		var live int
		if err := db.QueryRowContext(ctx, `
SELECT count(*) FROM ledger.journal_entries j
WHERE j.org_id = $1 AND j.source_type = 'expense_entry' AND j.source_id = $2
  AND NOT EXISTS (SELECT 1 FROM ledger.journal_entries r WHERE r.org_id = j.org_id AND r.reverses_entry_id = j.id)`,
			orgID, billID).Scan(&live); err != nil {
			t.Fatal(err)
		}
		wantLive := 1
		if wantPayable == 0 {
			wantLive = 0
		}
		if live != wantLive {
			t.Fatalf("%s: live postings = %d, want %d", step, live, wantLive)
		}
		var net int64
		if err := db.QueryRowContext(ctx, `
SELECT COALESCE(SUM(CASE WHEN l.side = 'credit' THEN l.amount_minor ELSE -l.amount_minor END), 0)::bigint
FROM ledger.journal_lines l
JOIN ledger.journal_entries j ON j.org_id = l.org_id AND j.id = l.entry_id
WHERE l.org_id = $1 AND l.account_code = '2101' AND j.source_id = $2
  AND j.source_type IN ('expense_entry', 'expense_entry_reversal')`, orgID, billID).Scan(&net); err != nil {
			t.Fatal(err)
		}
		if net != wantPayable {
			t.Fatalf("%s: 2101 net on the bill = %d, want total %d minus reduction = %d", step, net, total, wantPayable)
		}
		var unbalanced int
		if err := db.QueryRowContext(ctx, `
SELECT count(*) FROM (
  SELECT j.id FROM ledger.journal_entries j
  JOIN ledger.journal_lines l ON l.org_id = j.org_id AND l.entry_id = j.id
  WHERE j.org_id = $1 AND j.source_id = $2
  GROUP BY j.id
  HAVING SUM(CASE WHEN l.side = 'debit' THEN l.amount_minor ELSE -l.amount_minor END) <> 0) x`,
			orgID, billID).Scan(&unbalanced); err != nil {
			t.Fatal(err)
		}
		if unbalanced != 0 {
			t.Fatalf("%s: %d unbalanced journal entries for the bill", step, unbalanced)
		}
		var gotGeneration int32
		if err := db.QueryRowContext(ctx, `SELECT payable_ledger_generation FROM expenses.expenses WHERE org_id=$1 AND id=$2`,
			orgID, billID).Scan(&gotGeneration); err != nil {
			t.Fatal(err)
		}
		if changed {
			generation++
		}
		if gotGeneration != generation {
			t.Fatalf("%s: generation = %d, want %d", step, gotGeneration, generation)
		}
	}

	steps := []struct {
		name      string
		reduction int64
	}{
		{"reduce", total / 3},
		{"reduce again", total / 2},
		{"return to zero", 0},
		{"past the total", total + 500},
		{"back to zero", 0},
	}
	for _, step := range steps {
		setReduction(t, step.reduction)
		check(t, step.name, step.reduction, true)
	}

	// The same value again changes nothing: no re-post, no generation move.
	setReduction(t, 0)
	check(t, "same value", 0, false)

	// A void reverses the live posting; the payable of a voided bill is zero.
	if err := store.VoidExpense(ctx, VoidExpenseInput{ID: billID, Actor: "payable-test"}); err != nil {
		t.Fatalf("void bill: %v", err)
	}
	var live int
	if err := db.QueryRowContext(ctx, `
SELECT count(*) FROM ledger.journal_entries j
WHERE j.org_id = $1 AND j.source_type = 'expense_entry' AND j.source_id = $2
  AND NOT EXISTS (SELECT 1 FROM ledger.journal_entries r WHERE r.org_id = j.org_id AND r.reverses_entry_id = j.id)`,
		orgID, billID).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != 0 {
		t.Fatalf("void: live postings = %d, want 0", live)
	}
}
