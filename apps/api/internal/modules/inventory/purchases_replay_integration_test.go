package inventory

import (
	"database/sql"
	"testing"

	"github.com/google/uuid"
)

// countRows runs one count query and fails the test when it does not return a count.
func countRows(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return n
}

// purchaseCounts is every row count a finance purchase delivery can change. A
// replay is compared against the same set of counts, so a stray write in any table
// shows up.
type purchaseCounts struct {
	inbox, batches, activeLinks, inactiveLinks, tombstones, stock, recorded, refused int
}

func (f receiveFixture) purchaseCounts(expenseID, lineID uuid.UUID) purchaseCounts {
	f.t.Helper()
	return purchaseCounts{
		inbox:         countRows(f.t, f.db, `SELECT count(*) FROM inventory.processed_events WHERE org_id=$1`, testOrg),
		batches:       countRows(f.t, f.db, `SELECT count(*) FROM inventory.inventory_movement_batches WHERE org_id=$1`, testOrg),
		activeLinks:   f.linkCount(lineID, true),
		inactiveLinks: f.linkCount(lineID, false),
		tombstones:    countRows(f.t, f.db, `SELECT count(*) FROM inventory.voided_purchase_lines WHERE org_id=$1 AND expense_id=$2`, testOrg, expenseID),
		stock:         f.stockRows(),
		recorded:      f.subjectRows(SubjectReceiveRecorded, expenseID),
		refused:       f.subjectRows(SubjectReceiveRefused, expenseID),
	}
}

// withoutInbox clears the inbox count, which a new envelope id legitimately raises.
func (c purchaseCounts) withoutInbox() purchaseCounts {
	c.inbox = 0
	return c
}

// TestBillFirstSameEnvelopeTwiceChangesNoRowCount: one finance.purchase.posted
// envelope with an accepted and a refused allocation is delivered twice. The second
// delivery stops at the inbox claim, so no count moves. The same allocations under
// a new envelope id claim the inbox and still write nothing else.
func TestBillFirstSameEnvelopeTwiceChangesNoRowCount(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	before := f.purchaseCounts(expenseID, lineID)
	env := f.purchaseEnvelope(expenseID, lineID,
		alloc(0, f.item, f.shelf, "4"),
		alloc(1, f.item, f.cold, "6"), // ambient item in the cold room: storage mismatch
	)

	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("first delivery: %v", err)
	}
	first := f.purchaseCounts(expenseID, lineID)
	if first.inbox != before.inbox+1 || first.batches != before.batches+1 || first.activeLinks != 1 ||
		first.recorded != before.recorded+1 || first.refused != before.refused+1 {
		t.Fatalf("counts after first delivery = %+v, before = %+v", first, before)
	}

	if err := f.store.ApplyPurchaseEvent(f.ctx, env); err != nil {
		t.Fatalf("second delivery of the same envelope: %v", err)
	}
	if got := f.purchaseCounts(expenseID, lineID); got != first {
		t.Fatalf("counts after same-envelope replay = %+v, want %+v", got, first)
	}

	again := f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "4"), alloc(1, f.item, f.cold, "6"))
	if err := f.store.ApplyPurchaseEvent(f.ctx, again); err != nil {
		t.Fatalf("replay under a new envelope id: %v", err)
	}
	got := f.purchaseCounts(expenseID, lineID)
	if got.inbox != first.inbox+1 || got.withoutInbox() != first.withoutInbox() {
		t.Fatalf("counts after new-id replay = %+v, want %+v with inbox +1", got, first)
	}
}

// TestBillFirstVoidSameEnvelopeTwiceChangesNoRowCount: a posted bill line is voided,
// then the same void envelope is delivered twice. The tombstone, the released link
// and the stock stay as the first delivery left them.
func TestBillFirstVoidSameEnvelopeTwiceChangesNoRowCount(t *testing.T) {
	f := newReceiveFixture(t)
	expenseID, lineID := uuid.New(), uuid.New()
	if err := f.store.ApplyPurchaseEvent(f.ctx, f.purchaseEnvelope(expenseID, lineID, alloc(0, f.item, f.shelf, "7"))); err != nil {
		t.Fatalf("apply posted: %v", err)
	}
	void := f.voidEnvelope(expenseID, lineID)
	if err := f.store.ApplyPurchaseEvent(f.ctx, void); err != nil {
		t.Fatalf("first void delivery: %v", err)
	}
	first := f.purchaseCounts(expenseID, lineID)
	if first.activeLinks != 0 || first.inactiveLinks != 1 || first.tombstones != 1 {
		t.Fatalf("counts after void = %+v, want the link released and one tombstone", first)
	}

	if err := f.store.ApplyPurchaseEvent(f.ctx, void); err != nil {
		t.Fatalf("second delivery of the same void: %v", err)
	}
	if got := f.purchaseCounts(expenseID, lineID); got != first {
		t.Fatalf("counts after same-envelope void replay = %+v, want %+v", got, first)
	}

	again := f.voidEnvelope(expenseID, lineID)
	if err := f.store.ApplyPurchaseEvent(f.ctx, again); err != nil {
		t.Fatalf("void replay under a new envelope id: %v", err)
	}
	got := f.purchaseCounts(expenseID, lineID)
	if got.inbox != first.inbox+1 || got.withoutInbox() != first.withoutInbox() {
		t.Fatalf("counts after new-id void replay = %+v, want %+v with inbox +1", got, first)
	}
}
