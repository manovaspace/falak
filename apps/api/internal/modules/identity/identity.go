package identity

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type Principal struct {
	Subject string
	Roles   []authorization.Role
}

type Repository struct {
	DB        *sql.DB
	Evaluator *authorization.Evaluator
}

func (r Repository) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT role FROM fryto_user_roles WHERE subject_id=$1 ORDER BY role`, subject)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	roles := make([]authorization.Role, 0, 2)
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, authorization.Role(role))
	}
	return roles, rows.Err()
}

// TouchSubject records a verified Orbit subject so an Admin can find and grant
// access to users who have signed in but do not yet have a Fryto role.
func (r Repository) TouchSubject(ctx context.Context, subject string) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id) VALUES($1) ON CONFLICT(subject_id) DO UPDATE SET last_seen_at=now()`, subject)
	return err
}

// DisplayName returns the self-reported name for a subject, or "" when unset.
func (r Repository) DisplayName(ctx context.Context, subject string) (string, error) {
	var name string
	err := r.DB.QueryRowContext(ctx, `SELECT COALESCE(display_name,'') FROM fryto_access_subjects WHERE subject_id=$1`, subject).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// SetDisplayName stores the subject's name. Callers pass a trimmed, non-empty value.
func (r Repository) SetDisplayName(ctx context.Context, subject, name string) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id,display_name) VALUES($1,$2) ON CONFLICT(subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`, subject, name)
	return err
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
	return func(c *fiber.Ctx) error {
		value := strings.TrimSpace(c.Get("Authorization"))
		if !strings.HasPrefix(value, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
		claims, err := a.Verifier.ParseAccessToken(strings.TrimPrefix(value, "Bearer "))
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired access token")
		}
		subject := claims.Subject
		roles, err := a.Repository.Roles(c.UserContext(), subject)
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

func Subject(c *fiber.Ctx) string {
	principal, _ := c.Locals("principal").(Principal)
	return principal.Subject
}

func PrincipalFromCtx(c *fiber.Ctx) Principal {
	principal, _ := c.Locals("principal").(Principal)
	return principal
}

func EvaluatorFromCtx(c *fiber.Ctx) *authorization.Evaluator {
	evaluator, _ := c.Locals("evaluator").(*authorization.Evaluator)
	return evaluator
}

func HasPermission(c *fiber.Ctx, perm authorization.Permission) bool {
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
