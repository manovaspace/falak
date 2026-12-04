package assets_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func ptr[T any](v T) *T { return &v }

func TestAssetsStoreLifecycleHistoryAndRevisions(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgID := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{
		entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModuleAssets,
	}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	structStore := structure.NewPostgresStore(db)
	sites, err := structStore.ListSites(orgCtx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: %v", err)
	}
	siteA := sites[0].ID
	siteBObj, err := structStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه دوم", Type: structure.SiteBranch, ActorSubject: "setup"})
	if err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	siteB := siteBObj.ID

	store := assets.NewPostgresStore(db)
	class, err := store.CreateClass(orgCtx, assets.Class{Name: "یخچال", DepreciationMethod: "none", IsActive: true})
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	if _, err := store.GetClass(orgCtx, uuid.New()); !errors.Is(err, assets.ErrClassNotFound) {
		t.Fatalf("GetClass missing = %v, want ErrClassNotFound", err)
	}

	cost := int64(500000)
	created, err := store.CreateAsset(orgCtx, assets.Asset{
		ID: uuid.New(), ClassID: class.ID, Code: "AST-0001", Name: "یخچال ۱", SiteID: siteA,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-11-01", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "staff-1", ptr("خرید"))
	if err != nil {
		t.Fatalf("CreateAsset: %v", err)
	}
	if created.Version != 1 {
		t.Fatalf("created version = %d, want 1", created.Version)
	}
	if _, err := store.CreateAsset(orgCtx, assets.Asset{
		ID: uuid.New(), ClassID: class.ID, Code: "AST-0001", Name: "دوم", SiteID: siteA,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-11-01", Acquisition: assets.AcquisitionPurchase,
		Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "staff-1", nil); !errors.Is(err, assets.ErrCodeTaken) {
		t.Fatalf("duplicate code = %v, want ErrCodeTaken", err)
	}

	// Edit the name with the current version.
	edited, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-1", ExpectedVersion: ptr(1),
		Apply: func(a *assets.Asset) error { a.Name = "یخچال اصلی"; return nil },
	})
	if err != nil {
		t.Fatalf("UpdateAsset edit: %v", err)
	}
	if edited.Version != 2 || edited.Name != "یخچال اصلی" {
		t.Fatalf("edited = version %d name %q, want 2 and the new name", edited.Version, edited.Name)
	}

	// A stale expected version is refused and changes nothing.
	if _, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-1", ExpectedVersion: ptr(1),
		Apply: func(a *assets.Asset) error { a.Name = "stale"; return nil },
	}); !errors.Is(err, assets.ErrVersionConflict) {
		t.Fatalf("stale update = %v, want ErrVersionConflict", err)
	}

	// Move to site B with a new custodian-less location; history gets 'moved'.
	moved, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-2",
		Apply: func(a *assets.Asset) error {
			a.SiteID = siteB
			a.LocationLabel = ptr("انبار")
			return nil
		},
	})
	if err != nil || moved.SiteID != siteB {
		t.Fatalf("move = (%+v, %v)", moved, err)
	}

	// In repair, then an illegal transition to idle is refused and writes nothing.
	if _, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-2", Apply: func(a *assets.Asset) error { a.Status = assets.StatusInRepair; return nil },
	}); err != nil {
		t.Fatalf("in_repair: %v", err)
	}
	if _, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-2", Apply: func(a *assets.Asset) error { a.Status = assets.StatusIdle; return nil },
	}); err == nil {
		t.Fatal("in_repair -> idle was accepted by the store")
	}
	// Disposal without a kind is refused by the store.
	if _, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-2", Apply: func(a *assets.Asset) error { a.Status = assets.StatusDisposed; return nil },
	}); !errors.Is(err, assets.ErrDisposalKindRequired) {
		t.Fatalf("dispose without kind = %v, want ErrDisposalKindRequired", err)
	}
	disposed, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-3",
		Apply: func(a *assets.Asset) error {
			a.Status = assets.StatusDisposed
			a.DisposalKind = ptr(assets.DisposalSale)
			return nil
		},
	})
	if err != nil || disposed.Status != assets.StatusDisposed || disposed.DisposalKind == nil {
		t.Fatalf("dispose = (%+v, %v)", disposed, err)
	}
	// Disposed is terminal: any further change is refused.
	if _, err := store.UpdateAsset(orgCtx, created.ID, assets.Mutation{
		Actor: "staff-3", Apply: func(a *assets.Asset) error { a.Name = "again"; return nil },
	}); !errors.Is(err, assets.ErrInvalidTransition) {
		t.Fatalf("edit after dispose = %v, want ErrInvalidTransition", err)
	}

	events, err := store.ListEvents(orgCtx, created.ID)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	kinds := map[string]int{}
	for _, e := range events {
		kinds[e.Kind]++
	}
	for _, want := range []string{assets.EventAcquired, assets.EventEdited, assets.EventMoved, assets.EventStatusChanged, assets.EventDisposed} {
		if kinds[want] == 0 {
			t.Fatalf("events %v missing kind %q", kinds, want)
		}
	}

	revs, err := store.ListRevisions(orgCtx, created.ID)
	if err != nil {
		t.Fatalf("ListRevisions: %v", err)
	}
	if len(revs) < 5 || revs[len(revs)-1].Action != "created" || revs[0].Revision != len(revs) {
		t.Fatalf("revisions = %d entries, want created plus updates in order", len(revs))
	}

	// Site-scope read: an empty scope sees nothing, a scope with site B sees it.
	none, total, err := store.ListAssets(orgCtx, assets.ListFilter{Scope: assets.SiteScopeFilter{Restrict: true}, Page: 1, PageSize: 20})
	if err != nil || total != 0 || len(none) != 0 {
		t.Fatalf("empty scope list = (%d, %v)", total, err)
	}
	inB, total, err := store.ListAssets(orgCtx, assets.ListFilter{Scope: assets.SiteScopeFilter{Restrict: true, SiteIDs: []uuid.UUID{siteB}}, Page: 1, PageSize: 20})
	if err != nil || total != 1 || inB[0].ID != created.ID {
		t.Fatalf("site B list = (%d, %v)", total, err)
	}

	// Another organization cannot read the asset.
	otherCtx := tenancy.WithOrg(ctx, uuid.New())
	if _, err := store.GetAsset(otherCtx, created.ID); !errors.Is(err, assets.ErrNotFound) {
		t.Fatalf("cross-org read = %v, want ErrNotFound", err)
	}

	// The history table is append-only, even for the test owner.
	if _, err := db.ExecContext(ctx, `UPDATE assets.asset_events SET note = 'changed' WHERE asset_id = $1`, created.ID); err == nil ||
		!strings.Contains(err.Error(), "append-only") {
		t.Fatalf("update of asset_events = %v, want append-only refusal", err)
	}
}
