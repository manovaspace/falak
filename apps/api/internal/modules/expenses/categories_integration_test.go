package expenses

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type categoryTestServer struct {
	app   *fiber.App
	db    *sql.DB
	token string
	key   *rsa.PrivateKey
}

func newCategoryTestServer(t *testing.T) categoryTestServer {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}

	for _, grant := range []struct{ subject, role string }{
		{"expense-manager", "admin"},
		{"staff-user", "staff"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, grant.subject, grant.role); err != nil {
			t.Fatal(err)
		}
	}

	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwksServer.Close)

	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	app := newTestApp()
	api := app.Group("/api/v1")
	Handler{Store: newTestExpenseStore(db), Storage: objects, MaxUpload: 32, Auth: authenticator}.RegisterRoutes(api)

	rawToken, err := orbittoken.SignAccessToken(key, "test-key", "expense-manager", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	return categoryTestServer{
		app:   app,
		db:    db,
		token: rawToken,
		key:   key,
	}
}

func (s categoryTestServer) tokenFor(t *testing.T, subject string) string {
	t.Helper()
	token, err := orbittoken.SignAccessToken(s.key, "test-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func (s categoryTestServer) request(t *testing.T, method, path, body, contentType string) *http.Response {
	t.Helper()
	return s.requestWithToken(t, method, path, body, contentType, s.token)
}

func (s categoryTestServer) requestWithToken(t *testing.T, method, path, body, contentType, token string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := s.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func decodeCategory(t *testing.T, response *http.Response) ExpenseCategory {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var cat ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&cat); err != nil {
		t.Fatalf("failed to decode expense category: %v", err)
	}
	return cat
}

func decodeCategories(t *testing.T, response *http.Response) []ExpenseCategory {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var list []ExpenseCategory
	if err := json.NewDecoder(response.Body).Decode(&list); err != nil {
		t.Fatalf("failed to decode expense categories: %v", err)
	}
	return list
}

func TestCreateExpenseCategory(t *testing.T) {
	server := newCategoryTestServer(t)

	// 1. Authenticate as a user WITH expenses.categories.manage.
	// 2. POST /api/v1/expense-categories {"name_fa":"آزمایش","name_en":"Test"}
	body := `{"name_fa":"آزمایش","name_en":"Test"}`
	res := server.request(t, http.MethodPost, "/api/v1/expense-categories", body, "application/json")
	if res.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("create category status = %d, want %d, body = %s", res.StatusCode, http.StatusCreated, raw)
	}

	// 3. Assert 201 and returned id/slug/name fields.
	created := decodeCategory(t, res)
	if created.ID == "" {
		t.Fatal("expected non-empty category ID")
	}
	if created.Slug != "test" {
		t.Fatalf("expected slug 'test', got %q", created.Slug)
	}
	if created.NameFA != "آزمایش" {
		t.Fatalf("expected name_fa 'آزمایش', got %q", created.NameFA)
	}
	if created.NameEN != "Test" {
		t.Fatalf("expected name_en 'Test', got %q", created.NameEN)
	}
	if !created.IsActive {
		t.Fatal("expected created category to be active")
	}

	// Duplicate category name in same org returns 409 Conflict
	dupRes := server.request(t, http.MethodPost, "/api/v1/expense-categories", body, "application/json")
	if dupRes.StatusCode != http.StatusConflict {
		raw, _ := io.ReadAll(dupRes.Body)
		t.Fatalf("duplicate category status = %d, want %d, body = %s", dupRes.StatusCode, http.StatusConflict, raw)
	}

	// 4. GET /api/v1/expense-categories -> assert new category appears.
	getRes := server.request(t, http.MethodGet, "/api/v1/expense-categories", "", "")
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("get categories status = %d, want %d", getRes.StatusCode, http.StatusOK)
	}
	list := decodeCategories(t, getRes)
	found := false
	for _, c := range list {
		if c.ID == created.ID {
			found = true
			if c.Slug != created.Slug || c.NameFA != created.NameFA || c.NameEN != created.NameEN {
				t.Fatalf("mismatched category in list: %+v vs %+v", c, created)
			}
			break
		}
	}
	if !found {
		t.Fatalf("category %s not found in GET /expense-categories list (%d items)", created.ID, len(list))
	}

	// Length > 100 characters returns 400 Bad Request
	longCreate := server.request(t, http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"`+strings.Repeat("آ", 101)+`","name_en":"Valid"}`, "application/json")
	if longCreate.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for name_fa > 100 characters, got %d", longCreate.StatusCode)
	}
}

func TestCreateExpenseCategoryForbidden(t *testing.T) {
	server := newCategoryTestServer(t)

	// 1. Authenticate as a user WITHOUT expenses.categories.manage (staff role).
	staffToken := server.tokenFor(t, "staff-user")

	// 2. POST /api/v1/expense-categories -> assert 403.
	body := `{"name_fa":"غیرمجاز","name_en":"Forbidden"}`
	res := server.requestWithToken(t, http.MethodPost, "/api/v1/expense-categories", body, "application/json", staffToken)
	if res.StatusCode != http.StatusForbidden {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("expected status 403 Forbidden for staff, got %d, body = %s", res.StatusCode, raw)
	}

	// Also verify unauthenticated request fails with 401.
	unauthRes := server.requestWithToken(t, http.MethodPost, "/api/v1/expense-categories", body, "application/json", "")
	if unauthRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401 Unauthorized for missing token, got %d", unauthRes.StatusCode)
	}
}

func TestUpdateExpenseCategory(t *testing.T) {
	server := newCategoryTestServer(t)

	// 1. Create a category.
	createBody := `{"name_fa":"دسته اول","name_en":"Original"}`
	createRes := server.request(t, http.MethodPost, "/api/v1/expense-categories", createBody, "application/json")
	if createRes.StatusCode != http.StatusCreated {
		t.Fatalf("create category failed: %d", createRes.StatusCode)
	}
	created := decodeCategory(t, createRes)

	// 2. PATCH /api/v1/expense-categories/:id {"name_en":"Updated"}
	updateBody := `{"name_en":"Updated"}`
	patchRes := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+created.ID, updateBody, "application/json")
	// 3. Assert 200 with updated name.
	if patchRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchRes.Body)
		t.Fatalf("patch category status = %d, want %d, body = %s", patchRes.StatusCode, http.StatusOK, raw)
	}
	updated := decodeCategory(t, patchRes)
	if updated.ID != created.ID {
		t.Fatalf("expected ID %s, got %s", created.ID, updated.ID)
	}
	if updated.NameEN != "Updated" {
		t.Fatalf("expected NameEN 'Updated', got %q", updated.NameEN)
	}
	if updated.NameFA != "دسته اول" {
		t.Fatalf("expected NameFA 'دسته اول' unchanged, got %q", updated.NameFA)
	}
	if !updated.IsActive {
		t.Fatal("expected category to remain active")
	}

	// Update name_fa as well.
	updateFaBody := `{"name_fa":"دسته دوم"}`
	patchFaRes := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+created.ID, updateFaBody, "application/json")
	if patchFaRes.StatusCode != http.StatusOK {
		t.Fatalf("patch category name_fa status = %d", patchFaRes.StatusCode)
	}
	updatedFa := decodeCategory(t, patchFaRes)
	if updatedFa.NameFA != "دسته دوم" || updatedFa.NameEN != "Updated" {
		t.Fatalf("unexpected updated category: %+v", updatedFa)
	}

	// Renaming to an already existing category name returns 409 Conflict.
	otherBody := `{"name_fa":"دسته دیگر","name_en":"Second Category"}`
	otherRes := server.request(t, http.MethodPost, "/api/v1/expense-categories", otherBody, "application/json")
	if otherRes.StatusCode != http.StatusCreated {
		t.Fatalf("create second category failed: %d", otherRes.StatusCode)
	}
	other := decodeCategory(t, otherRes)

	conflictPatch := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+other.ID, `{"name_en":"Updated"}`, "application/json")
	if conflictPatch.StatusCode != http.StatusConflict {
		raw, _ := io.ReadAll(conflictPatch.Body)
		t.Fatalf("expected 409 Conflict when renaming to existing name, got %d, body = %s", conflictPatch.StatusCode, raw)
	}

	// Length > 100 characters on update returns 400 Bad Request
	longPatch := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+other.ID, `{"name_en":"`+strings.Repeat("e", 101)+`"}`, "application/json")
	if longPatch.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for name > 100 characters, got %d", longPatch.StatusCode)
	}

	// Forbidden for non-manage user
	staffToken := server.tokenFor(t, "staff-user")
	forbiddenRes := server.requestWithToken(t, http.MethodPatch, "/api/v1/expense-categories/"+created.ID, updateBody, "application/json", staffToken)
	if forbiddenRes.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on PATCH for staff, got %d", forbiddenRes.StatusCode)
	}
}

func TestDeactivateExpenseCategory(t *testing.T) {
	server := newCategoryTestServer(t)

	// 1. Create a category.
	createBody := `{"name_fa":"موقت","name_en":"Temporary"}`
	createRes := server.request(t, http.MethodPost, "/api/v1/expense-categories", createBody, "application/json")
	if createRes.StatusCode != http.StatusCreated {
		t.Fatalf("create category failed: %d", createRes.StatusCode)
	}
	created := decodeCategory(t, createRes)

	// 2. PATCH /api/v1/expense-categories/:id {"is_active": false}
	deactBody := `{"is_active":false}`
	patchRes := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+created.ID, deactBody, "application/json")
	if patchRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchRes.Body)
		t.Fatalf("deactivate category status = %d, body = %s", patchRes.StatusCode, raw)
	}
	deactivated := decodeCategory(t, patchRes)
	if deactivated.IsActive {
		t.Fatal("expected category is_active to be false")
	}

	// 3. GET /api/v1/expense-categories -> category not in list.
	getRes := server.request(t, http.MethodGet, "/api/v1/expense-categories", "", "")
	if getRes.StatusCode != http.StatusOK {
		t.Fatalf("get categories status = %d", getRes.StatusCode)
	}
	activeList := decodeCategories(t, getRes)
	for _, c := range activeList {
		if c.ID == created.ID {
			t.Fatalf("deactivated category %s still present in active categories list", created.ID)
		}
	}

	// 4. GET /api/v1/expense-categories?include_inactive=true (with manage perm) -> appears.
	getAllRes := server.request(t, http.MethodGet, "/api/v1/expense-categories?include_inactive=true", "", "")
	if getAllRes.StatusCode != http.StatusOK {
		t.Fatalf("get all categories status = %d", getAllRes.StatusCode)
	}
	allList := decodeCategories(t, getAllRes)
	found := false
	for _, c := range allList {
		if c.ID == created.ID {
			found = true
			if c.IsActive {
				t.Fatalf("expected category %s to have is_active=false in include_inactive list", created.ID)
			}
			break
		}
	}
	if !found {
		t.Fatalf("deactivated category %s not found in GET /expense-categories?include_inactive=true", created.ID)
	}

	// 5. Reactivate category: PATCH {"is_active": true}
	reactBody := `{"is_active":true}`
	reactRes := server.request(t, http.MethodPatch, "/api/v1/expense-categories/"+created.ID, reactBody, "application/json")
	if reactRes.StatusCode != http.StatusOK {
		t.Fatalf("reactivate category status = %d", reactRes.StatusCode)
	}
	reactivated := decodeCategory(t, reactRes)
	if !reactivated.IsActive {
		t.Fatal("expected category is_active to be true after reactivation")
	}

	// Verify category appears in active list again.
	getRes2 := server.request(t, http.MethodGet, "/api/v1/expense-categories", "", "")
	activeList2 := decodeCategories(t, getRes2)
	found2 := false
	for _, c := range activeList2 {
		if c.ID == created.ID {
			found2 = true
			break
		}
	}
	if !found2 {
		t.Fatalf("reactivated category %s not found in active categories list", created.ID)
	}
}
