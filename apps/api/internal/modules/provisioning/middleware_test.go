package provisioning

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type fakeProvisioned map[uuid.UUID]bool

func (f fakeProvisioned) Provisioned(_ context.Context, orgID uuid.UUID) (bool, error) {
	return f[orgID], nil
}

func TestRequireProvisionedRefusesUnprovisionedOrganization(t *testing.T) {
	unprovisioned := uuid.New()
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		orgID := unprovisioned
		if raw := c.Get("X-Test-Org"); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return fiber.NewError(fiber.StatusBadRequest, "bad test org")
			}
			orgID = parsed
		}
		c.SetContext(tenancy.WithOrg(c.Context(), orgID))
		return c.Next()
	})
	app.Get("/protected", RequireProvisioned(fakeProvisioned{config.DefaultOrganizationID: true}), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	response := doProvisioningRequest(t, app, "")
	if response.StatusCode != fiber.StatusForbidden {
		t.Fatalf("unprovisioned status = %d, want 403", response.StatusCode)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if body.Error != "org_not_provisioned" {
		t.Fatalf("body error = %q, want org_not_provisioned", body.Error)
	}

	fallback := doProvisioningRequest(t, app, config.DefaultOrganizationID.String())
	_ = fallback.Body.Close()
	if fallback.StatusCode != fiber.StatusNoContent {
		t.Fatalf("fallback organization status = %d, want 204", fallback.StatusCode)
	}
}

func TestRequireProvisionedIsPermissiveWithoutAPort(t *testing.T) {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(tenancy.WithOrg(c.Context(), uuid.New()))
		return c.Next()
	})
	app.Get("/protected", RequireProvisioned(nil), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	response := doProvisioningRequest(t, app, "")
	_ = response.Body.Close()
	if response.StatusCode != fiber.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
}

// TestRequireProvisionedAgainstTheMigrationSeed runs the real store against the
// migration seed: the fallback organization is provisioned and a random new one
// is not.
func TestRequireProvisionedAgainstTheMigrationSeed(t *testing.T) {
	_, store := openProvisioningStore(t)
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		orgID := uuid.New()
		if raw := c.Get("X-Test-Org"); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return fiber.NewError(fiber.StatusBadRequest, "bad test org")
			}
			orgID = parsed
		}
		c.SetContext(tenancy.WithOrg(c.Context(), orgID))
		return c.Next()
	})
	app.Get("/protected", RequireProvisioned(store), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	unprovisioned := doProvisioningRequest(t, app, "")
	if unprovisioned.StatusCode != fiber.StatusForbidden {
		t.Fatalf("unprovisioned status = %d, want 403", unprovisioned.StatusCode)
	}
	_ = unprovisioned.Body.Close()

	fallback := doProvisioningRequest(t, app, config.DefaultOrganizationID.String())
	_ = fallback.Body.Close()
	if fallback.StatusCode != fiber.StatusNoContent {
		t.Fatalf("fallback organization status = %d, want 204", fallback.StatusCode)
	}
}

func doProvisioningRequest(t *testing.T, app *fiber.App, orgID string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if orgID != "" {
		request.Header.Set("X-Test-Org", orgID)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}
