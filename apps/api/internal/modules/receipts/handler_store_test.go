package receipts

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// fakeReceiptStore implements only the methods a test exercises. The embedded
// interface keeps the fake small: an unexpected call panics instead of silently
// succeeding.
type fakeReceiptStore struct {
	Store

	categories    []ReceiptCategory
	categoriesErr error

	countTotal int
	countErr   error
	listErr    error
}

func (s fakeReceiptStore) Categories(context.Context) ([]ReceiptCategory, error) {
	return s.categories, s.categoriesErr
}

func (s fakeReceiptStore) CountReceipts(context.Context, string, []any) (int, error) {
	return s.countTotal, s.countErr
}

func (s fakeReceiptStore) ListReceipts(context.Context, ReceiptListQuery) ([]Receipt, error) {
	return nil, s.listErr
}

func TestCategoriesReturnsStoreCategories(t *testing.T) {
	handler := Handler{Store: fakeReceiptStore{categories: []ReceiptCategory{
		{ID: "6f2f0f0e-0000-4000-8000-000000000001", Slug: "ingredients", NameFA: "مواد اولیه", NameEN: "Ingredients", SortOrder: 1},
	}}}
	app := fiber.New()
	app.Get("/receipt-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/receipt-categories", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var categories []ReceiptCategory
	if err := json.NewDecoder(response.Body).Decode(&categories); err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 || categories[0].Slug != "ingredients" || categories[0].SortOrder != 1 {
		t.Fatalf("categories = %+v, want the store row", categories)
	}
}

func TestCategoriesStoreFailureIs500(t *testing.T) {
	handler := Handler{Store: fakeReceiptStore{categoriesErr: errors.New("connection reset")}}
	app := fiber.New()
	app.Get("/receipt-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/receipt-categories", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.StatusCode)
	}
}

func TestListStoreFailuresMapTo500(t *testing.T) {
	for _, test := range []struct {
		name   string
		store  fakeReceiptStore
		detail string
	}{
		{name: "count", store: fakeReceiptStore{countErr: errors.New("connection reset")}, detail: "unable to count receipts"},
		{name: "list", store: fakeReceiptStore{listErr: errors.New("connection reset")}, detail: "unable to list receipts"},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := Handler{Store: test.store}
			app := fiber.New()
			app.Get("/receipts", handler.list)

			response, err := app.Test(httptest.NewRequest(http.MethodGet, "/receipts", nil), fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500", response.StatusCode)
			}
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), test.detail) {
				t.Fatalf("body = %q, want %q", body, test.detail)
			}
		})
	}
}

func TestCreateRejectsInvalidCategoryBeforeTheStore(t *testing.T) {
	handler := Handler{}
	app := fiber.New()
	app.Post("/receipts", handler.create)

	request := httptest.NewRequest(http.MethodPost, "/receipts", strings.NewReader("category_id=not-a-uuid&amount=1"))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "valid category_id is required") {
		t.Fatalf("body = %q, want the category validation message", body)
	}
}
