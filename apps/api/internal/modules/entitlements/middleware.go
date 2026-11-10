package entitlements

import (
	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// RequireModule refuses a request when the active organization does not have
// the module. It runs after authentication has resolved the organization and
// before the route's permission check, so a disabled module answers
// module_not_enabled and a missing permission still answers insufficient
// permission (ADR-045 D8).
//
// A nil Entitlements is permissive; production always wires PostgresStore.
func RequireModule(entitlements Entitlements, module Module) fiber.Handler {
	if entitlements == nil {
		entitlements = AllEnabled{}
	}
	return func(c fiber.Ctx) error {
		orgID, ok := tenancy.OrgFrom(c.Context())
		if !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
		enabled, err := entitlements.Enabled(c.Context(), orgID, module)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "unable to check module entitlement")
		}
		if !enabled {
			return middleware.RespondError(c, fiber.StatusForbidden, "module_not_enabled", "module is not enabled for this organization", fiber.Map{"module": string(module)})
		}
		return c.Next()
	}
}
