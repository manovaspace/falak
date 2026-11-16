package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// TestStockFilterRefusalsBeforeTheStore covers the in_stock flag and the stock
// sorts without a balance grant. The store fails if it is reached, so a 403
// proves the handler refused before any read.
func TestStockFilterRefusalsBeforeTheStore(t *testing.T) {
	handler := NewHandler(fakeInventoryStore{err: errors.New("store must not be called")})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	for _, target := range []string{"/items?in_stock=true", "/items?sort=stock_desc", "/items?sort=stock_asc&in_stock=true"} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		var envelope middleware.ErrorResponse
		if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden || envelope.Error != string(apierr.PermissionRequired) {
			t.Fatalf("%s = %d %s, want 403 permission_required", target, response.StatusCode, envelope.Error)
		}
	}
}

// TestLocationItemSortRefusalBeforeTheStore covers the item-count sorts on
// GET /locations without a balance grant. The store fails if it is reached.
func TestLocationItemSortRefusalBeforeTheStore(t *testing.T) {
	handler := NewHandler(fakeInventoryStore{err: errors.New("store must not be called")})
	app := newErrorEnvelopeApp()
	app.Get("/locations", handler.GetLocations)

	for _, target := range []string{"/locations?sort=items_desc", "/locations?sort=items_asc"} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		var envelope middleware.ErrorResponse
		if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusForbidden || envelope.Error != string(apierr.PermissionRequired) {
			t.Fatalf("%s = %d %s, want 403 permission_required", target, response.StatusCode, envelope.Error)
		}
	}
}

func TestInStockParameterValidation(t *testing.T) {
	handler := NewHandler(fakeInventoryStore{err: errors.New("store must not be called")})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	for _, target := range []string{"/items?in_stock=yes", "/items?in_stock=1"} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", target, response.StatusCode)
		}
	}
}

func TestIsStockSort(t *testing.T) {
	for sort, want := range map[string]bool{"stock_desc": true, "stock_asc": true, "name_asc": false, "": false} {
		if got := isStockSort(sort); got != want {
			t.Fatalf("isStockSort(%q) = %v, want %v", sort, got, want)
		}
	}
}

// recordingStockStore serves the by-id handlers from fixed rows and records
// the list queries they run, so a test can check the one-row lookup.
type recordingStockStore struct {
	Store

	items     []models.Item
	locations []models.Location

	itemParams      []pagination.Params
	itemFilters     []ItemFilters
	locationParams  []pagination.Params
	locationFilters []LocationFilters
}

func (s *recordingStockStore) GetItems(_ context.Context, params pagination.Params, filter ItemFilters) (ItemPage, error) {
	s.itemParams = append(s.itemParams, params)
	s.itemFilters = append(s.itemFilters, filter)
	return ItemPage{Result: pagination.Result[models.Item]{Items: s.items, Page: 1, PageSize: 1, Total: len(s.items)}}, nil
}

func (s *recordingStockStore) GetLocations(_ context.Context, params pagination.Params, filter LocationFilters) (pagination.Result[models.Location], error) {
	s.locationParams = append(s.locationParams, params)
	s.locationFilters = append(s.locationFilters, filter)
	return pagination.Result[models.Location]{Items: s.locations, Page: 1, PageSize: 1, Total: len(s.locations)}, nil
}

// TestGetItemByIDRunsOneRowListQuery checks that GET /items/:id reads through
// the list query filtered to the id, with a page of one.
func TestGetItemByIDRunsOneRowListQuery(t *testing.T) {
	id := uuid.New()
	store := &recordingStockStore{items: []models.Item{{ID: id, SKU: "TEST-1", NameFA: "تست"}}}
	app := newErrorEnvelopeApp()
	app.Get("/items/:id", NewHandler(store).GetItem)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/items/"+id.String(), nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var item models.Item
	if err := json.NewDecoder(response.Body).Decode(&item); err != nil {
		t.Fatal(err)
	}
	if item.ID != id || item.SKU != "TEST-1" {
		t.Fatalf("item = %+v, want the store row", item)
	}
	if len(store.itemFilters) != 1 || len(store.itemFilters[0].IDs) != 1 || store.itemFilters[0].IDs[0] != id {
		t.Fatalf("item filters = %+v, want one query with IDs=[%s]", store.itemFilters, id)
	}
	if store.itemParams[0].Page != 1 || store.itemParams[0].PageSize != 1 {
		t.Fatalf("item params = %+v, want page 1 size 1", store.itemParams[0])
	}
}

func TestGetItemByIDNotFound(t *testing.T) {
	store := &recordingStockStore{}
	app := newErrorEnvelopeApp()
	app.Get("/items/:id", NewHandler(store).GetItem)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/items/"+uuid.New().String(), nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var envelope middleware.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusNotFound || envelope.Error != string(apierr.ItemNotFound) {
		t.Fatalf("status = %d %s, want 404 item_not_found", response.StatusCode, envelope.Error)
	}
}

// TestGetLocationByIDRunsOneRowListQuery checks that GET /locations/:id reads
// through the list query filtered to the id, with a page of one.
func TestGetLocationByIDRunsOneRowListQuery(t *testing.T) {
	id := uuid.New()
	store := &recordingStockStore{locations: []models.Location{{ID: id, Code: "LOC-1"}}}
	app := newErrorEnvelopeApp()
	app.Get("/locations/:id", NewHandler(store).GetLocation)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/locations/"+id.String(), nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var location models.Location
	if err := json.NewDecoder(response.Body).Decode(&location); err != nil {
		t.Fatal(err)
	}
	if location.ID != id || location.Code != "LOC-1" {
		t.Fatalf("location = %+v, want the store row", location)
	}
	if len(store.locationFilters) != 1 || len(store.locationFilters[0].IDs) != 1 || store.locationFilters[0].IDs[0] != id {
		t.Fatalf("location filters = %+v, want one query with IDs=[%s]", store.locationFilters, id)
	}
	if store.locationParams[0].Page != 1 || store.locationParams[0].PageSize != 1 {
		t.Fatalf("location params = %+v, want page 1 size 1", store.locationParams[0])
	}
}

func TestGetLocationByIDNotFound(t *testing.T) {
	store := &recordingStockStore{}
	app := newErrorEnvelopeApp()
	app.Get("/locations/:id", NewHandler(store).GetLocation)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/locations/"+uuid.New().String(), nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var envelope middleware.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusNotFound || envelope.Error != string(apierr.LocationNotFound) {
		t.Fatalf("status = %d %s, want 404 location_not_found", response.StatusCode, envelope.Error)
	}
}

// TestStockLocationParameterRefusalsBeforeTheStore covers stock_location_id
// validation: a malformed uuid and a stock location that differs from
// location_id both answer 400 before the store is reached.
func TestStockLocationParameterRefusalsBeforeTheStore(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	handler := NewHandler(fakeInventoryStore{err: errors.New("store must not be called")})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	for _, target := range []string{
		"/items?stock_location_id=not-a-uuid",
		"/items?location_id=" + first.String() + "&stock_location_id=" + second.String(),
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		var envelope middleware.ErrorResponse
		if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s = %d %s, want 400", target, response.StatusCode, envelope.Error)
		}
	}
}
