package assets_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// countDiscrepancyAdapter is the test twin of the composition root adapter in
// internal/app: it opens and reads discrepancies through the discrepancies port.
type countDiscrepancyAdapter struct{ port discrepancies.Port }

func (a countDiscrepancyAdapter) OpenCountDiscrepancyTx(ctx context.Context, tx *sql.Tx, in assets.CountDiscrepancy) (uuid.UUID, error) {
	detectedAt := in.DetectedAt.UTC()
	siteID := in.SiteID
	created, err := a.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindAssetCountDifference,
		SourceRefs:   []refs.Ref{{Module: "assets", Type: "asset_count_line", ID: in.LineID, Version: 1}},
		Expected:     strconv.FormatInt(in.Expected, 10),
		Actual:       strconv.FormatInt(in.Actual, 10),
		Difference:   strconv.FormatInt(in.Actual-in.Expected, 10),
		Unit:         "unit",
		DetectedAt:   &detectedAt,
		AssignedRole: discrepancies.DefaultOwnerRole(discrepancies.KindAssetCountDifference),
	})
	return created.ID, err
}

func (a countDiscrepancyAdapter) LineDiscrepancies(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	raw, err := a.port.DiscrepanciesBySourceRecords(ctx, "assets", "asset_count_line", ids)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]uuid.UUID{}
	for _, r := range raw {
		out[r.SourceRecordID] = r.DiscrepancyID
	}
	return out, nil
}

// countResolutionAdapter is the test twin of the app's resolution applier.
type countResolutionAdapter struct{ store assets.Store }

func (a countResolutionAdapter) ApplyResolutionTx(ctx context.Context, tx *sql.Tx, e discrepancies.ResolutionEffect) error {
	if e.Discrepancy.Kind != discrepancies.KindAssetCountDifference {
		return nil
	}
	var lineID uuid.UUID
	for _, r := range e.Discrepancy.SourceRefs {
		if r.Module == "assets" && r.Type == "asset_count_line" {
			lineID = r.ID
		}
	}
	err := a.store.ApplyCountResolutionTx(ctx, tx, assets.CountResolution{LineID: lineID, ResolutionKind: e.ResolutionKind, Note: e.Note, Actor: e.Actor})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, assets.ErrCountResolutionForbidden):
		return discrepancies.ErrResolutionForbidden
	case errors.Is(err, assets.ErrCountResolutionRefused):
		return errors.Join(discrepancies.ErrResolutionRefused, err)
	default:
		return err
	}
}

func TestAssetCountsCloseAndResolveFlow(t *testing.T) {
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
	disc := discrepancies.NewPostgresStore(db).WithResolutionApplier(countResolutionAdapter{store: store})
	port := countDiscrepancyAdapter{port: discrepancies.NewPort(disc)}
	class, err := store.CreateClass(orgCtx, assets.Class{Name: "یخچال", DepreciationMethod: "none", IsActive: true})
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	mk := func(code string, site uuid.UUID, status assets.Status) uuid.UUID {
		id := uuid.New()
		if _, err := store.CreateAsset(orgCtx, assets.Asset{
			ID: id, ClassID: class.ID, Code: code, Name: code, SiteID: site,
			Ownership: assets.OwnershipOwned, AcquiredOn: "2026-11-01", Acquisition: assets.AcquisitionPurchase,
			Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
		}, "setup", nil); err != nil {
			t.Fatalf("CreateAsset %s: %v", code, err)
		}
		if status != assets.StatusInService {
			if _, err := store.UpdateAsset(orgCtx, id, assets.Mutation{Actor: "setup", Apply: func(a *assets.Asset) error {
				a.Status = status
				return nil
			}}); err != nil {
				t.Fatalf("status %s: %v", code, err)
			}
		}
		return id
	}
	found := mk("AST-1", siteA, assets.StatusInService)
	wrongLoc := mk("AST-2", siteA, assets.StatusInService)
	missing := mk("AST-3", siteA, assets.StatusInService)
	idleMissing := mk("AST-4", siteA, assets.StatusIdle)
	elsewhere := mk("AST-5", siteB, assets.StatusInService)

	count, err := store.OpenCount(orgCtx, siteA, "mgr")
	if err != nil {
		t.Fatalf("OpenCount: %v", err)
	}
	if _, err := store.OpenCount(orgCtx, siteA, "mgr"); !errors.Is(err, assets.ErrCountAlreadyOpen) {
		t.Fatalf("second open = %v, want ErrCountAlreadyOpen", err)
	}
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: wrongLoc, Result: assets.ResultWrongLocation}); !errors.Is(err, assets.ErrCountLineInvalid) {
		t.Fatalf("wrong_location without label = %v, want ErrCountLineInvalid", err)
	}
	label := "انبار ۲"
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: wrongLoc, Result: assets.ResultWrongLocation, FoundLocationLabel: &label}); err != nil {
		t.Fatalf("record wrong_location: %v", err)
	}
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: found, Result: assets.ResultFound}); err != nil {
		t.Fatalf("record found: %v", err)
	}
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: elsewhere, Result: assets.ResultFound}); !errors.Is(err, assets.ErrCountLineInvalid) {
		t.Fatalf("found on other site = %v, want ErrCountLineInvalid", err)
	}
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: elsewhere, Result: assets.ResultUnexpected}); err != nil {
		t.Fatalf("record unexpected: %v", err)
	}

	// Two closes at once: exactly one creates the discrepancies.
	var wg sync.WaitGroup
	var mu sync.Mutex
	opened := 0
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, n, err := store.CloseCount(orgCtx, count.ID, "mgr", port)
			errs[i] = err
			mu.Lock()
			opened += n
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent close: %v", err)
		}
	}
	// wrong_location, unexpected, missing (AST-3) and missing idle (AST-4).
	if opened != 4 {
		t.Fatalf("concurrent closes opened %d discrepancies, want 4", opened)
	}
	_, total, err := disc.List(orgCtx, discrepancies.ListFilter{Page: 1, PageSize: 50})
	if err != nil || total != 4 {
		t.Fatalf("discrepancies after close = %d (err %v), want 4", total, err)
	}
	// A later close creates nothing.
	closed, n, err := store.CloseCount(orgCtx, count.ID, "mgr", port)
	if err != nil || n != 0 || closed.Status != assets.CountClosed {
		t.Fatalf("second close = status %s opened %d err %v", closed.Status, n, err)
	}
	if _, total, _ := disc.List(orgCtx, discrepancies.ListFilter{Page: 1, PageSize: 50}); total != 4 {
		t.Fatalf("discrepancies after second close = %d, want 4", total)
	}
	if _, err := store.RecordCountLine(orgCtx, count.ID, "staff", assets.LineInput{AssetID: missing, Result: assets.ResultFound}); !errors.Is(err, assets.ErrCountNotOpen) {
		t.Fatalf("record on closed count = %v, want ErrCountNotOpen", err)
	}

	lines, err := store.ListCountLines(orgCtx, count.ID)
	if err != nil {
		t.Fatalf("ListCountLines: %v", err)
	}
	lineFor := func(asset uuid.UUID) assets.AssetCountLine {
		for _, l := range lines {
			if l.AssetID == asset {
				return l
			}
		}
		t.Fatalf("no line for asset %s", asset)
		return assets.AssetCountLine{}
	}
	discFor := func(asset uuid.UUID) uuid.UUID {
		m, err := port.LineDiscrepancies(orgCtx, []uuid.UUID{lineFor(asset).ID})
		if err != nil || m[lineFor(asset).ID] == uuid.Nil {
			t.Fatalf("no discrepancy for asset %s: %v", asset, err)
		}
		return m[lineFor(asset).ID]
	}
	missingDisc := discFor(missing)

	// Resolution without assets.counts.manage is refused and changes nothing.
	noPerm := identity.WithAuthorization(orgCtx, grantChecker{}, authorization.Principal{Subject: "mgr", OrgID: orgID.String()})
	if _, err := disc.Resolve(noPerm, missingDisc, discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); !errors.Is(err, discrepancies.ErrResolutionForbidden) {
		t.Fatalf("resolve without counts.manage = %v, want ErrResolutionForbidden", err)
	}
	// Permission on site B only is refused for a site A discrepancy.
	wrongSite := identity.WithAuthorization(orgCtx, grantChecker{sites: []uuid.UUID{siteB}}, authorization.Principal{Subject: "mgr", OrgID: orgID.String()})
	if _, err := disc.Resolve(wrongSite, missingDisc, discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); !errors.Is(err, discrepancies.ErrResolutionForbidden) {
		t.Fatalf("resolve on wrong site = %v, want ErrResolutionForbidden", err)
	}
	if got, _ := store.GetAsset(orgCtx, missing); got.Status != assets.StatusInService {
		t.Fatalf("asset changed by refused resolve: %s", got.Status)
	}

	mgr := identity.WithAuthorization(orgCtx, grantChecker{sites: []uuid.UUID{siteA}}, authorization.Principal{Subject: "mgr", OrgID: orgID.String()})
	// Missing asset: corrected marks it lost with an event.
	if _, err := disc.Resolve(mgr, missingDisc, discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); err != nil {
		t.Fatalf("resolve missing: %v", err)
	}
	if got, _ := store.GetAsset(orgCtx, missing); got.Status != assets.StatusLost {
		t.Fatalf("missing asset status = %s, want lost", got.Status)
	}
	events, err := store.ListEvents(orgCtx, missing)
	if err != nil {
		t.Fatal(err)
	}
	hasLost := false
	for _, ev := range events {
		if ev.Kind == assets.EventStatusChanged && ev.ToStatus != nil && *ev.ToStatus == "lost" {
			hasLost = true
		}
	}
	if !hasLost {
		t.Fatalf("no status_changed to lost event for missing asset")
	}

	// Wrong location: corrected moves the asset to the location found.
	if _, err := disc.Resolve(mgr, discFor(wrongLoc), discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); err != nil {
		t.Fatalf("resolve wrong_location: %v", err)
	}
	if got, _ := store.GetAsset(orgCtx, wrongLoc); got.LocationLabel == nil || *got.LocationLabel != label {
		t.Fatalf("location after correction = %v, want %s", got.LocationLabel, label)
	}

	// Idle asset cannot go lost (idle -> lost is not a transition): refused,
	// the discrepancy stays open and the asset is unchanged.
	idleDisc := discFor(idleMissing)
	if _, err := disc.Resolve(mgr, idleDisc, discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); !errors.Is(err, discrepancies.ErrResolutionRefused) {
		t.Fatalf("resolve idle missing = %v, want ErrResolutionRefused", err)
	}
	if got, _ := disc.Get(orgCtx, idleDisc); got.Status != discrepancies.StatusOpen {
		t.Fatalf("refused discrepancy status = %s, want open", got.Status)
	}
	if got, _ := store.GetAsset(orgCtx, idleMissing); got.Status != assets.StatusIdle {
		t.Fatalf("idle asset changed by refused resolve: %s", got.Status)
	}

	// Explained resolutions change nothing and need no asset change.
	if _, err := disc.Resolve(mgr, idleDisc, discrepancies.ResolveInput{ResolutionKind: "explained", ActorSubject: "mgr"}); err != nil {
		t.Fatalf("resolve idle explained: %v", err)
	}
	if _, err := disc.Resolve(mgr, missingDisc, discrepancies.ResolveInput{ResolutionKind: "corrected", ActorSubject: "mgr"}); !errors.Is(err, discrepancies.ErrAlreadyClosed) {
		t.Fatalf("second resolve = %v, want ErrAlreadyClosed", err)
	}
}

// grantChecker grants assets.counts.manage on the listed sites (none when nil).
type grantChecker struct{ sites []uuid.UUID }

func (g grantChecker) Check(_ context.Context, _ authorization.Principal, perm authorization.Permission, res authorization.Resource) (authorization.Decision, error) {
	if perm != identity.PermAssetsCountsManage {
		return authorization.Decision{}, nil
	}
	for _, sc := range res.Scopes {
		id, err := uuid.Parse(sc.ID)
		if err != nil || !containsSite(g.sites, id) {
			return authorization.Decision{}, nil
		}
	}
	return authorization.Decision{Allowed: len(res.Scopes) > 0 && len(g.sites) > 0}, nil
}

func (g grantChecker) AllowedScopes(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
	return false, nil, nil
}
