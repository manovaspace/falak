package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// acctScopeDescriber answers every receipt summary as accessible, so the link
// routes can be read end to end without the inventory module.
type acctScopeDescriber struct{}

func (acctScopeDescriber) DescribeMany(_ context.Context, targets []refs.Ref) ([]refs.Summary, error) {
	out := make([]refs.Summary, 0, len(targets))
	for _, ref := range targets {
		out = append(out, refs.Summary{Ref: ref, Accessible: true, Label: "Receive · 2026-12-04 · 1 lines", Status: "awaiting_invoice"})
	}
	return out, nil
}

// enableLines turns on bill lines for the organization, as the line-item tests do.
func (f acctScopeFixture) enableLines(t *testing.T) {
	t.Helper()
	if _, err := newTestExpenseStore(f.db).SaveFieldConfig(tenancy.WithOrg(context.Background(), testutil.OrgID), OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
}

// receiptStore is a store over the fixture's database. Projection tests feed it the
// envelopes inventory would emit.
func (f acctScopeFixture) receiptStore() *PostgresStore {
	return newTestExpenseStore(f.db)
}

func (f acctScopeFixture) receiptEnvelope(t *testing.T, batch uuid.UUID, site uuid.UUID, item uuid.UUID, qty string) messagebus.Envelope {
	t.Helper()
	env, err := outbox.NewCrossModuleEnvelope(SubjectReceiveRecorded, batch, testutil.OrgID, "u-staff", map[string]any{
		"batch_id": batch.String(), "site_id": site.String(), "received_at": "2026-12-04T09:00:00Z",
		"supplier_party_id": nil,
		"lines": []map[string]any{{
			"item_id": item.String(), "location_id": uuid.NewString(), "quantity": qty,
		}},
	})
	if err != nil {
		t.Fatalf("envelope: %v", err)
	}
	return env
}

// project feeds one receive-first envelope to the finance consumer.
func (f acctScopeFixture) project(t *testing.T, env messagebus.Envelope) {
	t.Helper()
	if err := f.receiptStore().ApplyReceiveOutcome(context.Background(), env); err != nil {
		t.Fatalf("project receipt: %v", err)
	}
}

// receipt creates an unbilled receipt on a site for one item and returns its batch.
func (f acctScopeFixture) receipt(t *testing.T, site uuid.UUID, item uuid.UUID) uuid.UUID {
	t.Helper()
	batch := uuid.New()
	f.project(t, f.receiptEnvelope(t, batch, site, item, "5"))
	return batch
}

// billOn saves an out bill with one line of item on the given site, as the org writer.
func (f acctScopeFixture) billOn(t *testing.T, who string, site uuid.UUID, item uuid.UUID) billRef {
	t.Helper()
	f.enableLines(t)
	status, raw := f.do(who, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": f.category, "amount": "1000", "site_id": site.String(),
		"lines": []map[string]any{{
			"item_id": item.String(), "description": "chicken", "quantity": 2, "unit_price": 500, "total_price": 1000,
		}},
	})
	if status != http.StatusCreated {
		t.Fatalf("create bill = %d %s, want 201", status, raw)
	}
	var created struct {
		ID    string `json:"id"`
		Lines []struct {
			ID string `json:"id"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || len(created.Lines) != 1 {
		t.Fatalf("decode bill %s: %v", raw, err)
	}
	return billRef{expense: created.ID, line: created.Lines[0].ID, item: item.String()}
}

// linkURL is the receipt-links route of one bill line.
func linkURL(b billRef) string {
	return "/api/v1/entries/" + b.expense + "/lines/" + b.line + "/receipt-links"
}

func (f acctScopeFixture) link(t *testing.T, who string, b billRef, batches ...uuid.UUID) (int, []byte) {
	t.Helper()
	ids := make([]string, 0, len(batches))
	for _, id := range batches {
		ids = append(ids, id.String())
	}
	return f.do(who, http.MethodPost, linkURL(b), map[string]any{"batch_ids": ids})
}

func (f acctScopeFixture) unbilledIDs(t *testing.T, who, query string) (int, []byte, map[string]bool) {
	t.Helper()
	status, raw := f.do(who, http.MethodGet, "/api/v1/unbilled-receipts"+query, nil)
	ids := map[string]bool{}
	if status != http.StatusOK {
		return status, raw, ids
	}
	var body struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode unbilled: %v", err)
	}
	for _, item := range body.Items {
		ids[item.ID] = true
	}
	return status, raw, ids
}

func (f acctScopeFixture) activeLinks(t *testing.T, b billRef) int {
	t.Helper()
	var n int
	if err := f.db.QueryRowContext(context.Background(), `SELECT count(*) FROM expenses.receipt_links
		WHERE org_id=$1 AND expense_id=$2 AND line_id=$3 AND unlinked_at IS NULL`, testutil.OrgID, b.expense, b.line).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f acctScopeFixture) unbilledRows(t *testing.T, batch uuid.UUID) int {
	t.Helper()
	var n int
	if err := f.db.QueryRowContext(context.Background(), `SELECT count(*) FROM expenses.unbilled_receipts
		WHERE org_id=$1 AND batch_id=$2`, testutil.OrgID, batch).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestReceiptProjectionOneRowAfterRedelivery: the same envelope twice, and a
// replay of the same receive under a new envelope id, leave one receipt with its
// lines.
func TestReceiptProjectionOneRowAfterRedelivery(t *testing.T) {
	f := newAcctScopeFixture(t)
	batch := uuid.New()
	env := f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5")
	f.project(t, env)
	f.project(t, env)
	f.project(t, f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5"))
	if n := f.unbilledRows(t, batch); n != 1 {
		t.Fatalf("receipt rows = %d, want 1", n)
	}
	var lines int
	if err := f.db.QueryRow(`SELECT count(*) FROM expenses.unbilled_receipt_lines WHERE org_id=$1 AND batch_id=$2`, testutil.OrgID, batch).Scan(&lines); err != nil {
		t.Fatal(err)
	}
	if lines != 1 {
		t.Fatalf("receipt lines = %d, want 1 (the first delivery)", lines)
	}
}

// TestReceiptVoidBeforeRecordLeavesNothing: a void that reaches finance first is
// kept as a tombstone, and the late record writes no receipt.
func TestReceiptVoidBeforeRecordLeavesNothing(t *testing.T) {
	f := newAcctScopeFixture(t)
	batch := uuid.New()
	voidEnv, err := outbox.NewCrossModuleEnvelope(SubjectReceiveVoided, batch, testutil.OrgID, "u-staff", map[string]any{"batch_id": batch.String()})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.receiptStore().ApplyReceiveVoided(context.Background(), voidEnv); err != nil {
		t.Fatalf("void first: %v", err)
	}
	f.project(t, f.receiptEnvelope(t, batch, f.siteA, uuid.New(), "5"))
	if n := f.unbilledRows(t, batch); n != 0 {
		t.Fatalf("receipt rows after void-first = %d, want 0", n)
	}
	status, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, "")
	if status != http.StatusOK || ids[batch.String()] {
		t.Fatalf("unbilled list shows a voided receipt (status %d)", status)
	}
}

// TestReceiptOneBillTwoReceivesAndOneReceiptTwoBills: one bill line links two
// receipts, one receipt links a second bill, and linked receipts leave the list.
func TestReceiptOneBillTwoReceivesAndOneReceiptTwoBills(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill1 := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	bill2 := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r1 := f.receipt(t, f.siteA, uuid.MustParse(bill1.item))
	r2 := f.receipt(t, f.siteA, uuid.MustParse(bill1.item))
	open := f.receipt(t, f.siteA, uuid.MustParse(bill1.item))

	status, raw := f.link(t, acctScopeOrgWriter, bill1, r1, r2)
	if status != http.StatusCreated {
		t.Fatalf("link two receipts = %d %s, want 201", status, raw)
	}
	if n := f.activeLinks(t, bill1); n != 2 {
		t.Fatalf("bill 1 active links = %d, want 2", n)
	}
	if status, raw := f.link(t, acctScopeOrgWriter, bill2, r1); status != http.StatusCreated {
		t.Fatalf("second bill links r1 = %d %s, want 201", status, raw)
	}
	_, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, "")
	if ids[r1.String()] || ids[r2.String()] {
		t.Fatal("a linked receipt is still on the unbilled list")
	}
	if !ids[open.String()] {
		t.Fatal("the open receipt is missing from the unbilled list")
	}
}

// TestReceiptLinkCorrectionsDoNotDoubleCount: a repeated link is refused, and an
// unlink followed by a relink leaves one active link.
func TestReceiptLinkCorrectionsDoNotDoubleCount(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("link = %d %s, want 201", status, raw)
	}
	status, raw := f.link(t, acctScopeOrgWriter, bill, r)
	if status != http.StatusConflict || !strings.Contains(string(raw), "receipt_already_linked") {
		t.Fatalf("second link = %d %s, want 409 receipt_already_linked", status, raw)
	}
	if n := f.activeLinks(t, bill); n != 1 {
		t.Fatalf("active links after refused repeat = %d, want 1", n)
	}
	if status, raw := f.do(acctScopeOrgWriter, http.MethodDelete, linkURL(bill)+"/"+r.String(), nil); status != http.StatusOK {
		t.Fatalf("unlink = %d %s, want 200", status, raw)
	}
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("relink = %d %s, want 201", status, raw)
	}
	if n := f.activeLinks(t, bill); n != 1 {
		t.Fatalf("active links after relink = %d, want 1", n)
	}
}

// TestReceiptLinkRefusesOtherOwnersAndForeignSites: a write.own caller gets 404 on
// a bill it did not create, and 403 on a receipt of another site.
func TestReceiptLinkRefusesOtherOwnersAndForeignSites(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	orgBill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	siteR := f.receipt(t, f.siteA, item)
	foreignR := f.receipt(t, f.siteB, item)

	if status, raw := f.link(t, acctScopeOwnWriter, orgBill, siteR); status != http.StatusNotFound {
		t.Fatalf("own writer on another's bill = %d %s, want 404", status, raw)
	}
	ownBill := f.billOn(t, acctScopeOwnWriter, f.siteA, item)
	if status, raw := f.link(t, acctScopeOwnWriter, ownBill, foreignR); status != http.StatusForbidden {
		t.Fatalf("link to a receipt on site B = %d %s, want 403", status, raw)
	}
	if status, raw := f.link(t, acctScopeSiteWriter, orgBill, siteR); status != http.StatusCreated {
		t.Fatalf("site A writer link on site A = %d %s, want 201", status, raw)
	}
	siteBBill := f.billOn(t, acctScopeOrgWriter, f.siteB, item)
	if status, raw := f.link(t, acctScopeSiteWriter, siteBBill, f.receipt(t, f.siteA, item)); status != http.StatusForbidden {
		t.Fatalf("site A writer on a site B bill = %d %s, want 403", status, raw)
	}
}

// TestReceiptLinkRefusesItemMismatch: a receipt without stock of the line's item
// cannot take the link.
func TestReceiptLinkRefusesItemMismatch(t *testing.T) {
	f := newAcctScopeFixture(t)
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, uuid.New())
	r := f.receipt(t, f.siteA, uuid.New())
	status, raw := f.link(t, acctScopeOrgWriter, bill, r)
	if status != http.StatusConflict || !strings.Contains(string(raw), "receipt_item_mismatch") {
		t.Fatalf("mismatched link = %d %s, want 409 receipt_item_mismatch", status, raw)
	}
}

// TestUnbilledReceiptsSiteScopeAndNoPrices: a site writer sees only its site, asks
// for another site and is refused, and the raw list carries no price field.
func TestUnbilledReceiptsSiteScopeAndNoPrices(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	a := f.receipt(t, f.siteA, item)
	b := f.receipt(t, f.siteB, item)

	status, raw, ids := f.unbilledIDs(t, acctScopeOrgWriter, "")
	if status != http.StatusOK || !ids[a.String()] || !ids[b.String()] {
		t.Fatalf("org writer list = %d %s, want both receipts", status, raw)
	}
	status, raw, ids = f.unbilledIDs(t, acctScopeSiteWriter, "")
	if status != http.StatusOK || !ids[a.String()] || ids[b.String()] {
		t.Fatalf("site A writer list = %d %s, want site A only", status, raw)
	}
	for _, forbidden := range []string{"price", "amount", "cost", "unit_price", "total"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("unbilled list leaks %q: %s", forbidden, raw)
		}
	}
	if status, raw, _ := f.unbilledIDs(t, acctScopeSiteWriter, "?site_id="+f.siteB.String()); status != http.StatusForbidden {
		t.Fatalf("site A writer asks for site B = %d %s, want 403", status, raw)
	}
}

// TestReceiptVoidReleasesLinkAndHidesReceipt: a receive void after a link releases
// the link with its reason and keeps the receipt off the unbilled list.
func TestReceiptVoidReleasesLinkAndHidesReceipt(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("link = %d %s", status, raw)
	}
	voidEnv, err := outbox.NewCrossModuleEnvelope(SubjectReceiveVoided, r, testutil.OrgID, "u-staff", map[string]any{"batch_id": r.String()})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.receiptStore().ApplyReceiveVoided(context.Background(), voidEnv); err != nil {
		t.Fatalf("void: %v", err)
	}
	if n := f.activeLinks(t, bill); n != 0 {
		t.Fatalf("active links after void = %d, want 0", n)
	}
	var reason string
	if err := f.db.QueryRow(`SELECT unlinked_reason FROM expenses.receipt_links WHERE org_id=$1 AND batch_id=$2`, testutil.OrgID, r).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if reason != "receive_voided" {
		t.Fatalf("unlink reason = %q, want receive_voided", reason)
	}
	if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); ids[r.String()] {
		t.Fatal("a voided receipt is on the unbilled list")
	}
}

// twoItemEnvelope is a receive-first record with two stock lines of different items.
func (f acctScopeFixture) twoItemEnvelope(t *testing.T, batch, site, itemA, itemB uuid.UUID) messagebus.Envelope {
	t.Helper()
	env, err := outbox.NewCrossModuleEnvelope(SubjectReceiveRecorded, batch, testutil.OrgID, "u-staff", map[string]any{
		"batch_id": batch.String(), "site_id": site.String(), "received_at": "2026-12-04T09:00:00Z",
		"supplier_party_id": nil,
		"lines": []map[string]any{
			{"item_id": itemA.String(), "location_id": uuid.NewString(), "quantity": "5"},
			{"item_id": itemB.String(), "location_id": uuid.NewString(), "quantity": "3"},
		},
	})
	if err != nil {
		t.Fatalf("envelope: %v", err)
	}
	return env
}

// TestReceiptBillVoidReleasesLinkAndReturnsReceipt: voiding a bill through either
// void path releases its receipt links with reason bill_voided, and the receipt
// is listed as unbilled again.
func TestReceiptBillVoidReleasesLinkAndReturnsReceipt(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := newTestExpenseStore(f.db)
	for _, void := range []func(VoidExpenseInput) error{
		func(in VoidExpenseInput) error { return store.VoidEntry(ctx, in) },
		func(in VoidExpenseInput) error { return store.VoidExpense(ctx, in) },
	} {
		bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
		r := f.receipt(t, f.siteA, item)
		if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
			t.Fatalf("link = %d %s, want 201", status, raw)
		}
		if err := void(VoidExpenseInput{ID: uuid.MustParse(bill.expense), Actor: "u-manager"}); err != nil {
			t.Fatalf("void bill: %v", err)
		}
		if n := f.activeLinks(t, bill); n != 0 {
			t.Fatalf("active links after bill void = %d, want 0", n)
		}
		var reason string
		if err := f.db.QueryRow(`SELECT unlinked_reason FROM expenses.receipt_links WHERE org_id=$1 AND batch_id=$2`, testutil.OrgID, r).Scan(&reason); err != nil {
			t.Fatal(err)
		}
		if reason != "bill_voided" {
			t.Fatalf("unlink reason = %q, want bill_voided", reason)
		}
		if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); !ids[r.String()] {
			t.Fatal("receipt released by a bill void is missing from the unbilled list")
		}
	}
}

// TestReceiptBillLinesReplacementWithLinkHistory: an active link refuses line
// replacement with 409 expense_receive_linked; once the link is released the
// replacement answers 200 and the released link row stays as history.
func TestReceiptBillLinesReplacementWithLinkHistory(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)
	if status, raw := f.link(t, acctScopeOrgWriter, bill, r); status != http.StatusCreated {
		t.Fatalf("link = %d %s, want 201", status, raw)
	}
	replacement := []map[string]any{{"item_id": item.String(), "description": "chicken", "quantity": 2, "unit_price": 500, "total_price": 1000}}
	status, raw := f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+bill.expense, map[string]any{"expected_version": 1, "lines": replacement})
	if status != http.StatusConflict || !strings.Contains(string(raw), "expense_receive_linked") {
		t.Fatalf("replacement with an active link = %d %s, want 409 expense_receive_linked", status, raw)
	}
	if status, raw := f.do(acctScopeOrgWriter, http.MethodDelete, linkURL(bill)+"/"+r.String(), nil); status != http.StatusOK {
		t.Fatalf("unlink = %d %s, want 200", status, raw)
	}
	status, raw = f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/entries/"+bill.expense, map[string]any{"expected_version": 1, "lines": replacement})
	if status != http.StatusOK {
		t.Fatalf("replacement after unlink = %d %s, want 200", status, raw)
	}
	var history int
	if err := f.db.QueryRow(`SELECT count(*) FROM expenses.receipt_links WHERE org_id=$1 AND expense_id=$2 AND batch_id=$3 AND unlinked_at IS NOT NULL`,
		testutil.OrgID, bill.expense, r).Scan(&history); err != nil {
		t.Fatal(err)
	}
	if history != 1 {
		t.Fatalf("released link history rows = %d, want 1", history)
	}
}

// TestReceiptPartialItemLinkStaysListed: a receipt with items A and B, linked only
// for A, stays on the unbilled list; linking B as well takes it off.
func TestReceiptPartialItemLinkStaysListed(t *testing.T) {
	f := newAcctScopeFixture(t)
	itemA, itemB := uuid.New(), uuid.New()
	billA := f.billOn(t, acctScopeOrgWriter, f.siteA, itemA)
	billB := f.billOn(t, acctScopeOrgWriter, f.siteA, itemB)
	batch := uuid.New()
	f.project(t, f.twoItemEnvelope(t, batch, f.siteA, itemA, itemB))
	if status, raw := f.link(t, acctScopeOrgWriter, billA, batch); status != http.StatusCreated {
		t.Fatalf("link item A = %d %s, want 201", status, raw)
	}
	if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); !ids[batch.String()] {
		t.Fatal("receipt with item B still unlinked is missing from the unbilled list")
	}
	receipts, err := newTestExpenseStore(f.db).ReceiptsByBatch(tenancy.WithOrg(context.Background(), testutil.OrgID), []uuid.UUID{batch})
	if err != nil {
		t.Fatal(err)
	}
	if receipts[batch].Linked {
		t.Fatal("receipt with item B unlinked reports Linked = true")
	}
	if status, raw := f.link(t, acctScopeOrgWriter, billB, batch); status != http.StatusCreated {
		t.Fatalf("link item B = %d %s, want 201", status, raw)
	}
	if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); ids[batch.String()] {
		t.Fatal("receipt with every item linked is still on the unbilled list")
	}
	receipts, err = newTestExpenseStore(f.db).ReceiptsByBatch(tenancy.WithOrg(context.Background(), testutil.OrgID), []uuid.UUID{batch})
	if err != nil {
		t.Fatal(err)
	}
	if !receipts[batch].Linked {
		t.Fatal("receipt with every item linked reports Linked = false")
	}
}

// TestReceiptLinkRunsUnderRuntimeRole: the link runs as a non-owner role holding the
// runtime grants of the migration (SELECT, INSERT on the receipts; SELECT, INSERT,
// UPDATE on the links), under forced row-level security. FOR SHARE on the receipts
// needs UPDATE, which the runtime role does not hold.
func TestReceiptLinkRunsUnderRuntimeRole(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)

	role := "falak_621_rt_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, stmt := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA expenses TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, UPDATE ON expenses.expenses TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON expenses.expense_lines TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON expenses.unbilled_receipts TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON expenses.unbilled_receipt_lines TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON expenses.voided_receipts TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE ON expenses.receipt_links TO "%s"`, role),
	} {
		if _, err := f.db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	t.Cleanup(func() {
		_, _ = f.db.Exec(fmt.Sprintf(`DROP OWNED BY "%s"`, role))
		_, _ = f.db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role))
	})
	// The test pool has one connection; the role stays on it for the store calls below.
	t.Cleanup(func() { _, _ = f.db.Exec(`RESET ROLE`) })
	if _, err := f.db.Exec(fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	var who string
	if err := f.db.QueryRow(`SELECT current_user`).Scan(&who); err != nil || who != role {
		t.Fatalf("current_user = %q (%v), want %q", who, err, role)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	links, err := newTestExpenseStore(f.db).LinkReceipts(ctx, uuid.MustParse(bill.expense), uuid.MustParse(bill.line), item, []uuid.UUID{r}, "u-staff")
	if err != nil {
		t.Fatalf("LinkReceipts under runtime role: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("links = %d, want 1", len(links))
	}
}

// holdReceiptLock opens a transaction that holds the receipt batch lock of finance,
// the way a concurrent link, void or projection would.
func holdReceiptLock(t *testing.T, f acctScopeFixture, batch uuid.UUID) *sql.Tx {
	t.Helper()
	tx, err := f.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	key := "expenses.receipt:" + testutil.OrgID.String() + ":" + batch.String()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	return tx
}

// TestReceiptBatchLockSerializesLinkVoidAndProjection: while another transaction
// holds a receipt's batch lock, a link, a receive void and a receive projection of
// that receipt all wait. Once it commits they finish, and the link never stays
// active on a voided receipt.
func TestReceiptBatchLockSerializesLinkVoidAndProjection(t *testing.T) {
	f := newAcctScopeFixture(t)
	item := uuid.New()
	bill := f.billOn(t, acctScopeOrgWriter, f.siteA, item)
	r := f.receipt(t, f.siteA, item)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	store := newTestExpenseStore(f.db)
	voidEnv, err := outbox.NewCrossModuleEnvelope(SubjectReceiveVoided, r, testutil.OrgID, "u-staff", map[string]any{"batch_id": r.String()})
	if err != nil {
		t.Fatal(err)
	}
	replayEnv := f.receiptEnvelope(t, r, f.siteA, item, "5")

	// The test pool has one connection by default; the holder and the three
	// contenders need their own.
	f.db.SetMaxOpenConns(4)
	t.Cleanup(func() { f.db.SetMaxOpenConns(1) })
	holder := holdReceiptLock(t, f, r)
	linkDone := make(chan error, 1)
	voidDone := make(chan error, 1)
	projectDone := make(chan error, 1)
	go func() {
		_, err := store.LinkReceipts(ctx, uuid.MustParse(bill.expense), uuid.MustParse(bill.line), item, []uuid.UUID{r}, "u-staff")
		linkDone <- err
	}()
	go func() { voidDone <- store.ApplyReceiveVoided(ctx, voidEnv) }()
	go func() { projectDone <- store.ApplyReceiveOutcome(ctx, replayEnv) }()

	select {
	case err := <-linkDone:
		t.Fatalf("LinkReceipts finished (err %v) while another transaction held the receipt batch lock", err)
	case err := <-voidDone:
		t.Fatalf("ApplyReceiveVoided finished (err %v) while another transaction held the receipt batch lock", err)
	case err := <-projectDone:
		t.Fatalf("ApplyReceiveOutcome finished (err %v) while another transaction held the receipt batch lock", err)
	case <-time.After(500 * time.Millisecond):
	}
	if err := holder.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, done := range []chan error{linkDone, voidDone, projectDone} {
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, ErrReceiptVoided) {
				t.Fatalf("serialized call: %v", err)
			}
		case <-time.After(20 * time.Second):
			t.Fatal("serialized call did not finish after the lock was released")
		}
	}
	if n := f.activeLinks(t, bill); n != 0 {
		t.Fatalf("active link on a voided receipt = %d, want 0", n)
	}
	if _, _, ids := f.unbilledIDs(t, acctScopeOrgWriter, ""); ids[r.String()] {
		t.Fatal("voided receipt is on the unbilled list")
	}
}
