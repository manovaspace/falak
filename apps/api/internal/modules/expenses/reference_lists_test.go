package expenses

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// fakeReferenceStore records what the handlers pass down. The embedded Store
// panics on any method a test does not set up, so a validation test proves the
// store was never reached.
type fakeReferenceStore struct {
	Store

	gotFilter         ReferenceListFilter
	accounts          []Account
	insertedBank      AccountInput
	bankPatch         AccountPatch
	bankErr           error
	providers         []Provider
	insertedRecv      ProviderInput
	insertProviderErr error
	providerPatch     ProviderPatch
	providerErr       error
}

func (s *fakeReferenceStore) Accounts(_ context.Context, filter ReferenceListFilter) ([]Account, error) {
	s.gotFilter = filter
	return s.accounts, nil
}

func (s *fakeReferenceStore) InsertAccount(_ context.Context, input AccountInput) (Account, error) {
	s.insertedBank = input
	return Account{ID: uuid.NewString(), HolderName: input.HolderName, BankName: input.BankName, IsActive: true}, nil
}

func (s *fakeReferenceStore) UpdateAccount(_ context.Context, _ uuid.UUID, patch AccountPatch) (Account, error) {
	s.bankPatch = patch
	if s.bankErr != nil {
		return Account{}, s.bankErr
	}
	return Account{ID: uuid.NewString(), HolderName: "updated", BankName: "bank", IsActive: true}, nil
}

func (s *fakeReferenceStore) Providers(_ context.Context, filter ReferenceListFilter) ([]Provider, error) {
	s.gotFilter = filter
	return s.providers, nil
}

func (s *fakeReferenceStore) InsertProvider(_ context.Context, input ProviderInput) (Provider, error) {
	s.insertedRecv = input
	if s.insertProviderErr != nil {
		return Provider{}, s.insertProviderErr
	}
	return Provider{ID: uuid.NewString(), Name: input.Name, IsActive: true}, nil
}

func (s *fakeReferenceStore) UpdateProvider(_ context.Context, _ uuid.UUID, patch ProviderPatch) (Provider, error) {
	s.providerPatch = patch
	if s.providerErr != nil {
		return Provider{}, s.providerErr
	}
	return Provider{ID: uuid.NewString(), Name: "updated", IsActive: true}, nil
}

// referenceApp mounts the reference-list routes the way RegisterRoutes does,
// without the auth middleware the tests do not exercise.
func referenceApp(store *fakeReferenceStore) *fiber.App {
	handler := Handler{Store: store}
	app := newTestApp()
	app.Get("/accounts", handler.listAccounts)
	app.Post("/accounts", handler.createAccount)
	app.Patch("/accounts/:id", handler.updateAccount)
	app.Get("/providers", handler.listProviders)
	app.Post("/providers", handler.createProvider)
	app.Patch("/providers/:id", handler.updateProvider)
	return app
}

func sendJSON(t *testing.T, app *fiber.App, method, path, body string) (int, string) {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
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

func TestAccountsListReturnsArrayAndPassesFilter(t *testing.T) {
	store := &fakeReferenceStore{accounts: []Account{{ID: uuid.NewString(), HolderName: "Ali", BankName: "Mellat", IsActive: true}}}
	app := referenceApp(store)

	status, body := sendJSON(t, app, http.MethodGet, "/accounts?q=%20mel%20&include_inactive=true", "")
	if status != http.StatusOK {
		t.Fatalf("status = %d body=%s, want 200", status, body)
	}
	if store.gotFilter != (ReferenceListFilter{IncludeInactive: true, Search: "mel"}) {
		t.Fatalf("filter = %+v, want trimmed search and include_inactive", store.gotFilter)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatalf("body is not an array: %v (%s)", err, body)
	}
	if len(list) != 1 || list[0]["holder_name"] != "Ali" || list[0]["bank_name"] != "Mellat" || list[0]["is_active"] != true {
		t.Fatalf("list = %s", body)
	}
	for _, key := range []string{"id", "holder_subject", "account_ref", "created_at", "updated_at"} {
		if _, ok := list[0][key]; !ok {
			t.Fatalf("list item lacks %q: %s", key, body)
		}
	}
}

func TestReferenceListRejectsBadQuery(t *testing.T) {
	app := referenceApp(&fakeReferenceStore{})
	for _, path := range []string{
		"/accounts?include_inactive=maybe",
		"/accounts?q=" + strings.Repeat("ا", 201),
		"/providers?include_inactive=2",
	} {
		status, _ := sendJSON(t, app, http.MethodGet, path, "")
		if status != http.StatusBadRequest {
			t.Fatalf("GET %s status = %d, want 400", path, status)
		}
	}
}

func TestAccountCreateValidationRunsBeforeTheStore(t *testing.T) {
	long := strings.Repeat("ا", 121)
	for _, test := range []struct {
		name string
		body string
		want string
	}{
		{name: "missing holder", body: `{"bank_name":"Mellat"}`, want: "holder_name is required"},
		{name: "blank bank", body: `{"holder_name":"Ali","bank_name":"   "}`, want: "bank_name is required"},
		{name: "long holder", body: `{"holder_name":"` + long + `","bank_name":"Mellat"}`, want: "holder_name must be at most 120 characters"},
		{name: "long reference", body: `{"holder_name":"Ali","bank_name":"Mellat","account_ref":"` + strings.Repeat("1", 65) + `"}`, want: "account_ref must be at most 64 characters"},
		{name: "long subject", body: `{"holder_name":"Ali","bank_name":"Mellat","holder_subject":"` + strings.Repeat("s", 129) + `"}`, want: "holder_subject must be at most 128 characters"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeReferenceStore{}
			status, body := sendJSON(t, referenceApp(store), http.MethodPost, "/accounts", test.body)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", status)
			}
			if !strings.Contains(body, test.want) {
				t.Fatalf("body = %q, want %q", body, test.want)
			}
		})
	}
}

func TestAccountCreateTrimsAndReturns201(t *testing.T) {
	store := &fakeReferenceStore{}
	status, _ := sendJSON(t, referenceApp(store), http.MethodPost, "/accounts",
		`{"holder_name":"  Ali Rezaei ","bank_name":" Mellat ","holder_subject":"  ","account_ref":" IR12 "}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201", status)
	}
	if store.insertedBank.HolderName != "Ali Rezaei" || store.insertedBank.BankName != "Mellat" {
		t.Fatalf("inserted = %+v, want trimmed names", store.insertedBank)
	}
	if store.insertedBank.HolderSubject == nil || *store.insertedBank.HolderSubject != "" {
		t.Fatalf("blank holder_subject = %v, want an empty value the store writes as NULL", store.insertedBank.HolderSubject)
	}
	if store.insertedBank.AccountRef == nil || *store.insertedBank.AccountRef != "IR12" {
		t.Fatalf("account_ref = %v, want IR12", store.insertedBank.AccountRef)
	}
}

func TestAccountPatchValidation(t *testing.T) {
	id := uuid.NewString()
	app := referenceApp(&fakeReferenceStore{})

	status, body := sendJSON(t, app, http.MethodPatch, "/accounts/"+id, `{}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "no account fields to update") {
		t.Fatalf("empty patch: status = %d body = %s, want 400", status, body)
	}
	status, _ = sendJSON(t, app, http.MethodPatch, "/accounts/not-a-uuid", `{"is_active":false}`)
	if status != http.StatusBadRequest {
		t.Fatalf("bad id status = %d, want 400", status)
	}
	status, body = sendJSON(t, app, http.MethodPatch, "/accounts/"+id, `{"holder_name":"   "}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "holder_name is required") {
		t.Fatalf("blank holder patch: status = %d body = %s, want 400", status, body)
	}
}

func TestAccountPatchPassesOnlyTheSentFields(t *testing.T) {
	store := &fakeReferenceStore{}
	status, _ := sendJSON(t, referenceApp(store), http.MethodPatch, "/accounts/"+uuid.NewString(), `{"is_active":false,"account_ref":""}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if store.bankPatch.IsActive == nil || *store.bankPatch.IsActive {
		t.Fatalf("is_active = %v, want false", store.bankPatch.IsActive)
	}
	if store.bankPatch.AccountRef == nil || *store.bankPatch.AccountRef != "" {
		t.Fatalf("account_ref = %v, want an empty value that clears it", store.bankPatch.AccountRef)
	}
	if store.bankPatch.HolderName != nil || store.bankPatch.BankName != nil || store.bankPatch.HolderSubject != nil {
		t.Fatalf("unsent fields were set: %+v", store.bankPatch)
	}
}

func TestAccountPatchNotFoundIs404(t *testing.T) {
	store := &fakeReferenceStore{bankErr: ErrAccountNotFound}
	status, body := sendJSON(t, referenceApp(store), http.MethodPatch, "/accounts/"+uuid.NewString(), `{"is_active":true}`)
	if status != http.StatusNotFound || !strings.Contains(body, "account not found") {
		t.Fatalf("status = %d body = %s, want 404", status, body)
	}
}

func TestProviderCreateValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want string
	}{
		{name: "missing name", body: `{"phone":"0912"}`, want: "name is required"},
		{name: "long description", body: `{"name":"Ali","description":"` + strings.Repeat("d", 501) + `"}`, want: "description must be at most 500 characters"},
		{name: "letters in phone", body: `{"name":"Ali","phone":"call me"}`, want: "phone may contain only digits"},
		{name: "persian letters in phone", body: `{"name":"Ali","phone":"۰۹۱۲abc"}`, want: "phone may contain only digits"},
		{name: "long phone", body: `{"name":"Ali","phone":"` + strings.Repeat("1", 33) + `"}`, want: "phone"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeReferenceStore{}
			status, body := sendJSON(t, referenceApp(store), http.MethodPost, "/providers", test.body)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", status)
			}
			if !strings.Contains(body, test.want) {
				t.Fatalf("body = %q, want %q", body, test.want)
			}
		})
	}
}

func TestProviderCreateAcceptsPhoneFormatsAndDefaultsActive(t *testing.T) {
	store := &fakeReferenceStore{}
	status, _ := sendJSON(t, referenceApp(store), http.MethodPost, "/providers", `{"name":" Sara ","phone":" +98 912-345 6789 "}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201", status)
	}
	if store.insertedRecv.Name != "Sara" {
		t.Fatalf("name = %q, want Sara", store.insertedRecv.Name)
	}
	if store.insertedRecv.Phone == nil || *store.insertedRecv.Phone != "+98 912-345 6789" {
		t.Fatalf("phone = %v, want the trimmed number", store.insertedRecv.Phone)
	}
	if store.insertedRecv.IsActive != nil {
		t.Fatalf("is_active = %v, want nil so the store applies its default", store.insertedRecv.IsActive)
	}
}

func TestProviderPatchValidationAndNotFound(t *testing.T) {
	app := referenceApp(&fakeReferenceStore{})
	status, body := sendJSON(t, app, http.MethodPatch, "/providers/"+uuid.NewString(), `{"phone":"x"}`)
	if status != http.StatusBadRequest || !strings.Contains(body, "phone may contain only digits") {
		t.Fatalf("bad phone patch: status = %d body = %s", status, body)
	}
	status, _ = sendJSON(t, app, http.MethodPatch, "/providers/"+uuid.NewString(), `{}`)
	if status != http.StatusBadRequest {
		t.Fatalf("empty patch status = %d, want 400", status)
	}

	missing := &fakeReferenceStore{providerErr: ErrProviderNotFound}
	status, body = sendJSON(t, referenceApp(missing), http.MethodPatch, "/providers/"+uuid.NewString(), `{"name":"Sara"}`)
	if status != http.StatusNotFound || !strings.Contains(body, "provider not found") {
		t.Fatalf("missing provider: status = %d body = %s, want 404", status, body)
	}
}

// A second active provider with the same normalised name is refused with 409
// and a stable code, on create and on rename or reactivation.
func TestProviderDuplicateActiveNameIs409(t *testing.T) {
	created := &fakeReferenceStore{insertProviderErr: ErrProviderNameTaken}
	status, body := sendJSON(t, referenceApp(created), http.MethodPost, "/providers", `{"name":"بسته‌بندی نوین"}`)
	if status != http.StatusConflict || !strings.Contains(body, "provider_name_taken") {
		t.Fatalf("duplicate create: status = %d body = %s, want 409 provider_name_taken", status, body)
	}

	renamed := &fakeReferenceStore{providerErr: ErrProviderNameTaken}
	status, body = sendJSON(t, referenceApp(renamed), http.MethodPatch, "/providers/"+uuid.NewString(), `{"name":"Sara"}`)
	if status != http.StatusConflict || !strings.Contains(body, "provider_name_taken") {
		t.Fatalf("duplicate rename: status = %d body = %s, want 409 provider_name_taken", status, body)
	}
}

func TestProviderListReturnsArray(t *testing.T) {
	store := &fakeReferenceStore{providers: []Provider{{ID: uuid.NewString(), Name: "Sara", IsActive: true}}}
	status, body := sendJSON(t, referenceApp(store), http.MethodGet, "/providers?q=sar", "")
	if status != http.StatusOK || !strings.HasPrefix(body, "[") {
		t.Fatalf("status = %d body = %s, want a 200 array", status, body)
	}
	if store.gotFilter.Search != "sar" || store.gotFilter.IncludeInactive {
		t.Fatalf("filter = %+v", store.gotFilter)
	}
}
