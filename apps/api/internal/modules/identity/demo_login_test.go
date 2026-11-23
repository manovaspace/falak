package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

const (
	demoTestIdentifier = "demo-test-identifier"
	demoTestPassword   = "demo-test-password"
)

// demoApp mounts the auth routes with the given demo accounts. The verifier
// trusts the key returned, so signInToken tokens are accepted.
func demoApp(t *testing.T, gatewayURL string, accounts map[string]DemoAccount) (*fiber.App, *rsa.PrivateKey) {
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
			Verifier:    verifier,
			FallbackOrg: testutil.OrgID,
		},
		DemoLogin: accounts,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))
	return app, key
}

func demoAccounts() map[string]DemoAccount {
	return map[string]DemoAccount{
		"owner": {Identifier: demoTestIdentifier, Password: demoTestPassword},
		"admin": {Identifier: "demo-test-admin", Password: "demo-test-admin-password"},
	}
}

func TestDemoAccountsListsRolesSortedWithoutSecrets(t *testing.T) {
	gateway := newSignInGateway(t)
	app, _ := demoApp(t, gateway.server.URL, demoAccounts())

	response := orgRequest(t, app, http.MethodGet, "/api/v1/auth/demo-accounts", "", nil, "")
	body := orgBody(t, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.StatusCode, body)
	}
	const want = `{"accounts":[{"role":"admin"},{"role":"owner"}]}`
	if strings.TrimSpace(body) != want {
		t.Fatalf("body = %s, want %s", body, want)
	}
	for _, secret := range []string{demoTestIdentifier, demoTestPassword, "demo-test-admin", "demo-test-admin-password"} {
		if strings.Contains(body, secret) {
			t.Fatalf("demo-accounts body leaks %q: %s", secret, body)
		}
	}
	if calls := gateway.callsTo("/api/v1/auth/login"); len(calls) != 0 {
		t.Fatalf("listing made %d login calls, want none", len(calls))
	}
}

func TestDemoLoginForwardsConfiguredAccount(t *testing.T) {
	gateway := newSignInGateway(t)
	app, key := demoApp(t, gateway.server.URL, demoAccounts())
	bound := testutil.OrgID.String()
	loginToken := signInToken(t, key, "subject-1", bound)
	gateway.configure(signInConfig{loginAccess: loginToken, orgsStatus: http.StatusOK, switchStatus: http.StatusOK})

	response := orgRequest(t, app, http.MethodPost, "/api/v1/auth/demo-login", "", []byte(`{"role":" owner "}`), "")
	body := orgBody(t, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.StatusCode, body)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(body), &result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 || result["access_token"] != loginToken || strings.Contains(body, "refresh_token") {
		t.Fatalf("response = %s, want access_token and expires_at only", body)
	}
	if strings.Contains(body, demoTestPassword) || strings.Contains(body, demoTestIdentifier) {
		t.Fatalf("response leaks the demo account: %s", body)
	}
	cookies := strings.Join(response.Header.Values("Set-Cookie"), "\n")
	if !strings.Contains(cookies, "falak_refresh=login-refresh;") {
		t.Fatalf("Set-Cookie = %q, want the login refresh token", cookies)
	}

	logins := gateway.callsTo("/api/v1/auth/login")
	if len(logins) != 1 {
		t.Fatalf("login upstream calls = %d, want 1", len(logins))
	}
	var sent map[string]string
	if err := json.Unmarshal([]byte(logins[0].body), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent["identifier"] != demoTestIdentifier || sent["password"] != demoTestPassword {
		t.Fatalf("upstream body keys/values = %v, want identifier and password only", sent)
	}
}

func TestDemoLoginUnknownOrMissingRoleIsUnauthorizedWithoutUpstream(t *testing.T) {
	cases := map[string]string{
		"unknown role": `{"role":"staff"}`,
		"missing role": `{}`,
		"blank role":   `{"role":"   "}`,
		"not json":     `not json`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			gateway := newSignInGateway(t)
			app, _ := demoApp(t, gateway.server.URL, demoAccounts())

			response := orgRequest(t, app, http.MethodPost, "/api/v1/auth/demo-login", "", []byte(body), "")
			text := orgBody(t, response)
			if response.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body = %s", response.StatusCode, text)
			}
			if strings.Contains(text, "owner") || strings.Contains(text, "admin") || strings.Contains(text, demoTestPassword) {
				t.Fatalf("401 body hints at accounts: %s", text)
			}
			if calls := gateway.callsTo("/api/v1/auth/login"); len(calls) != 0 {
				t.Fatalf("gateway login calls = %d, want none", len(calls))
			}
		})
	}
}

func TestDemoRoutesAbsentWhenNotConfigured(t *testing.T) {
	gateway := newSignInGateway(t)
	app, _ := demoApp(t, gateway.server.URL, nil)

	get := orgRequest(t, app, http.MethodGet, "/api/v1/auth/demo-accounts", "", nil, "")
	if get.StatusCode != http.StatusNotFound {
		t.Fatalf("GET demo-accounts status = %d, want 404", get.StatusCode)
	}
	post := orgRequest(t, app, http.MethodPost, "/api/v1/auth/demo-login", "", []byte(`{"role":"owner"}`), "")
	if post.StatusCode != http.StatusNotFound {
		t.Fatalf("POST demo-login status = %d, want 404", post.StatusCode)
	}
	if calls := gateway.callsTo("/api/v1/auth/login"); len(calls) != 0 {
		t.Fatalf("gateway login calls = %d, want none", len(calls))
	}
}
