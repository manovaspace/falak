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
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// seatState is the seat side of the fake stores: the subjects that hold a role
// (the seats the plan counts), the plan limit, and the calls the tests check.
type seatState struct {
	mu      sync.Mutex
	limit   *int64
	holders map[string]bool
	// pending records the open-invitation count each AdmitSeat call received.
	pending []int64
	// orgs records the organization of each WithSeatLock section.
	orgs     []uuid.UUID
	sections int
}

func (s *seatState) usedLocked() int64 {
	var used int64
	for _, holds := range s.holders {
		if holds {
			used++
		}
	}
	return used
}

// WithSeatLock runs fn and counts the section. The fake has no lock to hold; the
// Postgres integration tests prove the exclusion.
func (s *inviteRoleStore) WithSeatLock(ctx context.Context, org uuid.UUID, fn func(context.Context) error) error {
	s.seats.mu.Lock()
	s.seats.sections++
	s.seats.orgs = append(s.seats.orgs, org)
	s.seats.mu.Unlock()
	return fn(ctx)
}

// AdmitSeat refuses one more seat when the roles and the pending open
// invitations fill the limit, as the plan check does.
func (s *inviteRoleStore) AdmitSeat(_ context.Context, _ uuid.UUID, pending int64) error {
	s.seats.mu.Lock()
	defer s.seats.mu.Unlock()
	s.seats.pending = append(s.seats.pending, pending)
	if s.seats.limit == nil {
		return nil
	}
	used := s.seats.usedLocked()
	if used+pending+1 > *s.seats.limit {
		return &planlimits.LimitError{Meter: planlimits.MeterSeats, Limit: *s.seats.limit, Used: used + pending}
	}
	return nil
}

func (s *inviteRoleStore) SubjectHoldsSeat(_ context.Context, _ uuid.UUID, subject string) (bool, error) {
	s.seats.mu.Lock()
	defer s.seats.mu.Unlock()
	return s.seats.holders[subject], nil
}

// The member-list fake takes no seats: its tests do not reach a seat check.
func (s fakeMemberStore) WithSeatLock(ctx context.Context, _ uuid.UUID, fn func(context.Context) error) error {
	return fn(ctx)
}

func (s fakeMemberStore) AdmitSeat(context.Context, uuid.UUID, int64) error { return nil }

func (s fakeMemberStore) SubjectHoldsSeat(context.Context, uuid.UUID, string) (bool, error) {
	return false, nil
}

const (
	seatPreviewOrg = `{"org_id":"` + inviteRoleOrgID + `","org_name":"Fryto","org_slug":"fryto","role":"member","expires_at":"2099-01-01T00:00:00Z"}`
	seatFarFuture  = "2099-01-01T00:00:00Z"
	seatPastDate   = "2020-01-01T00:00:00Z"
	seatAcceptedAd = `{"invite":{"id":"inv-seat","org_id":"` + inviteRoleOrgID + `","role":"admin","status":"accepted"}}`
)

func seatInvite(id, email, status, expires string) string {
	return `{"id":"` + id + `","email":"` + email + `","role":"member","status":"` + status + `","expires_at":"` + expires + `"}`
}

func seatInvitesBody(entries ...string) string {
	return `{"invites":[` + strings.Join(entries, ",") + `]}`
}

// gatewayPaths returns the path of every request the fake gateway received.
func gatewayPaths(g *fakeGateway) []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	paths := make([]string, 0, len(g.records))
	for _, record := range g.records {
		paths = append(paths, record.Method+" "+record.Path)
	}
	return paths
}

func countPath(paths []string, want string) int {
	count := 0
	for _, path := range paths {
		if path == want {
			count++
		}
	}
	return count
}

func limitOf(n int64) *int64 { return &n }

func TestCreateInviteRequiresAMemberRole(t *testing.T) {
	gateway, server := newMemberGateway(t)
	store := newInviteRoleStore()
	for _, body := range []string{
		`{"email":"new@example.test","tier":"member"}`,
		`{"phone":"+989121234567","tier":"member","role":"   "}`,
	} {
		status, raw := createInviteRoleCase(t, store, server.URL, body)
		if status != http.StatusBadRequest || ssoErrorCode(t, raw) != "role_required" {
			t.Fatalf("body %s = %d %s, want 400 role_required", body, status, raw)
		}
	}
	if gateway.count() != 0 {
		t.Fatalf("a member invite without a role reached the gateway %d times", gateway.count())
	}
}

func TestCreateInviteOwnerTierNeedsNoRole(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	store := newInviteRoleStore()

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"owner"}`)
	if status != http.StatusCreated {
		t.Fatalf("owner invite = %d %s, want 201", status, raw)
	}
}

func TestCreateInviteRefusedWhenRolesAndOpenInvitationsFillTheSeats(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK,
		seatInvitesBody(seatInvite("inv-open", "other@example.test", "pending", seatFarFuture)))
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	store := newInviteRoleStore()
	store.seats.limit = limitOf(2)
	store.seats.holders = map[string]bool{"holder-sub": true}

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusForbidden {
		t.Fatalf("status = %d %s, want 403", status, raw)
	}
	if want := `{"error":"plan_limit_reached","meter":"seats","limit":2,"used":2}`; string(raw) != want {
		t.Fatalf("body = %s, want %s", raw, want)
	}
	if got := countPath(gatewayPaths(gateway), "POST "+memberOrgPath+"/invites"); got != 0 {
		t.Fatalf("a refused invite reached the gateway create %d times", got)
	}
	if len(store.seats.pending) != 1 || store.seats.pending[0] != 1 {
		t.Fatalf("pending counts = %v, want [1]", store.seats.pending)
	}
}

func TestCreateInviteAdmittedWhenTheOpenInvitationIsExpired(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, seatInvitesBody(
		seatInvite("inv-old", "other@example.test", "pending", seatPastDate),
		seatInvite("inv-gone", "third@example.test", "expired", seatFarFuture)))
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	store := newInviteRoleStore()
	store.seats.limit = limitOf(2)
	store.seats.holders = map[string]bool{"holder-sub": true}

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d %s, want 201 with the expired invitation not counted", status, raw)
	}
	if len(store.seats.pending) != 1 || store.seats.pending[0] != 0 {
		t.Fatalf("pending counts = %v, want [0]", store.seats.pending)
	}
}

func TestCreateInviteReplacedInvitationIsNotCountedTwice(t *testing.T) {
	gateway, server := newMemberGateway(t)
	// The open invitation is to the same address in another case: the gateway
	// replaces it, so it takes no extra seat.
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, seatInvitesBody(
		seatInvite("inv-same", "New@Example.test", "pending", seatFarFuture)))
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, inviteCreatedBody)
	store := newInviteRoleStore()
	store.seats.limit = limitOf(2)
	store.seats.holders = map[string]bool{"holder-sub": true}

	status, raw := createInviteRoleCase(t, store, server.URL, `{"email":"new@example.test","tier":"member","role":"staff"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d %s, want 201", status, raw)
	}
	if len(store.seats.pending) != 1 || store.seats.pending[0] != 0 {
		t.Fatalf("pending counts = %v, want [0] for the replaced invitation", store.seats.pending)
	}
}

// acceptSeatCase is one accept through the seat check: the preview answer, the
// accept answer and the expected refusal.
type acceptSeatCase struct {
	name          string
	preview       ssoAnswer
	tenants       TenantLookup
	noStore       bool
	signup        bool
	subject       string
	limit         *int64
	holders       map[string]bool
	wantStatus    int
	wantCode      string
	wantAcceptHit bool
	wantSections  int
}

func runAcceptSeatCase(t *testing.T, tc acceptSeatCase) {
	t.Helper()
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, tc.preview.status, tc.preview.body)
	gateway.reply("POST "+inviteAcceptPath, http.StatusOK, seatAcceptedAd)
	gateway.reply("POST "+inviteSignupAcceptPath, http.StatusCreated,
		`{"user_id":"new-user","org_id":"`+inviteRoleOrgID+`","invite_id":"inv-seat","role":"admin"}`)
	store := newInviteRoleStore()
	store.seats.limit = tc.limit
	store.seats.holders = tc.holders
	provisioner := &inviteProvisioner{}
	app, key := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		if !tc.noStore {
			h.Store = store
		}
		h.Provisioner = provisioner
		h.Tenants = tc.tenants
	})
	var status int
	var raw string
	if tc.signup {
		status, _, raw = inviteCall(t, app, inviteSignupPathTest, `{"token":"tok-seat","password":"long-enough-1","display_name":"Ali"}`, "", nil)
	} else {
		bearer := inviteSignedToken(t, key, tc.subject)
		status, _, raw = inviteCall(t, app, inviteSignedPathTest, `{"token":"tok-seat"}`, bearer, nil)
	}
	if status != tc.wantStatus {
		t.Fatalf("status = %d body %s, want %d", status, raw, tc.wantStatus)
	}
	if tc.wantCode != "" {
		if got := ssoErrorCode(t, []byte(raw)); got != tc.wantCode {
			t.Fatalf("error = %q body %s, want %q", got, raw, tc.wantCode)
		}
	}
	paths := gatewayPaths(gateway)
	acceptPath := "POST " + inviteAcceptPath
	if tc.signup {
		acceptPath = "POST " + inviteSignupAcceptPath
	}
	if hit := countPath(paths, acceptPath) == 1; hit != tc.wantAcceptHit {
		t.Fatalf("gateway accept called = %v, want %v; requests %v", hit, tc.wantAcceptHit, paths)
	}
	if store.seats.sections != tc.wantSections {
		t.Fatalf("seat sections = %d, want %d", store.seats.sections, tc.wantSections)
	}
}

func TestAcceptRefusedWhenTheSeatsAreFullAndTheGatewayIsNotCalled(t *testing.T) {
	runAcceptSeatCase(t, acceptSeatCase{
		name:       "signed accept",
		preview:    ssoAnswer{status: http.StatusOK, body: seatPreviewOrg},
		subject:    "invitee-sub",
		limit:      limitOf(2),
		holders:    map[string]bool{"a": true, "b": true},
		wantStatus: http.StatusForbidden, wantCode: "workspace_full",
		wantAcceptHit: false, wantSections: 1,
	})
	runAcceptSeatCase(t, acceptSeatCase{
		name:       "sign-up accept",
		preview:    ssoAnswer{status: http.StatusOK, body: seatPreviewOrg},
		signup:     true,
		limit:      limitOf(2),
		holders:    map[string]bool{"a": true, "b": true},
		wantStatus: http.StatusForbidden, wantCode: "workspace_full",
		wantAcceptHit: false, wantSections: 1,
	})
}

func TestAcceptAdmittedForASubjectThatHoldsASeat(t *testing.T) {
	runAcceptSeatCase(t, acceptSeatCase{
		name:          "holder of a role",
		preview:       ssoAnswer{status: http.StatusOK, body: seatPreviewOrg},
		subject:       "invitee-sub",
		limit:         limitOf(2),
		holders:       map[string]bool{"invitee-sub": true, "b": true},
		wantStatus:    http.StatusOK,
		wantAcceptHit: true, wantSections: 1,
	})
}

func TestAcceptAdmittedWhenASeatIsFree(t *testing.T) {
	runAcceptSeatCase(t, acceptSeatCase{
		name:          "free seat",
		preview:       ssoAnswer{status: http.StatusOK, body: seatPreviewOrg},
		subject:       "invitee-sub",
		limit:         limitOf(2),
		holders:       map[string]bool{"b": true},
		wantStatus:    http.StatusOK,
		wantAcceptHit: true, wantSections: 1,
	})
}

func TestAcceptPreviewOutcomes(t *testing.T) {
	tenantFryto := func(_ context.Context, slug string) (SSOTenant, error) {
		if slug == "fryto" {
			return SSOTenant{OrgID: uuid.MustParse(inviteRoleOrgID)}, nil
		}
		return SSOTenant{}, ErrSSOTenantNotFound
	}
	full := map[string]bool{"a": true, "b": true}
	cases := []acceptSeatCase{
		{
			name:    "preview refusal is forwarded and not checked",
			preview: ssoAnswer{status: http.StatusNotFound, body: `{"error":"not found"}`},
			subject: "invitee-sub", limit: limitOf(2), holders: full,
			wantStatus: http.StatusOK, wantAcceptHit: true, wantSections: 0,
		},
		{
			name:    "preview server error is 502 and nothing is forwarded",
			preview: ssoAnswer{status: http.StatusInternalServerError, body: `{"error":"database reset"}`},
			subject: "invitee-sub", limit: limitOf(2), holders: full,
			wantStatus: http.StatusBadGateway, wantCode: "upstream error", wantAcceptHit: false, wantSections: 0,
		},
		{
			name:    "preview answer that is not JSON is 502",
			preview: ssoAnswer{status: http.StatusOK, body: `not json`},
			subject: "invitee-sub", limit: limitOf(2), holders: full,
			wantStatus: http.StatusBadGateway, wantCode: "upstream error", wantAcceptHit: false, wantSections: 0,
		},
		{
			name:    "preview without org_id uses the slug",
			preview: ssoAnswer{status: http.StatusOK, body: `{"org_slug":"fryto","role":"member","expires_at":"2099-01-01T00:00:00Z"}`},
			tenants: tenantFryto, subject: "invitee-sub", limit: limitOf(2), holders: map[string]bool{"b": true},
			wantStatus: http.StatusOK, wantAcceptHit: true, wantSections: 1,
		},
		{
			name:    "preview without org_id and an unknown slug is 502",
			preview: ssoAnswer{status: http.StatusOK, body: `{"org_slug":"nobody","role":"member"}`},
			tenants: tenantFryto, subject: "invitee-sub", limit: limitOf(2), holders: full,
			wantStatus: http.StatusBadGateway, wantCode: "upstream error", wantAcceptHit: false, wantSections: 0,
		},
		{
			name:    "preview without org_id and no tenant lookup is 502",
			preview: ssoAnswer{status: http.StatusOK, body: `{"org_slug":"fryto","role":"member"}`},
			subject: "invitee-sub", limit: limitOf(2), holders: full,
			wantStatus: http.StatusBadGateway, wantCode: "upstream error", wantAcceptHit: false, wantSections: 0,
		},
		{
			name:    "a checked accept without a store is 503 and nothing is forwarded",
			preview: ssoAnswer{status: http.StatusOK, body: seatPreviewOrg},
			noStore: true, subject: "invitee-sub", limit: limitOf(2), holders: map[string]bool{"b": true},
			wantStatus: http.StatusServiceUnavailable, wantCode: "service_unavailable", wantAcceptHit: false, wantSections: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptSeatCase(t, tc)
		})
	}
}

func TestAcceptSeatRefusalNeverLogsTheToken(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	slog.Info("control line before the seat refusal")

	const token = "tok-seat-never-logged"
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, http.StatusOK, seatPreviewOrg)
	store := newInviteRoleStore()
	store.seats.limit = limitOf(1)
	store.seats.holders = map[string]bool{"a": true}
	app, key := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) { h.Store = store })

	status, _, _ := inviteCall(t, app, inviteSignedPathTest, `{"token":"`+token+`"}`, inviteSignedToken(t, key, "invitee-sub"), nil)
	if status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status)
	}
	if !strings.Contains(logs.String(), "control line before the seat refusal") {
		t.Fatal("the log capture missed the control line")
	}
	if strings.Contains(logs.String(), token) {
		t.Fatalf("the invitation token reached the logs: %s", logs.String())
	}
}

func TestGoogleStartRefusedWhenTheSeatsAreFull(t *testing.T) {
	gateway := newSSOTestGateway(t, map[string]ssoAnswer{
		invitePreviewPathTest: {status: http.StatusOK, body: `{"org_id":"` + ssoTestOrgID.String() + `","org_slug":"fryto","role":"member"}`},
	})
	store := newInviteRoleStore()
	store.seats.limit = limitOf(1)
	store.seats.holders = map[string]bool{"a": true}
	states := newMemHandoffStore()
	handler := GoogleSSO{
		GatewayURL:        gateway.server.URL,
		Client:            &http.Client{Timeout: 5 * time.Second},
		CookieSecure:      true,
		Authenticator:     Authenticator{Verifier: ssoTestVerifier{subject: "sub-1"}},
		States:            states,
		Access:            store,
		Tenants:           ssoTestTenants,
		RedirectURI:       testRedirectURI,
		TenantURLTemplate: testTemplate,
		Limits:            AuthLimits{Disabled: true},
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))
	fixture := ssoFixture{app: app, handler: handler, store: states, gateway: gateway}

	response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok-google"}`, nil)
	if response.StatusCode != http.StatusForbidden || ssoErrorCode(t, raw) != "workspace_full" {
		t.Fatalf("status = %d body %s, want 403 workspace_full", response.StatusCode, raw)
	}
	if states.count() != 0 {
		t.Fatal("a refused Google invitation start stored a hand-off")
	}
}

func TestSeatFailureMapping(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   apierr.Code
	}{
		{name: "plan refusal", err: &planlimits.LimitError{Meter: planlimits.MeterSeats, Limit: 1, Used: 1}, status: http.StatusForbidden, code: apierr.WorkspaceFull},
		{name: "busy lock", err: errSeatLockBusy, status: http.StatusServiceUnavailable, code: apierr.ServiceUnavailable},
		{name: "section deadline", err: context.DeadlineExceeded, status: http.StatusServiceUnavailable, code: apierr.ServiceUnavailable},
		{name: "other failure", err: errors.New("connection reset"), status: http.StatusInternalServerError, code: apierr.InternalError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var failure *apierr.Failure
			if !errors.As(seatFailure(tc.err), &failure) {
				t.Fatalf("seatFailure(%v) is not a catalog failure", tc.err)
			}
			if failure.Status != tc.status || failure.Code != tc.code {
				t.Fatalf("status %d code %s, want %d %s", failure.Status, failure.Code, tc.status, tc.code)
			}
			if strings.Contains(failure.Message, "connection reset") {
				t.Fatalf("detail leaked: %q", failure.Message)
			}
		})
	}
}

func TestOpenInviteSeatsCountsOnlyTheOpenInvitations(t *testing.T) {
	now := time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC)
	invites := []gatewayInvite{
		{ID: "open", Email: "a@example.test", Status: "pending", ExpiresAt: "2026-12-01T00:00:00Z"},
		{ID: "past", Email: "b@example.test", Status: "pending", ExpiresAt: "2026-11-01T00:00:00Z"},
		{ID: "marked", Email: "c@example.test", Status: "expired", ExpiresAt: "2026-12-01T00:00:00Z"},
		{ID: "accepted", Email: "d@example.test", Status: "accepted", ExpiresAt: "2026-12-01T00:00:00Z"},
		{ID: "revoked", Email: "e@example.test", Status: "revoked"},
		{ID: "replaced", Email: "NEW@example.test", Status: "pending", ExpiresAt: "2026-12-01T00:00:00Z"},
		{ID: "phone", Phone: "+989121234567", Status: "pending"},
	}
	if got := openInviteSeats(invites, "new@example.test", "", now); got != 2 {
		t.Fatalf("email open seats = %d, want 2 (open and phone)", got)
	}
	if got := openInviteSeats(invites, "", "+989121234567", now); got != 2 {
		t.Fatalf("phone open seats = %d, want 2 (open and replaced)", got)
	}
}

func TestListInvitesReportsAPastPendingInvitationAsExpired(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, seatInvitesBody(
		seatInvite("inv-past", "a@example.test", "pending", seatPastDate),
		seatInvite("inv-gw", "b@example.test", "expired", seatFarFuture),
		seatInvite("inv-open", "c@example.test", "pending", seatFarFuture)))
	fixture := memberApp(t, server.URL, newInviteRoleStore())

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
	want := map[string]string{"inv-past": "expired", "inv-gw": "expired", "inv-open": "pending"}
	for _, invite := range listing.Invites {
		if want[invite.ID] != invite.Status {
			t.Fatalf("invite %s status = %q, want %q", invite.ID, invite.Status, want[invite.ID])
		}
	}
	if len(listing.Invites) != 3 {
		t.Fatalf("invites = %d, want 3", len(listing.Invites))
	}
}
