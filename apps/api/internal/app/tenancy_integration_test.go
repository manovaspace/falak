package app_test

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

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type staticRoles []authorization.Role

func (s staticRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return s, nil
}

// TestTenancyContextReachesTransactions proves the request middleware and the
// transaction helper agree on one organization: with a claim it is the claim,
// without a claim the configured fallback applies, and without fallback the
// request is refused before any handler runs.
func TestTenancyContextReachesTransactions(t *testing.T) {
	db := testutil.OpenPostgres(t)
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
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	claimOrg := uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	withOrg, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", "tenancy-user", claimOrg.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	withoutOrg, err := orbittoken.SignAccessToken(key, "test-key", "tenancy-user", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	authenticator := identity.Authenticator{
		Verifier:    verifier,
		Repository:  identity.Repository{Roles: staticRoles{identity.RoleAdmin}},
		Evaluator:   evaluator,
		FallbackOrg: testutil.OrgID,
	}
	probe := func(t *testing.T, auth identity.Authenticator, token string) (*http.Response, string) {
		t.Helper()
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		app.Get("/probe", auth.Middleware(""), func(c fiber.Ctx) error {
			tx, err := database.BeginTx(c.Context(), db, nil)
			if err != nil {
				return err
			}
			defer func() { _ = tx.Rollback() }()
			var org string
			if err := tx.QueryRowContext(c.Context(), `SELECT current_setting('app.org_id', true)`).Scan(&org); err != nil {
				return err
			}
			return c.SendString(org)
		})
		request := httptest.NewRequest(http.MethodGet, "/probe", nil)
		request.Header.Set("Authorization", "Bearer "+token)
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

	t.Run("org claim reaches the transaction", func(t *testing.T) {
		response, body := probe(t, authenticator, withOrg)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		if body != claimOrg.String() {
			t.Fatalf("app.org_id = %q, want %q", body, claimOrg)
		}
	})

	t.Run("fallback keeps tokens without a claim working", func(t *testing.T) {
		response, body := probe(t, authenticator, withoutOrg)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, body = %s", response.StatusCode, body)
		}
		if body != testutil.OrgID.String() {
			t.Fatalf("app.org_id = %q, want fallback %q", body, testutil.OrgID)
		}
	})

	t.Run("fallback off rejects a token without a claim", func(t *testing.T) {
		required := authenticator
		required.RequireOrgClaim = true
		response, body := probe(t, required, withoutOrg)
		if response.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403, body = %s", response.StatusCode, body)
		}
		if !strings.Contains(body, "org_required") {
			t.Fatalf("body = %q, want org_required", body)
		}
	})

	t.Run("no configured fallback rejects a token without a claim", func(t *testing.T) {
		unconfigured := authenticator
		unconfigured.FallbackOrg = uuid.Nil
		response, body := probe(t, unconfigured, withoutOrg)
		if response.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 and never a default tenant, body = %s", response.StatusCode, body)
		}
		if !strings.Contains(body, "org_required") {
			t.Fatalf("body = %q, want org_required", body)
		}
	})
}
