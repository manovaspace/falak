package receipts

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const payerTestCategoryID = "6f2f0f0e-0000-4000-8000-000000000001"

// payerReceiverStore records the receipt the workflow writes and answers the
// reference lookups from its fields. The embedded Store panics on any method a
// test does not set up.
type payerReceiverStore struct {
	Store

	bank        BankAccount
	bankErr     error
	receiver    Receiver
	receiverErr error

	receipt     Receipt
	inserted    *ReceiptInsert
	updated     *ReceiptUpdate
	bankLookups int
}

func (s *payerReceiverStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return OrgFieldConfig{}, nil
}

func (s *payerReceiverStore) CategoryActive(context.Context, uuid.UUID) (bool, error) {
	return true, nil
}

func (s *payerReceiverStore) CategoryNames(context.Context, uuid.UUID) (string, string, error) {
	return "پایه", "Base", nil
}

func (s *payerReceiverStore) BankAccount(_ context.Context, _ uuid.UUID) (BankAccount, error) {
	s.bankLookups++
	return s.bank, s.bankErr
}

func (s *payerReceiverStore) Receiver(_ context.Context, _ uuid.UUID) (Receiver, error) {
	return s.receiver, s.receiverErr
}

func (s *payerReceiverStore) InsertReceipt(_ context.Context, insert ReceiptInsert) error {
	s.inserted = &insert
	return nil
}

func (s *payerReceiverStore) Receipt(context.Context, string) (Receipt, *string, error) {
	return s.receipt, nil, nil
}

func (s *payerReceiverStore) UpdateReceipt(_ context.Context, update ReceiptUpdate) error {
	s.updated = &update
	return nil
}

func payerReceiverApp(store *payerReceiverStore) *fiber.App {
	handler := Handler{Store: store}
	app := newTestApp()
	app.Post("/receipts", handler.create)
	app.Put("/receipts/:id", handler.update)
	return app
}

// postReceiptForm posts the form the create endpoint reads. Values are encoded
// so the amounts and ids reach the handler unchanged.
func postReceiptForm(t *testing.T, app *fiber.App, fields url.Values) (int, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/receipts", strings.NewReader(fields.Encode()))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	contents, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(contents)
}

func baseReceiptForm(extra url.Values) url.Values {
	fields := url.Values{"category_id": {payerTestCategoryID}, "amount": {"10"}}
	for key, values := range extra {
		fields[key] = values
	}
	return fields
}

func activeBank(id uuid.UUID) BankAccount {
	return BankAccount{ID: id.String(), HolderName: "Ali Rezaei", BankName: "Mellat", IsActive: true}
}

func TestCreateTreatsZeroPaidAmountAsNoPayment(t *testing.T) {
	store := &payerReceiverStore{receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{"paid_amount": {"0"}}))
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %s, want 201", status, body)
	}
	if store.inserted == nil || store.inserted.InitialPayment != nil {
		t.Fatalf("inserted = %+v, want a receipt with no initial payment", store.inserted)
	}
}

func TestCreateRecordsPositivePaymentWithItsPayer(t *testing.T) {
	payer := uuid.New()
	store := &payerReceiverStore{bank: activeBank(payer), receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{
		"paid_amount": {"4"}, "payer_account_id": {payer.String()},
	}))
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %s, want 201", status, body)
	}
	if store.inserted == nil || store.inserted.InitialPayment == nil {
		t.Fatalf("inserted = %+v, want the initial payment", store.inserted)
	}
	if store.inserted.PayerAccountID == nil || *store.inserted.PayerAccountID != payer.String() {
		t.Fatalf("payer = %v, want %s", store.inserted.PayerAccountID, payer)
	}
}

func TestCreatePositivePaidAmountWithoutPayerIsRejected(t *testing.T) {
	store := &payerReceiverStore{receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{"paid_amount": {"5"}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "payer account is required when a payment is recorded") {
		t.Fatalf("body = %q, want the payer-required message", body)
	}
	if store.inserted != nil {
		t.Fatal("a receipt with a payment and no payer reached the store")
	}
}

func TestCreatePaidAmountAboveTotalStillRejected(t *testing.T) {
	payer := uuid.New()
	store := &payerReceiverStore{bank: activeBank(payer), receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{
		"paid_amount": {"11"}, "payer_account_id": {payer.String()},
	}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, errReceiptPaymentExceedsTotal.Error()) {
		t.Fatalf("body = %q, want the exceeds-total message", body)
	}
	if store.inserted != nil {
		t.Fatal("an over-total payment reached the store")
	}
}

func TestCreateRejectsUnknownReceiver(t *testing.T) {
	store := &payerReceiverStore{receiverErr: ErrReceiverNotFound, receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{"receiver_id": {uuid.NewString()}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "receiver is unavailable") {
		t.Fatalf("body = %q, want the receiver message", body)
	}
	if store.inserted != nil {
		t.Fatal("a receipt with an unknown receiver reached the store")
	}
}

// A payer that belongs to another organization is invisible to this one, so the
// store reports it as not found. The handler must answer the same way it does
// for a missing row.
func TestCreateRejectsPayerFromAnotherOrganization(t *testing.T) {
	store := &payerReceiverStore{bankErr: ErrBankAccountNotFound, receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{"payer_account_id": {uuid.NewString()}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "payer account is unavailable") {
		t.Fatalf("body = %q, want the payer message", body)
	}
	if store.inserted != nil {
		t.Fatal("a receipt with a foreign payer reached the store")
	}
}

func TestCreateRejectsInactivePayer(t *testing.T) {
	id := uuid.New()
	bank := activeBank(id)
	bank.IsActive = false
	store := &payerReceiverStore{bank: bank, receipt: Receipt{ID: uuid.NewString()}}
	status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{"payer_account_id": {id.String()}}))
	if status != http.StatusBadRequest || !strings.Contains(body, "payer account is unavailable") {
		t.Fatalf("status = %d, body = %q, want 400 payer account is unavailable", status, body)
	}
}

func TestCreateRejectsMalformedReferenceIDsBeforeTheStore(t *testing.T) {
	for _, test := range []struct {
		field string
		want  string
	}{
		{field: "payer_account_id", want: "invalid payer_account_id"},
		{field: "receiver_id", want: "invalid receiver_id"},
	} {
		t.Run(test.field, func(t *testing.T) {
			store := &payerReceiverStore{}
			status, body := postReceiptForm(t, payerReceiverApp(store), baseReceiptForm(url.Values{test.field: {"not-a-uuid"}}))
			if status != http.StatusBadRequest || !strings.Contains(body, test.want) {
				t.Fatalf("status = %d, body = %q, want 400 %q", status, body, test.want)
			}
			if store.bankLookups != 0 {
				t.Fatalf("bank account lookups = %d, want none for a malformed id", store.bankLookups)
			}
		})
	}
}

func TestUpdateClearingPayerIsRefusedWhilePaymentsExist(t *testing.T) {
	store := &payerReceiverStore{receipt: Receipt{
		ID: uuid.NewString(), CategoryID: payerTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100",
		PaidMinorUnits: "40", PurchaseAt: time.Now(),
	}}
	status, body := sendJSON(t, payerReceiverApp(store), http.MethodPut, "/receipts/"+store.receipt.ID, `{"payer_account_id":null}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "payer account is required when a payment is recorded") {
		t.Fatalf("status = %d, body = %q, want 400 payer-required", status, body)
	}
	if store.updated != nil {
		t.Fatal("the update reached the store")
	}
}

func TestUpdateSetsAndClearsReferencesOnlyWhenSent(t *testing.T) {
	payer := uuid.New()
	store := &payerReceiverStore{bank: activeBank(payer), receipt: Receipt{
		ID: uuid.NewString(), CategoryID: payerTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100",
		PaidMinorUnits: "0", PurchaseAt: time.Now(),
	}}
	app := payerReceiverApp(store)
	path := "/receipts/" + store.receipt.ID

	// Setting the payer and sending no receiver field leaves the receiver alone.
	status, body := sendJSON(t, app, http.MethodPut, path, `{"payer_account_id":"`+payer.String()+`"}`)
	if status != http.StatusOK {
		t.Fatalf("set payer: status = %d, body = %q", status, body)
	}
	if store.updated == nil || !store.updated.SetPayerAccount || store.updated.PayerAccountID == nil || *store.updated.PayerAccountID != payer {
		t.Fatalf("set payer: update = %+v", store.updated)
	}
	if store.updated.SetReceiverID {
		t.Fatal("an absent receiver_id was treated as a change")
	}

	// An explicit empty string clears the receiver; with no payments the payer clears too.
	status, body = sendJSON(t, app, http.MethodPut, path, `{"receiver_id":"","payer_account_id":null}`)
	if status != http.StatusOK {
		t.Fatalf("clear: status = %d, body = %q", status, body)
	}
	if !store.updated.SetReceiverID || store.updated.ReceiverID != nil {
		t.Fatalf("clear receiver: update = %+v", store.updated)
	}
	if !store.updated.SetPayerAccount || store.updated.PayerAccountID != nil {
		t.Fatalf("clear payer: update = %+v", store.updated)
	}
}

func TestUpdateRejectsUnknownReceiver(t *testing.T) {
	store := &payerReceiverStore{receiverErr: ErrReceiverNotFound, receipt: Receipt{
		ID: uuid.NewString(), CategoryID: payerTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100", PurchaseAt: time.Now(),
	}}
	status, body := sendJSON(t, payerReceiverApp(store), http.MethodPut, "/receipts/"+store.receipt.ID, `{"receiver_id":"`+uuid.NewString()+`"}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "receiver is unavailable") {
		t.Fatalf("status = %d, body = %q, want 400 receiver is unavailable", status, body)
	}
	if store.updated != nil {
		t.Fatal("the update reached the store")
	}
}

func TestIsZeroAmountAcceptsOnlyZeroDecimals(t *testing.T) {
	for input, want := range map[string]bool{"0": true, "0.0": true, "00": true, "0.00000001": false, "1": false, "": false, "-0": false, "abc": false} {
		if got := isZeroAmount(input); got != want {
			t.Errorf("isZeroAmount(%q) = %v, want %v", input, got, want)
		}
	}
}
