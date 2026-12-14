package parties

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestPartiesContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.New()
	siteB := uuid.New()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "site-mgr", []authorization.Assignment{
		{OrgID: orgID, Subject: "site-mgr", RoleKey: string(identity.RoleSiteManager), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	scope, err := siteScopeFor(context.Background(), identity.PermPartiesRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	if canUnmaskSensitive(context.Background()) {
		t.Fatal("canUnmaskSensitive(background) = true, want false")
	}
	if actions := (Handler{}).ComputePartyAllowedActions(context.Background(), Party{}); len(actions) != 0 {
		t.Fatalf("ComputePartyAllowedActions(background) = %v, want empty", actions)
	}
	if err := requireEngagementSitePerm(context.Background(), &siteA, identity.PermPartiesWrite); err == nil {
		t.Fatal("requireEngagementSitePerm(background) = nil, want 403")
	}

	// Site-scoped site_manager: siteA allowed, siteB refused with reason "scope", sensitive masked.
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID})
	if canUnmaskSensitive(mgrCtx) {
		t.Fatal("canUnmaskSensitive(site_manager) = true, want false")
	}
	if err := requireEngagementSitePerm(mgrCtx, &siteA, identity.PermPartiesWrite); err != nil {
		t.Fatalf("requireEngagementSitePerm(siteA) = %v, want nil", err)
	}
	errB := requireEngagementSitePerm(mgrCtx, &siteB, identity.PermPartiesWrite)
	var fB *apierr.Failure
	if !errors.As(errB, &fB) || fB.Status != 403 || fB.Reason != "scope" || fB.MissingPermission != string(identity.PermPartiesWrite) {
		t.Fatalf("requireEngagementSitePerm(siteB) = %#v, want 403 scope", errB)
	}

	// Admin: sensitive unmasked and org-wide actions populated.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	if !canUnmaskSensitive(adminCtx) {
		t.Fatal("canUnmaskSensitive(admin) = false, want true")
	}
	if actions := (Handler{}).ComputePartyAllowedActions(adminCtx, Party{}); len(actions) == 0 {
		t.Fatal("ComputePartyAllowedActions(admin) = empty, want actions")
	}
}
