package config

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
