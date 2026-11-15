package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// lookupStore records the filters the handlers pass down. Methods the lookup
// tests do not exercise come from the embedded interface, so an unexpected call
// panics instead of passing silently.
type lookupStore struct {
	Store

	item     *models.Item
	location *models.Location
	category *models.Category
	err      error

	gotItems      ItemFilters
	gotLocations  LocationFilters
	gotCategories CategoryFilters
	gotOperatorQ  string
	calls         int
}

func (s *lookupStore) GetItemByID(context.Context, uuid.UUID) (*models.Item, error) {
	s.calls++
	return s.item, s.err
}

func (s *lookupStore) GetLocationByID(context.Context, uuid.UUID) (*models.Location, error) {
	s.calls++
	return s.location, s.err
}

func (s *lookupStore) GetCategoryByID(context.Context, uuid.UUID) (*models.Category, error) {
	s.calls++
	return s.category, s.err
}

// GetItems serves the by-id item through the list query: the configured item
// is the one row, and a nil item is an empty page.
func (s *lookupStore) GetItems(_ context.Context, page pagination.Params, filter ItemFilters) (ItemPage, error) {
	s.calls++
	s.gotItems = filter
	items := []models.Item{}
	if s.item != nil {
		items = append(items, *s.item)
	}
	return ItemPage{Result: pagination.Result[models.Item]{Items: items, Page: page.Page, PageSize: page.PageSize}}, s.err
}

// GetLocations serves the by-id location through the list query, like GetItems.
func (s *lookupStore) GetLocations(_ context.Context, page pagination.Params, filter LocationFilters) (pagination.Result[models.Location], error) {
	s.calls++
	s.gotLocations = filter
	items := []models.Location{}
	if s.location != nil {
		items = append(items, *s.location)
	}
	return pagination.Result[models.Location]{Items: items, Page: page.Page, PageSize: page.PageSize}, s.err
}

func (s *lookupStore) GetCategories(_ context.Context, page pagination.Params, filter CategoryFilters) (pagination.Result[models.Category], error) {
	s.calls++
	s.gotCategories = filter
	return pagination.Result[models.Category]{Items: []models.Category{}, Page: page.Page, PageSize: page.PageSize}, s.err
}

func (s *lookupStore) GetMovementOperators(_ context.Context, page pagination.Params, _ string, q string) (pagination.Result[MovementOperator], error) {
	s.calls++
	s.gotOperatorQ = q
	return pagination.Result[MovementOperator]{Items: []MovementOperator{}, Page: page.Page, PageSize: page.PageSize}, s.err
}

// lookupApp mounts the real route handlers under the production error handler.
func lookupApp(store *lookupStore) *fiber.App {
	app := newErrorEnvelopeApp()
	handler := NewHandler(store)
	app.Get("/api/v1/items/:id", handler.GetItem)
	app.Get("/api/v1/items", handler.GetItems)
	app.Get("/api/v1/locations/:id", handler.GetLocation)
	app.Get("/api/v1/locations", handler.GetLocations)
	app.Get("/api/v1/categories/:id", handler.GetCategory)
	app.Get("/api/v1/categories", handler.GetCategories)
	app.Get("/api/v1/movements/operators", handler.GetMovementOperators)
	return app
}

func lookupGet(t *testing.T, app *fiber.App, target string) (int, middleware.ErrorResponse, []byte) {
	t.Helper()
	response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("%s: request: %v", target, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("%s: read body: %v", target, err)
	}
	var envelope middleware.ErrorResponse
	_ = json.Unmarshal(body, &envelope)
	return response.StatusCode, envelope, body
}

func TestGetItemByIDRendersTheRow(t *testing.T) {
	store := &lookupStore{item: &models.Item{SKU: "LKP-1", NameFA: "سیب"}}
	status, _, body := lookupGet(t, lookupApp(store), "/api/v1/items/"+uuid.NewString())
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	var item models.Item
	if err := json.Unmarshal(body, &item); err != nil {
		t.Fatal(err)
	}
	if item.SKU != "LKP-1" || item.NameFA != "سیب" {
		t.Fatalf("item = %+v, want the store row", item)
	}
}

func TestGetByIDUnknownOrForeignIsNotFoundWithItsOwnCode(t *testing.T) {
	// Item and location lookups are list queries, so an unknown id is an empty
	// page that the handler turns into its own code. Category still reads by id
	// and reports the store's not-found error.
	cases := []struct {
		name   string
		target string
		code   apierr.Code
		err    error
	}{
		{"item", "/api/v1/items/", apierr.ItemNotFound, nil},
		{"location", "/api/v1/locations/", apierr.LocationNotFound, nil},
		{"category", "/api/v1/categories/", apierr.CategoryNotFound, ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &lookupStore{err: tc.err}
			status, envelope, _ := lookupGet(t, lookupApp(store), tc.target+uuid.NewString())
			if status != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", status)
			}
			if envelope.Error != string(tc.code) {
				t.Fatalf("error = %q, want %q", envelope.Error, tc.code)
			}
		})
	}
}

func TestGetByIDRejectsMalformedIDBeforeTheStore(t *testing.T) {
	for _, target := range []string{"/api/v1/items/not-a-uuid", "/api/v1/locations/123", "/api/v1/categories/x"} {
		store := &lookupStore{err: errors.New("store must not be called")}
		status, envelope, _ := lookupGet(t, lookupApp(store), target)
		if status != http.StatusBadRequest || envelope.Error != string(apierr.InvalidID) {
			t.Fatalf("%s: status %d error %q, want 400 invalid_id", target, status, envelope.Error)
		}
		if store.calls != 0 {
			t.Fatalf("%s: store was called %d times", target, store.calls)
		}
	}
}

func TestGetByIDStoreFailureIsNotMistakenForNotFound(t *testing.T) {
	store := &lookupStore{err: errors.New("connection reset")}
	status, envelope, _ := lookupGet(t, lookupApp(store), "/api/v1/items/"+uuid.NewString())
	if status != http.StatusInternalServerError || envelope.Error != string(apierr.InternalError) {
		t.Fatalf("status %d error %q, want 500 internal_error", status, envelope.Error)
	}
}

func uuidList(ids ...uuid.UUID) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.String())
	}
	return strings.Join(parts, ",")
}

func TestIDsFilterIsParsedTrimmedAndDeduplicated(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	raw := fmt.Sprintf(" %s , %s,%s ", a, b, a)
	query := "ids=" + strings.ReplaceAll(raw, " ", "%20")

	store := &lookupStore{}
	app := lookupApp(store)
	if status, _, _ := lookupGet(t, app, "/api/v1/items?"+query); status != http.StatusOK {
		t.Fatalf("items status = %d, want 200", status)
	}
	if got := store.gotItems.IDs; len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("items IDs = %v, want [%s %s]", got, a, b)
	}
	if status, _, _ := lookupGet(t, app, "/api/v1/locations?"+query); status != http.StatusOK {
		t.Fatalf("locations status = %d, want 200", status)
	}
	if got := store.gotLocations.IDs; len(got) != 2 {
		t.Fatalf("locations IDs = %v, want two ids", got)
	}
	if status, _, _ := lookupGet(t, app, "/api/v1/categories?"+query); status != http.StatusOK {
		t.Fatalf("categories status = %d, want 200", status)
	}
	if got := store.gotCategories.IDs; len(got) != 2 {
		t.Fatalf("categories IDs = %v, want two ids", got)
	}
}

func TestIDsFilterAbsentOrBlankIsIgnored(t *testing.T) {
	store := &lookupStore{}
	app := lookupApp(store)
	for _, target := range []string{"/api/v1/items", "/api/v1/items?ids=", "/api/v1/items?ids=%20%20"} {
		if status, _, _ := lookupGet(t, app, target); status != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200", target, status)
		}
		if store.gotItems.IDs != nil {
			t.Fatalf("%s: IDs = %v, want nil (no restriction)", target, store.gotItems.IDs)
		}
	}
}

func TestIDsFilterRejectsMalformedAndOversizedLists(t *testing.T) {
	distinct := make([]uuid.UUID, 101)
	for i := range distinct {
		distinct[i] = uuid.New()
	}
	hundred := uuidList(distinct[:100]...)
	cases := map[string]string{
		"malformed uuid":   "/api/v1/items?ids=" + uuid.NewString() + ",nope",
		"empty element":    "/api/v1/locations?ids=" + uuid.NewString() + ",",
		"101 distinct ids": "/api/v1/categories?ids=" + uuidList(distinct...),
	}
	for name, target := range cases {
		store := &lookupStore{err: errors.New("store must not be called")}
		status, envelope, _ := lookupGet(t, lookupApp(store), target)
		if status != http.StatusBadRequest || envelope.Error != string(apierr.InvalidFilter) {
			t.Fatalf("%s: status %d error %q, want 400 invalid_filter", name, status, envelope.Error)
		}
		if store.calls != 0 {
			t.Fatalf("%s: store was called", name)
		}
	}

	// Exactly 100 distinct ids is the limit and passes.
	store := &lookupStore{}
	if status, _, _ := lookupGet(t, lookupApp(store), "/api/v1/items?ids="+hundred); status != http.StatusOK {
		t.Fatalf("100 ids: status = %d, want 200", status)
	}
	if len(store.gotItems.IDs) != 100 {
		t.Fatalf("100 ids: got %d", len(store.gotItems.IDs))
	}

	// The cap counts distinct ids: 101 entries that repeat one id pass.
	repeated := strings.Repeat(distinct[0].String()+",", 100) + distinct[0].String()
	if status, _, _ := lookupGet(t, lookupApp(store), "/api/v1/items?ids="+repeated); status != http.StatusOK {
		t.Fatalf("repeated id: status = %d, want 200", status)
	}
	if len(store.gotItems.IDs) != 1 {
		t.Fatalf("repeated id: got %d ids, want 1", len(store.gotItems.IDs))
	}
}

func TestCategoryQueryReachesTheStore(t *testing.T) {
	store := &lookupStore{}
	if status, _, _ := lookupGet(t, lookupApp(store), "/api/v1/categories?q=%20Dairy%20"); status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if store.gotCategories.Q != "Dairy" {
		t.Fatalf("category Q = %q, want the trimmed term Dairy", store.gotCategories.Q)
	}
}

func TestCategoryQueryIsBoundedLikeOtherSearches(t *testing.T) {
	store := &lookupStore{err: errors.New("store must not be called")}
	long := strings.Repeat("a", 201)
	status, envelope, _ := lookupGet(t, lookupApp(store), "/api/v1/categories?q="+long)
	if status != http.StatusBadRequest || envelope.Error != string(apierr.InvalidQuery) {
		t.Fatalf("status %d error %q, want 400 invalid_query", status, envelope.Error)
	}
}

func TestOperatorQueryReachesTheStore(t *testing.T) {
	store := &lookupStore{}
	if status, _, _ := lookupGet(t, lookupApp(store), "/api/v1/movements/operators?q=Ali"); status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if store.gotOperatorQ != "Ali" {
		t.Fatalf("operator q = %q, want Ali", store.gotOperatorQ)
	}
}
