package app_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// TestLocationScopedRolesRestrictInventory is the F07 contract: a location
// scope narrows every list across locations and every write, while an
// organization-wide assignment keeps the old breadth. The same assertions run
// in the all-in-one and split wirings.
func TestLocationScopedRolesRestrictInventory(t *testing.T) {
	for _, wiring := range apiModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			mode := wiring.open(t)
			itemID := createScopedItem(t, mode.inventory)
			locationA := createModeLocation(t, mode.inventory, "SCOPE-A-"+uuid.NewString()[:8])
			locationB := createModeLocation(t, mode.inventory, "SCOPE-B-"+uuid.NewString()[:8])

			receive := func(token string, locationID uuid.UUID, quantity float64) *http.Response {
				t.Helper()
				body := movementBatchBody(uuid.NewString(), "receive", itemID, locationID, quantity)
				return mode.inventory.requestAs(t, token, http.MethodPost, "/api/v1/movements/batches", body, "application/json")
			}
			expectStatus := func(response *http.Response, want int, label string) {
				t.Helper()
				defer func() { _ = response.Body.Close() }()
				if response.StatusCode != want {
					contents, _ := io.ReadAll(response.Body)
					t.Fatalf("%s status = %d, want %d, body = %s", label, response.StatusCode, want, contents)
				}
			}

			expectStatus(receive(mode.token, locationA.ID, 10), fiber.StatusCreated, "admin receive at A")
			expectStatus(receive(mode.token, locationB.ID, 20), fiber.StatusCreated, "admin receive at B")
			expectStatus(mode.inventory.jsonRequest(t, http.MethodPut,
				fmt.Sprintf("/api/v1/items/%s/locations/%s/thresholds", itemID, locationA.ID),
				`{"min_threshold":1,"warn_threshold":2}`), fiber.StatusOK, "setting at A")
			expectStatus(mode.inventory.jsonRequest(t, http.MethodPut,
				fmt.Sprintf("/api/v1/items/%s/locations/%s/thresholds", itemID, locationB.ID),
				`{"min_threshold":2,"warn_threshold":3}`), fiber.StatusOK, "setting at B")

			staffToken := signModeToken(t, mode, "scoped-staff")
			assignScopedRole(t, mode, "scoped-staff", "staff", locationA.ID)

			// Staff scoped to A sees only A's balance and may move stock there.
			balances := mode.inventory.requestAs(t, staffToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?item_id=%s", itemID), "", "")
			balancePage := decodeModePage[models.InventoryBalance](t, balances, fiber.StatusOK, "scoped staff balances")
			if len(balancePage.Items) != 1 || balancePage.Items[0].LocationID != locationA.ID {
				t.Fatalf("scoped staff balances = %+v, want only %s", balancePage.Items, locationA.ID)
			}
			expectStatus(receive(staffToken, locationA.ID, 2), fiber.StatusCreated, "scoped staff receive at A")
			expectStatus(receive(staffToken, locationB.ID, 2), fiber.StatusForbidden, "scoped staff receive at B")
			transfer := fmt.Sprintf(`{"request_id":%q,"action":"transfer","entries":[{"item_id":%q,"from_location_id":%q,"to_location_id":%q,"quantity":1}]}`,
				uuid.NewString(), itemID, locationA.ID, locationB.ID)
			expectStatus(mode.inventory.requestAs(t, staffToken, http.MethodPost, "/api/v1/movements/batches", transfer, "application/json"),
				fiber.StatusForbidden, "scoped staff transfer A to B")

			// Location-scoped supervisor-equivalent custom role reads only A's ledger and thresholds
			// (the built-in supervisor template also holds site/org-scoped discrepancies.read).
			createRoleResp := mode.identity.request(t, http.MethodPost, "/api/v1/iam/roles",
				`{"key":"location_supervisor","name":"Location Supervisor","permissions":["inventory.catalog.read","inventory.balance.read","inventory.adjust","inventory.write","inventory.receive","movements.read.all"],"reason":"location test"}`,
				"application/json")
			expectStatus(createRoleResp, fiber.StatusCreated, "create location_supervisor role")
			supervisorToken := signModeToken(t, mode, "scoped-supervisor")
			assignScopedRole(t, mode, "scoped-supervisor", "location_supervisor", locationA.ID)
			expectStatus(receive(supervisorToken, locationA.ID, 1), fiber.StatusCreated, "scoped supervisor receive at A")
			supervisorBalances := mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?item_id=%s", itemID), "", "")
			supervisorBalancePage := decodeModePage[models.InventoryBalance](t, supervisorBalances, fiber.StatusOK, "scoped supervisor balances")
			if len(supervisorBalancePage.Items) != 1 || supervisorBalancePage.Items[0].LocationID != locationA.ID {
				t.Fatalf("scoped supervisor balances = %+v, want only %s", supervisorBalancePage.Items, locationA.ID)
			}
			expectStatus(mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?location_id=%s", locationB.ID), "", ""),
				fiber.StatusForbidden, "scoped supervisor balance at B")

			movements := mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/movements?item_id=%s", itemID), "", "")
			movementPage := decodeModePage[inventory.MovementOperation](t, movements, fiber.StatusOK, "scoped supervisor movements")
			if movementPage.Total == 0 {
				t.Fatal("scoped supervisor saw no movements at A")
			}
			for _, movement := range movementPage.Items {
				if movement.LocationID != locationA.ID && (movement.ToLocationID == nil || *movement.ToLocationID != locationA.ID) {
					t.Fatalf("scoped supervisor saw movement at %s, want only %s", movement.LocationID, locationA.ID)
				}
			}

			settings := mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/item-location-settings?item_id=%s", itemID), "", "")
			settingsPage := decodeModePage[models.ItemLocationSettings](t, settings, fiber.StatusOK, "scoped supervisor item-location settings")
			if len(settingsPage.Items) != 1 || settingsPage.Items[0].LocationID != locationA.ID {
				t.Fatalf("scoped supervisor settings = %+v, want only %s", settingsPage.Items, locationA.ID)
			}

			// An organization-wide staff assignment keeps write breadth across
			// locations, but whole-table balance reads still require
			// inventory.balance.read; a single location stays readable through
			// its inventory.write grant.
			orgToken := signModeToken(t, mode, "org-wide-staff")
			assignScopedRole(t, mode, "org-wide-staff", "staff", uuid.Nil)
			orgBalances := mode.inventory.requestAs(t, orgToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?item_id=%s&page_size=100", itemID), "", "")
			expectStatus(orgBalances, fiber.StatusForbidden, "org-wide staff whole-table balances")
			for _, locationID := range []uuid.UUID{locationA.ID, locationB.ID} {
				locationBalances := mode.inventory.requestAs(t, orgToken, http.MethodGet,
					fmt.Sprintf("/api/v1/balances?item_id=%s&location_id=%s", itemID, locationID), "", "")
				locationPage := decodeModePage[models.InventoryBalance](t, locationBalances, fiber.StatusOK, "org-wide staff location balances")
				if len(locationPage.Items) != 1 || locationPage.Items[0].LocationID != locationID {
					t.Fatalf("org-wide staff balances at %s = %+v, want only that location", locationID, locationPage.Items)
				}
			}

			// A location outside the organization is a 404, not a silent grant.
			body := fmt.Sprintf(`{"subject":"scoped-missing","role":"staff","scope":{"type":"location","id":%q}}`, uuid.NewString())
			expectStatus(mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", body, "application/json"),
				fiber.StatusNotFound, "assignment to an unknown location")
		})
	}
}

func decodeModePage[T any](t *testing.T, response *http.Response, want int, label string) inventoryPage[T] {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != want {
		contents, _ := io.ReadAll(response.Body)
		t.Fatalf("%s status = %d, want %d, body = %s", label, response.StatusCode, want, contents)
	}
	var page inventoryPage[T]
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	return page
}

func signModeToken(t *testing.T, mode *apiMode, subject string) string {
	t.Helper()
	raw, err := orbittoken.SignAccessToken(mode.identity.key, "test-key", subject, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assignScopedRole(t *testing.T, mode *apiMode, subject, role string, locationID uuid.UUID) {
	t.Helper()
	body := fmt.Sprintf(`{"subject":%q,"role":%q,"reason":"location test"}`, subject, role)
	if locationID != uuid.Nil {
		body = fmt.Sprintf(`{"subject":%q,"role":%q,"scope":{"type":"location","id":%q},"reason":"location test"}`, subject, role, locationID)
	}
	response := mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", body, "application/json")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(response.Body)
		t.Fatalf("assign %s to %s status = %d, body = %s", role, subject, response.StatusCode, contents)
	}
}

func createScopedItem(t *testing.T, server *modeServer) uuid.UUID {
	t.Helper()
	categories := server.jsonRequest(t, http.MethodGet, "/api/v1/categories?page_size=100", "")
	defer func() { _ = categories.Body.Close() }()
	if categories.StatusCode != fiber.StatusOK {
		contents, _ := io.ReadAll(categories.Body)
		t.Fatalf("list categories status = %d, body = %s", categories.StatusCode, contents)
	}
	var categoryPage struct {
		Items []models.Category `json:"items"`
	}
	if err := json.NewDecoder(categories.Body).Decode(&categoryPage); err != nil {
		t.Fatal(err)
	}
	if len(categoryPage.Items) == 0 {
		t.Fatal("no categories seeded")
	}
	body := fmt.Sprintf(`{"category_id":%q,"sku":%q,"name_fa":"کالای محدوده","unit":"kg","min_threshold":0,"storage_requirement":"ambient"}`,
		categoryPage.Items[0].ID.String(), "SCOPE-"+uuid.NewString()[:8])
	created := server.jsonRequest(t, http.MethodPost, "/api/v1/items", body)
	defer func() { _ = created.Body.Close() }()
	if created.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(created.Body)
		t.Fatalf("create item status = %d, body = %s", created.StatusCode, contents)
	}
	var item models.Item
	if err := json.NewDecoder(created.Body).Decode(&item); err != nil {
		t.Fatal(err)
	}
	return item.ID
}
