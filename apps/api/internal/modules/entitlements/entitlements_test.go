package entitlements_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type fakeEntitlements map[entitlements.Module]bool

func (f fakeEntitlements) Enabled(_ context.Context, _ uuid.UUID, module entitlements.Module) (bool, error) {
	return f[module], nil
}

func TestParseModuleNamesValidModulesOnError(t *testing.T) {
	for _, raw := range []string{"inventory", " Finance ", "FINANCE"} {
		if _, err := entitlements.ParseModule(raw); err != nil {
			t.Fatalf("ParseModule(%q) error = %v", raw, err)
		}
	}
	_, err := entitlements.ParseModule("reports")
	if !errors.Is(err, entitlements.ErrUnknownModule) {
		t.Fatalf("ParseModule(reports) error = %v, want ErrUnknownModule", err)
	}
	if !strings.Contains(err.Error(), "valid modules: inventory, finance") {
		t.Fatalf("ParseModule(reports) error = %q, want the valid module list", err)
	}
}

func TestRequireModuleAnswersModuleNotEnabled(t *testing.T) {
	orgID := uuid.New()
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(tenancy.WithOrg(c.Context(), orgID))
		return c.Next()
	})
	app.Get("/inventory", entitlements.RequireModule(fakeEntitlements{entitlements.ModuleInventory: false}, entitlements.ModuleInventory), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	app.Get("/finance", entitlements.RequireModule(fakeEntitlements{entitlements.ModuleFinance: true}, entitlements.ModuleFinance), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	disabled := doRequest(t, app, "/inventory")
	if disabled.StatusCode != fiber.StatusForbidden {
		t.Fatalf("disabled status = %d, want 403", disabled.StatusCode)
	}
	var body struct {
		Error  string `json:"error"`
		Module string `json:"module"`
	}
	if err := json.NewDecoder(disabled.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	_ = disabled.Body.Close()
	if body.Error != "module_not_enabled" || body.Module != "inventory" {
		t.Fatalf("disabled body = %+v, want module_not_enabled inventory", body)
	}

	enabled := doRequest(t, app, "/finance")
	_ = enabled.Body.Close()
	if enabled.StatusCode != fiber.StatusNoContent {
		t.Fatalf("enabled status = %d, want 204", enabled.StatusCode)
	}
}

func TestRequireModuleRequiresResolvedOrganization(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/inventory", entitlements.RequireModule(nil, entitlements.ModuleInventory), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	response := doRequest(t, app, "/inventory")
	_ = response.Body.Close()
	if response.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.StatusCode)
	}
}

func TestEnabledNamesListsOnlyEnabledModules(t *testing.T) {
	orgID := uuid.New()
	names, err := entitlements.EnabledNames(context.Background(), fakeEntitlements{entitlements.ModuleFinance: true}, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "finance" {
		t.Fatalf("names = %v, want [finance]", names)
	}
	if names, err := entitlements.EnabledNames(context.Background(), nil, orgID); err != nil || len(names) != 0 {
		t.Fatalf("nil store names = %v, error = %v", names, err)
	}
}

func doRequest(t *testing.T, app *fiber.App, path string) *http.Response {
	t.Helper()
	response, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return response
}
