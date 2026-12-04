package assets_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// billFixture is one organization with a site, a class and the bill-driven store.
type billFixture struct {
	t       *testing.T
	db      *sql.DB
	ctx     context.Context
	org     uuid.UUID
	store   *assets.PostgresStore
	site    uuid.UUID
	class   uuid.UUID
	expense uuid.UUID
	line    uuid.UUID
}

func newBillFixture(t *testing.T) billFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	org := uuid.New()
	base := context.Background()
	prov := provisioning.NewStore(db, []entitlements.Module{
		entitlements.ModuleInventory, entitlements.ModuleFinance, entitlements.ModuleAssets,
	}, "pilot")
	if err := prov.ProvisionOrg(base, org); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	ctx := tenancy.WithOrg(base, org)
	sites, err := structure.NewPostgresStore(db).ListSites(ctx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: %v", err)
	}
	store := assets.NewPostgresStore(db)
	class, err := store.CreateClass(ctx, assets.Class{Name: "یخچال", DepreciationMethod: "none", IsActive: true, ServiceIntervalDays: int32Ptr(90)})
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	return billFixture{t: t, db: db, ctx: ctx, org: org, store: store, site: sites[0].ID,
		class: class.ID, expense: uuid.New(), line: uuid.New()}
}

func int32Ptr(v int32) *int32 { return &v }

// posted builds a finance.asset_line.posted envelope for one line with the given
// kind. Each call makes a new envelope id, as a re-emission does.
func (f billFixture) posted(kind string, lineID uuid.UUID, qty int, split string, amount string, assetID *uuid.UUID) messagebus.Envelope {
	f.t.Helper()
	row := map[string]any{
		"line_id": lineID.String(), "kind": kind, "description": "یخچال صنعتی",
		"quantity": qty, "split": split, "site_id": f.site.String(), "amount_minor_units": amount,
	}
	if assetID != nil {
		row["asset_id"] = assetID.String()
	}
	payload := map[string]any{
		"expense_id": f.expense.String(), "occurred_on": "2026-11-01", "currency_code": "IRR",
		"lines": []any{row},
	}
	env, err := outbox.NewCrossModuleEnvelope(assets.SubjectAssetLinePosted, f.expense, f.org, "u-manager", payload)
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

func (f billFixture) voided(lineIDs ...uuid.UUID) messagebus.Envelope {
	f.t.Helper()
	ids := make([]string, len(lineIDs))
	for i, id := range lineIDs {
		ids[i] = id.String()
	}
	env, err := outbox.NewCrossModuleEnvelope(assets.SubjectAssetLineVoided, f.expense, f.org, "u-manager",
		map[string]any{"expense_id": f.expense.String(), "line_ids": ids})
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

func (f billFixture) draftCount(lineID uuid.UUID, status string) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM assets.asset_drafts
		WHERE org_id=$1 AND source_line_id=$2 AND status=$3`, f.org, lineID, status).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f billFixture) apply(env messagebus.Envelope) {
	f.t.Helper()
	if err := f.store.ApplyAssetLinePosted(f.ctx, env); err != nil {
		f.t.Fatalf("apply posted: %v", err)
	}
}

func (f billFixture) applyVoid(env messagebus.Envelope) {
	f.t.Helper()
	if err := f.store.ApplyAssetLineVoided(f.ctx, env); err != nil {
		f.t.Fatalf("apply voided: %v", err)
	}
}

func TestAssetLinePostedReplayAndReemissionCreateNoDuplicateDrafts(t *testing.T) {
	f := newBillFixture(t)
	first := f.posted("register", f.line, 3, "per_unit", "300", nil)
	f.apply(first)
	f.apply(first)                                                   // redelivery of the same envelope
	f.apply(f.posted("register", f.line, 3, "per_unit", "300", nil)) // re-emission, new envelope id
	if got := f.draftCount(f.line, assets.DraftOpen); got != 3 {
		t.Fatalf("open drafts = %d, want 3 (one per unit)", got)
	}
	drafts, err := f.store.ListDrafts(f.ctx, assets.SiteScopeFilter{})
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, d := range drafts {
		if d.CostMinorUnits == nil {
			t.Fatal("draft without cost")
		}
		total += *d.CostMinorUnits
		if d.Quantity != 1 || d.SellerPartyID != nil {
			t.Fatalf("draft quantity/seller = %d/%v, want 1/nil", d.Quantity, d.SellerPartyID)
		}
	}
	if total != 300 {
		t.Fatalf("draft cost total = %d, want 300 (shared, not doubled)", total)
	}
}

func TestGroupSplitCreatesOneDraftAndCompletionAssignsServerCode(t *testing.T) {
	f := newBillFixture(t)
	f.apply(f.posted("register", f.line, 20, "group", "2000", nil))
	if got := f.draftCount(f.line, assets.DraftOpen); got != 1 {
		t.Fatalf("group drafts = %d, want 1", got)
	}
	drafts, err := f.store.ListDrafts(f.ctx, assets.SiteScopeFilter{})
	if err != nil || len(drafts) != 1 {
		t.Fatalf("ListDrafts = %d, %v", len(drafts), err)
	}
	asset, err := f.store.CompleteDraft(f.ctx, drafts[0].ID, assets.CompleteInput{ClassID: f.class, Name: nil}, "u-manager")
	if err != nil {
		t.Fatalf("CompleteDraft: %v", err)
	}
	if asset.Code != "AST-0001" || asset.Quantity != 20 || asset.CostMinorUnits == nil || *asset.CostMinorUnits != 2000 {
		t.Fatalf("asset = code %q qty %d cost %v", asset.Code, asset.Quantity, asset.CostMinorUnits)
	}
	if _, err := f.store.CompleteDraft(f.ctx, drafts[0].ID, assets.CompleteInput{ClassID: f.class}, "u-manager"); !errors.Is(err, assets.ErrDraftNotOpen) {
		t.Fatalf("second completion err = %v, want ErrDraftNotOpen", err)
	}
	if got := f.draftCount(f.line, assets.DraftCompleted); got != 1 {
		t.Fatalf("completed drafts = %d, want 1", got)
	}
}

func TestVoidBeforePostLeavesNothingAndRedeliveredVoidIsNoOp(t *testing.T) {
	f := newBillFixture(t)
	void := f.voided(f.line)
	f.applyVoid(void)
	f.applyVoid(f.voided(f.line)) // a second void envelope for the same line
	f.apply(f.posted("register", f.line, 2, "per_unit", "200", nil))
	if got := f.draftCount(f.line, assets.DraftOpen); got != 0 {
		t.Fatalf("drafts after void-then-post = %d, want 0", got)
	}
	f.applyVoid(void) // redelivery of the first void
	if got := f.draftCount(f.line, assets.DraftOpen); got != 0 {
		t.Fatalf("drafts after redelivered void = %d, want 0", got)
	}
}

func TestVoidAfterPostUnlinksOpenDraftsAndKeepsCompletedAsset(t *testing.T) {
	f := newBillFixture(t)
	f.apply(f.posted("register", f.line, 2, "per_unit", "200", nil))
	drafts, err := f.store.ListDrafts(f.ctx, assets.SiteScopeFilter{})
	if err != nil || len(drafts) != 2 {
		t.Fatalf("ListDrafts = %d, %v", len(drafts), err)
	}
	asset, err := f.store.CompleteDraft(f.ctx, drafts[0].ID, assets.CompleteInput{ClassID: f.class}, "u-manager")
	if err != nil {
		t.Fatal(err)
	}
	f.applyVoid(f.voided(f.line))
	if got := f.draftCount(f.line, assets.DraftUnlinked); got != 1 {
		t.Fatalf("unlinked drafts = %d, want 1", got)
	}
	if got := f.draftCount(f.line, assets.DraftCompleted); got != 1 {
		t.Fatalf("completed drafts = %d, want 1 (completed stays)", got)
	}
	kept, err := f.store.GetAsset(f.ctx, asset.ID)
	if err != nil || kept.Status != assets.StatusInService {
		t.Fatalf("asset after void = %v, %v; want in_service and present", kept.Status, err)
	}
	links, err := f.store.ListLinks(f.ctx, asset.ID)
	if err != nil || len(links) != 1 || links[0].UnlinkedAt == nil {
		t.Fatalf("links after void = %+v, %v; want one unlinked acquisition link", links, err)
	}
}

func TestImprovementRedeliveryAndCorrectionDoNotDoubleCount(t *testing.T) {
	f := newBillFixture(t)
	cost := int64(1000)
	asset, err := f.store.CreateAsset(f.ctx, assets.Asset{
		ID: uuid.New(), ClassID: f.class, Code: "AST-9001", Name: "فریزر", SiteID: f.site,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-10-01", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "u-manager", nil)
	if err != nil {
		t.Fatal(err)
	}
	line := uuid.New()
	improve := f.posted("improvement", line, 1, "per_unit", "200", &asset.ID)
	f.apply(improve)
	f.apply(improve)
	f.apply(f.posted("improvement", line, 1, "per_unit", "200", &asset.ID)) // re-emitted under a new envelope id
	got, err := f.store.GetAsset(f.ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CostMinorUnits == nil || *got.CostMinorUnits != 1200 {
		t.Fatalf("cost after improvement = %v, want 1200 (counted once)", got.CostMinorUnits)
	}
	f.applyVoid(f.voided(line))
	got, err = f.store.GetAsset(f.ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CostMinorUnits == nil || *got.CostMinorUnits != 1000 {
		t.Fatalf("cost after voided improvement = %v, want 1000", got.CostMinorUnits)
	}
}

func TestRepairLinkKeepsCostAndShowsWarrantyCover(t *testing.T) {
	f := newBillFixture(t)
	cost := int64(1000)
	warranty := "2026-12-31"
	asset, err := f.store.CreateAsset(f.ctx, assets.Asset{
		ID: uuid.New(), ClassID: f.class, Code: "AST-9002", Name: "اجاق", SiteID: f.site,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-10-01", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, WarrantyUntil: &warranty, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "u-manager", nil)
	if err != nil {
		t.Fatal(err)
	}
	f.apply(f.posted("repair", uuid.New(), 1, "per_unit", "50", &asset.ID))
	links, err := f.store.ListLinks(f.ctx, asset.ID)
	if err != nil || len(links) != 1 || links[0].Relation != assets.RelationRepairs {
		t.Fatalf("links = %+v, %v; want one repair", links, err)
	}
	got, err := f.store.GetAsset(f.ctx, asset.ID)
	if err != nil || *got.CostMinorUnits != 1000 {
		t.Fatalf("repair changed cost: %v, %v", got.CostMinorUnits, err)
	}
}

func TestReminderListsWarrantyAndServiceWithinHorizon(t *testing.T) {
	f := newBillFixture(t)
	cost := int64(1000)
	warranty := time.Now().UTC().AddDate(0, 0, 10).Format(time.DateOnly)
	if _, err := f.store.CreateAsset(f.ctx, assets.Asset{
		ID: uuid.New(), ClassID: f.class, Code: "AST-9003", Name: "هود", SiteID: f.site,
		Ownership: assets.OwnershipOwned, AcquiredOn: time.Now().UTC().AddDate(0, 0, -89).Format(time.DateOnly),
		Acquisition: assets.AcquisitionPurchase, CostMinorUnits: &cost, Quantity: 1, WarrantyUntil: &warranty,
		Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "u-manager", nil); err != nil {
		t.Fatal(err)
	}
	items, err := f.store.Reminders(f.ctx, assets.SiteScopeFilter{}, time.Now().UTC().Truncate(24*time.Hour), 30)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, r := range items {
		kinds[r.Kind] = true
	}
	if !kinds["warranty"] || !kinds["service"] {
		t.Fatalf("reminders = %+v, want warranty and service", items)
	}
}

func TestDisposeEmitsEventWithSaleAndNoPostedMoney(t *testing.T) {
	f := newBillFixture(t)
	cost := int64(1000)
	asset, err := f.store.CreateAsset(f.ctx, assets.Asset{
		ID: uuid.New(), ClassID: f.class, Code: "AST-9004", Name: "میز", SiteID: f.site,
		Ownership: assets.OwnershipOwned, AcquiredOn: "2026-10-01", Acquisition: assets.AcquisitionPurchase,
		CostMinorUnits: &cost, Quantity: 1, Status: assets.StatusInService, StatusAt: time.Now().UTC(),
	}, "u-manager", nil)
	if err != nil {
		t.Fatal(err)
	}
	kind := assets.DisposalSale
	amount := int64(1500)
	_, err = f.store.DisposeAsset(f.ctx, asset.ID, assets.Mutation{Actor: "u-manager", Apply: func(a *assets.Asset) error {
		if err := assets.CheckTransition(a.Status, assets.StatusDisposed); err != nil {
			return err
		}
		a.Status = assets.StatusDisposed
		a.DisposalKind = &kind
		return nil
	}}, assets.SaleInput{AmountMinorUnits: &amount})
	if err != nil {
		t.Fatalf("DisposeAsset: %v", err)
	}
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'asset_id'=$2 AND envelope->'payload'->>'sale_amount_minor_units'='1500'`,
		assets.SubjectAssetDisposed, asset.ID.String()).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("disposed events with the sale = %d, want 1", n)
	}
}
