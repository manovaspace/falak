package inventory

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// The dashboard shows every operator's work only with movements.read.all, and
// stock severity only with inventory.balance.read. A scoped caller without a
// subject fails closed instead of falling through to all operators.
func TestDashboardScope(t *testing.T) {
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatalf("new evaluator: %v", err)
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
		{"supervisor", identity.RoleSupervisor, subject, "", true, http.StatusOK},
		{"admin", identity.RoleAdmin, subject, "", true, http.StatusOK},
		{"developer", identity.RoleDeveloper, subject, "", true, http.StatusOK},
		{"no role", "", subject, subject, false, http.StatusOK},
		{"staff without subject", identity.RoleStaff, "", "", false, http.StatusForbidden},
	}

	app := newErrorEnvelopeApp()
	app.Get("/dashboard", func(c fiber.Ctx) error {
		var roles []authorization.Role
		if role := c.Query("role"); role != "" {
			roles = []authorization.Role{authorization.Role(role)}
		}
		c.Locals("principal", identity.Principal{Subject: c.Query("subject"), Roles: roles})
		c.Locals("evaluator", evaluator)
		scope, err := dashboardScope(c)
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
