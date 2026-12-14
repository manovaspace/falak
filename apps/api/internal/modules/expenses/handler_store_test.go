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
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	"github.com/manovaspace/orbit-auth/authorization"
)

// fakeExpenseStore implements only the methods a test exercises. The embedded
// interface keeps the fake small: an unexpected call panics instead of silently
// succeeding.
type fakeExpenseStore struct {
	Store

	categories    []ExpenseCategory
	categoriesErr error

	categoryResult ExpenseCategory
	categoryErr    error

	insertCategoryResult ExpenseCategory
	insertCategoryErr    error
	updateCategoryResult ExpenseCategory
	updateCategoryErr    error

	countTotal int
	countErr   error
	listErr    error
}

func (s fakeExpenseStore) Categories(context.Context, bool) ([]ExpenseCategory, error) {
	return s.categories, s.categoriesErr
}

func (s fakeExpenseStore) Category(context.Context, uuid.UUID) (ExpenseCategory, error) {
	return s.categoryResult, s.categoryErr
}

func (s fakeExpenseStore) InsertExpenseCategory(context.Context, ExpenseCategoryInsert) (ExpenseCategory, error) {
	return s.insertCategoryResult, s.insertCategoryErr
}

func (s fakeExpenseStore) UpdateExpenseCategory(context.Context, ExpenseCategoryUpdate) (ExpenseCategory, error) {
	return s.updateCategoryResult, s.updateCategoryErr
}

func (s fakeExpenseStore) CountExpenses(context.Context, ExpenseListFilter) (int, error) {
	return s.countTotal, s.countErr
}

func (s fakeExpenseStore) ListExpenses(context.Context, ExpenseListPage) ([]Expense, error) {
	return nil, s.listErr
}

func TestCategoriesReturnsStoreCategories(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{categories: []ExpenseCategory{
		{ID: "6f2f0f0e-0000-4000-8000-000000000001", Slug: "ingredients", NameFA: "مواد اولیه", NameEN: "Ingredients", SortOrder: 1},
	}}}
	app := newTestApp()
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
	app := newTestApp()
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

func TestCategoriesIncludeInactiveWithoutPermissionIs403(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{}}
	app := newTestApp()
	app.Get("/expense-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories?include_inactive=true", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.StatusCode)
	}
}

func TestCategoriesIncludeInactiveWithPermission(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{categories: []ExpenseCategory{
		{ID: "6f2f0f0e-0000-4000-8000-000000000001", Slug: "ingredients", NameFA: "مواد اولیه", NameEN: "Ingredients", SortOrder: 1, IsActive: true},
		{ID: "6f2f0f0e-0000-4000-8000-000000000002", Slug: "old-tools", NameFA: "ابزار قدیم", NameEN: "Old Tools", SortOrder: 2, IsActive: false},
	}}}
	app := newTestApp()
	app.Get("/expense-categories", func(c fiber.Ctx) error {
		identitytest.Attach(
			c,
			identity.Principal{Subject: "admin-1", OrgID: uuid.New(), Roles: []authorization.Role{identity.RoleAdmin}},
			identitytest.Stub{Grants: []identitytest.Grant{{Permission: identity.PermFinanceCategoriesManage}}},
		)
		return handler.categories(c)
	})

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories?include_inactive=true", nil), fiber.TestConfig{Timeout: 0})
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
	if len(categories) != 2 || categories[1].IsActive {
		t.Fatalf("categories = %+v, want 2 categories with inactive included", categories)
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
			app := newTestApp()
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
	app := newTestApp()
	app.Post("/expenses", withTestPrincipal(handler.create))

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

func TestSlugify(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Equipment & Tools", "equipment-tools"},
		{"Office Supplies", "office-supplies"},
		{"  Spaces  Around  ", "spaces-around"},
		{"A very long category name that exceeds fifty characters in total length", "a-very-long-category-name-that-exceeds-fifty-chara"},
		{"---Leading & Trailing---", "leading-trailing"},
	}
	for _, tc := range cases {
		got := slugify(tc.in)
		if got != tc.want {
			t.Errorf("slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCreateCategorySuccess(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{
		insertCategoryResult: ExpenseCategory{
			ID:        "6f2f0f0e-0000-4000-8000-000000000001",
			Slug:      "equipment-tools",
			NameFA:    "ابزار و تجهیزات",
			NameEN:    "Equipment & Tools",
			SortOrder: 2,
		},
	}}
	app := newTestApp()
	app.Post("/expense-categories", handler.createCategory)

	payload := `{"name_fa":"ابزار و تجهیزات","name_en":"Equipment & Tools"}`
	req := httptest.NewRequest(http.MethodPost, "/expense-categories", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", response.StatusCode)
	}
	var created ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Slug != "equipment-tools" || created.NameEN != "Equipment & Tools" {
		t.Fatalf("created = %+v, unexpected fields", created)
	}
}

func TestCreateCategoryValidation(t *testing.T) {
	handler := Handler{}
	app := newTestApp()
	app.Post("/expense-categories", handler.createCategory)

	for _, payload := range []string{
		`{}`,
		`{"name_fa":"","name_en":"tools"}`,
		`{"name_fa":"ابزار","name_en":"   "}`,
		`{"name_fa":"ابزار","name_en":"!@#$%"}`,
		`not-json`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/expense-categories", strings.NewReader(payload))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Errorf("payload %q: status = %d, want 400", payload, response.StatusCode)
		}
	}
}

func TestCreateCategoryUniqueViolationIs409(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{
		insertCategoryErr: ErrExpenseCategoryConflict,
	}}
	app := newTestApp()
	app.Post("/expense-categories", handler.createCategory)

	payload := `{"name_fa":"ابزار","name_en":"Tools"}`
	req := httptest.NewRequest(http.MethodPost, "/expense-categories", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want 409", response.StatusCode)
	}
}

func TestUpdateCategorySuccess(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{
		updateCategoryResult: ExpenseCategory{
			ID:        "6f2f0f0e-0000-4000-8000-000000000001",
			Slug:      "tools",
			NameFA:    "ابزار جدید",
			NameEN:    "New Tools",
			SortOrder: 1,
		},
	}}
	app := newTestApp()
	app.Patch("/expense-categories/:id", handler.updateCategory)

	payload := `{"name_fa":"ابزار جدید","name_en":"New Tools","is_active":false}`
	req := httptest.NewRequest(http.MethodPatch, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var updated ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	if updated.NameFA != "ابزار جدید" || updated.NameEN != "New Tools" {
		t.Fatalf("updated = %+v, unexpected fields", updated)
	}
}

func TestUpdateCategoryNotFoundIs404(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{
		updateCategoryErr: ErrExpenseCategoryNotFound,
	}}
	app := newTestApp()
	app.Patch("/expense-categories/:id", handler.updateCategory)

	payload := `{"name_fa":"تست"}`
	req := httptest.NewRequest(http.MethodPatch, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", response.StatusCode)
	}
}

func TestUpdateCategoryInvalidIDOrEmptyNameIs400(t *testing.T) {
	handler := Handler{}
	app := newTestApp()
	app.Patch("/expense-categories/:id", handler.updateCategory)

	// Invalid UUID
	req := httptest.NewRequest(http.MethodPatch, "/expense-categories/not-a-uuid", strings.NewReader(`{"name_fa":"test"}`))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res.StatusCode)
	}

	// Empty name_fa
	req2 := httptest.NewRequest(http.MethodPatch, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(`{"name_fa":"   "}`))
	req2.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	res2, err := app.Test(req2, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = res2.Body.Close()
	if res2.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res2.StatusCode)
	}
}

func TestGetCategorySuccess(t *testing.T) {
	handler := Handler{Store: fakeExpenseStore{
		categoryResult: ExpenseCategory{
			ID:           "6f2f0f0e-0000-4000-8000-000000000001",
			Slug:         "ingredients",
			NameFA:       "مواد اولیه",
			NameEN:       "Ingredients",
			Nature:       NatureCostOfSales,
			NatureLocked: true,
			SortOrder:    1,
			IsActive:     true,
		},
	}}
	app := newTestApp()
	app.Get("/expense-categories/:id", handler.getCategory)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var cat ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&cat); err != nil {
		t.Fatal(err)
	}
	if cat.ID != "6f2f0f0e-0000-4000-8000-000000000001" || !cat.NatureLocked || cat.Nature != NatureCostOfSales {
		t.Fatalf("category = %+v, want nature_locked=true", cat)
	}
}

func TestGetCategoryErrors(t *testing.T) {
	app := newTestApp()
	app.Get("/expense-categories/:id", Handler{Store: fakeExpenseStore{categoryErr: ErrExpenseCategoryNotFound}}.getCategory)

	badIDRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories/not-a-uuid", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = badIDRes.Body.Close()
	if badIDRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", badIDRes.StatusCode)
	}

	notFoundRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = notFoundRes.Body.Close()
	if notFoundRes.StatusCode != http.StatusNotFound {
		t.Fatalf("not found status = %d, want 404", notFoundRes.StatusCode)
	}

	errApp := newTestApp()
	errApp.Get("/expense-categories/:id", Handler{Store: fakeExpenseStore{categoryErr: errors.New("connection reset")}}.getCategory)
	errRes, err := errApp.Test(httptest.NewRequest(http.MethodGet, "/expense-categories/6f2f0f0e-0000-4000-8000-000000000001", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = errRes.Body.Close()
	if errRes.StatusCode != http.StatusInternalServerError {
		t.Fatalf("store error status = %d, want 500", errRes.StatusCode)
	}
}
