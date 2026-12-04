package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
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
	orgID := testutil.OrgID

	if err := store.Disable(ctx, orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatal(err)
	}
	for _, route := range inventoryRoutes() {
		response := server.requestAs(t, server.token, route.method, route.path, "", "")
		requireModuleNotEnabled(t, response, entitlements.ModuleInventory)
	}

	// Finance is a separate entitlement: expenses stay available while
	// inventory is off.
	expensesList := server.requestAs(t, server.token, http.MethodGet, "/api/v1/expenses", "", "")
	if expensesList.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(expensesList.Body)
		_ = expensesList.Body.Close()
		t.Fatalf("expenses status = %d, want 200; body = %s", expensesList.StatusCode, body)
	}
	_ = expensesList.Body.Close()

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
	orgID := testutil.OrgID

	if err := store.Disable(ctx, orgID, entitlements.ModuleFinance, "test"); err != nil {
		t.Fatal(err)
	}
	expensesList := server.requestAs(t, server.token, http.MethodGet, "/api/v1/expenses", "", "")
	requireModuleNotEnabled(t, expensesList, entitlements.ModuleFinance)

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
	if _, err := server.db.Exec(`UPDATE entitlements.org_modules SET valid_until = now() - interval '1 hour' WHERE org_id=$1 AND module='inventory'`, testutil.OrgID); err != nil {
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
		ExpenseStore:   expenses.NewPostgresStore(fixture.db, identityClient),
		AccessStore:    accessStore,
		InventoryStore: inventory.NewPostgresStore(fixture.db, identityClient),
		Entitlements:   store,
		People:         people.NewStore(fixture.db).WithParties(app.NewPeoplePartyPort(parties.NewPostgresStore(fixture.db))),
		PartyStore:     parties.NewPostgresStore(fixture.db),
		SalesStore:     sales.NewPostgresStore(fixture.db),
		AssetStore:     assets.NewPostgresStore(fixture.db),
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:     1 << 20,
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    fixture.verifier,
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

const peopleDocument = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Ahmad","subject":"orbit-1"}],"categories":[],"evaluations":[]}`

// TestPeopleIsASubscriptionOfItsOwn proves People answers module_not_enabled
// until the organization subscribes, that the permission still applies after
// that, and that two managers cannot silently overwrite each other.
func TestPeopleIsASubscriptionOfItsOwn(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()

	response := server.requestAs(t, server.token, http.MethodGet, "/api/v1/people/state", "", "")
	requireModuleNotEnabled(t, response, entitlements.ModulePeople)
	response = server.requestAs(t, server.token, http.MethodPut, "/api/v1/people/state", `{"version":0,"state":`+peopleDocument+`}`, "application/json")
	requireModuleNotEnabled(t, response, entitlements.ModulePeople)

	if err := store.Enable(ctx, testutil.OrgID, entitlements.ModulePeople, "test"); err != nil {
		t.Fatal(err)
	}

	read := func() (int, string) {
		response := server.requestAs(t, server.token, http.MethodGet, "/api/v1/people/state", "", "")
		defer func() { _ = response.Body.Close() }()
		body, _ := io.ReadAll(response.Body)
		return response.StatusCode, string(body)
	}
	if status, body := read(); status != fiber.StatusOK || body != `{"version":0,"state":null}` {
		t.Fatalf("empty read = %d %s", status, body)
	}
	save := func(version int, document string) (int, string) {
		response := server.requestAs(t, server.token, http.MethodPut, "/api/v1/people/state", fmt.Sprintf(`{"version":%d,"state":%s}`, version, document), "application/json")
		defer func() { _ = response.Body.Close() }()
		body, _ := io.ReadAll(response.Body)
		return response.StatusCode, string(body)
	}
	if status, body := save(0, peopleDocument); status != fiber.StatusOK || !strings.Contains(body, `"version":1`) {
		t.Fatalf("first save = %d %s", status, body)
	}
	if status, body := save(0, peopleDocument); status != fiber.StatusConflict || !strings.Contains(body, `"current_version":1`) {
		t.Fatalf("stale save = %d %s, want a conflict at version 1", status, body)
	}
	if status, body := read(); status != fiber.StatusOK || !strings.Contains(body, "Ahmad") || !strings.Contains(body, `"version":1`) {
		t.Fatalf("read after save = %d %s", status, body)
	}

	// An account without the manager permission is refused even though the
	// organization has the module.
	denied := server.requestAs(t, server.noRoleToken, http.MethodGet, "/api/v1/people/state", "", "")
	defer func() { _ = denied.Body.Close() }()
	if denied.StatusCode != fiber.StatusForbidden {
		t.Fatalf("account without a role got %d, want 403", denied.StatusCode)
	}
}

// The session names the organization's plan, so the web app can show it. A
// plan change shows up on the next session call.
func TestSessionReturnsThePlanOfTheOrganization(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()
	orgID := testutil.OrgID

	readPlan := func() map[string]any {
		t.Helper()
		session := server.requestAs(t, server.token, http.MethodGet, "/api/v1/auth/session", "", "")
		defer func() { _ = session.Body.Close() }()
		if session.StatusCode != fiber.StatusOK {
			body, _ := io.ReadAll(session.Body)
			t.Fatalf("session status = %d, want 200; body = %s", session.StatusCode, body)
		}
		var body struct {
			Plan map[string]any `json:"plan"`
		}
		if err := json.NewDecoder(session.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body.Plan
	}

	plan := readPlan()
	if plan["key"] != "pilot" || plan["name_en"] != "Pilot" || plan["name_fa"] != "آزمایشی" {
		t.Fatalf("session plan = %v, want pilot with its names", plan)
	}

	if _, err := store.UpsertPlan(ctx, entitlements.Plan{
		Key: "lite", NameFa: "سبک", NameEn: "Lite", Modules: []entitlements.Module{entitlements.ModuleInventory}, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetSubscription(ctx, orgID, "lite", entitlements.SubscriptionActive, "operator:test", "downgrade"); err != nil {
		t.Fatal(err)
	}
	if plan := readPlan(); plan["key"] != "lite" || plan["name_en"] != "Lite" {
		t.Fatalf("session plan after the move = %v, want lite", plan)
	}
}

func salesRoutes() []gatedRoute {
	id := uuid.NewString()
	return []gatedRoute{
		{http.MethodGet, "/api/v1/sales/payment-methods"},
		{http.MethodGet, "/api/v1/sales/channels"},
		{http.MethodGet, "/api/v1/sales/channels/" + id},
		{http.MethodPost, "/api/v1/sales/channels"},
		{http.MethodPatch, "/api/v1/sales/channels/" + id},
	}
}

func TestSalesIsASubscriptionOfItsOwn(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()

	// With sales disabled, every /api/v1/sales/... route returns 403 module_not_enabled.
	for _, route := range salesRoutes() {
		var body, contentType string
		if route.method == http.MethodPost || route.method == http.MethodPatch {
			body = `{"kind":"online","name":"سایت"}`
			contentType = "application/json"
		}
		response := server.requestAs(t, server.token, route.method, route.path, body, contentType)
		requireModuleNotEnabled(t, response, entitlements.ModuleSales)
	}

	if err := store.Enable(ctx, testutil.OrgID, entitlements.ModuleSales, "test"); err != nil {
		t.Fatal(err)
	}

	// Enabled: admin can read payment methods and channels, and create a channel.
	pmResp := server.requestAs(t, server.token, http.MethodGet, "/api/v1/sales/payment-methods", "", "")
	defer func() { _ = pmResp.Body.Close() }()
	if pmResp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(pmResp.Body)
		t.Fatalf("payment-methods status = %d, want 200; body = %s", pmResp.StatusCode, body)
	}

	listResp := server.requestAs(t, server.token, http.MethodGet, "/api/v1/sales/channels", "", "")
	defer func() { _ = listResp.Body.Close() }()
	if listResp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(listResp.Body)
		t.Fatalf("channels status = %d, want 200; body = %s", listResp.StatusCode, body)
	}

	denied := server.requestAs(t, server.noRoleToken, http.MethodGet, "/api/v1/sales/channels", "", "")
	defer func() { _ = denied.Body.Close() }()
	if denied.StatusCode != fiber.StatusForbidden {
		t.Fatalf("account without role got %d, want 403", denied.StatusCode)
	}
}

func TestCapabilityManifestTracksPostgresEntitlementChangesAndExposesCORSHeader(t *testing.T) {
	server, _ := newEntitlementModeServer(t)
	if _, err := server.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,'mode-admin','owner') ON CONFLICT DO NOTHING`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	// Verify NewRouter exposes X-Capabilities-Version via CORS when AllowedOrigins is configured.
	corsRouter := app.NewRouter(app.ModeAll, app.RouterConfig{
		Context:        context.Background(),
		AllowedOrigins: []string{"https://fryto.falak.test"},
		BodyLimit:      1 << 20,
	}, httpapi.RouteDependencies{Database: server.db})
	corsReq, err := http.NewRequest(http.MethodGet, "/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	corsReq.Header.Set("Origin", "https://fryto.falak.test")
	corsResp, err := corsRouter.Test(corsReq, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = corsResp.Body.Close()
	if got := corsResp.Header.Get("Access-Control-Expose-Headers"); !strings.Contains(got, identity.CapabilitiesVersionHeader) {
		t.Fatalf("Access-Control-Expose-Headers = %q, want %s", got, identity.CapabilitiesVersionHeader)
	}

	readManifest := func() (string, []string, map[string]any, string) {
		t.Helper()
		resp := server.requestAs(t, server.token, http.MethodGet, "/api/v1/me/capabilities", "", "")
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("GET /api/v1/me/capabilities status = %d, body = %s", resp.StatusCode, string(body))
		}
		var dto struct {
			Version     string         `json:"version"`
			Modules     []string       `json:"modules"`
			Permissions map[string]any `json:"permissions"`
		}
		if err := json.Unmarshal(body, &dto); err != nil {
			t.Fatal(err)
		}
		return dto.Version, dto.Modules, dto.Permissions, resp.Header.Get(identity.CapabilitiesVersionHeader)
	}

	initVer, initMods, initPerms, initHdr := readManifest()
	if initVer == "" || initHdr != initVer {
		t.Fatalf("initial version/header = %q / %q", initVer, initHdr)
	}
	if _, ok := initPerms[string(identity.PermFinanceEntriesRead)]; !ok {
		t.Fatalf("expected %s when finance is enabled; modules=%v", identity.PermFinanceEntriesRead, initMods)
	}

	disable := server.requestAs(t, server.token, http.MethodPost, "/api/v1/modules/finance/disable", "", "")
	_ = disable.Body.Close()
	if disable.StatusCode != fiber.StatusOK && disable.StatusCode != fiber.StatusNoContent {
		t.Fatalf("disable finance status = %d", disable.StatusCode)
	}

	afterDisableVer, afterDisableMods, afterDisablePerms, afterDisableHdr := readManifest()
	if afterDisableVer == initVer || afterDisableHdr != afterDisableVer {
		t.Fatalf("version after disable = %q (hdr=%q), want != %q", afterDisableVer, afterDisableHdr, initVer)
	}
	if _, ok := afterDisablePerms[string(identity.PermFinanceEntriesRead)]; ok {
		t.Fatalf("disabled finance permission still in manifest; modules=%v", afterDisableMods)
	}

	enable := server.requestAs(t, server.token, http.MethodPost, "/api/v1/modules/finance/enable", "", "")
	_ = enable.Body.Close()
	if enable.StatusCode != fiber.StatusOK && enable.StatusCode != fiber.StatusNoContent {
		t.Fatalf("enable finance status = %d", enable.StatusCode)
	}

	afterEnableVer, _, afterEnablePerms, _ := readManifest()
	if afterEnableVer != initVer {
		t.Fatalf("version after re-enable = %q, want %q", afterEnableVer, initVer)
	}
	if _, ok := afterEnablePerms[string(identity.PermFinanceEntriesRead)]; !ok {
		t.Fatalf("re-enabled finance permission missing from manifest")
	}
}

func assetsRoutes() []gatedRoute {
	id := uuid.NewString()
	return []gatedRoute{
		{http.MethodGet, "/api/v1/assets/classes"},
		{http.MethodPost, "/api/v1/assets/classes"},
		{http.MethodGet, "/api/v1/assets"},
		{http.MethodGet, "/api/v1/assets/" + id},
		{http.MethodPost, "/api/v1/assets/" + id + "/move"},
		{http.MethodPost, "/api/v1/assets/" + id + "/status"},
	}
}

// TestAssetsIsASubscriptionOfItsOwn: with the assets entitlement off every
// /api/v1/assets route answers module_not_enabled; once enabled the class list
// answers 200 for an admin.
func TestAssetsIsASubscriptionOfItsOwn(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()
	for _, route := range assetsRoutes() {
		var body, contentType string
		if route.method == http.MethodPost {
			body = `{}`
			contentType = "application/json"
		}
		response := server.requestAs(t, server.token, route.method, route.path, body, contentType)
		requireModuleNotEnabled(t, response, entitlements.ModuleAssets)
	}

	if err := store.Enable(ctx, testutil.OrgID, entitlements.ModuleAssets, "test"); err != nil {
		t.Fatal(err)
	}
	list := server.requestAs(t, server.token, http.MethodGet, "/api/v1/assets/classes", "", "")
	defer func() { _ = list.Body.Close() }()
	if list.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(list.Body)
		t.Fatalf("classes status = %d, want 200; body = %s", list.StatusCode, body)
	}
}

// TestDisablingAssetsLeavesInventoryAndFinanceWorking: the assets guard sits on
// the /api/v1/assets prefix only, so inventory and finance keep answering.
func TestDisablingAssetsLeavesInventoryAndFinanceWorking(t *testing.T) {
	server, store := newEntitlementModeServer(t)
	ctx := context.Background()
	if err := store.Enable(ctx, testutil.OrgID, entitlements.ModuleAssets, "test"); err != nil {
		t.Fatal(err)
	}
	if err := store.Disable(ctx, testutil.OrgID, entitlements.ModuleAssets, "test"); err != nil {
		t.Fatal(err)
	}
	requireModuleNotEnabled(t, server.requestAs(t, server.token, http.MethodGet, "/api/v1/assets", "", ""), entitlements.ModuleAssets)
	for _, path := range []string{"/api/v1/items", "/api/v1/expenses"} {
		response := server.requestAs(t, server.token, http.MethodGet, path, "", "")
		if response.StatusCode != fiber.StatusOK {
			body, _ := io.ReadAll(response.Body)
			_ = response.Body.Close()
			t.Fatalf("%s status = %d with assets off, want 200; body = %s", path, response.StatusCode, body)
		}
		_ = response.Body.Close()
	}
}
