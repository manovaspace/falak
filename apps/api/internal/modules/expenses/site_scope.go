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

// entryReadScopeFor resolves site visibility combining a full-read permission
// with its ".own" counterpart. Without a scoped checker on ctx it preserves legacy
// organization-wide behavior.
func entryReadScopeFor(c fiber.Ctx, fullPerm, ownPerm authorization.Permission) (SiteScopeFilter, error) {
	if identity.CheckerFromCtx(c) == nil {
		return SiteScopeFilter{}, nil
	}
	fullScope, err := siteScopeFor(c, fullPerm)
	if err != nil || !fullScope.Restrict {
		return fullScope, err
	}
	ownScope, err := siteScopeFor(c, ownPerm)
	if err != nil {
		return SiteScopeFilter{}, err
	}
	if !ownScope.Restrict {
		fullScope.OwnAllSites = true
		fullScope.OwnerSubject = identity.Subject(c)
		return fullScope, nil
	}
	if len(ownScope.SiteIDs) > 0 {
		fullScope.OwnSiteIDs = ownScope.SiteIDs
		fullScope.OwnerSubject = identity.Subject(c)
	}
	return fullScope, nil
}

// intersectExportAndReadScope narrows export site access with read vs read.own
// visibility when the caller holds read or read.own permissions.
func intersectExportAndReadScope(exportScope, readScope SiteScopeFilter) SiteScopeFilter {
	if !readScope.Restrict {
		return exportScope
	}
	hasAnyRead := len(readScope.SiteIDs) > 0 || readScope.OwnAllSites || len(readScope.OwnSiteIDs) > 0
	if !hasAnyRead {
		return exportScope
	}
	if !exportScope.Restrict {
		return readScope
	}
	exportSet := make(map[uuid.UUID]struct{}, len(exportScope.SiteIDs))
	for _, id := range exportScope.SiteIDs {
		exportSet[id] = struct{}{}
	}
	out := SiteScopeFilter{Restrict: true, OwnerSubject: readScope.OwnerSubject}
	for _, id := range readScope.SiteIDs {
		if _, ok := exportSet[id]; ok {
			out.SiteIDs = append(out.SiteIDs, id)
		}
	}
	if readScope.OwnAllSites {
		out.OwnSiteIDs = append([]uuid.UUID(nil), exportScope.SiteIDs...)
	} else {
		for _, id := range readScope.OwnSiteIDs {
			if _, ok := exportSet[id]; ok {
				out.OwnSiteIDs = append(out.OwnSiteIDs, id)
			}
		}
	}
	return out
}

// applyExpenseSiteScope appends the site (and optional .own) visibility
// predicate to an expense filter fragment. A restricted caller never sees
// site_id IS NULL records unless another caller-specific entry predicate is used.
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
	if scope.OwnerSubject != "" && (scope.OwnAllSites || len(scope.OwnSiteIDs) > 0) {
		nextArgs = append(nextArgs, scope.OwnerSubject)
		subjPos := strconv.Itoa(len(nextArgs))
		if scope.OwnAllSites {
			condition = "(" + condition + " OR r.uploader_subject = $" + subjPos + ")"
		} else {
			nextArgs = append(nextArgs, scope.OwnSiteIDs)
			ownPos := strconv.Itoa(len(nextArgs))
			condition = "(" + condition + " OR (r.site_id = ANY($" + ownPos + "::uuid[]) AND r.uploader_subject = $" + subjPos + "))"
		}
	}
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

func hasSiteAnyPermission(c fiber.Ctx, siteID *string, perms ...authorization.Permission) bool {
	for _, perm := range perms {
		if hasSitePermission(c, siteID, perm) {
			return true
		}
	}
	return false
}

func requireSitePermission(c fiber.Ctx, siteID *string, perm authorization.Permission) error {
	if !hasSitePermission(c, siteID, perm) {
		return identity.ForbiddenError(c, perm, siteScopesForID(siteID)...)
	}
	return nil
}

func requireSiteAnyPermission(c fiber.Ctx, siteID *string, perms ...authorization.Permission) error {
	if !hasSiteAnyPermission(c, siteID, perms...) {
		return identity.ForbiddenAnyError(c, siteScopesForID(siteID), perms...)
	}
	return nil
}

// requireAccountSiteAccess is the one site rule for a request that sets or
// changes a money account, whichever path it is. accountSiteID is the
// account's site. A nil site is an organization-wide account and needs each
// permission at organization level, so a site-scoped writer cannot use it.
func requireAccountSiteAccess(c fiber.Ctx, accountSiteID *string, perms ...authorization.Permission) error {
	return requireSiteAnyPermission(c, accountSiteID, perms...)
}

// requireAccountIDSiteAccess loads the account and applies requireAccountSiteAccess.
// A nil account id means no account and needs no check.
func (h Handler) requireAccountIDSiteAccess(c fiber.Ctx, accountID *uuid.UUID, perms ...authorization.Permission) error {
	if accountID == nil {
		return nil
	}
	acc, err := h.Store.MoneyAccount(c.Context(), *accountID)
	if err != nil {
		return paymentError(err, "unable to verify money account")
	}
	return requireAccountSiteAccess(c, acc.SiteID, perms...)
}

// requireAccountChange applies the account site rule to an edit that sets an
// account. An edit that leaves the stored account unchanged is not refused
// because of the account, and clearing the account (nil) needs no check.
func (h Handler) requireAccountChange(c fiber.Ctx, stored *string, accountID *uuid.UUID, perms ...authorization.Permission) error {
	if accountID == nil || sameOptionalUUID(stored, uuidText(accountID)) {
		return nil
	}
	return h.requireAccountIDSiteAccess(c, accountID, perms...)
}

// requireSiteEntryAccess enforces site scope plus .own ownership on a single
// entry/expense/draft. Holding only ownPerm and targeting another subject's row
// returns 404 (scope isolation), while lacking both permissions on siteID
// returns 403.
func requireSiteEntryAccess(c fiber.Ctx, siteID *string, ownerSubject string, fullPerm, ownPerm authorization.Permission) error {
	if hasSitePermission(c, siteID, fullPerm) {
		return nil
	}
	if identity.CheckerFromCtx(c) != nil && hasSitePermission(c, siteID, ownPerm) {
		if ownerSubject == identity.Subject(c) {
			return nil
		}
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "expense not found")
	}
	return identity.ForbiddenAnyError(c, siteScopesForID(siteID), fullPerm, ownPerm)
}

func requireEntryHistoryPermission(c fiber.Ctx, item Entry, perm authorization.Permission) error {
	if item.Type == EntryTypeTransfer {
		if err := requireSitePermission(c, item.fromAccountSiteID, perm); err != nil {
			return err
		}
		return requireSitePermission(c, item.toAccountSiteID, perm)
	}
	return requireSitePermission(c, item.SiteID, perm)
}

func canAccessDraft(c fiber.Ctx, uploaderSubject string, siteID *string, fullPerm, ownPerm authorization.Permission) error {
	if identity.CheckerFromCtx(c) != nil {
		return requireSiteEntryAccess(c, siteID, uploaderSubject, fullPerm, ownPerm)
	}
	if uploaderSubject == identity.Subject(c) || identity.HasPermission(c, fullPerm) {
		return nil
	}
	return identity.ForbiddenAnyError(c, siteScopesForID(siteID), fullPerm, ownPerm)
}

func mergeUUIDSlices(a, b []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(a)+len(b))
	out := make([]uuid.UUID, 0, len(a)+len(b))
	for _, list := range [][]uuid.UUID{a, b} {
		for _, id := range list {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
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
