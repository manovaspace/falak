package people

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// siteChecker holds the work-log permission at the sites it names, or at every site
// when all is set. It answers the scoped checks the same way the authorizer does.
type siteChecker struct {
	all   bool
	sites map[string]bool
}

func (c siteChecker) Check(_ context.Context, _ authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	if permission != identity.PermPeopleWorkLogsRecord {
		return authorization.Decision{Allowed: false}, nil
	}
	if c.all {
		return authorization.Decision{Allowed: true}, nil
	}
	if len(resource.Scopes) == 0 {
		// The route check: any site will do.
		return authorization.Decision{Allowed: len(c.sites) > 0}, nil
	}
	for _, scope := range resource.Scopes {
		if scope.Type != string(identity.ScopeSite) || !c.sites[scope.ID] {
			return authorization.Decision{Allowed: false}, nil
		}
	}
	return authorization.Decision{Allowed: true}, nil
}

func (c siteChecker) AllowedScopes(_ context.Context, _ authorization.Principal, permission authorization.Permission, scopeType string) (bool, []string, error) {
	if permission != identity.PermPeopleWorkLogsRecord {
		return false, nil, nil
	}
	if c.all {
		return true, nil, nil
	}
	if scopeType != string(identity.ScopeSite) {
		return false, nil, nil
	}
	ids := make([]string, 0, len(c.sites))
	for id := range c.sites {
		ids = append(ids, id)
	}
	return false, ids, nil
}

// fakeWorkLogs records what the handler asked the store to do.
type fakeWorkLogs struct {
	recorded  []NewWorkLog
	listSites []WorkLogSites
	rates     []NewEngagementRate
}

func (f *fakeWorkLogs) RecordWorkLog(_ context.Context, in NewWorkLog, actor string) (WorkLog, error) {
	f.recorded = append(f.recorded, in)
	return WorkLog{ID: uuid.New(), EngagementID: in.EngagementID, PartyID: in.PartyID, SiteID: in.SiteID,
		LogDate: in.LogDate, Minutes: in.Minutes, Shifts: in.Shifts, RecordedBy: actor, CreatedAt: time.Now()}, nil
}

func (f *fakeWorkLogs) ListWorkLogs(_ context.Context, _ string, sites WorkLogSites) ([]WorkLog, error) {
	f.listSites = append(f.listSites, sites)
	return nil, nil
}

func (f *fakeWorkLogs) RecordEngagementRate(_ context.Context, in NewEngagementRate, _ string) error {
	f.rates = append(f.rates, in)
	return nil
}

func (f *fakeWorkLogs) VoidWorkLog(_ context.Context, id uuid.UUID, reason, actor string, permit func(WorkLog) bool) (WorkLog, error) {
	log := WorkLog{ID: id, SiteID: uuid.Nil}
	if !permit(log) {
		return WorkLog{}, ErrWorkLogForbidden
	}
	return log, nil
}

func (f *fakeWorkLogs) EngagementRates(_ context.Context, _ uuid.UUID, _ time.Time) (EngagementRateHistory, error) {
	return EngagementRateHistory{}, nil
}

// siteGateApp mounts the People routes with a checker that holds the work-log permission
// at the given sites. The payroll-gated routes are not reached by these tests.
func siteGateApp(t *testing.T, store WorkLogPersister, checker siteChecker) *fiber.App {
	t.Helper()
	org := uuid.NewString()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "site-manager", org: org},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  checker,
		FallbackOrg: uuid.MustParse(org),
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{WorkLogs: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func siteRequest(t *testing.T, app *fiber.App, method, target, body string) (int, string) {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(data)
}

// TestWorkLogsRecordOnlyAtGrantedSites pins the site scope of work logs: a site manager
// records a log for their own site and is refused for any other, with nothing written.
func TestWorkLogsRecordOnlyAtGrantedSites(t *testing.T) {
	ownSite := uuid.New()
	otherSite := uuid.New()
	engagement := uuid.New()
	party := uuid.New()
	logBody := func(site uuid.UUID) string {
		return fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":"2026-06-03","minutes":90}`,
			engagement, party, site)
	}
	cases := []struct {
		name    string
		checker siteChecker
		site    uuid.UUID
		want    int
	}{
		{"site manager records at own site", siteChecker{sites: map[string]bool{ownSite.String(): true}}, ownSite, http.StatusCreated},
		{"site manager refused at another site", siteChecker{sites: map[string]bool{ownSite.String(): true}}, otherSite, http.StatusForbidden},
		{"organization-wide holder records at any site", siteChecker{all: true}, otherSite, http.StatusCreated},
		{"no work-log permission", siteChecker{}, ownSite, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWorkLogs{}
			status, body := siteRequest(t, siteGateApp(t, store, tc.checker), http.MethodPost, "/api/v1/people/work-logs", logBody(tc.site))
			if status != tc.want {
				t.Fatalf("POST = %d %s, want %d", status, body, tc.want)
			}
			if tc.want == http.StatusCreated && (len(store.recorded) != 1 || store.recorded[0].SiteID != tc.site) {
				t.Fatalf("store recorded %+v, want one log at %s", store.recorded, tc.site)
			}
			if tc.want != http.StatusCreated && len(store.recorded) != 0 {
				t.Fatalf("refused POST reached the store: %+v", store.recorded)
			}
		})
	}
}

// TestWorkLogListIsFilteredToGrantedSites pins that a list shows only the sites the
// caller holds, and that a list response carries hours and shifts without money.
func TestWorkLogListIsFilteredToGrantedSites(t *testing.T) {
	ownSite := uuid.New()
	store := &fakeWorkLogs{}
	app := siteGateApp(t, store, siteChecker{sites: map[string]bool{ownSite.String(): true}})
	status, body := siteRequest(t, app, http.MethodGet, "/api/v1/people/work-logs?period=1405-03", "")
	if status != http.StatusOK {
		t.Fatalf("GET = %d %s, want 200", status, body)
	}
	if len(store.listSites) != 1 || store.listSites[0].All || len(store.listSites[0].SiteIDs) != 1 || store.listSites[0].SiteIDs[0] != ownSite {
		t.Fatalf("list asked for sites %+v, want only %s", store.listSites, ownSite)
	}
	if strings.Contains(body, "amount") || strings.Contains(body, "rate") {
		t.Fatalf("work-log list carries money: %s", body)
	}
}

// TestWorkLogRequestShape pins the checks a request alone can make before the store.
func TestWorkLogRequestShape(t *testing.T) {
	site := uuid.New()
	base := func(extra string) string {
		return fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":"2026-06-03"%s}`,
			uuid.New(), uuid.New(), site, extra)
	}
	cases := []struct {
		name string
		body string
	}{
		{"neither minutes nor shifts", base("")},
		{"both minutes and shifts", base(`,"minutes":60,"shifts":1`)},
		{"zero minutes", base(`,"minutes":0`)},
		{"more than a day of minutes", base(`,"minutes":1441`)},
		{"too many shifts", base(`,"shifts":11`)},
		{"bad date", fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":"03/06/2026","minutes":60}`, uuid.New(), uuid.New(), site)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWorkLogs{}
			status, body := siteRequest(t, siteGateApp(t, store, siteChecker{all: true}), http.MethodPost, "/api/v1/people/work-logs", tc.body)
			if status != http.StatusBadRequest {
				t.Fatalf("POST = %d %s, want 400", status, body)
			}
			if len(store.recorded) != 0 {
				t.Fatalf("invalid log reached the store: %+v", store.recorded)
			}
		})
	}
}

// TestEngagementRatesNeedManageAndPayrollRead pins the gate on the rate route: a rate is a
// pay term, so it needs people.manage and people.payroll.read together.
func TestEngagementRatesNeedManageAndPayrollRead(t *testing.T) {
	body := fmt.Sprintf(`{"engagement_id":%q,"effective_from":"2026-06-01","rate_minor_units":"1000000"}`, uuid.New())
	cases := []struct {
		name string
		held []authorization.Permission
		want int
	}{
		{"people.manage alone", []authorization.Permission{identity.PermPeopleManage}, http.StatusForbidden},
		{"people.payroll.read alone", []authorization.Permission{identity.PermPeoplePayrollRead}, http.StatusForbidden},
		{"neither permission", nil, http.StatusForbidden},
		{"people.manage and people.payroll.read", []authorization.Permission{identity.PermPeopleManage, identity.PermPeoplePayrollRead}, http.StatusCreated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWorkLogs{}
			status, out := siteRequest(t, rateGateApp(t, store, tc.held...), http.MethodPost, "/api/v1/people/engagement-rates", body)
			if status != tc.want {
				t.Fatalf("POST = %d %s, want %d", status, out, tc.want)
			}
			if tc.want != http.StatusCreated && len(store.rates) != 0 {
				t.Fatalf("refused rate reached the store: %+v", store.rates)
			}
			if tc.want == http.StatusCreated && (len(store.rates) != 1 || store.rates[0].RateMinor != 1000000) {
				t.Fatalf("store recorded %+v, want one rate of 1000000", store.rates)
			}
		})
	}
}

// rateGateApp mounts the People routes behind the organization-wide gate checker that
// handler_gate_test.go uses, with the given work-log store.
func rateGateApp(t *testing.T, store WorkLogPersister, held ...authorization.Permission) *fiber.App {
	t.Helper()
	granted := make(map[authorization.Permission]bool, len(held))
	for _, permission := range held {
		granted[permission] = true
	}
	org := uuid.NewString()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "caller", org: org},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  gateChecker{held: granted},
		FallbackOrg: uuid.MustParse(org),
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{WorkLogs: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}
