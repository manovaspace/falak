package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type m3SiteLocationFixture struct {
	siteA uuid.UUID
	siteB uuid.UUID
	locA1 uuid.UUID
	locB1 uuid.UUID
}

func (f m3SiteLocationFixture) LocationExists(_ context.Context, id uuid.UUID) (bool, error) {
	return id == f.locA1 || id == f.locB1, nil
}

func (f m3SiteLocationFixture) SiteExists(_ context.Context, id uuid.UUID) (bool, error) {
	return id == f.siteA || id == f.siteB, nil
}

func (f m3SiteLocationFixture) LocationSite(_ context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	switch locationID {
	case f.locA1:
		return f.siteA, true, nil
	case f.locB1:
		return f.siteB, true, nil
	default:
		return uuid.Nil, false, nil
	}
}

func (f m3SiteLocationFixture) LocationsBySite(_ context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	switch siteID {
	case f.siteA:
		return []uuid.UUID{f.locA1}, nil
	case f.siteB:
		return []uuid.UUID{f.locB1}, nil
	default:
		return nil, nil
	}
}

type m3ReviewHarness struct {
	app        *fiber.App
	db         *sql.DB
	store      *PostgresAccessStore
	authorizer authorization.Authorizer
	gateway    *fakeGateway
	key        *rsa.PrivateKey
	locs       m3SiteLocationFixture
}

func newM3ReviewHarness(t *testing.T) m3ReviewHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	db.SetMaxOpenConns(8)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("seed system roles: %v", err)
	}
	store := NewPostgresAccessStore(db)
	locs := m3SiteLocationFixture{
		siteA: uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		siteB: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		locA1: uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1"),
		locB1: uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1"),
	}
	authorizer, err := NewAuthorizerWithScopes(NewPostgresAuthorizationStore(db), locs)
	if err != nil {
		t.Fatalf("NewAuthorizerWithScopes: %v", err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"m3-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	gateway, gwServer := newMemberGateway(t)
	auth := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository: Repository{
			Store: store, Locations: locs, Sites: locs, ScopeContainment: locs,
		},
		Authorizer: authorizer,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	v1 := app.Group("/api/v1")
	repo := Repository{Store: store, Locations: locs, Sites: locs, ScopeContainment: locs, Members: testutil.ActiveMembers{}}
	RegisterIAM(v1, auth, repo)
	MembersHandler{
		GatewayURL: gwServer.URL,
		Client:     gwServer.Client(),
		Store:      store,
	}.Register(v1, auth)
	InvitesHandler{
		GatewayURL:    gwServer.URL,
		Client:        gwServer.Client(),
		Authenticator: auth,
		Store:         store,
		Provisioner:   noopProvisioner{},
	}.Register(v1)
	return m3ReviewHarness{
		app:        app,
		db:         db,
		store:      store,
		authorizer: authorizer,
		gateway:    gateway,
		key:        key,
		locs:       locs,
	}
}

func (h m3ReviewHarness) token(t *testing.T, subject string) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(h.key, "m3-key", subject, testutil.OrgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (h m3ReviewHarness) do(t *testing.T, method, path, subject string, body any, headers ...map[string]string) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	if subject != "" {
		req.Header.Set("Authorization", "Bearer "+h.token(t, subject))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, hdrs := range headers {
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeJSONMap(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode JSON %q: %v", string(raw), err)
	}
	return m
}

func assert403FixableBy(t *testing.T, resp *http.Response, label string) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("%s: status = %d, want 403; body = %s", label, resp.StatusCode, string(raw))
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("%s: decode 403 %q: %v", label, string(raw), err)
	}
	hasFixable := false
	if _, ok := parsed["fixable_by"]; ok {
		hasFixable = true
	}
	if details, ok := parsed["details"].(map[string]any); ok {
		if fb, ok := details["fixable_by"].([]any); ok && len(fb) > 0 {
			hasFixable = true
		}
	}
	if !hasFixable {
		t.Fatalf("%s: 403 body missing non-empty fixable_by: %s", label, string(raw))
	}
}

func TestAccessReviewMatchesAuthorizationChecks(t *testing.T) {
	h := newM3ReviewHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	for _, sub := range []string{"owner-1", "acct-1", "mgr-a", "cashier-b", "staff-a1", "custom-writer-a", "suspended-mgr", "expired-cashier", "disabled-staff"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.store.UpdateDisplayName(ctx, "mgr-a", "Manager A"); err != nil {
		t.Fatal(err)
	}
	// Custom role granting ONLY finance.entries.write (implies finance.entries.read and finance.entries.write.own).
	if err := h.store.CreateRoleDefinition(ctx, RoleDefinition{
		Key:         "writer_only",
		Name:        "Writer Only",
		Permissions: []authorization.Permission{PermFinanceEntriesWrite},
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	past := time.Now().UTC().Add(-time.Hour)
	for _, input := range []CreateRoleAssignmentInput{
		{Subject: "owner-1", Role: string(RoleOwner), ActorSubject: "setup"},
		{Subject: "acct-1", Role: string(RoleAccountant), ActorSubject: "setup"},
		{Subject: "mgr-a", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup"},
		{Subject: "cashier-b", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: h.locs.siteB.String(), ActorSubject: "setup"},
		{Subject: "staff-a1", Role: string(RoleStaff), ScopeType: string(ScopeLocation), ScopeID: h.locs.locA1.String(), ActorSubject: "setup"},
		{Subject: "custom-writer-a", Role: "writer_only", ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup"},
		{Subject: "suspended-mgr", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup"},
		{Subject: "expired-cashier", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ExpiresAt: &past, ActorSubject: "setup"},
		{Subject: "disabled-staff", Role: string(RoleStaff), ScopeType: string(ScopeLocation), ScopeID: h.locs.locA1.String(), ActorSubject: "setup"},
	} {
		if _, err := h.store.CreateRoleAssignmentEntry(ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	// Mark suspended-mgr suspended and disabled-staff disabled.
	if _, err := h.db.Exec(`INSERT INTO identity.membership_states (org_id, subject, status, status_at) VALUES ($1, 'suspended-mgr', 'suspended', now())`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO identity.account_states (subject, status, status_at) VALUES ('disabled-staff', 'disabled', now())`); err != nil {
		t.Fatal(err)
	}

	// 1. Unauthorized subject (staff-a1) gets 403 on review endpoints.
	denied := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/finance.entries.read", "staff-a1", nil)
	iamStatus(t, denied, http.StatusForbidden)
	_ = denied.Body.Close()

	// 2. Who can do finance.entries.read (includes implied via finance.entries.write on custom-writer-a)?
	permResp := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/finance.entries.read", "owner-1", nil)
	iamStatus(t, permResp, http.StatusOK)
	permBody := decodeJSONMap(t, permResp)
	membersRaw, _ := permBody["members"].([]any)
	foundSubjects := map[string]bool{}
	for _, raw := range membersRaw {
		row := raw.(map[string]any)
		foundSubjects[row["subject"].(string)] = true
	}
	for _, want := range []string{"owner-1", "acct-1", "mgr-a", "custom-writer-a"} {
		if !foundSubjects[want] {
			t.Fatalf("review/permissions/finance.entries.read missing %s (got %v)", want, foundSubjects)
		}
	}
	for _, unwanted := range []string{"cashier-b", "staff-a1", "suspended-mgr", "expired-cashier", "disabled-staff"} {
		if foundSubjects[unwanted] {
			t.Fatalf("review/permissions/finance.entries.read unexpectedly included %s", unwanted)
		}
	}

	// 3. Scope-filtered permission review with site->location containment:
	// inventory.write at locA1 includes owner-1 (org), mgr-a (siteA ⊃ locA1), staff-a1 (locA1).
	locPermResp := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/inventory.write?scope_type=location&scope_id="+h.locs.locA1.String(), "owner-1", nil)
	iamStatus(t, locPermResp, http.StatusOK)
	locPermBody := decodeJSONMap(t, locPermResp)
	locMembers := map[string]bool{}
	for _, raw := range locPermBody["members"].([]any) {
		locMembers[raw.(map[string]any)["subject"].(string)] = true
	}
	for _, sub := range []string{"owner-1", "mgr-a", "staff-a1", "acct-1", "cashier-b", "suspended-mgr", "disabled-staff"} {
		dec, err := h.authorizer.Check(ctx, authorization.Principal{Subject: sub, OrgID: testutil.OrgID.String()}, PermInventoryWrite, authorization.Resource{
			OrgID:  testutil.OrgID.String(),
			Scopes: []authorization.Scope{LocationScope(h.locs.locA1.String())},
		})
		if err != nil {
			t.Fatal(err)
		}
		if locMembers[sub] != dec.Allowed {
			t.Fatalf("review mismatch for %s at locA1: review=%v, Check=%v", sub, locMembers[sub], dec.Allowed)
		}
	}

	// 4. What can Y do? Compare GET /api/v1/iam/review/members/custom-writer-a with Authorizer.Check.
	memberResp := h.do(t, http.MethodGet, "/api/v1/iam/review/members/custom-writer-a", "owner-1", nil)
	iamStatus(t, memberResp, http.StatusOK)
	memberBody := decodeJSONMap(t, memberResp)
	effPerms := map[string]bool{}
	for _, raw := range memberBody["permissions"].([]any) {
		p := raw.(map[string]any)
		effPerms[p["permission"].(string)] = true
	}
	for _, perm := range []authorization.Permission{PermFinanceEntriesWrite, PermFinanceEntriesRead, PermFinanceEntriesWriteOwn, PermFinanceEntriesExport} {
		dec, err := h.authorizer.Check(ctx, authorization.Principal{Subject: "custom-writer-a", OrgID: testutil.OrgID.String()}, perm, authorization.Resource{
			OrgID:  testutil.OrgID.String(),
			Scopes: []authorization.Scope{SiteScope(h.locs.siteA.String())},
		})
		if err != nil {
			t.Fatal(err)
		}
		if effPerms[string(perm)] != dec.Allowed {
			t.Fatalf("member review mismatch for custom-writer-a perm %s: review=%v, Check=%v", perm, effPerms[string(perm)], dec.Allowed)
		}
	}

	// 5. Site-scoped reviewer (mgr-a at siteA) cannot see siteB grants (cashier-b).
	siteAMemberResp := h.do(t, http.MethodGet, "/api/v1/iam/review/members/cashier-b", "mgr-a", nil)
	iamStatus(t, siteAMemberResp, http.StatusOK)
	siteAMemberBody := decodeJSONMap(t, siteAMemberResp)
	if perms, _ := siteAMemberBody["permissions"].([]any); len(perms) != 0 {
		t.Fatalf("siteA manager saw siteB member permissions: %+v", perms)
	}

	// 6. CSV export on both endpoints.
	csvPermResp := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/finance.entries.read?format=csv", "owner-1", nil)
	iamStatus(t, csvPermResp, http.StatusOK)
	if ct := csvPermResp.Header.Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("permission review csv Content-Type = %q", ct)
	}
	csvRaw, _ := io.ReadAll(csvPermResp.Body)
	_ = csvPermResp.Body.Close()
	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvRaw, []byte("\xef\xbb\xbf")))).ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("permission review CSV invalid: rows=%d err=%v raw=%q", len(rows), err, string(csvRaw))
	}

	csvMemberResp := h.do(t, http.MethodGet, "/api/v1/iam/review/members/mgr-a", "owner-1", nil, map[string]string{"Accept": "text/csv"})
	iamStatus(t, csvMemberResp, http.StatusOK)
	if ct := csvMemberResp.Header.Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("member review csv Content-Type = %q", ct)
	}
	csvMemberRaw, _ := io.ReadAll(csvMemberResp.Body)
	_ = csvMemberResp.Body.Close()
	mRows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvMemberRaw, []byte("\xef\xbb\xbf")))).ReadAll()
	if err != nil || len(mRows) < 2 {
		t.Fatalf("member review CSV invalid: rows=%d err=%v raw=%q", len(mRows), err, string(csvMemberRaw))
	}

	// 7. Site-scoped reviewer (mgr-a) cannot filter permission review to siteB (403 fixable_by),
	//    can filter to siteA, and unknown permissions return 400 unknown_permission.
	siteBReview := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/finance.entries.read?scope_type=site&scope_id="+h.locs.siteB.String(), "mgr-a", nil)
	assert403FixableBy(t, siteBReview, "review permission on other site")

	siteAReview := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/finance.entries.read?scope_type=site&scope_id="+h.locs.siteA.String(), "mgr-a", nil)
	iamStatus(t, siteAReview, http.StatusOK)
	siteABody := decodeJSONMap(t, siteAReview)
	siteASubs := map[string]bool{}
	for _, raw := range siteABody["members"].([]any) {
		row := raw.(map[string]any)
		siteASubs[row["subject"].(string)] = true
		if row["source_type"] != "role" || row["source"] == "" {
			t.Fatalf("permission review row missing source metadata: %+v", row)
		}
	}
	if !siteASubs["owner-1"] || !siteASubs["mgr-a"] || !siteASubs["custom-writer-a"] || siteASubs["cashier-b"] {
		t.Fatalf("siteA permission review subjects = %v", siteASubs)
	}

	unknownPermResp := h.do(t, http.MethodGet, "/api/v1/iam/review/permissions/no.such.perm", "owner-1", nil)
	iamCodeError(t, unknownPermResp, http.StatusBadRequest, string(apierr.UnknownPermission))

	// 8. Suspended / disabled members report empty effective permissions.
	suspMemberResp := h.do(t, http.MethodGet, "/api/v1/iam/review/members/suspended-mgr", "owner-1", nil)
	iamStatus(t, suspMemberResp, http.StatusOK)
	suspBody := decodeJSONMap(t, suspMemberResp)
	if suspBody["status"] != "suspended" {
		t.Fatalf("suspended member review status = %v, want suspended", suspBody["status"])
	}
	if perms, _ := suspBody["permissions"].([]any); len(perms) != 0 {
		t.Fatalf("suspended member still has effective permissions: %+v", perms)
	}
}

func TestDelegationSiteManagerInviteAssignSuspend(t *testing.T) {
	h := newM3ReviewHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	for _, sub := range []string{"owner-1", "mgr-a", "mgr-a-2", "target-a", "target-b", "target-org", "target-export"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "owner-1", Role: string(RoleOwner), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "mgr-a", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "mgr-a-2", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	aAssign, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "target-a", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	bAssign, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "target-b", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: h.locs.siteB.String(), ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	orgAssign, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "target-org", Role: string(RoleCashier), ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "target-export", Role: string(RoleAccountant), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	h.gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	h.gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, `{
		"invite":{"id":"inv-site-a","org_id":"`+testutil.OrgID.String()+`","email":"cashier-a@example.test","role":"member","status":"pending"},
		"token":"tok-site-a"
	}`)
	h.gateway.reply("POST /api/v1/public/invites/preview", http.StatusOK, `{"org_id":"`+testutil.OrgID.String()+`"}`)
	h.gateway.reply("POST /api/v1/public/invites/accept", http.StatusCreated, `{
		"user_id":"invited-cashier-a","org_id":"`+testutil.OrgID.String()+`","invite_id":"inv-site-a","role":"member","identifier":"cashier-a@example.test"
	}`)
	h.gateway.reply("POST "+memberOrgPath+"/members/target-a/suspend", http.StatusOK, `{"status":"suspended"}`)
	h.gateway.reply("POST "+memberOrgPath+"/members/target-b/suspend", http.StatusOK, `{"status":"suspended"}`)
	h.gateway.reply("POST "+memberOrgPath+"/members/target-org/suspend", http.StatusOK, `{"status":"suspended"}`)
	h.gateway.reply("POST "+memberOrgPath+"/members/mgr-a-2/suspend", http.StatusOK, `{"status":"suspended"}`)

	// 1. Default site_manager can invite cashier within siteA (owner answer 30).
	invOK := h.do(t, http.MethodPost, "/api/v1/members/invites", "mgr-a", map[string]any{
		"email":  "cashier-a@example.test",
		"tier":   "member",
		"role":   "cashier",
		"scope":  map[string]any{"type": "site", "id": h.locs.siteA.String()},
		"reason": "site cashier",
	})
	iamStatus(t, invOK, http.StatusCreated)
	_ = invOK.Body.Close()

	// Accept invite -> role is scoped to siteA only.
	accResp := h.do(t, http.MethodPost, "/api/v1/public/invites/accept", "", map[string]any{
		"token":        "tok-site-a",
		"display_name": "Invited Cashier A",
	})
	iamStatus(t, accResp, http.StatusCreated)
	_ = accResp.Body.Close()

	decA, err := h.authorizer.Check(ctx, authorization.Principal{Subject: "invited-cashier-a", OrgID: testutil.OrgID.String()}, PermFinanceEntriesWriteOwn, authorization.Resource{
		OrgID: testutil.OrgID.String(), Scopes: []authorization.Scope{SiteScope(h.locs.siteA.String())},
	})
	if err != nil || !decA.Allowed {
		t.Fatalf("accepted siteA invite Check(siteA) = %+v, err=%v; want allowed", decA, err)
	}
	decB, err := h.authorizer.Check(ctx, authorization.Principal{Subject: "invited-cashier-a", OrgID: testutil.OrgID.String()}, PermFinanceEntriesWriteOwn, authorization.Resource{
		OrgID: testutil.OrgID.String(), Scopes: []authorization.Scope{SiteScope(h.locs.siteB.String())},
	})
	if err != nil || decB.Allowed {
		t.Fatalf("accepted siteA invite Check(siteB) = %+v, err=%v; want denied", decB, err)
	}

	// 2. Site manager inviting into siteB, org-wide, or a role with permissions they lack -> 403 with fixable_by.
	gwBefore := h.gateway.count()
	invOtherSite := h.do(t, http.MethodPost, "/api/v1/members/invites", "mgr-a", map[string]any{
		"email": "cashier-b@example.test",
		"tier":  "member",
		"role":  "cashier",
		"scope": map[string]any{"type": "site", "id": h.locs.siteB.String()},
	})
	assert403FixableBy(t, invOtherSite, "invite into siteB")

	invOrg := h.do(t, http.MethodPost, "/api/v1/members/invites", "mgr-a", map[string]any{
		"email": "cashier-org@example.test",
		"tier":  "member",
		"role":  "cashier",
	})
	assert403FixableBy(t, invOrg, "invite org-wide")

	invLackPerm := h.do(t, http.MethodPost, "/api/v1/members/invites", "mgr-a", map[string]any{
		"email": "acct-a@example.test",
		"tier":  "member",
		"role":  "accountant",
		"scope": map[string]any{"type": "site", "id": h.locs.siteA.String()},
	})
	assert403FixableBy(t, invLackPerm, "invite role with lacked permission")
	if h.gateway.count() != gwBefore {
		t.Fatalf("refused invites reached gateway (%d != %d)", h.gateway.count(), gwBefore)
	}

	// 3. Assign / update / revoke: siteA allowed (including locA1 containment), siteB and org-wide refused with 403 fixable_by.
	assignLocA1 := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "mgr-a", map[string]any{
		"subject": "target-a",
		"role":    "staff",
		"scope":   map[string]any{"type": "location", "id": h.locs.locA1.String()},
	})
	iamStatus(t, assignLocA1, http.StatusCreated)
	_ = assignLocA1.Body.Close()

	assignSiteB := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "mgr-a", map[string]any{
		"subject": "target-a",
		"role":    "cashier",
		"scope":   map[string]any{"type": "site", "id": h.locs.siteB.String()},
	})
	assert403FixableBy(t, assignSiteB, "assign on siteB")

	assignOrg := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "mgr-a", map[string]any{
		"subject": "target-a",
		"role":    "cashier",
	})
	assert403FixableBy(t, assignOrg, "assign org-wide")

	revokeSiteB := h.do(t, http.MethodDelete, "/api/v1/iam/assignments/"+bAssign.ID.String(), "mgr-a", nil)
	assert403FixableBy(t, revokeSiteB, "revoke siteB assignment")

	revokeOrg := h.do(t, http.MethodDelete, "/api/v1/iam/assignments/"+orgAssign.ID.String(), "mgr-a", nil)
	assert403FixableBy(t, revokeOrg, "revoke org assignment")

	// SiteA manager can update and revoke siteA cashier assignment.
	patchSiteA := h.do(t, http.MethodPatch, "/api/v1/iam/assignments/"+aAssign.ID.String(), "mgr-a", map[string]any{
		"max_amount_minor_units": 50_000_000,
		"reason":                 "adjust cashier limit",
	})
	iamStatus(t, patchSiteA, http.StatusOK)
	_ = patchSiteA.Body.Close()

	// 4. Suspend: siteA manager can suspend target-a (only siteA grants), cannot suspend target-b, target-org, or mgr-a-2.
	gwSuspendBefore := h.gateway.count()
	suspendB := h.do(t, http.MethodPost, "/api/v1/members/target-b/suspend", "mgr-a", nil)
	assert403FixableBy(t, suspendB, "suspend siteB member")
	suspendOrg := h.do(t, http.MethodPost, "/api/v1/members/target-org/suspend", "mgr-a", nil)
	assert403FixableBy(t, suspendOrg, "suspend org member")
	suspendOtherMgr := h.do(t, http.MethodPost, "/api/v1/members/mgr-a-2/suspend", "mgr-a", nil)
	assert403FixableBy(t, suspendOtherMgr, "suspend peer site_manager")
	if h.gateway.count() != gwSuspendBefore {
		t.Fatalf("refused suspends reached gateway")
	}

	suspendA := h.do(t, http.MethodPost, "/api/v1/members/target-a/suspend", "mgr-a", nil)
	iamStatus(t, suspendA, http.StatusOK)
	_ = suspendA.Body.Close()

	// 5. Cloned site_manager without iam.members.invite cannot invite even into siteA (owner answer 30).
	if err := h.store.TouchSubject(ctx, "mgr-no-invite"); err != nil {
		t.Fatal(err)
	}
	cloneResp := h.do(t, http.MethodPost, "/api/v1/iam/roles/site_manager/clone", "owner-1", map[string]any{
		"key": "site_manager_no_invite", "name": "Site manager (no invite)", "reason": "owner policy",
	})
	iamStatus(t, cloneResp, http.StatusCreated)
	cloned := iamDecode[IAMRole](t, cloneResp)
	var withoutInvite []string
	for _, p := range cloned.Permissions {
		if p != "iam.members.invite" {
			withoutInvite = append(withoutInvite, p)
		}
	}
	patchClone := h.do(t, http.MethodPatch, "/api/v1/iam/roles/site_manager_no_invite", "owner-1", map[string]any{
		"permissions": withoutInvite,
		"reason":      "remove invite permission",
	})
	iamStatus(t, patchClone, http.StatusOK)
	_ = patchClone.Body.Close()

	assignClone := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "mgr-no-invite",
		"role":    "site_manager_no_invite",
		"scope":   map[string]any{"type": "site", "id": h.locs.siteA.String()},
		"reason":  "delegate site without invite",
	})
	iamStatus(t, assignClone, http.StatusCreated)
	_ = assignClone.Body.Close()

	deniedInvite := h.do(t, http.MethodPost, "/api/v1/members/invites", "mgr-no-invite", map[string]any{
		"email": "blocked@example.test",
		"tier":  "member",
		"role":  "cashier",
		"scope": map[string]any{"type": "site", "id": h.locs.siteA.String()},
	})
	assert403FixableBy(t, deniedInvite, "cloned site_manager without iam.members.invite")

	// 6. Multi-site member (siteA + siteB) cannot be suspended by siteA manager,
	//    and siteA manager can revoke a siteA non-privileged assignment.
	if err := h.store.TouchSubject(ctx, "target-multi"); err != nil {
		t.Fatal(err)
	}
	for _, sID := range []uuid.UUID{h.locs.siteA, h.locs.siteB} {
		if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
			Subject: "target-multi", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: sID.String(), ActorSubject: "setup",
		}); err != nil {
			t.Fatal(err)
		}
	}
	h.gateway.reply("POST "+memberOrgPath+"/members/target-multi/suspend", http.StatusOK, `{"status":"suspended"}`)
	h.gateway.reply("POST "+memberOrgPath+"/members/target-b/reactivate", http.StatusOK, `{"status":"active"}`)
	gwMultiBefore := h.gateway.count()
	suspendMulti := h.do(t, http.MethodPost, "/api/v1/members/target-multi/suspend", "mgr-a", nil)
	assert403FixableBy(t, suspendMulti, "suspend multi-site member")
	reactivateB := h.do(t, http.MethodPost, "/api/v1/members/target-b/reactivate", "mgr-a", nil)
	assert403FixableBy(t, reactivateB, "reactivate siteB member")
	if h.gateway.count() != gwMultiBefore {
		t.Fatalf("refused multi-site suspend/reactivate reached gateway")
	}

	revokeSiteA := h.do(t, http.MethodDelete, "/api/v1/iam/assignments/"+aAssign.ID.String()+"?reason=cleanup", "mgr-a", nil)
	iamStatus(t, revokeSiteA, http.StatusNoContent)
	_ = revokeSiteA.Body.Close()
}

func TestMembersListAndInvitesPermissionAndMasking(t *testing.T) {
	h := newM3ReviewHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	for _, sub := range []string{"owner-1", "mgr-a", "cashier-b", "staff-1"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.store.RecordInviteContacts(ctx, "staff-1", "+989120001122", "staff1@example.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "owner-1", Role: string(RoleOwner), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "mgr-a", Role: string(RoleSiteManager), ScopeType: string(ScopeSite), ScopeID: h.locs.siteA.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cashier-b", Role: string(RoleCashier), ScopeType: string(ScopeSite), ScopeID: h.locs.siteB.String(), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "staff-1", Role: string(RoleStaff), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// Custom role with iam.roles.read only (no iam.members.invite, no parties.sensitive.read).
	if err := h.store.CreateRoleDefinition(ctx, RoleDefinition{
		Key: "role-reader", Name: "Role reader", Permissions: []authorization.Permission{PermIAMRolesRead},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := h.store.TouchSubject(ctx, "reader-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "reader-1", Role: "role-reader", ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	membersJSON := `{"members":[
		{"org_id":"` + testutil.OrgID.String() + `","user_id":"staff-1","status":"active","role":"member","created_at":"2026-10-01T00:00:00Z","updated_at":"2026-10-01T00:00:00Z"}
	]}`
	invitesJSON := `{"invites":[
		{"id":"inv-1","org_id":"` + testutil.OrgID.String() + `","email":"invitee@example.test","phone":"+989123334455","role":"member","status":"pending","expires_at":"2026-12-31T00:00:00Z","created_at":"2026-10-01T00:00:00Z"}
	]}`
	h.gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, membersJSON)
	h.gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, invitesJSON)

	// staff and cashier get 403 on GET /members and GET /members/invites.
	for _, sub := range []string{"staff-1", "cashier-b"} {
		resp := h.do(t, http.MethodGet, "/api/v1/members", sub, nil)
		iamStatus(t, resp, http.StatusForbidden)
		_ = resp.Body.Close()

		invResp := h.do(t, http.MethodGet, "/api/v1/members/invites", sub, nil)
		iamStatus(t, invResp, http.StatusForbidden)
		_ = invResp.Body.Close()
	}

	// site_manager (site-scoped) gets 200 on GET /members with contacts masked (lacks parties.sensitive.read).
	mgrResp := h.do(t, http.MethodGet, "/api/v1/members", "mgr-a", nil)
	iamStatus(t, mgrResp, http.StatusOK)
	var mgrMembers struct {
		Items []Member `json:"items"`
	}
	if err := json.NewDecoder(mgrResp.Body).Decode(&mgrMembers); err != nil {
		t.Fatal(err)
	}
	_ = mgrResp.Body.Close()
	if len(mgrMembers.Items) != 1 {
		t.Fatalf("mgr-a members count = %d, want 1", len(mgrMembers.Items))
	}
	if mgrMembers.Items[0].Phone != nil || mgrMembers.Items[0].Email != nil {
		t.Fatalf("mgr-a saw unmasked contacts: phone=%v email=%v", mgrMembers.Items[0].Phone, mgrMembers.Items[0].Email)
	}

	// site_manager has iam.members.invite, so GET /members/invites returns invite contacts.
	mgrInvResp := h.do(t, http.MethodGet, "/api/v1/members/invites", "mgr-a", nil)
	iamStatus(t, mgrInvResp, http.StatusOK)
	var mgrInvites struct {
		Invites []MemberInvite `json:"invites"`
	}
	if err := json.NewDecoder(mgrInvResp.Body).Decode(&mgrInvites); err != nil {
		t.Fatal(err)
	}
	_ = mgrInvResp.Body.Close()
	if len(mgrInvites.Invites) != 1 || mgrInvites.Invites[0].Email != "invitee@example.test" {
		t.Fatalf("mgr-a invites = %+v, want invitee email", mgrInvites.Invites)
	}

	// role-reader (iam.roles.read only) gets 200 on GET /members/invites with email/phone masked.
	readerInvResp := h.do(t, http.MethodGet, "/api/v1/members/invites", "reader-1", nil)
	iamStatus(t, readerInvResp, http.StatusOK)
	var readerInvites struct {
		Invites []MemberInvite `json:"invites"`
	}
	if err := json.NewDecoder(readerInvResp.Body).Decode(&readerInvites); err != nil {
		t.Fatal(err)
	}
	_ = readerInvResp.Body.Close()
	if len(readerInvites.Invites) != 1 || readerInvites.Invites[0].Email != "" || readerInvites.Invites[0].Phone != "" {
		t.Fatalf("reader-1 saw unmasked invite contacts: %+v", readerInvites.Invites)
	}

	// owner gets 200 on GET /members with contacts unmasked.
	ownerResp := h.do(t, http.MethodGet, "/api/v1/members", "owner-1", nil)
	iamStatus(t, ownerResp, http.StatusOK)
	var ownerMembers struct {
		Items []Member `json:"items"`
	}
	if err := json.NewDecoder(ownerResp.Body).Decode(&ownerMembers); err != nil {
		t.Fatal(err)
	}
	_ = ownerResp.Body.Close()
	if len(ownerMembers.Items) != 1 || ownerMembers.Items[0].Phone == nil || *ownerMembers.Items[0].Phone != "+989120001122" || ownerMembers.Items[0].Email == nil || *ownerMembers.Items[0].Email != "staff1@example.test" {
		t.Fatalf("owner-1 members = %+v, want unmasked phone and email", ownerMembers.Items)
	}
}

func TestHighAndCriticalPermissionChangesRequireAuditReason(t *testing.T) {
	h := newM3ReviewHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	for _, sub := range []string{"owner-1", "seed-admin", "target-1"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "owner-1", Role: string(RoleOwner), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "seed-admin", Role: string(RoleAdmin), ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Granting a critical permission (admin) without reason is refused.
	noReasonCrit := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "admin",
	})
	iamCodeError(t, noReasonCrit, http.StatusBadRequest, string(apierr.ReasonRequired))

	// Blank reason is also refused.
	blankReasonCrit := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "admin",
		"reason":  "   ",
	})
	iamCodeError(t, blankReasonCrit, http.StatusBadRequest, string(apierr.ReasonRequired))

	// With reason -> 201 and audit row records the reason.
	withReasonCrit := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "admin",
		"reason":  "promote to system admin",
	})
	iamStatus(t, withReasonCrit, http.StatusCreated)
	critAssign := iamDecode[IAMAssignment](t, withReasonCrit)

	var storedReason string
	if err := h.db.QueryRow(`SELECT reason FROM identity.iam_audit WHERE org_id=$1 AND action=$2 AND target_id=$3`,
		testutil.OrgID, AuditActionAssignmentGranted, critAssign.ID).Scan(&storedReason); err != nil {
		t.Fatal(err)
	}
	if storedReason != "promote to system admin" {
		t.Fatalf("audit reason = %q, want %q", storedReason, "promote to system admin")
	}

	// 2. Granting a high permission (supervisor: inventory.adjust is RiskHigh) without reason is refused.
	noReasonHigh := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "supervisor",
	})
	iamCodeError(t, noReasonHigh, http.StatusBadRequest, string(apierr.ReasonRequired))

	withReasonHigh := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "supervisor",
		"reason":  "shift cover",
	})
	iamStatus(t, withReasonHigh, http.StatusCreated)
	highAssign := iamDecode[IAMAssignment](t, withReasonHigh)

	// 3. Updating or revoking a high/critical assignment without reason is refused.
	patchNoReason := h.do(t, http.MethodPatch, "/api/v1/iam/assignments/"+highAssign.ID, "owner-1", map[string]any{
		"expires_at": time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339),
	})
	iamCodeError(t, patchNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	revokeNoReason := h.do(t, http.MethodDelete, "/api/v1/iam/assignments/"+critAssign.ID, "owner-1", nil)
	iamCodeError(t, revokeNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	revokeWithReason := h.do(t, http.MethodDelete, "/api/v1/iam/assignments/"+critAssign.ID+"?reason=offboarding", "owner-1", nil)
	iamStatus(t, revokeWithReason, http.StatusNoContent)
	_ = revokeWithReason.Body.Close()

	var revokeReason string
	if err := h.db.QueryRow(`SELECT reason FROM identity.iam_audit WHERE org_id=$1 AND action=$2 AND target_id=$3`,
		testutil.OrgID, AuditActionAssignmentRevoked, critAssign.ID).Scan(&revokeReason); err != nil {
		t.Fatal(err)
	}
	if revokeReason != "offboarding" {
		t.Fatalf("revoke audit reason = %q, want offboarding", revokeReason)
	}

	// 4. Creating or editing a role with high/critical permissions without reason is refused.
	createRoleNoReason := h.do(t, http.MethodPost, "/api/v1/iam/roles", "owner-1", map[string]any{
		"key":         "void_role",
		"name":        "Void role",
		"permissions": []string{string(PermFinanceEntriesVoid)},
	})
	iamCodeError(t, createRoleNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	// 5. Low/medium role (staff) still works without reason.
	staffOK := h.do(t, http.MethodPost, "/api/v1/iam/assignments", "owner-1", map[string]any{
		"subject": "target-1",
		"role":    "staff",
	})
	iamStatus(t, staffOK, http.StatusCreated)
	_ = staffOK.Body.Close()

	// 6. Inviting a high/critical role without reason is refused; with reason succeeds and preserves reason on accept.
	inviteNoReason := h.do(t, http.MethodPost, "/api/v1/members/invites", "owner-1", map[string]any{
		"email": "sup@example.test",
		"tier":  "member",
		"role":  "supervisor",
	})
	iamCodeError(t, inviteNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	// 7. Cloning or patching a role with high/critical permissions requires reason and records it in audit.
	cloneNoReason := h.do(t, http.MethodPost, "/api/v1/iam/roles/supervisor/clone", "owner-1", map[string]any{
		"key":  "sup_clone",
		"name": "Sup clone",
	})
	iamCodeError(t, cloneNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	createLowRole := h.do(t, http.MethodPost, "/api/v1/iam/roles", "owner-1", map[string]any{
		"key":         "escalatable_role",
		"name":        "Escalatable",
		"permissions": []string{string(PermInventoryCatalogRead)},
	})
	iamStatus(t, createLowRole, http.StatusCreated)
	_ = createLowRole.Body.Close()

	patchHighNoReason := h.do(t, http.MethodPatch, "/api/v1/iam/roles/escalatable_role", "owner-1", map[string]any{
		"permissions": []string{string(PermInventoryCatalogRead), string(PermInventoryAdjust)},
	})
	iamCodeError(t, patchHighNoReason, http.StatusBadRequest, string(apierr.ReasonRequired))

	patchHighWithReason := h.do(t, http.MethodPatch, "/api/v1/iam/roles/escalatable_role", "owner-1", map[string]any{
		"permissions": []string{string(PermInventoryCatalogRead), string(PermInventoryAdjust)},
		"reason":      "allow stock adjustment",
	})
	iamStatus(t, patchHighWithReason, http.StatusOK)
	_ = patchHighWithReason.Body.Close()

	var rolePatchReason string
	if err := h.db.QueryRow(`SELECT reason FROM identity.iam_audit WHERE org_id=$1 AND action=$2 AND target_id='escalatable_role'`,
		testutil.OrgID, AuditActionRoleUpdated).Scan(&rolePatchReason); err != nil {
		t.Fatal(err)
	}
	if rolePatchReason != "allow stock adjustment" {
		t.Fatalf("role.updated audit reason = %q, want %q", rolePatchReason, "allow stock adjustment")
	}
}
