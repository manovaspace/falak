package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const internalTestOrgID = "6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10"

var internalTestOrg = uuid.MustParse(internalTestOrgID)

type fakeInternalAccess struct {
	roles    map[string][]authorization.Role
	names    map[string]string
	subjects []string
	err      error
	org      uuid.UUID
}

func (f *fakeInternalAccess) noteOrg(ctx context.Context) {
	if org, ok := tenancy.OrgFrom(ctx); ok {
		f.org = org
	}
}

func (f *fakeInternalAccess) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	f.noteOrg(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return f.roles[subject], nil
}

func (f *fakeInternalAccess) DisplayName(ctx context.Context, subject string) (string, error) {
	f.noteOrg(ctx)
	if f.err != nil {
		return "", f.err
	}
	return f.names[subject], nil
}

func (f *fakeInternalAccess) SetDisplayName(ctx context.Context, subject, name string) error {
	f.noteOrg(ctx)
	if f.err != nil {
		return f.err
	}
	f.names[subject] = name
	return nil
}

func (f *fakeInternalAccess) SubjectsMatching(ctx context.Context, _ string) ([]string, error) {
	f.noteOrg(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return f.subjects, nil
}

const internalTestToken = "test-internal-value"

func newInternalTestApp(store InternalAccess, token string) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	InternalHandler{Store: store}.Register(app, token)
	return app
}

func internalRequest(t *testing.T, app *fiber.App, method, path, token, body string) *http.Response {
	t.Helper()
	return internalRequestWithOrg(t, app, method, path, token, internalTestOrgID, body)
}

func internalRequestWithOrg(t *testing.T, app *fiber.App, method, path, token, org, body string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if org != "" {
		request.Header.Set(OrgIDHeader, org)
	}
	if body != "" {
		request.Header.Set("Content-Type", fiber.MIMEApplicationJSON)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func internalErrorEnvelope(t *testing.T, response *http.Response) middleware.ErrorResponse {
	t.Helper()
	return internalErrorEnvelopeWithCode(t, response, apierr.FromStatus(response.StatusCode))
}

func internalErrorEnvelopeWithCode(t *testing.T, response *http.Response, code apierr.Code) middleware.ErrorResponse {
	t.Helper()
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("content type = %q, want application/json", contentType)
	}
	defer func() { _ = response.Body.Close() }()
	var envelope middleware.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error != string(code) || envelope.Message == "" || envelope.StatusCode != response.StatusCode {
		t.Fatalf("error envelope = %+v", envelope)
	}
	return envelope
}

func TestInternalIdentityRequiresBearerToken(t *testing.T) {
	store := &fakeInternalAccess{names: map[string]string{"orbit-1": "Sara"}}
	app := newInternalTestApp(store, internalTestToken)

	for name, token := range map[string]string{"missing": "", "wrong": "some-other-value"} {
		t.Run(name, func(t *testing.T) {
			response := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=orbit-1", token, "")
			if response.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", response.StatusCode)
			}
			if envelope := internalErrorEnvelopeWithCode(t, response, apierr.InternalAuthenticationRequired); envelope.Message != "internal authentication required" {
				t.Fatalf("message = %q", envelope.Message)
			}
		})
	}

	response := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=orbit-1", internalTestToken, "")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("authorized status = %d, want 200", response.StatusCode)
	}
}

func TestInternalIdentityRequiresOrgHeader(t *testing.T) {
	store := &fakeInternalAccess{names: map[string]string{"orbit-1": "Sara"}}
	app := newInternalTestApp(store, internalTestToken)

	missing := internalRequestWithOrg(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=orbit-1", internalTestToken, "", "")
	if missing.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("missing X-Org-ID status = %d, want 400", missing.StatusCode)
	}
	if envelope := internalErrorEnvelopeWithCode(t, missing, apierr.OrgIDRequired); envelope.Message != OrgIDHeader+" is required" {
		t.Fatalf("message = %q", envelope.Message)
	}

	malformed := internalRequestWithOrg(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=orbit-1", internalTestToken, "not-a-uuid", "")
	if malformed.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("malformed X-Org-ID status = %d, want 400", malformed.StatusCode)
	}
	_ = malformed.Body.Close()
}

func TestInternalIdentityReadsAndWrites(t *testing.T) {
	store := &fakeInternalAccess{
		roles:    map[string][]authorization.Role{"orbit-1": {RoleAdmin, RoleStaff}},
		names:    map[string]string{"orbit-1": "Sara", "orbit-2": "Reza"},
		subjects: []string{"orbit-1"},
	}
	app := newInternalTestApp(store, internalTestToken)

	roles := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=orbit-1", internalTestToken, "")
	if roles.StatusCode != fiber.StatusOK {
		t.Fatalf("roles status = %d", roles.StatusCode)
	}
	if store.org != internalTestOrg {
		t.Fatalf("store saw org %s, want %s", store.org, internalTestOrg)
	}
	var rolesBody struct {
		Subject string   `json:"subject"`
		Roles   []string `json:"roles"`
	}
	if err := json.NewDecoder(roles.Body).Decode(&rolesBody); err != nil {
		t.Fatal(err)
	}
	_ = roles.Body.Close()
	if rolesBody.Subject != "orbit-1" || len(rolesBody.Roles) != 2 || rolesBody.Roles[0] != "admin" || rolesBody.Roles[1] != "staff" {
		t.Fatalf("roles body = %+v", rolesBody)
	}

	name := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/display-name?subject=orbit-1", internalTestToken, "")
	if name.StatusCode != fiber.StatusOK {
		t.Fatalf("display-name status = %d", name.StatusCode)
	}
	var nameBody struct {
		Subject     string `json:"subject"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(name.Body).Decode(&nameBody); err != nil {
		t.Fatal(err)
	}
	_ = name.Body.Close()
	if nameBody.Subject != "orbit-1" || nameBody.DisplayName != "Sara" {
		t.Fatalf("display-name body = %+v", nameBody)
	}

	unknown := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/display-name?subject=missing", internalTestToken, "")
	if unknown.StatusCode != fiber.StatusOK {
		t.Fatalf("unknown display-name status = %d, want 200", unknown.StatusCode)
	}
	var unknownBody struct {
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(unknown.Body).Decode(&unknownBody); err != nil {
		t.Fatal(err)
	}
	_ = unknown.Body.Close()
	if unknownBody.DisplayName != "" {
		t.Fatalf("unknown display name = %q, want empty", unknownBody.DisplayName)
	}

	bulk := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/display-names", internalTestToken, `{"subjects":["orbit-1","orbit-2","orbit-1",""]}`)
	if bulk.StatusCode != fiber.StatusOK {
		t.Fatalf("display-names status = %d", bulk.StatusCode)
	}
	var bulkBody struct {
		Names map[string]string `json:"names"`
	}
	if err := json.NewDecoder(bulk.Body).Decode(&bulkBody); err != nil {
		t.Fatal(err)
	}
	_ = bulk.Body.Close()
	if len(bulkBody.Names) != 2 || bulkBody.Names["orbit-1"] != "Sara" || bulkBody.Names["orbit-2"] != "Reza" {
		t.Fatalf("display-names body = %+v", bulkBody)
	}

	matching := internalRequest(t, app, http.MethodGet, "/internal/identity/v1/subjects?pattern=%25Sara%25", internalTestToken, "")
	if matching.StatusCode != fiber.StatusOK {
		t.Fatalf("subjects status = %d", matching.StatusCode)
	}
	var matchingBody struct {
		Subjects []string `json:"subjects"`
	}
	if err := json.NewDecoder(matching.Body).Decode(&matchingBody); err != nil {
		t.Fatal(err)
	}
	_ = matching.Body.Close()
	if len(matchingBody.Subjects) != 1 || matchingBody.Subjects[0] != "orbit-1" {
		t.Fatalf("subjects body = %+v", matchingBody)
	}

	renamed := internalRequest(t, app, http.MethodPut, "/internal/identity/v1/display-name?subject=orbit-2", internalTestToken, `{"display_name":"  Reza   Ahmadi  "}`)
	if renamed.StatusCode != fiber.StatusOK {
		body := internalErrorEnvelope(t, renamed)
		t.Fatalf("rename status = %d, message = %q", renamed.StatusCode, body.Message)
	}
	var renamedBody struct {
		Subject     string `json:"subject"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(renamed.Body).Decode(&renamedBody); err != nil {
		t.Fatal(err)
	}
	_ = renamed.Body.Close()
	if renamedBody.Subject != "orbit-2" || renamedBody.DisplayName != "Reza Ahmadi" {
		t.Fatalf("rename body = %+v", renamedBody)
	}
	if store.names["orbit-2"] != "Reza Ahmadi" {
		t.Fatalf("stored name = %q", store.names["orbit-2"])
	}
}

func TestInternalIdentityValidationAndUnknownRoute(t *testing.T) {
	app := newInternalTestApp(&fakeInternalAccess{names: map[string]string{}}, internalTestToken)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   apierr.Code
	}{
		{name: "missing subject", method: http.MethodGet, path: "/internal/identity/v1/roles", status: fiber.StatusBadRequest, code: apierr.InvalidSubject},
		{name: "missing pattern", method: http.MethodGet, path: "/internal/identity/v1/subjects", status: fiber.StatusBadRequest, code: apierr.PatternRequired},
		{name: "invalid name", method: http.MethodPut, path: "/internal/identity/v1/display-name?subject=orbit-1", body: `{"display_name":"   "}`, status: fiber.StatusBadRequest, code: apierr.InvalidDisplayName},
		{name: "invalid body", method: http.MethodPost, path: "/internal/identity/v1/display-names", body: `not-json`, status: fiber.StatusBadRequest, code: apierr.SubjectsRequired},
		{name: "unknown route", method: http.MethodGet, path: "/internal/identity/v1/nope", status: fiber.StatusNotFound, code: apierr.NotFound},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			response := internalRequest(t, app, test.method, test.path, internalTestToken, test.body)
			if response.StatusCode != test.status {
				_ = response.Body.Close()
				t.Fatalf("status = %d, want %d", response.StatusCode, test.status)
			}
			internalErrorEnvelopeWithCode(t, response, test.code)
		})
	}
}

func TestInternalIdentityChecksPermission(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	authStore := memstore.New()
	authStore.SetRoles(internalTestOrgID, SystemRoles())
	authStore.SetAssignments(internalTestOrgID, "orbit-1", []authorization.Assignment{
		{OrgID: internalTestOrgID, Subject: "orbit-1", RoleKey: string(RoleStaff)},
	})
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	InternalHandler{
		Store:      &fakeInternalAccess{},
		Authorizer: authorization.NewRBAC(catalog, authStore),
	}.Register(app, internalTestToken)

	allowed := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/check", internalTestToken, `{"subject":"orbit-1","permission":"inventory.write","scopes":[]}`)
	if allowed.StatusCode != fiber.StatusOK {
		t.Fatalf("check status = %d", allowed.StatusCode)
	}
	var allowedBody struct {
		Allowed bool   `json:"allowed"`
		Reason  string `json:"reason"`
	}
	if err := json.NewDecoder(allowed.Body).Decode(&allowedBody); err != nil {
		t.Fatal(err)
	}
	_ = allowed.Body.Close()
	if !allowedBody.Allowed || allowedBody.Reason != "granted" {
		t.Fatalf("allowed body = %+v", allowedBody)
	}

	denied := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/check", internalTestToken, `{"subject":"orbit-1","permission":"finance.entries.read","scopes":[]}`)
	if denied.StatusCode != fiber.StatusOK {
		t.Fatalf("denied check status = %d", denied.StatusCode)
	}
	var deniedBody struct {
		Allowed bool   `json:"allowed"`
		Reason  string `json:"reason"`
	}
	if err := json.NewDecoder(denied.Body).Decode(&deniedBody); err != nil {
		t.Fatal(err)
	}
	_ = denied.Body.Close()
	if deniedBody.Allowed || deniedBody.Reason != "no_grant" {
		t.Fatalf("denied body = %+v", deniedBody)
	}
}

func TestInternalIdentityCapabilities(t *testing.T) {
	authStore := memstore.New()
	authStore.SetRoles(internalTestOrgID, SystemRoles())
	authStore.SetAssignments(internalTestOrgID, "orbit-1", []authorization.Assignment{
		{OrgID: internalTestOrgID, Subject: "orbit-1", RoleKey: string(RoleCashier), Scope: authorization.Scope{Type: "site", ID: "site-1"}},
	})
	authorizer, err := NewAuthorizer(authStore)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	InternalHandler{
		Store:      &fakeInternalAccess{},
		Authorizer: authorizer,
		Modules: func(_ context.Context, _ uuid.UUID) ([]string, error) {
			return []string{"finance", "inventory"}, nil
		},
		SwitchableModules: []string{"inventory", "finance", "people", "sales"},
	}.Register(app, internalTestToken)

	t.Run("omitted modules falls back to handler module lister", func(t *testing.T) {
		resp := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/capabilities", internalTestToken, `{"subject":"orbit-1"}`)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		defer func() { _ = resp.Body.Close() }()
		var body CapabilityManifest
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.OrgID != internalTestOrgID || body.Version == "" {
			t.Fatalf("manifest = %+v", body)
		}
		if len(body.Modules) != 2 || body.Modules[0] != "finance" || body.Modules[1] != "inventory" {
			t.Fatalf("modules = %v", body.Modules)
		}
		perm, ok := body.Permissions[string(PermFinanceEntriesWriteOwn)]
		if !ok || perm.Scope != "sites" || len(perm.Sites) != 1 || perm.Sites[0] != "site-1" {
			t.Fatalf("finance.entries.write.own = %+v, ok=%v", perm, ok)
		}
		if _, ok := body.Permissions[string(PermStructureSitesRead)]; !ok {
			t.Fatal("expected core structure.sites.read permission")
		}
	})

	t.Run("explicit empty modules disables switchable modules without fallback", func(t *testing.T) {
		resp := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/capabilities", internalTestToken, `{"subject":"orbit-1","modules":[]}`)
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		defer func() { _ = resp.Body.Close() }()
		var body CapabilityManifest
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Modules) != 0 {
			t.Fatalf("modules = %v, want empty", body.Modules)
		}
		if _, ok := body.Permissions[string(PermFinanceEntriesWriteOwn)]; ok {
			t.Fatal("disabled finance permission should be omitted")
		}
		if _, ok := body.Permissions[string(PermStructureSitesRead)]; !ok {
			t.Fatal("core structure.sites.read should remain when finance is disabled")
		}
	})

	t.Run("validates subject and body", func(t *testing.T) {
		badBody := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/capabilities", internalTestToken, `{`)
		if badBody.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("bad body status = %d, want 400", badBody.StatusCode)
		}
		internalErrorEnvelopeWithCode(t, badBody, apierr.InvalidBody)

		badSubject := internalRequest(t, app, http.MethodPost, "/internal/identity/v1/capabilities", internalTestToken, `{"subject":"  "}`)
		if badSubject.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("bad subject status = %d, want 400", badSubject.StatusCode)
		}
		internalErrorEnvelopeWithCode(t, badSubject, apierr.InvalidSubject)
	})
}
