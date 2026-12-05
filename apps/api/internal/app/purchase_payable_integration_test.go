package app

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestShortReceiveTakesShortfallOffPayable covers #674: a bill line received below its billed
// quantity owes the supplier the received quantity times the bill unit price. The bill total
// stays as billed, and the payable returns to the full total once the receive completes.
func TestShortReceiveTakesShortfallOffPayable(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	// 50 billed at 240 is 12000. The receive is still pending, so the payable is the total.
	f.bill(expense, line, item, 50, 240, expenses.ReceiveAllocation{Index: 0, LocationID: f.location.String(), Quantity: 30})
	f.requirePayable(expense, "0", "12000", "12000")

	// 30 of 50 received: 20 short at 240 is 4800 off the payable, leaving 7200.
	f.apply(f.billFirstRecorded(expense, line, 0, uuid.New()))
	f.requirePayable(expense, "4800", "12000", "7200")

	// The second receive completes the quantity; the reduction returns to zero.
	second := uuid.New()
	f.apply(f.receiveFirst(second, time.Now().UTC(), purchaseReceiveLine{item: item, quantity: "20"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{second}, purchaseUploader); err != nil {
		t.Fatalf("link second receive: %v", err)
	}
	f.requirePayable(expense, "0", "12000", "12000")
}

// requirePayable checks the stored reduction and the derived amounts of one bill.
func (f purchaseFixture) requirePayable(expense uuid.UUID, wantReduction, wantTotal, wantRemaining string) {
	f.t.Helper()
	var reduction string
	if err := f.db.QueryRowContext(f.ctx, `SELECT payable_reduction_minor_units::text FROM expenses.expenses WHERE org_id=$1 AND id=$2`,
		testutil.OrgID, expense).Scan(&reduction); err != nil {
		f.t.Fatalf("read reduction: %v", err)
	}
	if reduction != wantReduction {
		f.t.Fatalf("payable reduction = %s, want %s", reduction, wantReduction)
	}
	got, err := f.store.Entry(f.ctx, expense.String())
	if err != nil {
		f.t.Fatalf("read bill: %v", err)
	}
	if got.AmountMinorUnits != wantTotal || got.AmountRemainingUnits != wantRemaining {
		f.t.Fatalf("bill total = %s remaining = %s, want %s and %s", got.AmountMinorUnits, got.AmountRemainingUnits, wantTotal, wantRemaining)
	}
}
