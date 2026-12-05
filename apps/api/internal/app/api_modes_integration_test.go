package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/testutil"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// apiMode is one process shape of the three-module contract. In all-in-one
// mode every field points at the same Fiber app. In split mode identity,
// inventory and expenses are separate apps, and inventory and expenses resolve
// roles through the identity service's internal HTTP API, exactly as
// IDENTITY_MODE=http does in cmd/inventory and cmd/expenses.
type apiMode struct {
	identity  *modeServer
	inventory *modeServer
	expenses  *modeServer
	token     string
	noRole    string
}

type apiModeWiring struct {
	name string
	open func(*testing.T) *apiMode
}

func apiModeWirings() []apiModeWiring {
	return []apiModeWiring{
		{name: "all-in-one", open: newAllAPIMode},
		{name: "split", open: newSplitAPIMode},
	}
}

func newAllAPIMode(t *testing.T) *apiMode {
	t.Helper()
	server := newModeServer(t, app.ModeAll)
	return &apiMode{
		identity: server, inventory: server, expenses: server,
		token: server.token, noRole: server.noRoleToken,
	}
}

// newSplitIdentityProcess starts the identity service in its own Fiber app on
// a loopback listener. It returns the app, for role-administration requests in
// tests, and the HTTP client inventory and expenses use, exactly as
// IDENTITY_MODE=http wires them in production.
func newSplitIdentityProcess(t *testing.T, fixture *modeFixture) (*fiber.App, *identity.HTTPClient) {
	t.Helper()
	accessStore := identity.NewPostgresAccessStore(fixture.db)
	identityClient := identity.NewClient(accessStore)
	structureStore := structure.NewPostgresStore(fixture.db)
	inventoryStore := inventory.NewPostgresStore(fixture.db, identityClient)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)
	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(fixture.db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer
	identityApp := app.NewRouter(app.ModeIdentity, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		AccessStore:    accessStore,
		InventoryStore: inventoryStore,
		StructureStore: structureStore,
		Membership:     testutil.ActiveMembers{},
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    fixture.verifier,
			Repository:  identity.Repository{Store: accessStore, Roles: identityClient},
			Authorizer:  authorizer,
			Evaluator:   fixture.evaluator,
		},
		IdentityInternalToken: splitInternalToken,
		Version:               versioning.GetCurrentIdentity(),
	})
	identityURL := startModeListener(t, identityApp)
	return identityApp, identity.NewHTTPClient(identityURL, splitInternalToken, &http.Client{Timeout: 5 * time.Second})
}

type modeStructureSites struct{ port structure.Port }

func (a modeStructureSites) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.port.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a modeStructureSites) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.port.SiteExists(ctx, id)
}

// newSplitAPIMode starts identity on a loopback listener and gives inventory
// and expenses an identity client that talks to it over HTTP. The three
// routers share one test database, mirroring three services sharing one
// PostgreSQL instance.
func newSplitAPIMode(t *testing.T) *apiMode {
	t.Helper()
	fixture := newModeFixture(t)
	identityApp, httpIdentity := newSplitIdentityProcess(t, fixture)
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    fixture.verifier,
		Repository:  identity.Repository{Roles: httpIdentity},
		Authorizer:  httpIdentity,
		Evaluator:   fixture.evaluator,
	}
	inventoryStore := inventory.NewPostgresStore(fixture.db, httpIdentity)
	sitePort := structure.NewPort(structure.NewPostgresStore(fixture.db), inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	// The inventory process wires the supplier directory as app.Run does.
	inventoryStore = inventoryStore.WithSuppliers(httpapi.NewSupplierDirectoryPort(parties.NewPostgresStore(fixture.db)))
	inventoryApp := app.NewRouter(app.ModeInventory, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		InventoryStore: inventoryStore,
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		Authenticator:  authenticator,
		Version:        versioning.GetCurrentIdentity(),
	})
	expensesApp := app.NewRouter(app.ModeExpenses, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		ExpenseStore:   expenses.NewPostgresStore(fixture.db, httpIdentity).WithPartySync(parties.NewPostgresStore(fixture.db)).WithRates(httpapi.NewRatePort(rates.NewPostgresStore(fixture.db))),
		StructureStore: structure.NewPostgresStore(fixture.db),
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:     1 << 20,
		Authenticator:  authenticator,
		Version:        versioning.GetCurrentIdentity(),
	})
	server := &modeServer{
		db:          fixture.db,
		token:       fixture.tokens["mode-admin"],
		noRoleToken: fixture.tokens["mode-none"],
		key:         fixture.key,
	}
	return &apiMode{
		identity:  &modeServer{app: identityApp, db: server.db, token: server.token, noRoleToken: server.noRoleToken, key: server.key},
		inventory: &modeServer{app: inventoryApp, db: server.db, token: server.token, noRoleToken: server.noRoleToken, key: server.key},
		expenses:  &modeServer{app: expensesApp, db: server.db, token: server.token, noRoleToken: server.noRoleToken, key: server.key},
		token:     server.token,
		noRole:    server.noRoleToken,
	}
}

// requestWithoutAuthorization sends a request with no Authorization header at
// all. The fixtures' request helper always sets a bearer header, so this is the
// only way to exercise the missing-token branch.
func (s *modeServer) requestWithoutAuthorization(t *testing.T, method, path string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	response, err := s.app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

// createModeLocation creates one storage location through the HTTP contract
// and returns the stored row. Codes are unique per test because the schema
// makes them unique.
func createModeLocation(t *testing.T, server *modeServer, code string) models.Location {
	t.Helper()
	site, err := structure.NewPostgresStore(server.db).DefaultSite(tenancy.WithOrg(context.Background(), testutil.OrgID))
	if err != nil {
		t.Fatalf("read default site: %v", err)
	}
	body := fmt.Sprintf(`{"site_id":%q,"code":%q,"name_fa":"انبار تست %s","type":"storage","zone_slug":"inventory_storage","class_slug":"perishable","storage_capability":"ambient"}`, site.ID.String(), code, code)
	created := server.jsonRequest(t, http.MethodPost, "/api/v1/locations", body)
	if created.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(created.Body)
		_ = created.Body.Close()
		t.Fatalf("create location status = %d, body = %s", created.StatusCode, contents)
	}
	defer func() { _ = created.Body.Close() }()
	var location models.Location
	if err := json.NewDecoder(created.Body).Decode(&location); err != nil {
		t.Fatal(err)
	}
	if location.ID == uuid.Nil || location.Code != strings.ToUpper(code) {
		t.Fatalf("created location = %+v", location)
	}
	return location
}

// TestAPIContractRunsInAllAndSplitModes is the cross-module safety net for the
// API's process shapes: role assignment and permission checks, catalog and
// movement writes with a ledger-derived balance, expense create/read, and auth
// rejection all run against cmd/all and against identity, inventory and
// expenses as separate processes wired through IDENTITY_MODE=http.
func TestAPIContractRunsInAllAndSplitModes(t *testing.T) {
	for _, wiring := range apiModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			mode := wiring.open(t)

			t.Run("rejects missing and invalid tokens", func(t *testing.T) {
				for _, endpoint := range []struct {
					name   string
					server *modeServer
					path   string
				}{
					{name: "identity", server: mode.identity, path: "/api/v1/iam/roles"},
					{name: "inventory", server: mode.inventory, path: "/api/v1/items"},
					{name: "expenses", server: mode.expenses, path: "/api/v1/expenses"},
				} {
					t.Run(endpoint.name, func(t *testing.T) {
						missing := endpoint.server.requestWithoutAuthorization(t, http.MethodGet, endpoint.path)
						_ = missing.Body.Close()
						if missing.StatusCode != fiber.StatusUnauthorized {
							t.Fatalf("missing token status = %d, want 401", missing.StatusCode)
						}
						invalid := endpoint.server.requestAs(t, "not-an-access-token", http.MethodGet, endpoint.path, "", "")
						_ = invalid.Body.Close()
						if invalid.StatusCode != fiber.StatusUnauthorized {
							t.Fatalf("invalid token status = %d, want 401", invalid.StatusCode)
						}
					})
				}
			})

			t.Run("assigns a role and enforces permissions", func(t *testing.T) {
				// A verified Orbit account with no Falak role is refused by the
				// modules, not by authentication.
				denied := mode.inventory.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/items?page_size=1", "", "")
				_ = denied.Body.Close()
				if denied.StatusCode != fiber.StatusForbidden {
					t.Fatalf("unassigned inventory status = %d, want 403", denied.StatusCode)
				}

				assigned := mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", `{"subject":"mode-none","role":"staff"}`, "application/json")
				if assigned.StatusCode != fiber.StatusCreated {
					body, _ := io.ReadAll(assigned.Body)
					_ = assigned.Body.Close()
					t.Fatalf("role assignment status = %d, body = %s", assigned.StatusCode, body)
				}
				_ = assigned.Body.Close()

				// Staff may read the catalog but not expenses. Both modules read
				// the same newly assigned role: in-process in cmd/all, over HTTP
				// in split mode.
				allowed := mode.inventory.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/items?page_size=1", "", "")
				_ = allowed.Body.Close()
				if allowed.StatusCode != fiber.StatusOK {
					t.Fatalf("staff inventory status = %d, want 200", allowed.StatusCode)
				}
				expensesDenied := mode.expenses.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/expenses", "", "")
				_ = expensesDenied.Body.Close()
				if expensesDenied.StatusCode != fiber.StatusForbidden {
					t.Fatalf("staff expenses status = %d, want 403", expensesDenied.StatusCode)
				}
			})

			t.Run("creates inventory and returns the ledger balance", func(t *testing.T) {
				itemID, _ := inventoryFixture(t, mode.inventory, "MODE-API-"+strings.ToUpper(uuid.NewString()[:8]))
				location := createModeLocation(t, mode.inventory, "MODELOC"+strings.ToUpper(uuid.NewString()[:8]))

				received := mode.inventory.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "receive", itemID, location.ID, 7))
				if received.StatusCode != fiber.StatusCreated {
					contents, _ := io.ReadAll(received.Body)
					_ = received.Body.Close()
					t.Fatalf("receive status = %d, body = %s", received.StatusCode, contents)
				}
				batch := decodeBatch(t, received)
				if batch.ID == uuid.Nil || len(batch.Movements) != 1 || batch.Movements[0].OperatorName != "Mode Admin" {
					t.Fatalf("receive batch = %+v", batch)
				}
				if got := inventoryBalance(t, mode.inventory, itemID, location.ID); got != 7 {
					t.Fatalf("balance after receive = %v, want 7", got)
				}

				consumed := mode.inventory.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "consume", itemID, location.ID, 3))
				if consumed.StatusCode != fiber.StatusCreated {
					contents, _ := io.ReadAll(consumed.Body)
					_ = consumed.Body.Close()
					t.Fatalf("consume status = %d, body = %s", consumed.StatusCode, contents)
				}
				_ = decodeBatch(t, consumed)
				if got := inventoryBalance(t, mode.inventory, itemID, location.ID); got != 4 {
					t.Fatalf("balance after consume = %v, want 4", got)
				}
			})

			t.Run("creates and reads an expense", func(t *testing.T) {
				created := mode.expenses.upload(t, expenseFields("api mode suite", "2500000"))
				if created.StatusCode != fiber.StatusCreated {
					contents, _ := io.ReadAll(created.Body)
					_ = created.Body.Close()
					t.Fatalf("create expense status = %d, body = %s", created.StatusCode, contents)
				}
				expense := decodeExpense(t, created)
				if expense.ID == "" || expense.AmountMinorUnits != "25000000" {
					t.Fatalf("created expense = %+v", expense)
				}

				read := mode.expenses.request(t, http.MethodGet, "/api/v1/expenses/"+expense.ID, "", "")
				if read.StatusCode != fiber.StatusOK {
					contents, _ := io.ReadAll(read.Body)
					_ = read.Body.Close()
					t.Fatalf("read expense status = %d, body = %s", read.StatusCode, contents)
				}
				if got := decodeExpense(t, read); got.ID != expense.ID || got.UploaderName != "Mode Admin" {
					t.Fatalf("read expense = %+v", got)
				}
			})

			t.Run("returns consistent capabilities manifest and X-Capabilities-Version across processes", func(t *testing.T) {
				readCaps := func(tok string) (string, map[string]any, string) {
					t.Helper()
					resp := mode.identity.requestAs(t, tok, http.MethodGet, "/api/v1/me/capabilities", "", "")
					body, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					if resp.StatusCode != fiber.StatusOK {
						t.Fatalf("GET /api/v1/me/capabilities status = %d, body = %s", resp.StatusCode, string(body))
					}
					var decoded struct {
						OrgID       string         `json:"org_id"`
						Version     string         `json:"version"`
						Permissions map[string]any `json:"permissions"`
					}
					if err := json.Unmarshal(body, &decoded); err != nil {
						t.Fatal(err)
					}
					return decoded.Version, decoded.Permissions, resp.Header.Get(identity.CapabilitiesVersionHeader)
				}

				adminVer, _, adminHdr := readCaps(mode.token)
				noRoleVer, noRolePerms, noRoleHdr := readCaps(mode.noRole)
				if adminVer == "" || adminHdr != adminVer {
					t.Fatalf("admin capabilities version/header = %q / %q", adminVer, adminHdr)
				}
				if noRoleVer == "" || noRoleHdr != noRoleVer {
					t.Fatalf("staff capabilities version/header = %q / %q", noRoleVer, noRoleHdr)
				}
				if _, ok := noRolePerms[string(identity.PermInventoryCatalogRead)]; !ok {
					t.Fatalf("expected %s in staff manifest", identity.PermInventoryCatalogRead)
				}

				// Both inventory and expenses (in-process or over /internal/identity/v1/capabilities)
				// must carry the same X-Capabilities-Version header, including on 403 responses.
				invResp := mode.inventory.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/items?page_size=1", "", "")
				_ = invResp.Body.Close()
				if invResp.StatusCode != fiber.StatusOK {
					t.Fatalf("inventory status = %d, want 200", invResp.StatusCode)
				}
				if got := invResp.Header.Get(identity.CapabilitiesVersionHeader); got != noRoleVer {
					t.Fatalf("inventory %s = %q, want %q", identity.CapabilitiesVersionHeader, got, noRoleVer)
				}

				expResp := mode.expenses.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/expenses", "", "")
				_ = expResp.Body.Close()
				if expResp.StatusCode != fiber.StatusForbidden {
					t.Fatalf("expenses status = %d, want 403", expResp.StatusCode)
				}
				if got := expResp.Header.Get(identity.CapabilitiesVersionHeader); got != noRoleVer {
					t.Fatalf("expenses 403 %s = %q, want %q", identity.CapabilitiesVersionHeader, got, noRoleVer)
				}

				// Granting mode-none an accountant role bumps mode-none's version across all
				// services while leaving mode-admin's version untouched.
				assigned := mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", `{"subject":"mode-none","role":"accountant","reason":"grant accountant for capabilities check"}`, "application/json")
				_ = assigned.Body.Close()
				if assigned.StatusCode != fiber.StatusCreated {
					t.Fatalf("assign accountant status = %d, want 201", assigned.StatusCode)
				}

				updatedVer, _, _ := readCaps(mode.noRole)
				if updatedVer == noRoleVer {
					t.Fatalf("expected version bump after assignment, stayed %q", updatedVer)
				}
				adminAfterVer, _, _ := readCaps(mode.token)
				if adminAfterVer != adminVer {
					t.Fatalf("admin version changed unexpectedly: %q -> %q", adminVer, adminAfterVer)
				}
				expAfter := mode.expenses.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/expenses", "", "")
				_ = expAfter.Body.Close()
				if expAfter.StatusCode != fiber.StatusOK {
					t.Fatalf("expenses after accountant grant status = %d, want 200", expAfter.StatusCode)
				}
				if got := expAfter.Header.Get(identity.CapabilitiesVersionHeader); got != updatedVer {
					t.Fatalf("expenses after grant %s = %q, want %q", identity.CapabilitiesVersionHeader, got, updatedVer)
				}
			})
		})
	}
}
