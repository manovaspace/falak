package inventory

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

func TestInventoryCollectionsBalancesMovementsAndDashboardQueries(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := testContext()
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)

	const (
		coldItemID = "b0000000-0000-0000-0000-000000000001"
		dryItemID  = "b0000000-0000-0000-0000-000000000002"
		offItemID  = "b0000000-0000-0000-0000-000000000003"
		locAID     = "a0000000-0000-0000-0000-000000000001"
		locBID     = "a0000000-0000-0000-0000-000000000002"
		locOffID   = "a0000000-0000-0000-0000-000000000003"
		batchID    = "c0000000-0000-0000-0000-000000000001"
	)

	if _, err := db.ExecContext(ctx, `UPDATE locations SET is_active=FALSE`); err != nil {
		t.Fatalf("deactivate migration fixtures: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE categories SET is_active=FALSE WHERE slug='office'`); err != nil {
		t.Fatalf("deactivate category fixture: %v", err)
	}
	siteID := ensureDefaultSite(t, ctx, db)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO locations (id,site_id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,org_id)
		VALUES
			($1,$5,'TEST-A','مخزن یک','Test Store A','STORE',text2ltree('test_a'),TRUE,FALSE,'inventory_storage','perishable',$4),
			($2,$5,'TEST-B','مخزن دو','Test Store B','STORE',text2ltree('test_b'),TRUE,FALSE,'inventory_storage','perishable',$4),
			($3,$5,'TEST-OFF','مخزن غیرفعال','Inactive Store','STORE',text2ltree('test_off'),FALSE,FALSE,'inventory_storage','perishable',$4)`, locAID, locBID, locOffID, testOrg, siteID); err != nil {
		t.Fatalf("insert location fixtures: %v", err)
	}
	var categoryID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM categories WHERE slug='protein'`).Scan(&categoryID); err != nil {
		t.Fatalf("find test category: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active,org_id)
		VALUES
			($1,$4,'TEST-COLD','مرغ سرد','Test Cold Chicken','kg',2,5,10,'fridge',TRUE,$5),
			($2,$4,'TEST-DRY','برنج خشک','Test Dry Rice','kg',1,3,8,'ambient',TRUE,$5),
			($3,$4,'TEST-OFF','کالای غیرفعال','Inactive Item','kg',0,NULL,0,'ambient',FALSE,$5)`, coldItemID, dryItemID, offItemID, categoryID, testOrg); err != nil {
		t.Fatalf("insert item fixtures: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO item_location_settings (id,item_id,location_id,min_threshold,warn_threshold,target_stock,org_id)
		VALUES ('d0000000-0000-0000-0000-000000000001',$1,$2,2,5,10,$3)`, coldItemID, locAID, testOrg); err != nil {
		t.Fatalf("insert location setting fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory_movement_batches (id,request_id,request_hash,action,operator_id,org_id) VALUES ($1,$2,repeat('a',64),'transfer','fixture',$3)`, batchID, "c0000000-0000-0000-0000-000000000002", testOrg); err != nil {
		t.Fatalf("insert movement batch fixture: %v", err)
	}
	base := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	insertMovement := func(id, itemID, locationID, kind string, quantity float64, at time.Time, batch string) {
		t.Helper()
		_, err := db.ExecContext(ctx, `
			INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,created_at,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, id, itemID, locationID, kind, quantity, batch, nullableUUID(batch), "staff-1", "Fixture Operator", at, testOrg)
		if err != nil {
			t.Fatalf("insert %s movement: %v", kind, err)
		}
	}
	insertMovement("e0000000-0000-0000-0000-000000000001", coldItemID, locAID, "INBOUND", 10, base, "")
	insertMovement("e0000000-0000-0000-0000-000000000002", coldItemID, locAID, "CONSUME", -4, base.Add(24*time.Hour), "")
	insertMovement("e0000000-0000-0000-0000-000000000003", coldItemID, locAID, "TRANSFER_OUT", -2, base.Add(48*time.Hour), batchID)
	insertMovement("e0000000-0000-0000-0000-000000000004", coldItemID, locBID, "TRANSFER_IN", 2, base.Add(48*time.Hour), batchID)
	insertMovement("e0000000-0000-0000-0000-000000000005", dryItemID, locBID, "INBOUND", 4, base.Add(72*time.Hour), "")
	insertMovement("e0000000-0000-0000-0000-000000000006", dryItemID, locBID, "WASTE", -1, base.Add(96*time.Hour), "")

	t.Run("collections filter and paginate", func(t *testing.T) {
		categories, err := store.GetCategories(ctx, pagination.Params{Page: 1, PageSize: 1}, CategoryFilters{IsActive: boolPointer(true)})
		if err != nil {
			t.Fatalf("get categories: %v", err)
		}
		if categories.Total < 2 || len(categories.Items) != 1 || categories.Page != 1 || categories.PageSize != 1 {
			t.Fatalf("category page = %+v, want active rows and one-row page", categories)
		}
		inactiveCategories, err := store.GetCategories(ctx, pagination.Params{Page: 1, PageSize: 10}, CategoryFilters{IsActive: boolPointer(false)})
		if err != nil || inactiveCategories.Total != 1 || len(inactiveCategories.Items) != 1 || inactiveCategories.Items[0].Slug != "office" {
			t.Fatalf("inactive category result = %+v, err %v", inactiveCategories, err)
		}

		locations, err := store.GetLocations(ctx, pagination.Params{Page: 1, PageSize: 1}, LocationFilters{IsActive: boolPointer(true)})
		if err != nil || locations.Total != 2 || len(locations.Items) != 1 {
			t.Fatalf("active location result = %+v, err %v", locations, err)
		}
		inactiveLocations, err := store.GetLocations(ctx, pagination.Params{Page: 1, PageSize: 10}, LocationFilters{IsActive: boolPointer(false)})
		if err != nil || inactiveLocations.Total != 5 {
			t.Fatalf("inactive location total = %d, want 5; err %v", inactiveLocations.Total, err)
		}

		items, err := store.GetItems(ctx, pagination.Params{Page: 1, PageSize: 10}, ItemFilters{Q: "Test", CategoryID: &categoryID, IsActive: boolPointer(true)})
		if err != nil || items.Total != 2 || len(items.Items) != 2 {
			t.Fatalf("filtered items = %+v, err %v", items, err)
		}
		searched, err := store.GetItems(ctx, pagination.Params{Page: 1, PageSize: 10}, ItemFilters{Q: "Cold", IsActive: boolPointer(true)})
		if err != nil || searched.Total != 1 || len(searched.Items) != 1 || searched.Items[0].SKU != "TEST-COLD" {
			t.Fatalf("searched items = %+v, err %v", searched, err)
		}

		settings, err := store.GetLocationSettings(ctx, pagination.Params{Page: 1, PageSize: 10}, LocationSettingsFilters{ItemID: uuidPointer(uuid.MustParse(coldItemID)), LocationID: uuidPointer(uuid.MustParse(locAID))})
		if err != nil || settings.Total != 1 || len(settings.Items) != 1 || settings.Items[0].MinThreshold != 2 || settings.Items[0].WarnThreshold == nil || *settings.Items[0].WarnThreshold != 5 {
			t.Fatalf("filtered settings = %+v, err %v", settings, err)
		}
	})

	t.Run("balances honor filters, overrides, and severity", func(t *testing.T) {
		itemID, locationID := uuid.MustParse(coldItemID), uuid.MustParse(locAID)
		page, err := store.GetInventoryBalances(ctx, pagination.Params{Page: 1, PageSize: 10}, BalanceFilters{ItemID: &itemID, LocationID: &locationID})
		if err != nil || page.Total != 1 || len(page.Items) != 1 {
			t.Fatalf("filtered balances = %+v, err %v", page, err)
		}
		balance := page.Items[0]
		if balance.CurrentStock != 4 || balance.MinThreshold != 2 || balance.WarnThreshold == nil || *balance.WarnThreshold != 5 || balance.StockStatus != "NORMAL" || balance.LastMovementAt == nil {
			t.Fatalf("balance = %+v, want stock 4 with location thresholds and movement timestamp", balance)
		}
		withMovements, err := store.GetInventoryBalances(ctx, pagination.Params{Page: 1, PageSize: 100}, BalanceFilters{WithMovements: true})
		if err != nil || withMovements.Total != len(withMovements.Items) || withMovements.Total == 0 {
			t.Fatalf("with-movement balances = %+v, err %v", withMovements, err)
		}
		for _, row := range withMovements.Items {
			if row.LastMovementAt == nil {
				t.Fatalf("with-movement balance %s/%s has no ledger rows", row.ItemID, row.LocationID)
			}
		}
		for status, want := range map[string]int{"critical": 2, "approaching": 2, "ok": 0, "alert": 4} {
			result, err := store.GetInventoryBalances(ctx, pagination.Params{Page: 1, PageSize: 20}, BalanceFilters{Status: status})
			if err != nil || result.Total != want {
				t.Errorf("%s balance count = %d, want %d; err %v", status, result.Total, want, err)
			}
		}
	})

	t.Run("single movement and operator directory honor scope", func(t *testing.T) {
		all, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 100}, MovementFilters{})
		if err != nil || len(all.Items) == 0 {
			t.Fatalf("movements = %+v, err %v", all, err)
		}
		first := all.Items[0]

		transactionKey := first.ID
		if first.BatchID != nil {
			transactionKey = *first.BatchID
		}
		transaction, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 100}, MovementFilters{TransactionID: &transactionKey})
		if err != nil || len(transaction.Items) == 0 {
			t.Fatalf("transaction rows = %+v, err %v", transaction, err)
		}
		for _, row := range transaction.Items {
			key := row.ID
			if row.BatchID != nil {
				key = *row.BatchID
			}
			if key != transactionKey {
				t.Fatalf("row %s belongs to transaction %s, want %s", row.ID, key, transactionKey)
			}
		}
		missing := uuid.New()
		if none, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 10}, MovementFilters{TransactionID: &missing}); err != nil || none.Total != 0 {
			t.Fatalf("unknown transaction rows = %+v, err %v", none, err)
		}
		scopedOut, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 100}, MovementFilters{TransactionID: &transactionKey, OperatorID: "not-an-operator"})
		if err != nil || scopedOut.Total != 0 {
			t.Fatalf("out-of-scope transaction rows = %+v, err %v", scopedOut, err)
		}

		operators, err := store.GetMovementOperators(ctx, pagination.Params{Page: 1, PageSize: 100}, "", "", MovementVisibility{})
		if err != nil || operators.Total == 0 || operators.Total != len(operators.Items) {
			t.Fatalf("operators = %+v, err %v", operators, err)
		}
		seen := map[string]bool{}
		for _, op := range operators.Items {
			if seen[op.OperatorID] {
				t.Fatalf("operator %s listed twice", op.OperatorID)
			}
			seen[op.OperatorID] = true
		}
		scoped, err := store.GetMovementOperators(ctx, pagination.Params{Page: 1, PageSize: 100}, first.OperatorID, "", MovementVisibility{})
		if err != nil || scoped.Total != 1 || scoped.Items[0].OperatorID != first.OperatorID {
			t.Fatalf("scoped operators = %+v, err %v", scoped, err)
		}
	})

	t.Run("movement filters group transfers and dashboard counts ledger", func(t *testing.T) {
		all, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 2}, MovementFilters{})
		if err != nil || all.Total != 5 || len(all.Items) != 2 || all.Items[0].ID != uuid.MustParse("e0000000-0000-0000-0000-000000000006") {
			t.Fatalf("movement page = %+v, err %v", all, err)
		}
		transfers, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 10}, MovementFilters{MovementType: "transfer"})
		if err != nil || transfers.Total != 1 || len(transfers.Items) != 1 || transfers.Items[0].ToLocationID == nil || *transfers.Items[0].ToLocationID != uuid.MustParse(locBID) {
			t.Fatalf("transfer movement = %+v, err %v", transfers, err)
		}
		intakes, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 10}, MovementFilters{MovementType: "intake", Q: "fixture operator"})
		if err != nil || intakes.Total != 2 {
			t.Fatalf("filtered intakes = %+v, err %v", intakes, err)
		}
		from, to := base.Add(24*time.Hour), base.Add(72*time.Hour)
		dateRange, err := store.GetMovements(ctx, pagination.Params{Page: 1, PageSize: 10}, MovementFilters{From: &from, To: &to})
		if err != nil || dateRange.Total != 2 {
			t.Fatalf("date-filtered movements = %+v, err %v", dateRange, err)
		}

		summary, err := store.GetDashboardSummary(ctx, 3, DashboardScope{IncludeSeverity: true})
		if err != nil {
			t.Fatalf("get dashboard summary: %v", err)
		}
		if summary.ActiveItems != 2 || summary.ActiveLocations != 2 || summary.MovementTotal != 5 || summary.CriticalStock != 2 || summary.ApproachingStock != 2 || !summary.SeverityVisible || len(summary.RecentMovements) != 3 {
			t.Fatalf("dashboard summary = %+v, want 2 active items/locations, 5 operations, 2 critical, 2 approaching, visible severity and 3 recent", summary)
		}
	})
	t.Run("movement summary counts whole operations per bucket in the requested timezone", func(t *testing.T) {
		// Fixtures: intake +0d, usage +1d, transfer batch +2d (two rows, one
		// operation), intake +3d, waste +4d, all at 12:00 UTC (15:30 Tehran).
		from, to := base.Add(-time.Hour), base.Add(5*24*time.Hour)
		daily, err := store.GetMovementSummary(ctx, MovementSummaryFilters{From: from, To: to, Interval: summaryIntervalDay, Timezone: "Asia/Tehran"})
		if err != nil || len(daily.Buckets) != 5 {
			t.Fatalf("daily summary = %+v, err %v; want 5 buckets", daily, err)
		}
		want := []MovementSummaryBucket{{Intake: 1}, {Usage: 1}, {Transfer: 1}, {Intake: 1}, {Waste: 1}}
		for i, bucket := range daily.Buckets {
			wanted := want[i]
			wanted.Start = bucket.Start
			if bucket != wanted {
				t.Errorf("bucket %d = %+v, want counts %+v", i, bucket, wanted)
			}
		}
		// Buckets are cut on the Tehran wall clock: midnight there is 20:30 UTC.
		if got := daily.Buckets[0].Start.UTC(); got != time.Date(2026, 1, 9, 20, 30, 0, 0, time.UTC) {
			t.Errorf("first daily bucket starts %s, want Tehran midnight 2026-01-09T20:30Z", got)
		}
		hourly, err := store.GetMovementSummary(ctx, MovementSummaryFilters{From: from, To: base.Add(time.Hour), Interval: summaryIntervalHours, Timezone: "Asia/Tehran"})
		if err != nil || len(hourly.Buckets) != 1 || hourly.Buckets[0].Start.UTC() != time.Date(2026, 1, 10, 11, 30, 0, 0, time.UTC) {
			t.Fatalf("3h summary = %+v, err %v; want one 15:00 Tehran bucket (11:30Z)", hourly, err)
		}
		mine, err := store.GetMovementSummary(ctx, MovementSummaryFilters{From: from, To: to, Interval: summaryIntervalDay, Timezone: "UTC", OperatorID: "someone-else"})
		if err != nil || len(mine.Buckets) != 0 {
			t.Fatalf("summary for another operator = %+v, err %v; want no buckets", mine, err)
		}
	})
	t.Run("movement filters combine lists, category, location and reason", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, `UPDATE stock_movements SET reason_code='spoiled' WHERE id='e0000000-0000-0000-0000-000000000006'`); err != nil {
			t.Fatalf("set reason fixture: %v", err)
		}
		var officeID uuid.UUID
		if err := db.QueryRowContext(ctx, `SELECT id FROM categories WHERE slug='office'`).Scan(&officeID); err != nil {
			t.Fatalf("find office category: %v", err)
		}
		cold, dry := uuid.MustParse(coldItemID), uuid.MustParse(dryItemID)
		locA, locB := uuid.MustParse(locAID), uuid.MustParse(locBID)
		page := pagination.Params{Page: 1, PageSize: 20}
		oldest, err := store.GetMovements(ctx, page, MovementFilters{Oldest: true})
		if err != nil || len(oldest.Items) != 5 || oldest.Items[0].ID != uuid.MustParse("e0000000-0000-0000-0000-000000000001") {
			t.Fatalf("oldest-first movements = %+v, err %v", oldest, err)
		}
		for name, tc := range map[string]struct {
			filter MovementFilters
			want   int
		}{
			"several types":            {MovementFilters{MovementTypes: []string{"usage", "waste"}}, 2},
			"several items":            {MovementFilters{ItemIDs: []uuid.UUID{cold, dry}}, 5},
			"one listed item":          {MovementFilters{ItemIDs: []uuid.UUID{dry}}, 2},
			"category":                 {MovementFilters{CategoryID: &categoryID}, 5},
			"other category":           {MovementFilters{CategoryID: &officeID}, 0},
			"location as source":       {MovementFilters{LocationID: &locA}, 3},
			"location incl. transfers": {MovementFilters{LocationID: &locB}, 3},
			"reason":                   {MovementFilters{ReasonCode: "spoiled"}, 1},
			"unknown reason":           {MovementFilters{ReasonCode: "nope"}, 0},
			"unknown type":             {MovementFilters{MovementType: "bogus"}, 0},
			"combined":                 {MovementFilters{MovementTypes: []string{"waste"}, LocationID: &locB, ItemIDs: []uuid.UUID{dry}}, 1},
			"combined excludes":        {MovementFilters{MovementTypes: []string{"waste"}, LocationID: &locA}, 0},
		} {
			result, err := store.GetMovements(ctx, page, tc.filter)
			if err != nil || result.Total != tc.want || len(result.Items) != tc.want {
				t.Errorf("%s: total %d rows %d, want %d; err %v", name, result.Total, len(result.Items), tc.want, err)
			}
		}
	})
	t.Run("dashboard scope narrows movements and hides severity", func(t *testing.T) {
		// Every fixture movement belongs to staff-1. Add one row for another
		// operator so the scoped summary has something to exclude.
		if _, err := db.ExecContext(ctx, `
			INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,created_at,org_id)
			VALUES ($1,$2,$3,'INBOUND',1,'',NULL,$4,'Other Operator',$5,$6)`,
			"e0000000-0000-0000-0000-000000000007", dryItemID, locBID, "other-operator", base.Add(120*time.Hour), testOrg); err != nil {
			t.Fatalf("insert other-operator movement: %v", err)
		}

		mine, err := store.GetDashboardSummary(ctx, 10, DashboardScope{OperatorID: "staff-1", IncludeSeverity: false})
		if err != nil {
			t.Fatalf("get scoped dashboard summary: %v", err)
		}
		if mine.MovementTotal != 5 || len(mine.RecentMovements) != 5 {
			t.Fatalf("scoped dashboard movements = %+v, want 5 staff-1 rows", mine)
		}
		for _, row := range mine.RecentMovements {
			if row.OperatorID != "staff-1" {
				t.Fatalf("scoped dashboard row operator = %q, want staff-1", row.OperatorID)
			}
		}
		if mine.SeverityVisible || mine.CriticalStock != 0 || mine.ApproachingStock != 0 {
			t.Fatalf("scoped dashboard severity = %+v, want hidden and zero", mine)
		}

		all, err := store.GetDashboardSummary(ctx, 10, DashboardScope{IncludeSeverity: false})
		if err != nil {
			t.Fatalf("get all-operator dashboard summary: %v", err)
		}
		if all.MovementTotal != 6 || len(all.RecentMovements) != 6 {
			t.Fatalf("all-operator dashboard movements = %+v, want 6 rows", all)
		}
		if all.SeverityVisible || all.CriticalStock != 0 || all.ApproachingStock != 0 {
			t.Fatalf("all-operator dashboard severity = %+v, want hidden and zero", all)
		}
	})
	t.Run("deactivating item with active balance returns ErrConflict", func(t *testing.T) {
		cold := uuid.MustParse(coldItemID)
		err := store.DeactivateItem(ctx, cold)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("DeactivateItem(cold) = %v, want %v", err, ErrConflict)
		}
	})
}

func nullableUUID(value string) *uuid.UUID {
	if value == "" {
		return nil
	}
	parsed := uuid.MustParse(value)
	return &parsed
}

func boolPointer(value bool) *bool { return &value }

func uuidPointer(value uuid.UUID) *uuid.UUID { return &value }
