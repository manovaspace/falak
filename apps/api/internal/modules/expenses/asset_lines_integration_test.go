package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// assetBillFixture is one organization with an assets-nature category, a site and
// a bill that has one registered asset line (manovaspace/falak#624).
type assetBillFixture struct {
	t        *testing.T
	db       *sql.DB
	ctx      context.Context
	org      uuid.UUID
	store    *PostgresStore
	category uuid.UUID
	site     uuid.UUID
	expense  uuid.UUID
	line     uuid.UUID
}

func newAssetBillFixture(t *testing.T) assetBillFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	org := testutil.OrgID
	ctx := tenancy.WithOrg(context.Background(), org)
	site, err := structure.NewPostgresStore(db).CreateSite(ctx, structure.CreateSiteInput{Name: "Asset site", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	store := newTestExpenseStore(db)
	cat, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "eq-" + uuid.NewString()[:8], NameFA: "تجهیزات " + uuid.NewString()[:8], NameEN: "Equipment " + uuid.NewString()[:8],
		Nature: ptrCategoryNature(NatureAssets), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	return assetBillFixture{t: t, db: db, ctx: ctx, org: org, store: store,
		category: uuid.MustParse(cat.ID), site: site.ID, expense: uuid.New(), line: uuid.New()}
}

func (f assetBillFixture) saveBill() {
	f.t.Helper()
	site := f.site.String()
	if err := f.store.InsertEntry(f.ctx, EntryInsert{
		ID: f.expense, Type: EntryTypeOut, CategoryID: f.category, SiteID: &f.site,
		EnteredAmount: "1000", AmountMinorUnits: "10000", OccurredAt: time.Now().UTC(), UploaderSubject: "u-manager",
		Lines: []ExpenseLine{{ID: f.line.String(), Description: "یخچال", Quantity: 2, UnitPrice: 500, TotalPrice: 1000,
			RegisterAsAsset: ptrBool(true), AssetSplit: AssetSplitPerUnit, SiteID: &site}},
	}); err != nil {
		f.t.Fatalf("insert bill: %v", err)
	}
}

func ptrBool(v bool) *bool { return &v }

// outboxFor returns the envelopes of one subject that name this bill.
func (f assetBillFixture) outboxFor(subject string) []messagebus.Envelope {
	f.t.Helper()
	rows, err := f.db.QueryContext(f.ctx, `SELECT envelope::text FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2 ORDER BY id`, subject, f.expense.String())
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []messagebus.Envelope
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			f.t.Fatal(err)
		}
		env, err := messagebus.UnmarshalEnvelope([]byte(raw))
		if err != nil {
			f.t.Fatal(err)
		}
		out = append(out, env)
	}
	return out
}

func TestBillWithAssetLineEmitsPostedShareAndVoidEmitsVoided(t *testing.T) {
	f := newAssetBillFixture(t)
	f.saveBill()
	posted := f.outboxFor(SubjectAssetLinePosted)
	if len(posted) != 1 {
		t.Fatalf("posted asset events = %d, want 1", len(posted))
	}
	var payload struct {
		Lines []struct {
			LineID string `json:"line_id"`
			Kind   string `json:"kind"`
			Qty    int    `json:"quantity"`
			Amount string `json:"amount_minor_units"`
		} `json:"lines"`
	}
	if err := unmarshalPayload(posted[0], &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Lines) != 1 || payload.Lines[0].LineID != f.line.String() || payload.Lines[0].Kind != "register" ||
		payload.Lines[0].Amount != "10000" || payload.Lines[0].Qty != 2 {
		t.Fatalf("posted payload = %+v", payload)
	}
	if err := f.store.VoidEntry(f.ctx, VoidExpenseInput{ID: f.expense, Actor: "u-manager"}); err != nil {
		t.Fatalf("VoidEntry: %v", err)
	}
	if got := len(f.outboxFor(SubjectAssetLineVoided)); got != 1 {
		t.Fatalf("voided asset events = %d, want 1", got)
	}
}

func unmarshalPayload(env messagebus.Envelope, dst any) error {
	return json.Unmarshal(env.Payload, dst)
}

// disposal builds an assets.asset.disposed envelope. Each call is a new envelope.
func (f assetBillFixture) disposal(asset uuid.UUID, kind string, amount *string) messagebus.Envelope {
	f.t.Helper()
	payload := map[string]any{
		"asset_id": asset.String(), "name": "یخچال قدیمی", "site_id": f.site.String(),
		"disposal_kind": kind, "disposed_on": time.Now().UTC().Format(time.DateOnly),
	}
	if amount != nil {
		payload["sale_amount_minor_units"] = *amount
		payload["currency_code"] = "IRR"
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectAssetDisposed, asset, f.org, "u-manager", payload)
	if err != nil {
		f.t.Fatal(err)
	}
	return env
}

func (f assetBillFixture) disposalDrafts(asset uuid.UUID) (int, string) {
	f.t.Helper()
	var n int
	var status string
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*), COALESCE(max(record_status),'') FROM expenses.expenses
		WHERE org_id=$1 AND source_type='asset_disposal' AND source_id=$2`, f.org, asset).Scan(&n, &status); err != nil {
		f.t.Fatal(err)
	}
	return n, status
}

func (f assetBillFixture) postedInEntries() int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND type='in' AND record_status='posted' AND source_type='asset_disposal'`, f.org).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func TestAssetSaleCreatesOneDraftInEntryAndPostsOnlyWhenConfirmed(t *testing.T) {
	f := newAssetBillFixture(t)
	asset := uuid.New()
	sale := "150000"
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(asset, "sale", &sale)); err != nil {
		t.Fatalf("apply sale: %v", err)
	}
	// Replay of the same envelope and a re-delivery under a new envelope id both
	// leave one draft.
	env := f.disposal(asset, "sale", &sale)
	if err := f.store.ApplyAssetDisposed(f.ctx, env); err != nil {
		t.Fatal(err)
	}
	if err := f.store.ApplyAssetDisposed(f.ctx, env); err != nil {
		t.Fatal(err)
	}
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(asset, "sale", &sale)); err != nil {
		t.Fatal(err)
	}
	n, status := f.disposalDrafts(asset)
	if n != 1 || status != "draft" {
		t.Fatalf("disposal drafts = %d (%s), want one draft", n, status)
	}
	if got := f.postedInEntries(); got != 0 {
		t.Fatalf("posted in entries before confirm = %d, want 0 (no money by itself)", got)
	}
	var typ string
	if err := f.db.QueryRowContext(f.ctx, `SELECT type FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, f.org, asset).Scan(&typ); err != nil || typ != "in" {
		t.Fatalf("draft type = %q, %v; want in", typ, err)
	}
	var draftID uuid.UUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT id FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, f.org, asset).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	siteID := f.site
	if _, err := f.store.PostDraft(f.ctx, DraftPost{
		ID: draftID, Actor: "u-manager", CategoryID: f.category, EnteredAmount: "15000", AmountMinorUnits: "150000",
		PurchaseAt: time.Now().UTC(), SiteID: &siteID,
	}); err != nil {
		t.Fatalf("confirm draft: %v", err)
	}
	if got := f.postedInEntries(); got != 1 {
		t.Fatalf("posted in entries after confirm = %d, want 1", got)
	}
}

func TestAssetDisposalWithoutSalePriceCreatesNoDraft(t *testing.T) {
	f := newAssetBillFixture(t)
	asset := uuid.New()
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(asset, "scrap", nil)); err != nil {
		t.Fatal(err)
	}
	zero := "0"
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(uuid.New(), "sale", &zero)); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.disposalDrafts(asset); n != 0 {
		t.Fatalf("scrap disposal drafts = %d, want 0", n)
	}
}

func TestMalformedAssetDisposalIsRejectedWithoutWriting(t *testing.T) {
	f := newAssetBillFixture(t)
	bad := f.disposal(uuid.New(), "sale", ptrString("abc"))
	err := f.store.ApplyAssetDisposed(f.ctx, bad)
	if !errors.Is(err, ErrAssetMalformedEvent) {
		t.Fatalf("err = %v, want ErrAssetMalformedEvent", err)
	}
}

func ptrString(v string) *string { return &v }

// TestAssetSalePostNeverStoresAssetFlags: confirming an asset-sale draft (type in)
// stores its lines without asset flags, whatever the caller sends.
func TestAssetSalePostNeverStoresAssetFlags(t *testing.T) {
	f := newAssetBillFixture(t)
	asset := uuid.New()
	sale := "150000"
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(asset, "sale", &sale)); err != nil {
		t.Fatalf("apply sale: %v", err)
	}
	var draftID uuid.UUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT id FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, f.org, asset).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	siteID := f.site
	if _, err := f.store.PostDraft(f.ctx, DraftPost{
		ID: draftID, Actor: "u-manager", CategoryID: f.category, EnteredAmount: "15000", AmountMinorUnits: "150000",
		PurchaseAt: time.Now().UTC(), SiteID: &siteID,
		Lines: []ExpenseLine{{ID: uuid.NewString(), Description: "فروش", Quantity: 1, UnitPrice: 15000, TotalPrice: 15000,
			RegisterAsAsset: ptrBool(true), AssetSplit: AssetSplitPerUnit}},
	}); err != nil {
		t.Fatalf("confirm draft: %v", err)
	}
	var flagged int
	if err := f.db.QueryRowContext(f.ctx, `SELECT count(*) FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2 AND (register_as_asset OR asset_id IS NOT NULL)`, f.org, draftID).Scan(&flagged); err != nil {
		t.Fatal(err)
	}
	if flagged != 0 {
		t.Fatalf("asset-sale lines with asset flags = %d, want 0", flagged)
	}
}

// TestAssetSaleConfirmRecordsIncomingPayment: a payment recorded when an asset-sale
// draft (type in) is confirmed is money in, not money out.
func TestAssetSaleConfirmRecordsIncomingPayment(t *testing.T) {
	f := newAssetBillFixture(t)
	asset := uuid.New()
	sale := "150000"
	if err := f.store.ApplyAssetDisposed(f.ctx, f.disposal(asset, "sale", &sale)); err != nil {
		t.Fatalf("apply sale: %v", err)
	}
	var draftID uuid.UUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT id FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, f.org, asset).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	acc, err := f.store.InsertMoneyAccount(f.ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "Sale receipts", Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	accountID := uuid.MustParse(acc.ID)
	siteID := f.site
	if _, err := f.store.PostDraft(f.ctx, DraftPost{
		ID: draftID, Actor: "u-manager", CategoryID: f.category, EnteredAmount: "15000", AmountMinorUnits: "150000",
		PurchaseAt: time.Now().UTC(), SiteID: &siteID, AccountID: &accountID,
		InitialPayment: &ExpensePaymentInsert{EnteredAmount: "15000", AmountMinorUnits: "150000", Method: "cash", PaidAt: time.Now().UTC()},
	}); err != nil {
		t.Fatalf("confirm with payment: %v", err)
	}
	var direction, account string
	if err := f.db.QueryRowContext(f.ctx, `SELECT p.direction, p.money_account_id::text FROM expenses.payments p
		JOIN expenses.payment_allocations a ON a.payment_id=p.id AND a.org_id=p.org_id
		WHERE p.org_id=$1 AND a.entry_id=$2`, f.org, draftID).Scan(&direction, &account); err != nil {
		t.Fatalf("load payment: %v", err)
	}
	if direction != "in" {
		t.Fatalf("payment direction = %q, want in", direction)
	}
	if account != acc.ID {
		t.Fatalf("payment account = %s, want %s", account, acc.ID)
	}
}
