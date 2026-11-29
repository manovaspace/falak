package inventory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestOrganizationIsolation keeps two organizations in one database and proves
// every inventory read and by-id write stays inside the caller's organization.
func TestOrganizationIsolation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)
	// Use two organizations other than the migration's default organization so
	// seed rows cannot make either side look non-empty.
	orgA := uuid.MustParse("11111111-aaaa-4aaa-8aaa-111111111111")
	orgB := uuid.MustParse("22222222-bbbb-4bbb-8bbb-222222222222")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	slugA, slugB := "iso-logo-a", "iso-logo-b"
	categoryA := saveCategory(t, ctxA, store, "iso-cat-a", "Category A")
	categoryB := saveCategory(t, ctxB, store, "iso-cat-b", "Category B")
	locationA := saveLocation(t, ctxA, store, "ISO-A", "Location A")
	locationB := saveLocation(t, ctxB, store, "ISO-B", "Location B")
	itemA := saveItem(t, ctxA, store, categoryA.ID, "ISO-ITEM-A", "Item A", &slugA)
	itemB := saveItem(t, ctxB, store, categoryB.ID, "ISO-ITEM-B", "Item B", &slugB)

	reasonA, err := store.SaveReason(ctxA, uuid.Nil, models.ReasonInput{Slug: stringPointer("iso-waste-a"), NameFa: "Waste A", Type: "waste"})
	if err != nil {
		t.Fatalf("save reason A: %v", err)
	}
	reasonB, err := store.SaveReason(ctxB, uuid.Nil, models.ReasonInput{Slug: stringPointer("iso-waste-b"), NameFa: "Waste B", Type: "waste"})
	if err != nil {
		t.Fatalf("save reason B: %v", err)
	}

	receive(t, ctxA, store, itemA.ID, locationA.ID, "subject-a")
	receive(t, ctxB, store, itemB.ID, locationB.ID, "subject-b")

	page := pagination.Params{Page: 1, PageSize: 100}

	t.Run("collections stay in the caller's organization", func(t *testing.T) {
		categoriesA, err := store.GetCategories(ctxA, page, CategoryFilters{})
		if err != nil || categoriesA.Total != 1 || categoriesA.Items[0].Slug != "iso-cat-a" {
			t.Fatalf("organization A categories = %+v, err %v", categoriesA, err)
		}
		categoriesB, err := store.GetCategories(ctxB, page, CategoryFilters{})
		if err != nil || categoriesB.Total != 1 || categoriesB.Items[0].Slug != "iso-cat-b" {
			t.Fatalf("organization B categories = %+v, err %v", categoriesB, err)
		}

		locationsA, err := store.GetLocations(ctxA, page, LocationFilters{})
		if err != nil || locationsA.Total != 1 || locationsA.Items[0].Code != "ISO-A" {
			t.Fatalf("organization A locations = %+v, err %v", locationsA, err)
		}
		locationsB, err := store.GetLocations(ctxB, page, LocationFilters{})
		if err != nil || locationsB.Total != 1 || locationsB.Items[0].Code != "ISO-B" {
			t.Fatalf("organization B locations = %+v, err %v", locationsB, err)
		}

		itemsA, err := store.GetItems(ctxA, page, ItemFilters{})
		if err != nil || itemsA.Total != 1 || itemsA.Items[0].ID != itemA.ID {
			t.Fatalf("organization A items = %+v, err %v", itemsA, err)
		}
		itemsB, err := store.GetItems(ctxB, page, ItemFilters{})
		if err != nil || itemsB.Total != 1 || itemsB.Items[0].ID != itemB.ID {
			t.Fatalf("organization B items = %+v, err %v", itemsB, err)
		}

		reasonsA, err := store.GetReasons(ctxA, page, ReasonFilters{})
		if err != nil || reasonsA.Total != 1 || reasonsA.Items[0].ID != reasonA.ID {
			t.Fatalf("organization A reasons = %+v, err %v", reasonsA, err)
		}
		reasonsB, err := store.GetReasons(ctxB, page, ReasonFilters{})
		if err != nil || reasonsB.Total != 1 || reasonsB.Items[0].ID != reasonB.ID {
			t.Fatalf("organization B reasons = %+v, err %v", reasonsB, err)
		}
	})

	t.Run("balances and movement history stay in the caller's organization", func(t *testing.T) {
		balancesA, err := store.GetInventoryBalances(ctxA, page, BalanceFilters{WithMovements: true})
		if err != nil || balancesA.Total != 1 || balancesA.Items[0].ItemID != itemA.ID || balancesA.Items[0].CurrentStock != 5 {
			t.Fatalf("organization A balances = %+v, err %v", balancesA, err)
		}
		balancesB, err := store.GetInventoryBalances(ctxB, page, BalanceFilters{WithMovements: true})
		if err != nil || balancesB.Total != 1 || balancesB.Items[0].ItemID != itemB.ID || balancesB.Items[0].CurrentStock != 7 {
			t.Fatalf("organization B balances = %+v, err %v", balancesB, err)
		}

		movementsA, err := store.GetMovements(ctxA, page, MovementFilters{})
		if err != nil || movementsA.Total != 1 || movementsA.Items[0].ItemID != itemA.ID || movementsA.Items[0].OperatorID != "subject-a" {
			t.Fatalf("organization A movements = %+v, err %v", movementsA, err)
		}
		movementsB, err := store.GetMovements(ctxB, page, MovementFilters{})
		if err != nil || movementsB.Total != 1 || movementsB.Items[0].ItemID != itemB.ID || movementsB.Items[0].OperatorID != "subject-b" {
			t.Fatalf("organization B movements = %+v, err %v", movementsB, err)
		}

		// The identity port is also scoped: organization A cannot search
		// organization B's subject through the movement ledger.
		noB, err := store.GetMovements(ctxA, page, MovementFilters{Q: "subject-b"})
		if err != nil || noB.Total != 0 {
			t.Fatalf("organization A movement search for organization B = %+v, err %v", noB, err)
		}

		summaryA, err := store.GetMovementSummary(ctxA, MovementSummaryFilters{From: testFrom, To: testTo, Interval: summaryIntervalDay, Timezone: "UTC"})
		if err != nil || len(summaryA.Buckets) != 1 || summaryA.Buckets[0].Intake != 1 {
			t.Fatalf("organization A movement summary = %+v, err %v", summaryA, err)
		}
		summaryB, err := store.GetMovementSummary(ctxB, MovementSummaryFilters{From: testFrom, To: testTo, Interval: summaryIntervalDay, Timezone: "UTC"})
		if err != nil || len(summaryB.Buckets) != 1 || summaryB.Buckets[0].Intake != 1 {
			t.Fatalf("organization B movement summary = %+v, err %v", summaryB, err)
		}

		dashboardA, err := store.GetDashboardSummary(ctxA, 10, DashboardScope{IncludeSeverity: true})
		if err != nil || dashboardA.ActiveItems != 1 || dashboardA.ActiveLocations != 1 || dashboardA.MovementTotal != 1 {
			t.Fatalf("organization A dashboard = %+v, err %v", dashboardA, err)
		}
	})

	t.Run("by-id access across organizations is not found", func(t *testing.T) {
		if err := store.SetItemActive(ctxA, itemB.ID, false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SetItemActive across organizations = %v, want ErrNotFound", err)
		}
		if err := store.SetLocationActive(ctxA, locationB.ID, false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SetLocationActive across organizations = %v, want ErrNotFound", err)
		}
		if err := store.SetCategoryActive(ctxA, categoryB.ID, false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SetCategoryActive across organizations = %v, want ErrNotFound", err)
		}
		if err := store.SetReasonActive(ctxA, reasonB.ID, false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SetReasonActive across organizations = %v, want ErrNotFound", err)
		}
		if _, err := store.SaveItem(ctxA, itemB.ID, models.ItemInput{CategoryID: categoryA.ID, SKU: "OVERWRITE", NameFA: "Overwrite", Unit: "kg", StorageRequirement: "ambient"}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SaveItem across organizations = %v, want ErrNotFound", err)
		}
		if _, err := store.SaveLocationSettings(ctxA, itemB.ID, locationB.ID, models.ItemLocationSettingsInput{}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SaveLocationSettings across organizations = %v, want ErrNotFound", err)
		}
		settings, err := store.GetLocationSettings(ctxA, page, LocationSettingsFilters{ItemID: &itemB.ID, LocationID: &locationB.ID})
		if err != nil || settings.Total != 0 {
			t.Fatalf("organization A location settings = %+v, err %v", settings, err)
		}
		if _, ok, err := store.ItemLogoOrg(ctxA, slugB); err != nil || ok {
			t.Fatalf("organization A logo owner for organization B slug = %v, %v", ok, err)
		}
		if owner, ok, err := store.ItemLogoOrg(ctxA, slugA); err != nil || !ok || owner != orgA {
			t.Fatalf("organization A logo owner = %v, %v, %v", owner, ok, err)
		}
	})

	t.Run("a cross-organization item cannot be used in a movement", func(t *testing.T) {
		request := models.MovementBatchRequest{
			RequestID: uuid.New(),
			Action:    models.InventoryActionReceive,
			Entries:   []models.MovementBatchEntry{{ItemID: itemB.ID, LocationID: &locationB.ID, Quantity: 1}},
		}
		if _, err := NewMovementBatchApplication(store).Create(ctxA, request, "subject-a", false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("cross-organization receive = %v, want ErrNotFound", err)
		}
	})
}

func saveCategory(t *testing.T, ctx context.Context, store *PostgresStore, slug, name string) models.Category {
	t.Helper()
	category, err := store.SaveCategory(ctx, uuid.Nil, models.CategoryInput{Slug: slug, NameFA: name})
	if err != nil {
		t.Fatalf("save category %s: %v", slug, err)
	}
	return category
}

func saveLocation(t *testing.T, ctx context.Context, store *PostgresStore, code, name string) models.Location {
	t.Helper()
	siteID := ensureDefaultSite(t, ctx, store.db)
	location, err := store.SaveLocation(ctx, uuid.Nil, models.LocationInput{SiteID: siteID, Code: code, NameFA: name, Type: "STORE"})
	if err != nil {
		t.Fatalf("save location %s: %v", code, err)
	}
	return location
}

func saveItem(t *testing.T, ctx context.Context, store *PostgresStore, categoryID uuid.UUID, sku, name string, logo *string) models.Item {
	t.Helper()
	item, err := store.SaveItem(ctx, uuid.Nil, models.ItemInput{
		CategoryID: categoryID, SKU: sku, NameFA: name, Unit: "kg",
		StorageRequirement: "ambient", ImageSlug: logo,
	})
	if err != nil {
		t.Fatalf("save item %s: %v", sku, err)
	}
	return item
}

func receive(t *testing.T, ctx context.Context, store *PostgresStore, itemID, locationID uuid.UUID, subject string) {
	t.Helper()
	request := models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    models.InventoryActionReceive,
		Entries:   []models.MovementBatchEntry{{ItemID: itemID, LocationID: &locationID, Quantity: 5}},
	}
	if subject == "subject-b" {
		request.Entries[0].Quantity = 7
	}
	if _, err := NewMovementBatchApplication(store).Create(ctx, request, subject, false); err != nil {
		t.Fatalf("receive as %s: %v", subject, err)
	}
}

func stringPointer(value string) *string { return &value }

var (
	testFrom = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	testTo   = time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
)
