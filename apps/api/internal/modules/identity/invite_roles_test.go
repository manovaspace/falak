package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// inviteRoleStore is the fake AccessStore for the invitation role paths. The
// caller is an admin. Methods the tests do not reach panic through the nil
// embedded interface.
type inviteRoleStore struct {
	AccessStore

	mu          sync.Mutex
	callerRoles []authorization.Role
	definitions []RoleDefinition
	roles       map[string]string
	putErr      error
	grantErr    error
	grants      []inviteGrant
	deleted     []string
	activated   []string
	contacts    []inviteContact
	seats       seatState
}

// inviteContact is one RecordInviteContacts call.
type inviteContact struct {
	org     uuid.UUID
	subject string
	phone   string
	email   string
}

type inviteGrant struct {
	org         uuid.UUID
	subject     string
	displayName string
	roles       []string
}

// newInviteRoleStore returns a store whose caller holds the admin role and whose
// catalog is the system roles, so the delegation check runs as in production.
func newInviteRoleStore() *inviteRoleStore {
	return &inviteRoleStore{
		callerRoles: []authorization.Role{RoleAdmin},
		definitions: systemRoleDefinitions(),
		roles:       make(map[string]string),
	}
}

func systemRoleDefinitions() []RoleDefinition {
	var definitions []RoleDefinition
	for _, role := range SystemRoles() {
		definitions = append(definitions, RoleDefinition{
			Key: role.Key, Name: systemRoleName(role.Key), System: true, Permissions: role.Permissions,
		})
	}
	return definitions
}

func (s *inviteRoleStore) Roles(context.Context, string) ([]authorization.Role, error) {
	return s.callerRoles, nil
}

func (s *inviteRoleStore) ListRoleDefinitions(context.Context) ([]RoleDefinition, error) {
	return s.definitions, nil
}

// ListRoleAssignmentEntries is the caller's grants: the admin role, organization-wide.
func (s *inviteRoleStore) ListRoleAssignmentEntries(_ context.Context, subject string) ([]AssignmentEntry, error) {
	var entries []AssignmentEntry
	for _, role := range s.callerRoles {
		entries = append(entries, AssignmentEntry{Subject: subject, Role: string(role)})
	}
	return entries, nil
}

func (s *inviteRoleStore) PutInviteRole(_ context.Context, inviteID, roleKey, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.putErr != nil {
		return s.putErr
	}
	s.roles[inviteID] = roleKey
	return nil
}

func (s *inviteRoleStore) InviteRoles(_ context.Context, inviteIDs []string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]string)
	for _, id := range inviteIDs {
		if role, ok := s.roles[id]; ok {
			out[id] = role
		}
	}
	return out, nil
}

func (s *inviteRoleStore) DeleteInviteRole(_ context.Context, inviteID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.roles, inviteID)
	s.deleted = append(s.deleted, inviteID)
	return nil
}

func (s *inviteRoleStore) PutInviteParty(context.Context, string, uuid.UUID, string) error {
	return nil
}

func (s *inviteRoleStore) InviteParties(context.Context, []string) (map[string]uuid.UUID, error) {
	return map[string]uuid.UUID{}, nil
}

func (s *inviteRoleStore) DeleteInviteParty(context.Context, string) error {
	return nil
}

// ActivateAcceptedMembership records the lift the accept path asks for; the
// membership state itself is covered by the Postgres integration tests.
func (s *inviteRoleStore) ActivateAcceptedMembership(_ context.Context, subject string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activated = append(s.activated, subject)
	return nil
}

// RecordInviteContacts records the contact the accept path stores on the subject.
func (s *inviteRoleStore) RecordInviteContacts(ctx context.Context, subject, phone, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.contacts = append(s.contacts, inviteContact{org: tenancy.MustOrg(ctx), subject: subject, phone: phone, email: email})
	return nil
}

func (s *inviteRoleStore) contactsSnapshot() []inviteContact {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]inviteContact(nil), s.contacts...)
}

func (s *inviteRoleStore) GrantInviteRoles(ctx context.Context, subject, displayName string, roleKeys ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.grantErr != nil {
		return s.grantErr
	}
	s.grants = append(s.grants, inviteGrant{
		org: tenancy.MustOrg(ctx), subject: subject, displayName: displayName, roles: roleKeys,
	})
	return nil
}

func (s *inviteRoleStore) grantsSnapshot() []inviteGrant {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]inviteGrant(nil), s.grants...)
}

// inviteProvisioner records the organizations the accept path provisions.
type inviteProvisioner struct {
	mu    sync.Mutex
	err   error
	calls []uuid.UUID
}

func (p *inviteProvisioner) ProvisionOrg(_ context.Context, orgID uuid.UUID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	p.calls = append(p.calls, orgID)
	return nil
}

func (p *inviteProvisioner) snapshot() []uuid.UUID {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]uuid.UUID(nil), p.calls...)
}

// syncBuffer collects log lines written from handler goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func debugLogger(buf *syncBuffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

const (
	inviteRoleOrgID      = "461c9ad2-afef-4f6c-810c-0a828a51c23f"
	inviteRoleOtherOrgID = "7b1f2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"
)

// createInviteRoleCase posts one member invitation with a role and returns the
// status and body.
func createInviteRoleCase(t *testing.T, store AccessStore, server string, body string) (int, []byte) {
	t.Helper()
	fixture := memberApp(t, server, store)
	return fixture.do(t, http.MethodPost, "/api/v1/members/invites", body, nil)
}

func TestCreateInviteWithMemberRoleStoresTheRole(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	store := newInviteRoleStore()

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d body %s, want 201", status, raw)
	}
	if store.roles["inv-1"] != "staff" {
		t.Fatalf("stored roles = %v, want inv-1 -> staff", store.roles)
	}
	var response struct {
		Invite MemberInvite `json:"invite"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}
	if response.Invite.Role != "staff" {
		t.Fatalf("invite.role = %q, want staff", response.Invite.Role)
	}
	// The gateway tier stays member; the Falak role never reaches Orbit Auth.
	var sent map[string]string
	if err := json.Unmarshal([]byte(gateway.last(t).Body), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["role"] != "member" || sent["accept_url"] != "" {
		t.Fatalf("gateway body = %v, want tier member and no accept_url", sent)
	}
}

func TestCreateInviteRoleRequiresTheMemberTier(t *testing.T) {
	for _, tier := range []string{"owner", "admin"} {
		gateway, server := newMemberGateway(t)
		store := newInviteRoleStore()
		status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"`+tier+`","role":"staff"}`)
		if status != http.StatusBadRequest || !strings.Contains(string(raw), "invalid_tier") {
			t.Fatalf("tier %s with a role = %d %s, want 400 invalid_tier", tier, status, raw)
		}
		if gateway.count() != 0 {
			t.Fatalf("tier %s reached the gateway %d times, want 0", tier, gateway.count())
		}
	}
}

func TestCreateInviteRefusesOwnerAdminAndDeveloperRoles(t *testing.T) {
	for _, role := range []string{"owner", "admin", "developer"} {
		gateway, server := newMemberGateway(t)
		store := newInviteRoleStore()
		status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"`+role+`"}`)
		if status != http.StatusBadRequest || !strings.Contains(string(raw), "invalid_role") {
			t.Fatalf("role %s = %d %s, want 400 invalid_role", role, status, raw)
		}
		if gateway.count() != 0 {
			t.Fatalf("role %s reached the gateway", role)
		}
	}
}

func TestCreateInviteRoleMustExistInTheOrganization(t *testing.T) {
	gateway, server := newMemberGateway(t)
	store := newInviteRoleStore()
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"nope"}`)
	if status != http.StatusNotFound || !strings.Contains(string(raw), "role_not_found") {
		t.Fatalf("unknown role = %d %s, want 404 role_not_found", status, raw)
	}
	if gateway.count() != 0 {
		t.Fatal("an unknown role reached the gateway")
	}
}

func TestCreateInviteRoleNeedsTheAssignmentPermission(t *testing.T) {
	gateway, server := newMemberGateway(t)
	store := newInviteRoleStore()
	// Staff holds no iam.assignments.manage.
	store.callerRoles = []authorization.Role{RoleStaff}
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusForbidden {
		t.Fatalf("staff caller = %d %s, want 403", status, raw)
	}
	if gateway.count() != 0 {
		t.Fatal("a refused role reached the gateway")
	}
}

func TestCreateInviteRoleIsRefusedWhenTheCallerCannotGrantIt(t *testing.T) {
	gateway, server := newMemberGateway(t)
	store := newInviteRoleStore()
	// A custom role holding a permission an admin does not hold: the same
	// delegation check as a role assignment refuses it.
	store.definitions = append(store.definitions, RoleDefinition{
		Key: "auditor", Name: "Auditor", Permissions: []authorization.Permission{PermSystemManage},
	})
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"auditor"}`)
	if status != http.StatusForbidden || !strings.Contains(string(raw), "role_escalation") {
		t.Fatalf("escalating role = %d %s, want 403 role_escalation", status, raw)
	}
	if gateway.count() != 0 {
		t.Fatal("an escalating role reached the gateway")
	}
}

func TestCreateInviteStoreFailureRevokesTheInvitation(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	gateway.reply("DELETE "+memberOrgPath+"/invites/inv-1", http.StatusOK, `{"status":"revoked"}`)
	store := newInviteRoleStore()
	store.putErr = errors.New("connection reset")

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d %s, want 500", status, raw)
	}
	if strings.Contains(string(raw), "tok-secret-123") {
		t.Fatalf("the token reached the client after a failed store: %s", raw)
	}
	last := gateway.last(t)
	if last.Method != http.MethodDelete || last.Path != memberOrgPath+"/invites/inv-1" {
		t.Fatalf("last gateway request = %s %s, want the revoke of inv-1", last.Method, last.Path)
	}
}

func TestCreateInviteSendsTheAcceptURLFromTheTemplate(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	fixture := memberAppWith(t, server.URL, newInviteRoleStore(), "https://{slug}.falak.demo.manova.space")

	if status, raw := fixture.do(t, http.MethodPost, "/api/v1/members/invites", `{"email":"new@example.test","tier":"member","role":"staff"}`, nil); status != http.StatusCreated {
		t.Fatalf("status = %d %s, want 201", status, raw)
	}
	var sent map[string]string
	if err := json.Unmarshal([]byte(gateway.last(t).Body), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["accept_url"] != "https://{slug}.falak.demo.manova.space/invite" {
		t.Fatalf("accept_url = %q, want the template with /invite", sent["accept_url"])
	}
}

func TestRevokeInviteDeletesTheStoredRole(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("DELETE "+memberOrgPath+"/invites/inv-1", http.StatusOK, `{"status":"revoked"}`)
	store := newInviteRoleStore()
	store.roles["inv-1"] = "staff"
	fixture := memberApp(t, server.URL, store)

	if status, raw := fixture.do(t, http.MethodDelete, "/api/v1/members/invites/inv-1", "", nil); status != http.StatusOK {
		t.Fatalf("status = %d %s, want 200", status, raw)
	}
	if _, ok := store.roles["inv-1"]; ok {
		t.Fatal("the stored role survived the revoke")
	}
}

func TestListInvitesCarriesTheStoredRoles(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[
		{"id":"inv-1","email":"a@example.test","role":"member","status":"pending"},
		{"id":"inv-2","email":"b@example.test","role":"member","status":"pending"}]}`)
	store := newInviteRoleStore()
	store.roles["inv-1"] = "staff"
	fixture := memberApp(t, server.URL, store)

	status, raw := fixture.do(t, http.MethodGet, "/api/v1/members/invites", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d %s", status, raw)
	}
	var listing struct {
		Invites []MemberInvite `json:"invites"`
	}
	if err := json.Unmarshal(raw, &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Invites) != 2 || listing.Invites[0].Role != "staff" || listing.Invites[1].Role != "" {
		t.Fatalf("invites = %+v, want the role on inv-1 only", listing.Invites)
	}
}

// acceptCase is one accepted invitation the grant tests post.
type acceptCase struct {
	name      string
	reply     string
	subject   string
	stored    map[string]string
	wantRoles []string
}

func TestSignedAcceptGrantsTheRoleOfTheTier(t *testing.T) {
	cases := []acceptCase{
		{name: "owner", reply: `{"invite":{"id":"inv-o","org_id":"` + inviteRoleOrgID + `","role":"owner","status":"accepted"}}`, subject: "owner-sub", wantRoles: []string{"owner"}},
		{name: "admin", reply: `{"invite":{"id":"inv-a","org_id":"` + inviteRoleOrgID + `","role":"admin","status":"accepted"}}`, subject: "admin-sub", wantRoles: []string{"admin"}},
		{name: "member with a stored role", reply: `{"invite":{"id":"inv-m","org_id":"` + inviteRoleOrgID + `","role":"member","status":"accepted"}}`, subject: "member-sub", stored: map[string]string{"inv-m": "staff"}, wantRoles: []string{"staff"}},
		{name: "member without a stored role", reply: `{"invite":{"id":"inv-n","org_id":"` + inviteRoleOrgID + `","role":"member","status":"accepted"}}`, subject: "plain-sub", wantRoles: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway, server := newMemberGateway(t)
			gateway.reply("POST "+inviteAcceptPath, http.StatusOK, tc.reply)
			store := newInviteRoleStore()
			for id, role := range tc.stored {
				store.roles[id] = role
			}
			provisioner := &inviteProvisioner{}
			app, key := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
				h.Store = store
				h.Provisioner = provisioner
			})
			status, _, raw := inviteCall(t, app, inviteSignedPathTest, `{"token":"tok-signed"}`, inviteSignedToken(t, key, tc.subject), nil)
			if status != http.StatusOK || raw != tc.reply {
				t.Fatalf("status = %d body %s, want the gateway answer relayed", status, raw)
			}
			grants := store.grantsSnapshot()
			if len(tc.wantRoles) == 0 {
				if len(grants) != 0 {
					t.Fatalf("grants = %+v, want none", grants)
				}
				return
			}
			if len(grants) != 1 || grants[0].subject != tc.subject || strings.Join(grants[0].roles, ",") != strings.Join(tc.wantRoles, ",") {
				t.Fatalf("grants = %+v, want %v for %s", grants, tc.wantRoles, tc.subject)
			}
			if grants[0].org.String() != inviteRoleOrgID || grants[0].displayName != "" {
				t.Fatalf("grant org/name = %s %q, want the gateway organization and no name", grants[0].org, grants[0].displayName)
			}
			if _, stillStored := store.roles["inv-m"]; tc.name == "member with a stored role" && stillStored {
				t.Fatal("the stored invitation role was not deleted after the grant")
			}
		})
	}
}

// TestSignedAcceptRecordsTheInvitationContact stores the phone or email the gateway
// answer names for the invitation on the accepted subject, and writes nothing when
// the answer names neither.
func TestSignedAcceptRecordsTheInvitationContact(t *testing.T) {
	cases := []struct {
		name     string
		reply    string
		wantRows []inviteContact
	}{
		{
			name:     "phone and email",
			reply:    `{"invite":{"id":"inv-c","org_id":"` + inviteRoleOrgID + `","role":"member","status":"accepted","phone":"+989121234567","email":"sara@example.com"}}`,
			wantRows: []inviteContact{{subject: "contact-sub", phone: "+989121234567", email: "sara@example.com"}},
		},
		{
			name:     "email only",
			reply:    `{"invite":{"id":"inv-e","org_id":"` + inviteRoleOrgID + `","role":"admin","status":"accepted","email":"reza@example.com"}}`,
			wantRows: []inviteContact{{subject: "contact-sub", email: "reza@example.com"}},
		},
		{
			name:     "no contact in the answer",
			reply:    `{"invite":{"id":"inv-n","org_id":"` + inviteRoleOrgID + `","role":"admin","status":"accepted"}}`,
			wantRows: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway, server := newMemberGateway(t)
			gateway.reply("POST "+inviteAcceptPath, http.StatusOK, tc.reply)
			store := newInviteRoleStore()
			app, key := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
				h.Store = store
				h.Provisioner = &inviteProvisioner{}
			})
			status, _, _ := inviteCall(t, app, inviteSignedPathTest, `{"token":"tok-contact"}`, inviteSignedToken(t, key, "contact-sub"), nil)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200", status)
			}
			rows := store.contactsSnapshot()
			if len(rows) != len(tc.wantRows) {
				t.Fatalf("contacts = %+v, want %+v", rows, tc.wantRows)
			}
			for i, want := range tc.wantRows {
				if rows[i].subject != want.subject || rows[i].phone != want.phone || rows[i].email != want.email || rows[i].org.String() != inviteRoleOrgID {
					t.Fatalf("contact %d = %+v, want %+v in the gateway organization", i, rows[i], want)
				}
			}
		})
	}
}

func TestSignupAcceptGrantsWithTheRequestDisplayName(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated,
		`{"user_id":"new-user","org_id":"`+inviteRoleOrgID+`","invite_id":"inv-s","role":"owner","identifier":"+989121234567"}`)
	store := newInviteRoleStore()
	provisioner := &inviteProvisioner{}
	app, _ := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = provisioner
	})
	status, _, _ := inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-s","password":"long-enough-1","display_name":"Sara"}`, "", nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201", status)
	}
	grants := store.grantsSnapshot()
	if len(grants) != 1 || grants[0].subject != "new-user" || grants[0].displayName != "Sara" || grants[0].roles[0] != "owner" {
		t.Fatalf("grants = %+v, want owner for new-user named Sara", grants)
	}
	if calls := provisioner.snapshot(); len(calls) != 1 || calls[0].String() != inviteRoleOrgID {
		t.Fatalf("provisioned = %v, want the gateway organization", calls)
	}
}

func TestGrantFailureStillRelaysTheGatewayAnswer(t *testing.T) {
	gateway, server := newMemberGateway(t)
	reply := `{"user_id":"new-user","org_id":"` + inviteRoleOrgID + `","invite_id":"inv-s","role":"admin","identifier":"+989121234567"}`
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated, reply)
	store := newInviteRoleStore()
	store.grantErr = errors.New("grant refused")
	logs := &syncBuffer{}
	app, _ := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = &inviteProvisioner{}
		h.Logger = debugLogger(logs)
	})
	status, _, raw := inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-grant-secret","password":"long-enough-1","display_name":"Ali"}`, "", nil)
	if status != http.StatusCreated || raw != reply {
		t.Fatalf("status = %d body %s, want 201 with the gateway body unchanged", status, raw)
	}
	if !strings.Contains(logs.String(), "invite_role_grant") || !strings.Contains(logs.String(), "grant refused") {
		t.Fatalf("logs = %s, want the grant failure", logs.String())
	}
	if strings.Contains(logs.String(), "tok-grant-secret") || strings.Contains(logs.String(), "long-enough-1") {
		t.Fatalf("logs carry the token or the password: %s", logs.String())
	}
}

func TestOlderGatewayAnswerGrantsNothing(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated, `{"user_id":"old-user","org_id":"`+inviteRoleOrgID+`"}`)
	store := newInviteRoleStore()
	provisioner := &inviteProvisioner{}
	logs := &syncBuffer{}
	app, _ := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = provisioner
		h.Logger = debugLogger(logs)
	})
	status, _, _ := inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-old","password":"long-enough-1","display_name":"Old"}`, "", nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201", status)
	}
	if grants := store.grantsSnapshot(); len(grants) != 0 {
		t.Fatalf("grants = %+v, want none from an older gateway", grants)
	}
	if calls := provisioner.snapshot(); len(calls) != 0 {
		t.Fatalf("provisioned = %v, want none from an older gateway", calls)
	}
	if !strings.Contains(logs.String(), `"level":"DEBUG"`) {
		t.Fatalf("logs = %s, want a debug line for the missing role", logs.String())
	}
}

func TestAcceptNeverLogsTheTokenOrTheBody(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated,
		`{"user_id":"new-user","org_id":"`+inviteRoleOrgID+`","invite_id":"inv-s","role":"owner","identifier":"+989121234567"}`)
	store := newInviteRoleStore()
	store.grantErr = errors.New("grant refused")
	logs := &syncBuffer{}
	app, _ := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = &inviteProvisioner{err: errors.New("provisioning refused")}
		h.Logger = debugLogger(logs)
	})
	inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-never-logged","password":"pass-never-logged","display_name":"Sara"}`, "", nil)
	if logs.String() == "" {
		t.Fatal("no failure was logged")
	}
	for _, secret := range []string{"tok-never-logged", "pass-never-logged", "+989121234567"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("logs carry %q: %s", secret, logs.String())
		}
	}
}

func TestAcceptGrantsTheOrganizationOfTheGatewayAnswer(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated,
		`{"user_id":"new-user","org_id":"`+inviteRoleOtherOrgID+`","invite_id":"inv-s","role":"admin"}`)
	store := newInviteRoleStore()
	provisioner := &inviteProvisioner{}
	app, _ := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = provisioner
	})
	inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-x","password":"long-enough-1","display_name":"Ali","org_id":"`+inviteRoleOrgID+`"}`, "", nil)
	grants := store.grantsSnapshot()
	if len(grants) != 1 || grants[0].org.String() != inviteRoleOtherOrgID {
		t.Fatalf("grants = %+v, want the gateway organization, not the one in the body", grants)
	}
	if calls := provisioner.snapshot(); len(calls) != 1 || calls[0].String() != inviteRoleOtherOrgID {
		t.Fatalf("provisioned = %v, want the gateway organization", calls)
	}
}

// An Admin cannot invite someone into a custom role carrying a privileged
// permission, even though it holds the permission itself. The refusal happens
// before the gateway is called.
func TestCreateInviteRefusesAPrivilegedCustomRoleForAnAdmin(t *testing.T) {
	gateway, server := newMemberGateway(t)
	store := newInviteRoleStore()
	store.definitions = append(store.definitions, RoleDefinition{
		Key: "role-admin", Name: "Role admin", Permissions: []authorization.Permission{PermIAMRolesManage},
	})
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"role-admin"}`)
	if status != http.StatusForbidden || !strings.Contains(string(raw), "role_escalation") {
		t.Fatalf("privileged role = %d %s, want 403 role_escalation", status, raw)
	}
	if gateway.count() != 0 {
		t.Fatal("a privileged role reached the gateway")
	}
}

// A custom role whose only iam.* permission is read-only is an ordinary role
// for an Admin to invite into.
func TestCreateInviteAllowsAReadOnlyIAMRoleForAnAdmin(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	store := newInviteRoleStore()
	store.definitions = append(store.definitions, RoleDefinition{
		Key: "auditor", Name: "Auditor", Permissions: []authorization.Permission{PermIAMAuditRead},
	})
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"auditor"}`)
	if status != http.StatusCreated {
		t.Fatalf("read-only role = %d %s, want 201", status, raw)
	}
	if store.roles["inv-1"] != "auditor" {
		t.Fatalf("stored roles = %v, want inv-1 -> auditor", store.roles)
	}
}

// The Owner holds users.admins.manage and may invite into a privileged role.
func TestCreateInviteAllowsAPrivilegedCustomRoleForAnOwner(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	store := newInviteRoleStore()
	store.callerRoles = []authorization.Role{RoleOwner}
	store.definitions = append(store.definitions, RoleDefinition{
		Key: "role-admin", Name: "Role admin", Permissions: []authorization.Permission{PermIAMRolesManage},
	})
	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"role-admin","reason":"owner invite"}`)
	if status != http.StatusCreated {
		t.Fatalf("owner invite = %d %s, want 201", status, raw)
	}
}
