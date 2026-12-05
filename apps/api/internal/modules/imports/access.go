package imports

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// batchQueryScopes gates GET /imports/batches?site_id=... at the route so a
// caller who holds the permission on no site is refused early. A malformed id is
// left to the handler (400 invalid_query).
func batchQueryScopes(c fiber.Ctx) []authorization.Scope {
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

// requireBatchPermission returns 403 unless the caller holds perm on the batch's
// scope: its site, or organization-wide for an account-scoped batch.
func requireBatchPermission(c fiber.Ctx, batch Batch, perm authorization.Permission) error {
	if batch.SiteID == nil {
		if identity.HasPermission(c, perm) {
			return nil
		}
		return identity.ForbiddenError(c, perm)
	}
	return requireSitePermission(c, *batch.SiteID, perm)
}

// requireSitePermission returns 403 unless the caller holds perm on the site.
func requireSitePermission(c fiber.Ctx, siteID uuid.UUID, perm authorization.Permission) error {
	if identity.CheckerFromCtx(c) == nil {
		if identity.HasPermission(c, perm) {
			return nil
		}
		return identity.ForbiddenError(c, perm)
	}
	if identity.HasPermissionOn(c, perm, identity.SiteScope(siteID.String())) {
		return nil
	}
	return identity.ForbiddenError(c, perm, identity.SiteScope(siteID.String()))
}
