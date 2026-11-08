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
	if envelope.StatusCode != 500 || envelope.Error != "API_ERROR" || envelope.RequestID == "" {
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
