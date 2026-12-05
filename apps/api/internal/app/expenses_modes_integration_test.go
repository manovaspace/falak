package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type modeObjectStore struct {
	objects map[string][]byte
}

var _ storage.ObjectStore = (*modeObjectStore)(nil)

func (s *modeObjectStore) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	contents, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.objects[key] = contents
	return nil
}

func (s *modeObjectStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	contents, ok := s.objects[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(contents)), nil
}

func (s *modeObjectStore) Delete(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

func (s *modeObjectStore) Ping(context.Context) error { return nil }

type modeServer struct {
	app             *fiber.App
	db              *sql.DB
	token           string
	noRoleToken     string
	accountantToken string
	key             *rsa.PrivateKey
}

// modeFixture is the shared database, key set and role grants every wiring
// needs. It is the only setup the three wirings share.
type modeFixture struct {
	db        *sql.DB
	key       *rsa.PrivateKey
	verifier  *orbittoken.RemoteVerifier
	evaluator *authorization.Evaluator //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator; the scoped Authorizer migration is a later task.
	tokens    map[string]string
}

func newModeFixture(t *testing.T) *modeFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	for _, grant := range []struct{ subject, role, name string }{
		{"mode-admin", "admin", "Mode Admin"},
		{"mode-supervisor", "supervisor", "Mode Supervisor"},
		{"mode-accountant", "accountant", "Mode Accountant"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, grant.subject, grant.role); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO identity.access_subjects(subject_id,org_id,display_name) VALUES($1,$2,$3) ON CONFLICT(org_id,subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`, grant.subject, testutil.OrgID, grant.name); err != nil {
			t.Fatal(err)
		}
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwksServer.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	tokens := make(map[string]string, 4)
	for _, subject := range []string{"mode-admin", "mode-supervisor", "mode-accountant", "mode-none"} {
		rawToken, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = rawToken
	}
	return &modeFixture{db: db, key: key, verifier: verifier, evaluator: evaluator, tokens: tokens}
}

// newModeServer builds the same wiring cmd/all and cmd/expenses use. The only
// difference between the two test runs is the app.Mode passed to NewRouter.
func newModeServer(t *testing.T, mode app.Mode) *modeServer {
	t.Helper()
	fixture := newModeFixture(t)
	accessStore := identity.NewPostgresAccessStore(fixture.db)
	identityClient := identity.NewClient(accessStore)
	structureStore := structure.NewPostgresStore(fixture.db)
	inventoryStore := inventory.NewPostgresStore(fixture.db, identityClient)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)
	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(fixture.db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer
	partyStore := parties.NewPostgresStore(fixture.db).WithSites(modeStructureSites{port: sitePort})
	// The receive reads suppliers through the parties adapter, as app.Run wires it.
	inventoryStore = inventoryStore.WithSuppliers(httpapi.NewSupplierDirectoryPort(partyStore))
	ratesStore := rates.NewPostgresStore(fixture.db)
	expenseStore := expenses.NewPostgresStore(fixture.db, identityClient).WithPartySync(partyStore).WithRates(httpapi.NewRatePort(ratesStore))
	peopleStore := people.NewStore(fixture.db).
		WithParties(app.NewPeoplePartyPort(partyStore)).
		WithFinance(app.NewPeopleFinanceLedger(expenseStore))
	dependencies := httpapi.RouteDependencies{
		Database:          fixture.db,
		ExpenseStore:      expenseStore,
		People:            peopleStore,
		PeoplePayslips:    peopleStore,
		PeoplePaymentGate: expenses.NewPayslipGate(expenseStore),
		AccessStore:       accessStore,
		InventoryStore:    inventoryStore,
		StructureStore:    structureStore,
		PartyStore:        partyStore,
		RatesStore:        ratesStore,
		ObjectStore:       &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:        1 << 20,
		Membership:        testutil.ActiveMembers{},
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    fixture.verifier,
			Repository: identity.Repository{
				Store: accessStore,
				Roles: identityClient,
			},
			Authorizer: authorizer,
			Evaluator:  fixture.evaluator,
		},
		Version: versioning.GetCurrentIdentity(),
	}
	router := app.NewRouter(mode, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, dependencies)
	return &modeServer{app: router, db: fixture.db, token: fixture.tokens["mode-admin"], noRoleToken: fixture.tokens["mode-none"], accountantToken: fixture.tokens["mode-accountant"], key: fixture.key}
}

// splitInternalToken is a test-only shared secret. It is deliberately not
// shaped like a real credential; no fixture in this repository is a usable
// token.
const splitInternalToken = "f2b-internal-test-value"

// newSplitModeServer builds the third wiring: identity and expenses as two
// Fiber apps in one test process, talking over a real loopback listener. The
// expenses app resolves roles and display names through identity.HTTPClient,
// exactly as the split compose profile does.
func newSplitModeServer(t *testing.T) *modeServer {
	t.Helper()
	fixture := newModeFixture(t)
	_, httpIdentity := newSplitIdentityProcess(t, fixture)
	expensesApp := app.NewRouter(app.ModeExpenses, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		ExpenseStore:   expenses.NewPostgresStore(fixture.db, httpIdentity).WithPartySync(parties.NewPostgresStore(fixture.db)).WithRates(httpapi.NewRatePort(rates.NewPostgresStore(fixture.db))),
		StructureStore: structure.NewPostgresStore(fixture.db),
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:     1 << 20,
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    fixture.verifier,
			Repository:  identity.Repository{Roles: httpIdentity},
			Authorizer:  httpIdentity,
			Evaluator:   fixture.evaluator,
		},
		Version: versioning.GetCurrentIdentity(),
	})
	return &modeServer{app: expensesApp, db: fixture.db, token: fixture.tokens["mode-admin"], noRoleToken: fixture.tokens["mode-none"], key: fixture.key}
}

// startModeListener serves one Fiber app on an ephemeral loopback port and
// stops it before the test database is dropped.
func startModeListener(t *testing.T, server *fiber.App) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = server.Listener(listener)
		close(done)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.ShutdownWithContext(ctx)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("identity test listener did not stop")
		}
	})
	return "http://" + listener.Addr().String()
}

// modeWiring is one process shape: all-in-one, expenses alone with the
// in-process identity strategy, or expenses plus identity over HTTP.
type modeWiring struct {
	name string
	open func(*testing.T) *modeServer
}

func modeWirings() []modeWiring {
	return []modeWiring{
		{name: string(app.ModeAll), open: func(t *testing.T) *modeServer { return newModeServer(t, app.ModeAll) }},
		{name: string(app.ModeExpenses), open: func(t *testing.T) *modeServer { return newModeServer(t, app.ModeExpenses) }},
		{name: "expenses+identity-http", open: newSplitModeServer},
	}
}

func (s *modeServer) request(t *testing.T, method, path, body, contentType string) *http.Response {
	t.Helper()
	return s.requestAs(t, s.token, method, path, body, contentType)
}

func (s *modeServer) requestAs(t *testing.T, token, method, path, body, contentType string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := s.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func (s *modeServer) upload(t *testing.T, fields map[string]string) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := form.CreateFormFile("file", "mode.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("%PDF-1.7\nmode")); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	return s.request(t, http.MethodPost, "/api/v1/expenses", body.String(), form.FormDataContentType())
}

func decodeExpense(t *testing.T, response *http.Response) expenses.Expense {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var expense expenses.Expense
	if err := json.NewDecoder(response.Body).Decode(&expense); err != nil {
		t.Fatal(err)
	}
	return expense
}

func decodePayment(t *testing.T, response *http.Response) expenses.Payment {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var payment expenses.Payment
	if err := json.NewDecoder(response.Body).Decode(&payment); err != nil {
		t.Fatal(err)
	}
	return payment
}

func expenseFields(title string, amount string) map[string]string {
	return map[string]string{
		"title": title, "category_id": "c1111111-1111-1111-1111-111111111111",
		"amount": amount, "purchase_at": "2026-10-10T06:00:00+03:30",
	}
}

func paymentCount(t *testing.T, db *sql.DB, expenseID string) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM expenses.payment_allocations WHERE entry_id=$1`, expenseID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// TestExpensesContractRunsInBothModes proves the expenses HTTP contract through
// the cmd/expenses wiring and the cmd/all wiring with the same table of cases.
func TestExpensesContractRunsInBothModes(t *testing.T) {
	for _, wiring := range modeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			server := wiring.open(t)
			created := server.upload(t, expenseFields("mode contract", "10000000"))
			if created.StatusCode != fiber.StatusCreated {
				body, _ := io.ReadAll(created.Body)
				t.Fatalf("create status = %d, body = %s", created.StatusCode, body)
			}
			expense := decodeExpense(t, created)
			if expense.ID == "" || expense.AmountMinorUnits != "100000000" || expense.Status != "unpaid" {
				t.Fatalf("created expense = %+v", expense)
			}

			list := server.request(t, http.MethodGet, "/api/v1/expenses", "", "")
			if list.StatusCode != fiber.StatusOK {
				t.Fatalf("list status = %d", list.StatusCode)
			}
			var page struct {
				Items []expenses.Expense `json:"items"`
				Total int                `json:"total"`
			}
			if err := json.NewDecoder(list.Body).Decode(&page); err != nil {
				t.Fatal(err)
			}
			_ = list.Body.Close()
			if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != expense.ID || page.Items[0].UploaderName != "Mode Admin" {
				t.Fatalf("list page = %+v", page)
			}

			// Identity roles decide Falak access in every wiring. An account
			// with no role is refused instead of reading expenses.
			denied := server.requestAs(t, server.noRoleToken, http.MethodGet, "/api/v1/expenses", "", "")
			if denied.StatusCode != fiber.StatusForbidden {
				contents, _ := io.ReadAll(denied.Body)
				_ = denied.Body.Close()
				t.Fatalf("no-role list status = %d, want 403, body = %s", denied.StatusCode, contents)
			}
			_ = denied.Body.Close()

			get := server.request(t, http.MethodGet, "/api/v1/expenses/"+expense.ID, "", "")
			if get.StatusCode != fiber.StatusOK {
				t.Fatalf("get status = %d", get.StatusCode)
			}
			if got := decodeExpense(t, get); got.ID != expense.ID || got.UploaderName != "Mode Admin" {
				t.Fatalf("get expense = %+v", got)
			}

			path := "/api/v1/expenses/" + expense.ID + "/payments"
			body := `{"amount":"2000000","method":"cash","idempotency_key":"mode-key"}`
			first := server.request(t, http.MethodPost, path, body, "application/json")
			if first.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(first.Body)
				t.Fatalf("record payment status = %d, body = %s", first.StatusCode, contents)
			}
			payment := decodePayment(t, first)
			if payment.ID == "" || payment.AmountMinorUnits != "20000000" {
				t.Fatalf("payment = %+v", payment)
			}

			replay := server.request(t, http.MethodPost, path, body, "application/json")
			if replay.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(replay.Body)
				t.Fatalf("replay status = %d, body = %s", replay.StatusCode, contents)
			}
			if replayed := decodePayment(t, replay); replayed.ID != payment.ID {
				t.Fatalf("replay payment = %q, want %q", replayed.ID, payment.ID)
			}
			if got := paymentCount(t, server.db, expense.ID); got != 1 {
				t.Fatalf("payment rows = %d, want 1", got)
			}

			overpay := server.request(t, http.MethodPost, path, `{"amount":"9000000","method":"cash"}`, "application/json")
			if overpay.StatusCode != fiber.StatusConflict {
				contents, _ := io.ReadAll(overpay.Body)
				_ = overpay.Body.Close()
				t.Fatalf("overpay status = %d, want 409, body = %s", overpay.StatusCode, contents)
			}
			_ = overpay.Body.Close()

			voidPath := path + "/" + payment.ID + "/void"
			voided := server.request(t, http.MethodPost, voidPath, `{"reason":"mode test"}`, "application/json")
			if voided.StatusCode != fiber.StatusOK {
				contents, _ := io.ReadAll(voided.Body)
				t.Fatalf("void status = %d, body = %s", voided.StatusCode, contents)
			}
			if got := decodePayment(t, voided); got.VoidedAt == nil {
				t.Fatalf("void returned = %+v", got)
			}
			again := server.request(t, http.MethodPost, voidPath, `{"reason":"again"}`, "application/json")
			if again.StatusCode != fiber.StatusConflict {
				contents, _ := io.ReadAll(again.Body)
				_ = again.Body.Close()
				t.Fatalf("second void status = %d, want 409, body = %s", again.StatusCode, contents)
			}
			_ = again.Body.Close()

			detail := server.request(t, http.MethodGet, "/api/v1/expenses/"+expense.ID, "", "")
			if detail.StatusCode != fiber.StatusOK {
				t.Fatalf("detail status = %d", detail.StatusCode)
			}
			got := decodeExpense(t, detail)
			if got.PaidMinorUnits != "0" || got.Status != "unpaid" || len(got.Payments) != 1 || got.Payments[0].VoidedAt == nil {
				t.Fatalf("detail after void = %+v", got)
			}
		})
	}
}

// TestConcurrentAndRetriedPaymentsRunInBothModes pins the money-path races in
// both wirings: two payments cannot overpay one expense, two requests with one
// idempotency key create one row, and a retry after settling still returns the
// original payment.
func TestConcurrentAndRetriedPaymentsRunInBothModes(t *testing.T) {
	for _, wiring := range modeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			server := wiring.open(t)
			server.db.SetMaxOpenConns(4)

			concurrent := decodeExpense(t, server.upload(t, expenseFields("concurrent", "10000000")))
			path := "/api/v1/expenses/" + concurrent.ID + "/payments"
			results := make(chan int, 2)
			var wait sync.WaitGroup
			for _, key := range []string{"race-a", "race-b"} {
				wait.Add(1)
				go func(key string) {
					defer wait.Done()
					request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"amount":"6000000","method":"cash","idempotency_key":"`+key+`"}`))
					request.Header.Set("Content-Type", "application/json")
					request.Header.Set("Authorization", "Bearer "+server.token)
					response, err := server.app.Test(request, fiber.TestConfig{Timeout: 0})
					if err != nil {
						results <- 0
						return
					}
					_, _ = io.Copy(io.Discard, response.Body)
					_ = response.Body.Close()
					results <- response.StatusCode
				}(key)
			}
			wait.Wait()
			close(results)
			statuses := make([]int, 0, 2)
			for status := range results {
				statuses = append(statuses, status)
			}
			sort.Ints(statuses)
			if len(statuses) != 2 || statuses[0] != fiber.StatusCreated || statuses[1] != fiber.StatusConflict {
				t.Fatalf("concurrent statuses = %v, want [201 409]", statuses)
			}
			if got := paymentCount(t, server.db, concurrent.ID); got != 1 {
				t.Fatalf("concurrent payment rows = %d, want 1", got)
			}

			sameKeyExpense := decodeExpense(t, server.upload(t, expenseFields("same key", "10000000")))
			samePath := "/api/v1/expenses/" + sameKeyExpense.ID + "/payments"
			ids := make(chan string, 2)
			for range []int{0, 1} {
				wait.Add(1)
				go func() {
					defer wait.Done()
					request := httptest.NewRequest(http.MethodPost, samePath, strings.NewReader(`{"amount":"6000000","method":"cash","idempotency_key":"same-key"}`))
					request.Header.Set("Content-Type", "application/json")
					request.Header.Set("Authorization", "Bearer "+server.token)
					response, err := server.app.Test(request, fiber.TestConfig{Timeout: 0})
					if err != nil {
						ids <- ""
						return
					}
					defer func() { _ = response.Body.Close() }()
					if response.StatusCode != fiber.StatusCreated {
						ids <- ""
						return
					}
					var payment expenses.Payment
					_ = json.NewDecoder(response.Body).Decode(&payment)
					ids <- payment.ID
				}()
			}
			wait.Wait()
			close(ids)
			seen := map[string]bool{}
			for id := range ids {
				if id == "" {
					t.Fatal("same-key request did not return 201")
				}
				seen[id] = true
			}
			if len(seen) != 1 {
				t.Fatalf("same-key returned %d ids, want 1", len(seen))
			}
			if got := paymentCount(t, server.db, sameKeyExpense.ID); got != 1 {
				t.Fatalf("same-key payment rows = %d, want 1", got)
			}

			retryExpense := decodeExpense(t, server.upload(t, expenseFields("retry", "10000000")))
			retryPath := "/api/v1/expenses/" + retryExpense.ID + "/payments"
			first := server.request(t, http.MethodPost, retryPath, `{"amount":"2000000","method":"cash","idempotency_key":"retry-key"}`, "application/json")
			if first.StatusCode != fiber.StatusCreated {
				t.Fatalf("first retry payment status = %d", first.StatusCode)
			}
			original := decodePayment(t, first)
			settle := server.request(t, http.MethodPost, retryPath, `{"amount":"8000000","method":"cash"}`, "application/json")
			if settle.StatusCode != fiber.StatusCreated {
				t.Fatalf("settle status = %d", settle.StatusCode)
			}
			_ = decodePayment(t, settle)
			again := server.request(t, http.MethodPost, retryPath, `{"amount":"2000000","method":"cash","idempotency_key":"retry-key"}`, "application/json")
			if again.StatusCode != fiber.StatusCreated {
				t.Fatalf("retry after settle status = %d", again.StatusCode)
			}
			if got := decodePayment(t, again); got.ID != original.ID {
				t.Fatalf("retry after settle = %q, want %q", got.ID, original.ID)
			}
			if got := paymentCount(t, server.db, retryExpense.ID); got != 2 {
				t.Fatalf("retry payment rows = %d, want 2", got)
			}
		})
	}
}

// TestExpensesModeDoesNotServeOtherModules proves the split entrypoint selects
// only expenses routes.
func TestExpensesModeDoesNotServeOtherModules(t *testing.T) {
	server := newModeServer(t, app.ModeExpenses)
	for _, path := range []string{"/api/v1/items", "/api/v1/iam/roles", "/api/v1/auth/session"} {
		response := server.request(t, http.MethodGet, path, "", "")
		_ = response.Body.Close()
		if response.StatusCode != fiber.StatusNotFound {
			t.Fatalf("%s status = %d, want 404 in expenses mode", path, response.StatusCode)
		}
	}
	health := server.request(t, http.MethodGet, "/healthz", "", "")
	_ = health.Body.Close()
	if health.StatusCode != fiber.StatusOK {
		t.Fatalf("health status = %d", health.StatusCode)
	}
}

// TestIdentityModeDoesNotServeOtherModules proves the identity entrypoint
// selects only identity routes.
func TestIdentityModeDoesNotServeOtherModules(t *testing.T) {
	server := newModeServer(t, app.ModeIdentity)
	for _, path := range []string{"/api/v1/expenses", "/api/v1/items", "/api/v1/movements"} {
		response := server.request(t, http.MethodGet, path, "", "")
		_ = response.Body.Close()
		if response.StatusCode != fiber.StatusNotFound {
			t.Fatalf("%s status = %d, want 404 in identity mode", path, response.StatusCode)
		}
	}
	health := server.request(t, http.MethodGet, "/healthz", "", "")
	_ = health.Body.Close()
	if health.StatusCode != fiber.StatusOK {
		t.Fatalf("health status = %d", health.StatusCode)
	}
	ready := server.request(t, http.MethodGet, "/readyz", "", "")
	_ = ready.Body.Close()
	if ready.StatusCode != fiber.StatusOK {
		t.Fatalf("readiness status = %d", ready.StatusCode)
	}
}
