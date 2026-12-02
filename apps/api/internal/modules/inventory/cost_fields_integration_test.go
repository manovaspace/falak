package inventory

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestItemCostFieldsHiddenWithoutInventoryCostRead(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := testContext()
	if err := identity.SyncSystemRoles(ctx, db, testOrg); err != nil {
		t.Fatal(err)
	}

	// Grant a custom role that can read & manage the catalog without inventory.cost.read.
	if _, err := db.Exec(`INSERT INTO identity.roles (org_id, key, name, system)
		VALUES ($1, 'catalog_no_cost', 'Catalog Without Cost', FALSE)
		ON CONFLICT (org_id, key) DO NOTHING`, testOrg); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM identity.role_permissions WHERE org_id = $1 AND role_key = 'catalog_no_cost'`, testOrg); err != nil {
		t.Fatal(err)
	}
	for _, perm := range []string{"inventory.catalog.read", "inventory.catalog.manage"} {
		if _, err := db.Exec(`INSERT INTO identity.role_permissions (org_id, role_key, permission) VALUES ($1, 'catalog_no_cost', $2)`, testOrg, perm); err != nil {
			t.Fatal(err)
		}
	}
	for _, assign := range []struct{ subject, role string }{
		{"cost-admin", "admin"},
		{"cost-site-mgr", "site_manager"},
		{"cost-supervisor", "supervisor"},
		{"cost-staff", "staff"},
		{"cost-writer-no-cost", "catalog_no_cost"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,
			testOrg, assign.subject, assign.role); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`,
			assign.subject, testOrg); err != nil {
			t.Fatal(err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	defer jwksServer.Close()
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

	app := newErrorEnvelopeApp()
	store := newTestStore(db)
	NewHandler(store).RegisterRoutes(app, authenticator)

	tokens := make(map[string]string)
	for _, sub := range []string{"cost-admin", "cost-site-mgr", "cost-supervisor", "cost-staff", "cost-writer-no-cost"} {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", sub, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[sub] = tok
	}

	do := func(subject, method, path, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+tokens[subject])
		if body != "" {
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		}
		res, reqErr := app.Test(req, fiber.TestConfig{Timeout: 0})
		if reqErr != nil {
			t.Fatal(reqErr)
		}
		return res
	}

	// Configure optional fields including cost/supplier price and non-cost note.
	cfgRes := do("cost-admin", http.MethodPut, "/api/v1/inventory/field-config", `{
		"fields": [
			{"key": "supplier_price", "label": "Supplier Price", "type": "number"},
			{"key": "cost_per_unit", "label": "Unit Cost", "type": "number"},
			{"key": "cost", "label": "Cost", "type": "number"},
			{"key": "sku_note", "label": "SKU Note", "type": "string"}
		]
	}`)
	if cfgRes.StatusCode != http.StatusOK {
		t.Fatalf("save field-config status = %d", cfgRes.StatusCode)
	}
	_ = cfgRes.Body.Close()

	// Create category and item with cost fields as admin.
	catID := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO categories (id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active,org_id)
		VALUES ($1,'cost_cat','دسته هزینه','Cost Cat','package',0,text2ltree('cost_cat'),0,TRUE,$2)`, catID, testOrg); err != nil {
		t.Fatal(err)
	}

	createRes := do("cost-admin", http.MethodPost, "/api/v1/items", `{
		"category_id": "`+catID.String()+`",
		"sku": "COST-01",
		"name_fa": "مرغ تستی",
		"name_en": "Test Chicken",
		"unit": "kg",
		"min_threshold": 2,
		"warn_threshold": 3,
		"target_stock": 10,
		"storage_requirement": "ambient",
		"extras": {"supplier_price": 450000, "cost_per_unit": 420000, "cost": 420000, "sku_note": "grade-a"}
	}`)
	if createRes.StatusCode != http.StatusCreated {
		var body any
		_ = json.NewDecoder(createRes.Body).Decode(&body)
		t.Fatalf("create item status = %d, body = %v", createRes.StatusCode, body)
	}
	var created models.Item
	if err := json.NewDecoder(createRes.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	_ = createRes.Body.Close()
	if created.Extras["supplier_price"] == nil || created.Extras["cost_per_unit"] == nil || created.Extras["cost"] == nil {
		t.Fatalf("admin create response missing cost fields: %+v", created.Extras)
	}

	// Roles WITHOUT inventory.cost.read must receive NO cost fields from list, detail, or field-config routes.
	for _, sub := range []string{"cost-staff", "cost-supervisor", "cost-writer-no-cost"} {
		listRes := do(sub, http.MethodGet, "/api/v1/items?page=1&page_size=20", "")
		if listRes.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /api/v1/items = %d", sub, listRes.StatusCode)
		}
		var page ItemPage
		if err := json.NewDecoder(listRes.Body).Decode(&page); err != nil {
			t.Fatal(err)
		}
		_ = listRes.Body.Close()
		var found *models.Item
		for i := range page.Items {
			if page.Items[i].ID == created.ID {
				found = &page.Items[i]
				break
			}
		}
		if found == nil {
			t.Fatalf("%s did not see created item in list", sub)
		}
		for _, costKey := range []string{"supplier_price", "cost_per_unit", "cost"} {
			if _, present := found.Extras[costKey]; present {
				t.Fatalf("%s list response leaked %s: %+v", sub, costKey, found.Extras)
			}
		}
		if found.Extras["sku_note"] != "grade-a" {
			t.Fatalf("%s list sku_note = %v, want grade-a", sub, found.Extras["sku_note"])
		}

		detailRes := do(sub, http.MethodGet, "/api/v1/items/"+created.ID.String(), "")
		if detailRes.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /api/v1/items/:id = %d", sub, detailRes.StatusCode)
		}
		var detail models.Item
		if err := json.NewDecoder(detailRes.Body).Decode(&detail); err != nil {
			t.Fatal(err)
		}
		_ = detailRes.Body.Close()
		for _, costKey := range []string{"supplier_price", "cost_per_unit", "cost"} {
			if _, present := detail.Extras[costKey]; present {
				t.Fatalf("%s detail response leaked %s: %+v", sub, costKey, detail.Extras)
			}
		}

		fcRes := do(sub, http.MethodGet, "/api/v1/inventory/field-config", "")
		if fcRes.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /api/v1/inventory/field-config = %d", sub, fcRes.StatusCode)
		}
		var fc OrgFieldConfig
		if err := json.NewDecoder(fcRes.Body).Decode(&fc); err != nil {
			t.Fatal(err)
		}
		_ = fcRes.Body.Close()
		for _, def := range fc.Fields {
			if def.Key == "supplier_price" || def.Key == "cost_per_unit" || def.Key == "cost" {
				t.Fatalf("%s field-config leaked cost field definition %q", sub, def.Key)
			}
		}
	}

	// Roles WITH inventory.cost.read (admin, site_manager) receive full cost fields.
	for _, sub := range []string{"cost-admin", "cost-site-mgr"} {
		detailRes := do(sub, http.MethodGet, "/api/v1/items/"+created.ID.String(), "")
		if detailRes.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /api/v1/items/:id = %d", sub, detailRes.StatusCode)
		}
		var detail models.Item
		if err := json.NewDecoder(detailRes.Body).Decode(&detail); err != nil {
			t.Fatal(err)
		}
		_ = detailRes.Body.Close()
		if detail.Extras["supplier_price"] == nil || detail.Extras["cost_per_unit"] == nil {
			t.Fatalf("%s detail missing cost fields: %+v", sub, detail.Extras)
		}
	}

	// Writing a cost field without inventory.cost.read is rejected with 403 inventory.cost.read.
	badWrite := do("cost-writer-no-cost", http.MethodPut, "/api/v1/items/"+created.ID.String(), `{
		"category_id": "`+catID.String()+`",
		"sku": "COST-01",
		"name_fa": "مرغ تستی",
		"name_en": "Test Chicken",
		"unit": "kg",
		"min_threshold": 2,
		"warn_threshold": 3,
		"target_stock": 10,
		"storage_requirement": "ambient",
		"extras": {"supplier_price": 999999, "sku_note": "tampered"}
	}`)
	if badWrite.StatusCode != http.StatusForbidden {
		t.Fatalf("write cost without inventory.cost.read status = %d, want 403", badWrite.StatusCode)
	}
	var errBody map[string]any
	_ = json.NewDecoder(badWrite.Body).Decode(&errBody)
	_ = badWrite.Body.Close()
	if errBody["missing_permission"] != "inventory.cost.read" {
		t.Fatalf("missing_permission = %v, want %s", errBody["missing_permission"], "inventory.cost.read")
	}

	// Editing a non-cost field without mentioning cost fields succeeds and preserves hidden cost fields.
	okWrite := do("cost-writer-no-cost", http.MethodPut, "/api/v1/items/"+created.ID.String(), `{
		"category_id": "`+catID.String()+`",
		"sku": "COST-01",
		"name_fa": "مرغ تستی",
		"name_en": "Test Chicken",
		"unit": "kg",
		"min_threshold": 2,
		"warn_threshold": 3,
		"target_stock": 10,
		"storage_requirement": "ambient",
		"extras": {"sku_note": "grade-b"}
	}`)
	if okWrite.StatusCode != http.StatusOK {
		t.Fatalf("write non-cost without inventory.cost.read status = %d, want 200", okWrite.StatusCode)
	}
	var updatedByWriter models.Item
	if err := json.NewDecoder(okWrite.Body).Decode(&updatedByWriter); err != nil {
		t.Fatal(err)
	}
	_ = okWrite.Body.Close()
	if _, leaked := updatedByWriter.Extras["supplier_price"]; leaked {
		t.Fatalf("PUT response leaked cost field: %+v", updatedByWriter.Extras)
	}

	// Admin verifies hidden cost fields were preserved on PUT.
	afterRes := do("cost-admin", http.MethodGet, "/api/v1/items/"+created.ID.String(), "")
	var afterItem models.Item
	if err := json.NewDecoder(afterRes.Body).Decode(&afterItem); err != nil {
		t.Fatal(err)
	}
	_ = afterRes.Body.Close()
	if afterItem.Extras["sku_note"] != "grade-b" || afterItem.Extras["supplier_price"] == nil {
		t.Fatalf("after PUT admin item extras = %+v, want sku_note=grade-b and preserved supplier_price", afterItem.Extras)
	}
}
