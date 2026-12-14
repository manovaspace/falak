package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// fakeMemberStore serves the Falak side of the member list. Methods the member
// routes do not call panic through the nil embedded interface.
type fakeMemberStore struct {
	AccessStore

	callerRoles []authorization.Role
	names       map[string]string
	contacts    map[string]MemberContact
	grants      map[string][]AssignmentEntry
	definitions []RoleDefinition
	failNames   bool
}

func (s fakeMemberStore) Roles(context.Context, string) ([]authorization.Role, error) {
	return s.callerRoles, nil
}

func (s fakeMemberStore) ListRoleAssignmentEntries(_ context.Context, subject string) ([]AssignmentEntry, error) {
	if subject == "caller-subject" && len(s.callerRoles) > 0 {
		out := make([]AssignmentEntry, 0, len(s.callerRoles))
		for _, r := range s.callerRoles {
			out = append(out, AssignmentEntry{Subject: subject, Role: string(r)})
		}
		return out, nil
	}
	return s.grants[subject], nil
}

func (s fakeMemberStore) ListRoleDefinitions(context.Context) ([]RoleDefinition, error) {
	return s.definitions, nil
}

// InviteRoles and DeleteInviteRole answer as an empty store. The invitation role
// tests use their own fake.
func (s fakeMemberStore) InviteRoles(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (s fakeMemberStore) DeleteInviteRole(context.Context, string) error {
	return nil
}

func (s fakeMemberStore) InviteParties(context.Context, []string) (map[string]uuid.UUID, error) {
	return map[string]uuid.UUID{}, nil
}

func (s fakeMemberStore) DeleteInviteParty(context.Context, string) error {
	return nil
}

func (s fakeMemberStore) MemberNames(_ context.Context, subjects []string) (map[string]string, error) {
	if s.failNames {
		return nil, errors.New("connection reset")
	}
	out := make(map[string]string)
	for _, subject := range subjects {
		if name, ok := s.names[subject]; ok {
			out[subject] = name
		}
	}
	return out, nil
}

func (s fakeMemberStore) MemberContacts(_ context.Context, subjects []string) (map[string]MemberContact, error) {
	out := make(map[string]MemberContact)
	for _, subject := range subjects {
		if contact, ok := s.contacts[subject]; ok {
			out[subject] = contact
		}
	}
	return out, nil
}

func (s fakeMemberStore) MemberGrants(_ context.Context, subjects []string) (map[string][]AssignmentEntry, error) {
	out := make(map[string][]AssignmentEntry)
	for _, subject := range subjects {
		if grants, ok := s.grants[subject]; ok {
			out[subject] = grants
		}
	}
	return out, nil
}

// MatchMemberSubjects does a literal, case-insensitive match after unescaping the
// LIKE escapes. The normalisation itself is covered by the SQL integration test.
func (s fakeMemberStore) MatchMemberSubjects(_ context.Context, subjects []string, term string) (map[string]bool, error) {
	literal := strings.ToLower(strings.NewReplacer(`\%`, "%", `\_`, "_", `\\`, `\`).Replace(term))
	out := make(map[string]bool)
	for _, subject := range subjects {
		if strings.Contains(strings.ToLower(subject), literal) || strings.Contains(strings.ToLower(s.names[subject]), literal) {
			out[subject] = true
		}
	}
	return out, nil
}

type gatewayRecord struct {
	Method, Path, Authorization, ForwardedFor, Body string
}

type gatewayReply struct {
	status int
	body   string
}

// fakeGateway answers the Orbit Auth member routes by "METHOD path" and records
// every request it receives.
type fakeGateway struct {
	mu      sync.Mutex
	replies map[string]gatewayReply
	records []gatewayRecord
}

func (g *fakeGateway) reply(key string, status int, body string) {
	g.replies[key] = gatewayReply{status: status, body: body}
}

func (g *fakeGateway) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	g.mu.Lock()
	g.records = append(g.records, gatewayRecord{
		Method: r.Method, Path: r.URL.Path, Authorization: r.Header.Get("Authorization"),
		ForwardedFor: r.Header.Get("X-Forwarded-For"), Body: string(raw),
	})
	reply, ok := g.replies[r.Method+" "+r.URL.Path]
	g.mu.Unlock()
	if !ok {
		reply = gatewayReply{status: http.StatusNotFound, body: `{"error":"not found"}`}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(reply.status)
	_, _ = io.WriteString(w, reply.body)
}

func (g *fakeGateway) last(t *testing.T) gatewayRecord {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.records) == 0 {
		t.Fatal("gateway received no request")
	}
	return g.records[len(g.records)-1]
}

func (g *fakeGateway) count() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.records)
}

const memberOrgPath = "/api/v1/orgs/461c9ad2-afef-4f6c-810c-0a828a51c23f"

func newMemberGateway(t *testing.T) (*fakeGateway, *httptest.Server) {
	t.Helper()
	gateway := &fakeGateway{replies: make(map[string]gatewayReply)}
	server := httptest.NewServer(http.HandlerFunc(gateway.serve))
	t.Cleanup(server.Close)
	return gateway, server
}

type memberFixture struct {
	app   *fiber.App
	token string
}

// memberApp mounts the member routes behind the real authenticator, so the
// bearer token, the org fallback and the provisioning path run as in production.
func memberApp(t *testing.T, gatewayURL string, store AccessStore) memberFixture {
	t.Helper()
	return memberAppWith(t, gatewayURL, store, "")
}

// memberAppWith is memberApp with a TENANT_URL_TEMPLATE for the accept link.
func memberAppWith(t *testing.T, gatewayURL string, store AccessStore, tenantURLTemplate string) memberFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"member-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, err := orbittoken.SignAccessToken(key, "member-key", "caller-subject", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := NewAuthorizer(memberTestAuthzStore{store: store})
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{
		Verifier:    verifier,
		FallbackOrg: testutil.OrgID,
		Repository:  Repository{Store: store},
		Authorizer:  authorizer,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	MembersHandler{
		GatewayURL: gatewayURL, Client: &http.Client{Timeout: 5 * time.Second}, Store: store,
		TenantURLTemplate: tenantURLTemplate,
	}.Register(app.Group("/api/v1"), authenticator)
	return memberFixture{app: app, token: token}
}

type memberTestAuthzStore struct {
	store AccessStore
}

func (s memberTestAuthzStore) Roles(ctx context.Context, _ string) ([]authorization.RoleDef, error) {
	byKey := make(map[string]authorization.RoleDef)
	for _, r := range SystemRoles() {
		byKey[r.Key] = r
	}
	if s.store != nil {
		if defs, err := s.store.ListRoleDefinitions(ctx); err == nil {
			for _, d := range defs {
				if _, ok := byKey[d.Key]; ok && len(d.Permissions) == 0 {
					continue
				}
				byKey[d.Key] = authorization.RoleDef{
					Key:         d.Key,
					System:      d.System,
					Permissions: CanonicalPermissions(d.Permissions),
				}
			}
		}
	}
	out := make([]authorization.RoleDef, 0, len(byKey))
	for _, r := range byKey {
		out = append(out, r)
	}
	return out, nil
}

func (s memberTestAuthzStore) Assignments(ctx context.Context, orgID, subject string) ([]authorization.Assignment, error) {
	if s.store == nil {
		return nil, nil
	}
	entries, err := s.store.ListRoleAssignmentEntries(ctx, subject)
	if err != nil {
		return nil, err
	}
	out := make([]authorization.Assignment, 0, len(entries))
	for _, entry := range entries {
		out = append(out, authorization.Assignment{
			OrgID:   orgID,
			Subject: subject,
			RoleKey: entry.Role,
			Scope:   authorization.Scope{Type: entry.ScopeType, ID: entry.ScopeID},
		})
	}
	return out, nil
}

func (f memberFixture) do(t *testing.T, method, path string, body string, headers map[string]string) (int, []byte) {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Authorization", "Bearer "+f.token)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := f.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, raw
}

func joinFixtureStore() fakeMemberStore {
	return fakeMemberStore{
		callerRoles: []authorization.Role{RoleOwner},
		names: map[string]string{
			"owner-sub": "Sara",
			"admin-sub": "Reza",
			"staff-sub": "Ali",
		},
		grants: map[string][]AssignmentEntry{
			"admin-sub": {{Subject: "admin-sub", Role: "admin"}},
			"staff-sub": {{Subject: "staff-sub", Role: "staff", ScopeType: "location", ScopeID: "loc-1"}},
		},
		definitions: []RoleDefinition{
			{Key: "owner", Name: "Owner", System: true, Permissions: withPermission(withPermission(adminRolePermissions, PermUsersAdminsManage), PermSettingsModulesManage)},
			{Key: "admin", Name: "Admin"},
			{Key: "staff", Name: "Staff", System: true, Permissions: []authorization.Permission{PermInventoryCatalogRead, PermInventoryWrite, PermMovementsReadOwn}},
		},
	}
}

const joinFixtureMembers = `{"members":[
	{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"no-role-sub","status":"active","role":"member","created_at":"2026-10-01T00:00:00Z","updated_at":"2026-10-01T00:00:00Z"},
	{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"staff-sub","status":"active","role":"member","created_at":"2026-10-02T00:00:00Z","updated_at":"2026-10-02T00:00:00Z"},
	{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"admin-sub","status":"active","role":"admin","created_at":"2026-10-03T00:00:00Z","updated_at":"2026-10-03T00:00:00Z"},
	{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"owner-sub","status":"active","role":"owner","created_at":"2026-09-01T00:00:00Z","updated_at":"2026-09-01T00:00:00Z"}
]}`

// TestMembersListCarriesPhoneAndEmailWhenStored returns the stored contact of a
// member and omits both fields for a member with none.
func TestMembersListCarriesPhoneAndEmailWhenStored(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, joinFixtureMembers)
	store := joinFixtureStore()
	store.contacts = map[string]MemberContact{
		"staff-sub": {Phone: "+989121234567", Email: "ali@example.com"},
		"admin-sub": {Email: "reza@example.com"},
	}
	fixture := memberApp(t, server.URL, store)

	status, raw := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200", status, raw)
	}
	page := decodeMemberPage(t, raw)
	byID := make(map[string]Member, len(page.Items))
	for _, member := range page.Items {
		byID[member.Subject] = member
	}
	both := byID["staff-sub"]
	if both.Phone == nil || *both.Phone != "+989121234567" || both.Email == nil || *both.Email != "ali@example.com" {
		t.Fatalf("staff-sub contact = phone %v email %v, want both stored values", both.Phone, both.Email)
	}
	emailOnly := byID["admin-sub"]
	if emailOnly.Phone != nil || emailOnly.Email == nil || *emailOnly.Email != "reza@example.com" {
		t.Fatalf("admin-sub contact = phone %v email %v, want email only", emailOnly.Phone, emailOnly.Email)
	}
	if strings.Contains(string(raw), `"subject":"no-role-sub","display_name":"","phone"`) {
		t.Fatalf("member without a contact encodes a phone: %s", raw)
	}
	if !strings.Contains(string(raw), `"phone":"+989121234567","email":"ali@example.com"`) || strings.Contains(string(raw), `"phone":null`) {
		t.Fatalf("stored contact not encoded as plain strings and absent when unset: %s", raw)
	}
}

func decodeMemberPage(t *testing.T, raw []byte) pagination.Result[Member] {
	t.Helper()
	var page pagination.Result[Member]
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatalf("decode page %s: %v", raw, err)
	}
	return page
}

func TestMembersListJoinsGatewayWithFalakNamesAndRoles(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, joinFixtureMembers)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	status, raw := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200", status, raw)
	}
	page := decodeMemberPage(t, raw)
	if page.Total != 4 || len(page.Items) != 4 || page.Page != 1 || page.PageSize != pagination.DefaultPageSize {
		t.Fatalf("page = %+v, want 4 members on page 1 of size 50", page)
	}
	want := []struct{ subject, name, tier string }{
		{"owner-sub", "Sara", "owner"},
		{"admin-sub", "Reza", "admin"},
		{"staff-sub", "Ali", "member"},
		{"no-role-sub", "", "member"},
	}
	for i, expected := range want {
		member := page.Items[i]
		if member.Subject != expected.subject || member.DisplayName != expected.name || member.Tier != expected.tier {
			t.Fatalf("item %d = %+v, want %+v", i, member, expected)
		}
	}
	if got := page.Items[2].Roles; len(got) != 1 || got[0].Key != "staff" || got[0].Name != "Staff" || got[0].Scope == nil || got[0].Scope.Type != "location" || got[0].Scope.ID != "loc-1" {
		t.Fatalf("staff roles = %+v, want one scoped Staff grant", got)
	}
	if page.Items[1].Roles[0].Scope != nil {
		t.Fatalf("organization-wide grant has scope %+v, want none", page.Items[1].Roles[0].Scope)
	}
	if page.Items[1].JoinedAt != "2026-10-03T00:00:00Z" || page.Items[0].Status != "active" {
		t.Fatalf("joined_at or status not carried from the gateway: %+v", page.Items[0])
	}
	// The member with no Falak role and no name still appears, with empty
	// display_name and an empty roles array rather than null.
	if !strings.Contains(string(raw), `"subject":"no-role-sub","display_name":"","tier":"member"`) || !strings.Contains(string(raw), `"roles":[]`) {
		t.Fatalf("no-role member not encoded with empty name and roles: %s", raw)
	}
	recorded := gateway.last(t)
	if recorded.Authorization != "Bearer "+fixture.token || recorded.ForwardedFor == "" {
		t.Fatalf("gateway request = %+v, want the caller bearer token and a client IP", recorded)
	}
}

func TestMembersSearchMatchesNameAndSubjectLiterally(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, joinFixtureMembers)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	tests := []struct {
		query string
		total int
		first string
	}{
		{"ali", 1, "staff-sub"},
		{"no-role", 1, "no-role-sub"},
		{"%", 0, ""},
		{"_", 0, ""},
		{"  REZA ", 1, "admin-sub"},
	}
	for _, tt := range tests {
		status, raw := fixture.do(t, http.MethodGet, "/api/v1/members?q="+escapeQuery(tt.query), "", nil)
		if status != http.StatusOK {
			t.Fatalf("q=%q status = %d body %s", tt.query, status, raw)
		}
		page := decodeMemberPage(t, raw)
		if page.Total != tt.total {
			t.Fatalf("q=%q total = %d, want %d", tt.query, page.Total, tt.total)
		}
		if tt.total > 0 && page.Items[0].Subject != tt.first {
			t.Fatalf("q=%q first = %q, want %q", tt.query, page.Items[0].Subject, tt.first)
		}
	}
}

func escapeQuery(value string) string {
	return strings.NewReplacer("%", "%25", " ", "+", "_", "%5F").Replace(value)
}

func TestMembersSortsTierThenNameWithUnnamedLast(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, `{"members":[
		{"user_id":"b-unnamed","status":"active","role":"member"},
		{"user_id":"z-member","status":"active","role":"member"},
		{"user_id":"a-member","status":"active","role":"member"},
		{"user_id":"c-admin","status":"active","role":"admin"},
		{"user_id":"d-owner","status":"active","role":"owner"}
	]}`)
	store := fakeMemberStore{
		callerRoles: []authorization.Role{RoleOwner},
		names:       map[string]string{"z-member": "Zahra", "a-member": "arash", "c-admin": "Cyrus", "d-owner": "Dara"},
	}
	fixture := memberApp(t, server.URL, store)

	status, raw := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d body %s", status, raw)
	}
	var got []string
	for _, member := range decodeMemberPage(t, raw).Items {
		got = append(got, member.Subject)
	}
	want := []string{"d-owner", "c-admin", "a-member", "z-member", "b-unnamed"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestMembersPagingBounds(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, joinFixtureMembers)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	status, raw := fixture.do(t, http.MethodGet, "/api/v1/members?page=2&page_size=3", "", nil)
	if status != http.StatusOK {
		t.Fatalf("page 2 status = %d", status)
	}
	page := decodeMemberPage(t, raw)
	if page.Total != 4 || len(page.Items) != 1 || page.Items[0].Subject != "no-role-sub" {
		t.Fatalf("page 2 = %+v, want the last member", page)
	}
	status, raw = fixture.do(t, http.MethodGet, "/api/v1/members?page=9&page_size=3", "", nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"items":[]`) {
		t.Fatalf("past-the-end page = %d %s, want an empty items array", status, raw)
	}
	for _, query := range []string{"page_size=101", "page_size=0", "page=0", "page=abc", "page_size=-1"} {
		status, raw := fixture.do(t, http.MethodGet, "/api/v1/members?"+query, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("%s status = %d body %s, want 400", query, status, raw)
		}
	}
	long := strings.Repeat("a", 201)
	if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members?q="+long, "", nil); status != http.StatusBadRequest {
		t.Fatalf("201-character q status = %d, want 400", status)
	}
}

func TestMembersStoreFailureIs500(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, joinFixtureMembers)
	store := joinFixtureStore()
	store.failNames = true
	fixture := memberApp(t, server.URL, store)

	if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil); status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
}

func TestMembersGatewayErrorsKeepTheirStatusAndMessage(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("PUT "+memberOrgPath+"/members/owner-sub/role", http.StatusForbidden, `{"error":"only an owner can grant the owner tier"}`)
	gateway.reply("DELETE "+memberOrgPath+"/members/owner-sub", http.StatusConflict, `{"error":"last_owner"}`)
	gateway.reply("POST "+memberOrgPath+"/members/owner-sub/suspend", http.StatusUnauthorized, `{}`)
	gateway.reply("DELETE "+memberOrgPath+"/members/broken-sub", http.StatusBadGateway, `{"error":"db down"}`)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	tests := []struct {
		method, path, body string
		status             int
		message            string
	}{
		{http.MethodPut, "/api/v1/members/owner-sub/tier", `{"tier":"owner"}`, http.StatusForbidden, "only an owner can grant the owner tier"},
		{http.MethodDelete, "/api/v1/members/owner-sub", "", http.StatusConflict, "last_owner"},
		{http.MethodPost, "/api/v1/members/owner-sub/suspend", "", http.StatusUnauthorized, "authentication failed"},
		{http.MethodDelete, "/api/v1/members/broken-sub", "", http.StatusBadGateway, "Orbit Auth is unavailable"},
	}
	for _, tt := range tests {
		status, raw := fixture.do(t, tt.method, tt.path, tt.body, nil)
		if status != tt.status || !strings.Contains(string(raw), tt.message) {
			t.Fatalf("%s %s = %d %s, want %d containing %q", tt.method, tt.path, status, raw, tt.status, tt.message)
		}
		if strings.Contains(string(raw), "db down") {
			t.Fatalf("gateway 5xx detail leaked: %s", raw)
		}
	}
}

func TestMemberAdministrationProxiesGatewayShapes(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("PUT "+memberOrgPath+"/members/staff-sub/role", http.StatusOK,
		`{"membership":{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"staff-sub","status":"active","role":"admin"}}`)
	gateway.reply("POST "+memberOrgPath+"/members/staff-sub/suspend", http.StatusOK, `{"status":"suspended"}`)
	gateway.reply("DELETE "+memberOrgPath+"/members/staff-sub", http.StatusOK, `{"status":"removed"}`)
	gateway.reply("DELETE "+memberOrgPath+"/invites/inv-1", http.StatusOK, `{"status":"revoked"}`)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	status, raw := fixture.do(t, http.MethodPut, "/api/v1/members/staff-sub/tier", `{"tier":"admin"}`, nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"subject":"staff-sub"`) || !strings.Contains(string(raw), `"tier":"admin"`) {
		t.Fatalf("tier = %d %s", status, raw)
	}
	if recorded := gateway.last(t); recorded.Body != `{"role":"admin"}` {
		t.Fatalf("tier body sent to gateway = %s, want {\"role\":\"admin\"}", recorded.Body)
	}
	if status, raw := fixture.do(t, http.MethodPut, "/api/v1/members/staff-sub/tier", `{"tier":"staff"}`, nil); status != http.StatusBadRequest {
		t.Fatalf("invalid tier = %d %s, want 400", status, raw)
	}
	status, raw = fixture.do(t, http.MethodPost, "/api/v1/members/staff-sub/suspend", "", nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"status":"suspended"`) {
		t.Fatalf("suspend = %d %s", status, raw)
	}
	status, raw = fixture.do(t, http.MethodDelete, "/api/v1/members/staff-sub", "", nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"status":"removed"`) {
		t.Fatalf("remove = %d %s", status, raw)
	}
	status, raw = fixture.do(t, http.MethodDelete, "/api/v1/members/invites/inv-1", "", nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"status":"revoked"`) {
		t.Fatalf("revoke invite = %d %s", status, raw)
	}
}

func TestMemberInviteValidationRunsBeforeTheGateway(t *testing.T) {
	gateway, server := newMemberGateway(t)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	for _, body := range []string{
		`{"tier":"member"}`,
		`{"email":"a@example.test","phone":"+98912","tier":"member"}`,
		`{"email":"a@example.test","tier":"staff"}`,
		`{"email":"a@example.test"}`,
	} {
		if status, raw := fixture.do(t, http.MethodPost, "/api/v1/members/invites", body, nil); status != http.StatusBadRequest {
			t.Fatalf("body %s = %d %s, want 400", body, status, raw)
		}
	}
	if gateway.count() != 0 {
		t.Fatalf("gateway received %d requests for invalid invites, want 0", gateway.count())
	}
}

const inviteCreatedBody = `{"invite":{"id":"inv-1","org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","email":"new@example.test","role":"member","status":"pending","expires_at":"2026-11-20T00:00:00Z","created_at":"2026-11-08T00:00:00Z"},"token":"tok-secret-123"}`

func TestCreateInviteReturnsTokenAndInvitePath(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	fixture := memberApp(t, server.URL, newInviteRoleStore())

	status, raw := fixture.do(t, http.MethodPost, "/api/v1/members/invites", `{"email":"new@example.test","tier":"member","role":"staff"}`, nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d body %s, want 201", status, raw)
	}
	var response map[string]any
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	if response["token"] != "tok-secret-123" || response["invite_path"] != "/invite#tok-secret-123" {
		t.Fatalf("token = %v invite_path = %v, want the token and /invite#<token>", response["token"], response["invite_path"])
	}
	if _, ok := response["invite_url"]; ok {
		t.Fatalf("invite_url returned: %s", raw)
	}
	if strings.Contains(string(raw), `"invite":{"id":"inv-1","org_id"`) && strings.Contains(string(raw), "tok-secret-123\"}") {
		t.Fatalf("token also inside the invite object: %s", raw)
	}
	if invite, _ := response["invite"].(map[string]any); invite["token"] != nil {
		t.Fatalf("invite object carries the token: %s", raw)
	}
	recorded := gateway.last(t)
	var sent map[string]string
	if err := json.Unmarshal([]byte(recorded.Body), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["email"] != "new@example.test" || sent["role"] != "member" || sent["phone"] != "" {
		t.Fatalf("gateway invite body = %v", sent)
	}
}

func TestCreateInviteEscapesTheTokenInTheFragment(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, `{"invite":{"id":"inv-3","email":"e@example.test","role":"member","status":"pending"},"token":"a/b#c?d"}`)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	fixture := memberApp(t, server.URL, newInviteRoleStore())

	status, raw := fixture.do(t, http.MethodPost, "/api/v1/members/invites", `{"email":"e@example.test","tier":"member","role":"staff"}`, nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d body %s, want 201", status, raw)
	}
	var response map[string]any
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	// The fragment starts at the only "#": every reserved character of the token
	// is escaped, so none of them can split the path or end the fragment early.
	if response["invite_path"] != "/invite#a%2Fb%23c%3Fd" {
		t.Fatalf("invite_path = %v, want /invite#a%%2Fb%%23c%%3Fd", response["invite_path"])
	}
}

func TestCreateInviteWithoutGatewayTokenOmitsPath(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, `{"invite":{"id":"inv-2","email":"x@example.test","role":"member","status":"pending"}}`)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	fixture := memberApp(t, server.URL, newInviteRoleStore())

	status, raw := fixture.do(t, http.MethodPost, "/api/v1/members/invites", `{"email":"x@example.test","tier":"member","role":"staff"}`, nil)
	if status != http.StatusCreated || strings.Contains(string(raw), "invite_path") || strings.Contains(string(raw), `"token"`) {
		t.Fatalf("status = %d body %s, want 201 with no token or invite_path", status, raw)
	}
}

func TestInviteTokenIsNeverLogged(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	fixture := memberApp(t, server.URL, newInviteRoleStore())

	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	status, _ := fixture.do(t, http.MethodPost, "/api/v1/members/invites", `{"email":"new@example.test","tier":"member","role":"staff"}`, nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d", status)
	}
	if strings.Contains(logs.String(), "tok-secret-123") {
		t.Fatalf("invitation token reached the logs: %s", logs.String())
	}
}

func TestMembersListRequiresPermissionAndRejectsUnassignedOrStaff(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, `{"members":[]}`)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)

	t.Run("no role gets 403", func(t *testing.T) {
		fixture := memberApp(t, server.URL, fakeMemberStore{})
		if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil); status != http.StatusForbidden {
			t.Fatalf("GET /members without role = %d, want 403", status)
		}
		if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members/invites", "", nil); status != http.StatusForbidden {
			t.Fatalf("GET /members/invites without role = %d, want 403", status)
		}
	})

	for _, role := range []authorization.Role{RoleStaff, RoleCashier} {
		t.Run(string(role)+" gets 403", func(t *testing.T) {
			store := fakeMemberStore{callerRoles: []authorization.Role{role}}
			fixture := memberApp(t, server.URL, store)
			if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members", "", nil); status != http.StatusForbidden {
				t.Fatalf("GET /members as %s = %d, want 403", role, status)
			}
			if status, _ := fixture.do(t, http.MethodGet, "/api/v1/members/invites", "", nil); status != http.StatusForbidden {
				t.Fatalf("GET /members/invites as %s = %d, want 403", role, status)
			}
			if status, _ := fixture.do(t, http.MethodDelete, "/api/v1/members/invites/inv-1", "", nil); status != http.StatusForbidden {
				t.Fatalf("DELETE /members/invites/inv-1 as %s = %d, want 403", role, status)
			}
		})
	}
}

func TestMemberRefusalsCarryCodes(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("PUT "+memberOrgPath+"/members/owner-sub/role", http.StatusForbidden, `{"error":"only an owner can grant the owner tier","code":"owner_required"}`)
	gateway.reply("DELETE "+memberOrgPath+"/members/owner-sub", http.StatusConflict, `{"error":"last_owner"}`)
	fixture := memberApp(t, server.URL, joinFixtureStore())

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"tier outside the set", http.MethodPut, "/api/v1/members/staff-sub/tier", `{"tier":"staff"}`, http.StatusBadRequest, "invalid_tier"},
		{"invite without a contact", http.MethodPost, "/api/v1/members/invites", `{"tier":"member"}`, http.StatusBadRequest, "invalid_contact"},
		{"invite with an unknown tier", http.MethodPost, "/api/v1/members/invites", `{"email":"a@example.test","tier":"staff"}`, http.StatusBadRequest, "invalid_tier"},
		{"gateway code outside the catalog", http.MethodPut, "/api/v1/members/owner-sub/tier", `{"tier":"owner"}`, http.StatusForbidden, "not_owner"},
		{"gateway last-owner conflict without a code", http.MethodDelete, "/api/v1/members/owner-sub", "", http.StatusConflict, "last_owner"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, raw := fixture.do(t, tt.method, tt.path, tt.body, nil)
			if status != tt.status || !strings.Contains(string(raw), `"error":"`+tt.code+`"`) {
				t.Fatalf("%s %s = %d %s, want %d with code %q", tt.method, tt.path, status, raw, tt.status, tt.code)
			}
		})
	}
}

func TestGatewayFailureMapsToCatalog(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		code    apierr.Code
		message string
	}{
		{"known upstream last_owner", http.StatusConflict, `{"error":"last_owner","code":"last_owner"}`, apierr.LastOwner, "last_owner"},
		{"known upstream invalid_tier", http.StatusBadRequest, `{"error":"tier is wrong","code":"invalid_tier"}`, apierr.InvalidTier, "tier is wrong"},
		{"known upstream invalid_contact", http.StatusBadRequest, `{"error":"contact is wrong","code":"invalid_contact"}`, apierr.InvalidContact, "contact is wrong"},
		{"expired invitation at 410", http.StatusGone, `{"error":"invitation is gone"}`, apierr.InviteExpired, "invitation is gone"},
		{"expired wording at 400", http.StatusBadRequest, `{"error":"invite has expired"}`, apierr.InviteExpired, "invite has expired"},
		{"owner refusal at 403", http.StatusForbidden, `{"error":"only an owner can do this"}`, apierr.NotOwner, "only an owner can do this"},
		{"unknown upstream code keeps status code", http.StatusForbidden, `{"error":"insufficient access","code":"policy_refused"}`, apierr.Forbidden, "insufficient access"},
		{"unknown upstream code at 409", http.StatusConflict, `{"error":"already there","code":"member_exists"}`, apierr.Conflict, "already there"},
		{"no body at 404", http.StatusNotFound, ``, apierr.NotFound, "member not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := gatewayFailure(tt.status, []byte(tt.body))
			var failure *apierr.Failure
			if !errors.As(err, &failure) {
				t.Fatalf("gatewayFailure returned %T, want *apierr.Failure", err)
			}
			if failure.Status != tt.status || failure.Code != tt.code || failure.Message != tt.message {
				t.Fatalf("failure = %+v, want status %d code %q message %q", failure, tt.status, tt.code, tt.message)
			}
		})
	}
}
