package config

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func setRequiredEnvs(t *testing.T) {
	t.Helper()
	envs := map[string]string{
		"DATABASE_URL":           "postgres://user:pass@localhost:5432/db",
		"PORT":                   "8080",
		"ORBIT_AUTH_GATEWAY_URL": "http://localhost:8000",
		"S3_ENDPOINT":            "http://localhost:9000",
		"S3_REGION":              "us-east-1",
		"S3_BUCKET":              "receipts",
		"S3_ACCESS_KEY_ID":       "minio",
		"S3_SECRET_ACCESS_KEY":   "miniopass",
		"ORBIT_JWKS_URL":         "http://127.0.0.1:0/unreachable-jwks",
		"DEPLOYMENT_ENVIRONMENT": "development",
	}

	for k, v := range envs {
		t.Setenv(k, v)
	}
}

// startJWKSServer serves a generated Orbit key set document and returns its URL.
func startJWKSServer(t *testing.T) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	keySet := orbittoken.KeySet{"orbit-test-1": &key.PublicKey}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(server.Close)

	return server.URL
}

func TestLoad_JWKSFailsInDevelopment(t *testing.T) {
	setRequiredEnvs(t)

	_, err := Load()
	if err == nil {
		t.Fatal("expected Load() to fail in development when JWKS is unreachable")
	}
	if !strings.Contains(err.Error(), "fetch Orbit JWKS") {
		t.Fatalf("expected error to mention fetching the Orbit JWKS, got: %v", err)
	}
}

func TestLoad_JWKSFailsWhenDeploymentUnset(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected Load() to fail when DEPLOYMENT_ENVIRONMENT is unset and JWKS is unreachable")
	}
	if !strings.Contains(err.Error(), "fetch Orbit JWKS") {
		t.Fatalf("expected error to mention fetching the Orbit JWKS, got: %v", err)
	}
}

func TestLoad_JWKSSucceedsWithReachableEndpoint(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected Load() to succeed with a reachable JWKS endpoint, got: %v", err)
	}
	if cfg.JWTVerifier == nil {
		t.Fatal("expected JWTVerifier to be initialized")
	}
}

func TestLoad_IdentityDefaultsToInProcess(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IdentityMode != "inproc" || cfg.IdentityURL != "" || cfg.IdentityInternalToken != "" {
		t.Fatalf("identity config = %+v", cfg)
	}
}

func TestLoad_HTTPIdentityRequiresURLAndToken(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("IDENTITY_MODE", "http")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "IDENTITY_URL and IDENTITY_INTERNAL_TOKEN") {
		t.Fatalf("error = %v, want a missing identity endpoint error", err)
	}

	t.Setenv("IDENTITY_URL", "http://identity:10108/")
	t.Setenv("IDENTITY_INTERNAL_TOKEN", "test-internal-value")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IdentityMode != "http" || cfg.IdentityURL != "http://identity:10108" || cfg.IdentityInternalToken != "test-internal-value" {
		t.Fatalf("identity config = %+v", cfg)
	}
}

func TestLoadWithoutObjectStorage_DoesNotRequireS3(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	for _, name := range []string{"S3_ENDPOINT", "S3_BUCKET", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY"} {
		t.Setenv(name, "")
	}

	if _, err := Load(); err == nil {
		t.Fatal("Load must still require the object-storage settings")
	}
	if _, err := LoadWithoutObjectStorage(); err != nil {
		t.Fatalf("LoadWithoutObjectStorage failed: %v", err)
	}
}

func TestLoad_JWKSFailsInProduction(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "production")
	t.Setenv("S3_ENDPOINT", "https://s3.example.com")
	t.Setenv("ORBIT_JWKS_URL", "https://auth.example.com/.well-known/jwks.json")

	_, err := Load()
	if err == nil {
		t.Fatal("expected Load() to fail in production when JWKS is unreachable")
	}
}

func TestLoad_TenancyDefaultsToNoFallback(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_ORG_ID", "")
	t.Setenv("TENANCY_FALLBACK", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultOrgID != uuid.Nil {
		t.Fatalf("DefaultOrgID = %s, want no built-in default organization", cfg.DefaultOrgID)
	}
	if cfg.TenancyFallback {
		t.Fatal("TenancyFallback = true, want the release default off")
	}
}

func TestLoad_TenancyOverrides(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	orgID := "2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01"
	t.Setenv("DEFAULT_ORG_ID", orgID)
	t.Setenv("TENANCY_FALLBACK", "off")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultOrgID.String() != orgID {
		t.Fatalf("DefaultOrgID = %s, want %s", cfg.DefaultOrgID, orgID)
	}
	if cfg.TenancyFallback {
		t.Fatal("TenancyFallback = true, want false")
	}
}

func TestLoad_FallbackOnRequiresDefaultOrg(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_ORG_ID", "")
	t.Setenv("TENANCY_FALLBACK", "on")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "TENANCY_FALLBACK=on requires DEFAULT_ORG_ID") {
		t.Fatalf("Load() err = %v, want TENANCY_FALLBACK=on requires DEFAULT_ORG_ID", err)
	}

	t.Setenv("DEFAULT_ORG_ID", "2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.TenancyFallback {
		t.Fatal("TenancyFallback = false, want on")
	}
}

func TestOrganizationIDFromEnv(t *testing.T) {
	t.Setenv("DEFAULT_ORG_ID", "")
	if id, err := OrganizationIDFromEnv(); err != nil || id != uuid.Nil {
		t.Fatalf("unset = %s, %v; want uuid.Nil and no error", id, err)
	}
	if _, err := RequiredOrganizationIDFromEnv(); err == nil {
		t.Fatal("RequiredOrganizationIDFromEnv accepted an unset DEFAULT_ORG_ID")
	}
	t.Setenv("DEFAULT_ORG_ID", "not-a-uuid")
	if _, err := OrganizationIDFromEnv(); err == nil {
		t.Fatal("OrganizationIDFromEnv accepted a malformed id")
	}
	t.Setenv("DEFAULT_ORG_ID", "00000000-0000-0000-0000-000000000000")
	if _, err := OrganizationIDFromEnv(); err == nil {
		t.Fatal("OrganizationIDFromEnv accepted the nil UUID")
	}
	t.Setenv("DEFAULT_ORG_ID", "2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	if id, err := RequiredOrganizationIDFromEnv(); err != nil || id.String() != "2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01" {
		t.Fatalf("set = %s, %v", id, err)
	}
}

func TestLoad_BusDefaultsToInproc(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("BUS_TRANSPORT", "")
	t.Setenv("BUS_NATS_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BusTransport != "inproc" || cfg.BusNATSURL != "" {
		t.Fatalf("bus config = %q %q, want inproc with no URL", cfg.BusTransport, cfg.BusNATSURL)
	}
}

func TestLoad_NATSRequiresURL(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("BUS_TRANSPORT", "nats")
	t.Setenv("BUS_NATS_URL", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "BUS_NATS_URL is required") {
		t.Fatalf("error = %v, want a missing BUS_NATS_URL error", err)
	}

	t.Setenv("BUS_NATS_URL", "nats://localhost:10422")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BusTransport != "nats" || cfg.BusNATSURL != "nats://localhost:10422" {
		t.Fatalf("bus config = %q %q", cfg.BusTransport, cfg.BusNATSURL)
	}
}

func TestLoad_BusRejectsUnknownTransport(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("BUS_TRANSPORT", "carrier-pigeon")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "BUS_TRANSPORT must be inproc or nats") {
		t.Fatalf("error = %v, want a BUS_TRANSPORT validation error", err)
	}
}

func TestLoad_DefaultModulesDefaultsToInventoryAndFinance(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_MODULES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.DefaultModules) != 2 || cfg.DefaultModules[0] != "inventory" || cfg.DefaultModules[1] != "finance" {
		t.Fatalf("DefaultModules = %v, want [inventory finance]", cfg.DefaultModules)
	}
}

func TestLoad_DefaultModulesRejectsUnknownName(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_MODULES", "inventory,reports")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "unknown module") {
		t.Fatalf("error = %v, want an unknown module error", err)
	}
}

func TestLoad_DefaultModulesDeduplicates(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_MODULES", " inventory , finance ,inventory ")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.DefaultModules) != 2 {
		t.Fatalf("DefaultModules = %v, want two distinct modules", cfg.DefaultModules)
	}
}

func TestLoad_DefaultPlanDefaultsToPilot(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_PLAN", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultPlan != "pilot" {
		t.Fatalf("DefaultPlan = %q, want pilot", cfg.DefaultPlan)
	}
}

func TestLoad_DefaultPlanReadsTheConfiguredKey(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_PLAN", " lite ")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultPlan != "lite" {
		t.Fatalf("DefaultPlan = %q, want lite", cfg.DefaultPlan)
	}
}

func TestLoad_DefaultPlanRejectsMalformedKey(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_PLAN", "Pilot Plan")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DEFAULT_PLAN") {
		t.Fatalf("error = %v, want a DEFAULT_PLAN error", err)
	}
}

func TestLoad_TenancyRejectsInvalidValues(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEFAULT_ORG_ID", "not-a-uuid")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DEFAULT_ORG_ID must be a UUID") {
		t.Fatalf("error = %v, want a DEFAULT_ORG_ID validation error", err)
	}

	t.Setenv("DEFAULT_ORG_ID", "")
	t.Setenv("TENANCY_FALLBACK", "sometimes")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "TENANCY_FALLBACK must be on or off") {
		t.Fatalf("error = %v, want a TENANCY_FALLBACK validation error", err)
	}
}

func TestDBPoolFromEnv(t *testing.T) {
	tests := []struct {
		name     string
		open     string
		idle     string
		wantOpen int
		wantIdle int
		wantErr  string
	}{
		{name: "unset", wantOpen: 20, wantIdle: 5},
		{name: "blank counts as unset", open: " ", idle: "", wantOpen: 20, wantIdle: 5},
		{name: "valid values", open: "50", idle: "10", wantOpen: 50, wantIdle: 10},
		{name: "idle defaults to 5 when open is small", open: "3", wantOpen: 3, wantIdle: 3},
		{name: "idle zero", open: "20", idle: "0", wantOpen: 20, wantIdle: 0},
		{name: "open zero", open: "0", wantErr: "DB_MAX_OPEN_CONNS must be between 1 and 200"},
		{name: "open 201", open: "201", wantErr: "DB_MAX_OPEN_CONNS must be between 1 and 200"},
		{name: "open not a number", open: "many", wantErr: "DB_MAX_OPEN_CONNS must be between 1 and 200"},
		{name: "idle greater than open", open: "10", idle: "11", wantErr: "DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS"},
		{name: "idle negative", idle: "-1", wantErr: "DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS"},
		{name: "idle not a number", idle: "x", wantErr: "DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DB_MAX_OPEN_CONNS", tt.open)
			t.Setenv("DB_MAX_IDLE_CONNS", tt.idle)
			open, idle, err := DBPoolFromEnv()
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if open != tt.wantOpen || idle != tt.wantIdle {
				t.Fatalf("got open=%d idle=%d, want open=%d idle=%d", open, idle, tt.wantOpen, tt.wantIdle)
			}
		})
	}
}

func TestLoad_LocalAllowsMissingS3(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "LOCAL")

	t.Run("all S3 credentials empty", func(t *testing.T) {
		for _, name := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY"} {
			t.Setenv(name, "")
		}
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() failed in local mode with missing S3: %v", err)
		}
		if cfg.S3Endpoint != "" {
			t.Fatalf("S3Endpoint = %q, want empty", cfg.S3Endpoint)
		}
	})

	t.Run("endpoint set without keys still disables S3", func(t *testing.T) {
		t.Setenv("S3_ENDPOINT", "http://localhost:9000")
		t.Setenv("S3_ACCESS_KEY_ID", "")
		t.Setenv("S3_SECRET_ACCESS_KEY", "")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() failed in local mode with partial S3: %v", err)
		}
		if cfg.S3Endpoint != "" {
			t.Fatalf("S3Endpoint = %q, want empty when S3 keys are missing", cfg.S3Endpoint)
		}
	})
}

func TestLoad_DevelopmentAndProductionRequireS3(t *testing.T) {
	for _, env := range []string{"development", "production"} {
		t.Run(env, func(t *testing.T) {
			setRequiredEnvs(t)
			t.Setenv("DEPLOYMENT_ENVIRONMENT", env)
			t.Setenv("ORBIT_JWKS_URL", startJWKSServer(t))
			for _, name := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY"} {
				t.Setenv(name, "")
			}
			if _, err := Load(); err == nil {
				t.Fatalf("Load() must fail in %s when S3 is missing", env)
			}
		})
	}
}

func TestLoad_LocalAllowsUnreachableJWKS(t *testing.T) {
	setRequiredEnvs(t)
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "local")
	for _, name := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY"} {
		t.Setenv(name, "")
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed in local mode with unreachable JWKS: %v", err)
	}
	if cfg.JWTVerifier == nil {
		t.Fatal("JWTVerifier must be non-nil fail-closed verifier in local mode")
	}
	if _, err := cfg.JWTVerifier.ParseAccessToken("not.a.token"); err == nil {
		t.Fatal("ParseAccessToken must fail closed when JWKS is unreachable")
	}
}

func TestLoad_LocalLazyJWKSVerifierRecoversWhenEndpointStarts(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	token, err := orbittoken.SignAccessToken(key, "orbit-test-1", "sub-1", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("sign access token: %v", err)
	}

	var ready atomic.Bool
	keySet := orbittoken.KeySet{"orbit-test-1": &key.PublicKey}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !ready.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	defer server.Close()

	setRequiredEnvs(t)
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "local")
	t.Setenv("ORBIT_JWKS_URL", server.URL)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed in local mode: %v", err)
	}
	if _, err := cfg.JWTVerifier.ParseAccessToken(token); err == nil {
		t.Fatal("ParseAccessToken must fail closed while JWKS returns 503")
	}

	ready.Store(true)
	claims, err := cfg.JWTVerifier.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken failed after JWKS became reachable: %v", err)
	}
	if claims.Subject != "sub-1" {
		t.Fatalf("Subject = %q, want sub-1", claims.Subject)
	}
}

func TestRateFeedFromEnv_DefaultsAndOverrides(t *testing.T) {
	t.Setenv("RATE_FEED_SOURCE", "")
	t.Setenv("RATE_FEED_INTERVAL", "")
	t.Setenv("RATE_FEED_TGJU_URL", "")
	source, interval, tgjuURL, err := RateFeedFromEnv()
	if err != nil {
		t.Fatalf("default RateFeedFromEnv: %v", err)
	}
	if source != "tgju" || interval != 30*time.Minute || tgjuURL != "https://call1.tgju.org/ajax.json" {
		t.Fatalf("unexpected defaults: source=%q interval=%v url=%q", source, interval, tgjuURL)
	}

	t.Setenv("RATE_FEED_SOURCE", "off")
	t.Setenv("RATE_FEED_INTERVAL", "5m")
	source, interval, _, err = RateFeedFromEnv()
	if err != nil {
		t.Fatalf("off RateFeedFromEnv: %v", err)
	}
	if source != "off" || interval != 5*time.Minute {
		t.Fatalf("unexpected off overrides: source=%q interval=%v", source, interval)
	}

	t.Setenv("RATE_FEED_SOURCE", "tgju")
	t.Setenv("RATE_FEED_INTERVAL", "4m")
	if _, _, _, err := RateFeedFromEnv(); err == nil {
		t.Fatal("expected error for RATE_FEED_INTERVAL < 5m")
	}

	t.Setenv("RATE_FEED_INTERVAL", "30m")
	t.Setenv("RATE_FEED_SOURCE", "unknown")
	if _, _, _, err := RateFeedFromEnv(); err == nil {
		t.Fatal("expected error for unknown RATE_FEED_SOURCE")
	}

	t.Setenv("RATE_FEED_SOURCE", "tgju")
	t.Setenv("RATE_FEED_TGJU_URL", "not-a-url")
	if _, _, _, err := RateFeedFromEnv(); err == nil {
		t.Fatal("expected error for invalid RATE_FEED_TGJU_URL")
	}
}
