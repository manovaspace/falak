// Package identitytest holds test doubles for the identity module's scoped
// permission checker. Production code never imports it.
package identitytest

import (
	"context"
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Grant gives one permission to the caller. Sites lists the site IDs the
// permission is held on. An empty Sites list holds it organization-wide.
type Grant struct {
	Permission authorization.Permission
	Sites      []string
}

// Stub is an authorization.Authorizer that answers from a fixed grant table.
// A permission with no grant is denied everywhere. An organization-wide check
// (no scopes on the resource) needs an organization-wide grant.
type Stub struct {
	Grants []Grant
}

// Check reports whether the grant table allows perm on the resource scopes.
func (s Stub) Check(_ context.Context, _ authorization.Principal, perm authorization.Permission, res authorization.Resource) (authorization.Decision, error) {
	grants := s.grantsFor(perm)
	if len(grants) == 0 {
		return authorization.Decision{Allowed: false, Reason: "no_grant"}, nil
	}
	if slices.ContainsFunc(grants, func(g Grant) bool { return len(g.Sites) == 0 }) {
		return authorization.Decision{Allowed: true, Reason: "granted"}, nil
	}
	if len(res.Scopes) == 0 {
		return authorization.Decision{Allowed: false, Reason: "no_grant"}, nil
	}
	for _, scope := range res.Scopes {
		if !slices.ContainsFunc(grants, func(g Grant) bool { return slices.Contains(g.Sites, scope.ID) }) {
			return authorization.Decision{Allowed: false, Reason: "no_grant"}, nil
		}
	}
	return authorization.Decision{Allowed: true, Reason: "granted"}, nil
}

// AllowedScopes reports where the grant table holds perm, in the same shape
// the real authorizer returns.
func (s Stub) AllowedScopes(_ context.Context, _ authorization.Principal, perm authorization.Permission, _ string) (bool, []string, error) {
	grants := s.grantsFor(perm)
	if slices.ContainsFunc(grants, func(g Grant) bool { return len(g.Sites) == 0 }) {
		return true, nil, nil
	}
	ids := []string{}
	for _, g := range grants {
		ids = append(ids, g.Sites...)
	}
	slices.Sort(ids)
	return false, slices.Compact(ids), nil
}

func (s Stub) grantsFor(perm authorization.Permission) []Grant {
	var out []Grant
	for _, g := range s.Grants {
		if g.Permission == perm {
			out = append(out, g)
		}
	}
	return out
}

// Attach sets what the auth middleware sets on an authorized request: the
// principal local, the scoped checker local and the stdlib authorization
// context that AllowedSites reads. Tests call it instead of relying on the
// nil-checker shortcut, which the production code no longer takes.
func Attach(c fiber.Ctx, principal identity.Principal, authorizer authorization.Authorizer) {
	c.Locals("principal", principal)
	c.Locals("checker", authorizer)
	c.SetContext(identity.WithAuthorization(c.Context(), authorizer, principal.AuthorizationPrincipal()))
}
