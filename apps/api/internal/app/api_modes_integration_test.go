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
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/receipts"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
)

// apiMode is one process shape of the three-module contract. In all-in-one
// mode every field points at the same Fiber app. In split mode identity,
// inventory and receipts are separate apps, and inventory and receipts resolve
// roles through the identity service's internal HTTP API, exactly as
// IDENTITY_MODE=http does in cmd/inventory and cmd/receipts.
type apiMode struct {
	identity  *modeServer
	inventory *modeServer
	receipts  *modeServer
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
		identity: server, inventory: server, receipts: server,
		token: server.token, noRole: server.noRoleToken,
	}
}

// newSplitIdentityProcess starts the identity service in its own Fiber app on
// a loopback listener. It returns the app, for role-administration requests in
// tests, and the HTTP client inventory and receipts use, exactly as
// IDENTITY_MODE=http wires them in production.
func newSplitIdentityProcess(t *testing.T, fixture *modeFixture) (*fiber.App, *identity.HTTPClient) {
	t.Helper()
	accessStore := identity.NewPostgresAccessStore(fixture.db)
	identityClient := identity.NewClient(accessStore)
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(fixture.db))
	if err != nil {
		t.Fatal(err)
	}
	identityApp := app.NewRouter(app.ModeIdentity, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		AccessStore:    accessStore,
		InventoryStore: inventory.NewPostgresStore(fixture.db, identityClient),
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

// newSplitAPIMode starts identity on a loopback listener and gives inventory
// and receipts an identity client that talks to it over HTTP. The three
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
	inventoryApp := app.NewRouter(app.ModeInventory, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		InventoryStore: inventory.NewPostgresStore(fixture.db, httpIdentity),
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		Authenticator:  authenticator,
		Version:        versioning.GetCurrentIdentity(),
	})
	receiptsApp := app.NewRouter(app.ModeReceipts, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:      fixture.db,
		ReceiptStore:  receipts.NewPostgresStore(fixture.db, httpIdentity),
		ObjectStore:   &modeObjectStore{objects: map[string][]byte{}},
		ReceiptMax:    1 << 20,
		Authenticator: authenticator,
		Version:       versioning.GetCurrentIdentity(),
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
		receipts:  &modeServer{app: receiptsApp, db: server.db, token: server.token, noRoleToken: server.noRoleToken, key: server.key},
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
	body := fmt.Sprintf(`{"code":%q,"name_fa":"انبار تست %s","type":"storage","zone_slug":"inventory_storage","class_slug":"perishable","storage_capability":"ambient"}`, code, code)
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
// movement writes with a ledger-derived balance, receipt create/read, and auth
// rejection all run against cmd/all and against identity, inventory and
// receipts as separate processes wired through IDENTITY_MODE=http.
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
					{name: "identity", server: mode.identity, path: "/api/v1/admin/users/roles"},
					{name: "inventory", server: mode.inventory, path: "/api/v1/items"},
					{name: "receipts", server: mode.receipts, path: "/api/v1/receipts"},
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

				assigned := mode.identity.request(t, http.MethodPut, "/api/v1/admin/users/mode-none/roles", `{"roles":["staff"]}`, "application/json")
				if assigned.StatusCode != fiber.StatusOK {
					body, _ := io.ReadAll(assigned.Body)
					_ = assigned.Body.Close()
					t.Fatalf("role assignment status = %d, body = %s", assigned.StatusCode, body)
				}
				_ = assigned.Body.Close()

				// Staff may read the catalog but not receipts. Both modules read
				// the same newly assigned role: in-process in cmd/all, over HTTP
				// in split mode.
				allowed := mode.inventory.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/items?page_size=1", "", "")
				_ = allowed.Body.Close()
				if allowed.StatusCode != fiber.StatusOK {
					t.Fatalf("staff inventory status = %d, want 200", allowed.StatusCode)
				}
				receiptsDenied := mode.receipts.requestAs(t, mode.noRole, http.MethodGet, "/api/v1/receipts", "", "")
				_ = receiptsDenied.Body.Close()
				if receiptsDenied.StatusCode != fiber.StatusForbidden {
					t.Fatalf("staff receipts status = %d, want 403", receiptsDenied.StatusCode)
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

			t.Run("creates and reads a receipt", func(t *testing.T) {
				created := mode.receipts.upload(t, receiptFields("api mode suite", "2500000"))
				if created.StatusCode != fiber.StatusCreated {
					contents, _ := io.ReadAll(created.Body)
					_ = created.Body.Close()
					t.Fatalf("create receipt status = %d, body = %s", created.StatusCode, contents)
				}
				receipt := decodeReceipt(t, created)
				if receipt.ID == "" || receipt.AmountMinorUnits != "25000000" {
					t.Fatalf("created receipt = %+v", receipt)
				}

				read := mode.receipts.request(t, http.MethodGet, "/api/v1/receipts/"+receipt.ID, "", "")
				if read.StatusCode != fiber.StatusOK {
					contents, _ := io.ReadAll(read.Body)
					_ = read.Body.Close()
					t.Fatalf("read receipt status = %d, body = %s", read.StatusCode, contents)
				}
				if got := decodeReceipt(t, read); got.ID != receipt.ID || got.UploaderName != "Mode Admin" {
					t.Fatalf("read receipt = %+v", got)
				}
			})
		})
	}
}
