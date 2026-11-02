package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/app"
	"github.com/manovaspace/fryto-ops/apps/api/internal/httpapi"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/versioning"
)

// newInventorySplitModeServer builds the fourth wiring: identity and inventory
// as two Fiber apps in one test process, talking over a real loopback listener.
// The inventory app resolves roles and display names through
// identity.HTTPClient, exactly as the split compose profile does.
func newInventorySplitModeServer(t *testing.T) *modeServer {
	t.Helper()
	fixture := newModeFixture(t)
	accessStore := identity.NewPostgresAccessStore(fixture.db)
	identityClient := identity.NewClient(accessStore)
	identityApp := app.NewRouter(app.ModeIdentity, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:    fixture.db,
		AccessStore: accessStore,
		Authenticator: identity.Authenticator{
			Verifier:   fixture.verifier,
			Repository: identity.Repository{Store: accessStore, Roles: identityClient},
			Evaluator:  fixture.evaluator,
		},
		IdentityInternalToken: splitInternalToken,
		Version:               versioning.GetCurrentIdentity(),
	})
	identityURL := startModeListener(t, identityApp)
	httpIdentity := identity.NewHTTPClient(identityURL, splitInternalToken, &http.Client{Timeout: 5 * time.Second})
	inventoryApp := app.NewRouter(app.ModeInventory, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, httpapi.RouteDependencies{
		Database:       fixture.db,
		InventoryStore: inventory.NewPostgresStore(fixture.db, httpIdentity),
		ObjectStore:    &modeObjectStore{objects: map[string][]byte{}},
		Authenticator: identity.Authenticator{
			Verifier:   fixture.verifier,
			Repository: identity.Repository{Roles: httpIdentity},
			Evaluator:  fixture.evaluator,
		},
		Version: versioning.GetCurrentIdentity(),
	})
	return &modeServer{app: inventoryApp, db: fixture.db, token: fixture.tokens["mode-admin"], noRoleToken: fixture.tokens["mode-none"], key: fixture.key}
}

// inventoryModeWirings lists the process shapes the inventory contract must
// satisfy: all-in-one, inventory alone with the in-process identity strategy,
// and inventory plus identity over HTTP.
func inventoryModeWirings() []modeWiring {
	return []modeWiring{
		{name: string(app.ModeAll), open: func(t *testing.T) *modeServer { return newModeServer(t, app.ModeAll) }},
		{name: string(app.ModeInventory), open: func(t *testing.T) *modeServer { return newModeServer(t, app.ModeInventory) }},
		{name: "inventory+identity-http", open: newInventorySplitModeServer},
	}
}

type inventoryPage[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

func decodeInventoryPage[T any](t *testing.T, response *http.Response) inventoryPage[T] {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var page inventoryPage[T]
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	return page
}

func (s *modeServer) jsonRequest(t *testing.T, method, path, body string) *http.Response {
	t.Helper()
	response := s.request(t, method, path, body, "application/json")
	return response
}

// inventoryFixture creates one active item at one active location through the
// same HTTP contract every mode serves, and returns their IDs.
func inventoryFixture(t *testing.T, server *modeServer, sku string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	categories := server.jsonRequest(t, http.MethodGet, "/api/v1/categories?page_size=100", "")
	if categories.StatusCode != fiber.StatusOK {
		contents, _ := io.ReadAll(categories.Body)
		_ = categories.Body.Close()
		t.Fatalf("list categories status = %d, body = %s", categories.StatusCode, contents)
	}
	categoryPage := decodeInventoryPage[models.Category](t, categories)
	if len(categoryPage.Items) == 0 {
		t.Fatal("no categories seeded")
	}
	locations := server.jsonRequest(t, http.MethodGet, "/api/v1/locations?page_size=100", "")
	if locations.StatusCode != fiber.StatusOK {
		contents, _ := io.ReadAll(locations.Body)
		_ = locations.Body.Close()
		t.Fatalf("list locations status = %d, body = %s", locations.StatusCode, contents)
	}
	locationPage := decodeInventoryPage[models.Location](t, locations)
	if len(locationPage.Items) == 0 {
		t.Fatal("no locations seeded")
	}
	body := fmt.Sprintf(`{"category_id":%q,"sku":%q,"name_fa":"کالای حالت","unit":"kg","min_threshold":0,"storage_requirement":"ambient"}`,
		categoryPage.Items[0].ID.String(), sku)
	created := server.jsonRequest(t, http.MethodPost, "/api/v1/items", body)
	if created.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(created.Body)
		_ = created.Body.Close()
		t.Fatalf("create item status = %d, body = %s", created.StatusCode, contents)
	}
	var item models.Item
	if err := json.NewDecoder(created.Body).Decode(&item); err != nil {
		_ = created.Body.Close()
		t.Fatal(err)
	}
	_ = created.Body.Close()
	return item.ID, locationPage.Items[0].ID
}

func movementBatchBody(requestID, action string, itemID, locationID uuid.UUID, quantity float64) string {
	return fmt.Sprintf(`{"request_id":%q,"action":%q,"entries":[{"item_id":%q,"location_id":%q,"quantity":%v}]}`,
		requestID, action, itemID.String(), locationID.String(), quantity)
}

func decodeBatch(t *testing.T, response *http.Response) models.MovementBatch {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var batch models.MovementBatch
	if err := json.NewDecoder(response.Body).Decode(&batch); err != nil {
		t.Fatal(err)
	}
	return batch
}

func inventoryBalance(t *testing.T, server *modeServer, itemID, locationID uuid.UUID) float64 {
	t.Helper()
	path := fmt.Sprintf("/api/v1/balances?item_id=%s&location_id=%s", itemID, locationID)
	response := server.jsonRequest(t, http.MethodGet, path, "")
	if response.StatusCode != fiber.StatusOK {
		contents, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		t.Fatalf("balance status = %d, body = %s", response.StatusCode, contents)
	}
	page := decodeInventoryPage[models.InventoryBalance](t, response)
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("balance page = %+v, want one item/location row", page)
	}
	return page.Items[0].CurrentStock
}

// TestInventoryContractRunsInEveryMode proves the inventory HTTP contract the
// split service owns: list items and locations, receive stock, retry a request
// idempotently, and read the ledger-derived balance.
func TestInventoryContractRunsInEveryMode(t *testing.T) {
	for _, wiring := range inventoryModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			server := wiring.open(t)
			itemID, locationID := inventoryFixture(t, server, "MODE-INV-"+strings.ToUpper(uuid.NewString()[:8]))

			items := server.jsonRequest(t, http.MethodGet, "/api/v1/items?q=MODE-INV&page_size=10", "")
			if items.StatusCode != fiber.StatusOK {
				t.Fatalf("list items status = %d", items.StatusCode)
			}
			itemPage := decodeInventoryPage[models.Item](t, items)
			if itemPage.Total != 1 || itemPage.Items[0].ID != itemID {
				t.Fatalf("item page = %+v, want created item", itemPage)
			}

			locations := server.jsonRequest(t, http.MethodGet, "/api/v1/locations?page_size=100", "")
			if locations.StatusCode != fiber.StatusOK {
				t.Fatalf("list locations status = %d", locations.StatusCode)
			}
			if page := decodeInventoryPage[models.Location](t, locations); page.Total == 0 {
				t.Fatal("location page is empty")
			}

			receiveID := uuid.NewString()
			received := server.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(receiveID, "receive", itemID, locationID, 10))
			if received.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(received.Body)
				_ = received.Body.Close()
				t.Fatalf("receive status = %d, body = %s", received.StatusCode, contents)
			}
			first := decodeBatch(t, received)
			if first.ID == uuid.Nil || len(first.Movements) != 1 || first.Movements[0].OperatorName != "Mode Admin" {
				t.Fatalf("receive batch = %+v", first)
			}
			if got := inventoryBalance(t, server, itemID, locationID); got != 10 {
				t.Fatalf("balance after receive = %v, want 10", got)
			}

			// The same request_id replays the original batch instead of writing
			// a second movement.
			replayed := server.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(receiveID, "receive", itemID, locationID, 10))
			if replayed.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(replayed.Body)
				_ = replayed.Body.Close()
				t.Fatalf("replay status = %d, body = %s", replayed.StatusCode, contents)
			}
			if again := decodeBatch(t, replayed); again.ID != first.ID || len(again.Movements) != 1 {
				t.Fatalf("replayed batch = %+v, want %s", again, first.ID)
			}
			if got := inventoryBalance(t, server, itemID, locationID); got != 10 {
				t.Fatalf("balance after replay = %v, want 10", got)
			}

			consumed := server.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "consume", itemID, locationID, 4))
			if consumed.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(consumed.Body)
				_ = consumed.Body.Close()
				t.Fatalf("consume status = %d, body = %s", consumed.StatusCode, contents)
			}
			_ = decodeBatch(t, consumed)
			if got := inventoryBalance(t, server, itemID, locationID); got != 6 {
				t.Fatalf("balance after consume = %v, want 6", got)
			}
		})
	}
}

// TestConcurrentInventoryMovementsDoNotOversellInEveryMode pins the stock race
// in every wiring: two consumes of four units against a balance of six may
// only commit one, and the ledger never goes negative.
func TestConcurrentInventoryMovementsDoNotOversellInEveryMode(t *testing.T) {
	for _, wiring := range inventoryModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			server := wiring.open(t)
			server.db.SetMaxOpenConns(4)
			itemID, locationID := inventoryFixture(t, server, "MODE-RACE-"+strings.ToUpper(uuid.NewString()[:8]))

			receive := server.jsonRequest(t, http.MethodPost, "/api/v1/movements/batches", movementBatchBody(uuid.NewString(), "receive", itemID, locationID, 6))
			if receive.StatusCode != fiber.StatusCreated {
				contents, _ := io.ReadAll(receive.Body)
				_ = receive.Body.Close()
				t.Fatalf("receive status = %d, body = %s", receive.StatusCode, contents)
			}
			_ = decodeBatch(t, receive)

			results := make(chan int, 2)
			var wait sync.WaitGroup
			for range []int{0, 1} {
				wait.Add(1)
				go func() {
					defer wait.Done()
					request := httptest.NewRequest(http.MethodPost, "/api/v1/movements/batches",
						strings.NewReader(movementBatchBody(uuid.NewString(), "consume", itemID, locationID, 4)))
					request.Header.Set("Content-Type", "application/json")
					request.Header.Set("Authorization", "Bearer "+server.token)
					response, err := server.app.Test(request, fiber.TestConfig{Timeout: 0})
					if err != nil {
						results <- 0
						return
					}
					_, _ = io.Copy(io.Discard, response.Body)
					_ = response.Body.Close()
					results <- response.StatusCode
				}()
			}
			wait.Wait()
			close(results)
			statuses := make([]int, 0, 2)
			for status := range results {
				statuses = append(statuses, status)
			}
			sort.Ints(statuses)
			if len(statuses) != 2 || statuses[0] != fiber.StatusCreated || statuses[1] != fiber.StatusConflict {
				t.Fatalf("concurrent statuses = %v, want [201 409]", statuses)
			}
			if got := inventoryBalance(t, server, itemID, locationID); got != 2 {
				t.Fatalf("balance after concurrent consumes = %v, want 2", got)
			}

			// The ledger itself never went below zero: two movements exist, one
			// receive and one consume.
			var count int
			if err := server.db.QueryRow(`SELECT count(*) FROM inventory.stock_movements WHERE item_id=$1`, itemID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("movement rows = %d, want 2", count)
			}
		})
	}
}

// TestInventoryModeDoesNotServeOtherModules proves the split entrypoint selects
// only inventory and item-logo routes.
func TestInventoryModeDoesNotServeOtherModules(t *testing.T) {
	server := newModeServer(t, app.ModeInventory)
	for _, path := range []string{"/api/v1/receipts", "/api/v1/admin/users/roles", "/api/v1/auth/session"} {
		response := server.request(t, http.MethodGet, path, "", "")
		_ = response.Body.Close()
		if response.StatusCode != fiber.StatusNotFound {
			t.Fatalf("%s status = %d, want 404 in inventory mode", path, response.StatusCode)
		}
	}
	health := server.request(t, http.MethodGet, "/healthz", "", "")
	_ = health.Body.Close()
	if health.StatusCode != fiber.StatusOK {
		t.Fatalf("health status = %d", health.StatusCode)
	}
	ready := server.request(t, http.MethodGet, "/readyz", "", "")
	_ = ready.Body.Close()
	if ready.StatusCode != fiber.StatusOK {
		t.Fatalf("readiness status = %d", ready.StatusCode)
	}
}
