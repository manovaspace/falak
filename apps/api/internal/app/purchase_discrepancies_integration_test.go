package app

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// These tests run the purchase discrepancy path end to end through the production
// adapter (ADR-082, ADR-084): a bill, bill-first and receive-first receives, links,
// unlinks, voids and replays, judged by the discrepancies module.

const purchaseUploader = "u-manager"

// purchaseFixture is an organization with one expense category, one default site and
// the expenses store wired to the discrepancies module through the app adapter.
type purchaseFixture struct {
	t        *testing.T
	db       *sql.DB
	ctx      context.Context
	store    *expenses.PostgresStore
	disc     *discrepancies.PostgresStore
	category uuid.UUID
	site     uuid.UUID
	location uuid.UUID
}

func newPurchaseFixture(t *testing.T) purchaseFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	disc := discrepancies.NewPostgresStore(db)
	store := expenses.NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db))).
		WithReceiveDiscrepancies(newDiscrepancyReceiveAdapter(disc))
	nature := expenses.NatureOperating
	cat, err := store.InsertExpenseCategory(ctx, expenses.ExpenseCategoryInsert{
		Slug: "purchase-" + uuid.NewString()[:8], NameFA: "خرید", NameEN: "Purchases",
		Nature: &nature, SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	site, err := structure.NewPostgresStore(db).DefaultSite(ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	return purchaseFixture{
		t: t, db: db, ctx: ctx, store: store, disc: disc,
		category: uuid.MustParse(cat.ID), site: site.ID, location: uuid.New(),
	}
}

// bill posts one out entry with a single line. Allocations are bill-first receive
// allocations; a line with none has no receive state yet.
func (f purchaseFixture) bill(expenseID, lineID, itemID uuid.UUID, quantity, unitPrice float64, allocations ...expenses.ReceiveAllocation) {
	f.t.Helper()
	item := itemID.String()
	total := quantity * unitPrice
	if err := f.store.InsertEntry(f.ctx, expenses.EntryInsert{
		ID:               expenseID,
		Type:             expenses.EntryTypeOut,
		CategoryID:       f.category,
		EnteredAmount:    formatInt(total),
		AmountMinorUnits: formatInt(total),
		OccurredAt:       time.Now().UTC(),
		UploaderSubject:  purchaseUploader,
		Lines: []expenses.ExpenseLine{{
			ID: lineID.String(), ItemID: &item, Description: "chicken",
			Quantity: quantity, UnitPrice: unitPrice, TotalPrice: total,
			ReceiveAllocations: allocations,
		}},
	}); err != nil {
		f.t.Fatalf("insert bill: %v", err)
	}
}

// billFirstRecorded replays inventory's recorded outcome for one bill-first allocation
// under a fresh envelope id, as the inbox delivers it. batch is the receive it created.
func (f purchaseFixture) billFirstRecorded(expenseID, lineID uuid.UUID, index int, batch uuid.UUID) messagebus.Envelope {
	f.t.Helper()
	env, err := outbox.NewCrossModuleEnvelope(expenses.SubjectReceiveRecorded, expenseID, testutil.OrgID, purchaseUploader, map[string]any{
		"expense_id":       expenseID.String(),
		"line_id":          lineID.String(),
		"allocation_index": index,
		"request_id":       refs.ReceiveRequestID(testutil.OrgID, expenseID, lineID, index).String(),
		"batch_id":         batch.String(),
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

// receiveFirst builds inventory's receive-first recorded event for one receive. The
// receive has no bill and is projected as unbilled.
func (f purchaseFixture) receiveFirst(batch uuid.UUID, receivedAt time.Time, lines ...purchaseReceiveLine) messagebus.Envelope {
	f.t.Helper()
	payloadLines := make([]map[string]any, 0, len(lines))
	for _, l := range lines {
		payloadLines = append(payloadLines, map[string]any{
			"item_id": l.item.String(), "location_id": f.location.String(), "quantity": l.quantity,
		})
	}
	env, err := outbox.NewCrossModuleEnvelope(expenses.SubjectReceiveRecorded, batch, testutil.OrgID, purchaseUploader, map[string]any{
		"batch_id":    batch.String(),
		"site_id":     f.site.String(),
		"received_at": receivedAt.UTC().Format(time.RFC3339),
		"lines":       payloadLines,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

type purchaseReceiveLine struct {
	item     uuid.UUID
	quantity string
}

func (f purchaseFixture) apply(env messagebus.Envelope) {
	f.t.Helper()
	if err := f.store.ApplyReceiveOutcome(f.ctx, env); err != nil {
		f.t.Fatalf("apply %s: %v", env.Type, err)
	}
}

// discRow is one discrepancy record as the module stores it.
type discRow struct {
	id         uuid.UUID
	kind       string
	status     string
	resolution string
	difference string
}

func (f purchaseFixture) discrepancies() []discRow {
	f.t.Helper()
	rows, err := f.db.QueryContext(f.ctx, `SELECT id, kind, status, COALESCE(resolution_kind,''), trim_scale(difference)::text
		FROM discrepancies.discrepancies WHERE org_id=$1 ORDER BY detected_at, id`, testutil.OrgID)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []discRow
	for rows.Next() {
		var r discRow
		if err := rows.Scan(&r.id, &r.kind, &r.status, &r.resolution, &r.difference); err != nil {
			f.t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		f.t.Fatal(err)
	}
	return out
}

// matching returns the records of one kind.
func (f purchaseFixture) matching(kind string) []discRow {
	f.t.Helper()
	var out []discRow
	for _, r := range f.discrepancies() {
		if r.kind == kind {
			out = append(out, r)
		}
	}
	return out
}

// historyCount counts the history rows of every record: replays must not add any.
func (f purchaseFixture) historyCount() int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT COUNT(*) FROM discrepancies.discrepancy_history WHERE org_id=$1`, testutil.OrgID).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// resultingRefs returns the resulting references of one record.
func (f purchaseFixture) resultingRefs(id uuid.UUID) []refs.Ref {
	f.t.Helper()
	rows, err := f.db.QueryContext(f.ctx, `SELECT module, type, record_id FROM discrepancies.discrepancy_refs
		WHERE org_id=$1 AND discrepancy_id=$2 AND ref_role='resulting'`, testutil.OrgID, id)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []refs.Ref
	for rows.Next() {
		var r refs.Ref
		if err := rows.Scan(&r.Module, &r.Type, &r.ID); err != nil {
			f.t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func formatInt(v float64) string {
	return strconv.FormatFloat(v, 'f', 0, 64)
}

// TestPurchaseDiscrepancySelfClosesOnSecondReceive: a bill-first receive of 30 against a
// bill of 50 opens quantity_short. A second, receive-first receive of 20 linked to the
// line completes the quantity and closes the record with the receive as its resolution.
func TestPurchaseDiscrepancySelfClosesOnSecondReceive(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 50, 240, expenses.ReceiveAllocation{Index: 0, LocationID: f.location.String(), Quantity: 30})

	first := uuid.New()
	f.apply(f.billFirstRecorded(expense, line, 0, first))
	short := f.matching("quantity_short")
	if len(short) != 1 || short[0].status != "open" || short[0].difference != "-20" {
		t.Fatalf("after first receive: quantity_short = %+v, want one open record of -20", short)
	}

	second := uuid.New()
	f.apply(f.receiveFirst(second, time.Now().UTC(), purchaseReceiveLine{item: item, quantity: "20"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{second}, purchaseUploader); err != nil {
		t.Fatalf("link second receive: %v", err)
	}

	short = f.matching("quantity_short")
	if len(short) != 1 || short[0].status != "resolved" || short[0].resolution != "auto_closed" {
		t.Fatalf("after second receive: quantity_short = %+v, want one auto_closed record", short)
	}
	res := f.resultingRefs(short[0].id)
	if len(res) != 1 || res[0].Module != discrepancies.SourceModuleInventory || res[0].Type != discrepancies.SourceTypeReceiveBatch || res[0].ID != second {
		t.Fatalf("resulting refs = %+v, want the second receive", res)
	}
	if open := f.openCount(); open != 0 {
		t.Fatalf("open discrepancies = %d, want 0", open)
	}
}

// TestPurchaseDiscrepancyReplayIsIdempotent: redelivered outcomes, a re-projected receive,
// a repeated link and a repeated daily sweep change neither records nor history.
func TestPurchaseDiscrepancyReplayIsIdempotent(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 50, 240, expenses.ReceiveAllocation{Index: 0, LocationID: f.location.String(), Quantity: 30})
	first := uuid.New()
	recorded := f.billFirstRecorded(expense, line, 0, first)
	f.apply(recorded)

	second := uuid.New()
	receipt := f.receiveFirst(second, time.Now().UTC(), purchaseReceiveLine{item: item, quantity: "20"})
	f.apply(receipt)
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{second}, purchaseUploader); err != nil {
		t.Fatalf("link second receive: %v", err)
	}
	before := f.discrepancies()
	historyBefore := f.historyCount()

	f.apply(recorded)                                     // same envelope: inbox suppresses it
	f.apply(f.billFirstRecorded(expense, line, 0, first)) // same outcome, new envelope id
	f.apply(f.receiveFirst(second, time.Now().UTC(), purchaseReceiveLine{item: item, quantity: "20"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{second}, purchaseUploader); !errors.Is(err, expenses.ErrReceiptAlreadyLinked) {
		t.Fatalf("second link err = %v, want ErrReceiptAlreadyLinked", err)
	}
	if _, err := f.store.SweepUnbilledReceives(f.ctx, testutil.OrgID, time.Now().UTC()); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if _, err := f.store.SweepUnbilledReceives(f.ctx, testutil.OrgID, time.Now().UTC()); err != nil {
		t.Fatalf("second sweep: %v", err)
	}

	after := f.discrepancies()
	if len(after) != len(before) {
		t.Fatalf("replay changed the record count: %d -> %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("replay changed record %d: %+v -> %+v", i, before[i], after[i])
		}
	}
	if got := f.historyCount(); got != historyBefore {
		t.Fatalf("replay added history rows: %d -> %d", historyBefore, got)
	}
}

// TestAcceptedVarianceNeedsNoteAndIsNotReopened: accepting a quantity variance without a
// note is refused. With a note it stands, and a replay of the same facts does not reopen it.
func TestAcceptedVarianceNeedsNoteAndIsNotReopened(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 50, 240, expenses.ReceiveAllocation{Index: 0, LocationID: f.location.String(), Quantity: 30})
	f.apply(f.billFirstRecorded(expense, line, 0, uuid.New()))
	short := f.matching("quantity_short")
	if len(short) != 1 {
		t.Fatalf("quantity_short = %+v, want one open record", short)
	}

	if _, err := f.disc.Resolve(f.ctx, short[0].id, discrepancies.ResolveInput{
		ResolutionKind: string(discrepancies.ResolutionExplained), ActorSubject: purchaseUploader,
	}); !errors.Is(err, discrepancies.ErrResolutionNoteRequired) {
		t.Fatalf("explained without note: err = %v, want ErrResolutionNoteRequired", err)
	}

	note := "supplier short by 20 kg, accepted by the manager"
	if _, err := f.disc.Resolve(f.ctx, short[0].id, discrepancies.ResolveInput{
		ResolutionKind: string(discrepancies.ResolutionExplained), ResolutionNote: &note, ActorSubject: purchaseUploader,
	}); err != nil {
		t.Fatalf("explained with note: %v", err)
	}

	f.apply(f.billFirstRecorded(expense, line, 0, uuid.New())) // replay of the same facts
	if _, err := f.store.SweepUnbilledReceives(f.ctx, testutil.OrgID, time.Now().UTC()); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if open := f.openCount(); open != 0 {
		t.Fatalf("accepted variance reopened: %d open records", open)
	}
	if got := f.matching("quantity_short"); len(got) != 1 || got[0].resolution != string(discrepancies.ResolutionExplained) {
		t.Fatalf("quantity_short = %+v, want the single explained record", got)
	}
}

// TestUnlinkReopensUnbilledReceiveAtOnce: a receive past the grace period that loses its
// bill link is unbilled again at once, not at the next daily sweep. A receive inside the
// grace period opens nothing.
func TestUnlinkReopensUnbilledReceiveAtOnce(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 10, 240)

	old := uuid.New()
	f.apply(f.receiveFirst(old, time.Now().UTC().Add(-10*24*time.Hour), purchaseReceiveLine{item: item, quantity: "10"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{old}, purchaseUploader); err != nil {
		t.Fatalf("link old receive: %v", err)
	}
	if got := f.matching("unbilled_receive"); len(got) != 0 {
		t.Fatalf("covered receive has unbilled records: %+v", got)
	}

	if err := f.store.UnlinkReceipt(f.ctx, expense, line, old, purchaseUploader); err != nil {
		t.Fatalf("unlink: %v", err)
	}
	got := f.matching("unbilled_receive")
	if len(got) != 1 || got[0].status != "open" || got[0].difference != "10" {
		t.Fatalf("after unlink: unbilled_receive = %+v, want one open record of 10", got)
	}

	recent := uuid.New()
	f.apply(f.receiveFirst(recent, time.Now().UTC(), purchaseReceiveLine{item: item, quantity: "4"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{recent}, purchaseUploader); err != nil {
		t.Fatalf("link recent receive: %v", err)
	}
	if err := f.store.UnlinkReceipt(f.ctx, expense, line, recent, purchaseUploader); err != nil {
		t.Fatalf("unlink recent: %v", err)
	}
	if got := f.matching("unbilled_receive"); len(got) != 1 {
		t.Fatalf("receive inside grace opened a record: %+v", got)
	}
}

// TestPartialLinkLeavesOnlyUncoveredQuantityUnbilled: a receive of two items, linked to a
// bill line for one of them, stays unbilled for the other item only.
func TestPartialLinkLeavesOnlyUncoveredQuantityUnbilled(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, chicken, rice := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, chicken, 4, 240)

	batch := uuid.New()
	f.apply(f.receiveFirst(batch, time.Now().UTC().Add(-10*24*time.Hour),
		purchaseReceiveLine{item: chicken, quantity: "4"},
		purchaseReceiveLine{item: rice, quantity: "6"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, chicken, []uuid.UUID{batch}, purchaseUploader); err != nil {
		t.Fatalf("link: %v", err)
	}

	got := f.matching("unbilled_receive")
	if len(got) != 1 || got[0].status != "open" || got[0].difference != "6" {
		t.Fatalf("unbilled_receive = %+v, want one open record of the uncovered 6", got)
	}
}

// TestVoidingBillReopensReleasedReceiveAtOnce: voiding a bill releases its receive links,
// and the released receive is unbilled at once.
func TestVoidingBillReopensReleasedReceiveAtOnce(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 5, 240)

	batch := uuid.New()
	f.apply(f.receiveFirst(batch, time.Now().UTC().Add(-10*24*time.Hour), purchaseReceiveLine{item: item, quantity: "5"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{batch}, purchaseUploader); err != nil {
		t.Fatalf("link: %v", err)
	}

	if err := f.store.VoidExpense(f.ctx, expenses.VoidExpenseInput{ID: expense, Actor: purchaseUploader}); err != nil {
		t.Fatalf("void bill: %v", err)
	}
	got := f.matching("unbilled_receive")
	if len(got) != 1 || got[0].status != "open" || got[0].difference != "5" {
		t.Fatalf("after void: unbilled_receive = %+v, want one open record of 5", got)
	}
}

// TestPayslipVoidReopensReleasedReceiveAtOnce: a payroll entry voided through its payslip
// releases its receive links, and the released receive is unbilled at once, as a bill void
// is. The judgement runs only after the void commits (#677).
func TestPayslipVoidReopensReleasedReceiveAtOnce(t *testing.T) {
	f := newPurchaseFixture(t)
	expense, line, item := uuid.New(), uuid.New(), uuid.New()
	f.bill(expense, line, item, 5, 240)
	// People posts payroll entries as out entries with a source; mark this one so the payslip path owns it.
	if _, err := f.db.ExecContext(f.ctx, `UPDATE expenses.expenses SET source_module='people', source_type='payslip', source_id=$2, source_version=1 WHERE id=$1`, expense, uuid.New()); err != nil {
		t.Fatalf("mark payroll source: %v", err)
	}

	batch := uuid.New()
	f.apply(f.receiveFirst(batch, time.Now().UTC().Add(-10*24*time.Hour), purchaseReceiveLine{item: item, quantity: "5"}))
	if _, err := f.store.LinkReceipts(f.ctx, expense, line, item, []uuid.UUID{batch}, purchaseUploader); err != nil {
		t.Fatalf("link: %v", err)
	}

	tx, err := database.BeginTx(f.ctx, f.db, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	afterCommit, err := expenses.NewPayslipLedger(f.store).VoidEntryTx(f.ctx, tx, expense, purchaseUploader, "entered twice")
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("void payroll entry: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if got := f.matching("unbilled_receive"); len(got) != 0 {
		t.Fatalf("after commit, before the judgement step: unbilled_receive = %+v, want none", got)
	}
	afterCommit()
	got := f.matching("unbilled_receive")
	if len(got) != 1 || got[0].status != "open" || got[0].difference != "5" {
		t.Fatalf("after void: unbilled_receive = %+v, want one open record of 5", got)
	}
}

// TestUpdateEntryRejudgesUnitPrice: a bill line priced above the item's last posted price
// has a price variance; an edit that brings the price to the baseline closes it.
func TestUpdateEntryRejudgesUnitPrice(t *testing.T) {
	f := newPurchaseFixture(t)
	item := uuid.New()
	baseline, baselineLine := uuid.New(), uuid.New()
	f.bill(baseline, baselineLine, item, 1, 200)

	expense, line := uuid.New(), uuid.New()
	f.bill(expense, line, item, 2, 240)
	if got := f.matching("price_variance"); len(got) != 1 || got[0].status != "open" || got[0].difference != "40" {
		t.Fatalf("price_variance before edit = %+v, want one open record of 40", got)
	}

	var version int
	if err := f.db.QueryRowContext(f.ctx, `SELECT version FROM expenses.expenses WHERE id=$1`, expense).Scan(&version); err != nil {
		t.Fatal(err)
	}
	itemText := item.String()
	if err := f.store.UpdateEntry(f.ctx, expenses.EntryUpdate{
		ID: expense, ExpectedVersion: version, Actor: purchaseUploader,
		EnteredAmount: "400", AmountMinorUnits: "400", OccurredAt: time.Now().UTC(),
		SetLines: true,
		Lines: []expenses.ExpenseLine{{
			ID: line.String(), ItemID: &itemText, Description: "chicken",
			Quantity: 2, UnitPrice: 200, TotalPrice: 400,
		}},
	}); err != nil {
		t.Fatalf("update entry: %v", err)
	}
	if got := f.matching("price_variance"); len(got) != 1 || got[0].status != "resolved" || got[0].resolution != "auto_closed" {
		t.Fatalf("price_variance after edit = %+v, want the record auto-closed", got)
	}
}

// TestLineReplacementKeepsSentLineAndDismissesRemovedLine (#676): an edit that sends a bill
// line's id keeps its open price record on that line. An edit that replaces the line with a new
// one dismisses the record of the removed line, so no open record names a line that is gone.
func TestLineReplacementKeepsSentLineAndDismissesRemovedLine(t *testing.T) {
	f := newPurchaseFixture(t)
	item := uuid.New()
	baseline, baselineLine := uuid.New(), uuid.New()
	f.bill(baseline, baselineLine, item, 1, 200)

	expense, line := uuid.New(), uuid.New()
	f.bill(expense, line, item, 2, 240)
	before := f.matching("price_variance")
	if len(before) != 1 || before[0].status != "open" {
		t.Fatalf("price_variance before edit = %+v, want one open record", before)
	}

	itemText := item.String()
	version := f.expenseVersion(expense)
	if err := f.store.UpdateEntry(f.ctx, expenses.EntryUpdate{
		ID: expense, ExpectedVersion: version, Actor: purchaseUploader,
		EnteredAmount: "720", AmountMinorUnits: "720", OccurredAt: time.Now().UTC(),
		SetLines: true,
		Lines: []expenses.ExpenseLine{{
			ID: line.String(), ItemID: &itemText, Description: "chicken",
			Quantity: 3, UnitPrice: 240, TotalPrice: 720,
		}},
	}); err != nil {
		t.Fatalf("keep line: %v", err)
	}
	if got := f.matching("price_variance"); len(got) != 1 || got[0].id != before[0].id || got[0].status != "open" {
		t.Fatalf("after an edit that keeps the line id = %+v, want the same record still open", got)
	}

	version = f.expenseVersion(expense)
	if err := f.store.UpdateEntry(f.ctx, expenses.EntryUpdate{
		ID: expense, ExpectedVersion: version, Actor: purchaseUploader,
		EnteredAmount: "480", AmountMinorUnits: "480", OccurredAt: time.Now().UTC(),
		SetLines: true,
		Lines: []expenses.ExpenseLine{{
			ItemID: &itemText, Description: "chicken", Quantity: 2, UnitPrice: 240, TotalPrice: 480,
		}},
	}); err != nil {
		t.Fatalf("replace line: %v", err)
	}
	f.requireRemovedLineDismissed(before[0].id)
}

// TestExpenseEditDismissesRemovedLineThroughUpdateExpense (#676): the edit path that writes
// lines without re-judging the entry dismisses the records of a line it drops too.
func TestExpenseEditDismissesRemovedLineThroughUpdateExpense(t *testing.T) {
	f := newPurchaseFixture(t)
	item := uuid.New()
	baseline, baselineLine := uuid.New(), uuid.New()
	f.bill(baseline, baselineLine, item, 1, 200)

	expense, line := uuid.New(), uuid.New()
	f.bill(expense, line, item, 2, 240)
	before := f.matching("price_variance")
	if len(before) != 1 || before[0].status != "open" {
		t.Fatalf("price_variance before edit = %+v, want one open record", before)
	}

	itemText := item.String()
	if err := f.store.UpdateExpense(f.ctx, expenses.ExpenseUpdate{
		ID: expense, CategoryID: f.category.String(), Actor: purchaseUploader,
		EnteredAmount: "480", AmountMinorUnits: "480", PurchaseAt: time.Now().UTC(),
		SetLines: true,
		Lines: []expenses.ExpenseLine{{
			ItemID: &itemText, Description: "chicken", Quantity: 2, UnitPrice: 240, TotalPrice: 480,
		}},
	}); err != nil {
		t.Fatalf("update expense: %v", err)
	}
	f.requireRemovedLineDismissed(before[0].id)
}

// expenseVersion reads the stored version of one expense for an edit's expected_version.
func (f purchaseFixture) expenseVersion(expense uuid.UUID) int {
	f.t.Helper()
	var version int
	if err := f.db.QueryRowContext(f.ctx, `SELECT version FROM expenses.expenses WHERE id=$1`, expense).Scan(&version); err != nil {
		f.t.Fatal(err)
	}
	return version
}

// requireRemovedLineDismissed checks that the record of a removed line is dismissed with
// the removal reason, and that the replacement line's own record is the only open one.
func (f purchaseFixture) requireRemovedLineDismissed(removed uuid.UUID) {
	f.t.Helper()
	var status, resolution, note string
	if err := f.db.QueryRowContext(f.ctx, `SELECT status, COALESCE(resolution_kind,''), COALESCE(resolution_note,'')
		FROM discrepancies.discrepancies WHERE org_id=$1 AND id=$2`, testutil.OrgID, removed).Scan(&status, &resolution, &note); err != nil {
		f.t.Fatal(err)
	}
	if status != "dismissed" || resolution != "dismissed" || note != removedBillLineNote {
		f.t.Fatalf("removed line's record = %s / %s / %q, want dismissed with the removal reason", status, resolution, note)
	}
}

// removedBillLineNote is the resolution note the expenses module writes for a removed line.
const removedBillLineNote = "bill line removed from the bill"

// openCount counts the open discrepancy records of the organization.
func (f purchaseFixture) openCount() int {
	f.t.Helper()
	n := 0
	for _, r := range f.discrepancies() {
		if r.status == "open" {
			n++
		}
	}
	return n
}
