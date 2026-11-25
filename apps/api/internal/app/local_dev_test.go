package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
)

func TestNewObjectStore_DisabledWhenS3EndpointEmpty(t *testing.T) {
	store, err := newObjectStore(context.Background(), ModeAll, config.Config{})
	if err != nil {
		t.Fatalf("newObjectStore(ModeAll) err = %v", err)
	}
	if store == nil {
		t.Fatal("newObjectStore(ModeAll) returned nil store")
	}
	const wantErr = "object storage not configured in local dev"
	if err := store.Ping(context.Background()); err == nil || err.Error() != wantErr {
		t.Fatalf("Ping() err = %v, want %q", err, wantErr)
	}
	if err := store.Put(context.Background(), "k", strings.NewReader("v"), 1, "text/plain"); err == nil || err.Error() != wantErr {
		t.Fatalf("Put() err = %v, want %q", err, wantErr)
	}
	if _, err := store.Get(context.Background(), "k"); err == nil || err.Error() != wantErr {
		t.Fatalf("Get() err = %v, want %q", err, wantErr)
	}
	if err := store.Delete(context.Background(), "k"); err == nil || err.Error() != wantErr {
		t.Fatalf("Delete() err = %v, want %q", err, wantErr)
	}

	identityStore, err := newObjectStore(context.Background(), ModeIdentity, config.Config{})
	if err != nil {
		t.Fatalf("newObjectStore(ModeIdentity) err = %v", err)
	}
	if identityStore != nil {
		t.Fatalf("newObjectStore(ModeIdentity) = %v, want nil", identityStore)
	}
}

func TestRouterLocalMode_HealthzAndProtectedRoutesWithUnreachableJWKS(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("PORT", "10101")
	t.Setenv("ORBIT_AUTH_GATEWAY_URL", "http://localhost:10001")
	t.Setenv("ORBIT_JWKS_URL", "http://127.0.0.1:0/unreachable-jwks")
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "local")
	t.Setenv("S3_ENDPOINT", "")
	t.Setenv("S3_ACCESS_KEY_ID", "")
	t.Setenv("S3_SECRET_ACCESS_KEY", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load() err = %v", err)
	}
	store, err := newObjectStore(context.Background(), ModeAll, cfg)
	if err != nil {
		t.Fatalf("newObjectStore() err = %v", err)
	}

	router := NewRouter(ModeAll, RouterConfig{}, httpapi.RouteDependencies{
		Authenticator: identity.Authenticator{Verifier: cfg.JWTVerifier},
		ObjectStore:   store,
	})

	healthResp, err := router.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if err != nil {
		t.Fatalf("GET /healthz err = %v", err)
	}
	if healthResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", healthResp.StatusCode)
	}

	unauthResp, err := router.Test(httptest.NewRequest(http.MethodGet, "/api/v1/expenses", nil))
	if err != nil {
		t.Fatalf("GET /api/v1/expenses (unauth) err = %v", err)
	}
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/expenses (unauth) status = %d, want 401", unauthResp.StatusCode)
	}

	bearerReq := httptest.NewRequest(http.MethodGet, "/api/v1/expenses", nil)
	bearerReq.Header.Set("Authorization", "Bearer invalid.jwt.token")
	bearerResp, err := router.Test(bearerReq)
	if err != nil {
		t.Fatalf("GET /api/v1/expenses (bearer) err = %v", err)
	}
	if bearerResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/expenses (bearer) status = %d, want 401", bearerResp.StatusCode)
	}
}
