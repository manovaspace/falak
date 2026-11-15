package identity

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/gofiber/fiber/v3"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func orgAuthApp(t *testing.T, gatewayURL string, requireOrgClaim bool) (*fiber.App, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"org-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	handler := AuthHandler{
		GatewayURL:   gatewayURL,
		Client:       &http.Client{Timeout: 5 * time.Second},
		CookieSecure: true,
		Authenticator: Authenticator{
			Verifier:        verifier,
			FallbackOrg:     testutil.OrgID,
			RequireOrgClaim: requireOrgClaim,
		},
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))
	return app, key
}

func orgToken(t *testing.T, key *rsa.PrivateKey, subject string) string {
	t.Helper()
	token, err := orbittoken.SignAccessToken(key, "org-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func orgRequest(t *testing.T, app *fiber.App, method, path, token string, body []byte, cookie string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func orgBody(t *testing.T, response *http.Response) string {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestListOrgsForwardsBearerAndGatewayBody(t *testing.T) {
	var token string
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/orgs" {
			t.Errorf("gateway request = %s %s, want GET /api/v1/orgs", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("gateway Authorization = %q, want the caller token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"orgs":[{"id":"org-1","name":"Fryto"}]}`)
	}))
	t.Cleanup(gateway.Close)

	app, key := orgAuthApp(t, gateway.URL, false)
	token = orgToken(t, key, "subject-1")
	response := orgRequest(t, app, http.MethodGet, "/api/v1/orgs", token, nil, "")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.StatusCode, orgBody(t, response))
	}
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("content type = %q, want application/json", contentType)
	}
	if body := orgBody(t, response); body != `{"orgs":[{"id":"org-1","name":"Fryto"}]}` {
		t.Fatalf("body = %q, want the gateway body unchanged", body)
	}
}

func TestSessionOrgUsesCookieAndRotatesIt(t *testing.T) {
	var token string
	var called atomic.Int32
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/session/org" {
			t.Errorf("gateway request = %s %s, want POST /api/v1/session/org", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("gateway Authorization = %q, want the caller token", got)
		}
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode gateway body: %v", err)
			return
		}
		if payload["org_id"] != "org-2" {
			t.Errorf("gateway org_id = %q, want org-2", payload["org_id"])
		}
		if payload["refresh_token"] != "cookie-refresh" {
			t.Errorf("gateway refresh_token = %q, want the cookie value", payload["refresh_token"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"rotated-access","refresh_token":"rotated-refresh","expires_at":"2026-11-03T10:00:00Z"}`)
	}))
	t.Cleanup(gateway.Close)

	app, key := orgAuthApp(t, gateway.URL, false)
	token = orgToken(t, key, "subject-1")
	response := orgRequest(t, app, http.MethodPost, "/api/v1/session/org", token,
		[]byte(`{"org_id":"org-2","refresh_token":"body-refresh"}`), "falak_refresh=cookie-refresh")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.StatusCode, orgBody(t, response))
	}
	if called.Load() != 1 {
		t.Fatalf("gateway calls = %d, want 1", called.Load())
	}
	body := orgBody(t, response)
	if strings.Contains(body, "refresh_token") || strings.Contains(body, "rotated-refresh") {
		t.Fatalf("response leaked the refresh token: %s", body)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 || result["access_token"] != "rotated-access" || result["expires_at"] != "2026-11-03T10:00:00Z" {
		t.Fatalf("response = %+v, want access_token and expires_at only", result)
	}

	cookies := strings.Join(response.Header.Values("Set-Cookie"), "\n")
	if !strings.Contains(cookies, "falak_refresh=rotated-refresh") {
		t.Fatalf("Set-Cookie = %q, want the rotated refresh token", cookies)
	}
	lowerCookies := strings.ToLower(cookies)
	for _, want := range []string{"path=/api/v1", "httponly", "samesite=strict", "secure", "expires="} {
		if !strings.Contains(lowerCookies, want) {
			t.Fatalf("Set-Cookie = %q, want attribute %q", cookies, want)
		}
	}
}

func TestSessionOrgRequiresTheCookie(t *testing.T) {
	var called atomic.Int32
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"new","refresh_token":"new","expires_at":"2026-11-03T10:00:00Z"}`)
	}))
	t.Cleanup(gateway.Close)

	app, key := orgAuthApp(t, gateway.URL, false)
	response := orgRequest(t, app, http.MethodPost, "/api/v1/session/org", orgToken(t, key, "subject-1"),
		[]byte(`{"org_id":"org-2","refresh_token":"body-refresh"}`), "")
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", response.StatusCode, orgBody(t, response))
	}
	if called.Load() != 0 {
		t.Fatalf("gateway calls = %d, want 0 without a refresh cookie", called.Load())
	}
}

func TestAuthOrgGatewayErrorsAreMapped(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		path     string
		body     []byte
		cookie   string
		upstream int
		want     int
	}{
		{name: "list unauthorized", method: http.MethodGet, path: "/api/v1/orgs", upstream: http.StatusUnauthorized, want: http.StatusUnauthorized},
		{name: "list missing", method: http.MethodGet, path: "/api/v1/orgs", upstream: http.StatusNotFound, want: http.StatusNotFound},
		{name: "list server error", method: http.MethodGet, path: "/api/v1/orgs", upstream: http.StatusInternalServerError, want: http.StatusBadGateway},
		{name: "session missing", method: http.MethodPost, path: "/api/v1/session/org", body: []byte(`{"org_id":"org-2"}`), cookie: "falak_refresh=old", upstream: http.StatusNotFound, want: http.StatusNotFound},
		{name: "session unauthorized", method: http.MethodPost, path: "/api/v1/session/org", body: []byte(`{"org_id":"org-2"}`), cookie: "falak_refresh=old", upstream: http.StatusUnauthorized, want: http.StatusUnauthorized},
		{name: "session unavailable", method: http.MethodPost, path: "/api/v1/session/org", body: []byte(`{"org_id":"org-2"}`), cookie: "falak_refresh=old", upstream: http.StatusServiceUnavailable, want: http.StatusBadGateway},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.upstream)
				_, _ = io.WriteString(w, `{"error":"upstream secret text"}`)
			}))
			t.Cleanup(gateway.Close)

			app, key := orgAuthApp(t, gateway.URL, false)
			response := orgRequest(t, app, tc.method, tc.path, orgToken(t, key, "subject-1"), tc.body, tc.cookie)
			body := orgBody(t, response)
			if response.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d; body = %s", response.StatusCode, tc.want, body)
			}
			if strings.Contains(body, "upstream secret text") {
				t.Fatalf("response leaked the gateway error: %s", body)
			}
			if tc.method == http.MethodPost && len(response.Header.Values("Set-Cookie")) != 0 {
				t.Fatalf("Set-Cookie = %v, want none on a failed switch", response.Header.Values("Set-Cookie"))
			}
		})
	}
}

func TestAuthOrgRoutesNeedOnlyAVerifiedToken(t *testing.T) {
	cases := []struct {
		name            string
		requireOrgClaim bool
	}{
		{name: "tenancy fallback on", requireOrgClaim: false},
		{name: "org claim required", requireOrgClaim: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v1/orgs":
					_, _ = io.WriteString(w, `{"orgs":[]}`)
				case "/api/v1/session/org":
					_, _ = io.WriteString(w, `{"access_token":"new-access","refresh_token":"new-refresh","expires_at":"2026-11-03T10:00:00Z"}`)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			t.Cleanup(gateway.Close)

			app, key := orgAuthApp(t, gateway.URL, tc.requireOrgClaim)
			token := orgToken(t, key, "subject-without-org")

			list := orgRequest(t, app, http.MethodGet, "/api/v1/orgs", token, nil, "")
			if list.StatusCode != http.StatusOK {
				t.Fatalf("list status = %d, want 200; body = %s", list.StatusCode, orgBody(t, list))
			}
			_ = list.Body.Close()

			switched := orgRequest(t, app, http.MethodPost, "/api/v1/session/org", token,
				[]byte(`{"org_id":"org-2"}`), "falak_refresh=old")
			if switched.StatusCode != http.StatusOK {
				t.Fatalf("session status = %d, want 200; body = %s", switched.StatusCode, orgBody(t, switched))
			}
			_ = switched.Body.Close()
		})
	}
}

func TestAuthOrgRoutesRequireABearerToken(t *testing.T) {
	var called atomic.Int32
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(gateway.Close)

	app, _ := orgAuthApp(t, gateway.URL, false)
	response := orgRequest(t, app, http.MethodGet, "/api/v1/orgs", "", nil, "")
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", response.StatusCode, orgBody(t, response))
	}
	if called.Load() != 0 {
		t.Fatalf("gateway calls = %d, want 0 without a bearer token", called.Load())
	}
}
