package inventory

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// TestItemListParameterValidation pins the accepted sort and status values.
func TestItemListParameterValidation(t *testing.T) {
	app := newErrorEnvelopeApp()
	app.Get("/items", func(c fiber.Ctx) error {
		if _, err := queryItemSort(c); err != nil {
			return err
		}
		if _, err := queryItemStatus(c); err != nil {
			return err
		}
		return c.SendStatus(http.StatusNoContent)
	})
	for _, target := range []string{
		"/items",
		"/items?sort=name_asc&status=all",
		"/items?sort=name_desc&status=low",
		"/items?sort=stock_desc&status=out",
		"/items?sort=stock_asc",
		"/items?status=all",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
		if err != nil {
			t.Fatalf("%s: request: %v", target, err)
		}
		if response.StatusCode != http.StatusNoContent {
			t.Errorf("%s: status = %d, want %d", target, response.StatusCode, http.StatusNoContent)
		}
	}
	for _, target := range []string{
		"/items?sort=stockHigh",
		"/items?sort=amount_desc",
		"/items?status=critical",
		"/items?status=LOW",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
		if err != nil {
			t.Fatalf("%s: request: %v", target, err)
		}
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", target, response.StatusCode, http.StatusBadRequest)
		}
	}
}

// TestLocationListParameterValidation pins the accepted location sorts.
func TestLocationListParameterValidation(t *testing.T) {
	app := newErrorEnvelopeApp()
	app.Get("/locations", func(c fiber.Ctx) error {
		if _, err := queryLocationSort(c); err != nil {
			return err
		}
		return c.SendStatus(http.StatusNoContent)
	})
	for _, target := range []string{
		"/locations",
		"/locations?sort=name_asc",
		"/locations?sort=name_desc",
		"/locations?sort=items_desc",
		"/locations?sort=items_asc",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
		if err != nil {
			t.Fatalf("%s: request: %v", target, err)
		}
		if response.StatusCode != http.StatusNoContent {
			t.Errorf("%s: status = %d, want %d", target, response.StatusCode, http.StatusNoContent)
		}
	}
	for _, target := range []string{
		"/locations?sort=stock_desc",
		"/locations?sort=nameAsc",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
		if err != nil {
			t.Fatalf("%s: request: %v", target, err)
		}
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", target, response.StatusCode, http.StatusBadRequest)
		}
	}
}

// TestItemPageWireShape pins the flattened page plus the new status_counts
// object, which the generated TypeScript client reads directly.
func TestItemPageWireShape(t *testing.T) {
	page := ItemPage{
		Result:       pagination.Result[models.Item]{Items: []models.Item{}, Page: 1, PageSize: 50, Total: 3},
		StatusCounts: ItemStatusCounts{All: 3, Low: 1, Out: 1},
	}
	raw, err := json.Marshal(page)
	if err != nil {
		t.Fatalf("marshal item page: %v", err)
	}
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode item page: %v", err)
	}
	for _, key := range []string{"items", "page", "page_size", "total", "status_counts"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("item page JSON %s is missing %q", raw, key)
		}
	}
	if string(decoded["status_counts"]) != `{"all":3,"low":1,"out":1}` {
		t.Fatalf("status_counts = %s", decoded["status_counts"])
	}
}

// TestListHandlersRejectUnknownParameters exercises the real handlers; a bad
// parameter must fail before the store is touched, so the handler can be built
// without a database.
func TestListHandlersRejectUnknownParameters(t *testing.T) {
	handler := &Handler{}
	app := newErrorEnvelopeApp()
	app.Get("/items", handler.GetItems)
	app.Get("/locations", handler.GetLocations)
	for _, target := range []string{
		"/items?status=critical",
		"/items?sort=stockHigh",
		"/locations?sort=stock_desc",
		"/locations?q=abc&sort=nameAsc",
	} {
		response, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
		if err != nil {
			t.Fatalf("%s: request: %v", target, err)
		}
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", target, response.StatusCode, http.StatusBadRequest)
		}
	}
}
