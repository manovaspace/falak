package assets

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// assetQueryScopes gates GET /assets?site_id=… at the route so a caller who
// holds the permission on no site is refused early. A malformed id is left to
// the handler (400 invalid_query).
func assetQueryScopes(c fiber.Ctx) []authorization.Scope {
	raw := strings.TrimSpace(c.Query("site_id"))
	if raw == "" {
		return nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return []authorization.Scope{identity.SiteScope(parsed.String())}
}

// siteScopeFor resolves the sites the caller may read for a permission. Without
// a scoped checker on the request the organization is unrestricted.
func siteScopeFor(c fiber.Ctx, perm authorization.Permission) (SiteScopeFilter, error) {
	if identity.CheckerFromCtx(c) == nil {
		return SiteScopeFilter{}, nil
	}
	all, values, err := identity.AllowedSites(c.Context(), perm)
	if err != nil {
		return SiteScopeFilter{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve site access")
	}
	if all {
		return SiteScopeFilter{}, nil
	}
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			continue
		}
		ids = append(ids, id)
	}
	return SiteScopeFilter{Restrict: true, SiteIDs: ids}, nil
}

// hasSitePermission reports whether the caller holds perm on one site.
func hasSitePermission(c fiber.Ctx, siteID uuid.UUID, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) == nil {
		return identity.HasPermission(c, perm)
	}
	return identity.HasPermissionOn(c, perm, identity.SiteScope(siteID.String()))
}

// requireSitePermission returns 403 unless the caller holds perm on the site.
func requireSitePermission(c fiber.Ctx, siteID uuid.UUID, perm authorization.Permission) error {
	if !hasSitePermission(c, siteID, perm) {
		return identity.ForbiddenError(c, perm, identity.SiteScope(siteID.String()))
	}
	return nil
}

// canSeeCost reports whether the caller may read cost on the site.
func canSeeCost(c fiber.Ctx, siteID uuid.UUID) bool {
	return hasSitePermission(c, siteID, identity.PermAssetsCostRead)
}

// maskAsset hides cost from callers without assets.cost.read on the asset's site.
func maskAsset(c fiber.Ctx, a *Asset) {
	if canSeeCost(c, a.SiteID) {
		return
	}
	if a.CostMinorUnits != nil {
		a.CostMasked = true
	}
	a.CostMinorUnits = nil
}

// maskRevisions removes cost from revision snapshots and changes for callers
// without cost access on the asset's site.
func maskRevisions(c fiber.Ctx, siteID uuid.UUID, revs []Revision) []Revision {
	if canSeeCost(c, siteID) {
		return revs
	}
	for i := range revs {
		delete(revs[i].Snapshot, "cost_minor_units")
		kept := revs[i].Changes[:0]
		for _, ch := range revs[i].Changes {
			if ch.Field != "cost_minor_units" {
				kept = append(kept, ch)
			}
		}
		revs[i].Changes = kept
	}
	return revs
}
