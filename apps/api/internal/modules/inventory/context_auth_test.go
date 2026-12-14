package inventory

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestInventoryContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.New()
	locA := uuid.New()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "site-mgr", []authorization.Assignment{
		{OrgID: orgID, Subject: "site-mgr", RoleKey: string(identity.RoleSiteManager), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "supervisor", []authorization.Assignment{
		{OrgID: orgID, Subject: "supervisor", RoleKey: string(identity.RoleSupervisor), Scope: identity.LocationScope(locA.String())},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	if canReadInventoryCost(context.Background()) {
		t.Fatal("canReadInventoryCost(background) = true, want false")
	}
	scope, err := stockScopeFor(context.Background(), nil)
	if err != nil || scope.Visible {
		t.Fatalf("stockScopeFor(background) = (%+v, %v), want Visible=false", scope, err)
	}

	// Site manager has inventory.cost.read on siteA.
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID})
	if !canReadInventoryCost(mgrCtx) {
		t.Fatal("canReadInventoryCost(site-mgr) = false, want true")
	}

	// Location-scoped supervisor lacks inventory.cost.read; stockScopeFor restricts to locA.
	supCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "supervisor", OrgID: orgID})
	if canReadInventoryCost(supCtx) {
		t.Fatal("canReadInventoryCost(supervisor) = true, want false")
	}
	scope, err = stockScopeFor(supCtx, nil)
	if err != nil || !scope.Visible || !scope.RestrictLocations || len(scope.AllowedLocations) != 1 || scope.AllowedLocations[0] != locA {
		t.Fatalf("stockScopeFor(supervisor) = (%+v, %v), want [%s]", scope, err, locA)
	}
}
