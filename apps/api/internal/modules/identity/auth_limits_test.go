package identity

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
)

// limitGateway is a fake Orbit Auth gateway. It answers sign-in and OTP calls
// with the status and body given, and counts how many calls reached it.
type limitGateway struct {
	server *httptest.Server
	hits   atomic.Int64
}

func newLimitGateway(t *testing.T, status int, body string) *limitGateway {
	t.Helper()
	gateway := &limitGateway{}
	gateway.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		gateway.hits.Add(1)
		w.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(gateway.server.Close)
	return gateway
}

// limitApp builds the auth routes with the given limits. trustProxy mirrors the
// Fiber config internal/app/router.go sets when TRUST_PRIVATE_PROXIES is on.
func limitApp(t *testing.T, gatewayURL string, limits AuthLimits, trustProxy bool) *fiber.App {
	t.Helper()
	config := fiber.Config{ErrorHandler: middleware.ErrorHandler}
	if trustProxy {
		config.TrustProxy = true
		config.TrustProxyConfig = fiber.TrustProxyConfig{Private: true, Loopback: true}
		config.ProxyHeader = fiber.HeaderXForwardedFor
		config.EnableIPValidation = true
	}
	app := fiber.New(config)
	handler := AuthHandler{
		GatewayURL:   gatewayURL,
		Client:       &http.Client{Timeout: 5 * time.Second},
		CookieSecure: true,
		Limits:       limits,
	}
	handler.Register(app.Group("/api/v1"))
	return app
}

// postLimited sends one JSON POST and returns the status and headers.
func postLimited(t *testing.T, app *fiber.App, path, body string, headers map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
	return response
}

const tokensBody = `{"access_token":"access","refresh_token":"refresh","expires_at":"2030-01-01T00:00:00Z"}`

func TestFailedLoginsLimitedPerIdentity(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	app := limitApp(t, gateway.server.URL, AuthLimits{}, false)

	for attempt := 1; attempt <= 5; attempt++ {
		response := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"  Ali@Example.com ","password":"x"}`, nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", attempt, response.StatusCode)
		}
	}
	limited := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"ali@example.com","password":"x"}`, nil)
	if limited.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("6th attempt status = %d, want 429", limited.StatusCode)
	}
	if limited.Header.Get(fiber.HeaderRetryAfter) == "" {
		t.Fatal("429 response has no Retry-After header")
	}
	if got := gateway.hits.Load(); got != 5 {
		t.Fatalf("gateway hits = %d, want 5", got)
	}

	other := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"someone-else@example.com","password":"x"}`, nil)
	if other.StatusCode != http.StatusUnauthorized {
		t.Fatalf("different identifier status = %d, want 401", other.StatusCode)
	}
	if got := gateway.hits.Load(); got != 6 {
		t.Fatalf("gateway hits after other identifier = %d, want 6", got)
	}
}

func TestSuccessfulLoginsNotCountedAsFailures(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusOK, tokensBody)
	app := limitApp(t, gateway.server.URL, AuthLimits{}, false)

	for attempt := 1; attempt <= 6; attempt++ {
		response := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"ali@example.com","password":"x"}`, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("success %d: status = %d, want 200", attempt, response.StatusCode)
		}
	}
	if got := gateway.hits.Load(); got != 6 {
		t.Fatalf("gateway hits = %d, want 6", got)
	}
}

func TestPerIPLimitCountsEveryRequest(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	app := limitApp(t, gateway.server.URL, AuthLimits{PerIPPerMinute: 3}, false)

	for _, identifier := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		response := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"`+identifier+`","password":"x"}`, nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want 401", identifier, response.StatusCode)
		}
	}
	response := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"d@example.com","password":"x"}`, nil)
	if response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("4th request from the same IP status = %d, want 429", response.StatusCode)
	}
	if got := gateway.hits.Load(); got != 3 {
		t.Fatalf("gateway hits = %d, want 3", got)
	}
}

func TestOTPRequestsLimitedPerIdentity(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusOK, `{"sent":true}`)
	app := limitApp(t, gateway.server.URL, AuthLimits{}, false)

	for attempt := 1; attempt <= 3; attempt++ {
		response := postLimited(t, app, "/api/v1/auth/otp/request", `{"phone":"09120000000"}`, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("otp request %d: status = %d, want 200", attempt, response.StatusCode)
		}
	}
	response := postLimited(t, app, "/api/v1/auth/otp/request", `{"phone":"09120000000"}`, nil)
	if response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("4th otp request status = %d, want 429", response.StatusCode)
	}
	if got := gateway.hits.Load(); got != 3 {
		t.Fatalf("gateway hits = %d, want 3", got)
	}
}

func TestBodyWithoutIdentityIsLimitedOnlyPerIP(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	app := limitApp(t, gateway.server.URL, AuthLimits{}, false)

	// Six failures with no identity: the identity limiter skips them, so none
	// is limited (the default per-identity failure limit is 5).
	for attempt := 1; attempt <= 6; attempt++ {
		response := postLimited(t, app, "/api/v1/auth/login", `{"password":"x"}`, nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("identity-less attempt %d: status = %d, want 401", attempt, response.StatusCode)
		}
	}
	// A body that is not JSON is also skipped by the identity limiter.
	response := postLimited(t, app, "/api/v1/auth/login", `not json`, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("non-JSON body status = %d, want 401", response.StatusCode)
	}
	if got := gateway.hits.Load(); got != 7 {
		t.Fatalf("gateway hits = %d, want 7", got)
	}

	// The per-IP limit still applies to a body without identity.
	perIP := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	limited := limitApp(t, perIP.server.URL, AuthLimits{PerIPPerMinute: 3}, false)
	for attempt := 1; attempt <= 3; attempt++ {
		postLimited(t, limited, "/api/v1/auth/login", `{"password":"x"}`, nil)
	}
	response = postLimited(t, limited, "/api/v1/auth/login", `{"password":"x"}`, nil)
	if response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("identity-less 4th request status = %d, want 429", response.StatusCode)
	}
}

// loopbackServer serves app on a real 127.0.0.1 listener and returns its base
// URL. app.Test cannot be used here: its in-memory peer is 0.0.0.0, which is
// neither loopback nor private, so X-Forwarded-For would never be trusted.
func loopbackServer(t *testing.T, app *fiber.App) string {
	t.Helper()
	app.Hooks().OnPreStartupMessage(func(data *fiber.PreStartupMessageData) error {
		data.PreventDefault = true
		return nil
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	return "http://" + listener.Addr().String()
}

// postOverHTTP sends one JSON POST to baseURL and returns the status code.
func postOverHTTP(t *testing.T, baseURL, path, body, forwardedFor string) int {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, baseURL+path, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	request.Header.Set(fiber.HeaderXForwardedFor, forwardedFor)
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
	return response.StatusCode
}

func TestForwardedForSeparatesClientsOnlyWhenTrusted(t *testing.T) {
	const body = `{"password":"x"}`

	t.Run("trusted", func(t *testing.T) {
		gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
		baseURL := loopbackServer(t, limitApp(t, gateway.server.URL, AuthLimits{PerIPPerMinute: 3}, true))
		for attempt := 1; attempt <= 3; attempt++ {
			postOverHTTP(t, baseURL, "/api/v1/auth/login", body, "203.0.113.10")
		}
		if status := postOverHTTP(t, baseURL, "/api/v1/auth/login", body, "203.0.113.10"); status != http.StatusTooManyRequests {
			t.Fatalf("client A 4th request status = %d, want 429", status)
		}
		if status := postOverHTTP(t, baseURL, "/api/v1/auth/login", body, "198.51.100.20"); status != http.StatusUnauthorized {
			t.Fatalf("client B status = %d, want 401 (separate bucket)", status)
		}
	})

	t.Run("not trusted", func(t *testing.T) {
		gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
		baseURL := loopbackServer(t, limitApp(t, gateway.server.URL, AuthLimits{PerIPPerMinute: 3}, false))
		for attempt := 1; attempt <= 3; attempt++ {
			postOverHTTP(t, baseURL, "/api/v1/auth/login", body, "203.0.113.10")
		}
		if status := postOverHTTP(t, baseURL, "/api/v1/auth/login", body, "198.51.100.20"); status != http.StatusTooManyRequests {
			t.Fatalf("client B 4th request status = %d, want 429 (shared peer bucket)", status)
		}
	})
}

func TestDisabledLimitsNeverReturn429(t *testing.T) {
	gateway := newLimitGateway(t, http.StatusUnauthorized, `{"error":"invalid credentials"}`)
	app := limitApp(t, gateway.server.URL, AuthLimits{Disabled: true}, false)

	for attempt := 1; attempt <= 20; attempt++ {
		response := postLimited(t, app, "/api/v1/auth/login", `{"identifier":"ali@example.com","password":"x"}`, nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", attempt, response.StatusCode)
		}
	}
	if got := gateway.hits.Load(); got != 20 {
		t.Fatalf("gateway hits = %d, want 20", got)
	}
}
