package inventory

import (
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestItemListStatusSortAndLocationSearch covers the list parity contract that
// needs SQL: item-level stock status against the item's own minimum (location
// overrides must not move it), stock sorting with an id tie-breaker, location
// search through search_norm, and chip counts that ignore the selected status.
// It skips unless a disposable test database is configured
// (FALAK_TEST_DATABASE_URL and FALAK_TEST_ALLOW_DB_RESET).
func TestItemListStatusSortAndLocationSearch(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := testContext()
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)

	const (
		lowItemID  = "c1000000-0000-0000-0000-000000000001"
		outItemID  = "c1000000-0000-0000-0000-000000000002"
		highItemID = "c1000000-0000-0000-0000-000000000003"
		midItemID  = "c1000000-0000-0000-0000-000000000004"
		locAID     = "a1000000-0000-0000-0000-000000000001"
		locBID     = "a1000000-0000-0000-0000-000000000002"
	)

	// Start from one empty catalog so the counts do not include seed rows.
	if _, err := db.ExecContext(ctx, `UPDATE locations SET is_active=FALSE`); err != nil {
		t.Fatalf("deactivate location fixtures: %v", err)
	}
	var categoryID uuid.UUID
	if err := db.QueryRowContext(ctx, `
		INSERT INTO categories (id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active,org_id)
		VALUES ($1,'p20_list','دسته پ۲۰','P20 list','package',0,text2ltree('p20_list'),0,TRUE,$2)
		RETURNING id`, uuid.New(), testOrg).Scan(&categoryID); err != nil {
		t.Fatalf("insert category fixture: %v", err)
	}
	siteID := ensureDefaultSite(t, ctx, db)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO locations (id,site_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,org_id)
		VALUES
			($1,$4,'LOC-ALPHA','یخچال سرد','Cold Fridge','STORE',text2ltree('loc_alpha'),TRUE,FALSE,'inventory_storage','perishable',$3),
			($2,$4,'LOC-BETA','مخزن ۲','Dry Store','STORE',text2ltree('loc_beta'),TRUE,FALSE,'inventory_storage','perishable',$3)`,
		locAID, locBID, testOrg, siteID); err != nil {
		t.Fatalf("insert location fixtures: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active,org_id)
		VALUES
			($1,$5,'P20-LOW','کالای کم','P20 Low','kg',3,3,8,'ambient',TRUE,$6),
			($2,$5,'P20-OUT','کالای تمام‌شده','P20 Out','kg',1,3,8,'ambient',TRUE,$6),
			($3,$5,'P20-HIGH','کالای پر','P20 High','kg',1,3,20,'ambient',TRUE,$6),
			($4,$5,'P20-MID','کالای میانه','P20 Mid','kg',1,3,8,'ambient',TRUE,$6)`,
		lowItemID, outItemID, highItemID, midItemID, categoryID, testOrg); err != nil {
		t.Fatalf("insert item fixtures: %v", err)
	}
	// P20-LOW is low against its own item minimum of 3 even though both active
	// location overrides are 0: item-level status ignores per-location
	// thresholds, which belong to the balances endpoint.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO item_location_settings (id,item_id,location_id,min_threshold,warn_threshold,target_stock,org_id)
		VALUES ($1,$3,$4,0,3,10,$6), ($2,$3,$5,0,3,10,$6)`,
		uuid.New(), uuid.New(), lowItemID, locAID, locBID, testOrg); err != nil {
		t.Fatalf("insert threshold override fixtures: %v", err)
	}
	insertQuantity := func(itemID, locationID string, quantity float64) {
		t.Helper()
		if _, err := db.ExecContext(ctx, `
			INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,operator_id,operator_name,org_id)
			VALUES ($1,$2,$3,'INBOUND',$4,'fixture','Fixture Operator',$5)`,
			uuid.New(), itemID, locationID, quantity, testOrg); err != nil {
			t.Fatalf("insert movement fixture: %v", err)
		}
	}
	insertQuantity(lowItemID, locAID, 3)
	insertQuantity(outItemID, locAID, 1)
	insertQuantity(outItemID, locBID, -1)
	insertQuantity(highItemID, locAID, 10)
	insertQuantity(highItemID, locBID, 5)
	insertQuantity(midItemID, locAID, 2)
	insertQuantity(midItemID, locBID, 1)

	category := &categoryID
	active := boolPointer(true)
	page := pagination.Params{Page: 1, PageSize: 20}
	ids := func(result ItemPage) []uuid.UUID {
		t.Helper()
		values := make([]uuid.UUID, 0, len(result.Items))
		for _, item := range result.Items {
			values = append(values, item.ID)
		}
		return values
	}
	assertIDs := func(name string, result ItemPage, want ...string) {
		t.Helper()
		got := ids(result)
		if len(got) != len(want) {
			t.Fatalf("%s: ids = %v, want %v", name, got, want)
		}
		for index, id := range want {
			if got[index] != uuid.MustParse(id) {
				t.Fatalf("%s: ids = %v, want %v", name, got, want)
			}
		}
	}

	t.Run("item status and chip counts", func(t *testing.T) {
		all, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active})
		if err != nil {
			t.Fatalf("get all items: %v", err)
		}
		if all.Total != 4 || all.StatusCounts != (ItemStatusCounts{All: 4, Low: 1, Out: 1}) {
			t.Fatalf("all items = total %d counts %+v, want 4 and {4 1 1}", all.Total, all.StatusCounts)
		}

		low, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Status: "low"})
		if err != nil {
			t.Fatalf("get low items: %v", err)
		}
		assertIDs("low", low, lowItemID)
		if low.StatusCounts != (ItemStatusCounts{All: 4, Low: 1, Out: 1}) {
			t.Fatalf("low counts = %+v, want the unfiltered {4 1 1}", low.StatusCounts)
		}

		out, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Status: "out"})
		if err != nil {
			t.Fatalf("get out items: %v", err)
		}
		assertIDs("out", out, outItemID)
		if out.StatusCounts != (ItemStatusCounts{All: 4, Low: 1, Out: 1}) {
			t.Fatalf("out counts = %+v, want the unfiltered {4 1 1}", out.StatusCounts)
		}

		every, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Status: "all"})
		if err != nil || every.Total != 4 {
			t.Fatalf("status=all = total %d, err %v; want every item", every.Total, err)
		}
	})

	t.Run("stock sorts use item totals across active locations", func(t *testing.T) {
		desc, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Sort: "stock_desc"})
		if err != nil {
			t.Fatalf("stock_desc: %v", err)
		}
		// P20-HIGH has 15, P20-MID and P20-LOW tie at 3 and break the tie by
		// name, as name_asc orders them, and P20-OUT has 0.
		nameAsc, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Sort: "name_asc"})
		if err != nil {
			t.Fatalf("name_asc for tie order: %v", err)
		}
		tieFirst, tieSecond := lowItemID, midItemID
		for _, item := range nameAsc.Items {
			if item.ID == uuid.MustParse(midItemID) {
				tieFirst, tieSecond = midItemID, lowItemID
				break
			}
			if item.ID == uuid.MustParse(lowItemID) {
				break
			}
		}
		assertIDs("stock_desc", desc, highItemID, tieFirst, tieSecond, outItemID)

		asc, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Sort: "stock_asc"})
		if err != nil {
			t.Fatalf("stock_asc: %v", err)
		}
		assertIDs("stock_asc", asc, outItemID, tieFirst, tieSecond, highItemID)
	})

	t.Run("name sort ties to id", func(t *testing.T) {
		asc, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Sort: "name_asc"})
		if err != nil {
			t.Fatalf("name_asc: %v", err)
		}
		desc, err := store.GetItems(ctx, page, ItemFilters{CategoryID: category, IsActive: active, Sort: "name_desc"})
		if err != nil {
			t.Fatalf("name_desc: %v", err)
		}
		if len(asc.Items) != 4 || len(desc.Items) != 4 {
			t.Fatalf("name sorts = %d and %d rows, want 4", len(asc.Items), len(desc.Items))
		}
		for index := range asc.Items {
			if asc.Items[index].ID != desc.Items[len(desc.Items)-1-index].ID {
				t.Fatalf("name_desc is not the reverse of name_asc: %v / %v", ids(asc), ids(desc))
			}
		}
	})

	t.Run("location search normalises Arabic letters and digits", func(t *testing.T) {
		for name, query := range map[string]string{
			"arabic yeh and kaf":  "يخچال",
			"persian yeh and kaf": "یخچال",
			"ascii digit":         "2",
		} {
			locations, err := store.GetLocations(ctx, page, LocationFilters{IsActive: active, Q: query})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if locations.Total != 1 || len(locations.Items) != 1 {
				t.Fatalf("%s: %+v, want exactly one location", name, locations)
			}
			want := "LOC-ALPHA"
			if query == "2" {
				want = "LOC-BETA"
			}
			if locations.Items[0].Code != want {
				t.Fatalf("%s: matched %s, want %s", name, locations.Items[0].Code, want)
			}
		}
	})

	t.Run("location item counts sort deterministically", func(t *testing.T) {
		desc, err := store.GetLocations(ctx, page, LocationFilters{IsActive: active, Sort: "items_desc"})
		if err != nil {
			t.Fatalf("items_desc: %v", err)
		}
		// LOC-ALPHA stocks four distinct items; LOC-BETA stocks three (P20-LOW
		// nets to zero there).
		if desc.Total != 2 || len(desc.Items) != 2 || desc.Items[0].Code != "LOC-ALPHA" || desc.Items[1].Code != "LOC-BETA" {
			t.Fatalf("items_desc = %+v, want LOC-ALPHA then LOC-BETA", desc)
		}
		asc, err := store.GetLocations(ctx, page, LocationFilters{IsActive: active, Sort: "items_asc"})
		if err != nil {
			t.Fatalf("items_asc: %v", err)
		}
		if len(asc.Items) != 2 || asc.Items[0].Code != "LOC-BETA" || asc.Items[1].Code != "LOC-ALPHA" {
			t.Fatalf("items_asc = %+v, want LOC-BETA then LOC-ALPHA", asc)
		}
	})
}
