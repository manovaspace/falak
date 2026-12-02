package identity

import (
	"context"
	"math/big"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// AmountLimitResolver resolves the effective per-assignment amount limit for a
// permission across a resource's scopes.
type AmountLimitResolver interface {
	ResolveMaxAmountLimit(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (allowed bool, unlimited bool, limit *big.Int, err error)
}

// ContextMaxAmountLimit resolves the caller principal's effective amount limit
// for perm across every scope in scopes (or organization-wide when scopes is
// empty).
//
// If the caller does not hold perm on every requested scope, allowed is false.
// If every matching scope is unlimited, allowed is true and unlimited is true.
// Otherwise allowed is true, unlimited is false, and limit is the tightest
// per-scope cap (where each scope takes the maximum across active matching
// grants covering that scope).
func ContextMaxAmountLimit(ctx context.Context, perm authorization.Permission, scopes ...authorization.Scope) (allowed bool, unlimited bool, limit *big.Int, err error) {
	authorizer, principal, ok := authorizationFromContext(ctx)
	if !ok || principal.Subject == "" || principal.OrgID == "" {
		return false, false, nil, nil
	}
	resource := authorization.Resource{
		OrgID:  principal.OrgID,
		Scopes: scopes,
	}
	if resolver, ok := authorizer.(AmountLimitResolver); ok {
		return resolver.ResolveMaxAmountLimit(ctx, principal, perm, resource)
	}
	decision, err := authorizer.Check(ctx, principal, perm, resource)
	if err != nil {
		return false, false, nil, err
	}
	return decision.Allowed, true, nil, nil
}

// MaxAmountLimitOn resolves the caller's effective amount limit from Fiber
// request locals (CheckerFromCtx / PrincipalFromCtx), falling back to
// ContextMaxAmountLimit when only the stdlib context carries the authorizer.
func MaxAmountLimitOn(c fiber.Ctx, perm authorization.Permission, scopes ...authorization.Scope) (allowed bool, unlimited bool, limit *big.Int, err error) {
	if checker := CheckerFromCtx(c); checker != nil {
		principal := PrincipalFromCtx(c)
		authPrincipal := principal.AuthorizationPrincipal()
		if authPrincipal.Subject == "" || authPrincipal.OrgID == "" {
			return false, false, nil, nil
		}
		resource := authorization.Resource{
			OrgID:  authPrincipal.OrgID,
			Scopes: scopes,
		}
		if resolver, ok := checker.(AmountLimitResolver); ok {
			return resolver.ResolveMaxAmountLimit(c.Context(), authPrincipal, perm, resource)
		}
		decision, err := checker.Check(c.Context(), authPrincipal, perm, resource)
		if err != nil {
			return false, false, nil, err
		}
		return decision.Allowed, true, nil, nil
	}
	return ContextMaxAmountLimit(c.Context(), perm, scopes...)
}

// ResolveMaxAmountLimit resolves the effective amount limit for p on r under
// permission (including one-level catalog implications and site->location
// containment).
func (a aliasingAuthorizer) ResolveMaxAmountLimit(ctx context.Context, p authorization.Principal, permission authorization.Permission, r authorization.Resource) (bool, bool, *big.Int, error) {
	perm := CanonicalPermission(permission)
	if a.store == nil {
		decision, err := a.Check(ctx, p, perm, r)
		if err != nil {
			return false, false, nil, err
		}
		return decision.Allowed, true, nil, nil
	}
	if perm == "" || p.OrgID == "" || r.OrgID != p.OrgID || p.Subject == "" {
		return false, false, nil, nil
	}

	roles, err := a.store.Roles(ctx, p.OrgID)
	if err != nil {
		return false, false, nil, err
	}
	matchingRoles := rolesGrantingPermission(a.catalog, roles, perm)
	if len(matchingRoles) == 0 {
		return false, false, nil, nil
	}

	details, err := a.store.AssignmentDetails(ctx, p.OrgID, p.Subject)
	if err != nil {
		return false, false, nil, err
	}

	targets := r.Scopes
	if len(targets) == 0 {
		targets = []authorization.Scope{{}}
	}

	allUnlimited := true
	var minLimit *big.Int
	for _, target := range targets {
		acceptable, err := a.expandAcceptableScopes(ctx, p.OrgID, target)
		if err != nil {
			return false, false, nil, err
		}
		matched := false
		scopeUnlimited := false
		var scopeMax *big.Int
		for _, detail := range details {
			if !matchingRoles[detail.RoleKey] {
				continue
			}
			if !scopeMatchesAny(detail.Scope, acceptable) {
				continue
			}
			matched = true
			if detail.MaxAmountMinorUnits == nil {
				scopeUnlimited = true
				break
			}
			if scopeMax == nil || detail.MaxAmountMinorUnits.Cmp(scopeMax) > 0 {
				scopeMax = new(big.Int).Set(detail.MaxAmountMinorUnits)
			}
		}
		if !matched {
			return false, false, nil, nil
		}
		if !scopeUnlimited {
			allUnlimited = false
			if minLimit == nil || scopeMax.Cmp(minLimit) < 0 {
				minLimit = scopeMax
			}
		}
	}
	if allUnlimited {
		return true, true, nil, nil
	}
	return true, false, minLimit, nil
}

func (a aliasingAuthorizer) expandAcceptableScopes(ctx context.Context, orgID string, target authorization.Scope) ([]authorization.Scope, error) {
	// An org-wide grant ("") covers every scope.
	acceptable := []authorization.Scope{{}}
	if target.Type == "" {
		return acceptable, nil
	}
	acceptable = append(acceptable, target)
	if target.Type == string(ScopeLocation) && a.lookup != nil {
		locID, err := uuid.Parse(target.ID)
		if err == nil && locID != uuid.Nil {
			siteID, found, err := resolveLocationSite(ctx, a.lookup, orgID, locID)
			if err != nil {
				return nil, err
			}
			if found && siteID != uuid.Nil {
				acceptable = append(acceptable, authorization.Scope{Type: string(ScopeSite), ID: siteID.String()})
			}
		}
	}
	return acceptable, nil
}

func scopeMatchesAny(grant authorization.Scope, acceptable []authorization.Scope) bool {
	for _, candidate := range acceptable {
		if grant == candidate {
			return true
		}
	}
	return false
}

func rolesGrantingPermission(catalog *authorization.Catalog, roles []authorization.RoleDef, target authorization.Permission) map[string]bool {
	target = CanonicalPermission(target)
	impliesByKey := catalogImpliesMap(catalog)
	matching := make(map[string]bool)
	for _, role := range roles {
		for _, raw := range role.Permissions {
			perm := CanonicalPermission(raw)
			if perm == target {
				matching[role.Key] = true
				break
			}
			for _, implied := range impliesByKey[perm] {
				if CanonicalPermission(implied) == target {
					matching[role.Key] = true
					break
				}
			}
			if matching[role.Key] {
				break
			}
		}
	}
	return matching
}

func catalogImpliesMap(catalog *authorization.Catalog) map[authorization.Permission][]authorization.Permission {
	if catalog == nil {
		return nil
	}
	all := catalog.All()
	out := make(map[authorization.Permission][]authorization.Permission, len(all))
	for _, spec := range all {
		if len(spec.Implies) > 0 {
			out[CanonicalPermission(spec.Key)] = spec.Implies
		}
	}
	return out
}
