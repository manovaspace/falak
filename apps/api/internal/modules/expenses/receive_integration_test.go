package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// receiveBillFixture is one out entry with a single line that carries two receive
// allocations, saved through the store exactly as the handler saves it.
type receiveBillFixture struct {
	t        *testing.T
	db       *sql.DB
	ctx      context.Context
	store    *PostgresStore
	expense  uuid.UUID
	line     uuid.UUID
	item     uuid.UUID
	location [2]uuid.UUID
}

func newReceiveBillFixture(t *testing.T) receiveBillFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := newTestExpenseStore(db)
	cat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "recv-" + uuid.NewString()[:8], NameFA: "خرید", NameEN: "Purchases",
		Nature: ptrCategoryNature(NatureOperating), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	f := receiveBillFixture{t: t, db: db, ctx: ctx, store: store, expense: uuid.New(), line: uuid.New(), item: uuid.New(),
		location: [2]uuid.UUID{uuid.New(), uuid.New()}}
	itemID := f.item.String()
	lineID := f.line.String()
	if err := store.InsertEntry(ctx, EntryInsert{
		ID:               f.expense,
		Type:             EntryTypeOut,
		CategoryID:       uuid.MustParse(cat.ID),
		EnteredAmount:    "12000",
		AmountMinorUnits: "12000",
		OccurredAt:       time.Now().UTC(),
		UploaderSubject:  "u-manager",
		Lines: []ExpenseLine{{
			ID: lineID, ItemID: &itemID, Description: "chicken", Quantity: 50, UnitPrice: 240, TotalPrice: 12000,
			ReceiveAllocations: []ReceiveAllocation{
				{Index: 0, LocationID: f.location[0].String(), Quantity: 30},
				{Index: 1, LocationID: f.location[1].String(), Quantity: 20},
			},
		}},
	}); err != nil {
		t.Fatalf("insert bill: %v", err)
	}
	return f
}

// outbox returns the envelopes written for one subject and this bill.
func (f receiveBillFixture) outbox(subject string) []messagebus.Envelope {
	f.t.Helper()
	rows, err := f.db.QueryContext(f.ctx, `SELECT envelope::text FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2 ORDER BY id`, subject, f.expense.String())
	if err != nil {
		f.t.Fatalf("read outbox: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []messagebus.Envelope
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			f.t.Fatal(err)
		}
		env, err := messagebus.UnmarshalEnvelope([]byte(raw))
		if err != nil {
			f.t.Fatalf("decode outbox envelope: %v", err)
		}
		out = append(out, env)
	}
	if err := rows.Err(); err != nil {
		f.t.Fatal(err)
	}
	return out
}

// outcome builds an inventory outcome envelope the way inventory emits it.
func (f receiveBillFixture) outcome(subject string, index int, batch *uuid.UUID, errCode string) messagebus.Envelope {
	f.t.Helper()
	payload := map[string]any{
		"expense_id":       f.expense.String(),
		"line_id":          f.line.String(),
		"allocation_index": index,
		"request_id":       refs.ReceiveRequestID(testutil.OrgID, f.expense, f.line, index).String(),
	}
	if batch != nil {
		payload["batch_id"] = batch.String()
	}
	if errCode != "" {
		payload["error_code"] = errCode
	}
	env, err := outbox.NewCrossModuleEnvelope(subject, f.expense, testutil.OrgID, "u-manager", payload)
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

type allocRow struct {
	index    int
	status   string
	errCode  sql.NullString
	batchSet bool
}

func (f receiveBillFixture) allocations() []allocRow {
	f.t.Helper()
	rows, err := f.db.QueryContext(f.ctx, `SELECT allocation_index, status, error_code, inventory_batch_id IS NOT NULL
		FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2 ORDER BY allocation_index`, testutil.OrgID, f.expense)
	if err != nil {
		f.t.Fatalf("read allocations: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []allocRow
	for rows.Next() {
		var r allocRow
		if err := rows.Scan(&r.index, &r.status, &r.errCode, &r.batchSet); err != nil {
			f.t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func TestBillWithAllocationsStoresPendingRowsAndPostsOneEvent(t *testing.T) {
	f := newReceiveBillFixture(t)
	rows := f.allocations()
	if len(rows) != 2 {
		t.Fatalf("allocation rows = %d, want 2", len(rows))
	}
	for _, r := range rows {
		if r.status != "pending" || r.batchSet {
			t.Fatalf("allocation %d = %+v, want pending without a batch", r.index, r)
		}
	}
	posted := f.outbox(SubjectPurchasePosted)
	if len(posted) != 1 {
		t.Fatalf("posted events = %d, want 1", len(posted))
	}
	var payload struct {
		Lines []struct {
			LineID      string `json:"line_id"`
			Allocations []struct {
				Index    int    `json:"index"`
				Quantity string `json:"quantity"`
			} `json:"allocations"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(posted[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Lines) != 1 || len(payload.Lines[0].Allocations) != 2 || payload.Lines[0].LineID != f.line.String() {
		t.Fatalf("posted payload = %s", posted[0].Payload)
	}
	if posted[0].Metadata["org_id"] != testutil.OrgID.String() || posted[0].Metadata["actor_subject"] != "u-manager" || posted[0].Metadata["schema"] != "v1" {
		t.Fatalf("posted metadata = %v", posted[0].Metadata)
	}
}

func TestOutcomesUpdateOnlyTheirAllocationAndReplayIsNoOp(t *testing.T) {
	f := newReceiveBillFixture(t)
	batch := uuid.New()
	recorded := f.outcome(SubjectReceiveRecorded, 0, &batch, "")
	refused := f.outcome(SubjectReceiveRefused, 1, nil, "storage_mismatch")
	if err := f.store.ApplyReceiveOutcome(f.ctx, recorded); err != nil {
		t.Fatalf("apply recorded: %v", err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, refused); err != nil {
		t.Fatalf("apply refused: %v", err)
	}
	rows := f.allocations()
	if rows[0].status != "recorded" || !rows[0].batchSet {
		t.Fatalf("allocation 0 = %+v, want recorded with a batch", rows[0])
	}
	if rows[1].status != "failed" || !rows[1].errCode.Valid || rows[1].errCode.String != "storage_mismatch" {
		t.Fatalf("allocation 1 = %+v, want failed with storage_mismatch", rows[1])
	}

	// Replays under new envelope ids change nothing, and a refusal cannot undo a
	// recorded allocation.
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRecorded, 0, &batch, "")); err != nil {
		t.Fatalf("replay recorded: %v", err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRefused, 0, nil, "item_not_found")); err != nil {
		t.Fatalf("late refusal: %v", err)
	}
	if got := f.allocations(); got[0].status != "recorded" || got[0].errCode.Valid {
		t.Fatalf("allocation 0 after replays = %+v, want unchanged recorded", got[0])
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, recorded); err != nil {
		t.Fatalf("replay same envelope: %v", err)
	}
}

func TestEntryReadShowsReceiveAllocationStatus(t *testing.T) {
	f := newReceiveBillFixture(t)
	batch := uuid.New()
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRecorded, 0, &batch, "")); err != nil {
		t.Fatalf("apply recorded: %v", err)
	}
	entry, err := f.store.Entry(f.ctx, f.expense.String())
	if err != nil {
		t.Fatalf("read entry: %v", err)
	}
	if len(entry.Lines) != 1 || len(entry.Lines[0].ReceiveAllocations) != 2 {
		t.Fatalf("lines = %+v, want one line with two allocations", entry.Lines)
	}
	first := entry.Lines[0].ReceiveAllocations[0]
	if first.Status != "recorded" || first.InventoryBatchID != batch.String() || first.ReceivedQuantity == nil || *first.ReceivedQuantity != 30 {
		t.Fatalf("allocation 0 read = %+v", first)
	}
	if second := entry.Lines[0].ReceiveAllocations[1]; second.Status != "pending" {
		t.Fatalf("allocation 1 read = %+v, want pending", second)
	}
}

func TestVoidUnlinksAllocationsAndEmitsVoidWithoutTouchingThem(t *testing.T) {
	f := newReceiveBillFixture(t)
	if err := f.store.VoidEntry(f.ctx, VoidExpenseInput{ID: f.expense, Actor: "u-manager"}); err != nil {
		t.Fatalf("void bill: %v", err)
	}
	var open int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.receive_allocations
		WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL`, testutil.OrgID, f.expense).Scan(&open); err != nil {
		t.Fatal(err)
	}
	if open != 0 {
		t.Fatalf("open allocations after void = %d, want 0", open)
	}
	if got := len(f.allocations()); got != 2 {
		t.Fatalf("allocation rows after void = %d, want 2 kept", got)
	}
	voided := f.outbox(SubjectPurchaseVoided)
	if len(voided) != 1 {
		t.Fatalf("void events = %d, want 1", len(voided))
	}
}

// fakeReceivePort answers a fixed verdict and counts the checks it was asked.
type fakeReceivePort struct {
	err    error
	asked  int
	result []ReceiveVerdict
}

func (p *fakeReceivePort) ValidateReceive(_ context.Context, checks []ReceiveCheck) ([]ReceiveVerdict, error) {
	p.asked += len(checks)
	if p.err != nil {
		return nil, p.err
	}
	return p.result, nil
}

func TestValidateReceiveAllocationsRefusesWithoutInventory(t *testing.T) {
	item := uuid.New().String()
	lines := []ExpenseLine{{ItemID: &item, ReceiveAllocations: []ReceiveAllocation{{LocationID: uuid.New().String(), Quantity: 3}}}}

	port := &fakeReceivePort{err: ErrReceiveModuleNotEnabled}
	if _, _, err := ValidateReceiveAllocations(context.Background(), port, EntryTypeOut, lines); err != ErrReceiveModuleNotEnabled {
		t.Fatalf("disabled inventory = %v, want ErrReceiveModuleNotEnabled", err)
	}
	if _, _, err := ValidateReceiveAllocations(context.Background(), nil, EntryTypeOut, lines); err != ErrReceiveModuleNotEnabled {
		t.Fatalf("no port = %v, want ErrReceiveModuleNotEnabled", err)
	}
	if _, _, err := ValidateReceiveAllocations(context.Background(), port, EntryTypeIn, lines); err == nil {
		t.Fatal("receive allocations on an in entry must be refused")
	}
	if _, _, err := ValidateReceiveAllocations(context.Background(), port, EntryTypeOut, []ExpenseLine{{ReceiveAllocations: lines[0].ReceiveAllocations}}); err == nil {
		t.Fatal("a line without an item must be refused")
	}
	if _, _, err := ValidateReceiveAllocations(context.Background(), port, EntryTypeOut, []ExpenseLine{{ItemID: &item, ReceiveAllocations: []ReceiveAllocation{{LocationID: uuid.New().String(), Quantity: -1}}}}); err == nil {
		t.Fatal("a non-positive quantity must be refused")
	}
}

// acctScopeReceivePort answers every receive check with a location on site B, so
// the site-scope fixture can show which writers may save an allocation there.
type acctScopeReceivePort struct {
	site     uuid.UUID
	disabled bool
}

func (p *acctScopeReceivePort) ValidateReceive(_ context.Context, checks []ReceiveCheck) ([]ReceiveVerdict, error) {
	if p.disabled {
		return nil, ErrReceiveModuleNotEnabled
	}
	out := make([]ReceiveVerdict, len(checks))
	for i := range checks {
		site := p.site
		out[i] = ReceiveVerdict{SiteID: &site}
	}
	return out, nil
}

// TestReceiveAllocationFollowsSiteScopeOnTheSavePath is the site-scope contract for
// the receive allocations of a bill: a writer scoped to site A cannot save an
// allocation into a location of site B, while an organization-level writer can,
// and the saved allocation is pending until inventory answers.
func TestReceiveAllocationFollowsSiteScopeOnTheSavePath(t *testing.T) {
	f := newAcctScopeFixture(t)
	// Item lines are an organization capability; the bill carries lines.
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatalf("enable expense lines: %v", err)
	}
	body := func() map[string]any {
		return map[string]any{
			"type": "out", "category_id": f.category, "amount": "1000", "site_id": f.siteA.String(),
			"lines": []map[string]any{{
				"item_id": uuid.NewString(), "description": "chicken", "quantity": 2, "unit_price": 500, "total_price": 1000,
				"receive_allocations": []map[string]any{{"location_id": uuid.NewString(), "quantity": 2}},
			}},
		}
	}

	status, raw := f.do(acctScopeSiteWriter, http.MethodPost, "/api/v1/entries", body())
	if status != http.StatusForbidden {
		t.Fatalf("site A writer saving an allocation into site B = %d %s, want 403", status, raw)
	}

	status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", body())
	if status != http.StatusCreated {
		t.Fatalf("organization writer saving an allocation = %d %s, want 201", status, raw)
	}
	var created struct {
		ID    string `json:"id"`
		Lines []struct {
			ReceiveAllocations []struct {
				Status string `json:"status"`
			} `json:"receive_allocations"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	if len(created.Lines) != 1 || len(created.Lines[0].ReceiveAllocations) != 1 || created.Lines[0].ReceiveAllocations[0].Status != "pending" {
		t.Fatalf("created bill lines = %s, want one pending allocation", raw)
	}
	var posted int
	if err := f.db.QueryRow(`SELECT count(*) FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2`, SubjectPurchasePosted, created.ID).Scan(&posted); err != nil {
		t.Fatal(err)
	}
	if posted != 1 {
		t.Fatalf("posted events for the saved bill = %d, want 1", posted)
	}
}

// acctScopeItemPort resolves every item id, so the site-scope fixture can save
// bill lines that name an item.
type acctScopeItemPort struct{}

func (acctScopeItemPort) GetItem(_ context.Context, id uuid.UUID) (*InventoryItem, error) {
	return &InventoryItem{ID: id, NameFA: "item", Unit: "kg"}, nil
}

// TestReceiveAllocationWithoutInventoryModuleSavesNothing answers module_not_enabled
// when the organization has no inventory entitlement, and no bill or allocation
// event is written.
func TestReceiveAllocationWithoutInventoryModuleSavesNothing(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatalf("enable expense lines: %v", err)
	}
	f.receive.disabled = true
	before := f.countOutbox(SubjectPurchasePosted)
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": f.category, "amount": "1000", "site_id": f.siteA.String(),
		"lines": []map[string]any{{
			"item_id": uuid.NewString(), "description": "chicken", "quantity": 2, "unit_price": 500, "total_price": 1000,
			"receive_allocations": []map[string]any{{"location_id": uuid.NewString(), "quantity": 2}},
		}},
	})
	if status != http.StatusForbidden || !strings.Contains(string(raw), "module_not_enabled") {
		t.Fatalf("bill without inventory = %d %s, want 403 module_not_enabled", status, raw)
	}
	if got := f.countOutbox(SubjectPurchasePosted); got != before {
		t.Fatalf("posted events after refusal = %d, want %d", got, before)
	}
}

func (f acctScopeFixture) countOutbox(subject string) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM public.outbox_events WHERE subject=$1`, subject).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// TestCorrectionReemitsOnlyTheRefusedLine corrects a line whose allocations were
// all refused. The posted event carries that line alone, the allocations go back
// to pending, and a line with a recorded allocation cannot be corrected.
func TestCorrectionReemitsOnlyTheRefusedLine(t *testing.T) {
	f := newReceiveBillFixture(t)
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRefused, 0, nil, "storage_mismatch")); err != nil {
		t.Fatal(err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRefused, 1, nil, "storage_mismatch")); err != nil {
		t.Fatal(err)
	}
	newLocation := uuid.New()
	corrected := []ReceiveAllocation{
		{Index: 0, LocationID: newLocation.String(), Quantity: 30},
		{Index: 1, LocationID: newLocation.String(), Quantity: 20},
	}
	if err := f.store.CorrectReceiveAllocations(f.ctx, f.expense, f.line, f.item, corrected, "u-manager"); err != nil {
		t.Fatalf("correct refused line: %v", err)
	}
	rows := f.allocations()
	for _, r := range rows {
		if r.status != "pending" || r.errCode.Valid {
			t.Fatalf("allocation %d after correction = %+v, want pending without an error", r.index, r)
		}
	}
	posted := f.outbox(SubjectPurchasePosted)
	if len(posted) != 2 {
		t.Fatalf("posted events = %d, want 2 (posting and the correction)", len(posted))
	}
	var payload struct {
		Lines []struct {
			LineID string `json:"line_id"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(posted[1].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Lines) != 1 || payload.Lines[0].LineID != f.line.String() {
		t.Fatalf("correction payload = %s, want only line %s", posted[1].Payload, f.line)
	}

	// A recorded allocation makes the line not correctable.
	batch := uuid.New()
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRecorded, 0, &batch, "")); err != nil {
		t.Fatal(err)
	}
	err := f.store.CorrectReceiveAllocations(f.ctx, f.expense, f.line, f.item, corrected, "u-manager")
	if !errors.Is(err, ErrReceiveNotCorrectable) {
		t.Fatalf("correction with a recorded allocation = %v, want ErrReceiveNotCorrectable", err)
	}
}

// TestCorrectionLeavesRevisionUnderTheEntryPattern covers finding 6: a correction
// of receive allocations appends an updated revision that names the line and the
// new allocations, and bumps the expense version like any other edit.
func TestCorrectionLeavesRevisionUnderTheEntryPattern(t *testing.T) {
	f := newReceiveBillFixture(t)
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRefused, 0, nil, "storage_mismatch")); err != nil {
		t.Fatal(err)
	}
	if err := f.store.ApplyReceiveOutcome(f.ctx, f.outcome(SubjectReceiveRefused, 1, nil, "storage_mismatch")); err != nil {
		t.Fatal(err)
	}
	var versionBefore, revisionsBefore int
	if err := f.db.QueryRowContext(f.ctx, `SELECT version FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, f.expense).Scan(&versionBefore); err != nil {
		t.Fatal(err)
	}
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, testutil.OrgID, f.expense).Scan(&revisionsBefore); err != nil {
		t.Fatal(err)
	}
	newLocation := uuid.New()
	corrected := []ReceiveAllocation{
		{LocationID: newLocation.String(), Quantity: 30},
		{LocationID: newLocation.String(), Quantity: 20},
	}
	if err := f.store.CorrectReceiveAllocations(f.ctx, f.expense, f.line, f.item, corrected, "u-manager"); err != nil {
		t.Fatalf("correct: %v", err)
	}
	var action string
	var details string
	var versionAfter, revisionsAfter int
	if err := f.db.QueryRowContext(f.ctx, `SELECT action, details::text FROM expenses.expense_revisions
		WHERE org_id=$1 AND expense_id=$2 ORDER BY revision DESC LIMIT 1`, testutil.OrgID, f.expense).Scan(&action, &details); err != nil {
		t.Fatalf("read latest revision: %v", err)
	}
	if err := f.db.QueryRowContext(f.ctx, `SELECT version FROM expenses.expenses WHERE org_id=$1 AND id=$2`, testutil.OrgID, f.expense).Scan(&versionAfter); err != nil {
		t.Fatal(err)
	}
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, testutil.OrgID, f.expense).Scan(&revisionsAfter); err != nil {
		t.Fatal(err)
	}
	if revisionsAfter != revisionsBefore+1 || action != "updated" {
		t.Fatalf("revisions %d -> %d, latest action %q; want one new updated revision", revisionsBefore, revisionsAfter, action)
	}
	var snapshot string
	if err := f.db.QueryRowContext(f.ctx, `SELECT snapshot::text FROM expenses.expense_revisions
		WHERE org_id=$1 AND expense_id=$2 ORDER BY revision DESC LIMIT 1`, testutil.OrgID, f.expense).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(snapshot, `"amount"`) || !strings.Contains(snapshot, `"lines"`) {
		t.Fatalf("revision snapshot = %s, want the expense as it stands", snapshot)
	}
	if !strings.Contains(string(details), "receive_correction") || !strings.Contains(string(details), f.line.String()) {
		t.Fatalf("revision details = %s, want the corrected line", details)
	}
	if versionAfter != versionBefore+1 {
		t.Fatalf("expense version %d -> %d, want +1", versionBefore, versionAfter)
	}
	posted := f.outbox(SubjectPurchasePosted)
	var payload struct {
		ExpenseVersion int `json:"expense_version"`
	}
	if err := json.Unmarshal(posted[len(posted)-1].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.ExpenseVersion != versionAfter {
		t.Fatalf("correction event expense_version = %d, want the stored version %d", payload.ExpenseVersion, versionAfter)
	}
}
