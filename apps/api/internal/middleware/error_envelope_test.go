package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func errorEnvelopeApp(handler fiber.Handler) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	app.Get("/boom", handler)
	return app
}

func serveError(t *testing.T, app *fiber.App, path string) (int, ErrorResponse, string) {
	t.Helper()
	response, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope ErrorResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode envelope %q: %v", raw, err)
	}
	return response.StatusCode, envelope, string(raw)
}

func TestErrorHandlerHidesInternalErrors(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error {
		return errors.New("pq: secret table detail")
	})

	status, envelope, raw := serveError(t, app, "/boom")
	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
	if envelope.Message != "internal server error" {
		t.Fatalf("message = %q, want internal server error", envelope.Message)
	}
	if strings.Contains(raw, "secret") {
		t.Fatalf("body leaks internal detail: %s", raw)
	}
	if envelope.StatusCode != 500 || envelope.Error != "internal_error" || envelope.RequestID == "" {
		t.Fatalf("envelope = %+v", envelope)
	}
}

func TestErrorHandlerKeepsFiberErrorMessage(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error {
		return fiber.NewError(409, "conflict here")
	})

	status, envelope, _ := serveError(t, app, "/boom")
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409", status)
	}
	if envelope.StatusCode != 409 || envelope.Message != "conflict here" {
		t.Fatalf("envelope = %+v", envelope)
	}
}

func TestErrorHandlerUnwrapsWrappedFiberError(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error {
		return fmt.Errorf("x: %w", fiber.NewError(400, "bad"))
	})

	status, envelope, _ := serveError(t, app, "/boom")
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
	if envelope.StatusCode != 400 || envelope.Message != "bad" {
		t.Fatalf("envelope = %+v", envelope)
	}
}

func TestErrorHandlerUnknownRouteKeepsCannotMessage(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error { return nil })

	status, envelope, _ := serveError(t, app, "/nope")
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", status)
	}
	if envelope.Message != "Cannot GET /nope" {
		t.Fatalf("message = %q, want Cannot GET /nope", envelope.Message)
	}
}

func TestRespondErrorStandardEnvelope(t *testing.T) {
	app := fiber.New()
	app.Get("/forbidden", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusForbidden, "custom_forbidden", "you shall not pass")
	})

	req := httptest.NewRequest(http.MethodGet, "/forbidden", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	headerReqID := resp.Header.Get("X-Request-ID")
	if headerReqID == "" {
		t.Fatal("X-Request-ID header is missing")
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope ErrorResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode envelope %q: %v", raw, err)
	}

	if envelope.StatusCode != fiber.StatusForbidden {
		t.Fatalf("envelope.StatusCode = %d, want 403", envelope.StatusCode)
	}
	if envelope.Error != "custom_forbidden" {
		t.Fatalf("envelope.Error = %q, want custom_forbidden", envelope.Error)
	}
	if envelope.Message != "you shall not pass" {
		t.Fatalf("envelope.Message = %q, want you shall not pass", envelope.Message)
	}
	if envelope.RequestID != headerReqID {
		t.Fatalf("envelope.RequestID = %q, want %q", envelope.RequestID, headerReqID)
	}
	if envelope.Timestamp == "" {
		t.Fatal("envelope.Timestamp is empty")
	}
	if envelope.Module != "" {
		t.Fatalf("envelope.Module = %q, want empty", envelope.Module)
	}
	if envelope.Details != nil {
		t.Fatalf("envelope.Details = %+v, want nil", envelope.Details)
	}
	if strings.Contains(string(raw), `"module"`) {
		t.Fatalf("raw JSON contains module: %s", raw)
	}
	if strings.Contains(string(raw), `"details"`) {
		t.Fatalf("raw JSON contains details: %s", raw)
	}
}

func TestRespondErrorWithModule(t *testing.T) {
	app := fiber.New()
	app.Get("/module", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusForbidden, "module_not_enabled", "module is not enabled for this organization", fiber.Map{"module": "inventory"})
	})

	req := httptest.NewRequest(http.MethodGet, "/module", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope ErrorResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode envelope %q: %v", raw, err)
	}

	if envelope.Error != "module_not_enabled" || envelope.Module != "inventory" {
		t.Fatalf("envelope = %+v, want module_not_enabled with inventory", envelope)
	}
	if envelope.Details != nil {
		t.Fatalf("envelope.Details = %+v, want nil", envelope.Details)
	}
	if !strings.Contains(string(raw), `"module":"inventory"`) {
		t.Fatalf("raw JSON does not contain module: %s", raw)
	}
	if strings.Contains(string(raw), `"details"`) {
		t.Fatalf("raw JSON contains details: %s", raw)
	}
}

func TestRespondErrorWithDetails(t *testing.T) {
	app := fiber.New()
	app.Get("/details", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusBadRequest, "invalid_input", "validation failed", fiber.Map{"field": "name", "reason": "required"})
	})

	req := httptest.NewRequest(http.MethodGet, "/details", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope ErrorResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode envelope %q: %v", raw, err)
	}

	if envelope.Details == nil || envelope.Details["field"] != "name" || envelope.Details["reason"] != "required" {
		t.Fatalf("envelope.Details = %+v, want field and reason", envelope.Details)
	}
	if envelope.Module != "" {
		t.Fatalf("envelope.Module = %q, want empty", envelope.Module)
	}
	if strings.Contains(string(raw), `"module"`) {
		t.Fatalf("raw JSON contains module: %s", raw)
	}
}

func TestRespondErrorPreservesExistingRequestID(t *testing.T) {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("requestId", "preset-id-12345")
		return c.Next()
	})
	app.Get("/test", func(c fiber.Ctx) error {
		return RespondError(c, fiber.StatusBadRequest, "bad", "bad")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if got := resp.Header.Get("X-Request-ID"); got != "preset-id-12345" {
		t.Fatalf("header X-Request-ID = %q, want preset-id-12345", got)
	}
	var envelope ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.RequestID != "preset-id-12345" {
		t.Fatalf("envelope.RequestID = %q, want preset-id-12345", envelope.RequestID)
	}
}

func TestRespondFailureRendersCodedRefusals(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	app.Get("/coded", func(c fiber.Ctx) error {
		return RespondFailure(c, fmt.Errorf("wrapped: %w", &Failure{Status: fiber.StatusConflict, Code: "role_in_use", Message: "role is still assigned"}))
	})
	app.Get("/plain", func(c fiber.Ctx) error {
		return RespondFailure(c, fiber.NewError(fiber.StatusTeapot, "kept as is"))
	})

	status, envelope, _ := serveError(t, app, "/coded")
	if status != fiber.StatusConflict || envelope.Error != "role_in_use" || envelope.Message != "role is still assigned" {
		t.Fatalf("coded = %d %+v, want 409 role_in_use", status, envelope)
	}
	status, envelope, _ = serveError(t, app, "/plain")
	if status != fiber.StatusTeapot || envelope.Error != "request_failed" || envelope.Message != "kept as is" {
		t.Fatalf("plain = %d %+v, want the fiber error unchanged", status, envelope)
	}
}

func TestErrorHandlerRendersAPIErrCode(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error {
		return apierr.New(409, apierr.Conflict, "x")
	})

	status, envelope, _ := serveError(t, app, "/boom")
	if status != 409 || envelope.StatusCode != 409 || envelope.Error != "conflict" || envelope.Message != "x" {
		t.Fatalf("status = %d envelope = %+v, want 409 conflict x", status, envelope)
	}
}

func TestErrorHandlerUnknownErrorIsInternalError(t *testing.T) {
	app := errorEnvelopeApp(func(c fiber.Ctx) error {
		return errors.New("pq: secret table detail")
	})

	status, envelope, raw := serveError(t, app, "/boom")
	if status != 500 || envelope.StatusCode != 500 || envelope.Error != "internal_error" || envelope.Message != "internal server error" {
		t.Fatalf("status = %d envelope = %+v, want 500 internal_error with generic message", status, envelope)
	}
	if strings.Contains(raw, "secret") {
		t.Fatalf("body leaks internal detail: %s", raw)
	}
}
