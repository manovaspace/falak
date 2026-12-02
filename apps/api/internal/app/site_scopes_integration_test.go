package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestSiteScopedRolesRestrictInventory verifies ADR-089 site scope containment:
// a supervisor assigned at site A can read balances and move stock across
// every location in site A, is denied on site B's locations, and assigning a
// site from another organization is refused with 404 site_not_found. Runs in
// both all-in-one and split wirings.
func TestSiteScopedRolesRestrictInventory(t *testing.T) {
	for _, wiring := range apiModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			mode := wiring.open(t)
			ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
			siteStore := structure.NewPostgresStore(mode.identity.db)

			siteA, err := siteStore.DefaultSite(ctx)
			if err != nil {
				t.Fatalf("read default site: %v", err)
			}
			siteB, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{
				Name: "سایت دوم " + uuid.NewString()[:8],
				Type: structure.SiteBranch,
			})
			if err != nil {
				t.Fatalf("create site B: %v", err)
			}

			// Create a site belonging to another organization to verify cross-org refusal.
			otherOrgID := uuid.MustParse("00000000-0000-4000-8000-000000000099")
			otherSite, err := siteStore.CreateSite(tenancy.WithOrg(context.Background(), otherOrgID), structure.CreateSiteInput{
				Name: "سایت سازمان دیگر " + uuid.NewString()[:8],
				Type: structure.SiteBranch,
			})
			if err != nil {
				t.Fatalf("create other-org site: %v", err)
			}

			itemID := createScopedItem(t, mode.inventory)
			locA1 := createModeLocationAtSite(t, mode.inventory, siteA.ID, "SITEA1-"+uuid.NewString()[:6])
			locA2 := createModeLocationAtSite(t, mode.inventory, siteA.ID, "SITEA2-"+uuid.NewString()[:6])
			locB1 := createModeLocationAtSite(t, mode.inventory, siteB.ID, "SITEB1-"+uuid.NewString()[:6])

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

			expectStatus(receive(mode.token, locA1.ID, 10), fiber.StatusCreated, "admin receive at A1")
			expectStatus(receive(mode.token, locA2.ID, 15), fiber.StatusCreated, "admin receive at A2")
			expectStatus(receive(mode.token, locB1.ID, 20), fiber.StatusCreated, "admin receive at B1")

			supervisorToken := signModeToken(t, mode, "site-supervisor")
			assignRoleAtSite(t, mode, "site-supervisor", "supervisor", siteA.ID)

			// Supervisor scoped to site A sees both A1 and A2 balances, never B1.
			balances := mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?item_id=%s&page_size=100", itemID), "", "")
			balancePage := decodeModePage[models.InventoryBalance](t, balances, fiber.StatusOK, "site supervisor balances")
			seen := map[uuid.UUID]bool{}
			for _, balance := range balancePage.Items {
				seen[balance.LocationID] = true
			}
			if !seen[locA1.ID] || !seen[locA2.ID] || seen[locB1.ID] {
				t.Fatalf("site supervisor balances = %+v, want A1 and A2 only", balancePage.Items)
			}

			// Supervisor scoped to site A can receive and transfer within site A.
			expectStatus(receive(supervisorToken, locA1.ID, 3), fiber.StatusCreated, "site supervisor receive at A1")
			expectStatus(receive(supervisorToken, locA2.ID, 4), fiber.StatusCreated, "site supervisor receive at A2")
			transferWithinA := fmt.Sprintf(`{"request_id":%q,"action":"transfer","entries":[{"item_id":%q,"from_location_id":%q,"to_location_id":%q,"quantity":2}]}`,
				uuid.NewString(), itemID, locA1.ID, locA2.ID)
			expectStatus(mode.inventory.requestAs(t, supervisorToken, http.MethodPost, "/api/v1/movements/batches", transferWithinA, "application/json"),
				fiber.StatusCreated, "site supervisor transfer A1 to A2")

			// Supervisor scoped to site A is refused on site B locations.
			expectStatus(mode.inventory.requestAs(t, supervisorToken, http.MethodGet,
				fmt.Sprintf("/api/v1/balances?location_id=%s", locB1.ID), "", ""),
				fiber.StatusForbidden, "site supervisor balance at B1")
			expectStatus(receive(supervisorToken, locB1.ID, 2), fiber.StatusForbidden, "site supervisor receive at B1")
			transferToB := fmt.Sprintf(`{"request_id":%q,"action":"transfer","entries":[{"item_id":%q,"from_location_id":%q,"to_location_id":%q,"quantity":1}]}`,
				uuid.NewString(), itemID, locA1.ID, locB1.ID)
			expectStatus(mode.inventory.requestAs(t, supervisorToken, http.MethodPost, "/api/v1/movements/batches", transferToB, "application/json"),
				fiber.StatusForbidden, "site supervisor transfer A1 to B1")

			// Assigning a site from another organization is refused with 404 site_not_found.
			otherOrgBody := fmt.Sprintf(`{"subject":"site-cross-org","role":"supervisor","scope":{"type":"site","id":%q}}`, otherSite.ID)
			expectStatus(mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", otherOrgBody, "application/json"),
				fiber.StatusNotFound, "assignment to other org site")

			// Assigning an org-only role at site scope is refused with 400 invalid_scope.
			orgOnlyBody := fmt.Sprintf(`{"subject":"site-admin-refused","role":"admin","scope":{"type":"site","id":%q}}`, siteA.ID)
			expectStatus(mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", orgOnlyBody, "application/json"),
				fiber.StatusBadRequest, "org-only role at site scope")
		})
	}
}

func assignRoleAtSite(t *testing.T, mode *apiMode, subject, role string, siteID uuid.UUID) {
	t.Helper()
	body := fmt.Sprintf(`{"subject":%q,"role":%q,"scope":{"type":"site","id":%q},"reason":"site test"}`, subject, role, siteID)
	response := mode.identity.request(t, http.MethodPost, "/api/v1/iam/assignments", body, "application/json")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusCreated {
		contents, _ := io.ReadAll(response.Body)
		t.Fatalf("assign %s at site %s status = %d, body = %s", role, siteID, response.StatusCode, contents)
	}
}

func createModeLocationAtSite(t *testing.T, server *modeServer, siteID uuid.UUID, code string) models.Location {
	t.Helper()
	body := fmt.Sprintf(`{"site_id":%q,"code":%q,"name_fa":"انبار تست %s","type":"storage","zone_slug":"inventory_storage","class_slug":"perishable","storage_capability":"ambient"}`, siteID.String(), code, code)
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
	return location
}
