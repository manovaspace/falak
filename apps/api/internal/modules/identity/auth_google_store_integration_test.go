package identity

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestSSOStatePutGetDeleteAndExpiry(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := NewPostgresSSOStore(db)
	ctx := context.Background()
	hash := ssoHash("state-one")
	orgID := uuid.MustParse("00000000-0000-4000-8000-000000000007")

	if err := store.Put(ctx, SSOState{StateHash: hash, Slug: "fryto", Purpose: ssoPurposeInvite, ReturnTo: "/inventory", OrgID: &orgID, ExpiresAt: time.Now().Add(10 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Get(ctx, hash)
	if err != nil || !ok {
		t.Fatalf("get = %v %v", ok, err)
	}
	if got.Slug != "fryto" || got.Purpose != ssoPurposeInvite || got.ReturnTo != "/inventory" || got.OrgID == nil || *got.OrgID != orgID {
		t.Fatalf("got = %+v", got)
	}

	// A row without an organization reads back with a nil OrgID.
	noOrg := ssoHash("state-two")
	if err := store.Put(ctx, SSOState{StateHash: noOrg, Slug: "fryto", Purpose: ssoPurposeSignIn, ReturnTo: "/", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if got, ok, _ := store.Get(ctx, noOrg); !ok || got.OrgID != nil {
		t.Fatalf("no-org row = %+v ok=%v", got, ok)
	}

	// An expired row is invisible and is removed by the next insert.
	expired := ssoHash("state-expired")
	if err := store.Put(ctx, SSOState{StateHash: expired, Slug: "fryto", Purpose: ssoPurposeSignIn, ReturnTo: "/", ExpiresAt: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get(ctx, expired); ok {
		t.Fatal("an expired state was returned")
	}
	if err := store.Put(ctx, SSOState{StateHash: ssoHash("state-three"), Slug: "fryto", Purpose: ssoPurposeSignIn, ReturnTo: "/", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM identity.sso_states WHERE state_hash = $1`, expired).Scan(&count); err != nil || count != 0 {
		t.Fatalf("expired row count = %d err=%v", count, err)
	}

	if err := store.Delete(ctx, hash); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get(ctx, hash); ok {
		t.Fatal("a deleted state was returned")
	}
	if err := store.Delete(ctx, hash); err != nil {
		t.Fatalf("deleting a missing state = %v", err)
	}
}

func TestSSOStateRejectsUnknownPurpose(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	err := NewPostgresSSOStore(db).Put(context.Background(), SSOState{StateHash: ssoHash("x"), Slug: "fryto", Purpose: "steal", ReturnTo: "/", ExpiresAt: time.Now().Add(time.Minute)})
	if err == nil {
		t.Fatal("an unknown purpose was stored")
	}
}

// noopProvisioner stands in for the organization provisioning an accepted
// invitation runs first; the database already holds the system roles.
type noopProvisioner struct{}

func (noopProvisioner) ProvisionOrg(context.Context, uuid.UUID) error { return nil }

func TestGoogleInviteSignInGrantsRoleToTokenSubject(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	orgID := testutil.OrgID
	if err := SyncSystemRoles(context.Background(), db, orgID); err != nil {
		t.Fatal(err)
	}
	complete := ssoAnswer{status: 200, body: `{"access_token":"` + testToken + `","refresh_token":"` + testRefresh + `","expires_at":"2030-01-01T00:00:00Z","org_id":"` + orgID.String() + `","invite_id":"inv-google-1","role":"admin","return_to":"/"}`}
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/auth/google/start":    {status: 200, body: `{"authorization_url":"` + testAuthURL + `","state":"` + testState + `"}`},
		"/api/v1/auth/google/complete": complete,
	}, true)
	fixture.handler.States = NewPostgresSSOStore(db)
	fixture.handler.Access = NewPostgresAccessStore(db)
	fixture.handler.Provisioner = noopProvisioner{}
	fixture.handler.Authenticator.Verifier = ssoTestVerifier{subject: "sub-google-invitee"}
	fixture.handler.Tenants = func(context.Context, string) (SSOTenant, error) {
		return SSOTenant{OrgID: orgID}, nil
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	fixture.handler.Register(app.Group("/api/v1"))
	fixture.app = app

	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok-secret"}`, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("start = %d", response.StatusCode)
	}
	cookie := ssoCookieNamed(response, ssoCookie)
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
	if response.Header.Get(fiber.HeaderLocation) != "/" {
		t.Fatalf("finish location = %q", response.Header.Get(fiber.HeaderLocation))
	}
	roles, err := NewPostgresAccessStore(db).Roles(tenancy.WithOrg(context.Background(), orgID), "sub-google-invitee")
	if err != nil {
		t.Fatal(err)
	}
	granted := false
	for _, role := range roles {
		if role == RoleAdmin {
			granted = true
		}
	}
	if !granted {
		t.Fatalf("roles = %v; want admin granted to the token subject; logs: %s", roles, fixture.logs.String())
	}
}
