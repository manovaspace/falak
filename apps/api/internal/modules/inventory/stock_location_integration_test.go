package inventory

import (
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestStockLocationIDScopesStockWithoutFilteringRows checks the stock-only
// location: rows stay unfiltered, while the stock fields, in_stock and the
// stock sorts read the one location.
func TestStockLocationIDScopesStockWithoutFilteringRows(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := testContext()
	store := newTestStore(db)
	fx := insertStockFixture(t, ctx, db)
	page := pagination.Params{Page: 1, PageSize: 20}
	active := boolPointer(true)
	visible := StockScope{Visible: true}
	base := ItemFilters{CategoryID: &fx.category, IsActive: active, Stock: visible}

	t.Run("item with no balance row at the stock location is listed with zero stock", func(t *testing.T) {
		// Location C has no balance rows, so no item is filtered in by location_id.
		filter := base
		filter.LocationID = &fx.locC
		byRow, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("location_id=C: %v", err)
		}
		if len(byRow.Items) != 0 {
			t.Fatalf("location_id=C rows = %v, want none", idsOf(byRow))
		}

		filter = base
		filter.StockLocationID = &fx.locC
		result, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("stock_location_id=C: %v", err)
		}
		if len(result.Items) != 4 {
			t.Fatalf("stock_location_id=C rows = %v, want all four items", idsOf(result))
		}
		for id, row := range stockRows(t, result) {
			if row.CurrentStock == nil || *row.CurrentStock != 0 {
				t.Fatalf("item %s at C = %s, want 0", id, describeStock(row.CurrentStock))
			}
		}
	})

	t.Run("stock fields show the stock at the stock location, not the total", func(t *testing.T) {
		filter := base
		filter.StockLocationID = &fx.locA
		result, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("stock_location_id=A: %v", err)
		}
		if len(result.Items) != 4 {
			t.Fatalf("stock_location_id=A rows = %v, want all four items", idsOf(result))
		}
		rows := stockRows(t, result)
		// X totals 5 across locations; at A it holds 3, normal against the override minimum 2.
		if *rows[fx.itemX].CurrentStock != 3 || *rows[fx.itemX].StockStatus != "NORMAL" {
			t.Fatalf("X at A = %v %s, want 3 NORMAL", *rows[fx.itemX].CurrentStock, *rows[fx.itemX].StockStatus)
		}
		if *rows[fx.itemY].CurrentStock != 4 {
			t.Fatalf("Y at A = %v, want 4", *rows[fx.itemY].CurrentStock)
		}
		if *rows[fx.itemN].CurrentStock != 0 {
			t.Fatalf("N at A = %v, want 0 (its stock is at B)", *rows[fx.itemN].CurrentStock)
		}
	})

	t.Run("in_stock and stock sorts follow the stock location", func(t *testing.T) {
		filter := base
		filter.StockLocationID = &fx.locA
		filter.InStock = true
		inStock, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("in_stock at A: %v", err)
		}
		if !equalIDs(idsOf(inStock), fx.itemX, fx.itemY) {
			t.Fatalf("in_stock at A = %v, want X and Y", idsOf(inStock))
		}

		filter = base
		filter.StockLocationID = &fx.locA
		filter.Sort = "stock_desc"
		desc, err := store.GetItems(ctx, page, filter)
		if err != nil {
			t.Fatalf("stock_desc at A: %v", err)
		}
		if len(desc.Items) != 4 || desc.Items[0].ID != fx.itemY || desc.Items[1].ID != fx.itemX {
			t.Fatalf("stock_desc at A = %v, want Y then X first", idsOf(desc))
		}
	})
}
