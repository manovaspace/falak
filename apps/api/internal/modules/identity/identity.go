package identity

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type Principal struct {
	Subject string
	Roles   []authorization.Role
}

// RoleReader is the narrow identity port the authenticator needs. A module
// running beside identity passes the store; a module running as its own service
// passes the identity client instead.
type RoleReader interface {
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
}

type Repository struct {
	Store     AccessStore
	Roles     RoleReader
	Evaluator *authorization.Evaluator
}

func (r Repository) roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	if r.Roles != nil {
		return r.Roles.Roles(ctx, subject)
	}
	return r.Store.Roles(ctx, subject)
}

type Authenticator struct {
	Verifier   *orbittoken.RemoteVerifier
	Repository Repository
	Evaluator  *authorization.Evaluator
}

func (a Authenticator) Middleware(permission authorization.Permission) fiber.Handler {
	return a.MiddlewareAny(permission)
}

func (a Authenticator) MiddlewareAny(permissions ...authorization.Permission) fiber.Handler {
	return func(c fiber.Ctx) error {
		value := strings.TrimSpace(c.Get("Authorization"))
		if !strings.HasPrefix(value, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
		claims, err := a.Verifier.ParseAccessToken(strings.TrimPrefix(value, "Bearer "))
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired access token")
		}
		subject := claims.Subject
		roles, err := a.Repository.roles(c.Context(), subject)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "unable to resolve Fryto access")
		}
		if len(roles) == 0 && len(permissions) > 0 && permissions[0] != "" {
			return fiber.NewError(fiber.StatusForbidden, "Fryto access has not been assigned")
		}
		allowed := len(permissions) == 0 || permissions[0] == ""
		for _, p := range permissions {
			if p != "" && a.Evaluator.Allows(roles, p) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fiber.NewError(fiber.StatusForbidden, "insufficient permission")
		}
		c.Locals("principal", Principal{Subject: subject, Roles: roles})
		c.Locals("evaluator", a.Evaluator)
		return c.Next()
	}
}

func Subject(c fiber.Ctx) string {
	principal, _ := c.Locals("principal").(Principal)
	return principal.Subject
}

func PrincipalFromCtx(c fiber.Ctx) Principal {
	principal, _ := c.Locals("principal").(Principal)
	return principal
}

func EvaluatorFromCtx(c fiber.Ctx) *authorization.Evaluator {
	evaluator, _ := c.Locals("evaluator").(*authorization.Evaluator)
	return evaluator
}

func HasPermission(c fiber.Ctx, perm authorization.Permission) bool {
	principal := PrincipalFromCtx(c)
	evaluator := EvaluatorFromCtx(c)
	if evaluator == nil {
		var err error
		evaluator, err = NewEvaluator()
		if err != nil {
			return false
		}
	}
	return evaluator.Allows(principal.Roles, perm)
}
