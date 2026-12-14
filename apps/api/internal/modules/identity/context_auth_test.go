package identity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestContextHasPermission(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	locAllowed := uuid.NewString()
	locDenied := uuid.NewString()

	store := memstore.New()
	store.SetRoles(orgID, SystemRoles())
	store.SetAssignments(orgID, "staff-loc", []authorization.Assignment{
		{OrgID: orgID, Subject: "staff-loc", RoleKey: string(RoleStaff), Scope: LocationScope(locAllowed)},
	})
	store.SetAssignments(orgID, "admin-user", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin-user", RoleKey: string(RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorizer/principal fails closed.
	allowed, err := ContextHasPermission(context.Background(), PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("missing context = (%t, %v), want (false, nil)", allowed, err)
	}

	// Empty subject fails closed.
	emptySubjectCtx := WithAuthorization(context.Background(), authz, authorization.Principal{OrgID: orgID})
	allowed, err = ContextHasPermission(emptySubjectCtx, PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("empty subject = (%t, %v), want (false, nil)", allowed, err)
	}

	// Admin holds expenses.read org-wide.
	adminCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin-user", OrgID: orgID})
	allowed, err = ContextHasPermission(adminCtx, PermExpensesRead)
	if err != nil || !allowed {
		t.Fatalf("admin expenses.read = (%t, %v), want (true, nil)", allowed, err)
	}

	// Location-scoped staff holds inventory.read only on locAllowed.
	staffCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "staff-loc", OrgID: orgID})
	allowed, err = ContextHasPermission(staffCtx, PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("staff expenses.read = (%t, %v), want (false, nil)", allowed, err)
	}
	allowed, err = ContextHasPermission(staffCtx, PermInventoryCatalogRead, LocationScope(locAllowed))
	if err != nil || !allowed {
		t.Fatalf("staff inventory.catalog.read on allowed loc = (%t, %v), want (true, nil)", allowed, err)
	}
	allowed, err = ContextHasPermission(staffCtx, PermInventoryCatalogRead, LocationScope(locAllowed), LocationScope(locDenied))
	if err != nil || allowed {
		t.Fatalf("staff inventory.catalog.read across denied loc = (%t, %v), want (false, nil)", allowed, err)
	}
}

func TestContextSubjectAndForbiddenErrors(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteAllowed := uuid.NewString()
	siteDenied := uuid.NewString()

	store := memstore.New()
	store.SetRoles(orgID, SystemRoles())
	store.SetAssignments(orgID, "site-mgr", []authorization.Assignment{
		{OrgID: orgID, Subject: "site-mgr", RoleKey: string(RoleSiteManager), Scope: SiteScope(siteAllowed)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context: ContextSubject returns "", errors report "forbidden".
	if got := ContextSubject(context.Background()); got != "" {
		t.Fatalf("ContextSubject(background) = %q, want empty", got)
	}
	errMissing := ContextForbiddenError(context.Background(), PermFinanceEntriesRead, SiteScope(siteDenied))
	var fMissing *apierr.Failure
	if !errors.As(errMissing, &fMissing) || fMissing.Status != 403 || fMissing.Code != apierr.Forbidden || fMissing.Reason != "forbidden" || fMissing.MissingPermission != string(PermFinanceEntriesRead) {
		t.Fatalf("ContextForbiddenError(background) = %#v", errMissing)
	}
	if !slices.Contains(fMissing.FixableBy, string(RoleAdmin)) {
		t.Fatalf("ContextForbiddenError(background) FixableBy = %v, want admin included", fMissing.FixableBy)
	}

	// Authenticated principal holding permission on another site -> reason "scope".
	mgrCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID})
	if got := ContextSubject(mgrCtx); got != "site-mgr" {
		t.Fatalf("ContextSubject(mgrCtx) = %q, want site-mgr", got)
	}
	errScope := ContextForbiddenAnyError(mgrCtx, []authorization.Scope{SiteScope(siteDenied)}, PermFinanceEntriesRead, PermFinanceEntriesReadOwn)
	var fScope *apierr.Failure
	if !errors.As(errScope, &fScope) || fScope.Status != 403 || fScope.Code != apierr.Forbidden || fScope.Reason != "scope" || fScope.MissingPermission != string(PermFinanceEntriesRead) {
		t.Fatalf("ContextForbiddenAnyError(other site) = %#v", errScope)
	}

	// Permission missing everywhere -> reason "forbidden".
	errForbidden := ContextPermissionRequiredError(mgrCtx, "modules manage required", PermSettingsModulesManage, SiteScope(siteAllowed))
	var fPerm *apierr.Failure
	if !errors.As(errForbidden, &fPerm) || fPerm.Status != 403 || fPerm.Code != apierr.PermissionRequired || fPerm.Reason != "forbidden" || fPerm.MissingPermission != string(PermSettingsModulesManage) {
		t.Fatalf("ContextPermissionRequiredError(missing) = %#v", errForbidden)
	}
}

func TestAllowedScopesFailClosedWithoutAuthorization(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.New()
	siteID := uuid.NewString()
	locID := uuid.NewString()

	store := memstore.New()
	store.SetRoles(orgID.String(), SystemRoles())
	store.SetAssignments(orgID.String(), "site-mgr", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "site-mgr", RoleKey: string(RoleSiteManager), Scope: SiteScope(siteID)},
	})
	store.SetAssignments(orgID.String(), "loc-staff", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "loc-staff", RoleKey: string(RoleStaff), Scope: LocationScope(locID)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Package-level AllowedSites and AllowedLocations fail closed without authorization.
	for _, tc := range []struct {
		name string
		fn   func(context.Context, authorization.Permission) (bool, []string, error)
		perm authorization.Permission
	}{
		{"identity.AllowedSites", AllowedSites, PermFinanceEntriesRead},
		{"identity.AllowedLocations", AllowedLocations, PermInventoryCatalogRead},
	} {
		all, ids, err := tc.fn(context.Background(), tc.perm)
		if all || len(ids) != 0 || err != nil {
			t.Fatalf("%s(background) = (%t, %v, %v), want (false, [], nil)", tc.name, all, ids, err)
		}
	}

	// Client.AllowedSites and Client.AllowedLocations fail closed without authorization,
	// even when Client.Authorizer is populated.
	client := NewAuthorizedClient(nil, authz)
	for _, tc := range []struct {
		name string
		fn   func(context.Context, authorization.Permission) (bool, []string, error)
		perm authorization.Permission
	}{
		{"Client.AllowedSites", client.AllowedSites, PermFinanceEntriesRead},
		{"Client.AllowedLocations", client.AllowedLocations, PermInventoryCatalogRead},
	} {
		all, ids, err := tc.fn(context.Background(), tc.perm)
		if all || len(ids) != 0 || err != nil {
			t.Fatalf("%s(background) = (%t, %v, %v), want (false, [], nil)", tc.name, all, ids, err)
		}
	}

	// HTTPClient.AllowedSites and HTTPClient.AllowedLocations fail closed before
	// making any HTTP request when ctx carries no authorization.
	httpCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpCalled = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	httpClient := NewHTTPClient(srv.URL, "secret-token", srv.Client())
	for _, tc := range []struct {
		name string
		fn   func(context.Context, authorization.Permission) (bool, []string, error)
		perm authorization.Permission
	}{
		{"HTTPClient.AllowedSites", httpClient.AllowedSites, PermFinanceEntriesRead},
		{"HTTPClient.AllowedLocations", httpClient.AllowedLocations, PermInventoryCatalogRead},
	} {
		orgCtx := tenancy.WithOrg(context.Background(), orgID)
		all, ids, err := tc.fn(orgCtx, tc.perm)
		if all || len(ids) != 0 || err != nil {
			t.Fatalf("%s(no auth) = (%t, %v, %v), want (false, [], nil)", tc.name, all, ids, err)
		}
	}
	if httpCalled {
		t.Fatal("HTTPClient made an HTTP request despite missing authorization context")
	}

	// Positive path still works when WithAuthorization is attached.
	mgrCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID.String()})
	all, ids, err := AllowedSites(mgrCtx, PermFinanceEntriesRead)
	if err != nil || all || !slices.Equal(ids, []string{siteID}) {
		t.Fatalf("AllowedSites(mgrCtx) = (%t, %v, %v), want (false, [%s], nil)", all, ids, err, siteID)
	}
	staffCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "loc-staff", OrgID: orgID.String()})
	all, ids, err = AllowedLocations(staffCtx, PermInventoryCatalogRead)
	if err != nil || all || !slices.Equal(ids, []string{locID}) {
		t.Fatalf("AllowedLocations(staffCtx) = (%t, %v, %v), want (false, [%s], nil)", all, ids, err, locID)
	}
}

func TestHasPermissionOnFailClosed(t *testing.T) {
	if HasPermissionOn(nil, PermUsersAdminsManage) {
		t.Fatal("HasPermissionOn(nil) = true, want false")
	}

	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.New()
	store := memstore.New()
	store.SetRoles(orgID.String(), SystemRoles())
	store.SetAssignments(orgID.String(), "owner-user", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "owner-user", RoleKey: string(RoleOwner)},
	})
	authz := authorization.NewRBAC(catalog, store)
	eval, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Get("/legacy-only", func(c fiber.Ctx) error {
		c.Locals("principal", Principal{Subject: "owner-user", OrgID: orgID, Roles: []authorization.Role{RoleOwner}})
		c.Locals("evaluator", eval)
		if HasPermissionOn(c, PermUsersAdminsManage) {
			return c.SendStatus(fiber.StatusOK)
		}
		return c.SendStatus(fiber.StatusForbidden)
	})
	app.Get("/with-context-auth", func(c fiber.Ctx) error {
		c.SetContext(WithAuthorization(c.Context(), authz, authorization.Principal{Subject: "owner-user", OrgID: orgID.String()}))
		if HasPermissionOn(c, PermUsersAdminsManage) {
			return c.SendStatus(fiber.StatusOK)
		}
		return c.SendStatus(fiber.StatusForbidden)
	})

	respLegacy, err := app.Test(httptest.NewRequest(http.MethodGet, "/legacy-only", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respLegacy.StatusCode != fiber.StatusForbidden {
		t.Fatalf("legacy-only status = %d, want 403 (fail closed without checker/WithAuthorization)", respLegacy.StatusCode)
	}
	_ = respLegacy.Body.Close()

	respAuth, err := app.Test(httptest.NewRequest(http.MethodGet, "/with-context-auth", nil))
	if err != nil {
		t.Fatal(err)
	}
	if respAuth.StatusCode != fiber.StatusOK {
		t.Fatalf("with-context-auth status = %d, want 200", respAuth.StatusCode)
	}
	_ = respAuth.Body.Close()
}
