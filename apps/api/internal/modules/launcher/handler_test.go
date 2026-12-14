package launcher_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/launcher"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// fakeModules is an in-memory ModuleStore. Each method answers with the error
// the test sets, so the handler's status mapping is what the test checks.
type fakeModules struct {
	statuses   []entitlements.ModuleStatus
	enableErr  error
	disableErr error
	requestErr error
	cancelErr  error
}

func (f *fakeModules) ModuleStatuses(context.Context, uuid.UUID) ([]entitlements.ModuleStatus, error) {
	return f.statuses, nil
}

func (f *fakeModules) Enable(context.Context, uuid.UUID, entitlements.Module, string) error {
	return f.enableErr
}

func (f *fakeModules) Disable(context.Context, uuid.UUID, entitlements.Module, string) error {
	return f.disableErr
}

func (f *fakeModules) CreateModuleRequest(_ context.Context, _ uuid.UUID, module entitlements.Module, _, note string) (entitlements.ModuleRequest, error) {
	if f.requestErr != nil {
		return entitlements.ModuleRequest{}, f.requestErr
	}
	if _, err := entitlements.ValidateRequestNote(note); err != nil {
		return entitlements.ModuleRequest{}, err
	}
	return entitlements.ModuleRequest{
		ID: uuid.New(), Module: module, Status: entitlements.RequestOpen, Note: note, CreatedAt: time.Now(),
	}, nil
}

func (f *fakeModules) CancelModuleRequest(_ context.Context, _ uuid.UUID, module entitlements.Module, id uuid.UUID, _ string) (entitlements.ModuleRequest, error) {
	if f.cancelErr != nil {
		return entitlements.ModuleRequest{}, f.cancelErr
	}
	return entitlements.ModuleRequest{ID: id, Module: module, Status: entitlements.RequestCancelled}, nil
}

// fakeRoles maps a subject to its roles for the authenticator.
type fakeRoles map[string][]authorization.Role

func (r fakeRoles) Roles(_ context.Context, subject string) ([]authorization.Role, error) {
	return r[subject], nil
}

type moduleHarness struct {
	app    *fiber.App
	tokens map[string]string
}

const (
	ownerSubject = "owner-1"
	staffSubject = "staff-1"
)

// newModuleHarness serves the module routes behind the real authenticator, with
// signed tokens for an owner (holds settings.modules.manage) and a staff member.
func newModuleHarness(t *testing.T, store launcher.ModuleStore) moduleHarness {
	t.Helper()
	return newHandlerHarness(t, launcher.Handler{Store: store})
}

// newHandlerHarness serves the launcher handler the test builds, behind the real
// authenticator. Auth is filled in here; the test sets the stores it needs.
func newHandlerHarness(t *testing.T, handler launcher.Handler) moduleHarness {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"mod-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := testutil.OrgID.String()
	roleStore := memstore.New()
	roleStore.SetRoles(orgID, identity.SystemRoles())
	roleStore.SetAssignments(orgID, ownerSubject, []authorization.Assignment{
		{OrgID: orgID, Subject: ownerSubject, RoleKey: string(identity.RoleOwner)},
	})
	roleStore.SetAssignments(orgID, staffSubject, []authorization.Assignment{
		{OrgID: orgID, Subject: staffSubject, RoleKey: string(identity.RoleStaff)},
	})
	authorizer := authorization.NewRBAC(catalog, roleStore)
	auth := identity.Authenticator{
		Verifier: verifier,
		Repository: identity.Repository{Roles: fakeRoles{
			ownerSubject: {identity.RoleOwner},
			staffSubject: {identity.RoleStaff},
		}},
		Authorizer: authorizer,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Auth = auth
	handler.RegisterRoutes(app.Group("/api/v1"))

	tokens := map[string]string{}
	for _, subject := range []string{ownerSubject, staffSubject} {
		token, err := orbittoken.SignAccessTokenWithOrg(key, "mod-key", subject, testutil.OrgID.String(), time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = token
	}
	return moduleHarness{app: app, tokens: tokens}
}

func (h moduleHarness) do(t *testing.T, method, path, subject string, body any) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	if subject != "" {
		request.Header.Set("Authorization", "Bearer "+h.tokens[subject])
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := h.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var decoded map[string]any
	raw, _ := io.ReadAll(response.Body)
	if len(bytes.TrimSpace(raw)) > 0 {
		_ = json.Unmarshal(raw, &decoded)
	}
	return response.StatusCode, decoded
}

func statusesWith(inventoryState string) []entitlements.ModuleStatus {
	entries := entitlements.Catalog()
	statuses := make([]entitlements.ModuleStatus, 0, len(entries))
	for _, entry := range entries {
		state := entitlements.StateNotInPlan
		if entry.Key == entitlements.ModuleInventory {
			state = inventoryState
		}
		statuses = append(statuses, entitlements.ModuleStatus{Descriptor: entry, State: state})
	}
	return statuses
}

func TestModulesListShowsStateAndWhoCanManage(t *testing.T) {
	store := &fakeModules{statuses: statusesWith(entitlements.StateEnabled)}
	h := newModuleHarness(t, store)

	status, body := h.do(t, http.MethodGet, "/api/v1/modules", staffSubject, nil)
	if status != http.StatusOK {
		t.Fatalf("staff GET /modules = %d, want 200", status)
	}
	if body["can_manage"] != false {
		t.Fatalf("staff can_manage = %v, want false", body["can_manage"])
	}
	modules, ok := body["modules"].([]any)
	if !ok || len(modules) != 6 {
		t.Fatalf("modules = %v, want six entries", body["modules"])
	}
	first := modules[0].(map[string]any)
	if first["key"] != "inventory" || first["state"] != entitlements.StateEnabled || first["request"] != nil {
		t.Fatalf("inventory entry = %v", first)
	}
	if first["name_fa"] != "انبار" || first["name_en"] != "Inventory" || first["icon"] != "box" {
		t.Fatalf("inventory catalog fields = %v", first)
	}

	status, body = h.do(t, http.MethodGet, "/api/v1/modules", ownerSubject, nil)
	if status != http.StatusOK || body["can_manage"] != true {
		t.Fatalf("owner GET /modules = %d can_manage=%v, want 200 true", status, body["can_manage"])
	}
}

func TestModulesListFailsClosedWithoutAuthorizer(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"mod-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	launcher.Handler{
		Store: &fakeModules{statuses: statusesWith(entitlements.StateEnabled)},
		Auth: identity.Authenticator{
			Verifier: verifier,
			Repository: identity.Repository{Roles: fakeRoles{
				ownerSubject: {identity.RoleOwner},
			}},
			Evaluator: evaluator,
		},
	}.RegisterRoutes(app.Group("/api/v1"))

	token, err := orbittoken.SignAccessTokenWithOrg(key, "mod-key", ownerSubject, testutil.OrgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	h := moduleHarness{app: app, tokens: map[string]string{ownerSubject: token}}

	status, body := h.do(t, http.MethodGet, "/api/v1/modules", ownerSubject, nil)
	if status != http.StatusOK || body["can_manage"] != false {
		t.Fatalf("owner without Authorizer GET /modules = (%d, can_manage=%v), want (200, false)", status, body["can_manage"])
	}
}

func TestModuleSwitchNeedsSettingsModulesManage(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{})
	for _, path := range []string{"/api/v1/modules/inventory/enable", "/api/v1/modules/inventory/disable"} {
		if status, _ := h.do(t, http.MethodPost, path, staffSubject, nil); status != http.StatusForbidden {
			t.Fatalf("staff POST %s = %d, want 403", path, status)
		}
	}
	if status, _ := h.do(t, http.MethodPost, "/api/v1/modules/inventory/requests", staffSubject, nil); status != http.StatusForbidden {
		t.Fatalf("staff request = %d, want 403", status)
	}
	if status, _ := h.do(t, http.MethodDelete, "/api/v1/modules/inventory/requests/"+uuid.NewString(), staffSubject, nil); status != http.StatusForbidden {
		t.Fatalf("staff cancel = %d, want 403", status)
	}
}

func TestEnableAnswersTheModuleEntry(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{statuses: statusesWith(entitlements.StateEnabled)})
	status, body := h.do(t, http.MethodPost, "/api/v1/modules/inventory/enable", ownerSubject, nil)
	if status != http.StatusOK {
		t.Fatalf("owner enable = %d, want 200", status)
	}
	if body["key"] != "inventory" || body["state"] != entitlements.StateEnabled {
		t.Fatalf("enable body = %v", body)
	}
}

func TestEnableOutsidePlanAnswers409(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{enableErr: fmt.Errorf("%w: finance", entitlements.ErrModuleNotInPlan)})
	status, body := h.do(t, http.MethodPost, "/api/v1/modules/finance/enable", ownerSubject, nil)
	if status != http.StatusConflict || body["error"] != "module_not_in_plan" {
		t.Fatalf("enable outside plan = %d %v, want 409 module_not_in_plan", status, body)
	}
}

func TestEnableWithoutSubscriptionAnswers409(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{enableErr: fmt.Errorf("%w: org", entitlements.ErrNoSubscription)})
	status, body := h.do(t, http.MethodPost, "/api/v1/modules/inventory/enable", ownerSubject, nil)
	if status != http.StatusConflict || body["error"] != "no_subscription" {
		t.Fatalf("enable without subscription = %d %v, want 409 no_subscription", status, body)
	}
}

func TestDisableAnswersTheModuleEntry(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{statuses: statusesWith(entitlements.StateAvailable)})
	status, body := h.do(t, http.MethodPost, "/api/v1/modules/inventory/disable", ownerSubject, nil)
	if status != http.StatusOK || body["state"] != entitlements.StateAvailable {
		t.Fatalf("disable = %d %v, want 200 available", status, body)
	}
}

func TestUnknownModuleAnswers404(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{})
	for _, path := range []string{
		"/api/v1/modules/payroll/enable",
		"/api/v1/modules/payroll/disable",
		"/api/v1/modules/payroll/requests",
		"/api/v1/modules/payroll/requests/" + uuid.NewString(),
	} {
		method := http.MethodPost
		if strings.Contains(path, "/requests/") {
			method = http.MethodDelete
		}
		if status, body := h.do(t, method, path, ownerSubject, nil); status != http.StatusNotFound || body["error"] != "module_not_found" {
			t.Fatalf("%s %s = %d %v, want 404 module_not_found", method, path, status, body)
		}
	}
}

func TestRequestCreatedAnswers201(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{})
	status, body := h.do(t, http.MethodPost, "/api/v1/modules/finance/requests", ownerSubject, map[string]string{"note": "for the quarter close"})
	if status != http.StatusCreated {
		t.Fatalf("request = %d %v, want 201", status, body)
	}
	if body["status"] != "open" || body["module"] != "finance" || body["note"] != "for the quarter close" || body["id"] == "" {
		t.Fatalf("request body = %v", body)
	}
}

func TestRequestWithoutBodyIsAccepted(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{})
	if status, _ := h.do(t, http.MethodPost, "/api/v1/modules/finance/requests", ownerSubject, nil); status != http.StatusCreated {
		t.Fatalf("request without body = %d, want 201", status)
	}
}

func TestRequestRulesAnswer409(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		error string
	}{
		{"module already in plan", entitlements.ErrModuleInPlan, "module_in_plan"},
		{"open request exists", entitlements.ErrRequestExists, "request_exists"},
	} {
		h := newModuleHarness(t, &fakeModules{requestErr: tc.err})
		status, body := h.do(t, http.MethodPost, "/api/v1/modules/finance/requests", ownerSubject, nil)
		if status != http.StatusConflict || body["error"] != tc.error {
			t.Fatalf("%s = %d %v, want 409 %s", tc.name, status, body, tc.error)
		}
	}
}

func TestRequestNoteOverLimitAnswers400(t *testing.T) {
	h := newModuleHarness(t, &fakeModules{})
	status, _ := h.do(t, http.MethodPost, "/api/v1/modules/finance/requests", ownerSubject,
		map[string]string{"note": strings.Repeat("a", 501)})
	if status != http.StatusBadRequest {
		t.Fatalf("501-character note = %d, want 400", status)
	}
}

// An over-long note and an invalid requester are different refusals, so each
// answers 400 with its own code.
func TestRequestRefusalsAnswer400WithTheirCode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		error string
	}{
		{"note longer than 500 characters", entitlements.ErrRequestNoteTooLong, "note_too_long"},
		{"invalid requester", entitlements.ErrInvalidRequest, "invalid_module_request"},
	} {
		h := newModuleHarness(t, &fakeModules{requestErr: tc.err})
		status, body := h.do(t, http.MethodPost, "/api/v1/modules/finance/requests", ownerSubject, nil)
		if status != http.StatusBadRequest || body["error"] != tc.error {
			t.Fatalf("%s = %d %v, want 400 %s", tc.name, status, body, tc.error)
		}
	}
}

func TestCancelRequestAnswers204OrNotFound(t *testing.T) {
	id := uuid.NewString()
	h := newModuleHarness(t, &fakeModules{})
	if status, _ := h.do(t, http.MethodDelete, "/api/v1/modules/finance/requests/"+id, ownerSubject, nil); status != http.StatusNoContent {
		t.Fatalf("cancel = %d, want 204", status)
	}

	missing := newModuleHarness(t, &fakeModules{cancelErr: entitlements.ErrRequestNotFound})
	status, body := missing.do(t, http.MethodDelete, "/api/v1/modules/finance/requests/"+id, ownerSubject, nil)
	if status != http.StatusNotFound || body["error"] != "request_not_found" {
		t.Fatalf("cancel of a closed request = %d %v, want 404 request_not_found", status, body)
	}

	if status, body := h.do(t, http.MethodDelete, "/api/v1/modules/finance/requests/not-a-uuid", ownerSubject, nil); status != http.StatusNotFound || body["error"] != "request_not_found" {
		t.Fatalf("cancel with a malformed id = %d %v, want 404 request_not_found", status, body)
	}
}

func TestModulesWithoutStoreAnswer503(t *testing.T) {
	h := newModuleHarness(t, nil)
	if status, _ := h.do(t, http.MethodGet, "/api/v1/modules", ownerSubject, nil); status != http.StatusServiceUnavailable {
		t.Fatalf("GET without a store = %d, want 503", status)
	}
}

// Every refusal the launcher answers carries its code, a prose message and a
// requestId, as the error envelope does for every other module.
func TestLauncherRefusalsCarryCodeMessageAndRequestID(t *testing.T) {
	for _, tc := range []struct {
		name   string
		store  *fakeModules
		method string
		path   string
		body   any
		status int
		code   string
	}{
		{"unknown module", &fakeModules{}, http.MethodPost, "/api/v1/modules/payroll/enable", nil, http.StatusNotFound, "module_not_found"},
		{"enable outside plan", &fakeModules{enableErr: fmt.Errorf("%w: finance", entitlements.ErrModuleNotInPlan)}, http.MethodPost, "/api/v1/modules/finance/enable", nil, http.StatusConflict, "module_not_in_plan"},
		{"enable without subscription", &fakeModules{enableErr: fmt.Errorf("%w: org", entitlements.ErrNoSubscription)}, http.MethodPost, "/api/v1/modules/inventory/enable", nil, http.StatusConflict, "no_subscription"},
		{"request for a module in plan", &fakeModules{requestErr: entitlements.ErrModuleInPlan}, http.MethodPost, "/api/v1/modules/finance/requests", nil, http.StatusConflict, "module_in_plan"},
		{"request already open", &fakeModules{requestErr: entitlements.ErrRequestExists}, http.MethodPost, "/api/v1/modules/finance/requests", nil, http.StatusConflict, "request_exists"},
		{"note too long", &fakeModules{requestErr: entitlements.ErrRequestNoteTooLong}, http.MethodPost, "/api/v1/modules/finance/requests", nil, http.StatusBadRequest, "note_too_long"},
		{"invalid requester", &fakeModules{requestErr: entitlements.ErrInvalidRequest}, http.MethodPost, "/api/v1/modules/finance/requests", nil, http.StatusBadRequest, "invalid_module_request"},
		{"body is not an object", &fakeModules{}, http.MethodPost, "/api/v1/modules/finance/requests", "not an object", http.StatusBadRequest, "invalid_module_request"},
		{"cancel unknown request", &fakeModules{cancelErr: entitlements.ErrRequestNotFound}, http.MethodDelete, "/api/v1/modules/finance/requests/" + uuid.NewString(), nil, http.StatusNotFound, "request_not_found"},
		{"cancel with malformed id", &fakeModules{}, http.MethodDelete, "/api/v1/modules/finance/requests/not-a-uuid", nil, http.StatusNotFound, "request_not_found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newModuleHarness(t, tc.store)
			status, body := h.do(t, tc.method, tc.path, ownerSubject, tc.body)
			if status != tc.status || body["error"] != tc.code {
				t.Fatalf("status = %d body = %v, want %d %s", status, body, tc.status, tc.code)
			}
			if message, _ := body["message"].(string); message == "" || message == tc.code {
				t.Fatalf("message = %q, want a prose sentence", message)
			}
			if requestID, _ := body["requestId"].(string); requestID == "" {
				t.Fatalf("requestId missing in %v", body)
			}
		})
	}
}
