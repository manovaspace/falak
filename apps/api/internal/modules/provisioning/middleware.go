package provisioning

import (
	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// RequireProvisioned refuses a request for an organization that has no
// provisioning row. It runs after tenancy.RequireOrg and before any
// entitlement or permission check, so an unprovisioned organization answers
// 403 org_not_provisioned rather than "insufficient permission" (ADR-045 D11).
//
// A nil port is permissive and exists for route contract tests that do not
// exercise provisioning.
func RequireProvisioned(port ProvisionedPort) fiber.Handler {
	return func(c fiber.Ctx) error {
		if port == nil {
			return c.Next()
		}
		orgID, ok := tenancy.OrgFrom(c.Context())
		if !ok {
			return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
		}
		provisioned, err := port.Provisioned(c.Context(), orgID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check organization provisioning")
		}
		if !provisioned {
			return middleware.RespondError(c, fiber.StatusForbidden, apierr.OrgNotProvisioned, "organization is not provisioned")
		}
		return c.Next()
	}
}
