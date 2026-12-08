package expenses

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// chequeAllowedActionsOf reads one cheque through GET and returns its allowed_actions.
func chequeAllowedActionsOf(t *testing.T, h *chequeBounceHarness, who, chequeID string) []string {
	t.Helper()
	got := decodeChequeJSON[Cheque](t, h.req(t, h.tokens[who], http.MethodGet, "/api/v1/cheques/"+chequeID, ""), http.StatusOK)
	if got.AllowedActions == nil {
		t.Fatalf("%s: allowed_actions is null, want an array", who)
	}
	return got.AllowedActions
}

func assertAllowedActions(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s allowed_actions = %v, want %v", label, got, want)
	}
}

// TestChequeAllowedActionsIssuedLifecyclePerRole walks an issued cheque through
// the statuses it reaches and checks the owner and admin lists at each one.
// Only the owner gets reverse_bounce, and only on a cleared cheque.
func TestChequeAllowedActionsIssuedLifecyclePerRole(t *testing.T) {
	h := setupChequeBounceHarness(t)
	owner, admin := h.tokens["cb-owner"], h.tokens["cb-admin"]

	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"AA-100","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	assertAllowedActions(t, "created drafted (owner)", issued.AllowedActions, []string{"register", "cancel"})
	assertAllowedActions(t, "drafted (owner GET)", chequeAllowedActionsOf(t, h, "cb-owner", issued.ID), []string{"register", "cancel"})
	assertAllowedActions(t, "drafted (admin GET)", chequeAllowedActionsOf(t, h, "cb-admin", issued.ID), []string{"register", "cancel"})

	registered := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"register","sayad_id":"4100000000000001"}`), http.StatusOK)
	assertAllowedActions(t, "registered (transition response)", registered.AllowedActions, []string{"deliver", "cancel"})
	assertAllowedActions(t, "registered (owner GET)", chequeAllowedActionsOf(t, h, "cb-owner", issued.ID), []string{"deliver", "cancel"})

	delivered := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"deliver"}`), http.StatusOK)
	wantDelivered := []string{"clear", "bounce", "return"}
	assertAllowedActions(t, "delivered (transition response)", delivered.AllowedActions, wantDelivered)
	assertAllowedActions(t, "delivered (owner GET)", chequeAllowedActionsOf(t, h, "cb-owner", issued.ID), wantDelivered)
	assertAllowedActions(t, "delivered (admin GET)", chequeAllowedActionsOf(t, h, "cb-admin", issued.ID), wantDelivered)

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-02T12:00:00Z"}`), http.StatusOK)
	assertAllowedActions(t, "cleared (owner)", chequeAllowedActionsOf(t, h, "cb-owner", issued.ID), []string{"reverse_bounce"})
	assertAllowedActions(t, "cleared (admin)", chequeAllowedActionsOf(t, h, "cb-admin", issued.ID), []string{})
	for _, who := range []string{"cb-developer", "cb-accountant"} {
		if slices.Contains(chequeAllowedActionsOf(t, h, who, issued.ID), "reverse_bounce") {
			t.Fatalf("%s sees reverse_bounce on a cleared cheque", who)
		}
	}

	// The owner reverses the clearing. The cheque is bounced, so only return remains.
	_ = decodeChequeJSON[Cheque](t, h.req(t, owner, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/reverse-bounce",
		`{"reason":"خطای بانکی"}`), http.StatusOK)
	assertAllowedActions(t, "bounced (owner GET)", chequeAllowedActionsOf(t, h, "cb-owner", issued.ID), []string{"return"})
	assertAllowedActions(t, "bounced (admin GET)", chequeAllowedActionsOf(t, h, "cb-admin", issued.ID), []string{"return"})

	returned := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"return","reason":"عودت به صادرکننده"}`), http.StatusOK)
	assertAllowedActions(t, "returned (transition response)", returned.AllowedActions, []string{})

	// The list endpoint carries the same allowed_actions on every row.
	list := decodeChequeJSON[struct {
		Items []Cheque `json:"items"`
	}](t, h.req(t, owner, http.MethodGet, "/api/v1/cheques?direction=issued", ""), http.StatusOK)
	found := false
	for _, item := range list.Items {
		if item.ID == issued.ID {
			found = true
			assertAllowedActions(t, "returned (list row)", item.AllowedActions, []string{})
		}
	}
	if !found {
		t.Fatalf("cheque %s missing from list", issued.ID)
	}
}

// TestChequeAllowedActionsCancelledAndReceivedPerStatus covers cancel on an issued
// cheque and the received lifecycle: confirm, deposit, bounce, and transfer.
func TestChequeAllowedActionsCancelledAndReceivedPerStatus(t *testing.T) {
	h := setupChequeBounceHarness(t)
	admin := h.tokens["cb-admin"]

	drafted := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"AA-200","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":10000000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)
	cancelled := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+drafted.ID+"/transitions",
		`{"kind":"cancel","reason":"ابطال برگ"}`), http.StatusOK)
	assertAllowedActions(t, "cancelled", cancelled.AllowedActions, []string{})

	received := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6000111122223333","serial":"RC-200","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	assertAllowedActions(t, "received", received.AllowedActions, []string{"confirm", "return"})

	confirmed := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions",
		`{"kind":"confirm"}`), http.StatusOK)
	assertAllowedActions(t, "confirmed", confirmed.AllowedActions, []string{"deposit", "transfer", "return"})

	deposited := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions",
		`{"kind":"deposit"}`), http.StatusOK)
	assertAllowedActions(t, "deposited", deposited.AllowedActions, []string{"clear", "bounce"})

	bounced := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions",
		`{"kind":"bounce","reason":"برگشت چک"}`), http.StatusOK)
	assertAllowedActions(t, "received bounced", bounced.AllowedActions, []string{"return"})
	assertAllowedActions(t, "received bounced (owner GET)", chequeAllowedActionsOf(t, h, "cb-owner", received.ID), []string{"return"})

	transferable := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6000111122223344","serial":"RC-201","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+transferable.ID+"/transitions",
		`{"kind":"confirm"}`), http.StatusOK)
	transferred := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+transferable.ID+"/transitions",
		`{"kind":"transfer"}`), http.StatusOK)
	assertAllowedActions(t, "transferred", transferred.AllowedActions, []string{})
}

// TestExpensePaymentChequeLinkValidationAndConflict checks POST /expenses/{id}/payments
// with cheque_id: a valid link, and each refusal. A refused request writes no row.
func TestExpensePaymentChequeLinkValidationAndConflict(t *testing.T) {
	h := setupChequeBounceHarness(t)
	admin := h.tokens["cb-admin"]

	newBill := func(t *testing.T, amount string) Entry {
		t.Helper()
		return decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
			`{"type":"out","category_id":%q,"amount":%q,"counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"خرید چک"}`,
			h.outCatID, amount, h.supplierID, h.siteA,
		)), http.StatusCreated)
	}
	newIssued := func(t *testing.T, serial string, minor int64) Cheque {
		t.Helper()
		return decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
			`{"direction":"issued","serial":%q,"bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":%d,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
			serial, h.siteABankID, h.supplierID, minor,
		)), http.StatusCreated)
	}
	paymentRows := func(t *testing.T, chequeID string) int {
		t.Helper()
		var n int
		if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.payments WHERE org_id = $1 AND cheque_id = $2`, testutil.OrgID, chequeID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	payPath := func(entryID string) string { return "/api/v1/expenses/" + entryID + "/payments" }

	cheque := newIssued(t, "EP-1", 25000000)
	bill := newBill(t, "4000000")

	// Valid link: 201, the row carries cheque_id, and the cheque status is unchanged.
	payment := decodeChequeJSON[Payment](t, h.req(t, admin, http.MethodPost, payPath(bill.ID), fmt.Sprintf(
		`{"amount":"2500000","method":"cheque","cheque_id":%q}`, cheque.ID,
	)), http.StatusCreated)
	var linked string
	if err := h.db.QueryRow(`SELECT COALESCE(cheque_id::text, '') FROM expenses.payments WHERE org_id = $1 AND id = $2`,
		testutil.OrgID, payment.ID).Scan(&linked); err != nil {
		t.Fatal(err)
	}
	if linked != cheque.ID {
		t.Fatalf("payment cheque_id = %q, want %s", linked, cheque.ID)
	}
	if got := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodGet, "/api/v1/cheques/"+cheque.ID, ""), http.StatusOK); got.Status != ChequeStatusDrafted {
		t.Fatalf("cheque status after payment = %s, want drafted", got.Status)
	}

	// A second active link to the same cheque is refused with the new code.
	conflictBill := newBill(t, "4000000")
	requireAPIError(t, h.req(t, admin, http.MethodPost, payPath(conflictBill.ID), fmt.Sprintf(
		`{"amount":"2500000","method":"cheque","cheque_id":%q}`, cheque.ID,
	)), http.StatusConflict, apierr.ChequeAlreadyLinkedToPayment)
	if n := paymentRows(t, cheque.ID); n != 1 {
		t.Fatalf("payments linked to cheque after conflict = %d, want 1", n)
	}

	// Amount mismatch: the payment must equal the cheque amount.
	amountCheque := newIssued(t, "EP-2", 25000000)
	amountBill := newBill(t, "4000000")
	requireAPIError(t, h.req(t, admin, http.MethodPost, payPath(amountBill.ID), fmt.Sprintf(
		`{"amount":"1000000","method":"cheque","cheque_id":%q}`, amountCheque.ID,
	)), http.StatusBadRequest, apierr.InvalidAmount)
	if n := paymentRows(t, amountCheque.ID); n != 0 {
		t.Fatalf("payments linked to amount-mismatch cheque = %d, want 0", n)
	}

	// Direction mismatch: a received cheque cannot settle an outgoing expense payment.
	received := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","sayad_id":"6000111122223355","serial":"RC-300","bank_code":"MELLAT","drawer_party_id":%q,"amount_minor_units":30000000,"issue_date":"2026-12-01","due_date":"2026-12-05"}`,
		h.customerID,
	)), http.StatusCreated)
	directionBill := newBill(t, "3000000")
	requireAPIError(t, h.req(t, admin, http.MethodPost, payPath(directionBill.ID), fmt.Sprintf(
		`{"amount":"3000000","method":"cheque","cheque_id":%q}`, received.ID,
	)), http.StatusBadRequest, apierr.PaymentInvalidDirection)
	if n := paymentRows(t, received.ID); n != 0 {
		t.Fatalf("payments linked to direction-mismatch cheque = %d, want 0", n)
	}

	// cheque_id requires method cheque.
	methodCheque := newIssued(t, "EP-3", 25000000)
	methodBill := newBill(t, "4000000")
	requireAPIError(t, h.req(t, admin, http.MethodPost, payPath(methodBill.ID), fmt.Sprintf(
		`{"amount":"2500000","method":"cash","cheque_id":%q}`, methodCheque.ID,
	)), http.StatusBadRequest, apierr.PaymentInvalidMethod)
	if n := paymentRows(t, methodCheque.ID); n != 0 {
		t.Fatalf("payments linked to non-cheque method = %d, want 0", n)
	}

	// Unknown cheque: 404 and no row.
	requireAPIError(t, h.req(t, admin, http.MethodPost, payPath(methodBill.ID), fmt.Sprintf(
		`{"amount":"2500000","method":"cheque","cheque_id":%q}`, uuid.NewString(),
	)), http.StatusNotFound, apierr.ChequeNotFound)
}

// TestGuaranteeAllowedActionsPerStatus checks the guarantee transitions a caller
// with finance.guarantees.manage sees on the guarantee's site.
func TestGuaranteeAllowedActionsPerStatus(t *testing.T) {
	h := setupGuaranteesHarness(t)

	created := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"rent_deposit","expected_return_on":"2027-06-01","serial":"G-AA1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":200000000,"sayad_id":"7777888899990011"}`,
		h.partyPayeeID, h.siteABankID,
	)), http.StatusCreated)
	assertAllowedActions(t, "held (create response)", created.AllowedActions, []string{"return", "enforce"})

	for _, who := range []string{"chq-admin", "guar-site-a-only"} {
		got := decodeChequeJSON[Guarantee](t, h.req(t, who, http.MethodGet, "/api/v1/guarantees/"+created.ID, ""), http.StatusOK)
		assertAllowedActions(t, who+" held GET", got.AllowedActions, []string{"return", "enforce"})
	}

	enforced := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+created.ID+"/transitions",
		`{"kind":"enforce"}`), http.StatusOK)
	assertAllowedActions(t, "enforced", enforced.AllowedActions, []string{})

	second := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"contract","expected_return_on":"2027-07-01","serial":"G-AA2","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000000,"sayad_id":"7777888899990012"}`,
		h.partyPayeeID, h.siteABankID,
	)), http.StatusCreated)
	returned := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+second.ID+"/transitions",
		`{"kind":"return"}`), http.StatusOK)
	assertAllowedActions(t, "returned", returned.AllowedActions, []string{})
}
