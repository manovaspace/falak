package expenses

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// fakeAssetPort answers the assets port of the HTTP fixtures (manovaspace/falak#624).
type fakeAssetPort struct {
	enabled bool
	assets  map[uuid.UUID]AssetVerdict
}

func (p *fakeAssetPort) AssetsEnabled(context.Context) (bool, error) { return p.enabled, nil }

func (p *fakeAssetPort) LookupAsset(_ context.Context, id uuid.UUID) (AssetVerdict, error) {
	return p.assets[id], nil
}

// assetLineAPI is the HTTP fixture with an assets-nature category in addition.
func assetLineAPI(t *testing.T) (acctScopeFixture, string) {
	t.Helper()
	f := newAcctScopeFixture(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	cat, err := newTestExpenseStore(f.db).InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "asset-line-" + uuid.NewString()[:8], NameFA: "تجهیزات " + uuid.NewString()[:8], NameEN: "Equipment " + uuid.NewString()[:8],
		Nature: ptrCategoryNature(NatureAssets), SortOrder: 2, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Bills with lines need the organization's expense_lines_enabled capability.
	if status, raw := f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/expenses/field-config",
		map[string]any{"expense_lines_enabled": true, "fields": []any{}}); status != http.StatusOK {
		t.Fatalf("enable expense lines = %d %s", status, raw)
	}
	return f, cat.ID
}

// flagOf reads the stored register_as_asset of the lines of one bill.
func flagsOf(t *testing.T, f acctScopeFixture, expenseID string) []bool {
	t.Helper()
	rows, err := f.db.Query(`SELECT register_as_asset FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2 ORDER BY created_at, id`, testutil.OrgID, expenseID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []bool
	for rows.Next() {
		var v bool
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	return out
}

// assetEventCount counts the outbox events of one subject that name one bill.
func assetEventCount(t *testing.T, f acctScopeFixture, subject, expenseID string) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM public.outbox_events
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2`, subject, expenseID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func idOf(t *testing.T, raw []byte) string {
	t.Helper()
	var v struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &v); err != nil || v.ID == "" {
		t.Fatalf("response has no id: %s (%v)", raw, err)
	}
	return v.ID
}

// TestDefaultedAssetLineNeverRefusesAnOrdinaryBill: a line that names no
// register_as_asset and no asset_id takes the server default from its category.
// The default never refuses a bill; the line registers only when every condition
// holds, and otherwise it is saved with register_as_asset=false.
func TestDefaultedAssetLineNeverRefusesAnOrdinaryBill(t *testing.T) {
	cases := []struct {
		name     string
		module   bool
		typ      string
		quantity float64
		withSite bool
		register bool
	}{
		{"module disabled", false, "out", 2, true, false},
		{"entry in", true, "in", 2, true, false},
		{"fractional quantity", true, "out", 1.5, true, false},
		{"more than 200 units", true, "out", 201, true, false},
		{"no site", true, "out", 2, false, false},
		{"out, module on, whole quantity", true, "out", 2, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, assetCat := assetLineAPI(t)
			f.assets.enabled = tc.module
			site := f.siteA.String()
			body := map[string]any{
				"type": tc.typ, "category_id": assetCat, "amount": "1000", "title": "یخچال",
				"lines": []map[string]any{{"description": "یخچال", "quantity": tc.quantity, "unit_price": 500, "total_price": tc.quantity * 500}},
			}
			if tc.withSite {
				body["site_id"] = site
			}
			status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", body)
			if status != http.StatusCreated {
				t.Fatalf("create = %d %s, want 201", status, raw)
			}
			got := flagsOf(t, f, idOf(t, raw))
			if len(got) != 1 || got[0] != tc.register {
				t.Fatalf("register_as_asset = %v, want [%v]", got, tc.register)
			}
		})
	}
}

// TestExplicitAssetLineStillRefusedWhenModuleDisabled: an explicit request to
// register an asset is still refused when the assets module is off.
func TestExplicitAssetLineStillRefusedWhenModuleDisabled(t *testing.T) {
	f, assetCat := assetLineAPI(t)
	f.assets.enabled = false
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
		"type": "out", "category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(),
		"lines": []map[string]any{{"description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000, "register_as_asset": true}},
	})
	if status != http.StatusForbidden {
		t.Fatalf("explicit register = %d %s, want 403", status, raw)
	}
}

// TestLegacyCreateChecksAndEmitsAssetLines: POST /expenses (the multipart form)
// must apply the same asset checks and emit the same events as POST /entries.
func TestLegacyCreateChecksAndEmitsAssetLines(t *testing.T) {
	t.Run("explicit asset line registers and emits posted", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = true
		status, raw := f.createLegacy(acctScopeOrgWriter, map[string]string{
			"title": "یخچال", "category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(),
			"lines": `[{"description":"یخچال","quantity":2,"unit_price":500,"total_price":1000,"register_as_asset":true}]`,
		})
		if status != http.StatusCreated {
			t.Fatalf("legacy create = %d %s, want 201", status, raw)
		}
		id := idOf(t, raw)
		if got := assetEventCount(t, f, SubjectAssetLinePosted, id); got != 1 {
			t.Fatalf("posted asset events = %d, want 1", got)
		}
	})
	t.Run("explicit flag refused when module disabled", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = false
		status, raw := f.createLegacy(acctScopeOrgWriter, map[string]string{
			"title": "یخچال", "category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(),
			"lines": `[{"description":"یخچال","quantity":2,"unit_price":500,"total_price":1000,"register_as_asset":true}]`,
		})
		if status != http.StatusForbidden {
			t.Fatalf("legacy create = %d %s, want 403", status, raw)
		}
	})
	t.Run("asset_id that is not an asset of the organization", func(t *testing.T) {
		f, _ := assetLineAPI(t)
		f.assets.enabled = true
		status, raw := f.createLegacy(acctScopeOrgWriter, map[string]string{
			"title": "تعمیر", "category_id": f.category, "amount": "100", "site_id": f.siteA.String(),
			"lines": fmt.Sprintf(`[{"description":"تعمیر","quantity":1,"unit_price":100,"total_price":100,"asset_id":%q}]`, uuid.NewString()),
		})
		if status != http.StatusBadRequest {
			t.Fatalf("legacy create with unknown asset_id = %d %s, want 400", status, raw)
		}
	})
}

// TestDraftSavesRefuseExplicitFlagsAndPostValidates: drafts never store asset
// flags from a request; a defaulted line is decided when the draft is posted, and
// the save and the post of an ordinary bill do not refuse it.
func TestDraftSavesRefuseExplicitFlagsAndPostValidates(t *testing.T) {
	t.Run("create refuses explicit register_as_asset", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = true
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(),
			"lines": []map[string]any{{"description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000, "register_as_asset": true}},
		})
		if status != http.StatusBadRequest {
			t.Fatalf("draft create with explicit flag = %d %s, want 400", status, raw)
		}
	})
	t.Run("defaulted line saves and posts with module disabled", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = false
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(), "purchase_at": "2026-12-01T10:00:00Z",
			"lines": []map[string]any{{"description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000}},
		})
		if status != http.StatusCreated {
			t.Fatalf("draft create = %d %s, want 201", status, raw)
		}
		draftID := idOf(t, raw)
		status, raw = f.do(acctScopeOrgWriter, http.MethodPut, "/api/v1/expenses/drafts/"+draftID, map[string]any{
			"lines": []map[string]any{{"description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000}},
		})
		if status != http.StatusOK {
			t.Fatalf("draft update = %d %s, want 200", status, raw)
		}
		status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{})
		if status != http.StatusOK {
			t.Fatalf("draft post = %d %s, want 200", status, raw)
		}
		if got := flagsOf(t, f, draftID); len(got) != 1 || got[0] {
			t.Fatalf("posted register_as_asset = %v, want [false]", got)
		}
	})
}

// TestDefaultedDraftLineRegistersOnPostWhenModuleOn: a draft line that names no
// flag is decided when the draft is posted, from the default, like a bill line.
func TestDefaultedDraftLineRegistersOnPostWhenModuleOn(t *testing.T) {
	f, assetCat := assetLineAPI(t)
	f.assets.enabled = true
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"category_id": assetCat, "amount": "1000", "site_id": f.siteA.String(), "purchase_at": "2026-12-01T10:00:00Z",
		"lines": []map[string]any{{"description": "یخچال", "quantity": 2, "unit_price": 500, "total_price": 1000}},
	})
	if status != http.StatusCreated {
		t.Fatalf("draft create = %d %s, want 201", status, raw)
	}
	draftID := idOf(t, raw)
	status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("draft post = %d %s, want 200", status, raw)
	}
	if got := flagsOf(t, f, draftID); len(got) != 1 || !got[0] {
		t.Fatalf("posted register_as_asset = %v, want [true]", got)
	}
	if got := assetEventCount(t, f, SubjectAssetLinePosted, draftID); got != 1 {
		t.Fatalf("posted asset events = %d, want 1", got)
	}
}

// assetLineAmountOf reads the amount_minor_units of the posted asset line named
// description on one bill's finance.asset_line.posted event.
func assetLineAmountOf(t *testing.T, f acctScopeFixture, expenseID, description string) string {
	t.Helper()
	var amount string
	if err := f.db.QueryRow(`SELECT l->>'amount_minor_units' FROM public.outbox_events,
		jsonb_array_elements(envelope->'payload'->'lines') AS l
		WHERE subject=$1 AND envelope->'payload'->>'expense_id'=$2 AND l->>'description'=$3`,
		SubjectAssetLinePosted, expenseID, description).Scan(&amount); err != nil {
		t.Fatalf("posted share of %q: %v", description, err)
	}
	return amount
}

// TestAssetLineShareUsesStoredTotalWhenOnlyQuantityAndUnitPrice: a line that sends
// quantity and unit_price and no total_price is stored with quantity*unit_price, and
// its share of the bill (in rials) uses that same total, on create and on a draft
// post that sends the line again. The bill is 2000 toman; the lines are 1000 and 1000
// toman, so the asset line's share is 10000 rials.
func TestAssetLineShareUsesStoredTotalWhenOnlyQuantityAndUnitPrice(t *testing.T) {
	const wantShare = "10000"
	bodyLines := func() []map[string]any {
		return []map[string]any{
			{"description": "یخچال", "quantity": 2, "unit_price": 500, "register_as_asset": true},
			{"description": "نصب", "quantity": 1, "unit_price": 1000, "total_price": 1000},
		}
	}
	t.Run("create", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = true
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/entries", map[string]any{
			"type": "out", "category_id": assetCat, "amount": "2000", "site_id": f.siteA.String(), "lines": bodyLines(),
		})
		if status != http.StatusCreated {
			t.Fatalf("create = %d %s, want 201", status, raw)
		}
		if got := assetLineAmountOf(t, f, idOf(t, raw), "یخچال"); got != wantShare {
			t.Fatalf("asset line share = %s, want %s rials (quantity*unit_price of the stored line)", got, wantShare)
		}
	})
	t.Run("draft post with the line sent again", func(t *testing.T) {
		f, assetCat := assetLineAPI(t)
		f.assets.enabled = true
		status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"category_id": assetCat, "amount": "2000", "site_id": f.siteA.String(), "purchase_at": "2026-12-01T10:00:00Z",
			"lines": []map[string]any{{"description": "نصب", "quantity": 1, "unit_price": 1000, "total_price": 1000}},
		})
		if status != http.StatusCreated {
			t.Fatalf("draft create = %d %s, want 201", status, raw)
		}
		draftID := idOf(t, raw)
		// The post body names the lines again, without total_price on the asset line.
		postLines := []map[string]any{
			{"description": "یخچال", "quantity": 2, "unit_price": 500},
			{"description": "نصب", "quantity": 1, "unit_price": 1000, "total_price": 1000},
		}
		status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{"lines": postLines})
		if status != http.StatusOK {
			t.Fatalf("draft post = %d %s, want 200", status, raw)
		}
		if got := assetLineAmountOf(t, f, draftID, "یخچال"); got != wantShare {
			t.Fatalf("asset line share after draft post = %s, want %s rials", got, wantShare)
		}
	})
}
