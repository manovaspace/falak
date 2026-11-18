package versioning

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestGetCurrentIdentityDefaults(t *testing.T) {
	t.Setenv("API_VERSION", "")
	_ = os.Unsetenv("API_VERSION")
	t.Setenv("BUILD_ID", "")
	_ = os.Unsetenv("BUILD_ID")
	t.Setenv("BUILD_TIME", "")
	_ = os.Unsetenv("BUILD_TIME")
	t.Setenv("NODE_ENV", "")
	_ = os.Unsetenv("NODE_ENV")
	t.Setenv("DEPLOY_ENV", "")
	_ = os.Unsetenv("DEPLOY_ENV")

	id := GetCurrentIdentity()
	if id.Service != "api" {
		t.Errorf("expected service 'api', got '%s'", id.Service)
	}
	if id.Version != "0.0.0-dev" {
		t.Errorf("expected version '0.0.0-dev', got '%s'", id.Version)
	}
	if id.BuildID != "local" {
		t.Errorf("expected buildId 'local', got '%s'", id.BuildID)
	}
	if id.ContractVersion != "v1" {
		t.Errorf("expected contractVersion 'v1', got '%s'", id.ContractVersion)
	}
	if id.Environment != "development" {
		t.Errorf("expected environment 'development', got '%s'", id.Environment)
	}
}

func TestGetCurrentIdentityWithEnv(t *testing.T) {
	t.Setenv("API_VERSION", "2.1.0")
	t.Setenv("BUILD_ID", "sha-abc123")
	t.Setenv("BUILD_TIME", "2026-09-17T00:00:00Z")
	t.Setenv("DEPLOY_ENV", "production")

	id := GetCurrentIdentity()
	if id.Version != "2.1.0" {
		t.Errorf("expected version '2.1.0', got '%s'", id.Version)
	}
	if id.BuildID != "sha-abc123" {
		t.Errorf("expected buildId 'sha-abc123', got '%s'", id.BuildID)
	}
	if id.BuiltAt != "2026-09-17T00:00:00Z" {
		t.Errorf("expected builtAt '2026-09-17T00:00:00Z', got '%s'", id.BuiltAt)
	}
	if id.Environment != "production" {
		t.Errorf("expected environment 'production', got '%s'", id.Environment)
	}
}

func TestGetCurrentIdentityUsesLinkedBuildValues(t *testing.T) {
	t.Setenv("API_VERSION", "")
	_ = os.Unsetenv("API_VERSION")
	t.Setenv("BUILD_ID", "")
	_ = os.Unsetenv("BUILD_ID")
	t.Setenv("BUILD_TIME", "")
	_ = os.Unsetenv("BUILD_TIME")

	oldVersion, oldCommit, oldTimestamp := releaseVersion, buildCommit, buildTimestamp
	t.Cleanup(func() {
		releaseVersion, buildCommit, buildTimestamp = oldVersion, oldCommit, oldTimestamp
	})
	releaseVersion = "9.9.9"
	buildCommit = "abc1234"
	buildTimestamp = "2026-11-13T10:00:00Z"

	id := GetCurrentIdentity()
	if id.Version != "9.9.9" {
		t.Errorf("expected version '9.9.9', got '%s'", id.Version)
	}
	if id.BuildID != "abc1234" {
		t.Errorf("expected buildId 'abc1234', got '%s'", id.BuildID)
	}
	if id.BuiltAt != "2026-11-13T10:00:00Z" {
		t.Errorf("expected builtAt '2026-11-13T10:00:00Z', got '%s'", id.BuiltAt)
	}
}

func TestMiddlewareAndEndpoint(t *testing.T) {
	identity := VersionIdentity{
		Service:         "api",
		Version:         "1.2.3",
		BuildID:         "build-99",
		BuiltAt:         "2026-09-17T00:00:00Z",
		Environment:     "staging",
		ContractVersion: "v1",
	}

	app := fiber.New()
	app.Use(Middleware(identity))
	RegisterRoutes(app, identity)

	req := httptest.NewRequest("GET", "/api/v1/meta/version", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	if apiVer := resp.Header.Get("X-API-Version"); apiVer != "1.2.3" {
		t.Errorf("expected X-API-Version '1.2.3', got '%s'", apiVer)
	}
	if buildID := resp.Header.Get("X-Build-Id"); buildID != "build-99" {
		t.Errorf("expected X-Build-Id 'build-99', got '%s'", buildID)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}

	var parsed VersionIdentity
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if parsed.Version != "1.2.3" || parsed.BuildID != "build-99" {
		t.Errorf("mismatched payload: %+v", parsed)
	}
}
