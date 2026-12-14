package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// countingVerifier wraps the remote verifier and counts token parses.
type countingVerifier struct {
	inner  *orbittoken.RemoteVerifier
	parses atomic.Int32
}

func (v *countingVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	v.parses.Add(1)
	return v.inner.ParseAccessToken(raw)
}

// countingProvisioning counts provisioning checks.
type countingProvisioning struct {
	orgs   provisioningOrgs
	checks atomic.Int32
}

func (p *countingProvisioning) Provisioned(ctx context.Context, orgID uuid.UUID) (bool, error) {
	p.checks.Add(1)
	return p.orgs.Provisioned(ctx, orgID)
}

type authOnceFixture struct {
	key      *rsa.PrivateKey
	verifier *countingVerifier
}

func newAuthOnceFixture(t *testing.T) authOnceFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwksServer.Close)
	remote, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return authOnceFixture{key: key, verifier: &countingVerifier{inner: remote}}
}

func (f authOnceFixture) token(t *testing.T, subject string) string {
	t.Helper()
	token, err := orbittoken.SignAccessTokenWithOrg(f.key, "test-key", subject, testutil.OrgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// newAuthOnceApp mounts the module-prefix pass and one route pass, the shape
// RegisterInventory and RegisterPeople produce.
func newAuthOnceApp(auth Authenticator) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use("/x", auth.Middleware(""))
	app.Get("/x", auth.Middleware(PermUsersStaffManage), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	return app
}

func authOnceGet(t *testing.T, app *fiber.App, token string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode, string(body)
}

// TestAuthenticatorAuthenticatesOncePerRequest proves one request runs token
// parsing and provisioning once across the module pass and the route pass, and
// that the route pass still allows an admin who holds its permission.
func TestAuthenticatorAuthenticatesOncePerRequest(t *testing.T) {
	fixture := newAuthOnceFixture(t)
	provisioning := &countingProvisioning{orgs: provisioningOrgs{testutil.OrgID: true}}
	auth := Authenticator{
		Verifier:     fixture.verifier,
		Repository:   Repository{Roles: staticRoles{RoleAdmin}},
		Authorizer:   mustMemAuthorizer(t, "subject", RoleAdmin),
		Provisioning: provisioning,
	}
	app := newAuthOnceApp(auth)

	status, body := authOnceGet(t, app, fixture.token(t, "subject"))
	if status != fiber.StatusNoContent {
		t.Fatalf("status = %d, body = %s, want 204", status, body)
	}
	if got := fixture.verifier.parses.Load(); got != 1 {
		t.Fatalf("ParseAccessToken calls = %d, want 1", got)
	}
	if got := provisioning.checks.Load(); got != 1 {
		t.Fatalf("Provisioned calls = %d, want 1", got)
	}
}

// TestAuthenticatorReusedPassKeepsItsPermissionCheck proves the route pass
// reuses the authenticated subject but still enforces its own permission: a
// supervisor passes the module pass (no permission) and gets 403 forbidden on
// the route pass.
func TestAuthenticatorReusedPassKeepsItsPermissionCheck(t *testing.T) {
	fixture := newAuthOnceFixture(t)
	provisioning := &countingProvisioning{orgs: provisioningOrgs{testutil.OrgID: true}}
	auth := Authenticator{
		Verifier:     fixture.verifier,
		Repository:   Repository{Roles: staticRoles{RoleSupervisor}},
		Authorizer:   mustMemAuthorizer(t, "subject", RoleSupervisor),
		Provisioning: provisioning,
	}
	app := newAuthOnceApp(auth)

	status, body := authOnceGet(t, app, fixture.token(t, "subject"))
	if status != fiber.StatusForbidden {
		t.Fatalf("status = %d, body = %s, want 403", status, body)
	}
	if !strings.Contains(body, `"error":"forbidden"`) {
		t.Fatalf("body = %s, want forbidden", body)
	}
	if got := fixture.verifier.parses.Load(); got != 1 {
		t.Fatalf("ParseAccessToken calls = %d, want 1", got)
	}
	if got := provisioning.checks.Load(); got != 1 {
		t.Fatalf("Provisioned calls = %d, want 1", got)
	}
}

// TestAuthenticatorAuthenticationDoesNotLeakBetweenRequests proves each request
// parses its own token, and that a later request without a bearer header still
// answers 401 instead of reusing the earlier request's result.
func TestAuthenticatorAuthenticationDoesNotLeakBetweenRequests(t *testing.T) {
	fixture := newAuthOnceFixture(t)
	provisioning := &countingProvisioning{orgs: provisioningOrgs{testutil.OrgID: true}}
	auth := Authenticator{
		Verifier:     fixture.verifier,
		Repository:   Repository{Roles: staticRoles{RoleAdmin}},
		Authorizer:   mustMemAuthorizer(t, "subject", RoleAdmin),
		Provisioning: provisioning,
	}
	app := newAuthOnceApp(auth)

	for i := 1; i <= 2; i++ {
		status, body := authOnceGet(t, app, fixture.token(t, "subject"))
		if status != fiber.StatusNoContent {
			t.Fatalf("request %d status = %d, body = %s, want 204", i, status, body)
		}
		if got := fixture.verifier.parses.Load(); got != int32(i) {
			t.Fatalf("after request %d ParseAccessToken calls = %d, want %d", i, got, i)
		}
		if got := provisioning.checks.Load(); got != int32(i) {
			t.Fatalf("after request %d Provisioned calls = %d, want %d", i, got, i)
		}
	}

	status, body := authOnceGet(t, app, "")
	if status != fiber.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, body = %s, want 401", status, body)
	}
	if !strings.Contains(body, `"error":"authentication_required"`) {
		t.Fatalf("unauthenticated body = %s, want authentication_required", body)
	}
	if got := fixture.verifier.parses.Load(); got != 2 {
		t.Fatalf("ParseAccessToken calls after unauthenticated request = %d, want 2", got)
	}
}

func mustMemAuthorizer(t *testing.T, subject string, roles ...authorization.Role) authorization.Authorizer {
	t.Helper()
	store := memstore.New()
	orgID := testutil.OrgID.String()
	store.SetRoles(orgID, SystemRoles())
	assignments := make([]authorization.Assignment, 0, len(roles))
	for _, r := range roles {
		assignments = append(assignments, authorization.Assignment{
			OrgID:   orgID,
			Subject: subject,
			RoleKey: string(r),
		})
	}
	store.SetAssignments(orgID, subject, assignments)
	authz, err := NewAuthorizer(store)
	if err != nil {
		t.Fatal(err)
	}
	return authz
}
