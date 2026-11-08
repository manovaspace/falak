package identity

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// logoutGateway records gateway calls made by logout and answers each path
// with a configured status.
type logoutGateway struct {
	mu            sync.Mutex
	calls         []logoutCall
	revokeStatus  int
	refreshStatus int
}

type logoutCall struct {
	path  string
	token string
}

func (g *logoutGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)
	g.mu.Lock()
	g.calls = append(g.calls, logoutCall{path: r.URL.Path, token: payload.RefreshToken})
	status := g.revokeStatus
	if r.URL.Path == "/api/v1/auth/token/refresh" {
		status = g.refreshStatus
	}
	g.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if status == http.StatusOK {
		_, _ = io.WriteString(w, `{"access_token":"rotated-access","refresh_token":"rotated-refresh","expires_at":"2026-11-02T11:00:00Z"}`)
		return
	}
	w.WriteHeader(status)
	if status >= 400 {
		_, _ = io.WriteString(w, `{"error":"upstream failed"}`)
	}
}

func (g *logoutGateway) recorded() []logoutCall {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]logoutCall(nil), g.calls...)
}

func logoutRequest(t *testing.T, app *fiber.App, cookie string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	if cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func logoutSetCookies(response *http.Response) string {
	return strings.Join(response.Header.Values("Set-Cookie"), ";")
}

func assertRefreshCookieCleared(t *testing.T, response *http.Response) {
	t.Helper()
	cookies := logoutSetCookies(response)
	if !strings.Contains(cookies, "falak_refresh=;") {
		t.Fatalf("Set-Cookie = %q, want the refresh cookie cleared", cookies)
	}
	if strings.Contains(cookies, "rotated-refresh") {
		t.Fatalf("Set-Cookie = %q leaks the rotated refresh token", cookies)
	}
}

func newLogoutApp(t *testing.T, gateway *logoutGateway) *fiber.App {
	t.Helper()
	server := httptest.NewServer(gateway)
	t.Cleanup(server.Close)
	app, _ := orgAuthApp(t, server.URL, false)
	return app
}

func TestLogoutRevokesThroughRevokeRoute(t *testing.T) {
	gateway := &logoutGateway{revokeStatus: http.StatusNoContent, refreshStatus: http.StatusOK}
	app := newLogoutApp(t, gateway)

	response := logoutRequest(t, app, "falak_refresh=logout-token")
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
	calls := gateway.recorded()
	if len(calls) != 1 || calls[0].path != "/api/v1/auth/token/revoke" || calls[0].token != "logout-token" {
		t.Fatalf("gateway calls = %+v, want exactly one revoke of logout-token", calls)
	}
	assertRefreshCookieCleared(t, response)
}

func TestLogoutFallsBackToRotationWhenGatewayLacksRevoke(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusMethodNotAllowed} {
		gateway := &logoutGateway{revokeStatus: status, refreshStatus: http.StatusOK}
		app := newLogoutApp(t, gateway)

		response := logoutRequest(t, app, "falak_refresh=logout-token")
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("revoke %d: status = %d, want 204", status, response.StatusCode)
		}
		calls := gateway.recorded()
		if len(calls) != 2 ||
			calls[0].path != "/api/v1/auth/token/revoke" ||
			calls[1].path != "/api/v1/auth/token/refresh" ||
			calls[1].token != "logout-token" {
			t.Fatalf("revoke %d: gateway calls = %+v, want revoke then refresh of logout-token", status, calls)
		}
		assertRefreshCookieCleared(t, response)
	}
}

func TestLogoutServerErrorDoesNotRotate(t *testing.T) {
	gateway := &logoutGateway{revokeStatus: http.StatusInternalServerError, refreshStatus: http.StatusOK}
	app := newLogoutApp(t, gateway)

	response := logoutRequest(t, app, "falak_refresh=logout-token")
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
	calls := gateway.recorded()
	if len(calls) != 1 || calls[0].path != "/api/v1/auth/token/revoke" {
		t.Fatalf("gateway calls = %+v, want exactly one revoke and no refresh", calls)
	}
	assertRefreshCookieCleared(t, response)
}

func TestLogoutWithoutCookieMakesNoGatewayCall(t *testing.T) {
	gateway := &logoutGateway{revokeStatus: http.StatusNoContent, refreshStatus: http.StatusOK}
	app := newLogoutApp(t, gateway)

	response := logoutRequest(t, app, "")
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
	if calls := gateway.recorded(); len(calls) != 0 {
		t.Fatalf("gateway calls = %+v, want none without a cookie", calls)
	}
}
