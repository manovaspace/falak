package staff

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// StaffAuth validates Keycloak staff JWTs, requires the staff realm role,
// puts staff:<sub> onto the context, and rejects tenant tokens.
func StaffAuth(auth *StaffAuthenticator) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if !strings.HasPrefix(header, "Bearer ") {
			return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.AuthenticationRequired, "staff authentication required")
		}
		tokenString := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if tokenString == "" {
			return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.AuthenticationRequired, "staff authentication required")
		}
		if auth == nil {
			return middleware.RespondError(c, fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "staff authentication unavailable")
		}

		staffActor, claims, err := auth.AuthenticateWithClaims(tokenString)
		if err != nil {
			switch {
			case errors.Is(err, ErrStaffRoleMissing):
				return middleware.RespondError(c, fiber.StatusForbidden, apierr.Forbidden, "staff role required")
			case errors.Is(err, ErrTenantToken):
				return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.InvalidToken, "tenant tokens are not allowed on staff routes")
			case errors.Is(err, ErrStaffAuthNotConfigured):
				return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired staff token")
			case errors.Is(err, ErrWrongAudience):
				return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.InvalidToken, "invalid token audience")
			case errors.Is(err, ErrWrongIssuer):
				return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.InvalidToken, "invalid token issuer")
			default:
				return middleware.RespondError(c, fiber.StatusUnauthorized, apierr.InvalidToken, "invalid or expired staff token")
			}
		}

		ctx := WithStaffSubject(c.Context(), staffActor)
		ctx = WithStaffMFA(ctx, claims != nil && claims.HasMFA())
		c.SetContext(ctx)
		return c.Next()
	}
}
