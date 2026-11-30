package expenses

import (
	"context"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// expenseQuerySiteScopes extracts a valid site_id query filter for route
// middleware so site-scoped callers are refused at the gate when targeting a
// site they do not hold. Malformed UUIDs are left to the handler so they return
// 400 invalid_filter rather than 403.
func expenseQuerySiteScopes(c fiber.Ctx) []authorization.Scope {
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

// siteScopeFor resolves the caller's allowed sites for list, export, draft,
// and summary queries. Without a scoped checker it preserves legacy
// organization-wide behavior.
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
	seen := make(map[uuid.UUID]struct{}, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return SiteScopeFilter{Restrict: true, SiteIDs: ids}, nil
}

// applyExpenseSiteScope appends the site visibility predicate to an expense
// filter fragment. A restricted caller only sees rows whose site_id is in
// SiteIDs, strictly excluding site_id IS NULL records.
func applyExpenseSiteScope(where string, args []any, scope SiteScopeFilter) (string, []any) {
	if !scope.Restrict {
		return where, args
	}
	siteIDs := scope.SiteIDs
	if siteIDs == nil {
		siteIDs = []uuid.UUID{}
	}
	nextArgs := append(append([]any{}, args...), siteIDs)
	condition := "r.site_id = ANY($" + strconv.Itoa(len(nextArgs)) + "::uuid[])"
	if where == "" {
		return " WHERE " + condition, nextArgs
	}
	return where + " AND " + condition, nextArgs
}

func hasSitePermission(c fiber.Ctx, siteID *string, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) == nil {
		return true
	}
	if siteID != nil && strings.TrimSpace(*siteID) != "" {
		return identity.HasPermissionOn(c, perm, identity.SiteScope(strings.TrimSpace(*siteID)))
	}
	return identity.HasPermission(c, perm)
}

func requireSitePermission(c fiber.Ctx, siteID *string, perm authorization.Permission) error {
	if !hasSitePermission(c, siteID, perm) {
		return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "insufficient permission")
	}
	return nil
}

func canAccessDraft(c fiber.Ctx, uploaderSubject string, siteID *string, perm authorization.Permission) bool {
	if identity.CheckerFromCtx(c) != nil {
		return hasSitePermission(c, siteID, perm)
	}
	return uploaderSubject == identity.Subject(c) || identity.HasPermission(c, perm)
}

func parseOptionalSiteID(raw string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid site_id")
	}
	return &id, nil
}

func (h Handler) validateSiteExists(ctx context.Context, siteID *uuid.UUID) error {
	if siteID == nil || h.Sites == nil {
		return nil
	}
	exists, err := h.Sites.StructureSiteExists(ctx, *siteID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify site")
	}
	if !exists {
		return apierr.New(fiber.StatusNotFound, apierr.SiteNotFound, "site not found")
	}
	return nil
}

func sameOptionalUUID(a, b *string) bool {
	ca := canonicalOptionalUUID(a)
	cb := canonicalOptionalUUID(b)
	if ca == nil && cb == nil {
		return true
	}
	if ca == nil || cb == nil {
		return false
	}
	return *ca == *cb
}
