package expenses

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// billRef is one bill saved over HTTP: its id and the id of its only line.
type billRef struct {
	expense string
	line    string
	item    string
}

// createHTTPBill saves a posted out bill on site siteID as acctScopeOrgWriter with
// two receive allocations on its one line. The allocations carry client indices;
// the server assigns them by position, so the stored indices are 0 and 1.
func (f acctScopeFixture) createHTTPBill(siteID uuid.UUID, clientIndices ...int) billRef {
	f.t.Helper()
	if len(clientIndices) == 0 {
		clientIndices = []int{0, 1}
	}
	item := uuid.NewString()
	allocs := make([]map[string]any, 0, len(clientIndices))
	for _, idx := range clientIndices {
		allocs = append(allocs, map[string]any{"index": idx, "location_id": uuid.NewString(), "quantity": 2})
	}
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": f.category, "amount": "1000", "site_id": siteID.String(),
		"lines": []map[string]any{{
			"item_id": item, "description": "chicken", "quantity": 2, "unit_price": 500, "total_price": 1000,
			"receive_allocations": allocs,
		}},
	})
	if status != http.StatusCreated {
		f.t.Fatalf("create bill = %d %s, want 201", status, raw)
	}
	var created struct {
		ID    string `json:"id"`
		Lines []struct {
			ID string `json:"id"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || len(created.Lines) != 1 {
		f.t.Fatalf("create bill decode %s: %v", raw, err)
	}
	return billRef{expense: created.ID, line: created.Lines[0].ID, item: item}
}

// refuseAllocation applies an inventory refusal for one allocation index of a bill.
func (f acctScopeFixture) refuseAllocation(b billRef, index int, code string) {
	f.t.Helper()
	f.outcome(SubjectReceiveRefused, b, index, nil, code)
}

// recordAllocation applies an inventory recorded outcome for one allocation index.
func (f acctScopeFixture) recordAllocation(b billRef, index int) {
	f.t.Helper()
	batch := uuid.New()
	f.outcome(SubjectReceiveRecorded, b, index, &batch, "")
}

func (f acctScopeFixture) outcome(subject string, b billRef, index int, batch *uuid.UUID, code string) {
	f.t.Helper()
	expenseID := uuid.MustParse(b.expense)
	lineID := uuid.MustParse(b.line)
	payload := map[string]any{
		"expense_id":       expenseID.String(),
		"line_id":          lineID.String(),
		"allocation_index": index,
		"request_id":       refs.ReceiveRequestID(testutil.OrgID, expenseID, lineID, index).String(),
	}
	if batch != nil {
		payload["batch_id"] = batch.String()
	}
	if code != "" {
		payload["error_code"] = code
	}
	env, err := outbox.NewCrossModuleEnvelope(subject, expenseID, testutil.OrgID, "u-manager", payload)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := newTestExpenseStore(f.db).ApplyReceiveOutcome(tenancy.WithOrg(context.Background(), testutil.OrgID), env); err != nil {
		f.t.Fatalf("apply %s: %v", subject, err)
	}
}

// voidBill voids the bill through the store. The writer fixture has no void
// permission, and the void itself is not under test here.
func (f acctScopeFixture) voidBill(b billRef) {
	f.t.Helper()
	if err := newTestExpenseStore(f.db).VoidEntry(tenancy.WithOrg(context.Background(), testutil.OrgID), VoidExpenseInput{ID: uuid.MustParse(b.expense), Actor: "u-manager"}); err != nil {
		f.t.Fatalf("void bill: %v", err)
	}
}

func correctionPath(b billRef) string {
	return "/api/v1/entries/" + b.expense + "/lines/" + b.line + "/receive-allocations"
}

func correctionBody(index int) map[string]any {
	return map[string]any{"allocations": []map[string]any{
		{"index": index, "location_id": uuid.NewString(), "quantity": 2},
		{"index": index, "location_id": uuid.NewString(), "quantity": 3},
	}}
}

// TestReceiveCorrectionHTTPSucceedsForEntryWriter corrects a refused line as an
// organization-level writer. The allocations go back to pending.
func TestReceiveCorrectionHTTPSucceedsForEntryWriter(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	b := f.createHTTPBill(f.siteA)
	f.refuseAllocation(b, 0, "storage_mismatch")
	f.refuseAllocation(b, 1, "storage_mismatch")
	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, correctionPath(b), correctionBody(0))
	if status != http.StatusOK {
		t.Fatalf("correction = %d %s, want 200", status, raw)
	}
	if !strings.Contains(string(raw), `"status":"pending"`) {
		t.Fatalf("correction response = %s, want pending allocations", raw)
	}
}

// TestReceiveCorrectionHTTPRefusesOtherSiteWriter: a site-A writer may not correct
// a line whose allocations point at site B, even on a site-A bill.
func TestReceiveCorrectionHTTPRefusesOtherSiteWriter(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	onSiteA := f.createHTTPBill(f.siteA)
	f.refuseAllocation(onSiteA, 0, "storage_mismatch")
	f.refuseAllocation(onSiteA, 1, "storage_mismatch")
	status, raw := f.do(acctScopeSiteWriter, http.MethodPut, correctionPath(onSiteA), correctionBody(0))
	if status != http.StatusForbidden {
		t.Fatalf("site A writer correcting into site B = %d %s, want 403", status, raw)
	}

	onSiteB := f.createHTTPBill(f.siteB)
	f.refuseAllocation(onSiteB, 0, "storage_mismatch")
	f.refuseAllocation(onSiteB, 1, "storage_mismatch")
	status, raw = f.do(acctScopeSiteWriter, http.MethodPut, correctionPath(onSiteB), correctionBody(0))
	if status != http.StatusForbidden {
		t.Fatalf("site A writer correcting a site B bill = %d %s, want 403", status, raw)
	}
}

// TestReceiveCorrectionHTTPMasksOwnWriterOnAnotherUploader: write.own on an entry
// another person uploaded answers not found, as the entry update route does.
func TestReceiveCorrectionHTTPMasksOwnWriterOnAnotherUploader(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	b := f.createHTTPBill(f.siteA)
	f.refuseAllocation(b, 0, "storage_mismatch")
	f.refuseAllocation(b, 1, "storage_mismatch")
	status, raw := f.do(acctScopeOwnWriter, http.MethodPut, correctionPath(b), correctionBody(0))
	if status != http.StatusNotFound || !strings.Contains(string(raw), "expense_not_found") {
		t.Fatalf("own writer correcting another uploader's bill = %d %s, want 404 expense_not_found", status, raw)
	}
	// The same writer's update route masks the same entry the same way.
	status, raw = f.do(acctScopeOwnWriter, http.MethodPut, "/api/v1/entries/"+b.expense, map[string]any{"expected_version": 1, "notes": "x"})
	if status != http.StatusNotFound {
		t.Fatalf("own writer updating another uploader's bill = %d %s, want 404", status, raw)
	}
}

// TestReceiveCorrectionHTTPRefusesPendingAndRecorded answers 409 when an
// allocation of the line is still pending or already recorded.
func TestReceiveCorrectionHTTPRefusesPendingAndRecorded(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	pending := f.createHTTPBill(f.siteA)
	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, correctionPath(pending), correctionBody(0))
	if status != http.StatusConflict || !strings.Contains(string(raw), "expense_receive_not_correctable") {
		t.Fatalf("correction with pending allocations = %d %s, want 409 expense_receive_not_correctable", status, raw)
	}

	recorded := f.createHTTPBill(f.siteA)
	f.refuseAllocation(recorded, 0, "storage_mismatch")
	f.recordAllocation(recorded, 1)
	status, raw = f.do(acctScopeOrgWriter, http.MethodPut, correctionPath(recorded), correctionBody(0))
	if status != http.StatusConflict || !strings.Contains(string(raw), "expense_receive_not_correctable") {
		t.Fatalf("correction with a recorded allocation = %d %s, want 409 expense_receive_not_correctable", status, raw)
	}
}

// TestReceiveCorrectionHTTPRefusesVoidedEntry answers 409 expense_voided and
// changes nothing.
func TestReceiveCorrectionHTTPRefusesVoidedEntry(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	b := f.createHTTPBill(f.siteA)
	f.refuseAllocation(b, 0, "storage_mismatch")
	f.refuseAllocation(b, 1, "storage_mismatch")
	f.voidBill(b)
	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, correctionPath(b), correctionBody(0))
	if status != http.StatusConflict || !strings.Contains(string(raw), "expense_voided") {
		t.Fatalf("correction on voided bill = %d %s, want 409 expense_voided", status, raw)
	}
}

// TestReceiveBillLinesReplacementAnswers409 covers finding 4: with allocations on
// the bill, replacing its lines answers 409 (never a foreign-key 500), while a
// notes-only edit still works.
func TestReceiveBillLinesReplacementAnswers409(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	b := f.createHTTPBill(f.siteA)

	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+b.expense, map[string]any{"expected_version": 1, "notes": "delivered"})
	if status != http.StatusOK {
		t.Fatalf("notes-only edit on bill with allocations = %d %s, want 200", status, raw)
	}
	replacement := []map[string]any{{"item_id": b.item, "description": "lamb", "quantity": 2, "unit_price": 500, "total_price": 1000}}
	status, raw = f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+b.expense, map[string]any{"expected_version": 2, "lines": replacement})
	if status != http.StatusConflict || !strings.Contains(string(raw), "expense_receive_linked") {
		t.Fatalf("line replacement on bill with allocations = %d %s, want 409 expense_receive_linked", status, raw)
	}

	// A refused, then voided, bill: the lines stay referenced and the replacement is still refused.
	f.refuseAllocation(b, 0, "storage_mismatch")
	f.refuseAllocation(b, 1, "storage_mismatch")
	f.voidBill(b)
	status, raw = f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+b.expense, map[string]any{"expected_version": 2, "lines": replacement})
	if status == http.StatusInternalServerError {
		t.Fatalf("line replacement after void = 500 %s, want a 4xx", raw)
	}
	if status != http.StatusConflict {
		t.Fatalf("line replacement after void = %d %s, want 409", status, raw)
	}
}

// TestReceiveAllocationIndexIsAssignedByPosition covers finding 3: client indices
// are ignored, so duplicate or negative values store 0 and 1 and answer 201.
func TestReceiveAllocationIndexIsAssignedByPosition(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, indices := range [][]int{{0, 0}, {-1, 7}} {
		b := f.createHTTPBill(f.siteA, indices...)
		rows := f.allocationIndices(b)
		if len(rows) != 2 || rows[0] != 0 || rows[1] != 1 {
			t.Fatalf("stored indices for client %v = %v, want [0 1]", indices, rows)
		}
	}
}

// allocationIndices reads the stored allocation indices of one bill.
func (f acctScopeFixture) allocationIndices(b billRef) []int {
	f.t.Helper()
	rows, err := f.db.Query(`SELECT allocation_index FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2 ORDER BY allocation_index`, testutil.OrgID, uuid.MustParse(b.expense))
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []int
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			f.t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

// TestReceiveBillRestoreAndVoidNeverReachTheForeignKey covers finding 4 for the
// revision restore route: restoring an earlier revision of a bill with allocations
// answers 409 while the lines are referenced, and after a void every allowed
// action answers a client error instead of a foreign-key failure.
func TestReceiveBillRestoreAndVoidNeverReachTheForeignKey(t *testing.T) {
	f := newAcctScopeFixture(t)
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	b := f.createHTTPBill(f.siteA)
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries/"+b.expense+"/revisions/1/restore", map[string]any{"expected_version": 1})
	if status != http.StatusConflict {
		t.Fatalf("restore of revision 1 on a bill with allocations = %d %s, want 409", status, raw)
	}

	f.refuseAllocation(b, 0, "storage_mismatch")
	f.refuseAllocation(b, 1, "storage_mismatch")
	f.voidBill(b)
	status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries/"+b.expense+"/revisions/1/restore", map[string]any{"expected_version": 2})
	if status != http.StatusConflict {
		t.Fatalf("restore on a voided bill = %d %s, want 409", status, raw)
	}
	status, raw = f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+b.expense, map[string]any{"expected_version": 2, "notes": "late"})
	if status != http.StatusConflict {
		t.Fatalf("edit of a voided bill = %d %s, want 409", status, raw)
	}
}
