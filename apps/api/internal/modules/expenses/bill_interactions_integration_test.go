package expenses

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// assetBillWithLine saves a posted out bill on siteA whose one line registers an
// asset and names item. extra adds fields to that line (for example receive
// allocations). The assets module is on for the fixture.
func assetBillWithLine(t *testing.T, f acctScopeFixture, category, item string, extra map[string]any) billRef {
	t.Helper()
	f.assets.enabled = true
	line := map[string]any{
		"item_id": item, "description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000,
		"register_as_asset": true,
	}
	for k, v := range extra {
		line[k] = v
	}
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": category, "amount": "1000", "site_id": f.siteA.String(),
		"lines": []map[string]any{line},
	})
	if status != http.StatusCreated {
		t.Fatalf("create asset bill = %d %s, want 201", status, raw)
	}
	var created struct {
		ID    string `json:"id"`
		Lines []struct {
			ID string `json:"id"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || len(created.Lines) != 1 {
		t.Fatalf("decode asset bill %s: %v", raw, err)
	}
	return billRef{expense: created.ID, line: created.Lines[0].ID, item: item}
}

// voidBill voids one bill through the store, the call the void route makes. The
// acctScope roles hold no void permission, so the route is not reachable here.
func voidBill(t *testing.T, f acctScopeFixture, expenseID string) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	reason := "entered twice"
	if err := newTestExpenseStore(f.db).VoidEntry(ctx, VoidExpenseInput{
		ID: uuid.MustParse(expenseID), Actor: "u-admin", Reason: &reason,
	}); err != nil {
		t.Fatalf("void bill %s: %v", expenseID, err)
	}
}

// TestAssetLineBillRefusesLineReplacement: a bill whose line registers an asset
// keeps its lines. A replacement answers 409 and changes nothing, because the
// assets module made an asset from the stored line (rejectAssetLineReplacement).
func TestAssetLineBillRefusesLineReplacement(t *testing.T) {
	f, category := assetLineAPI(t)
	item := uuid.NewString()
	bill := assetBillWithLine(t, f, category, item, nil)

	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+bill.expense, map[string]any{
		"expected_version": 1,
		"lines": []map[string]any{{
			"item_id": item, "description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000,
		}},
	})
	if status != http.StatusConflict || !strings.Contains(string(raw), "cannot be replaced") {
		t.Fatalf("replacement of an asset line = %d %s, want 409 cannot be replaced", status, raw)
	}
	if got := flagsOf(t, f, bill.expense); len(got) != 1 || !got[0] {
		t.Fatalf("stored lines after refused replacement = %v, want one registered line", got)
	}
}

// TestAssetLineBillVoidReleasesReceiptLink: voiding a bill whose line registers an
// asset releases its receipt link (reason bill_voided), returns the receipt to the
// unbilled list and emits one finance.asset_line.voided for the bill.
func TestAssetLineBillVoidReleasesReceiptLink(t *testing.T) {
	f, category := assetLineAPI(t)
	item := uuid.New()
	bill := assetBillWithLine(t, f, category, item.String(), nil)
	r := f.receipt(t, f.siteA, item)
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("link = %d %s, want 201", status, raw)
	}

	voidBill(t, f, bill.expense)
	if n := f.activeLinks(t, bill); n != 0 {
		t.Fatalf("active links after void = %d, want 0", n)
	}
	var reason string
	if err := f.db.QueryRow(`SELECT unlinked_reason FROM expenses.receipt_links WHERE org_id=$1 AND expense_id=$2 AND batch_id=$3`,
		testutil.OrgID, bill.expense, r).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if reason != "bill_voided" {
		t.Fatalf("unlink reason = %q, want bill_voided", reason)
	}
	if n := assetEventCount(t, f, SubjectAssetLineVoided, bill.expense); n != 1 {
		t.Fatalf("finance.asset_line.voided events = %d, want 1", n)
	}
	if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); !ids[r.String()] {
		t.Fatal("the receipt did not return to the unbilled list after the bill void")
	}
}

// TestAssetLineBillVoidReleasesReceiveAllocations: a line that both registers an
// asset and carries receive allocations. Voiding the bill marks the allocations
// unlinked and emits the asset void, in one transaction.
func TestAssetLineBillVoidReleasesReceiveAllocations(t *testing.T) {
	f, category := assetLineAPI(t)
	allocations := []map[string]any{{"index": 0, "location_id": uuid.NewString(), "quantity": 2}}
	bill := assetBillWithLine(t, f, category, uuid.NewString(), map[string]any{"receive_allocations": allocations})

	voidBill(t, f, bill.expense)
	var live, released int
	if err := f.db.QueryRow(`SELECT count(*) FILTER (WHERE unlinked_at IS NULL), count(*) FILTER (WHERE unlinked_at IS NOT NULL)
		FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2`, testutil.OrgID, bill.expense).Scan(&live, &released); err != nil {
		t.Fatal(err)
	}
	if live != 0 || released != 1 {
		t.Fatalf("allocations live=%d released=%d after void, want live=0 released=1", live, released)
	}
	if n := assetEventCount(t, f, SubjectAssetLineVoided, bill.expense); n != 1 {
		t.Fatalf("finance.asset_line.voided events = %d, want 1", n)
	}
}

// TestBillReplacementStoresLineIDsAndTotal: a replacement without total_price stores
// quantity times unit_price as the line total, and the response names the stored
// line id. Receive-first removed the line_id foreign key, so the stored id is the
// only link a receipt holds.
func TestBillReplacementStoresLineIDsAndTotal(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)

	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+bill.expense, map[string]any{
		"expected_version": 1,
		"lines":            []map[string]any{{"item_id": item.String(), "description": "chicken", "quantity": 2, "unit_price": 500}},
	})
	if status != http.StatusOK {
		t.Fatalf("replacement = %d %s, want 200", status, raw)
	}
	var body struct {
		Lines []struct {
			ID string `json:"id"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || len(body.Lines) != 1 || body.Lines[0].ID == "" {
		t.Fatalf("replacement response names no line id: %s (%v)", raw, err)
	}
	var storedID string
	var total float64
	if err := f.db.QueryRow(`SELECT id::text, total_price::float8 FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2`,
		testutil.OrgID, bill.expense).Scan(&storedID, &total); err != nil {
		t.Fatal(err)
	}
	if storedID != body.Lines[0].ID {
		t.Fatalf("stored line id %s, response names %s", storedID, body.Lines[0].ID)
	}
	if total != 1000 {
		t.Fatalf("stored line total = %v, want 1000 (2 x 500)", total)
	}
}

// TestVoidDoesNotWaitForReceiptBatchLock: the void takes no receipt batch lock, so a
// transaction that holds one cannot make it wait. A link takes the receipt lock and
// then the bill's row lock; if void took the receipt lock after the row lock the
// two could deadlock.
func TestVoidDoesNotWaitForReceiptBatchLock(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("link = %d %s, want 201", status, raw)
	}

	// The test pool has one connection by default; the holder and the void need
	// their own.
	f.db.SetMaxOpenConns(4)
	t.Cleanup(func() { f.db.SetMaxOpenConns(1) })
	hold := holdReceiptLock(t, f, r)
	defer func() { _ = hold.Rollback() }()

	done := make(chan error, 1)
	go func() {
		ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
		reason := "entered twice"
		done <- newTestExpenseStore(f.db).VoidEntry(ctx, VoidExpenseInput{
			ID: uuid.MustParse(bill.expense), Actor: "u-admin", Reason: &reason,
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("void while the receipt lock is held: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("void waited for the receipt batch lock")
	}
}
