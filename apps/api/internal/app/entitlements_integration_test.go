package app_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/app"
	"github.com/manovaspace/fryto-ops/apps/api/internal/httpapi"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/versioning"
)

type gatedRoute struct {
	method string
	path   string
}

func inventoryRoutes() []gatedRoute {
	id := uuid.NewString()
	return []gatedRoute{
		{http.MethodGet, "/api/v1/categories"},
		{http.MethodPost, "/api/v1/categories"},
		{http.MethodPut, "/api/v1/categories/" + id},
		{http.MethodPatch, "/api/v1/categories/" + id + "/active"},
		{http.MethodGet, "/api/v1/locations"},
		{http.MethodPost, "/api/v1/locations"},
		{http.MethodPut, "/api/v1/locations/" + id},
		{http.MethodPatch, "/api/v1/locations/" + id + "/active"},
		{http.MethodGet, "/api/v1/items"},
		{http.MethodPost, "/api/v1/items"},
		{http.MethodPut, "/api/v1/items/" + id},
		{http.MethodPatch, "/api/v1/items/" + id + "/active"},
		{http.MethodGet, "/api/v1/item-location-settings"},
		{http.MethodPut, "/api/v1/items/" + id + "/locations/" + uuid.NewString() + "/thresholds"},
		{http.MethodGet, "/api/v1/balances"},
		{http.MethodGet, "/api/v1/movements"},
		{http.MethodGet, "/api/v1/movements/operators"},
		{http.MethodGet, "/api/v1/movements/summary"},
		{http.MethodGet, "/api/v1/dashboard-summary"},
		{http.MethodPost, "/api/v1/movements/batches"},
		{http.MethodGet, "/api/v1/reasons"},
		{http.MethodPost, "/api/v1/reasons"},
		{http.MethodPut, "/api/v1/reasons/" + id},
		{http.MethodPatch, "/api/v1/reasons/" + id + "/active"},
	}
}

func TestDisabledInventoryAnswersModuleNotEnabledOnEveryRoute(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()
	orgID := config.DefaultOrganizationID

	if err := store.Disable(ctx, orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatal(err)
	}
	for _, route := range inventoryRoutes() {
		response := server.requestAs(t, server.token, route.method, route.path, "", "")
		requireModuleNotEnabled(t, response, entitlements.ModuleInventory)
	}

	// Finance is a separate entitlement: receipts stay available while
	// inventory is off.
	receiptsList := server.requestAs(t, server.token, http.MethodGet, "/api/v1/receipts", "", "")
	if receiptsList.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(receiptsList.Body)
		_ = receiptsList.Body.Close()
		t.Fatalf("receipts status = %d, want 200; body = %s", receiptsList.StatusCode, body)
	}
	_ = receiptsList.Body.Close()

	// The session still answers and now lists only the enabled module, so the
	// web app can hide the inventory menus.
	session := server.requestAs(t, server.token, http.MethodGet, "/api/v1/auth/session", "", "")
	if session.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(session.Body)
		_ = session.Body.Close()
		t.Fatalf("session status = %d, want 200; body = %s", session.StatusCode, body)
	}
	var body struct {
		Modules []string `json:"modules"`
	}
	if err := json.NewDecoder(session.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	_ = session.Body.Close()
	if len(body.Modules) != 1 || body.Modules[0] != "finance" {
		t.Fatalf("session modules = %v, want [finance]", body.Modules)
	}
}

func TestDisabledFinanceLeavesInventoryAvailable(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()
	orgID := config.DefaultOrganizationID

	if err := store.Disable(ctx, orgID, entitlements.ModuleFinance, "test"); err != nil {
		t.Fatal(err)
	}
	receiptsList := server.requestAs(t, server.token, http.MethodGet, "/api/v1/receipts", "", "")
	requireModuleNotEnabled(t, receiptsList, entitlements.ModuleFinance)

	items := server.requestAs(t, server.token, http.MethodGet, "/api/v1/items", "", "")
	if items.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(items.Body)
		_ = items.Body.Close()
		t.Fatalf("items status = %d, want 200; body = %s", items.StatusCode, body)
	}
	_ = items.Body.Close()
}

func TestExpiredEntitlementIsDisabledOnTheRoute(t *testing.T) {
	server, _ := newEntitlementModeServer(t)
	if _, err := server.db.Exec(`UPDATE entitlements.org_modules SET valid_until = now() - interval '1 hour' WHERE org_id=$1 AND module='inventory'`, config.DefaultOrganizationID); err != nil {
		t.Fatal(err)
	}
	response := server.requestAs(t, server.token, http.MethodGet, "/api/v1/items", "", "")
	requireModuleNotEnabled(t, response, entitlements.ModuleInventory)
}

func newEntitlementModeServer(t *testing.T) (*modeServer, *entitlements.PostgresStore) {
	t.Helper()
	fixture := newModeFixture(t)
	accessStore := identity.NewPostgresAccessStore(fixture.db)
	identityClient := identity.NewClient(accessStore)
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(fixture.db))
	if err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(fixture.db)
	dependencies := httpapi.RouteDependencies{
		Database:       fixture.db,
		ReceiptStore:   receipts.NewPostgresStore(fixture.db, identityClient),
		AccessStore:    accessStore,
		InventoryStore: inventory.NewPostgresStore(fixture.db, identityClient),
		Entitlements:   store,
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		ReceiptMax:     1 << 20,
		Authenticator: identity.Authenticator{
			Verifier: fixture.verifier,
			Repository: identity.Repository{
				Store: accessStore,
				Roles: identityClient,
			},
			Authorizer: authorizer,
			Evaluator:  fixture.evaluator,
		},
		Version: versioning.GetCurrentIdentity(),
	}
	router := app.NewRouter(app.ModeAll, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, dependencies)
	return &modeServer{app: router, db: fixture.db, token: fixture.tokens["mode-admin"], noRoleToken: fixture.tokens["mode-none"], key: fixture.key}, store
}

func requireModuleNotEnabled(t *testing.T, response *http.Response, module entitlements.Module) {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusForbidden {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("status = %d, want 403; body = %s", response.StatusCode, body)
	}
	var body struct {
		Error  string `json:"error"`
		Module string `json:"module"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "module_not_enabled" || body.Module != string(module) {
		t.Fatalf("body = %+v, want module_not_enabled %s", body, module)
	}
}
