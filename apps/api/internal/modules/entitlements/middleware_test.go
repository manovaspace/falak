package entitlements_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// fakeSubscriptionStates returns a fixed state or error and counts its calls.
type fakeSubscriptionStates struct {
	state entitlements.SubscriptionState
	err   error
	calls int
}

func (f *fakeSubscriptionStates) SubscriptionState(context.Context, uuid.UUID) (entitlements.SubscriptionState, error) {
	f.calls++
	return f.state, f.err
}

// writableApp serves every method on /items through the write gate. The org is
// placed on the request context the way the authenticator does before the gate.
func writableApp(states entitlements.SubscriptionStates, orgID uuid.UUID) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(tenancy.WithOrg(c.Context(), orgID))
		return c.Next()
	})
	app.Use("/api/v1/items", entitlements.RequireWritableSubscription(states))
	app.All("/api/v1/items", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	return app
}

func gateRequest(t *testing.T, app *fiber.App, method string) (int, map[string]any) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(method, "/api/v1/items", strings.NewReader("")))
	if err != nil {
		t.Fatalf("%s request: %v", method, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	// Fiber's plain-text errors are not JSON; body stays nil for them.
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return resp.StatusCode, body
}

func TestRequireWritableSubscriptionReadsNeverLookUp(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		fake := &fakeSubscriptionStates{state: entitlements.StateSuspended}
		app := writableApp(fake, uuid.New())
		status, _ := gateRequest(t, app, method)
		if status != http.StatusOK {
			t.Fatalf("%s on suspended org = %d, want 200", method, status)
		}
		if fake.calls != 0 {
			t.Fatalf("%s looked up the subscription %d times, want 0", method, fake.calls)
		}
	}
}

func TestRequireWritableSubscriptionAllowsActiveAndTrialWrites(t *testing.T) {
	for _, state := range []entitlements.SubscriptionState{entitlements.StateActive, entitlements.StateTrial} {
		fake := &fakeSubscriptionStates{state: state}
		status, _ := gateRequest(t, writableApp(fake, uuid.New()), http.MethodPost)
		if status != http.StatusOK {
			t.Fatalf("POST with %q = %d, want 200", state, status)
		}
		if fake.calls != 1 {
			t.Fatalf("POST with %q looked up %d times, want 1", state, fake.calls)
		}
	}
}

func TestRequireWritableSubscriptionRefusesSuspendedWrites(t *testing.T) {
	fake := &fakeSubscriptionStates{state: entitlements.StateSuspended}
	status, body := gateRequest(t, writableApp(fake, uuid.New()), http.MethodPost)
	if status != http.StatusForbidden {
		t.Fatalf("POST with suspended = %d, want 403", status)
	}
	if body["error"] != "subscription_suspended" {
		t.Fatalf("error = %v, want subscription_suspended", body["error"])
	}
	if details, _ := body["details"].(map[string]any); details["subscription_state"] != "suspended" {
		t.Fatalf("details = %v, want subscription_state suspended", body["details"])
	}
}

func TestRequireWritableSubscriptionRefusesExpiredWrites(t *testing.T) {
	fake := &fakeSubscriptionStates{state: entitlements.StateExpired}
	status, body := gateRequest(t, writableApp(fake, uuid.New()), http.MethodPut)
	if status != http.StatusForbidden {
		t.Fatalf("PUT with expired = %d, want 403", status)
	}
	if body["error"] != "subscription_expired" {
		t.Fatalf("error = %v, want subscription_expired", body["error"])
	}
	if details, _ := body["details"].(map[string]any); details["subscription_state"] != "expired" {
		t.Fatalf("details = %v, want subscription_state expired", body["details"])
	}
}

func TestRequireWritableSubscriptionLookupErrorIsServerError(t *testing.T) {
	fake := &fakeSubscriptionStates{err: errors.New("database down")}
	status, _ := gateRequest(t, writableApp(fake, uuid.New()), http.MethodPost)
	if status != http.StatusInternalServerError {
		t.Fatalf("POST with lookup error = %d, want 500", status)
	}
}

func TestRequireWritableSubscriptionNilStatesIsPermissive(t *testing.T) {
	status, _ := gateRequest(t, writableApp(nil, uuid.New()), http.MethodPost)
	if status != http.StatusOK {
		t.Fatalf("POST with nil states = %d, want 200", status)
	}
}
