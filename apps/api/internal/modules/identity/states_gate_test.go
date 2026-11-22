package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// fakeAccessStates answers the gate from memory and counts its reads. Each
// subject's membership and account state, and the organization state, are set
// by the test; err makes every read fail.
type fakeAccessStates struct {
	mu       sync.Mutex
	org      string
	accounts map[string]string
	member   map[string]string
	err      error
	reads    int
}

func (f *fakeAccessStates) AccessState(_ context.Context, _ uuid.UUID, subject string) (AccessState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.err != nil {
		return AccessState{}, f.err
	}
	state := AccessState{Org: OrgActive, Membership: MembershipActive, Account: AccountActive}
	if f.org != "" {
		state.Org = f.org
	}
	if m, ok := f.member[subject]; ok {
		state.Membership = m
	}
	if a, ok := f.accounts[subject]; ok {
		state.Account = a
	}
	return state, nil
}

func (f *fakeAccessStates) AccountState(_ context.Context, subject string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.err != nil {
		return "", f.err
	}
	if a, ok := f.accounts[subject]; ok {
		return a, nil
	}
	return AccountActive, nil
}

func (f *fakeAccessStates) set(fn func(*fakeAccessStates)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

// gateFixture builds an Authenticator with a real RSA-signed token source and an
// app with one org route and one verified-only route.
func gateFixture(t *testing.T, states AccessStates) (*fiber.App, func(subject string) string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"gate-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authenticator := Authenticator{
		Verifier:    verifier,
		Repository:  Repository{Roles: staticRoles{authorization.Role(RoleAdmin)}},
		FallbackOrg: testutil.OrgID,
		States:      states,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/org", authenticator.Middleware(""), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Get("/verified", authenticator.MiddlewareVerified(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	token := func(subject string) string {
		t.Helper()
		value, err := orbittoken.SignAccessTokenWithOrg(key, "gate-key", subject, testutil.OrgID.String(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	return app, token
}

// gateResponse sends one request and returns the status and body.
func gateResponse(t *testing.T, app *fiber.App, path, token string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(body)
}

// TestGateRefusesEachLifecycleStateWithItsCode proves each suspended or removed
// state answers the code the design names, and an active subject passes.
func TestGateRefusesEachLifecycleStateWithItsCode(t *testing.T) {
	cases := []struct {
		name    string
		set     func(*fakeAccessStates)
		status  int
		code    string
		subject string
	}{
		{name: "active passes", set: func(*fakeAccessStates) {}, status: fiber.StatusNoContent, subject: "ok"},
		{name: "org suspended", set: func(f *fakeAccessStates) { f.org = OrgSuspended }, status: fiber.StatusForbidden, code: "org_suspended", subject: "ok"},
		{name: "membership suspended", set: func(f *fakeAccessStates) { f.member = map[string]string{"s": MembershipSuspended} }, status: fiber.StatusForbidden, code: "membership_suspended", subject: "s"},
		{name: "membership removed", set: func(f *fakeAccessStates) { f.member = map[string]string{"r": MembershipRemoved} }, status: fiber.StatusForbidden, code: "membership_removed", subject: "r"},
		{name: "account disabled", set: func(f *fakeAccessStates) { f.accounts = map[string]string{"d": AccountDisabled} }, status: fiber.StatusUnauthorized, code: "invalid_token", subject: "d"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			states := &fakeAccessStates{}
			states.set(tc.set)
			app, token := gateFixture(t, states)
			status, body := gateResponse(t, app, "/org", token(tc.subject))
			if status != tc.status {
				t.Fatalf("status = %d, body = %s; want %d", status, body, tc.status)
			}
			if tc.code != "" && !strings.Contains(body, `"error":"`+tc.code+`"`) {
				t.Fatalf("body = %s, want code %s", body, tc.code)
			}
		})
	}
}

// TestGateVerifiedRouteRefusesOnlyADisabledAccount proves the verified-only route
// that runs without an organization checks the account and nothing else.
func TestGateVerifiedRouteRefusesOnlyADisabledAccount(t *testing.T) {
	states := &fakeAccessStates{
		org:      OrgSuspended,
		member:   map[string]string{"m": MembershipRemoved},
		accounts: map[string]string{"d": AccountDisabled},
	}
	app, token := gateFixture(t, states)

	if status, body := gateResponse(t, app, "/verified", token("m")); status != fiber.StatusNoContent {
		t.Fatalf("verified route with a removed membership = %d, %s; want 204", status, body)
	}
	status, body := gateResponse(t, app, "/verified", token("d"))
	if status != fiber.StatusUnauthorized || !strings.Contains(body, `"error":"invalid_token"`) {
		t.Fatalf("verified route with a disabled account = %d, %s; want 401 invalid_token", status, body)
	}
}

// TestGateChecksEachRequestWithoutCaching proves a state change takes effect on
// the next request.
func TestGateChecksEachRequestWithoutCaching(t *testing.T) {
	states := &fakeAccessStates{}
	app, token := gateFixture(t, states)
	if status, _ := gateResponse(t, app, "/org", token("u")); status != fiber.StatusNoContent {
		t.Fatalf("first request = %d, want 204", status)
	}
	states.set(func(f *fakeAccessStates) { f.member = map[string]string{"u": MembershipSuspended} })
	if status, body := gateResponse(t, app, "/org", token("u")); status != fiber.StatusForbidden {
		t.Fatalf("request after suspension = %d, %s; want 403", status, body)
	}
	if states.reads < 2 {
		t.Fatalf("state reads = %d, want one per request", states.reads)
	}
}

// TestGateStoreFailureAnswersInternalError proves an unreadable state refuses the
// request rather than letting it through.
func TestGateStoreFailureAnswersInternalError(t *testing.T) {
	states := &fakeAccessStates{err: errors.New("database unavailable")}
	app, token := gateFixture(t, states)
	if status, body := gateResponse(t, app, "/org", token("u")); status != fiber.StatusInternalServerError {
		t.Fatalf("org route with a failing store = %d, %s; want 500", status, body)
	}
	if status, body := gateResponse(t, app, "/verified", token("u")); status != fiber.StatusInternalServerError {
		t.Fatalf("verified route with a failing store = %d, %s; want 500", status, body)
	}
}
