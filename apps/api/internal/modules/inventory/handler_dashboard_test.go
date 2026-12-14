package inventory

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

// The dashboard shows every operator's work only with movements.read.all, and
// stock severity only with inventory.balance.read. A scoped caller without a
// subject or authorization context fails closed instead of falling through to
// all operators.
func TestDashboardScope(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatalf("new catalog: %v", err)
	}
	orgID := uuid.NewString()
	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "staff-subject", []authorization.Assignment{
		{OrgID: orgID, Subject: "staff-subject", RoleKey: string(identity.RoleStaff)},
	})
	store.SetAssignments(orgID, "supervisor-subject", []authorization.Assignment{
		{OrgID: orgID, Subject: "supervisor-subject", RoleKey: string(identity.RoleSupervisor)},
	})
	store.SetAssignments(orgID, "admin-subject", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin-subject", RoleKey: string(identity.RoleAdmin)},
	})
	store.SetAssignments(orgID, "developer-subject", []authorization.Assignment{
		{OrgID: orgID, Subject: "developer-subject", RoleKey: string(identity.RoleDeveloper)},
	})
	authz := authorization.NewRBAC(catalog, store)

	if _, err := dashboardScope(context.Background()); err == nil {
		t.Fatal("dashboardScope(background) = nil error, want forbidden")
	}

	const subject = "staff-subject"
	cases := []struct {
		name           string
		role           authorization.Role
		subject        string
		wantOperatorID string
		wantSeverity   bool
		wantStatus     int
	}{
		{"staff", identity.RoleStaff, subject, subject, false, http.StatusOK},
		{"supervisor", identity.RoleSupervisor, "supervisor-subject", "", true, http.StatusOK},
		{"admin", identity.RoleAdmin, "admin-subject", "", true, http.StatusOK},
		{"developer", identity.RoleDeveloper, "developer-subject", "", true, http.StatusOK},
		{"no role", "", "no-role-subject", "no-role-subject", false, http.StatusOK},
		{"staff without subject", identity.RoleStaff, "", "", false, http.StatusForbidden},
	}

	app := newErrorEnvelopeApp()
	app.Get("/dashboard", func(c fiber.Ctx) error {
		subject := c.Query("subject")
		c.SetContext(identity.WithAuthorization(c.Context(), authz, authorization.Principal{
			Subject: subject,
			OrgID:   orgID,
		}))
		scope, err := dashboardScope(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{
			"operator_id":      scope.OperatorID,
			"include_severity": scope.IncludeSeverity,
		})
	})

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			requestURL := "/dashboard?subject=" + url.QueryEscape(test.subject)
			if test.role != "" {
				requestURL += "&role=" + url.QueryEscape(string(test.role))
			}
			response, err := app.Test(httptest.NewRequest(http.MethodGet, requestURL, nil))
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			if response.StatusCode != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, test.wantStatus)
			}
			if test.wantStatus != http.StatusOK {
				return
			}
			var body struct {
				OperatorID      string `json:"operator_id"`
				IncludeSeverity bool   `json:"include_severity"`
			}
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.OperatorID != test.wantOperatorID || body.IncludeSeverity != test.wantSeverity {
				t.Fatalf("scope = %+v, want operator_id %q and include_severity %t", body, test.wantOperatorID, test.wantSeverity)
			}
		})
	}
}
