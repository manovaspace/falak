package inventory

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// orgScopedLookupApp mounts the by-id handlers with the caller's organization in
// the request context, as the authentication middleware does in production.
func orgScopedLookupApp(handler *Handler, org uuid.UUID) *fiber.App {
	app := newErrorEnvelopeApp()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(tenancy.WithOrg(c.Context(), org))
		return c.Next()
	})
	app.Get("/api/v1/items/:id", handler.GetItem)
	app.Get("/api/v1/locations/:id", handler.GetLocation)
	app.Get("/api/v1/categories/:id", handler.GetCategory)
	return app
}

// TestLookupsByIDAndIDsFiltersStayInTheOrganization keeps two organizations in
// one database and proves the lookups, the ids filter and the q filters never
// read across the caller's organization.
func TestLookupsByIDAndIDsFiltersStayInTheOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)
	orgA := uuid.MustParse("55555555-aaaa-4aaa-8aaa-555555555555")
	orgB := uuid.MustParse("66666666-bbbb-4bbb-8bbb-666666666666")
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)
	page := pagination.Params{Page: 1, PageSize: 100}

	dairy := saveCategory(t, ctxA, store, "lookup-dairy", "Dairy Lookups")
	grain := saveCategory(t, ctxA, store, "lookup-grain", "Grain Lookups")
	otherCategory := saveCategory(t, ctxB, store, "lookup-other", "Other Org Category")
	cold := saveLocation(t, ctxA, store, "LKP-A", "Cold Lookups")
	dry := saveLocation(t, ctxA, store, "LKP-B", "Dry Lookups")
	otherLocation := saveLocation(t, ctxB, store, "LKP-OTHER", "Other Store")
	apple := saveItem(t, ctxA, store, dairy.ID, "LKP-APPLE", "Apple Lookup", nil)
	pear := saveItem(t, ctxA, store, grain.ID, "LKP-PEAR", "Pear Lookup", nil)
	otherItem := saveItem(t, ctxB, store, otherCategory.ID, "LKP-OTHER", "Other Item", nil)

	t.Run("by id reads only the caller's rows", func(t *testing.T) {
		if item, err := store.GetItemByID(ctxA, apple.ID); err != nil || item.SKU != "LKP-APPLE" {
			t.Fatalf("own item = %+v, err %v", item, err)
		}
		if _, err := store.GetItemByID(ctxB, apple.ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("foreign item err = %v, want ErrNotFound", err)
		}
		if _, err := store.GetItemByID(ctxA, uuid.New()); !errors.Is(err, ErrNotFound) {
			t.Fatalf("unknown item err = %v, want ErrNotFound", err)
		}
		if location, err := store.GetLocationByID(ctxA, cold.ID); err != nil || location.Code != "LKP-A" {
			t.Fatalf("own location = %+v, err %v", location, err)
		}
		if _, err := store.GetLocationByID(ctxB, cold.ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("foreign location err = %v, want ErrNotFound", err)
		}
		if _, err := store.GetLocationByID(ctxA, uuid.New()); !errors.Is(err, ErrNotFound) {
			t.Fatalf("unknown location err = %v, want ErrNotFound", err)
		}
		if category, err := store.GetCategoryByID(ctxA, dairy.ID); err != nil || category.Slug != "lookup-dairy" {
			t.Fatalf("own category = %+v, err %v", category, err)
		}
		if _, err := store.GetCategoryByID(ctxB, dairy.ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("foreign category err = %v, want ErrNotFound", err)
		}
		if _, err := store.GetCategoryByID(ctxA, uuid.New()); !errors.Is(err, ErrNotFound) {
			t.Fatalf("unknown category err = %v, want ErrNotFound", err)
		}
	})

	t.Run("by id handlers answer 404 with their own codes across organizations", func(t *testing.T) {
		handler := NewHandler(store)
		appB := orgScopedLookupApp(handler, orgB)
		for target, code := range map[string]string{
			"/api/v1/items/" + apple.ID.String():      "item_not_found",
			"/api/v1/locations/" + cold.ID.String():   "location_not_found",
			"/api/v1/categories/" + dairy.ID.String(): "category_not_found",
		} {
			status, envelope, _ := lookupGet(t, appB, target)
			if status != http.StatusNotFound || envelope.Error != code {
				t.Fatalf("%s as org B: status %d error %q, want 404 %s", target, status, envelope.Error, code)
			}
		}
		appA := orgScopedLookupApp(handler, orgA)
		if status, _, _ := lookupGet(t, appA, "/api/v1/items/"+apple.ID.String()); status != http.StatusOK {
			t.Fatalf("own item as org A: status %d, want 200", status)
		}
		if status, _, _ := lookupGet(t, appB, "/api/v1/items/"+otherItem.ID.String()); status != http.StatusOK {
			t.Fatalf("own item as org B: status %d, want 200", status)
		}
	})

	t.Run("ids filter combines with q and drops foreign ids", func(t *testing.T) {
		result, err := store.GetItems(ctxA, page, ItemFilters{IDs: []uuid.UUID{apple.ID, pear.ID}, Q: "apple"})
		if err != nil || result.Total != 1 || result.Items[0].ID != apple.ID {
			t.Fatalf("ids+q items = %+v, err %v; want only apple", result, err)
		}
		none, err := store.GetItems(ctxA, page, ItemFilters{IDs: []uuid.UUID{pear.ID}, Q: "apple"})
		if err != nil || none.Total != 0 {
			t.Fatalf("ids without a q match = %+v, err %v; want none", none, err)
		}
		foreign, err := store.GetItems(ctxA, page, ItemFilters{IDs: []uuid.UUID{apple.ID, otherItem.ID}})
		if err != nil || foreign.Total != 1 {
			t.Fatalf("ids with a foreign id = %+v, err %v; want 1", foreign, err)
		}
		if items, err := store.GetItems(ctxA, page, ItemFilters{IDs: []uuid.UUID{}}); err != nil || items.Total != 0 {
			t.Fatalf("empty ids list = %+v, err %v; want none", items, err)
		}
	})

	t.Run("locations ids and q", func(t *testing.T) {
		result, err := store.GetLocations(ctxA, page, LocationFilters{IDs: []uuid.UUID{cold.ID, dry.ID}, Q: "cold"})
		if err != nil || result.Total != 1 || result.Items[0].ID != cold.ID {
			t.Fatalf("location ids+q = %+v, err %v; want only cold", result, err)
		}
		foreign, err := store.GetLocations(ctxA, page, LocationFilters{IDs: []uuid.UUID{otherLocation.ID}})
		if err != nil || foreign.Total != 0 {
			t.Fatalf("foreign location id = %+v, err %v; want none", foreign, err)
		}
	})

	t.Run("categories ids and q match name and slug", func(t *testing.T) {
		byName, err := store.GetCategories(ctxA, page, CategoryFilters{Q: "DAIRY"})
		if err != nil || byName.Total != 1 || byName.Items[0].ID != dairy.ID {
			t.Fatalf("category q by name = %+v, err %v; want dairy", byName, err)
		}
		bySlug, err := store.GetCategories(ctxA, page, CategoryFilters{Q: "lookup-grain"})
		if err != nil || bySlug.Total != 1 || bySlug.Items[0].ID != grain.ID {
			t.Fatalf("category q by slug = %+v, err %v; want grain", bySlug, err)
		}
		combined, err := store.GetCategories(ctxA, page, CategoryFilters{IDs: []uuid.UUID{dairy.ID, grain.ID}, Q: "grain"})
		if err != nil || combined.Total != 1 || combined.Items[0].ID != grain.ID {
			t.Fatalf("category ids+q = %+v, err %v; want grain", combined, err)
		}
		foreign, err := store.GetCategories(ctxA, page, CategoryFilters{IDs: []uuid.UUID{otherCategory.ID}})
		if err != nil || foreign.Total != 0 {
			t.Fatalf("foreign category id = %+v, err %v; want none", foreign, err)
		}
	})

	t.Run("operator q matches the resolved name", func(t *testing.T) {
		for _, row := range []struct{ id, name string }{{"lookup-ali", "Lookup Ali"}, {"lookup-sara", "Lookup Sara"}} {
			if _, err := store.db.ExecContext(ctxA, `
				INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,operator_id,operator_name,org_id)
				VALUES ($1,$2,$3,'INBOUND',5,$4,$5,$6)`,
				uuid.New(), apple.ID, cold.ID, row.id, row.name, orgA); err != nil {
				t.Fatalf("insert movement for %s: %v", row.id, err)
			}
		}
		all, err := store.GetMovementOperators(ctxA, page, "", "")
		if err != nil || all.Total != 2 {
			t.Fatalf("operators without q = %+v, err %v; want 2", all, err)
		}
		ali, err := store.GetMovementOperators(ctxA, page, "", "ALI")
		if err != nil || ali.Total != 1 || ali.Items[0].OperatorID != "lookup-ali" {
			t.Fatalf("operators q=ALI = %+v, err %v; want lookup-ali", ali, err)
		}
		both, err := store.GetMovementOperators(ctxA, page, "", "lookup")
		if err != nil || both.Total != 2 {
			t.Fatalf("operators q=lookup = %+v, err %v; want 2", both, err)
		}
		none, err := store.GetMovementOperators(ctxA, page, "", "nobody")
		if err != nil || none.Total != 0 || len(none.Items) != 0 {
			t.Fatalf("operators q=nobody = %+v, err %v; want none", none, err)
		}
	})
}
