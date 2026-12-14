package assets

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestAssetsContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.New()
	siteB := uuid.New()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "supervisor-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "supervisor-a", RoleKey: string(identity.RoleSupervisor), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "mgr-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "mgr-a", RoleKey: string(identity.RoleSiteManager), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed across scope, permissions, and cost masking.
	scope, err := siteScopeFor(context.Background(), identity.PermAssetsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	if hasSitePermission(context.Background(), siteA, identity.PermAssetsRead) {
		t.Fatal("hasSitePermission(background) = true, want false")
	}
	if canSeeCost(context.Background(), siteA) {
		t.Fatal("canSeeCost(background) = true, want false")
	}
	errMissing := requireSitePermission(context.Background(), siteA, identity.PermAssetsRead)
	var fMissing *apierr.Failure
	if !errors.As(errMissing, &fMissing) || fMissing.Status != 403 || fMissing.Reason != "forbidden" || fMissing.MissingPermission != string(identity.PermAssetsRead) {
		t.Fatalf("requireSitePermission(background) = %#v, want 403 forbidden", errMissing)
	}

	cost := int64(9000)
	bgAsset := Asset{SiteID: siteA, CostMinorUnits: &cost}
	maskAsset(context.Background(), &bgAsset)
	if bgAsset.CostMinorUnits != nil || !bgAsset.CostMasked {
		t.Fatalf("maskAsset(background) = (cost=%v, masked=%t), want masked", bgAsset.CostMinorUnits, bgAsset.CostMasked)
	}

	bgDraft := Draft{SiteID: siteA, CostMinorUnits: &cost}
	maskDraft(context.Background(), &bgDraft)
	if bgDraft.CostMinorUnits != nil || !bgDraft.CostMasked {
		t.Fatalf("maskDraft(background) = (cost=%v, masked=%t), want masked", bgDraft.CostMinorUnits, bgDraft.CostMasked)
	}

	bgRevs := []Revision{{
		Snapshot: map[string]any{"name": "Chair", "cost_minor_units": int64(9000)},
		Changes: []revisions.Change{
			{Field: "name", Before: "A", After: "Chair"},
			{Field: "cost_minor_units", Before: 100, After: 9000},
		},
	}}
	maskedRevs := maskRevisions(context.Background(), siteA, bgRevs)
	if _, exists := maskedRevs[0].Snapshot["cost_minor_units"]; exists || len(maskedRevs[0].Changes) != 1 || maskedRevs[0].Changes[0].Field != "name" {
		t.Fatalf("maskRevisions(background) = %#v, want cost stripped", maskedRevs)
	}

	// Supervisor on siteA: siteA read allowed, siteB read -> 403 "scope", write on siteA -> 403 "forbidden", cost masked.
	supCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "supervisor-a", OrgID: orgID})
	scope, err = siteScopeFor(supCtx, identity.PermAssetsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 1 || scope.SiteIDs[0] != siteA {
		t.Fatalf("siteScopeFor(supervisor) = (%+v, %v), want [%s]", scope, err, siteA)
	}
	if err := requireSitePermission(supCtx, siteA, identity.PermAssetsRead); err != nil {
		t.Fatalf("requireSitePermission(supervisor, siteA, read) = %v, want nil", err)
	}
	errScope := requireSitePermission(supCtx, siteB, identity.PermAssetsRead)
	var fScope *apierr.Failure
	if !errors.As(errScope, &fScope) || fScope.Status != 403 || fScope.Reason != "scope" || fScope.MissingPermission != string(identity.PermAssetsRead) {
		t.Fatalf("requireSitePermission(supervisor, siteB, read) = %#v, want 403 scope", errScope)
	}
	errForbidden := requireSitePermission(supCtx, siteA, identity.PermAssetsWrite)
	var fForbidden *apierr.Failure
	if !errors.As(errForbidden, &fForbidden) || fForbidden.Status != 403 || fForbidden.Reason != "forbidden" || fForbidden.MissingPermission != string(identity.PermAssetsWrite) {
		t.Fatalf("requireSitePermission(supervisor, siteA, write) = %#v, want 403 forbidden", errForbidden)
	}
	if canSeeCost(supCtx, siteA) {
		t.Fatal("canSeeCost(supervisor, siteA) = true, want false")
	}
	supAsset := Asset{SiteID: siteA, CostMinorUnits: &cost}
	maskAsset(supCtx, &supAsset)
	if supAsset.CostMinorUnits != nil || !supAsset.CostMasked {
		t.Fatalf("maskAsset(supervisor, siteA) = (cost=%v, masked=%t), want masked", supAsset.CostMinorUnits, supAsset.CostMasked)
	}

	// Site manager on siteA: cost unmasked on siteA, masked on siteB, siteB cost -> 403 "scope".
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "mgr-a", OrgID: orgID})
	if !canSeeCost(mgrCtx, siteA) || canSeeCost(mgrCtx, siteB) {
		t.Fatal("canSeeCost(site_manager) mismatch: want true on siteA and false on siteB")
	}
	mgrAssetA := Asset{SiteID: siteA, CostMinorUnits: &cost}
	maskAsset(mgrCtx, &mgrAssetA)
	if mgrAssetA.CostMinorUnits == nil || *mgrAssetA.CostMinorUnits != cost || mgrAssetA.CostMasked {
		t.Fatalf("maskAsset(site_manager, siteA) = (cost=%v, masked=%t), want unmasked", mgrAssetA.CostMinorUnits, mgrAssetA.CostMasked)
	}
	mgrDraftA := Draft{SiteID: siteA, CostMinorUnits: &cost}
	maskDraft(mgrCtx, &mgrDraftA)
	if mgrDraftA.CostMinorUnits == nil || *mgrDraftA.CostMinorUnits != cost || mgrDraftA.CostMasked {
		t.Fatalf("maskDraft(site_manager, siteA) = (cost=%v, masked=%t), want unmasked", mgrDraftA.CostMinorUnits, mgrDraftA.CostMasked)
	}
	mgrRevs := []Revision{{
		Snapshot: map[string]any{"cost_minor_units": int64(9000)},
		Changes:  []revisions.Change{{Field: "cost_minor_units", Before: 100, After: 9000}},
	}}
	unmaskedRevs := maskRevisions(mgrCtx, siteA, mgrRevs)
	if _, exists := unmaskedRevs[0].Snapshot["cost_minor_units"]; !exists || len(unmaskedRevs[0].Changes) != 1 {
		t.Fatalf("maskRevisions(site_manager, siteA) = %#v, want cost preserved", unmaskedRevs)
	}
	errCostScope := requireSitePermission(mgrCtx, siteB, identity.PermAssetsCostRead)
	var fCostScope *apierr.Failure
	if !errors.As(errCostScope, &fCostScope) || fCostScope.Status != 403 || fCostScope.Reason != "scope" {
		t.Fatalf("requireSitePermission(site_manager, siteB, cost.read) = %#v, want 403 scope", errCostScope)
	}

	// Org-wide admin: unrestricted scope and unmasked cost on both sites.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	scope, err = siteScopeFor(adminCtx, identity.PermAssetsRead)
	if err != nil || scope.Restrict {
		t.Fatalf("siteScopeFor(admin) = (%+v, %v), want unrestricted", scope, err)
	}
	if !canSeeCost(adminCtx, siteA) || !canSeeCost(adminCtx, siteB) {
		t.Fatal("canSeeCost(admin) should be true for all sites")
	}
}
