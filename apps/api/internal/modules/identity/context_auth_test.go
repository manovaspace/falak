package identity

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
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
