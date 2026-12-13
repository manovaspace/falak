package inventory

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var demoTestToday = time.Date(2026, 10, 28, 0, 0, 0, 0, time.UTC)

func TestDemoCatalogIsConsistent(t *testing.T) {
	if len(demoCatalog) < 150 {
		t.Errorf("catalog has %d items; a large restaurant needs more than 150", len(demoCatalog))
	}
	seen := map[string]bool{}
	for _, item := range demoCatalog {
		if seen[item.sku] {
			t.Errorf("duplicate sku %s", item.sku)
		}
		seen[item.sku] = true
		if _, ok := demoColors[item.category]; !ok {
			t.Errorf("%s: unknown category %q", item.sku, item.category)
		}
		switch item.unit {
		case "kg", "l", "each", "pack":
		default:
			t.Errorf("%s: unit %q is not one the web app maps", item.sku, item.unit)
		}
		switch item.storage {
		case "ambient", "fridge", "icebox":
		default:
			t.Errorf("%s: storage %q is not ambient, fridge or icebox", item.sku, item.storage)
		}
		if item.nameFA == "" {
			t.Errorf("%s: names are required in both languages", item.sku)
		}
		if en := item.englishName(); en == "" || en == item.nameFA {
			t.Errorf("%s: missing distinct English name", item.sku)
		}
		if item.min < 0 || item.min > item.warn || item.warn > item.target {
			t.Errorf("%s: thresholds must satisfy 0 <= min <= warn <= target, got %v/%v/%v", item.sku, item.min, item.warn, item.target)
		}
	}
}

func TestDemoPlanReplaysWithinStockRules(t *testing.T) {
	plan := buildDemoPlan(demoTestToday)
	items := map[string]demoItem{}
	for _, item := range demoCatalog {
		items[item.sku] = item
	}
	capability := map[string]string{"COLD-ROOM": "", "FREEZER-1": ""}
	for _, loc := range demoLocations {
		capability[loc.code] = loc.capability
	}
	balance := demoStock{}
	for _, batch := range plan {
		if len(batch.entries) == 0 || len(batch.entries) > demoBatchLimit {
			t.Fatalf("batch %s has %d entries; want 1..%d", batch.key, len(batch.entries), demoBatchLimit)
		}
		for _, m := range batch.entries {
			item, ok := items[m.sku]
			if !ok {
				t.Fatalf("batch %s: unknown sku %s", batch.key, m.sku)
			}
			want, known := capability[m.location]
			if !known {
				t.Fatalf("batch %s: unknown location %s", batch.key, m.location)
			}
			if want != "" && want != item.storage {
				t.Errorf("%s (%s) stored at %s, which holds %s", m.sku, item.storage, m.location, want)
			}
			switch m.kind {
			case models.MovementInbound, models.MovementTransferIn:
				if m.quantity <= 0 {
					t.Errorf("%s %s: quantity %v must be positive", m.kind, m.sku, m.quantity)
				}
			case models.MovementTransferOut, models.MovementConsume, models.MovementWaste:
				if m.quantity >= 0 {
					t.Errorf("%s %s: quantity %v must be negative", m.kind, m.sku, m.quantity)
				}
			case models.MovementAdjustment:
			default:
				t.Fatalf("batch %s: unknown movement type %s", batch.key, m.kind)
			}
			key := demoStockKey(m.sku, m.location)
			balance[key] = round3(balance[key] + m.quantity)
			if balance[key] < 0 {
				t.Fatalf("%s at %s went negative (%v) in batch %s", m.sku, m.location, balance[key], batch.key)
			}
		}
	}
}

func TestDemoPlanCoversDemoCases(t *testing.T) {
	plan := buildDemoPlan(demoTestToday)
	kinds := map[string]bool{}
	actions := map[string]bool{}
	reasons := map[string]bool{}
	var lineStock, branchStock bool
	for _, batch := range plan {
		actions[batch.action] = true
		for _, m := range batch.entries {
			kinds[m.kind] = true
			if m.reason != "" {
				reasons[m.reason] = true
			}
			lineStock = lineStock || m.location == "LINE-FRY"
			branchStock = branchStock || m.location == "BR2-DRY" || m.location == "BR2-CHILL"
		}
	}
	for _, kind := range []string{models.MovementInbound, models.MovementTransferOut, models.MovementTransferIn, models.MovementConsume, models.MovementWaste, models.MovementAdjustment} {
		if !kinds[kind] {
			t.Errorf("plan has no %s movement", kind)
		}
	}
	for _, action := range []string{models.InventoryActionReceive, models.InventoryActionTransfer, models.InventoryActionConsume, models.InventoryActionWaste, models.InventoryActionAdjust} {
		if !actions[action] {
			t.Errorf("plan has no %s batch", action)
		}
	}
	for _, reason := range demoWasteReasons {
		if !reasons[reason] {
			t.Errorf("plan has no waste row with reason %s", reason)
		}
	}
	if !lineStock {
		t.Error("plan never stocks the fryer line")
	}
	if !branchStock {
		t.Error("plan never transfers to Branch 2")
	}

	// The final balance must show each stock state the screens display: out of
	// stock, low (at or under the restaurant minimum) and normal.
	balance := demoStock{}
	for _, batch := range plan {
		for _, m := range batch.entries {
			balance[demoStockKey(m.sku, m.location)] = round3(balance[demoStockKey(m.sku, m.location)] + m.quantity)
		}
	}
	var outOfStock, low, normal int
	for _, item := range demoCatalog {
		qty := balance.balance(item.sku, item.home())
		switch {
		case qty == 0:
			outOfStock++
		case qty <= item.min:
			low++
		default:
			normal++
		}
	}
	if outOfStock == 0 || low == 0 || normal == 0 {
		t.Errorf("end state needs every stock status; got out=%d low=%d normal=%d", outOfStock, low, normal)
	}
}

func TestDemoPlanIsDeterministic(t *testing.T) {
	if !reflect.DeepEqual(buildDemoPlan(demoTestToday), buildDemoPlan(demoTestToday)) {
		t.Fatal("two plans for the same day differ; re-running the seed would add different rows")
	}
}

func TestDemoSeedIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)
	if err := store.SeedDemoData(ctx); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first := demoRowCounts(ctx, t, db)
	if first.items != len(demoCatalog) {
		t.Fatalf("items = %d, want %d", first.items, len(demoCatalog))
	}
	if err := store.SeedDemoData(ctx); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if second := demoRowCounts(ctx, t, db); second != first {
		t.Fatalf("second seed changed rows: before %+v, after %+v", first, second)
	}
}

// A developer re-seeds a dev database on a later day. The history is anchored to
// the first run, so the second run must add nothing; before the batch keys were
// day-relative, it repeated the whole history.
func TestDemoSeedIsIdempotentOnALaterDay(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := seedDemoCatalog(ctx, db, demoTestToday); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	first := demoRowCounts(ctx, t, db)
	if err := seedDemoCatalog(ctx, db, demoTestToday.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("seed on a later day: %v", err)
	}
	if second := demoRowCounts(ctx, t, db); second != first {
		t.Fatalf("seed on a later day added rows: before %+v, after %+v", first, second)
	}
}

type demoCounts struct {
	items, pars, batches, movements, reasons int
}

func demoRowCounts(ctx context.Context, t *testing.T, db *sql.DB) demoCounts {
	t.Helper()
	var counts demoCounts
	for _, q := range []struct {
		dst   *int
		query string
	}{
		{&counts.items, `SELECT count(*) FROM items`},
		{&counts.pars, `SELECT count(*) FROM item_location_settings`},
		{&counts.batches, `SELECT count(*) FROM inventory_movement_batches`},
		{&counts.movements, `SELECT count(*) FROM stock_movements`},
		{&counts.reasons, `SELECT count(*) FROM reasons`},
	} {
		if err := db.QueryRowContext(ctx, q.query).Scan(q.dst); err != nil {
			t.Fatalf("%s: %v", q.query, err)
		}
	}
	return counts
}
