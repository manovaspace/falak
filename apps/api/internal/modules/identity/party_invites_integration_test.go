package identity_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type invitePartyGateway struct {
	mu      sync.Mutex
	nextID  int
	invites map[string]map[string]any
}

func newInvitePartyGateway(t *testing.T) (*invitePartyGateway, *httptest.Server) {
	t.Helper()
	g := &invitePartyGateway{
		invites: make(map[string]map[string]any),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		raw, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodGet && len(r.URL.Path) > 0 && containsSuffix(r.URL.Path, "/invites"):
			g.mu.Lock()
			list := make([]map[string]any, 0, len(g.invites))
			for _, inv := range g.invites {
				list = append(list, inv)
			}
			g.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"invites": list})
		case r.Method == http.MethodPost && containsSuffix(r.URL.Path, "/invites"):
			var req map[string]any
			_ = json.Unmarshal(raw, &req)
			g.mu.Lock()
			g.nextID++
			id := "inv-" + uuid.NewString()[:8]
			inv := map[string]any{
				"id":         id,
				"org_id":     testutil.OrgID.String(),
				"email":      req["email"],
				"phone":      req["phone"],
				"role":       req["role"],
				"status":     "pending",
				"token":      "tok-" + id,
				"created_at": time.Now().UTC().Format(time.RFC3339),
			}
			g.invites[id] = inv
			g.mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"invite": inv, "token": "tok-" + id})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/public/invites/preview":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"org_id":     testutil.OrgID.String(),
				"org_name":   "Test Org",
				"org_slug":   "test-org",
				"role":       "member",
				"expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/public/invites/accept":
			var req struct {
				Token       string `json:"token"`
				DisplayName string `json:"display_name"`
			}
			_ = json.Unmarshal(raw, &req)
			g.mu.Lock()
			var matched map[string]any
			for _, inv := range g.invites {
				if inv["token"] == req.Token {
					matched = inv
					break
				}
			}
			g.mu.Unlock()
			if matched == nil {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invite not found"})
				return
			}
			ident, _ := matched["phone"].(string)
			if ident == "" {
				ident, _ = matched["email"].(string)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"user_id":    "user-" + matched["id"].(string),
				"org_id":     testutil.OrgID.String(),
				"invite_id":  matched["id"],
				"role":       matched["role"],
				"identifier": ident,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/invites/accept":
			var req struct {
				Token string `json:"token"`
			}
			_ = json.Unmarshal(raw, &req)
			g.mu.Lock()
			var matched map[string]any
			for _, inv := range g.invites {
				if inv["token"] == req.Token {
					matched = inv
					break
				}
			}
			g.mu.Unlock()
			if matched == nil {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "invite not found"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"invite": map[string]any{
					"id":     matched["id"],
					"org_id": testutil.OrgID.String(),
					"role":   matched["role"],
					"phone":  matched["phone"],
					"email":  matched["email"],
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return g, srv
}

func containsSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

type partyInviteHarness struct {
	db          *sql.DB
	app         *fiber.App
	partyStore  *parties.PostgresStore
	accessStore *identity.PostgresAccessStore
	adminToken  string
	key         *rsa.PrivateKey
}

func newPartyInviteHarness(t *testing.T) *partyInviteHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	db.SetMaxOpenConns(8)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModulePeople}, "pilot")
	if err := prov.ProvisionOrg(context.Background(), testutil.OrgID); err != nil {
		t.Fatalf("provision org: %v", err)
	}
	limits := entitlements.NewPostgresStore(db)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"invite-party-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	_, gatewaySrv := newInvitePartyGateway(t)
	accessStore := identity.NewPostgresAccessStore(db).WithLimits(limits)
	partyStore := parties.NewPostgresStore(db)
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	auth := identity.Authenticator{
		FallbackOrg:  testutil.OrgID,
		Verifier:     verifier,
		Repository:   identity.Repository{Store: accessStore, Roles: identity.NewClient(accessStore)},
		Authorizer:   authorizer,
		Evaluator:    evaluator,
		Provisioning: prov,
	}

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := accessStore.TouchSubject(ctx, "inviter-admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: "inviter-admin", Role: string(identity.RoleAdmin), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	adminToken, err := orbittoken.SignAccessTokenWithOrg(key, "invite-party-key", "inviter-admin", testutil.OrgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	httpapi.Register(app, httpapi.RouteDependencies{
		Database:       db,
		AccessStore:    accessStore,
		PartyStore:     partyStore,
		AuthGateway:    gatewaySrv.URL,
		HTTPClient:     &http.Client{Timeout: 5 * time.Second},
		Authenticator:  auth,
		OrgProvisioner: prov,
	})

	return &partyInviteHarness{
		db:          db,
		app:         app,
		partyStore:  partyStore,
		accessStore: accessStore,
		adminToken:  adminToken,
		key:         key,
	}
}

func (h *partyInviteHarness) do(t *testing.T, method, path, tok string, body any) (int, []byte) {
	t.Helper()
	var buf io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	if tok != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+tok)
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

// TestAcceptedInvitationLinksNamedParty proves accepting an invite carrying
// party_id sets parties.user_subject on that named party.
func TestAcceptedInvitationLinksNamedParty(t *testing.T) {
	h := newPartyInviteHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	namedParty, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "Nima Cashier",
		Mobile:       strPtr("+989121110001"),
		ActorSubject: "inviter-admin",
		Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
	})
	if err != nil {
		t.Fatal(err)
	}

	status, raw := h.do(t, http.MethodPost, "/api/v1/members/invites", h.adminToken, map[string]any{
		"phone":    "+989121110001",
		"tier":     "member",
		"role":     "cashier",
		"party_id": namedParty.ID.String(),
		"reason":   "cashier invite",
	})
	if status != http.StatusCreated {
		t.Fatalf("create invite status = %d, body = %s", status, raw)
	}
	var created struct {
		Invite struct {
			ID      string `json:"id"`
			PartyID string `json:"party_id"`
		} `json:"invite"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	if created.Invite.PartyID != namedParty.ID.String() {
		t.Fatalf("created invite party_id = %q, want %s", created.Invite.PartyID, namedParty.ID)
	}

	acceptStatus, acceptRaw := h.do(t, http.MethodPost, "/api/v1/public/invites/accept", "", map[string]any{
		"token":        created.Token,
		"password":     "strong-password-123",
		"display_name": "Nima Account",
	})
	if acceptStatus != http.StatusCreated {
		t.Fatalf("accept invite status = %d, body = %s", acceptStatus, acceptRaw)
	}

	got, err := h.partyStore.GetParty(ctx, namedParty.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantSubject := "user-" + created.Invite.ID
	if got.UserSubject == nil || *got.UserSubject != wantSubject {
		t.Fatalf("named party user_subject = %v, want %q", got.UserSubject, wantSubject)
	}
	// Falak owns the party's display_name (ADR-081).
	if got.DisplayName != "Nima Cashier" {
		t.Fatalf("named party display_name = %q, want Nima Cashier", got.DisplayName)
	}
}

// TestPartyLinkRequiresInvitationOrManagerAction proves matching phone or email
// without an explicit party invite or manager action never links a party.
func TestPartyLinkRequiresInvitationOrManagerAction(t *testing.T) {
	h := newPartyInviteHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	existingParty, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "Sara RecycledPhone",
		Mobile:       strPtr("+989129998877"),
		Email:        strPtr("sara@example.com"),
		ActorSubject: "inviter-admin",
		Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Send a direct invite WITHOUT party_id to the same phone number.
	status, raw := h.do(t, http.MethodPost, "/api/v1/members/invites", h.adminToken, map[string]any{
		"phone": "+989129998877",
		"tier":  "member",
		"role":  "staff",
	})
	if status != http.StatusCreated {
		t.Fatalf("create direct invite status = %d, body = %s", status, raw)
	}
	var created struct {
		Invite struct {
			ID string `json:"id"`
		} `json:"invite"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &created)

	acceptStatus, acceptRaw := h.do(t, http.MethodPost, "/api/v1/public/invites/accept", "", map[string]any{
		"token":        created.Token,
		"password":     "strong-password-123",
		"display_name": "New Human",
	})
	if acceptStatus != http.StatusCreated {
		t.Fatalf("accept direct invite status = %d, body = %s", acceptStatus, acceptRaw)
	}

	// Existing party with matching phone must remain UNLINKED.
	unchanged, err := h.partyStore.GetParty(ctx, existingParty.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.UserSubject != nil {
		t.Fatalf("existing party was auto-linked by phone to %q, want nil", *unchanged.UserSubject)
	}

	// Explicit manager action CAN link an unlinked party to a subject.
	manualParty, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "Manual Link Target",
		ActorSubject: "inviter-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	linkStatus, linkRaw := h.do(t, http.MethodPost, "/api/v1/parties/"+manualParty.ID.String()+"/link", h.adminToken, map[string]any{
		"subject": "explicit-member-sub",
	})
	if linkStatus != http.StatusOK {
		t.Fatalf("explicit manager link status = %d, body = %s", linkStatus, linkRaw)
	}
	linked, err := h.partyStore.GetParty(ctx, manualParty.ID)
	if err != nil {
		t.Fatal(err)
	}
	if linked.UserSubject == nil || *linked.UserSubject != "explicit-member-sub" {
		t.Fatalf("manually linked party user_subject = %v, want explicit-member-sub", linked.UserSubject)
	}
}

// TestAcceptanceLeavesOnePartyPerMember proves a directly invited member
// without party_id receives exactly one staff party on acceptance, and repeat
// acceptance for the same subject never creates a second party.
func TestAcceptanceLeavesOnePartyPerMember(t *testing.T) {
	h := newPartyInviteHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	status, raw := h.do(t, http.MethodPost, "/api/v1/members/invites", h.adminToken, map[string]any{
		"email": "direct.member@example.com",
		"tier":  "member",
		"role":  "staff",
	})
	if status != http.StatusCreated {
		t.Fatalf("create invite status = %d, body = %s", status, raw)
	}
	var created struct {
		Invite struct {
			ID string `json:"id"`
		} `json:"invite"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &created)

	memberSubject := "signed-in-member-1"
	memberToken, err := orbittoken.SignAccessToken(h.key, "invite-party-key", memberSubject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	acceptStatus, acceptRaw := h.do(t, http.MethodPost, "/api/v1/invites/accept", memberToken, map[string]any{
		"token": created.Token,
	})
	if acceptStatus != http.StatusOK {
		t.Fatalf("signed accept status = %d, body = %s", acceptStatus, acceptRaw)
	}

	// Second acceptance by the same subject must not create a second party.
	status2, raw2 := h.do(t, http.MethodPost, "/api/v1/members/invites", h.adminToken, map[string]any{
		"email":  "direct.member@example.com",
		"tier":   "member",
		"role":   "cashier",
		"reason": "cashier invite",
	})
	if status2 != http.StatusCreated {
		t.Fatalf("second invite status = %d, body = %s", status2, raw2)
	}
	var created2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw2, &created2)
	accept2Status, accept2Raw := h.do(t, http.MethodPost, "/api/v1/invites/accept", memberToken, map[string]any{
		"token": created2.Token,
	})
	if accept2Status != http.StatusOK {
		t.Fatalf("second signed accept status = %d, body = %s", accept2Status, accept2Raw)
	}

	all, total, err := h.partyStore.ListParties(ctx, parties.ListPartiesFilter{Page: 1, PageSize: 50})
	if err != nil {
		t.Fatal(err)
	}
	var countForMember int
	var hasStaffRole bool
	for _, p := range all {
		if p.UserSubject != nil && *p.UserSubject == memberSubject {
			countForMember++
			detail, err := h.partyStore.GetParty(ctx, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range detail.Roles {
				if r.Role == parties.RoleStaff {
					hasStaffRole = true
				}
			}
		}
	}
	if countForMember != 1 || total != 1 || !hasStaffRole {
		t.Fatalf("member parties = %d (total=%d, staff=%t), want 1 staff party", countForMember, total, hasStaffRole)
	}
}

// TestAcceptedInviteNamedPartyConflictCreatesOwnParty proves that when an invite
// names a party_id that gets linked to someone else before acceptance, the
// accepting member still receives one staff party of their own and the other
// party's user_subject remains unchanged.
func TestAcceptedInviteNamedPartyConflictCreatesOwnParty(t *testing.T) {
	h := newPartyInviteHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	namedParty, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "Contested Party",
		ActorSubject: "inviter-admin",
	})
	if err != nil {
		t.Fatal(err)
	}

	status, raw := h.do(t, http.MethodPost, "/api/v1/members/invites", h.adminToken, map[string]any{
		"email":    "late.accepter@example.com",
		"tier":     "member",
		"role":     "staff",
		"party_id": namedParty.ID,
	})
	if status != http.StatusCreated {
		t.Fatalf("create invite status = %d, body = %s", status, raw)
	}
	var created struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &created)

	// Before acceptance, a manager links namedParty to someone else.
	if _, err := h.partyStore.LinkMember(ctx, namedParty.ID, "other-member-sub", "inviter-admin"); err != nil {
		t.Fatalf("pre-link named party: %v", err)
	}

	// Late member accepts the invite.
	acceptStatus, acceptRaw := h.do(t, http.MethodPost, "/api/v1/public/invites/accept", "", map[string]any{
		"token":        created.Token,
		"password":     "strong-password-123",
		"display_name": "Late Accepter",
	})
	if acceptStatus != http.StatusCreated {
		t.Fatalf("accept invite status = %d, body = %s", acceptStatus, acceptRaw)
	}

	// Original party's user_subject must stay "other-member-sub".
	gotNamed, err := h.partyStore.GetParty(ctx, namedParty.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotNamed.UserSubject == nil || *gotNamed.UserSubject != "other-member-sub" {
		t.Fatalf("namedParty user_subject = %v, want other-member-sub", gotNamed.UserSubject)
	}

	// Accepting member must still receive one staff party of their own.
	all, _, err := h.partyStore.ListParties(ctx, parties.ListPartiesFilter{Page: 1, PageSize: 50})
	if err != nil {
		t.Fatal(err)
	}
	var lateCount int
	var lateHasStaff bool
	for _, p := range all {
		if p.ID != namedParty.ID && p.UserSubject != nil && *p.UserSubject != "" && *p.UserSubject != "other-member-sub" {
			lateCount++
			detail, err := h.partyStore.GetParty(ctx, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range detail.Roles {
				if r.Role == parties.RoleStaff {
					lateHasStaff = true
				}
			}
		}
	}
	if lateCount != 1 || !lateHasStaff {
		t.Fatalf("late accepter own parties = %d (staff=%t), want 1 staff party", lateCount, lateHasStaff)
	}
}

// TestAcceptedInviteContactBackfillRecordedInRevision proves mobile/email filled
// from an accepted invite are reflected inside the recorded party revision
// snapshot rather than silently updated afterwards.
func TestAcceptedInviteContactBackfillRecordedInRevision(t *testing.T) {
	h := newPartyInviteHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	party, err := h.partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind:         parties.KindPerson,
		DisplayName:  "Contact Backfill Party",
		ActorSubject: "inviter-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.partyStore.LinkAcceptedInviteParty(ctx, party.ID, "member-contact-sub", "Ignored", "+989121112233", "filled@example.com"); err != nil {
		t.Fatalf("LinkAcceptedInviteParty: %v", err)
	}
	revs, err := h.partyStore.ListRevisions(ctx, party.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(revs) != 2 {
		t.Fatalf("revisions len = %d, want 2", len(revs))
	}
	latest, err := h.partyStore.GetRevision(ctx, party.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Snapshot["user_subject"] != "member-contact-sub" {
		t.Fatalf("revision 2 user_subject = %v, want member-contact-sub", latest.Snapshot["user_subject"])
	}
	if latest.Snapshot["mobile"] != "+989121112233" || latest.Snapshot["email"] != "filled@example.com" {
		t.Fatalf("revision 2 snapshot missing backfilled contacts: mobile=%v email=%v", latest.Snapshot["mobile"], latest.Snapshot["email"])
	}
}

func strPtr(s string) *string { return &s }
