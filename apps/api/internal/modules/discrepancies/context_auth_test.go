package discrepancies

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestDiscrepanciesContextAuthHelpers(t *testing.T) {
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
	store.SetAssignments(orgID, "accountant", []authorization.Assignment{
		{OrgID: orgID, Subject: "accountant", RoleKey: string(identity.RoleAccountant)},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	scope, err := siteScopeFor(context.Background(), identity.PermDiscrepanciesRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	if canResolveDiscrepancy(context.Background(), &siteA) {
		t.Fatal("canResolveDiscrepancy(background, siteA) = true, want false")
	}
	if canResolveDiscrepancy(context.Background(), nil) {
		t.Fatal("canResolveDiscrepancy(background, nil) = true, want false")
	}
	bgActions := computeAllowedActions(context.Background(), Discrepancy{Status: StatusOpen, SiteID: &siteA})
	if bgActions == nil || len(bgActions) != 0 {
		t.Fatalf("computeAllowedActions(background) = %#v, want non-nil empty", bgActions)
	}
	bgItem := Discrepancy{Status: StatusOpen, SiteID: &siteA}
	populateAllowedActions(context.Background(), &bgItem)
	if bgItem.AllowedActions == nil || len(bgItem.AllowedActions) != 0 {
		t.Fatalf("populateAllowedActions(background) = %#v, want non-nil empty", bgItem.AllowedActions)
	}
	bgItems := []Discrepancy{{Status: StatusOpen, SiteID: &siteA}}
	populateManyAllowedActions(context.Background(), bgItems)
	if bgItems[0].AllowedActions == nil || len(bgItems[0].AllowedActions) != 0 {
		t.Fatalf("populateManyAllowedActions(background) = %#v, want non-nil empty", bgItems[0].AllowedActions)
	}
	errBG := requireSitePermission(context.Background(), &siteA, identity.PermDiscrepanciesRead)
	var fBG *apierr.Failure
	if !errors.As(errBG, &fBG) || fBG.Status != 403 || fBG.Code != apierr.Forbidden || fBG.Reason != "forbidden" || fBG.MissingPermission != string(identity.PermDiscrepanciesRead) {
		t.Fatalf("requireSitePermission(background, siteA) = %#v, want 403 forbidden", errBG)
	}
	if err := requireSitePermission(context.Background(), nil, identity.PermDiscrepanciesRead); !errors.As(err, &fBG) || fBG.Status != 403 || fBG.Reason != "forbidden" {
		t.Fatalf("requireSitePermission(background, nil) = %#v, want 403 forbidden", err)
	}

	// Site-scoped site_manager on siteA: siteA allowed, siteB refused with reason "scope".
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID})
	scope, err = siteScopeFor(mgrCtx, identity.PermDiscrepanciesRead)
	if err != nil || !scope.Restrict || !slices.Equal(scope.SiteIDs, []uuid.UUID{siteA}) {
		t.Fatalf("siteScopeFor(site-mgr) = (%+v, %v), want [%s]", scope, err, siteA)
	}
	if err := requireSitePermission(mgrCtx, &siteA, identity.PermDiscrepanciesResolve); err != nil {
		t.Fatalf("requireSitePermission(site-mgr, siteA) = %v, want nil", err)
	}
	errB := requireSitePermission(mgrCtx, &siteB, identity.PermDiscrepanciesResolve)
	var fB *apierr.Failure
	if !errors.As(errB, &fB) || fB.Status != 403 || fB.Reason != "scope" || fB.MissingPermission != string(identity.PermDiscrepanciesResolve) {
		t.Fatalf("requireSitePermission(site-mgr, siteB) = %#v, want 403 scope", errB)
	}
	errNil := requireSitePermission(mgrCtx, nil, identity.PermDiscrepanciesResolve)
	var fNil *apierr.Failure
	if !errors.As(errNil, &fNil) || fNil.Status != 403 || fNil.Reason != "forbidden" || fNil.MissingPermission != string(identity.PermDiscrepanciesResolve) {
		t.Fatalf("requireSitePermission(site-mgr, nil) = %#v, want 403 forbidden", errNil)
	}

	mgrItems := []Discrepancy{
		{Status: StatusOpen, SiteID: &siteA},
		{Status: StatusOpen, SiteID: &siteB},
		{Status: StatusOpen},
		{Status: StatusResolved, SiteID: &siteA},
	}
	populateManyAllowedActions(mgrCtx, mgrItems)
	if !slices.Equal(mgrItems[0].AllowedActions, allDiscrepancyActions) {
		t.Fatalf("siteA open actions = %v, want %v", mgrItems[0].AllowedActions, allDiscrepancyActions)
	}
	if len(mgrItems[1].AllowedActions) != 0 || len(mgrItems[2].AllowedActions) != 0 || len(mgrItems[3].AllowedActions) != 0 {
		t.Fatalf("unexpected actions for siteB/nil/resolved = %v, %v, %v", mgrItems[1].AllowedActions, mgrItems[2].AllowedActions, mgrItems[3].AllowedActions)
	}

	// Org-wide accountant holds discrepancies.read only, missing discrepancies.resolve -> reason "forbidden".
	acctCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "accountant", OrgID: orgID})
	scope, err = siteScopeFor(acctCtx, identity.PermDiscrepanciesRead)
	if err != nil || scope.Restrict {
		t.Fatalf("siteScopeFor(accountant) = (%+v, %v), want unrestricted", scope, err)
	}
	if err := requireSitePermission(acctCtx, &siteB, identity.PermDiscrepanciesRead); err != nil {
		t.Fatalf("requireSitePermission(accountant, read) = %v, want nil", err)
	}
	errResolve := requireSitePermission(acctCtx, &siteB, identity.PermDiscrepanciesResolve)
	var fResolve *apierr.Failure
	if !errors.As(errResolve, &fResolve) || fResolve.Status != 403 || fResolve.Reason != "forbidden" || fResolve.MissingPermission != string(identity.PermDiscrepanciesResolve) {
		t.Fatalf("requireSitePermission(accountant, resolve) = %#v, want 403 forbidden", errResolve)
	}
	if got := computeAllowedActions(acctCtx, Discrepancy{Status: StatusOpen, SiteID: &siteA}); len(got) != 0 {
		t.Fatalf("computeAllowedActions(accountant) = %v, want empty", got)
	}

	// Admin holds org-wide resolve across all sites and unscoped items.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	if err := requireSitePermission(adminCtx, nil, identity.PermDiscrepanciesResolve); err != nil {
		t.Fatalf("requireSitePermission(admin, nil) = %v, want nil", err)
	}
	adminItem := Discrepancy{Status: StatusOpen}
	populateAllowedActions(adminCtx, &adminItem)
	if !slices.Equal(adminItem.AllowedActions, allDiscrepancyActions) {
		t.Fatalf("populateAllowedActions(admin) = %v, want %v", adminItem.AllowedActions, allDiscrepancyActions)
	}
}
