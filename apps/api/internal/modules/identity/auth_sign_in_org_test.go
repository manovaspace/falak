package identity

import (
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// signInGateway is a fake Orbit Auth gateway for the sign-in organization
// binding. It answers the sign-in routes with loginAccess, the organization list
// with orgs, and the organization switch with switchAccess (or switchStatus).
type signInGateway struct {
	server *httptest.Server
	mu     sync.Mutex
	cfg    signInConfig
	calls  []signInCall
}

type signInConfig struct {
	loginAccess  string
	orgs         string
	orgsStatus   int
	switchStatus int
	switchAccess string
	// refuseOrg makes the switch to this one organization answer 404, as Orbit
	// Auth does for an organization the account does not belong to.
	refuseOrg string
}

type signInCall struct {
	path          string
	authorization string
	body          string
}

func newSignInGateway(t *testing.T) *signInGateway {
	t.Helper()
	gateway := &signInGateway{cfg: signInConfig{orgsStatus: http.StatusOK, switchStatus: http.StatusOK}}
	gateway.server = httptest.NewServer(http.HandlerFunc(gateway.serve))
	t.Cleanup(gateway.server.Close)
	return gateway
}

func (g *signInGateway) configure(cfg signInConfig) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cfg = cfg
}

func (g *signInGateway) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	g.mu.Lock()
	cfg := g.cfg
	g.calls = append(g.calls, signInCall{path: r.URL.Path, authorization: r.Header.Get("Authorization"), body: string(raw)})
	g.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/v1/auth/login", "/api/v1/auth/otp/verify":
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": cfg.loginAccess, "refresh_token": "login-refresh", "expires_at": "2026-11-03T10:00:00Z"})
	case "/api/v1/orgs":
		w.WriteHeader(cfg.orgsStatus)
		_, _ = io.WriteString(w, cfg.orgs)
	case "/api/v1/session/org":
		var sent map[string]string
		_ = json.Unmarshal(raw, &sent)
		if cfg.refuseOrg != "" && sent["org_id"] == cfg.refuseOrg {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"upstream secret text"}`)
			return
		}
		if cfg.switchStatus < 200 || cfg.switchStatus >= 300 {
			w.WriteHeader(cfg.switchStatus)
			_, _ = io.WriteString(w, `{"error":"upstream secret text"}`)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": cfg.switchAccess, "refresh_token": "rotated-refresh", "expires_at": "2026-11-03T10:00:00Z"})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (g *signInGateway) callsTo(path string) []signInCall {
	g.mu.Lock()
	defer g.mu.Unlock()
	var calls []signInCall
	for _, call := range g.calls {
		if call.path == path {
			calls = append(calls, call)
		}
	}
	return calls
}

// signInToken signs an access token for subject, with an org claim when org is
// not empty.
func signInToken(t *testing.T, key *rsa.PrivateKey, subject, org string) string {
	t.Helper()
	token, err := orbittoken.SignAccessTokenWithOrg(key, "org-key", subject, org, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

const (
	signInPlainBody = `{"identifier":"ali@example.com","password":"x"}`
	signInOneOrg    = `{"orgs":[{"id":"org-1","name":"Fryto"}]}`
	signInTwoOrgs   = `{"orgs":[{"id":"org-1","name":"Fryto"},{"id":"org-2","name":"Saffron"}]}`
)

func TestSignInBindsOrganization(t *testing.T) {
	bound := testutil.OrgID.String()
	tooLong := strings.Repeat("a", 129)
	cases := []struct {
		name         string
		path         string
		body         string
		loginOrg     string
		orgs         string
		orgsStatus   int
		switchStatus int
		listCalls    int
		switchOrg    string
		refuseOrg    string
		wantSwitches []string
		wantLogin    string
		original     bool
	}{
		{
			name: "sole organization is bound", path: "/api/v1/auth/login", body: signInPlainBody,
			orgs: signInOneOrg, listCalls: 1, switchOrg: "org-1", wantLogin: signInPlainBody,
		},
		{
			name: "several organizations keep the login tokens", path: "/api/v1/auth/login", body: signInPlainBody,
			orgs: signInTwoOrgs, listCalls: 1, wantLogin: signInPlainBody, original: true,
		},
		{
			name: "requested organization is switched to and stripped", path: "/api/v1/auth/login",
			body:         `{"identifier":"ali@example.com","org_id":" org-2 ","password":"x"}`,
			orgs:         signInOneOrg,
			switchOrg:    "org-2",
			wantLogin:    signInPlainBody,
			listCalls:    0,
			orgsStatus:   http.StatusOK,
			switchStatus: http.StatusOK,
		},
		{
			name: "requested organization already bound keeps the tokens", path: "/api/v1/auth/login",
			body:     `{"identifier":"ali@example.com","org_id":"` + bound + `","password":"x"}`,
			loginOrg: bound, orgs: signInOneOrg, wantLogin: signInPlainBody, original: true,
		},
		{
			name: "requested organization refused binds the sole organization", path: "/api/v1/auth/login",
			body:         `{"identifier":"ali@example.com","org_id":"org-2","password":"x"}`,
			orgs:         signInOneOrg,
			refuseOrg:    "org-2",
			listCalls:    1,
			switchOrg:    "org-1",
			wantSwitches: []string{"org-2", "org-1"},
			wantLogin:    signInPlainBody,
		},
		{
			name: "requested organization refused with several memberships keeps the login tokens", path: "/api/v1/auth/login",
			body:         `{"identifier":"ali@example.com","org_id":"org-3","password":"x"}`,
			orgs:         signInTwoOrgs,
			refuseOrg:    "org-3",
			listCalls:    1,
			switchOrg:    "org-3",
			wantSwitches: []string{"org-3"},
			wantLogin:    signInPlainBody,
			original:     true,
		},
		{
			name: "failed switch keeps the login tokens", path: "/api/v1/auth/login", body: signInPlainBody,
			orgs: signInOneOrg, switchStatus: http.StatusServiceUnavailable, listCalls: 1, switchOrg: "org-1",
			wantLogin: signInPlainBody, original: true,
		},
		{
			name: "failed listing keeps the login tokens", path: "/api/v1/auth/login", body: signInPlainBody,
			orgs: `{"error":"upstream secret text"}`, orgsStatus: http.StatusInternalServerError, listCalls: 1,
			wantLogin: signInPlainBody, original: true,
		},
		{
			name: "invalid org_id is stripped and ignored", path: "/api/v1/auth/login",
			body:      `{"identifier":"ali@example.com","org_id":"` + tooLong + `","password":"x"}`,
			orgs:      signInOneOrg,
			listCalls: 1, switchOrg: "org-1", wantLogin: signInPlainBody,
		},
		{
			name: "bound token skips the listing", path: "/api/v1/auth/login", body: signInPlainBody,
			loginOrg: bound, orgs: signInOneOrg, wantLogin: signInPlainBody, original: true,
		},
		{
			name: "otp verify binds the same way", path: "/api/v1/auth/otp/verify",
			body:      `{"identifier":"ali@example.com","org_id":"org-2","channel":"mobile","code":"123456"}`,
			orgs:      signInOneOrg,
			switchOrg: "org-2",
			wantLogin: `{"channel":"mobile","code":"123456","identifier":"ali@example.com"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gateway := newSignInGateway(t)
			app, key := orgAuthApp(t, gateway.server.URL, false)
			loginToken := signInToken(t, key, "subject-1", tc.loginOrg)
			switchToken := signInToken(t, key, "switched-subject", bound)
			orgsStatus, switchStatus := tc.orgsStatus, tc.switchStatus
			if orgsStatus == 0 {
				orgsStatus = http.StatusOK
			}
			if switchStatus == 0 {
				switchStatus = http.StatusOK
			}
			gateway.configure(signInConfig{
				loginAccess: loginToken, orgs: tc.orgs, orgsStatus: orgsStatus,
				switchStatus: switchStatus, switchAccess: switchToken, refuseOrg: tc.refuseOrg,
			})

			response := orgRequest(t, app, http.MethodPost, tc.path, "", []byte(tc.body), "")
			body := orgBody(t, response)
			if response.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200; body = %s", response.StatusCode, body)
			}
			var result map[string]any
			if err := json.Unmarshal([]byte(body), &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 2 || strings.Contains(body, "refresh_token") {
				t.Fatalf("response = %s, want access_token and expires_at only", body)
			}
			wantAccess, wantRefresh := switchToken, "rotated-refresh"
			if tc.original {
				wantAccess, wantRefresh = loginToken, "login-refresh"
			}
			if result["access_token"] != wantAccess {
				t.Fatalf("access_token = %v, want the expected token", result["access_token"])
			}
			cookies := strings.Join(response.Header.Values("Set-Cookie"), "\n")
			if !strings.Contains(cookies, "falak_refresh="+wantRefresh+";") {
				t.Fatalf("Set-Cookie = %q, want refresh %s", cookies, wantRefresh)
			}

			logins := gateway.callsTo(tc.path)
			if len(logins) != 1 || logins[0].body != tc.wantLogin {
				t.Fatalf("login upstream = %+v, want one call with body %s", logins, tc.wantLogin)
			}
			lists := gateway.callsTo("/api/v1/orgs")
			if len(lists) != tc.listCalls {
				t.Fatalf("org listing calls = %d, want %d", len(lists), tc.listCalls)
			}
			for _, call := range lists {
				if call.authorization != "Bearer "+loginToken {
					t.Fatalf("org listing Authorization = %q, want the login token", call.authorization)
				}
			}
			switches := gateway.callsTo("/api/v1/session/org")
			if tc.switchOrg == "" {
				if len(switches) != 0 {
					t.Fatalf("organization switch calls = %d, want none", len(switches))
				}
				return
			}
			wantSwitches := tc.wantSwitches
			if wantSwitches == nil {
				wantSwitches = []string{tc.switchOrg}
			}
			if len(switches) != len(wantSwitches) {
				t.Fatalf("organization switch calls = %d, want %d", len(switches), len(wantSwitches))
			}
			for i, call := range switches {
				if call.authorization != "Bearer "+loginToken {
					t.Fatalf("switch Authorization = %q, want the login token", call.authorization)
				}
				var sent map[string]string
				if err := json.Unmarshal([]byte(call.body), &sent); err != nil {
					t.Fatal(err)
				}
				if sent["org_id"] != wantSwitches[i] || sent["refresh_token"] != "login-refresh" {
					t.Fatalf("switch %d body = %+v, want org_id %q with the login refresh token", i, sent, wantSwitches[i])
				}
			}
		})
	}
}
