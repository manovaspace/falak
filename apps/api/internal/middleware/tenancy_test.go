package middleware_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/middleware"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

var (
	claimOrg    = uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	fallbackOrg = uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")
)

func tenancyApp(opts ...tenancy.Option) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/probe", func(c fiber.Ctx) error {
		claims := orbittoken.AccessClaims{Subject: "user-1"}
		if c.Get("X-Test-Claim-Org") != "" {
			claims.OrgID = c.Get("X-Test-Claim-Org")
		}
		if err := middleware.RequireOrg(c, claims, opts...); err != nil {
			return err
		}
		org, _ := tenancy.OrgFrom(c.Context())
		return c.SendString(org.String())
	})
	return app
}

func probe(t *testing.T, app *fiber.App, claimOrg string) (*http.Response, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/probe", nil)
	if claimOrg != "" {
		request.Header.Set("X-Test-Claim-Org", claimOrg)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	return response, string(body)
}

func TestRequireOrgUsesClaim(t *testing.T) {
	response, body := probe(t, tenancyApp(tenancy.WithFallbackOrg(fallbackOrg)), claimOrg.String())
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if body != claimOrg.String() {
		t.Fatalf("org = %q, want %q", body, claimOrg)
	}
}

func TestRequireOrgFallsBackWithoutClaim(t *testing.T) {
	response, body := probe(t, tenancyApp(tenancy.WithFallbackOrg(fallbackOrg)), "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if body != fallbackOrg.String() {
		t.Fatalf("org = %q, want fallback %q", body, fallbackOrg)
	}
}

func TestRequireOrgRejectsMissingClaimWithoutFallback(t *testing.T) {
	response, body := probe(t, tenancyApp(), "")
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.StatusCode)
	}
	if !strings.Contains(body, "org_required") {
		t.Fatalf("body = %q, want org_required", body)
	}
}

func TestRequireOrgRejectsMalformedClaimEvenWithFallback(t *testing.T) {
	response, body := probe(t, tenancyApp(tenancy.WithFallbackOrg(fallbackOrg)), "not-a-uuid")
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.StatusCode)
	}
	if !strings.Contains(body, "invalid_org") {
		t.Fatalf("body = %q, want invalid_org", body)
	}
}
