package receipts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/orbit-auth/authorization"
)

// fakeReceiptStore implements only the methods a test exercises. The embedded
// interface keeps the fake small: an unexpected call panics instead of silently
// succeeding.
type fakeReceiptStore struct {
	Store

	categories    []ReceiptCategory
	categoriesErr error

	insertCategoryResult ReceiptCategory
	insertCategoryErr    error
	updateCategoryResult ReceiptCategory
	updateCategoryErr    error

	countTotal int
	countErr   error
	listErr    error
}

func (s fakeReceiptStore) Categories(context.Context, bool) ([]ReceiptCategory, error) {
	return s.categories, s.categoriesErr
}

func (s fakeReceiptStore) InsertReceiptCategory(context.Context, ReceiptCategoryInsert) (ReceiptCategory, error) {
	return s.insertCategoryResult, s.insertCategoryErr
}

func (s fakeReceiptStore) UpdateReceiptCategory(context.Context, ReceiptCategoryUpdate) (ReceiptCategory, error) {
	return s.updateCategoryResult, s.updateCategoryErr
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

func TestCategoriesIncludeInactiveWithoutPermissionIs403(t *testing.T) {
	handler := Handler{Store: fakeReceiptStore{}}
	app := fiber.New()
	app.Get("/receipt-categories", handler.categories)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/receipt-categories?include_inactive=true", nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.StatusCode)
	}
}

func TestCategoriesIncludeInactiveWithPermission(t *testing.T) {
	handler := Handler{Store: fakeReceiptStore{categories: []ReceiptCategory{
		{ID: "6f2f0f0e-0000-4000-8000-000000000001", Slug: "ingredients", NameFA: "مواد اولیه", NameEN: "Ingredients", SortOrder: 1, IsActive: true},
		{ID: "6f2f0f0e-0000-4000-8000-000000000002", Slug: "old-tools", NameFA: "ابزار قدیم", NameEN: "Old Tools", SortOrder: 2, IsActive: false},
	}}}
	app := fiber.New()
	app.Get("/receipt-categories", func(c fiber.Ctx) error {
		c.Locals("principal", identity.Principal{Roles: []authorization.Role{identity.RoleAdmin}})
		return handler.categories(c)
	})

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/receipt-categories?include_inactive=true", nil), fiber.TestConfig{Timeout: 0})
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
	if len(categories) != 2 || categories[1].IsActive {
		t.Fatalf("categories = %+v, want 2 categories with inactive included", categories)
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
	handler := Handler{Store: fakeReceiptStore{
		insertCategoryResult: ReceiptCategory{
			ID:        "6f2f0f0e-0000-4000-8000-000000000001",
			Slug:      "equipment-tools",
			NameFA:    "ابزار و تجهیزات",
			NameEN:    "Equipment & Tools",
			SortOrder: 2,
		},
	}}
	app := fiber.New()
	app.Post("/receipt-categories", handler.createCategory)

	payload := `{"name_fa":"ابزار و تجهیزات","name_en":"Equipment & Tools"}`
	req := httptest.NewRequest(http.MethodPost, "/receipt-categories", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", response.StatusCode)
	}
	var created ReceiptCategory
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Slug != "equipment-tools" || created.NameEN != "Equipment & Tools" {
		t.Fatalf("created = %+v, unexpected fields", created)
	}
}

func TestCreateCategoryValidation(t *testing.T) {
	handler := Handler{}
	app := fiber.New()
	app.Post("/receipt-categories", handler.createCategory)

	for _, payload := range []string{
		`{}`,
		`{"name_fa":"","name_en":"tools"}`,
		`{"name_fa":"ابزار","name_en":"   "}`,
		`{"name_fa":"ابزار","name_en":"!@#$%"}`,
		`not-json`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/receipt-categories", strings.NewReader(payload))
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
	handler := Handler{Store: fakeReceiptStore{
		insertCategoryErr: &pgconn.PgError{Code: "23505"},
	}}
	app := fiber.New()
	app.Post("/receipt-categories", handler.createCategory)

	payload := `{"name_fa":"ابزار","name_en":"Tools"}`
	req := httptest.NewRequest(http.MethodPost, "/receipt-categories", strings.NewReader(payload))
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
	handler := Handler{Store: fakeReceiptStore{
		updateCategoryResult: ReceiptCategory{
			ID:        "6f2f0f0e-0000-4000-8000-000000000001",
			Slug:      "tools",
			NameFA:    "ابزار جدید",
			NameEN:    "New Tools",
			SortOrder: 1,
		},
	}}
	app := fiber.New()
	app.Patch("/receipt-categories/:id", handler.updateCategory)

	payload := `{"name_fa":"ابزار جدید","name_en":"New Tools","is_active":false}`
	req := httptest.NewRequest(http.MethodPatch, "/receipt-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	response, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var updated ReceiptCategory
	if err := json.NewDecoder(response.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	if updated.NameFA != "ابزار جدید" || updated.NameEN != "New Tools" {
		t.Fatalf("updated = %+v, unexpected fields", updated)
	}
}

func TestUpdateCategoryNotFoundIs404(t *testing.T) {
	handler := Handler{Store: fakeReceiptStore{
		updateCategoryErr: sql.ErrNoRows,
	}}
	app := fiber.New()
	app.Patch("/receipt-categories/:id", handler.updateCategory)

	payload := `{"name_fa":"تست"}`
	req := httptest.NewRequest(http.MethodPatch, "/receipt-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(payload))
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
	app := fiber.New()
	app.Patch("/receipt-categories/:id", handler.updateCategory)

	// Invalid UUID
	req := httptest.NewRequest(http.MethodPatch, "/receipt-categories/not-a-uuid", strings.NewReader(`{"name_fa":"test"}`))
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
	req2 := httptest.NewRequest(http.MethodPatch, "/receipt-categories/6f2f0f0e-0000-4000-8000-000000000001", strings.NewReader(`{"name_fa":"   "}`))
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
