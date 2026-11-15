package receipts

import (
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

func historyTestReceipt() Receipt {
	title := "paper towels"
	quantity := "2.250000"
	unit := "kg"
	dueOn := "2026-11-20"
	payer := "A1111111-1111-1111-1111-111111111111"
	receiver := "b2222222-2222-2222-2222-222222222222"
	return Receipt{
		ID:             "d3333333-3333-3333-3333-333333333333",
		Title:          &title,
		CategoryID:     "C1111111-1111-1111-1111-111111111111",
		EnteredAmount:  "125.50000000",
		Quantity:       &quantity,
		QuantityUnit:   &unit,
		PurchaseAt:     time.Date(2026, 10, 10, 2, 30, 0, 0, time.UTC),
		DueOn:          &dueOn,
		PayerAccountID: &payer,
		ReceiverID:     &receiver,
		Lines: []ReceiptLine{{
			Description: "line", Quantity: 2, UnitPrice: 3, TotalPrice: 0,
		}},
	}
}

func TestSnapshotNormalizesEquivalentValues(t *testing.T) {
	stored := historyTestReceipt()
	written := historyTestReceipt()
	written.EnteredAmount = "125.5"
	upper := "A1111111-1111-1111-1111-111111111111"
	written.PayerAccountID = &upper
	written.CategoryID = "c1111111-1111-1111-1111-111111111111"
	written.Lines[0].TotalPrice = 6
	written.Lines[0].Extras = nil

	before, err := snapshotOf(stored).asMap()
	if err != nil {
		t.Fatal(err)
	}
	after, err := snapshotOf(written).asMap()
	if err != nil {
		t.Fatal(err)
	}
	if changes := revisions.Diff(before, after); len(changes) != 0 {
		t.Fatalf("equivalent values produced changes: %+v", changes)
	}
	if before["amount"] != "125.5" {
		t.Fatalf("amount = %v, want trimmed 125.5", before["amount"])
	}
	if before["extras"] == nil {
		t.Fatal("extras must be an empty object, not null")
	}
}

func TestSnapshotDiffReportsChangedField(t *testing.T) {
	stored := historyTestReceipt()
	edited := historyTestReceipt()
	notes := "edited"
	edited.Notes = &notes
	before, err := snapshotOf(stored).asMap()
	if err != nil {
		t.Fatal(err)
	}
	after, err := snapshotOf(edited).asMap()
	if err != nil {
		t.Fatal(err)
	}
	changes := revisions.Diff(before, after)
	if len(changes) != 1 || changes[0].Field != "notes" || changes[0].After != "edited" {
		t.Fatalf("changes = %+v, want one notes change", changes)
	}
}

func TestUpdateFromSnapshotSetsEveryEditableField(t *testing.T) {
	snapshot, err := snapshotOf(historyTestReceipt()).asMap()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := snapshotFromMap(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	update, err := updateFromSnapshot(restored)
	if err != nil {
		t.Fatal(err)
	}
	if update.EnteredAmount != "125.5" || update.AmountMinorUnits != "1255" {
		t.Fatalf("amount = %q minor = %q", update.EnteredAmount, update.AmountMinorUnits)
	}
	if !update.SetDueOn || update.DueOn == nil || update.DueOn.Format("2006-01-02") != "2026-11-20" {
		t.Fatalf("due_on not restored: %+v", update.DueOn)
	}
	if !update.SetPayerAccount || update.PayerAccountID == nil || !update.SetReceiverID || update.ReceiverID == nil {
		t.Fatal("payer and receiver must be set on a restore")
	}
	if !update.SetExtras || !update.SetLines || len(update.Lines) != 1 || update.Lines[0].TotalPrice != 6 {
		t.Fatalf("lines not restored: %+v", update.Lines)
	}
}

func TestUpdateFromSnapshotRejectsMalformedAmount(t *testing.T) {
	snapshot, err := snapshotOf(historyTestReceipt()).asMap()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := snapshotFromMap(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	restored.Amount = "12.3456789"
	if _, err := updateFromSnapshot(restored); err == nil {
		t.Fatal("a fractional rial amount must not restore")
	}
}
