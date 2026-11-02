package identity

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/middleware"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type Principal struct {
	Subject string
	OrgID   uuid.UUID
	Roles   []authorization.Role
}

// AuthorizationPrincipal is the organization-scoped form the shared
// authorization package reads.
func (p Principal) AuthorizationPrincipal() authorization.Principal {
	return authorization.Principal{Subject: p.Subject, OrgID: p.OrgID.String()}
}

// Checker answers one scoped permission question. The in-process authorizer
// and the HTTP identity client both satisfy it.
type Checker interface {
	Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error)
}

// ScopeFunc builds the resource scopes for one request. A nil result checks
// the permission organization-wide.
type ScopeFunc func(fiber.Ctx) []authorization.Scope

// RoleReader is the narrow identity port the authenticator needs. A module
// running beside identity passes the store; a module running as its own service
// passes the identity client instead.
type RoleReader interface {
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
}

type Repository struct {
	Store AccessStore
	Roles RoleReader
	// Evaluator is the legacy static evaluator. The scoped Authorizer is the
	// path route checks use; the evaluator remains for the session response
	// and for callers that have not been rewired yet.
	Evaluator *authorization.Evaluator //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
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
	// Authorizer is the scoped v2 checker. When nil, the legacy Evaluator
	// fallback keeps older call sites and tests working unchanged.
	Authorizer Checker
	Evaluator  *authorization.Evaluator //nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
	// FallbackOrg keeps tokens without an org claim working while production
	// Orbit Auth does not issue one. The zero value is Fryto's organization.
	FallbackOrg uuid.UUID
	// RequireOrgClaim disables the fallback and makes a missing org claim a
	// 403 org_required. Set it from TENANCY_FALLBACK=off.
	RequireOrgClaim bool
}

func (a Authenticator) tenancyOptions() []tenancy.Option {
	if a.RequireOrgClaim {
		return nil
	}
	fallback := a.FallbackOrg
	if fallback == uuid.Nil {
		fallback = config.DefaultOrganizationID
	}
	return []tenancy.Option{tenancy.WithFallbackOrg(fallback)}
}

func (a Authenticator) Middleware(permission authorization.Permission) fiber.Handler {
	return a.MiddlewareAny(permission)
}

func (a Authenticator) MiddlewareAny(permissions ...authorization.Permission) fiber.Handler {
	return a.middleware(nil, permissions...)
}

// MiddlewareScoped checks one permission against the scopes ScopeFunc builds
// from the request.
func (a Authenticator) MiddlewareScoped(scopes ScopeFunc, permission authorization.Permission) fiber.Handler {
	return a.middleware(scopes, permission)
}

// MiddlewareAnyScoped is the any-of form of MiddlewareScoped.
func (a Authenticator) MiddlewareAnyScoped(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return a.middleware(scopes, permissions...)
}

func (a Authenticator) middleware(scopes ScopeFunc, permissions ...authorization.Permission) fiber.Handler {
	return func(c fiber.Ctx) error {
		value := strings.TrimSpace(c.Get("Authorization"))
		if !strings.HasPrefix(value, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
		claims, err := a.Verifier.ParseAccessToken(strings.TrimPrefix(value, "Bearer "))
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired access token")
		}
		if err := middleware.RequireOrg(c, *claims, a.tenancyOptions()...); err != nil {
			return err
		}
		// Role and assignment reads are cached for this request only.
		c.SetContext(withAuthorizationCache(c.Context()))
		orgID := tenancy.MustOrg(c.Context())
		subject := claims.Subject

		roles, err := a.Repository.roles(c.Context(), subject)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "unable to resolve Fryto access")
		}
		if len(roles) == 0 && requiresPermission(permissions) {
			return fiber.NewError(fiber.StatusForbidden, "Fryto access has not been assigned")
		}

		allowed := !requiresPermission(permissions)
		if !allowed {
			resource := authorization.Resource{OrgID: orgID.String()}
			if scopes != nil {
				resource.Scopes = scopes(c)
			}
			principal := authorization.Principal{Subject: subject, OrgID: orgID.String()}
			for _, permission := range permissions {
				if permission == "" {
					allowed = true
					break
				}
				decision, err := a.check(c.Context(), principal, permission, resource)
				if err != nil {
					return fiber.NewError(fiber.StatusInternalServerError, "unable to check Fryto access")
				}
				if decision.Allowed {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return fiber.NewError(fiber.StatusForbidden, "insufficient permission")
		}

		c.Locals("principal", Principal{Subject: subject, OrgID: orgID, Roles: roles})
		if a.Authorizer != nil {
			c.Locals("checker", a.Authorizer)
		}
		if a.Evaluator != nil {
			c.Locals("evaluator", a.Evaluator)
		}
		return c.Next()
	}
}

func (a Authenticator) check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error) {
	if a.Authorizer != nil {
		return a.Authorizer.Check(ctx, principal, permission, resource)
	}
	// Legacy fallback: evaluate the static role map, organization-wide.
	roles, err := a.Repository.roles(ctx, principal.Subject)
	if err != nil {
		return authorization.Decision{}, err
	}
	allowed := false
	if a.Evaluator != nil {
		allowed = a.Evaluator.Allows(roles, permission) //nolint:staticcheck // fallback for callers not yet on the scoped Authorizer.
	}
	return authorization.Decision{Allowed: allowed, Reason: "legacy"}, nil
}

func requiresPermission(permissions []authorization.Permission) bool {
	for _, permission := range permissions {
		if permission != "" {
			return true
		}
	}
	return false
}

func Subject(c fiber.Ctx) string {
	principal, _ := c.Locals("principal").(Principal)
	return principal.Subject
}

func PrincipalFromCtx(c fiber.Ctx) Principal {
	principal, _ := c.Locals("principal").(Principal)
	return principal
}

//nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
func EvaluatorFromCtx(c fiber.Ctx) *authorization.Evaluator {
	evaluator, _ := c.Locals("evaluator").(*authorization.Evaluator)
	return evaluator
}

// CheckerFromCtx returns the scoped checker attached by the middleware.
func CheckerFromCtx(c fiber.Ctx) Checker {
	checker, _ := c.Locals("checker").(Checker)
	return checker
}

// HasPermission reports whether the caller holds permission organization-wide.
func HasPermission(c fiber.Ctx, perm authorization.Permission) bool {
	return HasPermissionOn(c, perm)
}

// HasPermissionOn reports whether the caller holds permission on every scope
// passed. An empty scope list checks the whole organization.
func HasPermissionOn(c fiber.Ctx, perm authorization.Permission, scopes ...authorization.Scope) bool {
	principal := PrincipalFromCtx(c)
	if checker := CheckerFromCtx(c); checker != nil {
		decision, err := checker.Check(c.Context(), principal.AuthorizationPrincipal(), perm, authorization.Resource{
			OrgID:  principal.OrgID.String(),
			Scopes: scopes,
		})
		return err == nil && decision.Allowed
	}
	evaluator := EvaluatorFromCtx(c)
	if evaluator == nil {
		var err error
		evaluator, err = NewEvaluator()
		if err != nil {
			return false
		}
	}
	return evaluator.Allows(principal.Roles, perm) //nolint:staticcheck // fallback for callers not yet on the scoped Authorizer.
}

// LocationScope is the authorization scope of one storage location.
func LocationScope(locationID string) authorization.Scope {
	return authorization.Scope{Type: "location", ID: locationID}
}

// LocationScopes reads the location id a request already carries as its
// location_id query parameter or :locationID path parameter. F07's scoped
// assignments use it without touching the handlers.
func LocationScopes(c fiber.Ctx) []authorization.Scope {
	var scopes []authorization.Scope
	for _, id := range []string{
		strings.TrimSpace(c.Query("location_id")),
		strings.TrimSpace(c.Params("locationID")),
		strings.TrimSpace(c.Params("location_id")),
	} {
		if id == "" {
			continue
		}
		scopes = append(scopes, LocationScope(id))
	}
	return scopes
}
