package sales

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

func TestSalesContextAuthHelpers(t *testing.T) {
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
	store.SetAssignments(orgID, "cashier-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "cashier-a", RoleKey: string(identity.RoleCashier), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	scope, err := siteScopeFor(context.Background(), identity.PermSalesDayCloseRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	if hasDayCloseSitePermission(context.Background(), siteA, identity.PermSalesDayCloseWrite) {
		t.Fatal("hasDayCloseSitePermission(background) = true, want false")
	}
	bgActions := computeDayCloseAllowedActions(context.Background(), DayClose{Status: DayCloseStatusOpen, SiteID: siteA})
	if bgActions == nil || len(bgActions) != 0 {
		t.Fatalf("computeDayCloseAllowedActions(background) = %#v, want non-nil empty", bgActions)
	}
	bgDC := DayClose{Status: DayCloseStatusOpen, SiteID: siteA}
	populateDayCloseAllowedActions(context.Background(), &bgDC)
	if bgDC.AllowedActions == nil || len(bgDC.AllowedActions) != 0 {
		t.Fatalf("populateDayCloseAllowedActions(background) = %#v, want non-nil empty", bgDC.AllowedActions)
	}
	bgItems := []DayClose{{Status: DayCloseStatusOpen, SiteID: siteA}}
	populateDayClosesAllowedActions(context.Background(), bgItems)
	if bgItems[0].AllowedActions == nil || len(bgItems[0].AllowedActions) != 0 {
		t.Fatalf("populateDayClosesAllowedActions(background) = %#v, want non-nil empty", bgItems[0].AllowedActions)
	}
	errBG := requireSiteAnyPermission(context.Background(), siteA, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead)
	var fBG *apierr.Failure
	if !errors.As(errBG, &fBG) || fBG.Status != 403 || fBG.Code != apierr.Forbidden || fBG.Reason != "forbidden" || fBG.MissingPermission != string(identity.PermSalesDayCloseRead) {
		t.Fatalf("requireSiteAnyPermission(background) = %#v, want 403 forbidden", errBG)
	}

	// Site-scoped site_manager on siteA: siteA allowed, siteB refused with reason "scope".
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr", OrgID: orgID})
	scope, err = siteScopeFor(mgrCtx, identity.PermSalesDayCloseRead)
	if err != nil || !scope.Restrict || !slices.Equal(scope.SiteIDs, []uuid.UUID{siteA}) {
		t.Fatalf("siteScopeFor(site-mgr) = (%+v, %v), want [%s]", scope, err, siteA)
	}
	if err := requireSiteAnyPermission(mgrCtx, siteA, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead); err != nil {
		t.Fatalf("requireSiteAnyPermission(site-mgr, siteA) = %v, want nil", err)
	}
	errB := requireSiteAnyPermission(mgrCtx, siteB, identity.PermSalesDayCloseRead, identity.PermSalesChannelsRead)
	var fB *apierr.Failure
	if !errors.As(errB, &fB) || fB.Status != 403 || fB.Reason != "scope" || fB.MissingPermission != string(identity.PermSalesDayCloseRead) {
		t.Fatalf("requireSiteAnyPermission(site-mgr, siteB) = %#v, want 403 scope", errB)
	}

	mgrItems := []DayClose{
		{Status: DayCloseStatusOpen, SiteID: siteA},
		{Status: DayCloseStatusClosed, SiteID: siteA},
		{Status: DayCloseStatusOpen, SiteID: siteB},
		{Status: DayCloseStatusClosed, SiteID: siteB},
	}
	populateDayClosesAllowedActions(mgrCtx, mgrItems)
	if !slices.Equal(mgrItems[0].AllowedActions, dayCloseOpenActions) {
		t.Fatalf("site-mgr siteA open actions = %v, want %v", mgrItems[0].AllowedActions, dayCloseOpenActions)
	}
	if !slices.Equal(mgrItems[1].AllowedActions, []string{ActionReopen}) {
		t.Fatalf("site-mgr siteA closed actions = %v, want [%s]", mgrItems[1].AllowedActions, ActionReopen)
	}
	if len(mgrItems[2].AllowedActions) != 0 || len(mgrItems[3].AllowedActions) != 0 {
		t.Fatalf("site-mgr siteB actions = %v / %v, want empty", mgrItems[2].AllowedActions, mgrItems[3].AllowedActions)
	}

	// Cashier on siteA holds write + finalize, lacks reopen -> reopen denied with reason "forbidden".
	cashierCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "cashier-a", OrgID: orgID})
	if got := computeDayCloseAllowedActions(cashierCtx, DayClose{Status: DayCloseStatusOpen, SiteID: siteA}); !slices.Equal(got, dayCloseOpenActions) {
		t.Fatalf("cashier siteA open actions = %v, want %v", got, dayCloseOpenActions)
	}
	if got := computeDayCloseAllowedActions(cashierCtx, DayClose{Status: DayCloseStatusClosed, SiteID: siteA}); len(got) != 0 {
		t.Fatalf("cashier siteA closed actions = %v, want empty", got)
	}
	errReopen := requireSiteAnyPermission(cashierCtx, siteA, identity.PermSalesDayCloseReopen)
	var fReopen *apierr.Failure
	if !errors.As(errReopen, &fReopen) || fReopen.Status != 403 || fReopen.Reason != "forbidden" || fReopen.MissingPermission != string(identity.PermSalesDayCloseReopen) {
		t.Fatalf("requireSiteAnyPermission(cashier, reopen) = %#v, want 403 forbidden", errReopen)
	}
	errCashierSiteB := requireSiteAnyPermission(cashierCtx, siteB, identity.PermSalesDayCloseWrite)
	var fCashierB *apierr.Failure
	if !errors.As(errCashierSiteB, &fCashierB) || fCashierB.Status != 403 || fCashierB.Reason != "scope" || fCashierB.MissingPermission != string(identity.PermSalesDayCloseWrite) {
		t.Fatalf("requireSiteAnyPermission(cashier, siteB write) = %#v, want 403 scope", errCashierSiteB)
	}

	// Admin holds org-wide permissions across all sites.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	scope, err = siteScopeFor(adminCtx, identity.PermSalesDayCloseRead)
	if err != nil || scope.Restrict {
		t.Fatalf("siteScopeFor(admin) = (%+v, %v), want unrestricted", scope, err)
	}
	if err := requireSiteAnyPermission(adminCtx, siteB, identity.PermSalesDayCloseReopen); err != nil {
		t.Fatalf("requireSiteAnyPermission(admin, siteB reopen) = %v, want nil", err)
	}
	adminDC := DayClose{Status: DayCloseStatusClosed, SiteID: siteB}
	populateDayCloseAllowedActions(adminCtx, &adminDC)
	if !slices.Equal(adminDC.AllowedActions, []string{ActionReopen}) {
		t.Fatalf("populateDayCloseAllowedActions(admin) = %v, want [%s]", adminDC.AllowedActions, ActionReopen)
	}
}
