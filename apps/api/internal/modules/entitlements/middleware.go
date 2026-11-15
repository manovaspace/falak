package entitlements

import (
	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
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
			return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
		}
		enabled, err := entitlements.Enabled(c.Context(), orgID, module)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check module entitlement")
		}
		if !enabled {
			return middleware.RespondError(c, fiber.StatusForbidden, apierr.ModuleNotEnabled, "module is not enabled for this organization", fiber.Map{"module": string(module)})
		}
		return c.Next()
	}
}

// RequireWritableSubscription refuses a write (any method other than GET, HEAD
// or OPTIONS) when the active organization's subscription is suspended or has
// expired. Reads always pass without a lookup. A suspended or expired
// organization answers subscription_suspended or subscription_expired with
// subscription_state in the body.
//
// A nil states is permissive, like RequireModule's nil Entitlements.
func RequireWritableSubscription(states SubscriptionStates) fiber.Handler {
	if states == nil {
		return func(c fiber.Ctx) error { return c.Next() }
	}
	return func(c fiber.Ctx) error {
		switch c.Method() {
		case "GET", "HEAD", "OPTIONS":
			return c.Next()
		}
		orgID, ok := tenancy.OrgFrom(c.Context())
		if !ok {
			return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
		}
		state, err := states.SubscriptionState(c.Context(), orgID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check subscription")
		}
		if state.AllowsWrites() {
			return c.Next()
		}
		if state == StateExpired {
			return middleware.RespondError(c, fiber.StatusForbidden, apierr.SubscriptionExpired, "subscription has ended; the organization is read-only", fiber.Map{"subscription_state": string(state)})
		}
		return middleware.RespondError(c, fiber.StatusForbidden, apierr.SubscriptionSuspended, "subscription is suspended; the organization is read-only", fiber.Map{"subscription_state": string(state)})
	}
}
