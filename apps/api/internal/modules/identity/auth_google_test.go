package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

const (
	testRedirectURI = "https://auth.falak.test/api/v1/sso/google/callback"
	testTemplate    = "https://{slug}.falak.test"
	testAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth?client_id=test&state=gw-state"
	testState       = "gw-state-0123456789"
	testCode        = "google-code-secret-value"
	testToken       = "access-token-secret"
	testRefresh     = "refresh-token-secret"
)

var ssoTestOrgID = uuid.MustParse("00000000-0000-4000-8000-000000000042")

// memHandoffStore is an in-memory SSOStore for the handler tests.
type memHandoffStore struct {
	mu   sync.Mutex
	rows map[string]SSOState
}

func newMemHandoffStore() *memHandoffStore { return &memHandoffStore{rows: map[string]SSOState{}} }

func (s *memHandoffStore) Put(_ context.Context, state SSOState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[state.StateHash] = state
	return nil
}

func (s *memHandoffStore) Get(_ context.Context, hash string) (SSOState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.rows[hash]
	if !ok || !state.ExpiresAt.After(time.Now()) {
		return SSOState{}, false, nil
	}
	return state, true, nil
}

func (s *memHandoffStore) Delete(_ context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rows, hash)
	return nil
}

func (s *memHandoffStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.rows)
}

// ssoTestVerifier accepts every token except "bad" and names one subject and org.
type ssoTestVerifier struct{ subject string }

func (v ssoTestVerifier) ParseAccessToken(raw string) (*orbittoken.AccessClaims, error) {
	if raw == "bad" {
		return nil, errors.New("invalid token")
	}
	claims := &orbittoken.AccessClaims{OrgID: ssoTestOrgID.String()}
	claims.Subject = v.subject
	return claims, nil
}

// ssoTestGateway answers each path with a canned status and body and records the
// last request body per path.
type ssoTestGateway struct {
	server *httptest.Server
	mu     sync.Mutex
	answer map[string]ssoAnswer
	bodies map[string]string
}

type ssoAnswer struct {
	status int
	body   string
}

func newSSOTestGateway(t *testing.T, answers map[string]ssoAnswer) *ssoTestGateway {
	t.Helper()
	gateway := &ssoTestGateway{answer: answers, bodies: map[string]string{}}
	gateway.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gateway.mu.Lock()
		gateway.bodies[r.URL.Path] = string(raw)
		answer, ok := gateway.answer[r.URL.Path]
		gateway.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, answer.body)
	}))
	t.Cleanup(gateway.server.Close)
	return gateway
}

func (g *ssoTestGateway) body(path string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.bodies[path]
}

type ssoFixture struct {
	app     *fiber.App
	handler GoogleSSO
	store   *memHandoffStore
	gateway *ssoTestGateway
	logs    *bytes.Buffer
}

// newSSOTestFixture builds the Google routes with the gateway answers given.
// googleOn turns the redirect URI on; the template is always set.
func newSSOTestFixture(t *testing.T, answers map[string]ssoAnswer, googleOn bool) ssoFixture {
	t.Helper()
	gateway := newSSOTestGateway(t, answers)
	store := newMemHandoffStore()
	logs := &bytes.Buffer{}
	redirect := testRedirectURI
	if !googleOn {
		redirect = ""
	}
	handler := GoogleSSO{
		GatewayURL:        gateway.server.URL,
		Client:            &http.Client{Timeout: 5 * time.Second},
		CookieSecure:      true,
		Authenticator:     Authenticator{Verifier: ssoTestVerifier{subject: "sub-1"}},
		States:            store,
		Tenants:           ssoTestTenants,
		RedirectURI:       redirect,
		TenantURLTemplate: testTemplate,
		Limits:            AuthLimits{Disabled: true},
		Logger:            slog.New(slog.NewTextHandler(logs, nil)),
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	handler.Register(app.Group("/api/v1"))
	return ssoFixture{app: app, handler: handler, store: store, gateway: gateway, logs: logs}
}

// ssoTestTenants knows "fryto" (active) and "old" (retired); everything else is unknown.
func ssoTestTenants(_ context.Context, slug string) (SSOTenant, error) {
	switch slug {
	case "fryto":
		return SSOTenant{OrgID: ssoTestOrgID}, nil
	case "old":
		return SSOTenant{OrgID: ssoTestOrgID, Retired: true}, nil
	}
	return SSOTenant{}, ErrSSOTenantNotFound
}

func (f ssoFixture) do(t *testing.T, method, path, body string, headers map[string]string, cookies ...*http.Cookie) (*http.Response, []byte) {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response, err := f.app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	return response, raw
}

func ssoCookieNamed(response *http.Response, name string) *http.Cookie {
	for _, cookie := range response.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func ssoErrorCode(t *testing.T, raw []byte) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("body is not JSON: %s", raw)
	}
	return body.Error
}

// ssoStartAnswer is the gateway's answer to a Google start: the authorization URL
// and the state it generated.
var ssoStartAnswer = ssoAnswer{status: 200, body: `{"authorization_url":"` + testAuthURL + `","state":"` + testState + `"}`}

// ssoSignInFixture returns a fixture with a sign-in hand-off already stored for the
// fryto tenant, and the cookie a browser would hold.
func ssoSignInFixture(t *testing.T, complete ssoAnswer) (ssoFixture, *http.Cookie) {
	t.Helper()
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/auth/google/start":    ssoStartAnswer,
		"/api/v1/auth/google/complete": complete,
	}, true)
	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","return_to":"/home"}`, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("start status = %d", response.StatusCode)
	}
	return fixture, ssoCookieNamed(response, ssoCookie)
}

func TestGoogleOffAnswers404AndAuthOptionsFalse(t *testing.T) {
	fixture := newSSOTestFixture(t, nil, false)
	response, raw := fixture.do(t, http.MethodGet, "/api/v1/public/auth-options", "", nil)
	if response.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"google":false`) {
		t.Fatalf("auth-options = %d %s", response.StatusCode, raw)
	}
	if got := response.Header.Get(fiber.HeaderCacheControl); got != "max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto"}`},
		{http.MethodGet, "/api/v1/sso/google/callback?code=c&state=s", ""},
		{http.MethodGet, "/api/v1/auth/google/finish?code=c&state=s", ""},
	} {
		response, raw := fixture.do(t, route.method, route.path, route.body, nil)
		if response.StatusCode != http.StatusNotFound || ssoErrorCode(t, raw) != "not_found" {
			t.Fatalf("%s %s = %d %s, want 404 not_found", route.method, route.path, response.StatusCode, raw)
		}
	}
}

func TestAuthOptionsTrueWhenConfigured(t *testing.T) {
	fixture := newSSOTestFixture(t, nil, true)
	_, raw := fixture.do(t, http.MethodGet, "/api/v1/public/auth-options", "", nil)
	if !strings.Contains(string(raw), `"google":true`) {
		t.Fatalf("auth-options = %s", raw)
	}
}

func TestStartStoresHandoffAndSetsCookie(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": ssoStartAnswer}, true)
	response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":" Fryto ","return_to":"/inventory?tab=1"}`, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d %s", response.StatusCode, raw)
	}
	var answer map[string]string
	if err := json.Unmarshal(raw, &answer); err != nil || len(answer) != 1 || answer["authorization_url"] != testAuthURL {
		t.Fatalf("answer = %s", raw)
	}
	cookie := ssoCookieNamed(response, ssoCookie)
	if cookie == nil || cookie.Value != testState || !cookie.HttpOnly || !cookie.Secure || cookie.Path != ssoCookiePath || cookie.MaxAge != ssoMaxAgeSeconds || cookie.SameSite != http.SameSiteLaxMode || cookie.Domain != "" {
		t.Fatalf("cookie = %+v", cookie)
	}
	if got := response.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Fatalf("Referrer-Policy = %q", got)
	}
	if got := response.Header.Get(fiber.HeaderCacheControl); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	var sent map[string]string
	if err := json.Unmarshal([]byte(fixture.gateway.body("/api/v1/auth/google/start")), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["redirect_uri"] != testRedirectURI || sent["return_to"] != "/inventory?tab=1" || sent["invite_token"] != "" {
		t.Fatalf("gateway body = %v", sent)
	}
	stored, ok, _ := fixture.store.Get(context.Background(), ssoHash(testState))
	if !ok || stored.Slug != "fryto" || stored.Purpose != ssoPurposeSignIn || stored.ReturnTo != "/inventory?tab=1" {
		t.Fatalf("stored = %+v ok=%v", stored, ok)
	}
	if strings.Contains(string(raw), testState) {
		t.Fatal("the state leaked into the answer body")
	}
}

func TestStartRefusesUnknownRetiredAndBadReturnTo(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": ssoStartAnswer}, true)
	cases := []struct {
		body   string
		status int
	}{
		{`{"slug":"unknown"}`, http.StatusNotFound},
		{`{"slug":"old"}`, http.StatusNotFound},
		{`{"slug":"fryto","return_to":"https://evil.example/"}`, http.StatusBadRequest},
		{`{"slug":"fryto","return_to":"//evil.example/"}`, http.StatusBadRequest},
		{`{"slug":"fryto","return_to":"/\\evil.example"}`, http.StatusBadRequest},
		{`{"slug":"fryto","return_to":"/a\u0001b"}`, http.StatusBadRequest},
		{`{"slug":"fryto","return_to":"javascript:alert(1)"}`, http.StatusBadRequest},
		{`{"slug":"fryto","return_to":"` + strings.Repeat("a", 1024) + `"}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", tc.body, nil)
		if response.StatusCode != tc.status {
			t.Fatalf("%s = %d %s, want %d", tc.body, response.StatusCode, raw, tc.status)
		}
	}
	if fixture.store.count() != 0 {
		t.Fatal("a refused start stored a hand-off")
	}
}

func TestStartRefusesAuthorizationURLOnAnotherHost(t *testing.T) {
	for _, raw := range []string{"https://evil.example/o/auth?state=x", "http://accounts.google.com/auth", "https://accounts.google.com.evil.example/auth"} {
		body, _ := json.Marshal(map[string]string{"authorization_url": raw, "state": testState})
		fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": {status: 200, body: string(body)}}, true)
		response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto"}`, nil)
		if response.StatusCode != http.StatusBadGateway {
			t.Fatalf("%s status = %d, want 502", raw, response.StatusCode)
		}
	}
}

func TestStartInviteFailuresAndHandoffPurpose(t *testing.T) {
	phone := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": {status: 409, body: `{"error":"phone","code":"failed_precondition"}`}}, true)
	response, raw := phone.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok-secret"}`, nil)
	if response.StatusCode != http.StatusConflict || ssoErrorCode(t, raw) != "invite_needs_password" {
		t.Fatalf("phone = %d %s", response.StatusCode, raw)
	}
	missing := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": {status: 404, body: `{"error":"gone"}`}}, true)
	response, raw = missing.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok-secret"}`, nil)
	if response.StatusCode != http.StatusBadRequest || ssoErrorCode(t, raw) != "invite_invalid" {
		t.Fatalf("missing = %d %s", response.StatusCode, raw)
	}
	ok := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": ssoStartAnswer}, true)
	response, _ = ok.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok-secret"}`, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("invite start = %d", response.StatusCode)
	}
	stored, found, _ := ok.store.Get(context.Background(), ssoHash(testState))
	if !found || stored.Purpose != ssoPurposeInvite {
		t.Fatalf("invite hand-off = %+v found=%v", stored, found)
	}
	if !strings.Contains(ok.gateway.body("/api/v1/auth/google/start"), "tok-secret") {
		t.Fatal("the invitation token was not forwarded to the gateway")
	}
	if strings.Contains(ok.logs.String(), "tok-secret") {
		t.Fatal("the invitation token was logged")
	}
}

func TestStartGatewayFailureIsBadGateway(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": {status: 500, body: `{"error":"boom"}`}}, true)
	response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto"}`, nil)
	if response.StatusCode != http.StatusBadGateway || strings.Contains(string(raw), "boom") {
		t.Fatalf("status = %d %s", response.StatusCode, raw)
	}
}

func TestCallbackUnknownStateIsExpiredPage(t *testing.T) {
	fixture := newSSOTestFixture(t, nil, true)
	response, raw := fixture.do(t, http.MethodGet, "/api/v1/sso/google/callback?code=abc&state=unknown", "", nil)
	if response.StatusCode != http.StatusBadRequest || !strings.HasPrefix(response.Header.Get(fiber.HeaderContentType), "text/html") {
		t.Fatalf("status = %d type = %q", response.StatusCode, response.Header.Get(fiber.HeaderContentType))
	}
	page := string(raw)
	if strings.Contains(strings.ToLower(page), "<script") || !strings.Contains(page, "This sign-in attempt has expired") {
		t.Fatalf("page = %s", page)
	}
	if got := response.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Fatalf("Referrer-Policy = %q", got)
	}
}

func TestCallbackRedirectsToTenantFinishWithoutHostOrOpenRedirect(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/auth/google/start": ssoStartAnswer}, true)
	fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto"}`, map[string]string{"Host": "evil.example"})
	response, _ := fixture.do(t, http.MethodGet, "/api/v1/sso/google/callback?code="+testCode+"&state="+testState, "", map[string]string{"Host": "evil.example"})
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d", response.StatusCode)
	}
	location := response.Header.Get(fiber.HeaderLocation)
	parsed, err := url.Parse(location)
	if err != nil || parsed.Host != "fryto.falak.test" || parsed.Path != ssoFinishPath {
		t.Fatalf("Location = %q", location)
	}
	if parsed.Query().Get("code") != testCode || parsed.Query().Get("state") != testState || len(parsed.Query()) != 2 {
		t.Fatalf("query = %v", parsed.Query())
	}
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/sso/google/callback?error=access_denied&state="+testState, "", nil)
	parsed, _ = url.Parse(response.Header.Get(fiber.HeaderLocation))
	if parsed.Query().Get("error") != "cancelled" || parsed.Query().Get("code") != "" {
		t.Fatalf("cancel query = %v", parsed.Query())
	}
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/sso/google/callback?code="+strings.Repeat("c", 2049)+"&state="+testState, "", nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversized code status = %d", response.StatusCode)
	}
}

func TestFinishSignsInAndSetsRefreshCookie(t *testing.T) {
	complete := ssoAnswer{status: 200, body: `{"access_token":"` + testToken + `","refresh_token":"` + testRefresh + `","expires_at":"2030-01-01T00:00:00Z","return_to":"/inventory"}`}
	fixture, cookie := ssoSignInFixture(t, complete)
	response, raw := fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
	if response.StatusCode != http.StatusSeeOther || response.Header.Get(fiber.HeaderLocation) != "/inventory" {
		t.Fatalf("status = %d location = %q", response.StatusCode, response.Header.Get(fiber.HeaderLocation))
	}
	refresh := ssoCookieNamed(response, refreshCookie)
	if refresh == nil || refresh.Value != testRefresh || !refresh.HttpOnly || refresh.Domain != "" || refresh.Path != "/api/v1" {
		t.Fatalf("refresh cookie = %+v", refresh)
	}
	if cleared := ssoCookieNamed(response, ssoCookie); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("state cookie not cleared: %+v", cleared)
	}
	if strings.Contains(string(raw), testToken) || strings.Contains(string(raw), testRefresh) {
		t.Fatalf("finish body leaked data: %q", raw)
	}
	if fixture.store.count() != 0 {
		t.Fatal("the hand-off was not deleted")
	}
	if !strings.Contains(fixture.gateway.body("/api/v1/auth/google/complete"), testCode) {
		t.Fatal("the code was not sent to the gateway")
	}
	if strings.Contains(fixture.logs.String(), testCode) || strings.Contains(fixture.logs.String(), testState) {
		t.Fatal("a code or state was logged")
	}

	// A second finish with the same state is a replay.
	replay, _ := fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
	if replay.Header.Get(fiber.HeaderLocation) != "/login?error=state_expired" {
		t.Fatalf("replay location = %q", replay.Header.Get(fiber.HeaderLocation))
	}
}

func TestFinishCookieMissingOrDifferentDoesNotConsume(t *testing.T) {
	complete := ssoAnswer{status: 200, body: `{"access_token":"` + testToken + `","refresh_token":"` + testRefresh + `"}`}
	fixture, cookie := ssoSignInFixture(t, complete)
	response, _ := fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil)
	if response.Header.Get(fiber.HeaderLocation) != "/login?error=state_expired" || fixture.store.count() != 1 {
		t.Fatalf("missing cookie: location=%q rows=%d", response.Header.Get(fiber.HeaderLocation), fixture.store.count())
	}
	other := &http.Cookie{Name: ssoCookie, Value: "other-state"}
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, other)
	if response.Header.Get(fiber.HeaderLocation) != "/login?error=state_expired" || fixture.store.count() != 1 {
		t.Fatalf("different cookie: location=%q rows=%d", response.Header.Get(fiber.HeaderLocation), fixture.store.count())
	}
	if cookie == nil {
		t.Fatal("no cookie from start")
	}
}

func TestFinishCancelledRedirectsToPageForPurpose(t *testing.T) {
	fixture, cookie := ssoSignInFixture(t, ssoAnswer{status: 500, body: `{}`})
	response, _ := fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?error=cancelled&state="+testState, "", nil, cookie)
	if response.Header.Get(fiber.HeaderLocation) != "/login?error=google_cancelled" || fixture.store.count() != 0 {
		t.Fatalf("location = %q rows = %d", response.Header.Get(fiber.HeaderLocation), fixture.store.count())
	}
}

func TestFinishGatewayRefusalsMapToCodes(t *testing.T) {
	cases := []struct {
		answer ssoAnswer
		want   string
	}{
		{ssoAnswer{status: 403, body: `{"error":"x","code":"google_not_allowed"}`}, "google_not_allowed"},
		{ssoAnswer{status: 409, body: `{"error":"x","code":"google_email_mismatch"}`}, "google_email_mismatch"},
		{ssoAnswer{status: 403, body: `{"error":"x","code":"sign_up_disabled"}`}, "sign_up_disabled"},
		{ssoAnswer{status: 400, body: `{"error":"x"}`}, "state_expired"},
		{ssoAnswer{status: 500, body: `{"error":"secret upstream text"}`}, "google_failed"},
	}
	for _, tc := range cases {
		fixture, cookie := ssoSignInFixture(t, tc.answer)
		response, _ := fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
		if got := response.Header.Get(fiber.HeaderLocation); got != "/login?error="+tc.want {
			t.Fatalf("%d %s: location = %q, want %s", tc.answer.status, tc.answer.body, got, tc.want)
		}
		if strings.Contains(response.Header.Get(fiber.HeaderLocation), "upstream") {
			t.Fatal("upstream text reached the URL")
		}
		if strings.Contains(fixture.logs.String(), testCode) {
			t.Fatal("the code was logged")
		}
	}
}

func TestFinishInviteErrorsGoToInvitePage(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/auth/google/start":    {status: 200, body: `{"authorization_url":"` + testAuthURL + `","state":"` + testState + `"}`},
		"/api/v1/auth/google/complete": {status: 404, body: `{"error":"x"}`},
	}, true)
	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/start", `{"slug":"fryto","invite_token":"tok"}`, nil)
	cookie := ssoCookieNamed(response, ssoCookie)
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
	if got := response.Header.Get(fiber.HeaderLocation); got != "/invite?error=invite_invalid" {
		t.Fatalf("location = %q", got)
	}
}

func TestFinishLinkHandsCodeToReturnTo(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/session/google/link/start": ssoStartAnswer,
	}, true)
	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/start", `{"slug":"fryto","return_to":"/settings/account"}`, map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("link start = %d", response.StatusCode)
	}
	cookie := ssoCookieNamed(response, ssoCookie)
	if cookie == nil {
		t.Fatal("link start set no state cookie")
	}
	response, _ = fixture.do(t, http.MethodGet, "/api/v1/auth/google/finish?code="+testCode+"&state="+testState, "", nil, cookie)
	location := response.Header.Get(fiber.HeaderLocation)
	if !strings.HasPrefix(location, "/settings/account#") || !strings.Contains(location, "google_code="+testCode) || !strings.Contains(location, "google_state="+testState) {
		t.Fatalf("location = %q", location)
	}
	if again := ssoCookieNamed(response, ssoCookie); again == nil || again.MaxAge != ssoMaxAgeSeconds {
		t.Fatalf("state cookie not set again: %+v", again)
	}
	if fixture.store.count() != 1 {
		t.Fatal("the link hand-off was deleted before link/complete")
	}
}

func TestLinkCompleteRequiresMatchingCookieAndIsSingleUse(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/session/google/link/start":    ssoStartAnswer,
		"/api/v1/session/google/link/complete": {status: 200, body: `{"email":"owner@example.test"}`},
	}, true)
	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/start", `{"slug":"fryto","return_to":"/settings/account"}`, map[string]string{"Authorization": "Bearer ok"})
	cookie := ssoCookieNamed(response, ssoCookie)
	body := `{"code":"` + testCode + `","state":"` + testState + `"}`
	bearer := map[string]string{"Authorization": "Bearer ok"}
	response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/complete", body, bearer, &http.Cookie{Name: ssoCookie, Value: "other"})
	if response.StatusCode != http.StatusBadRequest || ssoErrorCode(t, raw) != "state_expired" {
		t.Fatalf("mismatch = %d %s", response.StatusCode, raw)
	}
	if fixture.store.count() != 1 {
		t.Fatal("a mismatched cookie consumed the hand-off")
	}
	response, raw = fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/complete", body, bearer, cookie)
	if response.StatusCode != http.StatusOK || !strings.Contains(string(raw), "owner@example.test") {
		t.Fatalf("complete = %d %s", response.StatusCode, raw)
	}
	response, raw = fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/complete", body, bearer, cookie)
	if response.StatusCode != http.StatusBadRequest || ssoErrorCode(t, raw) != "state_expired" {
		t.Fatalf("replay = %d %s", response.StatusCode, raw)
	}
}

func TestLinkCompleteMapsGatewayConflicts(t *testing.T) {
	for code, want := range map[string]string{"google_identity_taken": "google_identity_taken", "google_already_linked": "google_already_linked"} {
		fixture := newSSOTestFixture(t, map[string]ssoAnswer{
			"/api/v1/session/google/link/start":    ssoStartAnswer,
			"/api/v1/session/google/link/complete": {status: 409, body: `{"error":"x","code":"` + code + `"}`},
		}, true)
		response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/start", `{"slug":"fryto","return_to":"/"}`, map[string]string{"Authorization": "Bearer ok"})
		cookie := ssoCookieNamed(response, ssoCookie)
		body := `{"code":"` + testCode + `","state":"` + testState + `"}`
		response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/complete", body, map[string]string{"Authorization": "Bearer ok"}, cookie)
		if response.StatusCode != http.StatusConflict || ssoErrorCode(t, raw) != want {
			t.Fatalf("%s = %d %s", code, response.StatusCode, raw)
		}
	}
}

func TestLinkStartAlreadyLinkedIs409(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{
		"/api/v1/session/google/link/start": {status: 409, body: `{"error":"x","code":"google_already_linked"}`},
	}, true)
	response, raw := fixture.do(t, http.MethodPost, "/api/v1/auth/google/link/start", `{"slug":"fryto","return_to":"/"}`, map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusConflict || ssoErrorCode(t, raw) != "google_already_linked" {
		t.Fatalf("status = %d %s", response.StatusCode, raw)
	}
}

func TestSignedInRoutesNeedBearer(t *testing.T) {
	fixture := newSSOTestFixture(t, nil, true)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/auth/sign-in-methods"},
		{http.MethodPut, "/api/v1/auth/password"},
		{http.MethodDelete, "/api/v1/auth/google"},
		{http.MethodPost, "/api/v1/auth/sessions/revoke"},
	} {
		response, _ := fixture.do(t, route.method, route.path, "{}", nil)
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s %s without bearer = %d", route.method, route.path, response.StatusCode)
		}
	}
}

func TestSignInMethodsPassThroughTypedShape(t *testing.T) {
	gatewayBody := `{"has_password":true,"google":[{"email":"a@example.test","linked_at":"2026-01-01T00:00:00Z","last_login_at":null}],"username":null,"email":"a@example.test","email_verified":true,"mobile":null,"mobile_verified":false,"unexpected":"dropped"}`
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/sign-in-methods": {status: 200, body: gatewayBody}}, true)
	response, raw := fixture.do(t, http.MethodGet, "/api/v1/auth/sign-in-methods", "", map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusOK || response.Header.Get(fiber.HeaderCacheControl) != "no-store" {
		t.Fatalf("status = %d %s", response.StatusCode, raw)
	}
	var methods SignInMethods
	if err := json.Unmarshal(raw, &methods); err != nil || !methods.HasPassword || len(methods.Google) != 1 || methods.Google[0].Email != "a@example.test" {
		t.Fatalf("methods = %s", raw)
	}
	if strings.Contains(string(raw), "unexpected") {
		t.Fatal("an unknown gateway field was passed through")
	}
}

func TestChangePasswordSendsRefreshCookieAndMapsErrors(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/password": {status: 204}}, true)
	refresh := &http.Cookie{Name: refreshCookie, Value: testRefresh}
	response, _ := fixture.do(t, http.MethodPut, "/api/v1/auth/password", `{"current_password":"old-pass","new_password":"new-pass-123"}`, map[string]string{"Authorization": "Bearer ok"}, refresh)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", response.StatusCode)
	}
	sent := fixture.gateway.body("/api/v1/session/password")
	if !strings.Contains(sent, testRefresh) || !strings.Contains(sent, "new-pass-123") {
		t.Fatalf("gateway body = %s", sent)
	}
	wrong := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/password": {status: 401, body: `{"error":"x"}`}}, true)
	response, raw := wrong.do(t, http.MethodPut, "/api/v1/auth/password", `{"current_password":"bad","new_password":"new-pass-123"}`, map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusBadRequest || ssoErrorCode(t, raw) != "current_password_invalid" {
		t.Fatalf("wrong current = %d %s", response.StatusCode, raw)
	}
	short := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/password": {status: 400, body: `{"error":"x","code":"password_too_short"}`}}, true)
	response, raw = short.do(t, http.MethodPut, "/api/v1/auth/password", `{"new_password":"x"}`, map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusBadRequest || ssoErrorCode(t, raw) != "password_too_short" {
		t.Fatalf("short = %d %s", response.StatusCode, raw)
	}
	none := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/password": {status: 409, body: `{"error":"x","code":"no_password_identifier"}`}}, true)
	response, raw = none.do(t, http.MethodPut, "/api/v1/auth/password", `{"new_password":"new-pass-123"}`, map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusConflict || ssoErrorCode(t, raw) != "no_password_identifier" {
		t.Fatalf("no identifier = %d %s", response.StatusCode, raw)
	}
}

func TestRevokeWithoutKeepCurrentClearsRefreshCookie(t *testing.T) {
	fixture := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/revoke-all": {status: 204}}, true)
	response, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/sessions/revoke", `{"keep_current":false}`, map[string]string{"Authorization": "Bearer ok"}, &http.Cookie{Name: refreshCookie, Value: testRefresh})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", response.StatusCode)
	}
	if strings.Contains(fixture.gateway.body("/api/v1/session/revoke-all"), testRefresh) {
		t.Fatal("the refresh token was sent without keep_current")
	}
	if cleared := ssoCookieNamed(response, refreshCookie); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("refresh cookie not cleared: %+v", cleared)
	}
	keep, _ := fixture.do(t, http.MethodPost, "/api/v1/auth/sessions/revoke", `{"keep_current":true}`, map[string]string{"Authorization": "Bearer ok"}, &http.Cookie{Name: refreshCookie, Value: testRefresh})
	if keep.StatusCode != http.StatusNoContent || !strings.Contains(fixture.gateway.body("/api/v1/session/revoke-all"), testRefresh) {
		t.Fatalf("keep_current status = %d body = %s", keep.StatusCode, fixture.gateway.body("/api/v1/session/revoke-all"))
	}
	if ssoCookieNamed(keep, refreshCookie) != nil {
		t.Fatal("keep_current cleared the refresh cookie")
	}
}

func TestUnlinkMapsConflictAndNotFound(t *testing.T) {
	last := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/google": {status: 409, body: `{"error":"x"}`}}, true)
	response, raw := last.do(t, http.MethodDelete, "/api/v1/auth/google", "", map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusConflict || ssoErrorCode(t, raw) != "last_sign_in_method" {
		t.Fatalf("last method = %d %s", response.StatusCode, raw)
	}
	missing := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/google": {status: 404, body: `{"error":"x"}`}}, true)
	response, raw = missing.do(t, http.MethodDelete, "/api/v1/auth/google", "", map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("not linked = %d %s", response.StatusCode, raw)
	}
	ok := newSSOTestFixture(t, map[string]ssoAnswer{"/api/v1/session/google": {status: 204}}, true)
	response, _ = ok.do(t, http.MethodDelete, "/api/v1/auth/google", "", map[string]string{"Authorization": "Bearer ok"})
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("unlink = %d", response.StatusCode)
	}
}

func TestRoutesRejectBadTokenAtVerifier(t *testing.T) {
	fixture := newSSOTestFixture(t, nil, true)
	response, _ := fixture.do(t, http.MethodGet, "/api/v1/auth/sign-in-methods", "", map[string]string{"Authorization": "Bearer bad"})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestValidReturnToForms(t *testing.T) {
	for _, ok := range []string{"", "/", "/inventory?tab=1", "/a/b:c"} {
		if _, valid := validReturnTo(ok); !valid {
			t.Fatalf("%q refused", ok)
		}
	}
	for _, bad := range []string{"https://x", "//x", `/\x`, "/a\nb", "x", "mailto:a@b", "/" + strings.Repeat("a", 1024)} {
		if _, valid := validReturnTo(bad); valid {
			t.Fatalf("%q accepted", bad)
		}
	}
}
