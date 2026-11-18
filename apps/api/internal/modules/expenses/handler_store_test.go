package expenses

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

// fakeExpenseStore implements only the methods a test exercises. The embedded
// interface keeps the fake small: an unexpected call panics instead of silently
// succeeding.
type fakeExpenseStore struct {
	Store

	categories    []ExpenseCategory
	categoriesErr error

	countTotal int
	countErr   error
	listErr    error
}

func (s fakeExpenseStore) Categories(context.Context) ([]ExpenseCategory, error) {
	return s.categories, s.categoriesErr
}

func (s fakeExpenseStore) CountExpenses(context.Context, string, []any) (int, error) {
	return s.countTotal, s.countErr
}

func (s fakeExpenseStore) ListExpenses(context.Context, ExpenseListQuery) ([]Expense, error) {
	return nil, s.listErr
}

func TestCategoriesReturnsStoreCategories(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{categories: []ExpenseCategory{
		{ID: "6f2f0f0e-0000-4000-8000-000000000001", Slug: "ingredients", NameFA: "مواد اولیه", NameEN: "Ingredients", SortOrder: 1},
	}}}
	app := fiber.New()
	app.Get("/expense-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var categories []ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&categories); err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 || categories[0].Slug != "ingredients" || categories[0].SortOrder != 1 {
		t.Fatalf("categories = %+v, want the store row", categories)
	}
}

func TestCategoriesStoreFailureIs500(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{categoriesErr: errors.New("connection reset")}}
	app := fiber.New()
	app.Get("/expense-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories", nil), fiber.TestConfig{Timeout: 0})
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
		store  fakeExpenseStore
		detail string
	}{
		{name: "count", store: fakeExpenseStore{countErr: errors.New("connection reset")}, detail: "unable to count expenses"},
		{name: "list", store: fakeExpenseStore{listErr: errors.New("connection reset")}, detail: "unable to list expenses"},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := Handler{Store: test.store}
			app := fiber.New()
			app.Get("/expenses", handler.list)

			response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expenses", nil), fiber.TestConfig{Timeout: 0})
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
	app.Post("/expenses", handler.create)

	request := httptest.NewRequest(http.MethodPost, "/expenses", strings.NewReader("category_id=not-a-uuid&amount=1"))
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
