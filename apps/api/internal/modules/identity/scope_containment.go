package identity

import (
	"context"
	"sort"

	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// containedAuthorizer decorates an authorization.Authorizer with hierarchical
// scope containment (org ⊃ site ⊃ location) using ScopeContainmentLookup.
type containedAuthorizer struct {
	inner  authorization.Authorizer
	lookup ScopeContainmentLookup
}

func (a containedAuthorizer) Check(ctx context.Context, p authorization.Principal, permission authorization.Permission, r authorization.Resource) (authorization.Decision, error) {
	if a.lookup == nil || len(r.Scopes) == 0 || p.OrgID == "" || r.OrgID != p.OrgID || p.Subject == "" {
		return a.inner.Check(ctx, p, permission, r)
	}
	expanded, err := a.expandScopes(ctx, p.OrgID, r.Scopes)
	if err != nil {
		return authorization.Decision{Allowed: false, Reason: "no_grant"}, err
	}
	return a.inner.Check(ctx, p, permission, authorization.Resource{
		OrgID:  r.OrgID,
		Scopes: expanded,
	})
}

func (a containedAuthorizer) AllowedScopes(ctx context.Context, p authorization.Principal, permission authorization.Permission, scopeType string) (bool, []string, error) {
	all, directIDs, err := a.inner.AllowedScopes(ctx, p, permission, scopeType)
	if err != nil || all || scopeType != string(ScopeLocation) || a.lookup == nil {
		return all, directIDs, err
	}
	siteAll, siteIDs, err := a.inner.AllowedScopes(ctx, p, permission, string(ScopeSite))
	if err != nil {
		return false, nil, err
	}
	if siteAll {
		return true, nil, nil
	}
	if len(siteIDs) == 0 {
		return false, directIDs, nil
	}
	seen := make(map[string]struct{}, len(directIDs))
	for _, id := range directIDs {
		if id == "" {
			continue
		}
		seen[id] = struct{}{}
	}
	for _, rawSiteID := range siteIDs {
		siteID, err := uuid.Parse(rawSiteID)
		if err != nil || siteID == uuid.Nil {
			continue
		}
		locIDs, err := resolveSiteLocations(ctx, a.lookup, p.OrgID, siteID)
		if err != nil {
			return false, nil, err
		}
		for _, locID := range locIDs {
			if locID != uuid.Nil {
				seen[locID.String()] = struct{}{}
			}
		}
	}
	result := make([]string, 0, len(seen))
	for id := range seen {
		result = append(result, id)
	}
	sort.Strings(result)
	return false, result, nil
}

func (a containedAuthorizer) expandScopes(ctx context.Context, orgID string, scopes []authorization.Scope) ([]authorization.Scope, error) {
	seen := make(map[authorization.Scope]struct{}, len(scopes)*2)
	expanded := make([]authorization.Scope, 0, len(scopes)*2)
	appendUnique := func(scope authorization.Scope) {
		if _, ok := seen[scope]; ok {
			return
		}
		seen[scope] = struct{}{}
		expanded = append(expanded, scope)
	}
	for _, scope := range scopes {
		appendUnique(scope)
		if scope.Type != string(ScopeLocation) {
			continue
		}
		locID, err := uuid.Parse(scope.ID)
		if err != nil || locID == uuid.Nil {
			continue
		}
		siteID, found, err := resolveLocationSite(ctx, a.lookup, orgID, locID)
		if err != nil {
			return nil, err
		}
		if found && siteID != uuid.Nil {
			appendUnique(authorization.Scope{Type: string(ScopeSite), ID: siteID.String()})
		}
	}
	return expanded, nil
}

func withOrgForLookup(ctx context.Context, orgID string) context.Context {
	if _, ok := tenancy.OrgFrom(ctx); ok {
		return ctx
	}
	if parsed, err := uuid.Parse(orgID); err == nil && parsed != uuid.Nil {
		return tenancy.WithOrg(ctx, parsed)
	}
	return ctx
}

func resolveLocationSite(ctx context.Context, lookup ScopeContainmentLookup, orgID string, locationID uuid.UUID) (uuid.UUID, bool, error) {
	if siteID, found, ok := cachedLocationSiteFor(ctx, orgID, locationID); ok {
		return siteID, found, nil
	}
	siteID, found, err := lookup.LocationSite(withOrgForLookup(ctx, orgID), locationID)
	if err != nil {
		return uuid.Nil, false, err
	}
	storeLocationSiteFor(ctx, orgID, locationID, siteID, found)
	return siteID, found, nil
}

func resolveSiteLocations(ctx context.Context, lookup ScopeContainmentLookup, orgID string, siteID uuid.UUID) ([]uuid.UUID, error) {
	if cached, ok := cachedSiteLocationsFor(ctx, orgID, siteID); ok {
		return cached, nil
	}
	ids, err := lookup.LocationsBySite(withOrgForLookup(ctx, orgID), siteID)
	if err != nil {
		return nil, err
	}
	storeSiteLocationsFor(ctx, orgID, siteID, ids)
	return ids, nil
}

// canGrantWithScopes evaluates CanGrantWithCatalog with containment: a granter
// holding a permission on a site may delegate that permission on any location
// inside that site.
func canGrantWithScopes(ctx context.Context, catalog *authorization.Catalog, granter []authorization.Assignment, roles []authorization.RoleDef, target authorization.Assignment, lookup ScopeContainmentLookup) (bool, error) {
	if target.OrgID == "" {
		return false, nil
	}
	effectiveGranter := granter
	if target.Scope.Type == string(ScopeLocation) && lookup != nil {
		locID, err := uuid.Parse(target.Scope.ID)
		if err == nil && locID != uuid.Nil {
			siteID, found, err := resolveLocationSite(ctx, lookup, target.OrgID, locID)
			if err != nil {
				return false, err
			}
			if found && siteID != uuid.Nil {
				parentSite := authorization.Scope{Type: string(ScopeSite), ID: siteID.String()}
				effectiveGranter = make([]authorization.Assignment, len(granter))
				copy(effectiveGranter, granter)
				for i := range effectiveGranter {
					if effectiveGranter[i].OrgID == target.OrgID && effectiveGranter[i].Scope == parentSite {
						effectiveGranter[i].Scope = target.Scope
					}
				}
			}
		}
	}
	return authorization.CanGrantWithCatalog(catalog, effectiveGranter, roles, target), nil
}
