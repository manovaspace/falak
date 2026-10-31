package inventory

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Staff records movements but cannot read the balance table. Its flow needs
// the balance of the location it moves stock from, and nothing wider.
func TestBalancesReadAllowed(t *testing.T) {
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatalf("new evaluator: %v", err)
	}
	locationID := uuid.New()
	cases := []struct {
		name     string
		roles    []authorization.Role
		location bool
		want     int
	}{
		{"staff, one location", []authorization.Role{identity.RoleStaff}, true, http.StatusNoContent},
		{"staff, whole table", []authorization.Role{identity.RoleStaff}, false, http.StatusForbidden},
		{"supervisor, one location", []authorization.Role{identity.RoleSupervisor}, true, http.StatusNoContent},
		{"supervisor, whole table", []authorization.Role{identity.RoleSupervisor}, false, http.StatusNoContent},
		{"admin, whole table", []authorization.Role{identity.RoleAdmin}, false, http.StatusNoContent},
		{"no role, one location", nil, true, http.StatusForbidden},
		{"no role, whole table", nil, false, http.StatusForbidden},
	}

	app := fiber.New()
	app.Get("/balances", func(c *fiber.Ctx) error {
		role := c.Query("role")
		var roles []authorization.Role
		if role != "" {
			roles = []authorization.Role{authorization.Role(role)}
		}
		c.Locals("principal", identity.Principal{Roles: roles})
		c.Locals("evaluator", evaluator)
		requested := (*uuid.UUID)(nil)
		if c.Query("location") == "1" {
			requested = &locationID
		}
		if balancesReadAllowed(c, requested) {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.SendStatus(fiber.StatusForbidden)
	})

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			url := "/balances?role="
			if len(test.roles) > 0 {
				url += string(test.roles[0])
			}
			if test.location {
				url += "&location=1"
			}
			response, err := app.Test(httptest.NewRequest(http.MethodGet, url, nil))
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			if response.StatusCode != test.want {
				t.Fatalf("status = %d, want %d", response.StatusCode, test.want)
			}
		})
	}
}
