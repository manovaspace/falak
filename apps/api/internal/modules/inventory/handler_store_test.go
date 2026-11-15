package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// fakeInventoryStore implements only GetItems. The embedded interface keeps the
// fake small: an unexpected call panics instead of silently succeeding.
type fakeInventoryStore struct {
	Store

	page ItemPage
	err  error
}

func (s fakeInventoryStore) GetItems(context.Context, pagination.Params, ItemFilters) (ItemPage, error) {
	return s.page, s.err
}

func TestGetItemsReturnsStoreRows(t *testing.T) {
	handler := NewHandler(fakeInventoryStore{page: ItemPage{
		Result: pagination.Result[models.Item]{
			Items:    []models.Item{{SKU: "TEST-1", NameFA: "تست"}},
			Page:     1,
			PageSize: 50,
			Total:    1,
		},
		StatusCounts: ItemStatusCounts{All: 1, Low: 0, Out: 0},
	}})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/items", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var result ItemPage
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Total != 1 || len(result.Items) != 1 || result.Items[0].SKU != "TEST-1" || result.StatusCounts.All != 1 {
		t.Fatalf("result = %+v, want the store row", result)
	}
}

func TestGetItemsRejectsInvalidSortBeforeTheStore(t *testing.T) {
	// A store that fails proves the handler never reaches it.
	handler := NewHandler(fakeInventoryStore{err: errors.New("store must not be called")})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/items?sort=stockHigh", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
}

func TestGetItemsStoreFailureIs500(t *testing.T) {
	handler := NewHandler(fakeInventoryStore{err: errors.New("connection reset")})
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/items", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.StatusCode)
	}
	var envelope middleware.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.StatusCode != http.StatusInternalServerError || envelope.Error != string(apierr.InternalError) || envelope.Message != "inventory operation failed" {
		t.Fatalf("envelope = %+v, want internal_error with inventory operation failed", envelope)
	}
}
