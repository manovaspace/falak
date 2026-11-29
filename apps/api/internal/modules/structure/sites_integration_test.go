package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	_ "github.com/manovaspace/falak/apps/api/internal/modules/catalog"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestProvisioningCreatesDefaultSite(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}, "pilot")
	if err := prov.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	// Idempotent replay must not insert a duplicate default site.
	if err := prov.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("second ProvisionOrg: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), orgID)
	store := structure.NewPostgresStore(db)
	sites, err := store.ListSites(orgCtx, true)
	if err != nil {
		t.Fatalf("ListSites: %v", err)
	}
	if len(sites) != 1 {
		t.Fatalf("sites count = %d, want 1", len(sites))
	}
	if sites[0].Name != structure.DefaultSiteName || sites[0].Type != structure.SiteBranch || !sites[0].Active {
		t.Fatalf("default site = %+v, want active %q branch", sites[0], structure.DefaultSiteName)
	}

	// Renaming the default site still keeps ProvisionOrg idempotent.
	if _, err := store.RenameSite(orgCtx, sites[0].ID, structure.RenameSiteInput{Name: "قارن"}); err != nil {
		t.Fatalf("RenameSite: %v", err)
	}
	if err := prov.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("ProvisionOrg after rename: %v", err)
	}
	sitesAfter, err := store.ListSites(orgCtx, true)
	if err != nil || len(sitesAfter) != 1 || sitesAfter[0].Name != "قارن" {
		t.Fatalf("sites after rename+reprovision = %+v, err %v", sitesAfter, err)
	}
}

func TestSitesCRUDDeactivationGuardAndTenancy(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgA := uuid.New()
	orgB := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory}, "pilot")
	if err := prov.ProvisionOrg(context.Background(), orgA); err != nil {
		t.Fatalf("provision orgA: %v", err)
	}
	if err := prov.ProvisionOrg(context.Background(), orgB); err != nil {
		t.Fatalf("provision orgB: %v", err)
	}

	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	invStore := inventory.NewPostgresStore(db, identityClient)
	siteStore := structure.NewPostgresStore(db).WithLocationChecker(invStore)
	invStore = invStore.WithSites(siteReaderAdapter{store: siteStore})
	port := structure.NewPort(siteStore, invStore)

	salman, err := siteStore.CreateSite(ctxA, structure.CreateSiteInput{Name: "سلمان", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	renamed, err := siteStore.RenameSite(ctxA, salman.ID, structure.RenameSiteInput{Name: "شعبه سلمان"})
	if err != nil || renamed.Name != "شعبه سلمان" {
		t.Fatalf("RenameSite = (%+v, %v)", renamed, err)
	}

	// Create an active location inside سلمان -> site deactivation must fail with ErrConflict.
	loc, err := invStore.SaveLocation(ctxA, uuid.Nil, models.LocationInput{
		SiteID: salman.ID,
		Code:   "SAL-COLD",
		NameFA: "سردخانه سلمان",
		Type:   "STORAGE",
	})
	if err != nil {
		t.Fatalf("SaveLocation: %v", err)
	}
	if gotSite, ok, err := port.SiteOfLocation(ctxA, loc.ID); err != nil || !ok || gotSite != salman.ID {
		t.Fatalf("SiteOfLocation = (%s, %v, %v), want %s", gotSite, ok, err, salman.ID)
	}
	if err := siteStore.SetSiteActive(ctxA, salman.ID, false); !errors.Is(err, structure.ErrConflict) {
		t.Fatalf("SetSiteActive(false) with active location = %v, want ErrConflict", err)
	}

	// Deactivate the location, then site deactivation succeeds.
	if err := invStore.SetLocationActive(ctxA, loc.ID, false); err != nil {
		t.Fatalf("SetLocationActive(false): %v", err)
	}
	if err := siteStore.SetSiteActive(ctxA, salman.ID, false); err != nil {
		t.Fatalf("SetSiteActive(false) after location inactive: %v", err)
	}
	activeOnly, err := siteStore.ListSites(ctxA, false)
	if err != nil {
		t.Fatalf("ListSites(active only): %v", err)
	}
	for _, s := range activeOnly {
		if s.ID == salman.ID {
			t.Fatalf("deactivated site %s still listed without include_inactive", salman.ID)
		}
	}

	// Tenancy isolation: orgB cannot see, rename, deactivate or probe orgA's site.
	if _, err := siteStore.GetSite(ctxB, salman.ID); !errors.Is(err, structure.ErrNotFound) {
		t.Fatalf("cross-org GetSite = %v, want ErrNotFound", err)
	}
	if _, err := siteStore.RenameSite(ctxB, salman.ID, structure.RenameSiteInput{Name: "X"}); !errors.Is(err, structure.ErrNotFound) {
		t.Fatalf("cross-org RenameSite = %v, want ErrNotFound", err)
	}
	if err := siteStore.SetSiteActive(ctxB, salman.ID, true); !errors.Is(err, structure.ErrNotFound) {
		t.Fatalf("cross-org SetSiteActive = %v, want ErrNotFound", err)
	}
	if exists, err := siteStore.SiteExists(ctxB, salman.ID); err != nil || exists {
		t.Fatalf("cross-org SiteExists = (%v, %v), want (false, nil)", exists, err)
	}
}

type siteReaderAdapter struct{ store *structure.PostgresStore }

func (a siteReaderAdapter) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.store.ListSites(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a siteReaderAdapter) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}
