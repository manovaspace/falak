package httpapi_test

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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/receiptimage"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// The contract tests pin the HTTP surface the apps/web client depends on:
// status codes, JSON bodies, auth failure shapes, validation messages,
// pagination, upload/download headers, CORS, health and version responses.
// They were written against the Fiber v2 server and are not edited to match a
// new transport: only the test harness may change.

const (
	contractAdmin  = "contract-admin"
	contractStaff  = "contract-staff"
	contractNoRole = "contract-no-role"
	contractOrigin = "https://app.falak.test"
)

type contractObjectStore struct {
	objects map[string][]byte
	pingErr error
}

func (s *contractObjectStore) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	contents, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.objects[key] = contents
	return nil
}

func (s *contractObjectStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	contents, ok := s.objects[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(contents)), nil
}

func (s *contractObjectStore) Delete(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

func (s *contractObjectStore) Ping(context.Context) error { return s.pingErr }

type contractHarness struct {
	app        *fiber.App
	db         *sql.DB
	objects    *contractObjectStore
	tokens     map[string]string
	gatewayURL string
	gateway    *contractGateway
}

// contractGateway fakes the Orbit Auth gateway and records token/refresh and
// token/revoke calls.
type contractGateway struct {
	mu            sync.Mutex
	refreshTokens []string
	refreshStatus int
	revokeTokens  []string
	revokeStatus  int
}

func (g *contractGateway) revoke(w http.ResponseWriter, r *http.Request) {
	var request struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	g.mu.Lock()
	g.revokeTokens = append(g.revokeTokens, request.RefreshToken)
	status := g.revokeStatus
	g.mu.Unlock()
	if status != http.StatusNoContent {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"error":"upstream failed"}`)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (g *contractGateway) revokeCalls() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.revokeTokens...)
}

func (g *contractGateway) setRevokeStatus(status int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.revokeStatus = status
}

func (g *contractGateway) refresh(w http.ResponseWriter, r *http.Request) {
	var request struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	g.mu.Lock()
	g.refreshTokens = append(g.refreshTokens, request.RefreshToken)
	status := g.refreshStatus
	g.mu.Unlock()
	if status != http.StatusOK {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"error":"upstream failed"}`)
		return
	}
	_, _ = io.WriteString(w, `{"access_token":"rotated-access","refresh_token":"rotated-refresh","expires_at":"2026-11-02T11:00:00Z"}`)
}

func (g *contractGateway) refreshCalls() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.refreshTokens...)
}

func newContractHarness(t *testing.T) contractHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	for _, grant := range []struct{ subject, role string }{
		{contractAdmin, "admin"},
		{contractStaff, "staff"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, grant.subject, grant.role); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, grant.subject, testutil.OrgID); err != nil {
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
	keys := orbittoken.KeySet{"contract-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for _, subject := range []string{contractAdmin, contractStaff, contractNoRole} {
		token, err := orbittoken.SignAccessToken(key, "contract-key", subject, time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = token
	}

	fakeGateway := &contractGateway{refreshStatus: http.StatusOK, revokeStatus: http.StatusNoContent}
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/auth/login":
			_, _ = io.WriteString(w, `{"access_token":"contract-access","refresh_token":"contract-refresh","expires_at":"2026-11-02T10:00:00Z"}`)
		case "/api/v1/auth/token/refresh":
			fakeGateway.refresh(w, r)
		case "/api/v1/auth/token/revoke":
			fakeGateway.revoke(w, r)
		default:
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = io.WriteString(w, `{"error":"invalid credentials"}`)
		}
	}))
	t.Cleanup(gateway.Close)

	objects := &contractObjectStore{objects: map[string][]byte{}}
	ratesStore := rates.NewPostgresStore(db)
	dependencies := httpapi.RouteDependencies{
		Database:       db,
		ExpenseStore:   expenses.NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db))).WithRates(httpapi.NewRatePort(ratesStore)),
		RatesStore:     ratesStore,
		AccessStore:    identity.NewPostgresAccessStore(db),
		InventoryStore: inventory.NewPostgresStore(db, identity.NewClient(identity.NewPostgresAccessStore(db))),
		StructureStore: structure.NewPostgresStore(db),
		Branding:       branding.NewStore(db, objects),
		ObjectStore:    objects,
		ExpenseMax:     1 << 20,
		AuthGateway:    gateway.URL,
		HTTPClient:     &http.Client{Timeout: 5 * time.Second},
		CookieSecure:   false,
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    verifier,
			Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
			Authorizer:  authorizer,
		},
		Version: versioning.VersionIdentity{
			Service: "api", Version: "contract-version", BuildID: "contract-build",
			BuiltAt: "2026-11-02T00:00:00Z", Environment: "test", ContractVersion: "v1",
		},
	}
	app := contractApp(t, dependencies, []string{contractOrigin})
	return contractHarness{app: app, db: db, objects: objects, tokens: tokens, gatewayURL: gateway.URL, gateway: fakeGateway}
}

// contractApp mirrors cmd/server: the same error handler, middleware order,
// CORS policy and route table.
func contractApp(t *testing.T, dependencies httpapi.RouteDependencies, origins []string) *fiber.App {
	t.Helper()
	app := fiber.New(fiber.Config{
		ErrorHandler:    middleware.ErrorHandler,
		AppName:         "Falak API",
		BodyLimit:       int(dependencies.ExpenseMax + 1<<20),
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
	})
	app.Hooks().OnPreStartupMessage(func(data *fiber.PreStartupMessageData) error {
		data.PreventDefault = true
		return nil
	})
	app.Use(observability.Middleware(context.Background()))
	app.Use(versioning.Middleware(dependencies.Version))
	if len(origins) > 0 {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     origins,
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "Traceparent", "Tracestate"},
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowCredentials: true,
		}))
	}
	httpapi.Register(app, dependencies)
	return app
}

func (h contractHarness) request(t *testing.T, method, path, subject string, body []byte) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Origin", contractOrigin)
	if subject != "" {
		request.Header.Set("Authorization", "Bearer "+h.tokens[subject])
	}
	if len(body) > 0 {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

// requestWithCookie sends an unauthenticated request carrying only the refresh cookie.
func (h contractHarness) requestWithCookie(t *testing.T, method, path, refreshToken string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Origin", contractOrigin)
	request.Header.Set("Cookie", "falak_refresh="+refreshToken)
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func (h contractHarness) upload(t *testing.T, path string, fields map[string]string, filename string, contents []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := form.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Origin", contractOrigin)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+h.tokens[contractAdmin])
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func decodeBody[T any](t *testing.T, response *http.Response) T {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var value T
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

// errorEnvelope checks the envelope shape and that its machine code is code.
// Routes that return a specific code pass that code; generic refusals pass
// the generic code for their status, such as apierr.NotFound for 404.
func errorEnvelope(t *testing.T, response *http.Response, code apierr.Code) middleware.ErrorResponse {
	t.Helper()
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("content type = %q, want application/json", contentType)
	}
	envelope := decodeBody[middleware.ErrorResponse](t, response)
	if envelope.Error != string(code) || envelope.RequestID == "" || envelope.Timestamp == "" {
		t.Fatalf("error envelope = %+v, want code %s with requestId and timestamp", envelope, code)
	}
	return envelope
}

func requireStatus(t *testing.T, response *http.Response, want int) {
	t.Helper()
	if response.StatusCode != want {
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("status = %d, want %d; body = %s", response.StatusCode, want, body)
	}
}

// requireErrorCode checks the machine code of a refusal rendered by the error
// envelope. The message is free prose and is not compared.
func requireErrorCode(t *testing.T, response *http.Response, status int, code string) {
	t.Helper()
	requireStatus(t, response, status)
	envelope := decodeBody[middleware.ErrorResponse](t, response)
	if envelope.StatusCode != status || envelope.Error != code || envelope.Message == "" || envelope.Message == code {
		t.Fatalf("error = %+v, want status %d code %q with a prose message", envelope, status, code)
	}
}

func requireError(t *testing.T, response *http.Response, status int, code apierr.Code, message string) {
	t.Helper()
	requireStatus(t, response, status)
	envelope := errorEnvelope(t, response, code)
	if envelope.StatusCode != status || envelope.Message != message {
		t.Fatalf("error = %+v, want status %d message %q", envelope, status, message)
	}
}

func TestContractHealthAndVersion(t *testing.T) {
	h := newContractHarness(t)

	health := h.request(t, http.MethodGet, "/healthz", "", nil)
	requireStatus(t, health, http.StatusOK)
	body, err := io.ReadAll(health.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = health.Body.Close()
	if string(body) != "OK" {
		t.Fatalf("health body = %q, want OK", body)
	}
	if requestID := health.Header.Get("X-Request-ID"); requestID == "" {
		t.Fatal("health response has no X-Request-ID")
	}

	ready := h.request(t, http.MethodGet, "/readyz", "", nil)
	requireStatus(t, ready, http.StatusOK)
	_ = ready.Body.Close()

	for _, path := range []string{"/meta/version", "/api/v1/meta/version"} {
		response := h.request(t, http.MethodGet, path, "", nil)
		requireStatus(t, response, http.StatusOK)
		if got := response.Header.Get("X-API-Version"); got != "contract-version" {
			t.Fatalf("%s X-API-Version = %q", path, got)
		}
		if got := response.Header.Get("X-Build-Id"); got != "contract-build" {
			t.Fatalf("%s X-Build-Id = %q", path, got)
		}
		identity := decodeBody[versioning.VersionIdentity](t, response)
		if identity.Service != "api" || identity.ContractVersion != "v1" || identity.Version != "contract-version" {
			t.Fatalf("%s body = %+v", path, identity)
		}
	}
}

func TestContractUnknownRouteAndMethod(t *testing.T) {
	h := newContractHarness(t)

	notFound := h.request(t, http.MethodGet, "/api/v1/no-such-route", "", nil)
	requireError(t, notFound, http.StatusNotFound, apierr.NotFound, "Cannot GET /api/v1/no-such-route")

	methodNotAllowed := h.request(t, http.MethodPost, "/healthz", "", nil)
	requireStatus(t, methodNotAllowed, http.StatusMethodNotAllowed)
	_ = methodNotAllowed.Body.Close()
	if allow := methodNotAllowed.Header.Get("Allow"); !strings.Contains(allow, "GET") {
		t.Fatalf("Allow = %q, want GET", allow)
	}

	malformed := h.request(t, http.MethodGet, "/api/v1/items?page=abc", contractStaff, nil)
	requireError(t, malformed, http.StatusBadRequest, apierr.InvalidPagination, "page must be a positive integer")
}

func TestContractCORS(t *testing.T) {
	h := newContractHarness(t)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/items", nil)
	request.Header.Set("Origin", contractOrigin)
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	requireStatus(t, response, http.StatusNoContent)
	if origin := response.Header.Get("Access-Control-Allow-Origin"); origin != contractOrigin {
		t.Fatalf("Access-Control-Allow-Origin = %q", origin)
	}
	if credentials := response.Header.Get("Access-Control-Allow-Credentials"); credentials != "true" {
		t.Fatalf("Access-Control-Allow-Credentials = %q", credentials)
	}
	if methods := response.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "GET") {
		t.Fatalf("Access-Control-Allow-Methods = %q", methods)
	}
}

func TestContractAuthFailures(t *testing.T) {
	h := newContractHarness(t)

	missing := h.request(t, http.MethodGet, "/api/v1/items", "", nil)
	requireError(t, missing, http.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")

	invalid := httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	invalid.Header.Set("Authorization", "Bearer not-a-token")
	invalidResponse, err := h.app.Test(invalid, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, invalidResponse, http.StatusUnauthorized, apierr.InvalidToken, "invalid or expired access token")

	unassigned := h.request(t, http.MethodGet, "/api/v1/items", contractNoRole, nil)
	requireError(t, unassigned, http.StatusForbidden, apierr.AccessNotAssigned, "Falak access has not been assigned")

	forbidden := h.request(t, http.MethodPost, "/api/v1/items", contractStaff, []byte(`{}`))
	requireError(t, forbidden, http.StatusForbidden, apierr.Forbidden, "insufficient permission")

	allowed := h.request(t, http.MethodGet, "/api/v1/items", contractStaff, nil)
	requireStatus(t, allowed, http.StatusOK)
	_ = allowed.Body.Close()
}

func TestContractPaginationAndValidation(t *testing.T) {
	h := newContractHarness(t)

	page := h.request(t, http.MethodGet, "/api/v1/categories?page=1&page_size=2", contractStaff, nil)
	requireStatus(t, page, http.StatusOK)
	result := decodeBody[struct {
		Items    []map[string]any `json:"items"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
		Total    int              `json:"total"`
	}](t, page)
	if result.Page != 1 || result.PageSize != 2 || result.Total < 2 || len(result.Items) != 2 {
		t.Fatalf("page = %+v, want two of at least two rows", result)
	}

	tooLarge := h.request(t, http.MethodGet, "/api/v1/categories?page_size=101", contractStaff, nil)
	requireError(t, tooLarge, http.StatusBadRequest, apierr.InvalidPagination, "page_size must be between 1 and 100")

	cases := []struct {
		path    string
		code    apierr.Code
		message string
	}{
		{"/api/v1/items?sort=stockHigh", apierr.InvalidSort, "sort must be name_asc, name_desc, stock_desc, or stock_asc"},
		{"/api/v1/items?status=critical", apierr.InvalidStatus, "status must be all, low, or out"},
		{"/api/v1/locations?sort=stock_desc", apierr.InvalidSort, "sort must be name_asc, name_desc, items_desc, or items_asc"},
		{"/api/v1/balances?status=lost", apierr.InvalidStatus, "status must be critical, approaching, ok, or alert"},
		{"/api/v1/movements?sort=sideways", apierr.InvalidSort, "sort must be newest or oldest"},
		{"/api/v1/movements?movement_type=broken", apierr.InvalidFilter, "movement_type must be a comma-separated list of intake, transfer, usage, waste, or adjust"},
		{"/api/v1/movements?from=not-a-date", apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant"},
		{"/api/v1/movements/summary?from=2026-01-01&to=2026-02-01&interval=week", apierr.InvalidSummaryInterval, "interval must be day or 3h"},
		{"/api/v1/movements/summary?from=2026-01-01&to=2027-06-01", apierr.SummaryRangeTooLarge, "range for interval day is at most 366 days"},
		{"/api/v1/dashboard-summary?recent_limit=0", apierr.InvalidRecentLimit, "recent_limit must be an integer from 1 to 10"},
		{"/api/v1/reasons?type=other", apierr.InvalidReasonType, "type must be waste or consume"},
		{"/api/v1/expenses/not-a-uuid", apierr.InvalidID, "invalid expense ID"},
		{"/api/v1/iam/assignments", apierr.InvalidSubject, "subject is required and must be at most 128 characters"},
	}
	for _, test := range cases {
		t.Run(test.path, func(t *testing.T) {
			response := h.request(t, http.MethodGet, test.path, contractAdmin, nil)
			requireError(t, response, http.StatusBadRequest, test.code, test.message)
		})
	}

	badBatch := h.request(t, http.MethodPost, "/api/v1/movements/batches", contractAdmin, []byte(`{"request_id":"not-a-uuid"}`))
	requireError(t, badBatch, http.StatusBadRequest, apierr.InvalidBody, "invalid movement batch body")
}

func TestContractInventoryBodies(t *testing.T) {
	h := newContractHarness(t)

	categories := h.request(t, http.MethodGet, "/api/v1/categories", contractStaff, nil)
	requireStatus(t, categories, http.StatusOK)
	if categoryPage := decodeBody[struct {
		Items []struct {
			ID     uuid.UUID `json:"id"`
			Slug   string    `json:"slug"`
			Active bool      `json:"active"`
		} `json:"items"`
	}](t, categories); len(categoryPage.Items) == 0 || categoryPage.Items[0].Slug == "" {
		t.Fatalf("categories = %+v", categoryPage)
	}

	locations := h.request(t, http.MethodGet, "/api/v1/locations", contractStaff, nil)
	requireStatus(t, locations, http.StatusOK)
	_ = decodeBody[map[string]any](t, locations)

	items := h.request(t, http.MethodGet, "/api/v1/items", contractStaff, nil)
	requireStatus(t, items, http.StatusOK)
	itemPage := decodeBody[struct {
		Items        []map[string]any `json:"items"`
		Page         int              `json:"page"`
		PageSize     int              `json:"page_size"`
		Total        int              `json:"total"`
		StatusCounts struct {
			All int `json:"all"`
			Low int `json:"low"`
			Out int `json:"out"`
		} `json:"status_counts"`
	}](t, items)
	if itemPage.Page != 1 || itemPage.PageSize != 50 {
		t.Fatalf("item page = %+v", itemPage)
	}

	settings := h.request(t, http.MethodGet, "/api/v1/item-location-settings", contractStaff, nil)
	requireStatus(t, settings, http.StatusOK)
	_ = decodeBody[map[string]any](t, settings)

	reasons := h.request(t, http.MethodGet, "/api/v1/reasons", contractStaff, nil)
	requireStatus(t, reasons, http.StatusOK)
	_ = decodeBody[map[string]any](t, reasons)

	balances := h.request(t, http.MethodGet, "/api/v1/balances", contractStaff, nil)
	requireError(t, balances, http.StatusForbidden, apierr.PermissionRequired, "inventory.balance.read is required to read balances across locations")

	movements := h.request(t, http.MethodGet, "/api/v1/movements", contractStaff, nil)
	requireStatus(t, movements, http.StatusOK)
	movementPage := decodeBody[struct {
		Items          []map[string]any `json:"items"`
		Page           int              `json:"page"`
		PageSize       int              `json:"page_size"`
		Total          int              `json:"total"`
		OperationTotal int              `json:"op_total"`
	}](t, movements)
	if movementPage.Page != 1 || movementPage.PageSize != 50 {
		t.Fatalf("movement page = %+v", movementPage)
	}

	operators := h.request(t, http.MethodGet, "/api/v1/movements/operators", contractStaff, nil)
	requireStatus(t, operators, http.StatusOK)
	_ = decodeBody[map[string]any](t, operators)

	summary := h.request(t, http.MethodGet, "/api/v1/movements/summary?from=2026-01-01&to=2026-01-02", contractStaff, nil)
	requireStatus(t, summary, http.StatusOK)
	if body := decodeBody[struct {
		Interval string `json:"interval"`
		Timezone string `json:"timezone"`
		Buckets  []any  `json:"buckets"`
	}](t, summary); body.Interval != "day" || body.Timezone != "Asia/Tehran" || body.Buckets == nil {
		t.Fatalf("summary = %+v", body)
	}

	dashboard := h.request(t, http.MethodGet, "/api/v1/dashboard-summary", contractStaff, nil)
	requireStatus(t, dashboard, http.StatusOK)
	if body := decodeBody[struct {
		SeverityVisible bool  `json:"severity_visible"`
		RecentMovements []any `json:"recent_movements"`
	}](t, dashboard); body.SeverityVisible || body.RecentMovements == nil {
		t.Fatalf("staff dashboard = %+v", body)
	}

	adminDashboard := h.request(t, http.MethodGet, "/api/v1/dashboard-summary", contractAdmin, nil)
	requireStatus(t, adminDashboard, http.StatusOK)
	if body := decodeBody[struct {
		SeverityVisible bool `json:"severity_visible"`
	}](t, adminDashboard); !body.SeverityVisible {
		t.Fatalf("admin dashboard = %+v", body)
	}

	adminBalances := h.request(t, http.MethodGet, "/api/v1/balances", contractAdmin, nil)
	requireStatus(t, adminBalances, http.StatusOK)
	_ = decodeBody[map[string]any](t, adminBalances)
}

func TestContractAdminRoutes(t *testing.T) {
	h := newContractHarness(t)

	retired := h.request(t, http.MethodGet, "/api/v1/admin"+"/users/roles", contractAdmin, nil)
	requireError(t, retired, http.StatusNotFound, apierr.NotFound, "Cannot GET /api/v1/admin/users/roles")

	staff := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject="+contractStaff, contractStaff, nil)
	requireError(t, staff, http.StatusForbidden, apierr.Forbidden, "insufficient permission")

	admin := h.request(t, http.MethodGet, "/api/v1/iam/assignments?subject="+contractStaff, contractAdmin, nil)
	requireStatus(t, admin, http.StatusOK)
	assignments := decodeBody[[]identity.IAMAssignment](t, admin)
	if len(assignments) != 1 || assignments[0].Subject != contractStaff || assignments[0].Role != "staff" {
		t.Fatalf("assignments = %+v, want staff assignment for %s", assignments, contractStaff)
	}

	staffRename := h.request(t, http.MethodPut, "/api/v1/iam/members/"+contractStaff+"/display-name", contractStaff, []byte(`{"display_name":"Self"}`))
	requireError(t, staffRename, http.StatusForbidden, apierr.Forbidden, "insufficient permission")

	displayName := h.request(t, http.MethodPut, "/api/v1/iam/members/"+contractStaff+"/display-name", contractAdmin, []byte(`{"display_name":"  Contract   Staff  "}`))
	requireStatus(t, displayName, http.StatusOK)
	if body := decodeBody[map[string]string](t, displayName); body["display_name"] != "Contract Staff" {
		t.Fatalf("display name body = %+v", body)
	}

	badName := h.request(t, http.MethodPut, "/api/v1/iam/members/"+contractStaff+"/display-name", contractAdmin, []byte(`{"display_name":"   "}`))
	requireError(t, badName, http.StatusBadRequest, apierr.InvalidDisplayName, "display_name must be 1 to 120 characters")
}

func TestContractAuthRoutes(t *testing.T) {
	h := newContractHarness(t)

	login := h.request(t, http.MethodPost, "/api/v1/auth/login", "", []byte(`{"identifier":"09120000000","password":"secret"}`))
	requireStatus(t, login, http.StatusOK)
	if body := decodeBody[map[string]string](t, login); body["access_token"] != "contract-access" || body["expires_at"] == "" {
		t.Fatalf("login body = %+v", body)
	}
	cookies := login.Header.Values("Set-Cookie")
	if len(cookies) == 0 || !strings.Contains(cookies[0], "falak_refresh=contract-refresh") || !strings.Contains(strings.ToLower(cookies[0]), "httponly") {
		t.Fatalf("login Set-Cookie = %v", cookies)
	}

	refresh := h.request(t, http.MethodPost, "/api/v1/auth/refresh", "", nil)
	requireError(t, refresh, http.StatusUnauthorized, apierr.SessionExpired, "session expired")

	logout := h.request(t, http.MethodPost, "/api/v1/auth/logout", "", nil)
	requireStatus(t, logout, http.StatusNoContent)
	cookies = logout.Header.Values("Set-Cookie")
	if len(cookies) == 0 || !strings.Contains(cookies[0], "falak_refresh=") {
		t.Fatalf("logout Set-Cookie = %v", cookies)
	}
	if calls := h.gateway.revokeCalls(); len(calls) != 0 {
		t.Fatalf("logout without cookie made gateway revoke calls %v", calls)
	}

	// Logout with a refresh cookie revokes it at the gateway, then clears the
	// cookie. No token pair may reach the client.
	logoutWithCookie := h.requestWithCookie(t, http.MethodPost, "/api/v1/auth/logout", "logout-refresh-token")
	requireStatus(t, logoutWithCookie, http.StatusNoContent)
	if calls := h.gateway.revokeCalls(); len(calls) != 1 || calls[0] != "logout-refresh-token" {
		t.Fatalf("gateway revoke calls = %v, want exactly [logout-refresh-token]", calls)
	}
	if calls := h.gateway.refreshCalls(); len(calls) != 0 {
		t.Fatalf("logout made gateway refresh calls %v, want none when revoke succeeds", calls)
	}
	cookies = logoutWithCookie.Header.Values("Set-Cookie")
	if len(cookies) == 0 || !strings.Contains(cookies[0], "falak_refresh=") || strings.Contains(strings.Join(cookies, ";"), "rotated-refresh") {
		t.Fatalf("logout with cookie Set-Cookie = %v", cookies)
	}
	if body, _ := io.ReadAll(logoutWithCookie.Body); strings.Contains(string(body), "rotated") || strings.Contains(string(body), "logout-refresh-token") {
		t.Fatalf("logout body leaks tokens: %s", body)
	}

	// A gateway failure during revocation must not block logout, and must not
	// trigger a rotation that would issue a fresh pair.
	h.gateway.setRevokeStatus(http.StatusInternalServerError)
	logoutGatewayDown := h.requestWithCookie(t, http.MethodPost, "/api/v1/auth/logout", "logout-refresh-token")
	requireStatus(t, logoutGatewayDown, http.StatusNoContent)
	cookies = logoutGatewayDown.Header.Values("Set-Cookie")
	if len(cookies) == 0 || !strings.Contains(cookies[0], "falak_refresh=") {
		t.Fatalf("logout with gateway failure Set-Cookie = %v", cookies)
	}
	if calls := h.gateway.refreshCalls(); len(calls) != 0 {
		t.Fatalf("logout after revoke 500 made gateway refresh calls %v, want none", calls)
	}
	h.gateway.setRevokeStatus(http.StatusNoContent)

	session := h.request(t, http.MethodGet, "/api/v1/auth/session", contractStaff, nil)
	requireStatus(t, session, http.StatusOK)
	if body := decodeBody[struct {
		Subject     string   `json:"subject"`
		OrgID       string   `json:"org_id"`
		Roles       []string `json:"roles"`
		Permissions []string `json:"permissions"`
	}](t, session); body.Subject != contractStaff || body.OrgID != testutil.OrgID.String() || len(body.Roles) != 1 || body.Roles[0] != "staff" || len(body.Permissions) == 0 {
		t.Fatalf("session body = %+v, want org_id %s", body, testutil.OrgID)
	}

	profile := h.request(t, http.MethodPut, "/api/v1/auth/profile", contractStaff, []byte(`{"display_name":"Contract Staff"}`))
	requireStatus(t, profile, http.StatusOK)
}

func TestContractExpenseUploadDownloadAndExport(t *testing.T) {
	h := newContractHarness(t)
	normalized, err := receiptimage.Normalize(context.Background(), "note.png", pngFixture(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}

	categories := h.request(t, http.MethodGet, "/api/v1/expense-categories", contractStaff, nil)
	requireError(t, categories, http.StatusForbidden, apierr.Forbidden, "insufficient permission")

	adminCategories := h.request(t, http.MethodGet, "/api/v1/expense-categories", contractAdmin, nil)
	requireStatus(t, adminCategories, http.StatusOK)
	list := decodeBody[[]struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	}](t, adminCategories)
	if len(list) == 0 {
		t.Fatal("expense categories are empty")
	}

	missingCategory := h.upload(t, "/api/v1/expenses", map[string]string{"amount": "25000"}, "note.png", pngFixture())
	requireError(t, missingCategory, http.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")

	created := h.upload(t, "/api/v1/expenses", map[string]string{
		"category_id": list[0].ID,
		"amount":      "25000",
		"title":       "Contract expense",
	}, "note.png", pngFixture())
	requireStatus(t, created, http.StatusCreated)
	expense := decodeBody[struct {
		ID               string `json:"id"`
		Title            string `json:"title"`
		CategoryID       string `json:"category_id"`
		CurrencyCode     string `json:"currency_code"`
		CurrencyLabel    string `json:"currency_label"`
		Denomination     string `json:"denomination"`
		EnteredAmount    string `json:"entered_amount"`
		AmountMinorUnits string `json:"amount_minor_units"`
		Status           string `json:"status"`
		OriginalFilename string `json:"original_filename"`
		MediaType        string `json:"media_type"`
		FileSize         int64  `json:"file_size"`
		CreatedAt        string `json:"created_at"`
	}](t, created)
	if expense.ID == "" || expense.CurrencyCode != "IRR" || expense.CurrencyLabel != "Rial" || expense.Denomination != "toman" ||
		expense.EnteredAmount != "25000.00000000" || expense.AmountMinorUnits != "250000" || expense.Status != "unpaid" ||
		expense.OriginalFilename != normalized.Filename || expense.MediaType != normalized.MediaType || expense.FileSize != int64(len(normalized.Contents)) || expense.CreatedAt == "" {
		t.Fatalf("created expense = %+v", expense)
	}

	download := h.request(t, http.MethodGet, "/api/v1/expenses/"+expense.ID+"/file", contractAdmin, nil)
	requireStatus(t, download, http.StatusOK)
	file, err := io.ReadAll(download.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = download.Body.Close()
	if !bytes.Equal(file, normalized.Contents) {
		t.Fatal("downloaded file differs from the normalized image")
	}
	if got := download.Header.Get("Content-Type"); got != normalized.MediaType {
		t.Fatalf("download Content-Type = %q", got)
	}
	if got := download.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("download X-Content-Type-Options = %q", got)
	}
	if got := download.Header.Get("Content-Disposition"); !strings.Contains(got, "inline") || !strings.Contains(got, normalized.Filename) {
		t.Fatalf("download Content-Disposition = %q", got)
	}

	listResponse := h.request(t, http.MethodGet, "/api/v1/expenses?page=1&page_size=1", contractAdmin, nil)
	requireStatus(t, listResponse, http.StatusOK)
	expensePage := decodeBody[struct {
		Items    []map[string]any `json:"items"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
		Total    int              `json:"total"`
	}](t, listResponse)
	if expensePage.Page != 1 || expensePage.PageSize != 1 || expensePage.Total != 1 || len(expensePage.Items) != 1 {
		t.Fatalf("expense page = %+v", expensePage)
	}

	get := h.request(t, http.MethodGet, "/api/v1/expenses/"+expense.ID, contractAdmin, nil)
	requireStatus(t, get, http.StatusOK)
	_ = decodeBody[map[string]any](t, get)

	missing := h.request(t, http.MethodGet, "/api/v1/expenses/"+uuid.NewString(), contractAdmin, nil)
	requireError(t, missing, http.StatusNotFound, apierr.ExpenseNotFound, "expense not found")

	export := h.request(t, http.MethodGet, "/api/v1/expenses/export.csv", contractAdmin, nil)
	requireStatus(t, export, http.StatusOK)
	if got := export.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Fatalf("export Content-Type = %q", got)
	}
	if got := export.Header.Get("Content-Disposition"); got != "attachment; filename=expenses.csv" {
		t.Fatalf("export Content-Disposition = %q", got)
	}
	csvBody, err := io.ReadAll(export.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = export.Body.Close()
	if !strings.HasPrefix(string(csvBody), "id,title,category,currency,denomination") {
		t.Fatalf("export CSV = %q", csvBody)
	}

	pdfBytes := []byte("%PDF-1.4\ncontract evidence\n%%EOF\n")
	pdfCreated := h.upload(t, "/api/v1/expenses", map[string]string{
		"category_id": list[0].ID,
		"amount":      "25000",
		"title":       "Contract PDF expense",
	}, "note.pdf", pdfBytes)
	requireStatus(t, pdfCreated, http.StatusCreated)
	pdfExpense := decodeBody[struct {
		ID               string `json:"id"`
		OriginalFilename string `json:"original_filename"`
		MediaType        string `json:"media_type"`
		FileSize         int64  `json:"file_size"`
	}](t, pdfCreated)
	if pdfExpense.OriginalFilename != "note.pdf" || pdfExpense.MediaType != "application/pdf" || pdfExpense.FileSize != int64(len(pdfBytes)) {
		t.Fatalf("created PDF expense = %+v", pdfExpense)
	}
	pdfDownload := h.request(t, http.MethodGet, "/api/v1/expenses/"+pdfExpense.ID+"/file", contractAdmin, nil)
	requireStatus(t, pdfDownload, http.StatusOK)
	pdfFile, err := io.ReadAll(pdfDownload.Body)
	_ = pdfDownload.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pdfFile, pdfBytes) {
		t.Fatal("downloaded PDF differs from the upload")
	}
	if got := pdfDownload.Header.Get("Content-Type"); got != "application/pdf" {
		t.Fatalf("PDF download Content-Type = %q", got)
	}
	if got := pdfDownload.Header.Get("Content-Disposition"); !strings.Contains(got, "inline") || !strings.Contains(got, "note.pdf") {
		t.Fatalf("PDF download Content-Disposition = %q", got)
	}

	// Over the expense limit but under the BodyLimit, so the handler's own 413
	// message is the contract rather than the transport's.
	tooLarge := h.upload(t, "/api/v1/expenses", map[string]string{
		"category_id": list[0].ID,
		"amount":      "25000",
	}, "large.png", append(pngFixture(), bytes.Repeat([]byte{0}, 1<<20)...))
	requireError(t, tooLarge, http.StatusRequestEntityTooLarge, apierr.FileTooLarge, "expense file exceeds the configured size limit")
}

func TestContractItemLogos(t *testing.T) {
	h := newContractHarness(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 36 36"><circle cx="18" cy="18" r="10"/></svg>`)
	h.objects.objects["item-logos/chicken.svg"] = svg
	var categoryID uuid.UUID
	if err := h.db.QueryRow(`SELECT id FROM inventory.categories WHERE org_id=$1 ORDER BY id LIMIT 1`, testutil.OrgID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO inventory.items(id,category_id,sku,name_fa,name_en,unit,storage_requirement,image_slug,org_id)
		VALUES($1,$2,'CONTRACT-LOGO','لوگو','Logo','kg','ambient','chicken',$3)`, uuid.New(), categoryID, testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	response := h.request(t, http.MethodGet, "/api/v1/item-logos/chicken", "", nil)
	requireStatus(t, response, http.StatusOK)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if !bytes.Equal(body, svg) {
		t.Fatalf("logo body = %q", body)
	}
	for header, want := range map[string]string{
		"Content-Type":            "image/svg+xml",
		"Cache-Control":           "public, max-age=3600",
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; sandbox",
	} {
		if got := response.Header.Get(header); got != want {
			t.Fatalf("%s = %q, want %q", header, got, want)
		}
	}

	missing := h.request(t, http.MethodGet, "/api/v1/item-logos/missing", "", nil)
	requireError(t, missing, http.StatusNotFound, apierr.ItemLogoNotFound, "item logo not found")

	invalid := h.request(t, http.MethodGet, "/api/v1/item-logos/Bad_Slug", "", nil)
	requireError(t, invalid, http.StatusNotFound, apierr.ItemLogoNotFound, "item logo not found")
}

func TestContractReadyAndGatewayFailures(t *testing.T) {
	h := newContractHarness(t)

	unavailable := contractObjectStore{objects: map[string][]byte{}, pingErr: io.ErrUnexpectedEOF}
	failingDependencies := httpapi.RouteDependencies{
		Database:    h.db,
		ObjectStore: &unavailable,
		Version:     versioning.VersionIdentity{Service: "api", Version: "v", BuildID: "b"},
	}
	failing := &closingErrorDatabase{DB: h.db}
	failingDependencies.Database = failing
	app := contractApp(t, failingDependencies, nil)
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, response, http.StatusServiceUnavailable, apierr.ServiceUnavailable, "database unavailable")

	failingDependencies.Database = h.db
	app = contractApp(t, failingDependencies, nil)
	request = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	response, err = app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, response, http.StatusServiceUnavailable, apierr.ServiceUnavailable, "object storage unavailable")

	// An unreachable Orbit Auth gateway maps to 502 with the product message.
	dead := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	gatewayDependencies := failingDependencies
	gatewayDependencies.Database = h.db
	gatewayDependencies.ObjectStore = &contractObjectStore{objects: map[string][]byte{}}
	gatewayDependencies.AuthGateway = deadURL
	gatewayDependencies.HTTPClient = &http.Client{Timeout: 500 * time.Millisecond}
	app = contractApp(t, gatewayDependencies, nil)
	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	response, err = app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, response, http.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")
}

type closingErrorDatabase struct {
	*sql.DB
}

func (d *closingErrorDatabase) PingContext(context.Context) error {
	return &net.OpError{Op: "dial", Err: io.ErrUnexpectedEOF}
}

func pngFixture() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}
}
