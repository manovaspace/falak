package expenses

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

const accountTestCategoryID = "6f2f0f0e-0000-4000-8000-000000000001"

// accountProviderStore records the expense the workflow writes and answers the
// reference lookups from its fields. The embedded Store panics on any method a
// test does not set up.
type accountProviderStore struct {
	Store

	bank        Account
	bankErr     error
	provider    Provider
	providerErr error

	expense     Expense
	inserted    *ExpenseInsert
	updated     *ExpenseUpdate
	bankLookups int
}

// Entry reports no payroll entry: the workflow's own entries are never People's.
func (s *accountProviderStore) Entry(context.Context, string) (Entry, error) {
	return Entry{}, nil
}

func (s *accountProviderStore) GetFieldConfig(context.Context) (OrgFieldConfig, error) {
	return OrgFieldConfig{}, nil
}

func (s *accountProviderStore) Category(context.Context, uuid.UUID) (ExpenseCategory, error) {
	return ExpenseCategory{
		ID: accountTestCategoryID, NameFA: "پایه", NameEN: "Base",
		Nature: NatureOperating, Depth: 1, FieldToggles: DefaultCoreFieldToggles(), IsActive: true,
	}, nil
}

func (s *accountProviderStore) CategoryActive(context.Context, uuid.UUID) (bool, error) {
	return true, nil
}

func (s *accountProviderStore) CategoryNames(context.Context, uuid.UUID) (string, string, error) {
	return "پایه", "Base", nil
}

func (s *accountProviderStore) Account(_ context.Context, _ uuid.UUID) (Account, error) {
	s.bankLookups++
	return s.bank, s.bankErr
}

// MoneyAccount answers the account_id lookup, which reads the money account
// row so the site rule can see the account's site. It reports the same bank
// account as Account, as an organization-wide bank account.
func (s *accountProviderStore) MoneyAccount(_ context.Context, _ uuid.UUID) (MoneyAccount, error) {
	if s.bankErr != nil {
		return MoneyAccount{}, s.bankErr
	}
	return MoneyAccount{ID: s.bank.ID, Kind: KindBankAccount, IsActive: s.bank.IsActive}, nil
}

func (s *accountProviderStore) Provider(_ context.Context, _ uuid.UUID) (Provider, error) {
	return s.provider, s.providerErr
}

func (s *accountProviderStore) InsertExpense(_ context.Context, insert ExpenseInsert) error {
	s.inserted = &insert
	return nil
}

func (s *accountProviderStore) Expense(context.Context, string) (Expense, *string, error) {
	return s.expense, nil, nil
}

func (s *accountProviderStore) UpdateExpense(_ context.Context, update ExpenseUpdate) error {
	s.updated = &update
	return nil
}

func accountProviderApp(store *accountProviderStore) *fiber.App {
	handler := Handler{Store: store}
	app := newTestApp()
	app.Post("/expenses", withTestPrincipal(handler.create))
	app.Put("/expenses/:id", withTestPrincipal(handler.update))
	return app
}

// postExpenseForm posts the form the create endpoint reads. Values are encoded
// so the amounts and ids reach the handler unchanged.
func postExpenseForm(t *testing.T, app *fiber.App, fields url.Values) (int, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/expenses", strings.NewReader(fields.Encode()))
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

func baseExpenseForm(extra url.Values) url.Values {
	fields := url.Values{"category_id": {accountTestCategoryID}, "amount": {"10"}}
	for key, values := range extra {
		fields[key] = values
	}
	return fields
}

func activeBank(id uuid.UUID) Account {
	return Account{ID: id.String(), HolderName: "Ali Rezaei", BankName: "Mellat", IsActive: true}
}

func TestCreateTreatsZeroPaidAmountAsNoPayment(t *testing.T) {
	store := &accountProviderStore{expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{"paid_amount": {"0"}}))
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %s, want 201", status, body)
	}
	if store.inserted == nil || store.inserted.InitialPayment != nil {
		t.Fatalf("inserted = %+v, want a expense with no initial payment", store.inserted)
	}
}

func TestCreateRecordsPositivePaymentWithItsAccount(t *testing.T) {
	account := uuid.New()
	store := &accountProviderStore{bank: activeBank(account), expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{
		"paid_amount": {"4"}, "account_id": {account.String()},
	}))
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %s, want 201", status, body)
	}
	if store.inserted == nil || store.inserted.InitialPayment == nil {
		t.Fatalf("inserted = %+v, want the initial payment", store.inserted)
	}
	if store.inserted.AccountID == nil || *store.inserted.AccountID != account.String() {
		t.Fatalf("account = %v, want %s", store.inserted.AccountID, account)
	}
}

func TestCreatePositivePaidAmountWithoutAccountIsRejected(t *testing.T) {
	store := &accountProviderStore{expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{"paid_amount": {"5"}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "account account is required when a payment is recorded") {
		t.Fatalf("body = %q, want the account-required message", body)
	}
	if store.inserted != nil {
		t.Fatal("a expense with a payment and no account reached the store")
	}
}

func TestCreatePaidAmountAboveTotalStillRejected(t *testing.T) {
	account := uuid.New()
	store := &accountProviderStore{bank: activeBank(account), expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{
		"paid_amount": {"11"}, "account_id": {account.String()},
	}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, errExpensePaymentExceedsTotal.Error()) {
		t.Fatalf("body = %q, want the exceeds-total message", body)
	}
	if store.inserted != nil {
		t.Fatal("an over-total payment reached the store")
	}
}

func TestCreateRejectsUnknownProvider(t *testing.T) {
	store := &accountProviderStore{providerErr: ErrProviderNotFound, expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{"provider_id": {uuid.NewString()}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "provider is unavailable") {
		t.Fatalf("body = %q, want the provider message", body)
	}
	if store.inserted != nil {
		t.Fatal("a expense with an unknown provider reached the store")
	}
}

// A account that belongs to another organization is invisible to this one, so the
// store reports it as not found. The handler must answer the same way it does
// for a missing row.
func TestCreateRejectsAccountFromAnotherOrganization(t *testing.T) {
	store := &accountProviderStore{bankErr: ErrAccountNotFound, expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{"account_id": {uuid.NewString()}}))
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s, want 400", status, body)
	}
	if !strings.Contains(body, "account account is unavailable") {
		t.Fatalf("body = %q, want the account message", body)
	}
	if store.inserted != nil {
		t.Fatal("a expense with a foreign account reached the store")
	}
}

func TestCreateRejectsInactiveAccount(t *testing.T) {
	id := uuid.New()
	bank := activeBank(id)
	bank.IsActive = false
	store := &accountProviderStore{bank: bank, expense: Expense{ID: uuid.NewString()}}
	status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{"account_id": {id.String()}}))
	if status != http.StatusBadRequest || !strings.Contains(body, "account account is unavailable") {
		t.Fatalf("status = %d, body = %q, want 400 account account is unavailable", status, body)
	}
}

func TestCreateRejectsMalformedReferenceIDsBeforeTheStore(t *testing.T) {
	for _, test := range []struct {
		field string
		want  string
	}{
		{field: "account_id", want: "invalid account_id"},
		{field: "provider_id", want: "invalid provider_id"},
	} {
		t.Run(test.field, func(t *testing.T) {
			store := &accountProviderStore{}
			status, body := postExpenseForm(t, accountProviderApp(store), baseExpenseForm(url.Values{test.field: {"not-a-uuid"}}))
			if status != http.StatusBadRequest || !strings.Contains(body, test.want) {
				t.Fatalf("status = %d, body = %q, want 400 %q", status, body, test.want)
			}
			if store.bankLookups != 0 {
				t.Fatalf("account lookups = %d, want none for a malformed id", store.bankLookups)
			}
		})
	}
}

func TestUpdateClearingAccountIsRefusedWhilePaymentsExist(t *testing.T) {
	store := &accountProviderStore{expense: Expense{
		ID: uuid.NewString(), CategoryID: accountTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100",
		PaidMinorUnits: "40", PurchaseAt: time.Now(),
	}}
	status, body := sendJSON(t, accountProviderApp(store), http.MethodPut, "/expenses/"+store.expense.ID, `{"account_id":null}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "account account is required when a payment is recorded") {
		t.Fatalf("status = %d, body = %q, want 400 account-required", status, body)
	}
	if store.updated != nil {
		t.Fatal("the update reached the store")
	}
}

func TestUpdateSetsAndClearsReferencesOnlyWhenSent(t *testing.T) {
	account := uuid.New()
	store := &accountProviderStore{bank: activeBank(account), expense: Expense{
		ID: uuid.NewString(), CategoryID: accountTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100",
		PaidMinorUnits: "0", PurchaseAt: time.Now(),
	}}
	app := accountProviderApp(store)
	path := "/expenses/" + store.expense.ID

	// Setting the account and sending no provider field leaves the provider alone.
	status, body := sendJSON(t, app, http.MethodPut, path, `{"account_id":"`+account.String()+`"}`)
	if status != http.StatusOK {
		t.Fatalf("set account: status = %d, body = %q", status, body)
	}
	if store.updated == nil || !store.updated.SetAccount || store.updated.AccountID == nil || *store.updated.AccountID != account {
		t.Fatalf("set account: update = %+v", store.updated)
	}
	if store.updated.SetProviderID {
		t.Fatal("an absent provider_id was treated as a change")
	}

	// An explicit empty string clears the provider; with no payments the account clears too.
	status, body = sendJSON(t, app, http.MethodPut, path, `{"provider_id":"","account_id":null}`)
	if status != http.StatusOK {
		t.Fatalf("clear: status = %d, body = %q", status, body)
	}
	if !store.updated.SetProviderID || store.updated.ProviderID != nil {
		t.Fatalf("clear provider: update = %+v", store.updated)
	}
	if !store.updated.SetAccount || store.updated.AccountID != nil {
		t.Fatalf("clear account: update = %+v", store.updated)
	}
}

func TestUpdateRejectsUnknownProvider(t *testing.T) {
	store := &accountProviderStore{providerErr: ErrProviderNotFound, expense: Expense{
		ID: uuid.NewString(), CategoryID: accountTestCategoryID, EnteredAmount: "10", AmountMinorUnits: "100", PurchaseAt: time.Now(),
	}}
	status, body := sendJSON(t, accountProviderApp(store), http.MethodPut, "/expenses/"+store.expense.ID, `{"provider_id":"`+uuid.NewString()+`"}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "provider is unavailable") {
		t.Fatalf("status = %d, body = %q, want 400 provider is unavailable", status, body)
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
