package inventory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

// Staff records movements but cannot read the balance table. Its flow needs
// the balance of the location it moves stock from, and nothing wider.
func TestBalancesReadAllowed(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatalf("new catalog: %v", err)
	}
	orgID := uuid.NewString()
	locationID := uuid.New()
	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "staff-user", []authorization.Assignment{
		{OrgID: orgID, Subject: "staff-user", RoleKey: string(identity.RoleStaff), Scope: identity.LocationScope(locationID.String())},
	})
	store.SetAssignments(orgID, "supervisor-user", []authorization.Assignment{
		{OrgID: orgID, Subject: "supervisor-user", RoleKey: string(identity.RoleSupervisor)},
	})
	store.SetAssignments(orgID, "admin-user", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin-user", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed.
	if balancesReadAllowed(context.Background(), &locationID) || balancesReadAllowed(context.Background(), nil) {
		t.Fatal("balancesReadAllowed(background) = true, want false")
	}

	cases := []struct {
		name     string
		subject  string
		location bool
		want     int
	}{
		{"staff, one location", "staff-user", true, http.StatusNoContent},
		{"staff, whole table", "staff-user", false, http.StatusForbidden},
		{"supervisor, one location", "supervisor-user", true, http.StatusNoContent},
		{"supervisor, whole table", "supervisor-user", false, http.StatusNoContent},
		{"admin, whole table", "admin-user", false, http.StatusNoContent},
		{"no role, one location", "none-user", true, http.StatusForbidden},
		{"no role, whole table", "none-user", false, http.StatusForbidden},
	}

	app := fiber.New()
	app.Get("/balances", func(c fiber.Ctx) error {
		subject := c.Query("subject")
		if subject != "" {
			c.SetContext(identity.WithAuthorization(c.Context(), authz, authorization.Principal{
				Subject: subject,
				OrgID:   orgID,
			}))
		}
		requested := (*uuid.UUID)(nil)
		if c.Query("location") == "1" {
			requested = &locationID
		}
		if balancesReadAllowed(c.Context(), requested) {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.SendStatus(fiber.StatusForbidden)
	})

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			url := "/balances?subject=" + test.subject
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
