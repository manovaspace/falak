package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/mcp"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/ratelimit"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type parityConnChecker struct {
	statuses map[string]identity.MCPConnectionStatus
}

func (c *parityConnChecker) CheckConnection(_ context.Context, connID string) (identity.MCPConnectionStatus, error) {
	st, ok := c.statuses[connID]
	if !ok {
		return identity.MCPConnectionStatus{Active: false, RevokedReason: "not_found"}, nil
	}
	return st, nil
}

type parityEntitlementAdapter struct {
	store *entitlements.PostgresStore
}

func (a parityEntitlementAdapter) Enabled(ctx context.Context, orgID uuid.UUID, module string) (bool, error) {
	return a.store.Enabled(ctx, orgID, entitlements.Module(module))
}

func signParityDelegatedToken(t *testing.T, key *rsa.PrivateKey, subject string, orgID uuid.UUID, resource, connID string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, &orbittoken.AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    orbittoken.Issuer,
			Subject:   subject,
			Audience:  jwt.ClaimStrings{resource},
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		OrgID:        orgID.String(),
		ClientID:     "chatgpt-mcp",
		Scope:        identity.MCPScopeRead,
		ConnectionID: connID,
	})
	tok.Header["kid"] = "parity-key"
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign delegated token: %v", err)
	}
	return signed
}

func TestMCP8RoleScopeMaskingAndEntitlementParity(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}

	const resource = "https://mcp.falak.demo.manova.space/mcp"
	orgID := testutil.OrgID
	orgCtx := tenancy.WithOrg(context.Background(), orgID)

	entitlementsStore := entitlements.NewPostgresStore(db)
	provStore := provisioning.NewStore(db, []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModulePeople,
		entitlements.ModuleSales,
		entitlements.ModuleAssets,
	}, "pilot")
	if err := provStore.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	if err := entitlementsStore.Enable(context.Background(), orgID, entitlements.ModuleInventory, "test"); err != nil {
		t.Fatalf("enable inventory: %v", err)
	}
	if err := entitlementsStore.Enable(context.Background(), orgID, entitlements.ModuleFinance, "test"); err != nil {
		t.Fatalf("enable finance: %v", err)
	}
	if err := entitlementsStore.Enable(context.Background(), orgID, entitlements.ModuleAssets, "test"); err != nil {
		t.Fatalf("enable assets: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, orgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}

	accessStore := identity.NewPostgresAccessStore(db).WithLimits(entitlementsStore)
	identityClient := identity.NewClient(accessStore)
	structureStore := structure.NewPostgresStore(db)
	inventoryStore := inventory.NewPostgresStore(db, identityClient).WithLimits(entitlementsStore)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)
	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer

	partyStore := parties.NewPostgresStore(db).WithSites(modeStructureSites{port: sitePort})
	inventoryStore = inventoryStore.WithSuppliers(httpapi.NewSupplierDirectoryPort(partyStore))
	ratesStore := rates.NewPostgresStore(db)
	expenseStore := expenses.NewPostgresStore(db, identityClient).
		WithLimits(entitlementsStore).
		WithPartySync(partyStore).
		WithPartyReader(httpapi.NewPartyReaderPort(partyStore)).
		WithRates(httpapi.NewRatePort(ratesStore))
	peopleStore := people.NewStore(db).
		WithParties(app.NewPeoplePartyPort(partyStore)).
		WithFinance(app.NewPeopleFinanceLedger(expenseStore))

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"parity-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	remoteVerifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	internalVerifier := &mcp.InternalAccessVerifier{Base: remoteVerifier}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	usedPerms := &identity.PermissionRecorder{}

	deps := httpapi.RouteDependencies{
		Database:          db,
		ExpenseStore:      expenseStore,
		AccessStore:       accessStore,
		InventoryStore:    inventoryStore,
		ReceivePort:       httpapi.NewReceivePort(inventoryStore, entitlementsStore),
		People:            peopleStore,
		PeoplePayslips:    peopleStore,
		PeopleWorkLogs:    peopleStore,
		PeoplePaymentGate: expenses.NewPayslipGate(expenseStore),
		StructureStore:    structureStore,
		PartyStore:        partyStore,
		SalesStore:        sales.NewPostgresStore(db),
		AssetStore:        assets.NewPostgresStore(db),
		DiscrepancyStore:  discrepancies.NewPostgresStore(db),
		Entitlements:      entitlementsStore,
		Subscriptions:     entitlementsStore,
		RatesStore:        ratesStore,
		ObjectStore:       &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:        1 << 20,
		Membership:        testutil.ActiveMembers{},
		Authenticator: identity.Authenticator{
			Verifier: internalVerifier,
			Repository: identity.Repository{
				Store:    accessStore,
				MCPAudit: accessStore,
				Roles:    identityClient,
			},
			Authorizer:      authorizer,
			Evaluator:       evaluator,
			FallbackOrg:     orgID,
			Provisioning:    provStore,
			States:          identity.NewPostgresAccessStates(db),
			UsedPermissions: usedPerms,
		},
		Version: versioning.GetCurrentIdentity(),
	}
	apiRouter := app.NewRouter(app.ModeAll, app.RouterConfig{Context: context.Background(), BodyLimit: 2 << 20}, deps)

	connChecker := &parityConnChecker{statuses: map[string]identity.MCPConnectionStatus{}}
	mcpSrv := &mcp.Server{
		Config: mcp.ServerConfig{
			ResourceURL:   resource,
			AuthIssuerURL: "https://auth.falak.demo.manova.space",
			ServerVersion: "1.0.0",
			UserClientRPM: 200,
			IPRPM:         500,
			CallTimeout:   10 * time.Second,
		},
		Authorizer: identity.MCPAuthorizer{
			Verifier:          remoteVerifier,
			ExpectedResource:  resource,
			ConnectionChecker: connChecker,
			Provisioning:      provStore,
			States:            identity.NewPostgresAccessStates(db),
			Modules:           parityEntitlementAdapter{store: entitlementsStore},
			Authorizer:        authorizer,
			Store:             accessStore,
			Settings:          accessStore,
		},
		Dispatcher: &mcp.InternalDispatcher{
			App:               apiRouter,
			Verifier:          internalVerifier,
			TenantURLTemplate: "https://{slug}.falak.demo.manova.space",
			TenantSlug: func(ctx context.Context, oid uuid.UUID) (string, error) {
				org, err := provStore.GetOrg(ctx, oid)
				if err != nil {
					return "", err
				}
				return org.Slug, nil
			},
		},
		Audit:   accessStore,
		Limiter: ratelimit.NewMemoryLimiter(),
	}
	mcpApp := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	mcpSrv.Register(mcpApp)

	// Setup Sites, Locations, and Roles.
	siteA, err := structureStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("DefaultSite: %v", err)
	}
	siteB, err := structureStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "سایت ب", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("CreateSite B: %v", err)
	}

	users := []struct {
		subject string
		roles   []identity.CreateRoleAssignmentInput
	}{
		{"u-dev", []identity.CreateRoleAssignmentInput{{Subject: "u-dev", Role: "developer", ActorSubject: "seed"}}},
		{"u-owner", []identity.CreateRoleAssignmentInput{{Subject: "u-owner", Role: "owner", ActorSubject: "seed"}}},
		{"u-admin", []identity.CreateRoleAssignmentInput{{Subject: "u-admin", Role: "admin", ActorSubject: "seed"}}},
		{
			"u-sitemgr",
			[]identity.CreateRoleAssignmentInput{
				{Subject: "u-sitemgr", Role: "site_manager", ScopeType: "site", ScopeID: siteA.ID.String(), ActorSubject: "seed"},
				{Subject: "u-sitemgr", Role: "mcp_user", ActorSubject: "seed"},
			},
		},
		{
			"u-accountant",
			[]identity.CreateRoleAssignmentInput{
				{Subject: "u-accountant", Role: "accountant", ActorSubject: "seed"},
				{Subject: "u-accountant", Role: "mcp_user", ActorSubject: "seed"},
			},
		},
		{
			"u-cashier",
			[]identity.CreateRoleAssignmentInput{
				{Subject: "u-cashier", Role: "cashier", ScopeType: "site", ScopeID: siteA.ID.String(), ActorSubject: "seed"},
				{Subject: "u-cashier", Role: "mcp_user", ActorSubject: "seed"},
			},
		},
		{"u-nomcp", []identity.CreateRoleAssignmentInput{{Subject: "u-nomcp", Role: "cashier", ActorSubject: "seed"}}},
	}

	tokens := map[string]string{}
	for _, u := range users {
		if err := accessStore.TouchSubject(orgCtx, u.subject); err != nil {
			t.Fatal(err)
		}
		for _, g := range u.roles {
			if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, g); err != nil {
				t.Fatalf("grant %s -> %s: %v", u.subject, g.Role, err)
			}
		}
		connID := "conn-" + u.subject
		connChecker.statuses[connID] = identity.MCPConnectionStatus{
			Active: true, UserID: u.subject, OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{identity.MCPScopeRead},
		}
		tokens[u.subject] = signParityDelegatedToken(t, key, u.subject, orgID, resource, connID)
	}

	ownerHTTP := &modeServer{app: apiRouter, db: db, token: testutilToken(t, key, "parity-key", "u-owner", orgID), key: key}

	// Create Locations L1 (Site A) and L2 (Site B) via API.
	createLoc := func(site uuid.UUID, code string) string {
		t.Helper()
		resp := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/locations", `{"site_id":"`+site.String()+`","code":"`+code+`","name_fa":"انبار `+code+`","type":"storage","zone_slug":"inventory_storage","class_slug":"perishable","storage_capability":"ambient"}`)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create location %s: %d", code, resp.StatusCode)
		}
		var loc struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&loc)
		return loc.ID
	}
	locL1 := createLoc(siteA.ID, "PARL1")
	locL2 := createLoc(siteB.ID, "PARL2")

	// Assign location-scoped Supervisor and Staff, plus org-scoped Supervisor for catalog item masking check.
	for _, su := range []struct {
		sub, role, scopeType, scopeID string
	}{
		{"u-supervisor", "supervisor", "location", locL1},
		{"u-staff", "staff", "location", locL1},
		{"u-supervisor-org", "supervisor", "", ""},
	} {
		if err := accessStore.TouchSubject(orgCtx, su.sub); err != nil {
			t.Fatal(err)
		}
		if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
			Subject: su.sub, Role: su.role, ScopeType: su.scopeType, ScopeID: su.scopeID, ActorSubject: "seed",
		}); err != nil {
			t.Fatalf("grant %s: %v", su.sub, err)
		}
		if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
			Subject: su.sub, Role: "mcp_user", ActorSubject: "seed",
		}); err != nil {
			t.Fatalf("grant mcp_user %s: %v", su.sub, err)
		}
		connID := "conn-" + su.sub
		connChecker.statuses[connID] = identity.MCPConnectionStatus{
			Active: true, UserID: su.sub, OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource, Scopes: []string{identity.MCPScopeRead},
		}
		tokens[su.sub] = signParityDelegatedToken(t, key, su.sub, orgID, resource, connID)
	}

	// Seed Supplier Party (with NationalCode) + Item + MoneyAccounts (Site A/B) + Entries (owner + cashier).
	natCode := "0012345678"
	partyResp := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/parties", `{"display_name":"تامین‌کننده تست","kind":"person","national_code":"`+natCode+`","roles":[{"role":"supplier"}]}`)
	if partyResp.StatusCode != http.StatusCreated {
		t.Fatalf("create party: %d", partyResp.StatusCode)
	}
	var party struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(partyResp.Body).Decode(&party)

	cfgRes := ownerHTTP.jsonRequest(t, http.MethodPut, "/api/v1/inventory/field-config", `{"fields":[{"key":"unit_cost","label":"Unit Cost","type":"number"},{"key":"sku_note","label":"SKU Note","type":"string"}]}`)
	if cfgRes.StatusCode != http.StatusOK {
		t.Fatalf("save inventory field-config: %d", cfgRes.StatusCode)
	}
	catsResp := ownerHTTP.jsonRequest(t, http.MethodGet, "/api/v1/categories?page_size=1", "")
	var cats struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	_ = json.NewDecoder(catsResp.Body).Decode(&cats)
	itemResp := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/items", `{"category_id":"`+cats.Items[0].ID+`","sku":"PAR-ITEM-1","name_fa":"کالای تست","unit":"kg","min_threshold":0,"storage_requirement":"ambient","extras":{"unit_cost":55000,"sku_note":"grade-a"}}`)
	if itemResp.StatusCode != http.StatusCreated {
		t.Fatalf("create item: %d", itemResp.StatusCode)
	}
	var item struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(itemResp.Body).Decode(&item)

	// Receive stock into L1 as owner and L2 as owner, then consume in L1 as staff.
	itemUUID := uuid.MustParse(item.ID)
	l1UUID := uuid.MustParse(locL1)
	l2UUID := uuid.MustParse(locL2)
	recvL1 := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", `{"request_id":"`+uuid.NewString()+`","action":"receive","entries":[{"item_id":"`+item.ID+`","location_id":"`+locL1+`","quantity":10,"unit_cost":55000}]}`)
	if recvL1.StatusCode != http.StatusCreated {
		t.Fatalf("receive L1: %d", recvL1.StatusCode)
	}
	recvL2 := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "receive", itemUUID, l2UUID, 5))
	if recvL2.StatusCode != http.StatusCreated {
		t.Fatalf("receive L2: %d", recvL2.StatusCode)
	}
	staffHTTP := &modeServer{app: apiRouter, db: db, token: testutilToken(t, key, "parity-key", "u-staff", orgID), key: key}
	adjustL1 := staffHTTP.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "consume", itemUUID, l1UUID, 2))
	if adjustL1.StatusCode != http.StatusCreated {
		t.Fatalf("staff consume L1: %d", adjustL1.StatusCode)
	}

	// Expense categories & money accounts.
	catResp := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"خرید تست","name_en":"Parity Test","nature":"operating","standard_category_code":"rent"}`)
	if catResp.StatusCode != http.StatusCreated {
		var rawErr bytes.Buffer
		_, _ = rawErr.ReadFrom(catResp.Body)
		t.Fatalf("create category: %d (%s)", catResp.StatusCode, rawErr.String())
	}
	var cat struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(catResp.Body).Decode(&cat)

	accRespA := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/money-accounts", `{"label":"صندوق سایت الف","kind":"cash_box","site_id":"`+siteA.ID.String()+`"}`)
	if accRespA.StatusCode != http.StatusCreated {
		t.Fatalf("create money account A: %d", accRespA.StatusCode)
	}
	accRespB := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/money-accounts", `{"label":"صندوق سایت ب","kind":"cash_box","site_id":"`+siteB.ID.String()+`"}`)
	if accRespB.StatusCode != http.StatusCreated {
		t.Fatalf("create money account B: %d", accRespB.StatusCode)
	}

	// Owner entry in Site A and Cashier own entry in Site A.
	eOwnerResp := ownerHTTP.jsonRequest(t, http.MethodPost, "/api/v1/entries", `{"type":"out","title":"خرید مالک","category_id":"`+cat.ID+`","amount":"100000","site_id":"`+siteA.ID.String()+`","counterparty_party_id":"`+party.ID+`","incurred_at":"2026-12-01","status":"unpaid"}`)
	if eOwnerResp.StatusCode != http.StatusCreated {
		t.Fatalf("create owner entry: %d", eOwnerResp.StatusCode)
	}
	var eOwner struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(eOwnerResp.Body).Decode(&eOwner)

	cashierHTTP := &modeServer{app: apiRouter, db: db, token: testutilToken(t, key, "parity-key", "u-cashier", orgID), key: key}
	eCashierResp := cashierHTTP.jsonRequest(t, http.MethodPost, "/api/v1/entries", `{"type":"out","title":"خرید صندوقدار","category_id":"`+cat.ID+`","amount":"50000","site_id":"`+siteA.ID.String()+`","counterparty_party_id":"`+party.ID+`","incurred_at":"2026-12-01","status":"unpaid"}`)
	if eCashierResp.StatusCode != http.StatusCreated {
		t.Fatalf("create cashier entry: %d", eCashierResp.StatusCode)
	}

	callMCP := func(user, tool string, args map[string]any) (int, *mcp.ToolCallResult, string) {
		t.Helper()
		payload := map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  map[string]any{"name": tool, "arguments": args},
		}
		rawReq, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(rawReq))
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+tokens[user])
		req.Header.Set(fiber.HeaderContentType, "application/json")
		resp, err := mcpApp.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatalf("mcpApp.Test(%s): %v", tool, err)
		}
		var bodyBytes bytes.Buffer
		_, _ = bodyBytes.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return resp.StatusCode, nil, bodyBytes.String()
		}
		var rpc struct {
			Result *mcp.ToolCallResult `json:"result"`
		}
		_ = json.Unmarshal(bodyBytes.Bytes(), &rpc)
		return resp.StatusCode, rpc.Result, bodyBytes.String()
	}

	// 1. Public /api/v1 rejects delegated MCP token (`aud` isolation).
	pubReq := httptest.NewRequest(http.MethodGet, "/api/v1/entries", nil)
	pubReq.Header.Set(fiber.HeaderAuthorization, "Bearer "+tokens["u-owner"])
	pubResp, _ := apiRouter.Test(pubReq)
	if pubResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("public /api/v1 accepted delegated token: %d", pubResp.StatusCode)
	}

	// 2. Owner / Admin / Developer succeed on ALL 13 tools.
	allTools := []struct {
		name string
		args map[string]any
	}{
		{"whoami", map[string]any{}},
		{"cash_position", map[string]any{"unit": "TOMAN"}},
		{"list_money_accounts", map[string]any{}},
		{"unpaid_purchases", map[string]any{}},
		{"search_entries", map[string]any{}},
		{"supplier_balances", map[string]any{}},
		{"list_finance_categories", map[string]any{}},
		{"totals_summary", map[string]any{"group_by": "category", "unit": "TOMAN"}},
		{"profit_and_loss", map[string]any{"unit": "TOMAN"}},
		{"stock_levels", map[string]any{}},
		{"list_items", map[string]any{}},
		{"recent_movements", map[string]any{"include_summary": true}},
		{"find_party", map[string]any{"party_id": party.ID}},
		{"list_sites", map[string]any{}},
		{"list_locations", map[string]any{}},
		{"sales_day_closes", map[string]any{}},
		{"list_expense_drafts", map[string]any{}},
		{"discrepancies", map[string]any{}},
		{"assets", map[string]any{}},
	}
	for _, roleUser := range []string{"u-dev", "u-owner", "u-admin"} {
		for _, tc := range allTools {
			st, res, raw := callMCP(roleUser, tc.name, tc.args)
			if st != http.StatusOK || res == nil || res.IsError {
				t.Fatalf("%s tool %s failed: st=%d raw=%s", roleUser, tc.name, st, raw)
			}
		}
	}

	// Verify owner sees unmasked party national_code AND unmasked item cost.
	_, partyRes, rawParty := callMCP("u-owner", "find_party", map[string]any{"party_id": party.ID})
	if partyRes == nil || partyRes.IsError || !strings.Contains(rawParty, natCode) {
		t.Fatalf("owner should see unmasked national_code, got %s", rawParty)
	}
	_, itemRes, rawItem := callMCP("u-owner", "list_items", map[string]any{"item_id": item.ID})
	if itemRes == nil || itemRes.IsError || !strings.Contains(rawItem, "55000") {
		t.Fatalf("owner should see unmasked default_unit_cost_minor_units, got %s", rawItem)
	}

	// 3. Site manager (Site A + mcp_user): Site A money-accounts/entries work, Site B denied with scope; reports.read denied; party_sensitive masked.
	_, smSiteA, rawSMA := callMCP("u-sitemgr", "search_entries", map[string]any{"site_id": siteA.ID.String()})
	if smSiteA == nil || smSiteA.IsError {
		t.Fatalf("site_manager Site A search_entries failed: %s", rawSMA)
	}
	_, smSiteB, rawSMB := callMCP("u-sitemgr", "search_entries", map[string]any{"site_id": siteB.ID.String()})
	if smSiteB == nil || !smSiteB.IsError || !strings.Contains(rawSMB, "scope") {
		t.Fatalf("site_manager Site B expected scope error, got %s", rawSMB)
	}
	_, smReports, rawSMRep := callMCP("u-sitemgr", "cash_position", map[string]any{})
	if smReports == nil || !smReports.IsError || !strings.Contains(rawSMRep, "reports.read") {
		t.Fatalf("site_manager expected reports.read denial on cash_position, got %s", rawSMRep)
	}
	_, smParty, rawSMParty := callMCP("u-sitemgr", "find_party", map[string]any{"party_id": party.ID})
	if smParty == nil || smParty.IsError || strings.Contains(rawSMParty, natCode) {
		t.Fatalf("site_manager must NOT see unmasked national_code %s: %s", natCode, rawSMParty)
	}

	// 4. Accountant: reports + lookup allowed; party detail & inventory denied.
	_, accLookup, _ := callMCP("u-accountant", "find_party", map[string]any{"q": "تامین"})
	_, accDetail, _ := callMCP("u-accountant", "find_party", map[string]any{"party_id": party.ID})
	_, accStock, _ := callMCP("u-accountant", "stock_levels", map[string]any{})
	if accLookup == nil || accLookup.IsError || accDetail == nil || !accDetail.IsError || accStock == nil || !accStock.IsError {
		t.Fatalf("accountant parity mismatch: lookupErr=%v detailErr=%v stockErr=%v", accLookup.IsError, accDetail.IsError, accStock.IsError)
	}

	// 5. Cashier (.own Site A + mcp_user): sees own entry only, 404 on owner's entry, denied on reports & current-accounts detail.
	_, cashEntries, rawCashEntries := callMCP("u-cashier", "search_entries", map[string]any{})
	if cashEntries == nil || cashEntries.IsError || strings.Contains(rawCashEntries, "خرید مالک") || !strings.Contains(rawCashEntries, "خرید صندوقدار") {
		t.Fatalf("cashier search_entries .own mismatch: %s", rawCashEntries)
	}
	_, cashOther, rawCashOther := callMCP("u-cashier", "search_entries", map[string]any{"entry_id": eOwner.ID})
	if cashOther == nil || !cashOther.IsError || !strings.Contains(rawCashOther, "not_found") {
		t.Fatalf("cashier reading owner entry expected not_found, got %s", rawCashOther)
	}
	_, cashPnl, _ := callMCP("u-cashier", "profit_and_loss", map[string]any{})
	_, cashBalOwn, _ := callMCP("u-cashier", "supplier_balances", map[string]any{})
	_, cashBalDetail, _ := callMCP("u-cashier", "supplier_balances", map[string]any{"party_id": party.ID})
	_, cashSites, rawCashSites := callMCP("u-cashier", "list_sites", map[string]any{})
	_, cashDayClosesA, _ := callMCP("u-cashier", "sales_day_closes", map[string]any{"site_id": siteA.ID.String()})
	_, cashDayClosesB, _ := callMCP("u-cashier", "sales_day_closes", map[string]any{"site_id": siteB.ID.String()})
	_, cashDrafts, _ := callMCP("u-cashier", "list_expense_drafts", map[string]any{})
	_, cashDisc, _ := callMCP("u-cashier", "discrepancies", map[string]any{})
	_, cashAssets, _ := callMCP("u-cashier", "assets", map[string]any{})
	if !cashPnl.IsError || cashBalOwn.IsError || !cashBalDetail.IsError || cashSites.IsError || !strings.Contains(rawCashSites, siteA.ID.String()) || strings.Contains(rawCashSites, siteB.ID.String()) || cashDayClosesA.IsError || !cashDayClosesB.IsError || cashDrafts.IsError || !cashDisc.IsError || !cashAssets.IsError {
		t.Fatalf("cashier parity mismatch: pnlErr=%v balOwnErr=%v balDetailErr=%v sites=%s dcA=%v dcB=%v drafts=%v disc=%v assets=%v", cashPnl.IsError, cashBalOwn.IsError, cashBalDetail.IsError, rawCashSites, cashDayClosesA.IsError, cashDayClosesB.IsError, cashDrafts.IsError, cashDisc.IsError, cashAssets.IsError)
	}

	// 6. Supervisor (L1) & Staff (L1): inventory L1 ok, L2 denied, list_locations & list_items scoped to L1, finance denied.
	for _, invUser := range []string{"u-supervisor", "u-staff"} {
		_, stockL1, rawSL1 := callMCP(invUser, "stock_levels", map[string]any{"location_id": locL1})
		_, stockL2, rawSL2 := callMCP(invUser, "stock_levels", map[string]any{"location_id": locL2})
		_, locsRes, rawLocs := callMCP(invUser, "list_locations", map[string]any{})
		_, itemsRes, rawItems := callMCP(invUser, "list_items", map[string]any{"item_id": item.ID})
		_, movL2, _ := callMCP(invUser, "recent_movements", map[string]any{"location_id": locL2})
		_, finDenied, _ := callMCP(invUser, "cash_position", map[string]any{})
		if stockL1.IsError || !stockL2.IsError || locsRes.IsError || !strings.Contains(rawLocs, locL1) || strings.Contains(rawLocs, locL2) || itemsRes.IsError || strings.Contains(rawItems, "55000") || !movL2.IsError || !finDenied.IsError {
			t.Fatalf("%s parity mismatch: l1Err=%v (%s) l2Err=%v (%s) locs=%s items=%s movL2Err=%v finErr=%v", invUser, stockL1.IsError, rawSL1, stockL2.IsError, rawSL2, rawLocs, rawItems, movL2.IsError, finDenied.IsError)
		}
	}
	_, supOrgItem, rawSupOrgItem := callMCP("u-supervisor-org", "list_items", map[string]any{"item_id": item.ID})
	if supOrgItem.IsError || strings.Contains(rawSupOrgItem, "55000") || !strings.Contains(rawSupOrgItem, "grade-a") {
		t.Fatalf("org supervisor list_items masking mismatch: err=%v raw=%s", supOrgItem.IsError, rawSupOrgItem)
	}
	// Staff recent_movements includes own CONSUME movement in L1 and excludes owner's RECEIVE.
	_, staffMov, rawStaffMov := callMCP("u-staff", "recent_movements", map[string]any{"location_id": locL1})
	if staffMov.IsError || !strings.Contains(rawStaffMov, "CONSUME") || strings.Contains(rawStaffMov, "RECEIVE") {
		t.Fatalf("staff recent_movements expected own consume movement: %s", rawStaffMov)
	}

	// 7. Missing settings.mcp.use & live revocation.
	_, noMCPRes, rawNoMCP := callMCP("u-nomcp", "whoami", map[string]any{})
	if !noMCPRes.IsError || !strings.Contains(rawNoMCP, "settings.mcp.use") {
		t.Fatalf("u-nomcp expected settings.mcp.use refusal, got %s", rawNoMCP)
	}
	connChecker.statuses["conn-u-admin"] = identity.MCPConnectionStatus{Active: false, RevokedReason: "user_revoked"}
	revokedStatus, _, _ := callMCP("u-admin", "whoami", map[string]any{})
	if revokedStatus != http.StatusUnauthorized {
		t.Fatalf("revoked connection status = %d, want 401", revokedStatus)
	}

	// 7b. Controlled MCP write gating: mcp:write scope -> org writes_enabled -> org ceiling -> wizard draft + idempotency + 409 conflict.
	_, readOnlyWriteRes, rawReadOnlyWrite := callMCP("u-owner", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-1",
		"unit":            "TOMAN",
		"amount":          50000,
		"title":           "Parity coffee",
	})
	if !readOnlyWriteRes.IsError || !strings.Contains(rawReadOnlyWrite, "insufficient_scope") {
		t.Fatalf("expected insufficient_scope with mcp:read token, got %s", rawReadOnlyWrite)
	}
	connChecker.statuses["conn-u-owner"] = identity.MCPConnectionStatus{
		Active: true, UserID: "u-owner", OrgID: orgID.String(), ClientID: "chatgpt-mcp", Resource: resource,
		Scopes: []string{identity.MCPScopeRead, identity.MCPScopeWrite},
	}
	writeTokObj := jwt.NewWithClaims(jwt.SigningMethodRS256, &orbittoken.AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    orbittoken.Issuer,
			Subject:   "u-owner",
			Audience:  jwt.ClaimStrings{resource},
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		OrgID:        orgID.String(),
		ClientID:     "chatgpt-mcp",
		Scope:        identity.MCPScopeRead + " " + identity.MCPScopeWrite,
		ConnectionID: "conn-u-owner",
	})
	writeTokObj.Header["kid"] = "parity-key"
	writeTok, err := writeTokObj.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	tokens["u-owner-write"] = writeTok
	_, disabledWriteRes, rawDisabledWrite := callMCP("u-owner-write", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-1",
		"unit":            "TOMAN",
		"amount":          50000,
		"title":           "Parity coffee",
	})
	if !disabledWriteRes.IsError || !strings.Contains(rawDisabledWrite, "mcp_writes_disabled") {
		t.Fatalf("expected mcp_writes_disabled before org enablement, got %s", rawDisabledWrite)
	}
	enableResp := ownerHTTP.jsonRequest(t, http.MethodPut, "/api/v1/iam/mcp-settings", `{"writes_enabled":true,"max_write_amount_minor_units":1000000}`)
	if enableResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /api/v1/iam/mcp-settings = %d", enableResp.StatusCode)
	}
	_, overCapRes, rawOverCap := callMCP("u-owner-write", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-over",
		"unit":            "TOMAN",
		"amount":          200000,
		"title":           "Over ceiling",
	})
	if !overCapRes.IsError || !strings.Contains(rawOverCap, "amount_limit_exceeded") {
		t.Fatalf("expected amount_limit_exceeded, got %s", rawOverCap)
	}
	_, createdDraftRes, rawCreatedDraft := callMCP("u-owner-write", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-1",
		"unit":            "TOMAN",
		"amount":          50000,
		"title":           "Parity coffee",
	})
	if createdDraftRes.IsError {
		t.Fatalf("create_expense_draft failed: %s", rawCreatedDraft)
	}
	createdDraft, ok := createdDraftRes.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("create_expense_draft structuredContent = %#v", createdDraftRes.StructuredContent)
	}
	createdData, ok := createdDraft["data"].(map[string]any)
	if !ok {
		t.Fatalf("create_expense_draft data = %#v", createdDraft["data"])
	}
	confirmationURL, _ := createdData["confirmation_url"].(string)
	if !strings.Contains(confirmationURL, "/finance/expenses?action=expense&draft=") {
		t.Fatalf("confirmation_url = %q, want expense draft deep link", confirmationURL)
	}
	// Exact idempotent replay succeeds.
	_, replayRes, rawReplay := callMCP("u-owner-write", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-1",
		"unit":            "TOMAN",
		"amount":          50000,
		"title":           "Parity coffee",
	})
	if replayRes.IsError {
		t.Fatalf("idempotent replay failed: %s", rawReplay)
	}
	// Conflicting payload with same idempotency_key returns conflict.
	_, conflictRes, rawConflict := callMCP("u-owner-write", "create_expense_draft", map[string]any{
		"idempotency_key": "parity-draft-1",
		"unit":            "TOMAN",
		"amount":          60000,
		"title":           "Changed amount",
	})
	if !conflictRes.IsError || !strings.Contains(rawConflict, "conflict") {
		t.Fatalf("expected conflict on mismatched replay, got %s", rawConflict)
	}

	// 7b. #1403 aggregation, uniform filtering, summaries, and pagination metadata against Postgres.
	if status, _, raw := callMCP("u-owner", "spend_by_party", map[string]any{"type": "out", "party_role": "supplier", "sort_by": "total_desc", "limit": 3}); status != http.StatusOK || !strings.Contains(raw, `"items"`) {
		t.Fatalf("owner spend_by_party = (%d, %s)", status, raw)
	}
	if status, mgrSpend, raw := callMCP("u-sitemgr", "spend_by_party", map[string]any{"type": "out", "party_role": "supplier", "limit": 3}); status != http.StatusOK || mgrSpend.IsError {
		t.Fatalf("site_manager spend_by_party should succeed via finance.entries.read, got (%d, %s)", status, raw)
	}
	if status, totRes, raw := callMCP("u-owner", "totals_summary", map[string]any{"group_by": "party", "type": "out", "sort_by": "total_desc", "limit": 5}); status != http.StatusOK || totRes.IsError || !strings.Contains(raw, `"groups"`) {
		t.Fatalf("totals_summary(group_by=party) = (%d, %s)", status, raw)
	}
	if status, upRes, raw := callMCP("u-owner", "unpaid_purchases", map[string]any{}); status != http.StatusOK || upRes.IsError || !strings.Contains(raw, `"pagination"`) {
		t.Fatalf("unpaid_purchases pagination = (%d, %s)", status, raw)
	}
	if status, seRes, raw := callMCP("u-owner", "search_entries", map[string]any{"party_role": "supplier"}); status != http.StatusOK || seRes.IsError || !strings.Contains(raw, `"pagination"`) {
		t.Fatalf("search_entries(party_role=supplier) = (%d, %s)", status, raw)
	}
	if status, chRes, raw := callMCP("u-owner", "cheques", map[string]any{"mode": "summary"}); status != http.StatusOK || chRes.IsError || !strings.Contains(raw, `"by_direction"`) {
		t.Fatalf("cheques(mode=summary) = (%d, %s)", status, raw)
	}
	if status, stRes, raw := callMCP("u-owner", "stock_levels", map[string]any{"mode": "summary"}); status != http.StatusOK || stRes.IsError {
		t.Fatalf("stock_levels(mode=summary) = (%d, %s)", status, raw)
	}
	if status, asRes, raw := callMCP("u-owner", "assets", map[string]any{"mode": "summary"}); status != http.StatusOK || asRes.IsError || !strings.Contains(raw, `"by_status"`) {
		t.Fatalf("assets(mode=summary) = (%d, %s)", status, raw)
	}
	if status, discRes, raw := callMCP("u-owner", "discrepancies", map[string]any{"from": "2026-01-01", "to": "2026-12-31"}); status != http.StatusOK || discRes.IsError {
		t.Fatalf("discrepancies(from/to) = (%d, %s)", status, raw)
	}

	// 8. Disabled finance module blocks finance tools while inventory still succeeds.
	if err := entitlementsStore.Disable(context.Background(), orgID, entitlements.ModuleFinance, "test"); err != nil {
		t.Fatal(err)
	}
	_, finOff, rawFinOff := callMCP("u-owner", "cash_position", map[string]any{})
	_, invStillOn, _ := callMCP("u-owner", "stock_levels", map[string]any{})
	if !finOff.IsError || !strings.Contains(rawFinOff, "module_not_enabled") || invStillOn.IsError {
		t.Fatalf("disabled finance mismatch: finOff=%s invErr=%v", rawFinOff, invStillOn.IsError)
	}

	// 9. Verify append-only mcp_audit captured allowed & denied rows for the org.
	entries, total, err := accessStore.ListMCPAuditEntries(orgCtx, identity.MCPAuditQuery{PageSize: 50})
	if err != nil || total == 0 || len(entries) == 0 {
		t.Fatalf("ListMCPAuditEntries = (%d, %v), want non-empty audit trail", total, err)
	}
	var sawAllowed, sawDenied bool
	for _, e := range entries {
		if e.Decision == identity.MCPAuditDecisionAllowed {
			sawAllowed = true
		}
		if e.Decision == identity.MCPAuditDecisionDenied {
			sawDenied = true
		}
	}
	if !sawAllowed || !sawDenied {
		t.Fatalf("audit expected both allowed and denied entries: allowed=%v denied=%v", sawAllowed, sawDenied)
	}
}

func testutilToken(t *testing.T, key *rsa.PrivateKey, kid, subject string, orgID uuid.UUID) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(key, kid, subject, orgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
