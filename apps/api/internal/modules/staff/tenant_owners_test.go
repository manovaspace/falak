package staff_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
)

const (
	testStaffToken   = "staff-bearer-token"
	testTemplate     = "https://{slug}.falak.example.test"
	testIdemKey      = "00000000-0000-4000-8000-000000000001"
	testReason       = "Onboarding the new client"
	testPhone        = "+989121234567"
	testEmail        = "ali@example.com"
	testInviteToken  = "tok-abc-123"
	testOrgSlug      = "acme"
	testInviteExpiry = "2026-12-01T00:00:00Z"
)

// gatewayCall is one request the fake Orbit Auth gateway received.
type gatewayCall struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   map[string]any
}

// fakeGateway answers the staff routes of Orbit Auth. respond returns the status
// and a JSON value, or a raw string for a non-JSON body.
type fakeGateway struct {
	mu      sync.Mutex
	calls   []gatewayCall
	respond func(call gatewayCall) (int, any)
}

func (g *fakeGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	call := gatewayCall{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone()}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &call.Body)
	}
	g.mu.Lock()
	g.calls = append(g.calls, call)
	respond := g.respond
	g.mu.Unlock()
	status, body := http.StatusOK, any(map[string]any{})
	if respond != nil {
		status, body = respond(call)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if raw, ok := body.(string); ok {
		_, _ = w.Write([]byte(raw))
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (g *fakeGateway) callCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.calls)
}

func (g *fakeGateway) last() gatewayCall {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.calls[len(g.calls)-1]
}

// fakeTenants provisions into the mock store. The first call creates the
// organization, later calls find it already provisioned, as a replay does.
type fakeTenants struct {
	store      *mockStore
	calls      int
	provisionE error
	auditErr   error
	audits     []iamaudit.Entry
	auditOrgs  []uuid.UUID
}

func (f *fakeTenants) ProvisionTenant(_ context.Context, orgID uuid.UUID, name, slug string) (bool, error) {
	f.calls++
	if f.provisionE != nil {
		return false, f.provisionE
	}
	created := f.calls == 1
	if _, ok := f.store.orgs[orgID]; !ok {
		f.store.orgs[orgID] = provisioning.OrgRecord{OrgID: orgID, Name: name, Slug: slug, ProvisionedAt: time.Now()}
	}
	return created, nil
}

func (f *fakeTenants) RecordStaffAudit(_ context.Context, orgID uuid.UUID, entry iamaudit.Entry) error {
	if f.auditErr != nil {
		return f.auditErr
	}
	f.auditOrgs = append(f.auditOrgs, orgID)
	f.audits = append(f.audits, entry)
	return nil
}

type tenantHarness struct {
	app     *fiber.App
	store   *mockStore
	tenants *fakeTenants
	gateway *fakeGateway
	server  *httptest.Server
	orgID   uuid.UUID
}

func newTenantHarness(t *testing.T, template string) *tenantHarness {
	t.Helper()
	return newTenantHarnessWith(t, template, nil)
}

// newTenantHarnessWith is newTenantHarness with a Vercel domain stub. A nil
// domains stands for an environment without Vercel.
func newTenantHarnessWith(t *testing.T, template string, domains staff.DomainProvisioner) *tenantHarness {
	t.Helper()
	h := &tenantHarness{store: newMockStore(), gateway: &fakeGateway{}, orgID: uuid.New()}
	h.tenants = &fakeTenants{store: h.store}
	h.server = httptest.NewServer(h.gateway)
	t.Cleanup(h.server.Close)
	h.store.orgs[h.orgID] = provisioning.OrgRecord{OrgID: h.orgID, Name: "Existing", Slug: "existing", ProvisionedAt: time.Now()}

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(staff.WithStaffSubject(c.Context(), "staff:console-admin"))
		return c.Next()
	})
	handler := staff.Handler{
		Store:             h.store,
		Audit:             &mockAuditReader{},
		Tenants:           h.tenants,
		GatewayURL:        h.server.URL,
		Client:            &http.Client{Timeout: 2 * time.Second},
		TenantURLTemplate: template,
		Domains:           domains,
	}
	handler.RegisterRoutes(app.Group("/api/v1/staff"))
	h.app = app
	return h
}

// do sends one request to the Falak app with the staff bearer token and an extra
// header that must never reach the gateway.
func (h *tenantHarness) do(t *testing.T, method, path string, body any) (int, http.Header, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, path, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testStaffToken)
	req.Header.Set("X-Caller-Secret", "must-not-forward")
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, resp.Header, out
}

func gatewayOrgJSON(orgID, slug string) map[string]any {
	return map[string]any{
		"id": orgID, "name": "Acme Co", "slug": slug, "status": "active",
		"created_at": "2026-11-22T10:00:00Z", "member_count": 1, "owner_user_ids": []string{},
	}
}

func createdPhoneAnswer(orgID, token string) map[string]any {
	answer := map[string]any{
		"organization": gatewayOrgJSON(orgID, testOrgSlug),
		"owner_invite": map[string]any{"id": "inv-1", "phone": testPhone, "role": "owner", "expires_at": testInviteExpiry},
	}
	if token != "" {
		answer["token"] = token
	}
	return answer
}

func createBody(extra map[string]any) map[string]any {
	body := map[string]any{
		"name":            "Acme Co",
		"owner_phone":     testPhone,
		"idempotency_key": testIdemKey,
		"reason":          testReason,
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func TestCreateTenantPhoneWithTemplateReturnsInviteURL(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}

	status, headers, body := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(map[string]any{"plan_key": "pro"}))
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body %v", status, body)
	}
	if got := headers.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := body["invite_url"]; got != "https://acme.falak.example.test/invite#"+testInviteToken {
		t.Fatalf("invite_url = %v", got)
	}
	if _, ok := body["invite_token"]; ok {
		t.Fatal("invite_token must not be set when a template is configured")
	}

	call := h.gateway.last()
	if call.Method != http.MethodPost || call.Path != "/api/v1/staff/orgs" {
		t.Fatalf("gateway call = %s %s", call.Method, call.Path)
	}
	if got := call.Header.Get("Authorization"); got != "Bearer "+testStaffToken {
		t.Fatalf("Authorization forwarded = %q", got)
	}
	if got := call.Header.Get("X-Caller-Secret"); got != "" {
		t.Fatalf("caller header leaked to gateway: %q", got)
	}
	if call.Body["reason"] != testReason || call.Body["idempotency_key"] != testIdemKey {
		t.Fatalf("gateway body = %v", call.Body)
	}
	if call.Body["accept_url"] != testTemplate+"/invite" {
		t.Fatalf("accept_url = %v", call.Body["accept_url"])
	}

	if len(h.tenants.audits) != 2 {
		t.Fatalf("audit rows = %d, want 2", len(h.tenants.audits))
	}
	if h.tenants.audits[0].Action != iamaudit.ActionStaffTenantCreate || h.tenants.audits[1].Action != iamaudit.ActionStaffOwnerInvite {
		t.Fatalf("audit actions = %q, %q", h.tenants.audits[0].Action, h.tenants.audits[1].Action)
	}
	if h.tenants.audits[1].TargetID != "inv-1" || h.tenants.audits[1].After.(map[string]any)["channel"] != "phone" {
		t.Fatalf("owner audit = %+v", h.tenants.audits[1])
	}
	raw, _ := json.Marshal(h.tenants.audits)
	for _, secret := range []string{testPhone, testInviteToken} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("audit leaks %q", secret)
		}
	}
	if got := h.store.subscriptions[mustParse(t, newOrg)]; got.PlanKey != "pro" || got.Status != "active" || got.ChangedBy != "staff:console-admin" || got.Reason != testReason {
		t.Fatalf("subscription = %+v", got)
	}
}

func TestCreateTenantEmailWithoutTemplate(t *testing.T) {
	h := newTenantHarness(t, "")
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		answer := createdPhoneAnswer(newOrg, "")
		answer["owner_invite"] = map[string]any{"id": "inv-2", "email": testEmail, "role": "owner", "expires_at": testInviteExpiry}
		return http.StatusCreated, answer
	}
	body := map[string]any{
		"name":            "Acme Co",
		"owner_email":     testEmail,
		"idempotency_key": testIdemKey,
		"reason":          testReason,
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", body)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body %v", status, out)
	}
	if _, ok := out["invite_url"]; ok {
		t.Fatal("invite_url must be absent without a token")
	}
	if _, ok := out["invite_token"]; ok {
		t.Fatal("invite_token must be absent for an email owner")
	}
	if _, ok := h.gateway.last().Body["accept_url"]; ok {
		t.Fatal("accept_url must be absent without a template")
	}
	ownerInvite := out["owner_invite"].(map[string]any)
	if ownerInvite["email"] != testEmail {
		t.Fatalf("owner_invite = %v", ownerInvite)
	}
}

func TestCreateTenantPhoneWithoutTemplateReturnsToken(t *testing.T) {
	h := newTenantHarness(t, "")
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusCreated {
		t.Fatalf("status = %d", status)
	}
	if out["invite_token"] != testInviteToken {
		t.Fatalf("invite_token = %v", out["invite_token"])
	}
	if _, ok := out["invite_url"]; ok {
		t.Fatal("invite_url must be absent without a template")
	}
}

func TestCreateTenantValidationBeforeGateway(t *testing.T) {
	cases := []struct {
		name     string
		body     map[string]any
		wantCode string
		status   int
	}{
		{"missing name", createBody(map[string]any{"name": "  "}), "name_required", 400},
		{"name too long", createBody(map[string]any{"name": strings.Repeat("ن", 201)}), "invalid_name", 400},
		{"both contacts", createBody(map[string]any{"owner_email": testEmail}), "owner_contact_invalid", 400},
		{"no contact", createBody(map[string]any{"owner_phone": ""}), "owner_contact_invalid", 400},
		{"bad idempotency key", createBody(map[string]any{"idempotency_key": "not-a-uuid"}), "invalid_idempotency_key", 400},
		{"short reason", createBody(map[string]any{"reason": "ok"}), "reason_required", 400},
		{"unknown plan", createBody(map[string]any{"plan_key": "gold"}), "plan_not_found", 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTenantHarness(t, testTemplate)
			status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", tc.body)
			if status != tc.status || out["error"] != tc.wantCode {
				t.Fatalf("status %d error %v, want %d %s", status, out["error"], tc.status, tc.wantCode)
			}
			if h.gateway.callCount() != 0 {
				t.Fatalf("gateway calls = %d, want 0", h.gateway.callCount())
			}
		})
	}
}

func TestCreateTenantRejectsInactivePlan(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.store.plans["retired"] = entitlements.Plan{Key: "retired", Active: false}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(map[string]any{"plan_key": "retired"}))
	if status != http.StatusConflict {
		t.Fatalf("status = %d, body %v", status, out)
	}
	if h.gateway.callCount() != 0 {
		t.Fatal("gateway must not be called for an inactive plan")
	}
}

func TestCreateTenantReplaySafeAndKeepsOperatorSubscription(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	newOrg := uuid.New()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg.String(), testInviteToken)
	}
	status, _, _ := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(map[string]any{"plan_key": "pro"}))
	if status != http.StatusCreated {
		t.Fatalf("first status = %d", status)
	}
	// An operator changes the subscription between the two calls.
	if _, err := h.store.SetSubscription(context.Background(), newOrg, "free", "active", "operator:alice", "manual change"); err != nil {
		t.Fatal(err)
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(map[string]any{"plan_key": "pro"}))
	if status != http.StatusCreated {
		t.Fatalf("replay status = %d, body %v", status, out)
	}
	if got := h.store.subscriptions[newOrg]; got.PlanKey != "free" || got.ChangedBy != "operator:alice" {
		t.Fatalf("replay overrode operator subscription: %+v", got)
	}
}

func TestCreateTenantLocalFailureAfterGatewaySuccessIsRetryable(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}
	h.tenants.provisionE = errors.New("database unavailable")
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusBadGateway || out["error"] != "tenant_provision_incomplete" {
		t.Fatalf("status %d body %v", status, out)
	}
	if !strings.Contains(out["message"].(string), "same idempotency_key") {
		t.Fatalf("message = %v", out["message"])
	}
}

func TestCreateTenantGatewayFailureMapping(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     any
		wantHTTP int
		wantCode string
	}{
		{"slug taken", http.StatusConflict, map[string]any{"error": "slug is taken"}, 409, "slug_taken"},
		{"generic conflict", http.StatusConflict, map[string]any{"error": "already exists"}, 409, "conflict"},
		{"gateway 400", http.StatusBadRequest, map[string]any{"error": "invalid slug"}, 400, "invalid_request"},
		{"gateway 422", http.StatusUnprocessableEntity, map[string]any{"error": "bad accept url"}, 422, "invalid_request"},
		{"gateway 429", http.StatusTooManyRequests, map[string]any{"error": "slow down"}, 429, "rate_limited"},
		{"gateway 401", http.StatusUnauthorized, map[string]any{"error": "unauthorized"}, 403, "forbidden"},
		{"gateway 403", http.StatusForbidden, map[string]any{"error": "forbidden"}, 403, "forbidden"},
		{"route not registered", http.StatusMethodNotAllowed, "", 503, "service_unavailable"},
		{"route missing as plain text", http.StatusNotFound, "404 page not found", 503, "service_unavailable"},
		{"gateway 500", http.StatusInternalServerError, map[string]any{"error": "upstream error"}, 502, "upstream_unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTenantHarness(t, testTemplate)
			h.gateway.respond = func(call gatewayCall) (int, any) { return tc.status, tc.body }
			status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
			if status != tc.wantHTTP || out["error"] != tc.wantCode {
				t.Fatalf("status %d error %v, want %d %s", status, out["error"], tc.wantHTTP, tc.wantCode)
			}
			if len(h.tenants.audits) != 0 {
				t.Fatal("no audit row may be written when the gateway refuses")
			}
		})
	}
}

func TestCreateTenantGatewayTimeoutIs502(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		time.Sleep(3 * time.Second)
		return http.StatusCreated, createdPhoneAnswer(uuid.New().String(), "")
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusBadGateway || out["error"] != "upstream_unavailable" {
		t.Fatalf("status %d body %v", status, out)
	}
}

func TestCreateTenantWithoutGatewayIs503(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	handler := staff.Handler{Store: h.store, Audit: &mockAuditReader{}, Tenants: h.tenants, TenantURLTemplate: testTemplate}
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(staff.WithStaffSubject(c.Context(), "staff:console-admin"))
		return c.Next()
	})
	handler.RegisterRoutes(app.Group("/api/v1/staff"))
	h.app = app
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusServiceUnavailable || out["message"] != "organization service is not configured" {
		t.Fatalf("status %d body %v", status, out)
	}
}

func TestListTenantOwnersFiltersAndMasks(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusOK, map[string]any{
			"organization": gatewayOrgJSON(h.orgID.String(), testOrgSlug),
			"members": []map[string]any{
				{"user_id": "u-owner", "role": "owner", "status": "active", "joined_at": "2026-11-01T00:00:00Z"},
				{"user_id": "u-admin", "role": "admin", "status": "active", "joined_at": "2026-11-02T00:00:00Z"},
				{"user_id": "u-member", "role": "member", "status": "active", "joined_at": "2026-11-03T00:00:00Z"},
			},
			"pending_invites": []map[string]any{
				{"id": "inv-p", "phone": testPhone, "role": "owner", "expires_at": testInviteExpiry},
				{"id": "inv-e", "email": testEmail, "role": "owner", "expires_at": testInviteExpiry},
				{"id": "inv-m", "email": "member@example.com", "role": "member", "expires_at": testInviteExpiry},
			},
		}
	}
	status, headers, out := h.do(t, http.MethodGet, "/api/v1/staff/tenants/"+h.orgID.String()+"/owners", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d body %v", status, out)
	}
	if headers.Get("Cache-Control") != "no-store" {
		t.Fatal("owners answer must be no-store")
	}
	if h.gateway.last().Method != http.MethodGet || h.gateway.last().Path != "/api/v1/staff/orgs/"+h.orgID.String() {
		t.Fatalf("gateway call = %s %s", h.gateway.last().Method, h.gateway.last().Path)
	}
	members := out["members"].([]any)
	if len(members) != 2 {
		t.Fatalf("members = %v, want owner and admin only", members)
	}
	pending := out["pending_invites"].([]any)
	if len(pending) != 2 {
		t.Fatalf("pending invites = %v, want owner invitations only", pending)
	}
	phoneInvite := pending[0].(map[string]any)
	emailInvite := pending[1].(map[string]any)
	if phoneInvite["channel"] != "phone" || phoneInvite["contact_masked"] != "+989*******67" {
		t.Fatalf("phone invite = %v", phoneInvite)
	}
	if emailInvite["channel"] != "email" || emailInvite["contact_masked"] != "a***@example.com" {
		t.Fatalf("email invite = %v", emailInvite)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), testPhone) || strings.Contains(string(raw), testEmail) {
		t.Fatal("answer leaks a full contact")
	}
}

func TestListTenantOwnersGatewayAnswers(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	cases := []struct {
		name     string
		status   int
		body     any
		wantHTTP int
		wantCode string
	}{
		{"unknown tenant", http.StatusNotFound, map[string]any{"error": "organization not found"}, 404, "tenant_not_found"},
		{"route not registered", http.StatusNotFound, "404 page not found", 503, "service_unavailable"},
		{"gateway 500", http.StatusInternalServerError, "boom", 502, "upstream_unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h.gateway.respond = func(call gatewayCall) (int, any) { return tc.status, tc.body }
			status, _, out := h.do(t, http.MethodGet, "/api/v1/staff/tenants/"+h.orgID.String()+"/owners", nil)
			if status != tc.wantHTTP || out["error"] != tc.wantCode {
				t.Fatalf("status %d error %v, want %d %s", status, out["error"], tc.wantHTTP, tc.wantCode)
			}
		})
	}
}

func TestInviteTenantOwnerReturnsLinkWithLocalSlug(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, map[string]any{
			"invite": map[string]any{"id": "inv-9", "phone": testPhone, "role": "owner", "expires_at": testInviteExpiry},
			"token":  testInviteToken,
		}
	}
	status, headers, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/owner-invites",
		map[string]any{"owner_phone": testPhone, "reason": testReason})
	if status != http.StatusCreated {
		t.Fatalf("status = %d body %v", status, out)
	}
	if headers.Get("Cache-Control") != "no-store" {
		t.Fatal("owner invite answer must be no-store")
	}
	if out["invite_url"] != "https://existing.falak.example.test/invite#"+testInviteToken {
		t.Fatalf("invite_url = %v", out["invite_url"])
	}
	call := h.gateway.last()
	if call.Path != "/api/v1/staff/orgs/"+h.orgID.String()+"/owner-invites" || call.Body["accept_url"] != testTemplate+"/invite" {
		t.Fatalf("gateway call = %s body %v", call.Path, call.Body)
	}
	if call.Body["reason"] != testReason {
		t.Fatalf("reason not in body: %v", call.Body)
	}
	if len(h.tenants.audits) != 1 || h.tenants.audits[0].Action != iamaudit.ActionStaffOwnerInvite {
		t.Fatalf("audit = %+v", h.tenants.audits)
	}
	if h.tenants.audits[0].TargetID != "inv-9" {
		t.Fatalf("audit target = %q", h.tenants.audits[0].TargetID)
	}
}

func TestInviteTenantOwnerUnknownTenantSkipsGateway(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+uuid.New().String()+"/owner-invites",
		map[string]any{"owner_email": testEmail, "reason": testReason})
	if status != http.StatusNotFound || out["error"] != "tenant_not_found" {
		t.Fatalf("status %d body %v", status, out)
	}
	if h.gateway.callCount() != 0 {
		t.Fatal("gateway must not be called for an unknown tenant")
	}
}

func TestInviteTenantOwnerEmailHasNoToken(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, map[string]any{
			"invite": map[string]any{"id": "inv-e", "email": testEmail, "role": "owner", "expires_at": testInviteExpiry},
		}
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/owner-invites",
		map[string]any{"owner_email": testEmail, "reason": testReason})
	if status != http.StatusCreated {
		t.Fatalf("status = %d", status)
	}
	if _, ok := out["invite_url"]; ok {
		t.Fatal("no link for an email invitation")
	}
	if _, ok := out["invite_token"]; ok {
		t.Fatal("no token for an email invitation")
	}
	if h.tenants.audits[0].After.(map[string]any)["channel"] != "email" {
		t.Fatalf("audit channel = %v", h.tenants.audits[0].After)
	}
}

func TestInviteTenantOwnerValidation(t *testing.T) {
	h := newTenantHarness(t, testTemplate)
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/owner-invites",
		map[string]any{"owner_phone": testPhone, "owner_email": testEmail, "reason": testReason})
	if status != http.StatusBadRequest || out["error"] != "owner_contact_invalid" {
		t.Fatalf("status %d body %v", status, out)
	}
	status, _, out = h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/owner-invites",
		map[string]any{"owner_phone": testPhone, "reason": "x"})
	if status != http.StatusBadRequest || out["error"] != "reason_required" {
		t.Fatalf("status %d body %v", status, out)
	}
	if h.gateway.callCount() != 0 {
		t.Fatal("gateway must not be called on invalid input")
	}
}

// mustParse returns the UUID of a string that the test wrote itself.
func mustParse(t *testing.T, raw string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
