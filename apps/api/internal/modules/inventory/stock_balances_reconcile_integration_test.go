package inventory

import (
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestStockBalancesReconcileWithLedger applies real movement batches through the
// application layer and checks, after each one, that the balance table matches
// the ledger. Balance reads must return the exact quantities and statuses.
func TestStockBalancesReconcileWithLedger(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := testContext()
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)
	app := NewMovementBatchApplication(store)

	const (
		reconCategoryID = "e3000000-0000-0000-0000-000000000001"
		reconLocAID     = "e1000000-0000-0000-0000-000000000001"
		reconLocBID     = "e1000000-0000-0000-0000-000000000002"
		reconItem1ID    = "e2000000-0000-0000-0000-000000000001"
		reconItem2ID    = "e2000000-0000-0000-0000-000000000002"
		reconSubject    = "ledger-recon-staff"
	)
	type reconKey struct{ item, location uuid.UUID }

	locA := uuid.MustParse(reconLocAID)
	locB := uuid.MustParse(reconLocBID)
	item1 := uuid.MustParse(reconItem1ID)
	item2 := uuid.MustParse(reconItem2ID)

	if _, err := db.ExecContext(ctx, `
		INSERT INTO categories (id,org_id,slug,name_fa,name_en,path)
		VALUES ($1,$2,'ledger-recon','ledger-recon','ledger-recon',text2ltree('ledger_recon'))`, reconCategoryID, testOrg); err != nil {
		t.Fatalf("insert category fixture: %v", err)
	}
	siteID := ensureDefaultSite(t, ctx, db)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO locations (id,site_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability,org_id)
		VALUES
			($1,$4,'RECON-A','انبار الف','Recon Store A','STORAGE',text2ltree('recon_a'),TRUE,FALSE,'inventory_storage','perishable','ambient',$3),
			($2,$4,'RECON-B','انبار ب','Recon Store B','STORAGE',text2ltree('recon_b'),TRUE,FALSE,'inventory_storage','perishable','ambient',$3)`,
		reconLocAID, reconLocBID, testOrg, siteID); err != nil {
		t.Fatalf("insert location fixtures: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active,org_id)
		VALUES
			($1,$3,'RECON-I1','کالای یک','Recon Item One','kg',0,NULL,0,'ambient',TRUE,$4),
			($2,$3,'RECON-I2','کالای دو','Recon Item Two','kg',0,NULL,0,'ambient',TRUE,$4)`,
		reconItem1ID, reconItem2ID, reconCategoryID, testOrg); err != nil {
		t.Fatalf("insert item fixtures: %v", err)
	}

	// assertNoDrift requires the balance table to agree with the ledger for
	// every organization. The test connection bypasses row-level security.
	assertNoDrift := func(label string) {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory.stock_balance_drift()`).Scan(&n); err != nil {
			t.Fatalf("%s: stock_balance_drift: %v", label, err)
		}
		if n != 0 {
			t.Fatalf("%s: stock_balance_drift() returned %d rows, want 0", label, n)
		}
	}

	apply := func(label string, request models.MovementBatchRequest, canAdjust bool) {
		t.Helper()
		if _, err := app.Create(ctx, request, reconSubject, canAdjust); err != nil {
			t.Fatalf("%s: create batch: %v", label, err)
		}
		assertNoDrift(label)
	}

	// balances returns every item-location pair that has ledger rows, keyed by
	// item and location.
	balances := func() map[reconKey]models.InventoryBalance {
		t.Helper()
		page, err := store.GetInventoryBalances(ctx, pagination.Params{Page: 1, PageSize: 500}, BalanceFilters{WithMovements: true})
		if err != nil {
			t.Fatalf("get inventory balances: %v", err)
		}
		out := make(map[reconKey]models.InventoryBalance, len(page.Items))
		for _, b := range page.Items {
			out[reconKey{item: b.ItemID, location: b.LocationID}] = b
		}
		return out
	}

	expectStock := func(label string, all map[reconKey]models.InventoryBalance, item, location uuid.UUID, want float64, wantStatus string) {
		t.Helper()
		b, ok := all[reconKey{item: item, location: location}]
		if !ok {
			t.Fatalf("%s: pair has no balance row, want current_stock %v", label, want)
		}
		if b.CurrentStock != want {
			t.Fatalf("%s: current_stock = %v, want %v", label, b.CurrentStock, want)
		}
		if b.StockStatus != wantStatus {
			t.Fatalf("%s: stock_status = %s, want %s", label, b.StockStatus, wantStatus)
		}
		if b.LastMovementAt == nil {
			t.Fatalf("%s: last_movement_at is nil for a pair with movements", label)
		}
	}

	// 1. Receive: a fractional inbound quantity, and a whole one at the other
	// location.
	apply("receive", models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionReceive,
		Entries: []models.MovementBatchEntry{
			{ItemID: item1, LocationID: &locA, Quantity: 1.234},
			{ItemID: item2, LocationID: &locB, Quantity: 4},
		},
	}, false)

	// 2. Consume: item1 at locA goes to 1.178. item2 at locB is consumed to
	// exactly zero.
	apply("consume", models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionConsume,
		Entries: []models.MovementBatchEntry{
			{ItemID: item1, LocationID: &locA, Quantity: 0.056},
			{ItemID: item2, LocationID: &locB, Quantity: 4},
		},
	}, false)
	expectStock("after consume item1 locA", balances(), item1, locA, 1.178, "NORMAL")
	expectStock("after consume item2 locB", balances(), item2, locB, 0, "OUT_OF_STOCK")

	// 3. Transfer: 0.5 of item1 moves from locA to locB.
	apply("transfer", models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionTransfer,
		Entries: []models.MovementBatchEntry{
			{ItemID: item1, FromLocationID: &locA, ToLocationID: &locB, Quantity: 0.5},
		},
	}, false)
	all := balances()
	expectStock("after transfer item1 locA", all, item1, locA, 0.678, "NORMAL")
	expectStock("after transfer item1 locB", all, item1, locB, 0.5, "NORMAL")

	// 4. Adjustment: item1 at locB is counted at 0.056.
	physical := 0.056
	apply("adjust", models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionAdjust,
		Entries: []models.MovementBatchEntry{
			{ItemID: item1, LocationID: &locB, PhysicalCount: &physical},
		},
	}, true)
	expectStock("after adjust item1 locB", balances(), item1, locB, 0.056, "NORMAL")

	// 5. Waste: 0.178 of item1 at locA is spoiled.
	spoiled := "spoiled"
	apply("waste", models.MovementBatchRequest{
		RequestID:  uuid.New(),
		Action:     models.InventoryActionWaste,
		ReasonCode: &spoiled,
		Entries: []models.MovementBatchEntry{
			{ItemID: item1, LocationID: &locA, Quantity: 0.178},
		},
	}, false)

	// Final state.
	all = balances()
	expectStock("final item1 locA", all, item1, locA, 0.5, "NORMAL")
	expectStock("final item1 locB", all, item1, locB, 0.056, "NORMAL")
	expectStock("final item2 locB", all, item2, locB, 0, "OUT_OF_STOCK")
	if _, ok := all[reconKey{item: item2, location: locA}]; ok {
		t.Fatal("item2 at locA has no movements but appears with WithMovements=true")
	}
}
