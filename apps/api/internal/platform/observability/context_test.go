package observability_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	fiberobservability "github.com/manovaspace/falak/apps/api/internal/platform/observability"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

// staticRoles is the narrow role reader the authenticator needs in this test.
type staticRoles []authorization.Role

func (s staticRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return s, nil
}

// captureStdout points os.Stdout at a temp file for the duration of the test so
// the configured Orbit logger's JSON lines can be inspected.
func captureStdout(t *testing.T) *os.File {
	t.Helper()
	original := os.Stdout
	file, err := os.CreateTemp(t.TempDir(), "stdout-*.log")
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = file
	t.Cleanup(func() {
		os.Stdout = original
		_ = file.Close()
	})
	return file
}

func logEntries(t *testing.T, path string) []map[string]any {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

func findEntry(entries []map[string]any, body string) map[string]any {
	for _, entry := range entries {
		if entry["body"] == body {
			return entry
		}
	}
	return nil
}

// TestRequestLogCarriesTenantAndSubjectOnlyInRequest exercises the real
// authenticator behind the request middleware: org_id and the opaque subject
// are on the completed-request log line, while a line logged with no request
// context carries neither.
func TestRequestLogCarriesTenantAndSubjectOnlyInRequest(t *testing.T) {
	stdout := captureStdout(t)

	if err := orbit.Configure(orbit.Config{
		ServiceName:    "falak-test",
		ServiceVersion: "test",
		Environment:    "test",
		Exporter:       orbit.ExporterConsole,
	}); err != nil {
		t.Fatal(err)
	}
	fiberobservability.RegisterContextAttrs()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	orgID := uuid.MustParse("2c8c9e44-5d42-4e38-9c8f-4f7b6efc8a01")
	const subject = "opaque-subject-1"
	token, err := orbittoken.SignAccessTokenWithOrg(key, "test-key", subject, orgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	authenticator := identity.Authenticator{
		Verifier:    verifier,
		Repository:  identity.Repository{Roles: staticRoles{identity.RoleStaff}},
		FallbackOrg: orgID,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use(fiberobservability.Middleware(context.Background()))
	app.Get("/probe", authenticator.Middleware(""), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/probe", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("probe status = %d, want 204", response.StatusCode)
	}

	// No request context: the registration must contribute nothing.
	orbit.Logger().Info("outside request")

	if err := orbit.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	entries := logEntries(t, stdout.Name())

	requestEntry := findEntry(entries, "HTTP request completed")
	if requestEntry == nil {
		t.Fatal("completed request log line not captured")
	}
	attrs, _ := requestEntry["attributes"].(map[string]any)
	if attrs["org_id"] != orgID.String() {
		t.Fatalf("request org_id = %#v, want %q", attrs["org_id"], orgID)
	}
	if attrs["subject"] != subject {
		t.Fatalf("request subject = %#v, want %q", attrs["subject"], subject)
	}

	outsideEntry := findEntry(entries, "outside request")
	if outsideEntry == nil {
		t.Fatal("outside-request log line not captured")
	}
	outsideAttrs, _ := outsideEntry["attributes"].(map[string]any)
	if _, ok := outsideAttrs["org_id"]; ok {
		t.Fatalf("outside request org_id = %#v, want absent", outsideAttrs["org_id"])
	}
	if _, ok := outsideAttrs["subject"]; ok {
		t.Fatalf("outside request subject = %#v, want absent", outsideAttrs["subject"])
	}
}

func TestRequestLogCarriesErrorCodeOnClientConflict(t *testing.T) {
	stdout := captureStdout(t)

	if err := orbit.Configure(orbit.Config{
		ServiceName:    "falak-test",
		ServiceVersion: "test",
		Environment:    "test",
		Exporter:       orbit.ExporterConsole,
	}); err != nil {
		t.Fatal(err)
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use(fiberobservability.Middleware(context.Background()))
	app.Post("/conflict", func(fiber.Ctx) error {
		return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, "conflict details")
	})

	request := httptest.NewRequest(http.MethodPost, "/conflict", nil)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want 409", response.StatusCode)
	}

	if err := orbit.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	entries := logEntries(t, stdout.Name())
	requestEntry := findEntry(entries, "HTTP request completed")
	if requestEntry == nil {
		t.Fatal("completed request log line not captured")
	}
	attrs, _ := requestEntry["attributes"].(map[string]any)
	if attrs["error_code"] != string(apierr.PaymentIdempotencyKeyConflict) {
		t.Fatalf("request error_code = %#v, want %q", attrs["error_code"], apierr.PaymentIdempotencyKeyConflict)
	}
}
