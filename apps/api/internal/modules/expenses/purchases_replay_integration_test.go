package expenses

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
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

// replayCounts is every row count a receive-first delivery can change, for one
// batch. A replay is compared against the same set of counts.
type replayCounts struct {
	inbox, receipts, lines, voided int
}

func (f acctScopeFixture) replayCounts(batch uuid.UUID) replayCounts {
	f.t.Helper()
	return replayCounts{
		inbox:    countRows(f.t, f.db, `SELECT count(*) FROM expenses.processed_events WHERE org_id=$1`, testutil.OrgID),
		receipts: f.unbilledRows(f.t, batch),
		lines: countRows(f.t, f.db, `SELECT count(*) FROM expenses.unbilled_receipt_lines WHERE org_id=$1 AND batch_id=$2`,
			testutil.OrgID, batch),
		voided: countRows(f.t, f.db, `SELECT count(*) FROM expenses.voided_receipts WHERE org_id=$1 AND batch_id=$2`,
			testutil.OrgID, batch),
	}
}

// withoutInbox clears the inbox count, which a new envelope id legitimately raises.
func (c replayCounts) withoutInbox() replayCounts {
	c.inbox = 0
	return c
}

// TestReceiveFirstSameEnvelopeTwiceChangesNoRowCount: one inventory.receive.recorded
// envelope for a receive first is projected twice. The second delivery stops at the
// inbox claim. A replay under a new envelope id claims the inbox and still writes no
// receipt or line.
func TestReceiveFirstSameEnvelopeTwiceChangesNoRowCount(t *testing.T) {
	f := newAcctScopeFixture(t)
	batch := uuid.New()
	before := f.replayCounts(batch)
	env := f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5")

	f.project(t, env)
	first := f.replayCounts(batch)
	if first.inbox != before.inbox+1 || first.receipts != 1 || first.lines != 1 {
		t.Fatalf("counts after first delivery = %+v, before = %+v", first, before)
	}

	f.project(t, env)
	if got := f.replayCounts(batch); got != first {
		t.Fatalf("counts after same-envelope replay = %+v, want %+v", got, first)
	}

	f.project(t, f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5"))
	got := f.replayCounts(batch)
	if got.inbox != first.inbox+1 || got.withoutInbox() != first.withoutInbox() {
		t.Fatalf("counts after new-id replay = %+v, want %+v with inbox +1", got, first)
	}
}

// TestReceiveVoidSameEnvelopeTwiceChangesNoRowCount: a receipt is projected, then the
// same inventory.receive.voided envelope is delivered twice. The tombstone is written
// once and the receipt rows stay as they were.
func TestReceiveVoidSameEnvelopeTwiceChangesNoRowCount(t *testing.T) {
	f := newAcctScopeFixture(t)
	batch := uuid.New()
	f.project(t, f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5"))
	before := f.replayCounts(batch)

	void, err := outbox.NewCrossModuleEnvelope(SubjectReceiveVoided, batch, testutil.OrgID, "u-staff", map[string]any{"batch_id": batch.String()})
	if err != nil {
		t.Fatal(err)
	}
	f.voidReceipt(t, void)
	first := f.replayCounts(batch)
	if first.inbox != before.inbox+1 || first.voided != 1 || first.receipts != before.receipts || first.lines != before.lines {
		t.Fatalf("counts after void = %+v, before = %+v", first, before)
	}

	f.voidReceipt(t, void)
	if got := f.replayCounts(batch); got != first {
		t.Fatalf("counts after same-envelope void replay = %+v, want %+v", got, first)
	}

	again, err := outbox.NewCrossModuleEnvelope(SubjectReceiveVoided, batch, testutil.OrgID, "u-staff", map[string]any{"batch_id": batch.String()})
	if err != nil {
		t.Fatal(err)
	}
	f.voidReceipt(t, again)
	got := f.replayCounts(batch)
	if got.inbox != first.inbox+1 || got.withoutInbox() != first.withoutInbox() {
		t.Fatalf("counts after new-id void replay = %+v, want %+v with inbox +1", got, first)
	}
}

// voidReceipt delivers one receive void to the finance consumer.
func (f acctScopeFixture) voidReceipt(t *testing.T, env messagebus.Envelope) {
	t.Helper()
	if err := f.receiptStore().ApplyReceiveVoided(context.Background(), env); err != nil {
		t.Fatalf("apply receive void: %v", err)
	}
}

// sameAllocations reports whether two reads of the bill's receive allocations match
// row for row.
func sameAllocations(a, b []allocRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestBillFirstOutcomeSameEnvelopeTwiceChangesNoRowCount: a recorded and a refused
// inventory outcome for a bill-first receive are each delivered twice. The
// allocation rows and the inbox keep the first delivery's state, and the same
// outcome under a new envelope id changes no allocation.
func TestBillFirstOutcomeSameEnvelopeTwiceChangesNoRowCount(t *testing.T) {
	f := newReceiveBillFixture(t)
	inboxRows := func() int {
		return countRows(t, f.db, `SELECT count(*) FROM expenses.processed_events WHERE org_id=$1`, testutil.OrgID)
	}
	batch := uuid.New()
	recorded := f.outcome(SubjectReceiveRecorded, 0, &batch, "")
	refused := f.outcome(SubjectReceiveRefused, 1, nil, "storage_mismatch")
	before := inboxRows()

	if err := f.store.ApplyReceiveOutcome(f.ctx, recorded); err != nil {
		t.Fatalf("apply recorded: %v", err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, refused); err != nil {
		t.Fatalf("apply refused: %v", err)
	}
	first := f.allocations()
	if len(first) != 2 || first[0].status != "recorded" || first[1].status != "failed" {
		t.Fatalf("allocations after first delivery = %+v", first)
	}
	if got := inboxRows(); got != before+2 {
		t.Fatalf("inbox rows after first delivery = %d, want %d", got, before+2)
	}

	if err := f.store.ApplyReceiveOutcome(f.ctx, recorded); err != nil {
		t.Fatalf("second delivery of the recorded outcome: %v", err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, refused); err != nil {
		t.Fatalf("second delivery of the refused outcome: %v", err)
	}
	if got := f.allocations(); !sameAllocations(got, first) {
		t.Fatalf("allocations after same-envelope replays = %+v, want %+v", got, first)
	}
	if got := inboxRows(); got != before+2 {
		t.Fatalf("inbox rows after same-envelope replays = %d, want %d", got, before+2)
	}

	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRecorded, 0, &batch, "")); err != nil {
		t.Fatalf("recorded replay under a new envelope id: %v", err)
	}
	if got := f.allocations(); !sameAllocations(got, first) {
		t.Fatalf("allocations after new-id replay = %+v, want %+v", got, first)
	}
	if got := inboxRows(); got != before+3 {
		t.Fatalf("inbox rows after new-id replay = %d, want %d", got, before+3)
	}
}
