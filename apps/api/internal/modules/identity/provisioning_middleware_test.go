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
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type provisioningOrgs map[uuid.UUID]bool

func (p provisioningOrgs) Provisioned(_ context.Context, orgID uuid.UUID) (bool, error) {
	return p[orgID], nil
}

// TestAuthenticatorGatesUnprovisionedOrganizations proves the gate runs after
// tenancy resolution and before the permission check: an unprovisioned claim
// answers 403 org_not_provisioned, a provisioned claim and the tenancy fallback
// proceed.
func TestAuthenticatorGatesUnprovisionedOrganizations(t *testing.T) {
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
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	provisionedOrg := uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	unprovisionedOrg := uuid.New()
	authenticator := Authenticator{
		Verifier:        verifier,
		Repository:      Repository{Roles: staticRoles{authorization.Role(RoleAdmin)}},
		FallbackOrg:     testutil.OrgID,
		Provisioning:    provisioningOrgs{provisionedOrg: true, testutil.OrgID: true},
		RequireOrgClaim: false,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/protected", authenticator.Middleware(""), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	withOrg := func(subject string, orgID uuid.UUID) string {
		t.Helper()
		token, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", subject, orgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	withoutOrg := func(subject string) string {
		t.Helper()
		token, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	request := func(token string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return response
	}

	unprovisioned := request(withOrg("subject", unprovisionedOrg))
	body, err := io.ReadAll(unprovisioned.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = unprovisioned.Body.Close()
	if unprovisioned.StatusCode != fiber.StatusForbidden {
		t.Fatalf("unprovisioned status = %d, body = %s", unprovisioned.StatusCode, body)
	}
	if !strings.Contains(string(body), `"error":"org_not_provisioned"`) {
		t.Fatalf("unprovisioned body = %s, want org_not_provisioned", body)
	}

	provisioned := request(withOrg("subject", provisionedOrg))
	_ = provisioned.Body.Close()
	if provisioned.StatusCode != fiber.StatusNoContent {
		t.Fatalf("provisioned status = %d, want 204", provisioned.StatusCode)
	}

	fallback := request(withoutOrg("subject"))
	_ = fallback.Body.Close()
	if fallback.StatusCode != fiber.StatusNoContent {
		t.Fatalf("fallback status = %d, want 204", fallback.StatusCode)
	}
}

// staticRoles is the narrow role reader the authenticator tests use. It is
// declared here so the provisioning test does not depend on a database.
type staticRoles []authorization.Role

func (s staticRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return s, nil
}
