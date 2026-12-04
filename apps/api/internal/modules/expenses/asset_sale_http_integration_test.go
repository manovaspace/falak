package expenses

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// saleEnvelope builds an assets.asset.disposed sale for one asset on one site. Each
// call is a new envelope; the same asset may be disposed again under a new one.
func saleEnvelope(t *testing.T, asset, site uuid.UUID, amount string) messagebus.Envelope {
	t.Helper()
	payload := map[string]any{
		"asset_id": asset.String(), "name": "یخچال قدیمی", "site_id": site.String(),
		"disposal_kind": "sale", "disposed_on": time.Now().UTC().Format(time.DateOnly),
		"sale_amount_minor_units": amount, "currency_code": "IRR",
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectAssetDisposed, asset, testutil.OrgID, "u-manager", payload)
	if err != nil {
		t.Fatal(err)
	}
	return env
}

// applySale delivers a disposal event to the expenses consumer.
func applySale(t *testing.T, f acctScopeFixture, env messagebus.Envelope) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := newTestExpenseStore(f.db).ApplyAssetDisposed(ctx, env); err != nil {
		t.Fatalf("apply disposal: %v", err)
	}
}

// saleDraft delivers a sale of one asset on site and returns the asset and the draft id.
func saleDraft(t *testing.T, f acctScopeFixture, site uuid.UUID) (uuid.UUID, string) {
	t.Helper()
	asset := uuid.New()
	applySale(t, f, saleEnvelope(t, asset, site, "150000"))
	var id string
	if err := f.db.QueryRow(`SELECT id::text FROM expenses.expenses WHERE org_id=$1 AND source_id=$2 AND type='in'`, testutil.OrgID, asset).Scan(&id); err != nil {
		t.Fatalf("sale draft of asset: %v", err)
	}
	return asset, id
}

// draftCount counts the expense rows that a disposal of one asset left (any state).
func draftCount(t *testing.T, f acctScopeFixture, asset uuid.UUID) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, testutil.OrgID, asset).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// listIDs returns the ids in a drafts list response.
func listIDs(t *testing.T, raw []byte) map[string]bool {
	t.Helper()
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatalf("list decode: %v (%s)", err, raw)
	}
	out := map[string]bool{}
	for _, item := range page.Items {
		out[item.ID] = true
	}
	return out
}

// TestAssetSaleDraftIsListedOnlyOnRequest: the bill draft list stays out-only; the
// asset-sale draft is listed by type=in; any other type is refused.
func TestAssetSaleDraftIsListedOnlyOnRequest(t *testing.T) {
	f := newAcctScopeFixture(t)
	_, draftID := saleDraft(t, f, f.siteA)

	status, raw := f.do(acctScopeOrgWriter, http.MethodGet, "/api/v1/expenses/drafts", nil)
	if status != http.StatusOK {
		t.Fatalf("list = %d %s", status, raw)
	}
	if listIDs(t, raw)[draftID] {
		t.Fatal("bill draft list offers an asset-sale draft")
	}
	status, raw = f.do(acctScopeOrgWriter, http.MethodGet, "/api/v1/expenses/drafts?type=in", nil)
	if status != http.StatusOK || !listIDs(t, raw)[draftID] {
		t.Fatalf("type=in list = %d %s, want the asset-sale draft", status, raw)
	}
	status, raw = f.do(acctScopeOrgWriter, http.MethodGet, "/api/v1/expenses/drafts?type=out", nil)
	if status != http.StatusOK || listIDs(t, raw)[draftID] {
		t.Fatalf("type=out list = %d, must not hold the asset-sale draft", status)
	}
	status, raw = f.do(acctScopeOrgWriter, http.MethodGet, "/api/v1/expenses/drafts?type=sale", nil)
	if status != http.StatusBadRequest {
		t.Fatalf("type=sale = %d %s, want 400", status, raw)
	}
}

// TestAssetSaleDraftReadsWithPostAndDeleteOnly: GET returns the draft with its type
// and offers post and delete, never edit or attach.
func TestAssetSaleDraftReadsWithPostAndDeleteOnly(t *testing.T) {
	f := newAcctScopeFixture(t)
	_, draftID := saleDraft(t, f, f.siteA)
	status, raw := f.do(acctScopeOrgWriter, http.MethodGet, "/api/v1/expenses/drafts/"+draftID, nil)
	if status != http.StatusOK {
		t.Fatalf("get = %d %s, want 200", status, raw)
	}
	var got struct {
		Type           string   `json:"type"`
		AllowedActions []string `json:"allowed_actions"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Type != EntryTypeIn {
		t.Fatalf("type = %q, want in", got.Type)
	}
	actions := map[string]bool{}
	for _, a := range got.AllowedActions {
		actions[a] = true
	}
	if !actions[ActionPost] || !actions[ActionDelete] || actions[ActionEdit] || actions[ActionAttach] {
		t.Fatalf("allowed_actions = %v, want post and delete only", got.AllowedActions)
	}
}

// TestAssetSaleDraftEditAndAttachmentsAnswer404: PUT and the attachment routes do not
// reach an asset-sale draft.
func TestAssetSaleDraftEditAndAttachmentsAnswer404(t *testing.T) {
	f := newAcctScopeFixture(t)
	_, draftID := saleDraft(t, f, f.siteA)
	attachment := uuid.NewString()
	for _, c := range []struct {
		method, path string
		body         map[string]any
	}{
		{http.MethodPut, "/api/v1/expenses/drafts/" + draftID, map[string]any{"title": "x"}},
		{http.MethodPost, "/api/v1/expenses/drafts/" + draftID + "/attachments", nil},
		{http.MethodPatch, "/api/v1/expenses/drafts/" + draftID + "/attachments/" + attachment, map[string]any{"caption": "x"}},
		{http.MethodDelete, "/api/v1/expenses/drafts/" + draftID + "/attachments/" + attachment, nil},
		{http.MethodGet, "/api/v1/expenses/drafts/" + draftID + "/attachments/" + attachment + "/file", nil},
		{http.MethodGet, "/api/v1/expenses/drafts/" + draftID + "/file", nil},
	} {
		status, raw := f.do(acctScopeOrgWriter, c.method, c.path, c.body)
		if status != http.StatusNotFound {
			t.Fatalf("%s %s = %d %s, want 404", c.method, c.path, status, raw)
		}
	}
}

// TestAssetSaleDraftIsSiteScoped: a writer of another site cannot read, post or
// delete the asset-sale draft.
func TestAssetSaleDraftIsSiteScoped(t *testing.T) {
	f := newAcctScopeFixture(t)
	_, draftID := saleDraft(t, f, f.siteB)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/expenses/drafts/" + draftID},
		{http.MethodPost, "/api/v1/expenses/drafts/" + draftID + "/post"},
		{http.MethodDelete, "/api/v1/expenses/drafts/" + draftID},
	} {
		status, raw := f.do(acctScopeSiteWriter, c.method, c.path, map[string]any{})
		if status != http.StatusForbidden {
			t.Fatalf("site-A writer %s %s = %d %s, want 403", c.method, c.path, status, raw)
		}
	}
}

// TestAssetSalePostConfirmsIncomingPayment: posting the asset-sale draft makes an in
// entry, its payment is money in, and no asset line is registered or announced.
func TestAssetSalePostConfirmsIncomingPayment(t *testing.T) {
	f, assetCat := assetLineAPI(t)
	_, draftID := saleDraft(t, f, f.siteA)
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{
		"category_id": assetCat, "account_id": f.accOrg, "paid_amount": "15000", "payment_method": "cash",
	})
	if status != http.StatusOK {
		t.Fatalf("post = %d %s, want 200", status, raw)
	}
	var posted struct {
		RecordStatus string `json:"record_status"`
		Type         string `json:"type"`
	}
	if err := json.Unmarshal(raw, &posted); err != nil {
		t.Fatal(err)
	}
	if posted.RecordStatus != "posted" || posted.Type != EntryTypeIn {
		t.Fatalf("posted = %s/%s, want posted/in", posted.RecordStatus, posted.Type)
	}
	var direction, account string
	if err := f.db.QueryRow(`SELECT p.direction, p.money_account_id::text FROM expenses.payments p
		JOIN expenses.payment_allocations a ON a.payment_id=p.id AND a.org_id=p.org_id
		WHERE p.org_id=$1 AND a.entry_id=$2`, testutil.OrgID, draftID).Scan(&direction, &account); err != nil {
		t.Fatalf("payment of the sale: %v", err)
	}
	if direction != EntryTypeIn || account != f.accOrg {
		t.Fatalf("payment = %s to %s, want in to the sale account", direction, account)
	}
	if got := assetEventCount(t, f, SubjectAssetLinePosted, draftID); got != 0 {
		t.Fatalf("asset-sale post announced %d asset lines, want 0", got)
	}
}

// TestAssetSalePostRefusesBillCategoryAndAssetFlags: an in entry does not post under a
// category an incoming entry may not carry, and no line may register or link an asset.
func TestAssetSalePostRefusesBillCategoryAndAssetFlags(t *testing.T) {
	t.Run("operating category", func(t *testing.T) {
		f := newAcctScopeFixture(t)
		_, draftID := saleDraft(t, f, f.siteA)
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{
			"category_id": f.category,
		})
		if status != http.StatusBadRequest {
			t.Fatalf("post under operating category = %d %s, want 400", status, raw)
		}
	})
	t.Run("asset flag on a line", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = true
		_, draftID := saleDraft(t, f, f.siteA)
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{
			"category_id": assetCat,
			"lines":       []map[string]any{{"description": "یخچال", "quantity": 1, "unit_price": 100, "total_price": 100, "register_as_asset": true}},
		})
		if status != http.StatusBadRequest {
			t.Fatalf("post with asset flag = %d %s, want 400", status, raw)
		}
		if got := flagsOf(t, f, draftID); len(got) != 0 {
			t.Fatalf("refused post stored lines %v", got)
		}
	})
}

// TestAssetSaleDeleteAndReplayNeverRecreatesIt: a deleted asset-sale draft is gone; the
// same disposal event replayed, or the same asset disposed again under a new event,
// does not bring it back.
func TestAssetSaleDeleteAndReplayNeverRecreatesIt(t *testing.T) {
	f := newAcctScopeFixture(t)
	asset := uuid.New()
	env := saleEnvelope(t, asset, f.siteA, "150000")
	applySale(t, f, env)
	var draftID string
	if err := f.db.QueryRow(`SELECT id::text FROM expenses.expenses WHERE org_id=$1 AND source_id=$2`, testutil.OrgID, asset).Scan(&draftID); err != nil {
		t.Fatal(err)
	}
	status, raw := f.do(acctScopeOrgWriter, http.MethodDelete, "/api/v1/expenses/drafts/"+draftID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete = %d %s, want 204", status, raw)
	}
	if n := draftCount(t, f, asset); n != 0 {
		t.Fatalf("rows after delete = %d, want 0", n)
	}
	applySale(t, f, env) // the same event, redelivered
	if n := draftCount(t, f, asset); n != 0 {
		t.Fatalf("rows after replay of the same event = %d, want 0", n)
	}
	applySale(t, f, saleEnvelope(t, asset, f.siteA, "150000")) // a new event for the same asset
	if n := draftCount(t, f, asset); n != 0 {
		t.Fatalf("rows after a new event for the asset = %d, want 0 (tombstone)", n)
	}
}
