package reports

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestReportsContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.New()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "accountant", []authorization.Assignment{
		{OrgID: orgID, Subject: "accountant", RoleKey: string(identity.RoleAccountant), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	scope, err := siteScopeFor(context.Background(), identity.PermReportsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	if canUnmaskPayroll(context.Background()) {
		t.Fatal("canUnmaskPayroll(background) = true, want false")
	}

	// Site-scoped accountant: restricted to siteA, payroll masked.
	accCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "accountant", OrgID: orgID})
	scope, err = siteScopeFor(accCtx, identity.PermReportsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 1 || scope.SiteIDs[0] != siteA {
		t.Fatalf("siteScopeFor(accountant) = (%+v, %v), want [%s]", scope, err, siteA)
	}
	if canUnmaskPayroll(accCtx) {
		t.Fatal("canUnmaskPayroll(accountant) = true, want false")
	}

	// Org-wide admin: unrestricted, payroll unmasked.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	scope, err = siteScopeFor(adminCtx, identity.PermReportsRead)
	if err != nil || scope.Restrict {
		t.Fatalf("siteScopeFor(admin) = (%+v, %v), want unrestricted", scope, err)
	}
	if !canUnmaskPayroll(adminCtx) {
		t.Fatal("canUnmaskPayroll(admin) = false, want true")
	}
}
