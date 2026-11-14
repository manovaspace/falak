package staff

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// StaffAuth validates Keycloak staff JWTs, requires the staff realm role,
// puts staff:<sub> onto the context, and rejects tenant tokens.
func StaffAuth(auth *StaffAuthenticator) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if !strings.HasPrefix(header, "Bearer ") {
			return respondError(c, fiber.StatusUnauthorized, "authentication_required", "staff authentication required")
		}
		tokenString := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if tokenString == "" {
			return respondError(c, fiber.StatusUnauthorized, "authentication_required", "staff authentication required")
		}
		if auth == nil {
			return respondError(c, fiber.StatusServiceUnavailable, "service_unavailable", "staff authentication unavailable")
		}

		staffActor, err := auth.Authenticate(tokenString)
		if err != nil {
			switch {
			case errors.Is(err, ErrStaffRoleMissing):
				return respondError(c, fiber.StatusForbidden, "forbidden", "staff role required")
			case errors.Is(err, ErrTenantToken):
				return respondError(c, fiber.StatusUnauthorized, "invalid_token", "tenant tokens are not allowed on staff routes")
			case errors.Is(err, ErrStaffAuthNotConfigured):
				return respondError(c, fiber.StatusUnauthorized, "invalid_token", "invalid or expired staff token")
			case errors.Is(err, ErrWrongAudience):
				return respondError(c, fiber.StatusUnauthorized, "invalid_token", "invalid token audience")
			case errors.Is(err, ErrWrongIssuer):
				return respondError(c, fiber.StatusUnauthorized, "invalid_token", "invalid token issuer")
			default:
				return respondError(c, fiber.StatusUnauthorized, "invalid_token", "invalid or expired staff token")
			}
		}

		c.SetContext(WithStaffSubject(c.Context(), staffActor))
		return c.Next()
	}
}
