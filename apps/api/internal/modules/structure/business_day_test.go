package structure_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestSettingsAndSiteScopeAuthorizationContract(t *testing.T) {
	orgID := uuid.New()
	siteA := uuid.New()
	siteB := uuid.New()

	store := &stubStore{
		sites: map[uuid.UUID]structure.Site{
			siteA: {ID: siteA, Name: "قارن", Type: structure.SiteBranch, Active: true},
			siteB: {ID: siteB, Name: "سلمان", Type: structure.SiteBranch, Active: true},
		},
		hasLocs: map[uuid.UUID]bool{},
		cutoff:  businessday.DefaultCutoffString,
	}

	ms := memstore.New()
	ms.SetRoles(orgID.String(), []authorization.RoleDef{
		{Key: "site_reader", Permissions: []authorization.Permission{identity.PermStructureSitesRead}},
		{Key: "org_reader", Permissions: []authorization.Permission{identity.PermStructureSitesRead}},
		{Key: "org_manager", Permissions: []authorization.Permission{identity.PermStructureSitesManage}},
	})
	ms.SetAssignments(orgID.String(), "site_reader", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "site_reader", RoleKey: "site_reader", Scope: identity.SiteScope(siteA.String())},
	})
	ms.SetAssignments(orgID.String(), "org_reader", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "org_reader", RoleKey: "org_reader"},
	})
	ms.SetAssignments(orgID.String(), "org_manager", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "org_manager", RoleKey: "org_manager"},
	})

	authz, err := identity.NewAuthorizer(ms)
	if err != nil {
		t.Fatal(err)
	}
	auth := identity.Authenticator{
		Verifier:   testVerifier{orgID: orgID.String()},
		Repository: identity.Repository{Roles: stubRoles{}},
		Authorizer: authz,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	structure.Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))

	req := func(method, path, subj string, body any) *http.Response {
		var raw []byte
		if body != nil {
			var merr error
			raw, merr = json.Marshal(body)
			if merr != nil {
				t.Fatal(merr)
			}
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if subj != "" {
			r.Header.Set("Authorization", "Bearer "+subj)
		}
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		resp, terr := app.Test(r, fiber.TestConfig{Timeout: 0})
		if terr != nil {
			t.Fatal(terr)
		}
		return resp
	}

	// Site-scoped reader at site A can read org settings, but cannot mutate settings or sites (403).
	resp := req(http.MethodGet, "/api/v1/structure/settings", "site_reader", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("site_reader GET /structure/settings status = %d, want 200", resp.StatusCode)
	}
	var gotSettings structure.OrgSettings
	if err := json.NewDecoder(resp.Body).Decode(&gotSettings); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if gotSettings.BusinessDayCutoff != "04:00" {
		t.Fatalf("default settings cutoff = %q, want 04:00", gotSettings.BusinessDayCutoff)
	}

	if resp := req(http.MethodPatch, "/api/v1/structure/settings", "site_reader", map[string]string{"business_day_cutoff": "05:00"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("site_reader PATCH /structure/settings status = %d, want 403", resp.StatusCode)
	}
	if resp := req(http.MethodPatch, "/api/v1/structure/sites/"+siteA.String(), "site_reader", map[string]string{"business_day_cutoff": "05:00"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("site_reader PATCH /structure/sites/:id status = %d, want 403", resp.StatusCode)
	}

	// Org-wide reader can read settings, cannot mutate settings or sites (403).
	if resp := req(http.MethodGet, "/api/v1/structure/settings", "org_reader", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("org_reader GET /structure/settings status = %d, want 200", resp.StatusCode)
	}
	if resp := req(http.MethodPatch, "/api/v1/structure/settings", "org_reader", map[string]string{"business_day_cutoff": "05:00"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("org_reader PATCH /structure/settings status = %d, want 403", resp.StatusCode)
	}

	// Org-wide manager can update org settings and site overrides.
	resp = req(http.MethodPatch, "/api/v1/structure/settings", "org_manager", map[string]string{"business_day_cutoff": "05:00"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("org_manager PATCH /structure/settings status = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// Invalid cutoff returns 400 invalid_business_day_cutoff.
	resp = req(http.MethodPatch, "/api/v1/structure/settings", "org_manager", map[string]string{"business_day_cutoff": "24:00"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid cutoff PATCH /structure/settings status = %d, want 400", resp.StatusCode)
	}
	var errEnv middleware.ErrorResponse
	_ = json.NewDecoder(resp.Body).Decode(&errEnv)
	_ = resp.Body.Close()
	if errEnv.Error != string(apierr.InvalidBusinessDayCutoff) {
		t.Fatalf("error code = %q, want %q", errEnv.Error, apierr.InvalidBusinessDayCutoff)
	}

	// Port exposes effective cutoff for site.
	port := structure.NewPort(store, nil)
	cutoff, err := port.BusinessDayCutoff(t.Context(), siteA)
	if err != nil || cutoff != 5*time.Hour {
		t.Fatalf("BusinessDayCutoff(siteA) = (%v, %v), want (5h, nil)", cutoff, err)
	}
}
