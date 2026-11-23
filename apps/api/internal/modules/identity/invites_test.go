package identity

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

const (
	invitePreviewPathTest   = "/api/v1/public/invites/preview"
	invitePhoneCodePathTest = "/api/v1/public/invites/phone-code"
	inviteSignupPathTest    = "/api/v1/public/invites/accept"
	inviteSignedPathTest    = "/api/v1/invites/accept"
)

// inviteProxyApp mounts the invitation proxies with the real authenticator, so
// the bearer check runs as in production. It returns the key that signs the
// caller's access tokens. trustProxy applies the TRUST_PRIVATE_PROXIES settings.
func inviteProxyApp(t *testing.T, gatewayURL string, trustProxy bool) (*fiber.App, *rsa.PrivateKey) {
	t.Helper()
	return inviteProxyAppWith(t, gatewayURL, trustProxy, nil)
}

// inviteProxyAppWith is inviteProxyApp with the handler fields a test needs
// (store, provisioner, logger) set by configure.
func inviteProxyAppWith(t *testing.T, gatewayURL string, trustProxy bool, configure func(*InvitesHandler)) (*fiber.App, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"invite-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	config := fiber.Config{ErrorHandler: middleware.ErrorHandler}
	if trustProxy {
		config.TrustProxy = true
		config.TrustProxyConfig = fiber.TrustProxyConfig{Private: true, Loopback: true}
		config.ProxyHeader = fiber.HeaderXForwardedFor
		config.EnableIPValidation = true
	}
	app := fiber.New(config)
	handler := InvitesHandler{
		GatewayURL:    gatewayURL,
		Client:        &http.Client{Timeout: 5 * time.Second},
		Authenticator: Authenticator{Verifier: verifier},
	}
	if configure != nil {
		configure(&handler)
	}
	handler.Register(app.Group("/api/v1"))
	return app, key
}

func inviteSignedToken(t *testing.T, key *rsa.PrivateKey, subject string) string {
	t.Helper()
	token, err := orbittoken.SignAccessToken(key, "invite-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// inviteCall sends one JSON POST and returns the status, the headers and the body.
func inviteCall(t *testing.T, app *fiber.App, path, body, bearer string, headers map[string]string) (int, http.Header, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	if bearer != "" {
		request.Header.Set(fiber.HeaderAuthorization, "Bearer "+bearer)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, response.Header, string(raw)
}

// inviteErrorMessage decodes the {"error": ...} envelope the proxies answer with.
func inviteErrorMessage(t *testing.T, raw string) string {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		t.Fatalf("body %q is not JSON: %v", raw, err)
	}
	message, _ := envelope["error"].(string)
	if len(envelope) != 1 || message == "" {
		t.Fatalf("body %q, want exactly one error string", raw)
	}
	return message
}

type inviteRoute struct {
	name, path, body string
	signed           bool
}

func inviteRoutes() []inviteRoute {
	return []inviteRoute{
		{name: "preview", path: invitePreviewPathTest, body: `{"token":"tok-route-preview"}`},
		{name: "signup accept", path: inviteSignupPathTest, body: `{"token":"tok-route-signup","password":"long-enough-1","display_name":"Ali"}`},
		{name: "signed accept", path: inviteSignedPathTest, body: `{"token":"tok-route-signed"}`, signed: true},
		{name: "phone code", path: invitePhoneCodePathTest, body: `{"token":"tok-route-code"}`},
	}
}

func TestInviteProxiesForwardTheRequestBodyUnchanged(t *testing.T) {
	cases := []struct {
		route      inviteRoute
		upstream   int
		reply      string
		wantStatus int
	}{
		{route: inviteRoutes()[0], upstream: http.StatusOK, reply: `{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","org_name":"Fryto","org_slug":"fryto","role":"member","expires_at":"2026-11-20T00:00:00Z"}`, wantStatus: http.StatusOK},
		{route: inviteRoutes()[1], upstream: http.StatusCreated, reply: `{"user_id":"3f6c1d7e-0000-4000-8000-000000000001","org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f"}`, wantStatus: http.StatusCreated},
		{route: inviteRoutes()[2], upstream: http.StatusOK, reply: `{"invite":{"id":"inv-9","org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","status":"accepted"}}`, wantStatus: http.StatusOK},
		{route: inviteRoutes()[3], upstream: http.StatusOK, reply: `{"expires_at":"2026-11-23T10:01:00Z"}`, wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.route.name, func(t *testing.T) {
			gateway, server := newMemberGateway(t)
			gateway.reply("POST "+tc.route.path, tc.upstream, tc.reply)
			app, key := inviteProxyApp(t, server.URL, false)
			bearer := ""
			if tc.route.signed {
				bearer = inviteSignedToken(t, key, "invitee-sub")
			}
			// A body with spaces and key order must reach the gateway byte for byte.
			body := strings.Replace(tc.route.body, ":", " : ", 1)
			status, headers, raw := inviteCall(t, app, tc.route.path, body, bearer, nil)
			if status != tc.wantStatus {
				t.Fatalf("status = %d body %s, want %d", status, raw, tc.wantStatus)
			}
			if raw != tc.reply {
				t.Fatalf("body = %s, want the gateway body unchanged %s", raw, tc.reply)
			}
			if got := headers.Get(fiber.HeaderContentType); !strings.HasPrefix(got, fiber.MIMEApplicationJSON) {
				t.Fatalf("content type = %q, want application/json", got)
			}
			if got := headers.Get(fiber.HeaderCacheControl); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
			recorded := gateway.last(t)
			if recorded.Method != http.MethodPost || recorded.Path != tc.route.path {
				t.Fatalf("gateway request = %s %s, want POST %s", recorded.Method, recorded.Path, tc.route.path)
			}
			if recorded.Body != body {
				t.Fatalf("gateway body = %q, want the request body unchanged %q", recorded.Body, body)
			}
		})
	}
}

func TestInviteProxiesPassClientErrorsThrough(t *testing.T) {
	cases := []struct {
		name     string
		route    inviteRoute
		upstream int
		message  string
	}{
		{name: "preview not found", route: inviteRoutes()[0], upstream: http.StatusNotFound, message: "invite not found"},
		{name: "preview rate limited", route: inviteRoutes()[0], upstream: http.StatusTooManyRequests, message: "rate limit exceeded"},
		{name: "signup account exists", route: inviteRoutes()[1], upstream: http.StatusConflict, message: "account_exists"},
		{name: "signup rate limited", route: inviteRoutes()[1], upstream: http.StatusTooManyRequests, message: "rate limit exceeded"},
		{name: "signup disabled", route: inviteRoutes()[1], upstream: http.StatusForbidden, message: "invite sign-up is disabled"},
		{name: "signed not found", route: inviteRoutes()[2], upstream: http.StatusNotFound, message: "invite not found"},
		{name: "signed rate limited", route: inviteRoutes()[2], upstream: http.StatusTooManyRequests, message: "rate limit exceeded"},
		{name: "phone code rate limited", route: inviteRoutes()[3], upstream: http.StatusTooManyRequests, message: "rate limit exceeded"},
		{name: "phone code not available", route: inviteRoutes()[3], upstream: http.StatusConflict, message: "phone codes are not available"},
		{name: "phone code invite not found", route: inviteRoutes()[3], upstream: http.StatusNotFound, message: "invite not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway, server := newMemberGateway(t)
			gateway.reply("POST "+tc.route.path, tc.upstream, `{"error":"`+tc.message+`"}`)
			app, key := inviteProxyApp(t, server.URL, false)
			bearer := ""
			if tc.route.signed {
				bearer = inviteSignedToken(t, key, "invitee-sub")
			}
			status, headers, raw := inviteCall(t, app, tc.route.path, tc.route.body, bearer, nil)
			if status != tc.upstream {
				t.Fatalf("status = %d body %s, want %d", status, raw, tc.upstream)
			}
			if got := inviteErrorMessage(t, raw); got != tc.message {
				t.Fatalf("error = %q, want %q", got, tc.message)
			}
			if got := headers.Get(fiber.HeaderCacheControl); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

// TestSignupAcceptForwardsPhoneCodeUntouched proves the sign-up accept relays
// phone_code to the gateway exactly as the client sent it, and relays the
// gateway's code refusals with their messages.
func TestSignupAcceptForwardsPhoneCodeUntouched(t *testing.T) {
	const body = `{"token":"tok-phone-accept","password":"long-enough-1","display_name":"Ali","phone_code":"482913"}`
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignupPathTest, http.StatusCreated, `{"user_id":"u-1","org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f"}`)
	app, _ := inviteProxyApp(t, server.URL, false)

	status, _, raw := inviteCall(t, app, inviteSignupPathTest, body, "", nil)
	if status != http.StatusCreated {
		t.Fatalf("status = %d body %s, want 201", status, raw)
	}
	if recorded := gateway.last(t); recorded.Body != body {
		t.Fatalf("gateway body = %q, want the phone_code request unchanged %q", recorded.Body, body)
	}

	for _, message := range []string{"the code is wrong or expired", "phone_code is required"} {
		gateway.reply("POST "+inviteSignupPathTest, http.StatusBadRequest, `{"error":"`+message+`"}`)
		status, _, raw := inviteCall(t, app, inviteSignupPathTest, body, "", nil)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d body %s, want the relayed 400", status, raw)
		}
		if got := inviteErrorMessage(t, raw); got != message {
			t.Fatalf("error = %q, want %q", got, message)
		}
	}
}

func TestInviteProxiesReplaceUnexpectedClientErrorBodies(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, http.StatusNotFound, `<html>internal detail sql: no rows</html>`)
	app, _ := inviteProxyApp(t, server.URL, false)

	status, _, raw := inviteCall(t, app, invitePreviewPathTest, `{"token":"tok-odd-body"}`, "", nil)
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", status)
	}
	if got := inviteErrorMessage(t, raw); got != "invite not found" {
		t.Fatalf("error = %q, want the fixed 404 message", got)
	}
	if strings.Contains(raw, "sql") || strings.Contains(raw, "internal detail") {
		t.Fatalf("gateway detail leaked: %s", raw)
	}
}

func TestInviteProxiesMapUpstreamFailuresTo502(t *testing.T) {
	for _, route := range inviteRoutes() {
		for _, upstream := range []int{http.StatusInternalServerError, http.StatusServiceUnavailable} {
			t.Run(route.name, func(t *testing.T) {
				gateway, server := newMemberGateway(t)
				gateway.reply("POST "+route.path, upstream, `{"error":"database connection reset secret"}`)
				app, key := inviteProxyApp(t, server.URL, false)
				bearer := ""
				if route.signed {
					bearer = inviteSignedToken(t, key, "invitee-sub")
				}
				status, _, raw := inviteCall(t, app, route.path, route.body, bearer, nil)
				if status != http.StatusBadGateway {
					t.Fatalf("status = %d body %s, want 502", status, raw)
				}
				if raw != `{"error":"upstream error"}` {
					t.Fatalf("body = %s, want the fixed upstream error", raw)
				}
			})
		}
	}

	t.Run("gateway unreachable", func(t *testing.T) {
		down := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		downURL := down.URL
		down.Close()
		app, _ := inviteProxyApp(t, downURL, false)

		status, _, raw := inviteCall(t, app, invitePreviewPathTest, `{"token":"tok-down"}`, "", nil)
		if status != http.StatusBadGateway || raw != `{"error":"upstream error"}` {
			t.Fatalf("status = %d body %s, want 502 upstream error", status, raw)
		}
	})
}

func TestInviteProxiesNeverLogTheToken(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	// A control line proves the capture works, so the final check is not vacuous.
	slog.Info("control line before the invitation calls")

	const inviteToken = "sample-token-for-testing"
	const accessToken = "sample-bearer-for-testing"
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, http.StatusNotFound, `{"error":"invite not found"}`)
	gateway.reply("POST "+inviteSignupPathTest, http.StatusConflict, `{"error":"account_exists"}`)
	gateway.reply("POST "+inviteSignedPathTest, http.StatusInternalServerError, `{"error":"failed"}`)
	app, _ := inviteProxyApp(t, server.URL, false)

	inviteCall(t, app, invitePreviewPathTest, `{"token":"`+inviteToken+`"}`, "", nil)
	inviteCall(t, app, inviteSignupPathTest, `{"token":"`+inviteToken+`","password":"long-enough-1","display_name":"Ali"}`, "", nil)
	inviteCall(t, app, inviteSignedPathTest, `{"token":"`+inviteToken+`"}`, accessToken, nil)
	if !strings.Contains(logs.String(), "control line before the invitation calls") {
		t.Fatalf("the log capture missed the control line: %s", logs.String())
	}
	if strings.Contains(logs.String(), inviteToken) || strings.Contains(logs.String(), accessToken) {
		t.Fatalf("a token reached the logs: %s", logs.String())
	}
}

func TestSignedInAcceptNeedsABearerToken(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignedPathTest, http.StatusOK, `{"invite":{"id":"inv-1"}}`)
	app, _ := inviteProxyApp(t, server.URL, false)

	for _, header := range []string{"", "Basic dXNlcjpwYXNz", "Bearer   "} {
		request := httptest.NewRequest(http.MethodPost, inviteSignedPathTest, bytes.NewBufferString(`{"token":"tok-no-bearer"}`))
		request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		if header != "" {
			request.Header.Set(fiber.HeaderAuthorization, header)
		}
		response, err := app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("Authorization %q: status = %d, want 401", header, response.StatusCode)
		}
	}
	if gateway.count() != 0 {
		t.Fatalf("gateway calls = %d, want 0 without a bearer token", gateway.count())
	}
}

func TestSignedInAcceptAcceptsATokenWithoutAnOrgClaim(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+inviteSignedPathTest, http.StatusOK, `{"invite":{"id":"inv-2","org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","status":"accepted"}}`)
	app, key := inviteProxyApp(t, server.URL, false)
	// SignAccessToken omits the org claim: an invitee with no organization yet.
	token := inviteSignedToken(t, key, "invitee-without-org")

	status, _, raw := inviteCall(t, app, inviteSignedPathTest, `{"token":"tok-no-org"}`, token, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200 for a token without an org claim", status, raw)
	}
	if recorded := gateway.last(t); recorded.Authorization != "Bearer "+token {
		t.Fatalf("gateway Authorization = %q, want the caller's bearer token forwarded", recorded.Authorization)
	}
}

func TestPublicInviteRoutesForwardNoCredentials(t *testing.T) {
	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, http.StatusNotFound, `{"error":"invite not found"}`)
	gateway.reply("POST "+inviteSignupPathTest, http.StatusConflict, `{"error":"account_exists"}`)
	gateway.reply("POST "+invitePhoneCodePathTest, http.StatusOK, `{"expires_at":"2026-11-23T10:01:00Z"}`)
	app, key := inviteProxyApp(t, server.URL, false)
	token := inviteSignedToken(t, key, "someone-signed-in")

	for _, path := range []string{invitePreviewPathTest, invitePhoneCodePathTest, inviteSignupPathTest} {
		inviteCall(t, app, path, `{"token":"tok-public","password":"long-enough-1","display_name":"Ali"}`, token, nil)
		if recorded := gateway.last(t); recorded.Authorization != "" {
			t.Fatalf("%s forwarded Authorization %q, want none on a public route", path, recorded.Authorization)
		}
	}
}

func TestInviteProxiesForwardTheResolvedClientIP(t *testing.T) {
	t.Run("untrusted peer forwards the peer address", func(t *testing.T) {
		gateway, server := newMemberGateway(t)
		gateway.reply("POST "+invitePreviewPathTest, http.StatusNotFound, `{"error":"invite not found"}`)
		app, _ := inviteProxyApp(t, server.URL, false)

		inviteCall(t, app, invitePreviewPathTest, `{"token":"tok-xff"}`, "", map[string]string{fiber.HeaderXForwardedFor: "6.6.6.6"})
		// app.Test uses a 0.0.0.0 peer and TRUST_PRIVATE_PROXIES is off.
		if got := gateway.last(t).ForwardedFor; got != "0.0.0.0" {
			t.Fatalf("gateway X-Forwarded-For = %q, want 0.0.0.0", got)
		}
	})

	t.Run("trusted peer forwards one resolved client address", func(t *testing.T) {
		gateway, server := newMemberGateway(t)
		gateway.reply("POST "+inviteSignupPathTest, http.StatusConflict, `{"error":"account_exists"}`)
		app, _ := inviteProxyApp(t, server.URL, true)
		baseURL := loopbackServer(t, app)

		status := postOverHTTP(t, baseURL, inviteSignupPathTest, `{"token":"tok-xff-trusted","password":"long-enough-1","display_name":"Ali"}`, "203.0.113.10")
		if status != http.StatusConflict {
			t.Fatalf("status = %d, want the relayed 409", status)
		}
		if got := gateway.last(t).ForwardedFor; got != "203.0.113.10" {
			t.Fatalf("gateway X-Forwarded-For = %q, want exactly the resolved client", got)
		}
	})
}
