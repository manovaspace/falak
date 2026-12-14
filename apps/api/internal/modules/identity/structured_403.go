package identity

import (
	"context"
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ScopeLister reports the scopes where a principal holds a permission.
// authorization.Authorizer, *Client and *HTTPClient all implement it.
type ScopeLister interface {
	AllowedScopes(ctx context.Context, p authorization.Principal, permission authorization.Permission, scopeType string) (all bool, ids []string, err error)
}

func defaultSystemRoleDefinitions() []RoleDefinition {
	sys := SystemRoles()
	defs := make([]RoleDefinition, 0, len(sys))
	for _, r := range sys {
		defs = append(defs, RoleDefinition{
			Key:         r.Key,
			System:      r.System,
			Permissions: r.Permissions,
		})
	}
	return defs
}

func roleDefinitionsForContext(ctx context.Context, store AccessStore) []RoleDefinition {
	orgKey := ""
	if orgID, ok := tenancy.OrgFrom(ctx); ok {
		orgKey = orgID.String()
		if cached, hit := cachedRoleDefinitions(ctx, orgKey); hit && len(cached) > 0 {
			return cached
		}
	}
	if store != nil {
		if defs, err := store.ListRoleDefinitions(ctx); err == nil && len(defs) > 0 {
			if orgKey != "" {
				storeRoleDefinitions(ctx, orgKey, defs)
			}
			return defs
		}
	}
	return defaultSystemRoleDefinitions()
}

// FixableByRolesForPermission returns the ordered, non-developer role keys in
// roles that hold iam.assignments.manage and permission (plus
// users.admins.manage when permission is privileged).
func FixableByRolesForPermission(roles []RoleDefinition, catalog *authorization.Catalog, permission authorization.Permission) []string {
	perm := CanonicalPermission(permission)
	if perm == "" {
		return nil
	}
	if len(roles) == 0 {
		roles = defaultSystemRoleDefinitions()
	}
	impliesByKey := catalogImpliesMap(catalog)
	needAdminsManage := privilegedPermission(perm)

	matched := make(map[string]struct{})
	for _, role := range roles {
		if role.Key == "" || role.Key == string(RoleDeveloper) {
			continue
		}
		if !rolePermsGrant(impliesByKey, role.Permissions, PermIAMAssignmentsManage) {
			continue
		}
		if !rolePermsGrant(impliesByKey, role.Permissions, perm) {
			continue
		}
		if needAdminsManage && !rolePermsGrant(impliesByKey, role.Permissions, PermUsersAdminsManage) {
			continue
		}
		matched[role.Key] = struct{}{}
	}
	if len(matched) == 0 {
		return nil
	}

	out := make([]string, 0, len(matched))
	seen := make(map[string]struct{}, len(matched))
	for _, sys := range systemRoleDefs {
		if sys.Key == string(RoleDeveloper) {
			continue
		}
		if _, ok := matched[sys.Key]; ok {
			out = append(out, sys.Key)
			seen[sys.Key] = struct{}{}
		}
	}
	custom := make([]string, 0)
	for key := range matched {
		if _, ok := seen[key]; !ok {
			custom = append(custom, key)
		}
	}
	sort.Strings(custom)
	return append(out, custom...)
}

func fixableByFromStoreOrFallback(ctx context.Context, store AccessStore, permission authorization.Permission) []string {
	catalog, _ := NewCatalog()
	roles := roleDefinitionsForContext(ctx, store)
	return FixableByRolesForPermission(roles, catalog, permission)
}

// ContextFixableByRoles returns the non-developer role keys that can grant
// permission for the authorization context on ctx.
func ContextFixableByRoles(ctx context.Context, permission authorization.Permission) []string {
	return fixableByFromStoreOrFallback(ctx, roleStoreFromContext(ctx), permission)
}

// FixableByRoles returns the non-developer role keys that can grant permission
// for the current Fiber request context.
func FixableByRoles(c fiber.Ctx, permission authorization.Permission) []string {
	if c != nil {
		if store, ok := c.Locals("role_store").(AccessStore); ok && store != nil {
			return fixableByFromStoreOrFallback(c.Context(), store, permission)
		}
		return ContextFixableByRoles(c.Context(), permission)
	}
	return fixableByFromStoreOrFallback(context.Background(), nil, permission)
}

// FixableByErrorCode resolves fixable_by roles from the system role
// definitions for structured 403 error codes that do not carry an explicit
// missing permission.
func FixableByErrorCode(code apierr.Code) []string {
	var perm authorization.Permission
	switch code {
	case apierr.ModuleNotEnabled, apierr.SubscriptionSuspended, apierr.SubscriptionExpired, apierr.WorkspaceFull:
		perm = PermSettingsModulesManage
	case apierr.PeriodClosed:
		perm = PermFinancePeriodsReopen
	case apierr.MembershipSuspended:
		perm = PermIAMMembersSuspend
	case apierr.MembershipRemoved:
		perm = PermIAMMembersInvite
	case apierr.AmountLimitExceeded, apierr.AccessNotAssigned, apierr.Forbidden, apierr.PermissionRequired:
		perm = PermIAMAssignmentsManage
	case apierr.RoleEscalation, apierr.AccountRenameForbidden:
		perm = PermUsersAdminsManage
	default:
		return nil
	}
	catalog, _ := NewCatalog()
	return FixableByRolesForPermission(defaultSystemRoleDefinitions(), catalog, perm)
}

func holdsAnyPermissionAnywhere(ctx context.Context, lister ScopeLister, principal authorization.Principal, permissions ...authorization.Permission) (bool, authorization.Permission) {
	if lister == nil || principal.Subject == "" || principal.OrgID == "" {
		return false, ""
	}
	for _, raw := range permissions {
		perm := CanonicalPermission(raw)
		if perm == "" {
			continue
		}
		for _, scopeType := range []string{string(ScopeLocation), string(ScopeSite)} {
			all, ids, err := lister.AllowedScopes(ctx, principal, perm, scopeType)
			if err == nil && (all || len(ids) > 0) {
				return true, perm
			}
		}
	}
	return false, ""
}

func firstNonEmptyPermission(permissions ...authorization.Permission) authorization.Permission {
	for _, p := range permissions {
		if canon := CanonicalPermission(p); canon != "" {
			return canon
		}
	}
	return ""
}

func contextForbiddenErrorWithCode(ctx context.Context, code apierr.Code, message string, scopes []authorization.Scope, perms ...authorization.Permission) error {
	missingPerm := firstNonEmptyPermission(perms...)
	reason := "forbidden"
	if len(scopes) > 0 && ctx != nil {
		if authorizer, principal, ok := authorizationFromContext(ctx); ok {
			if lister, isLister := authorizer.(ScopeLister); isLister {
				if held, matched := holdsAnyPermissionAnywhere(ctx, lister, principal, perms...); held {
					reason = "scope"
					if matched != "" {
						missingPerm = matched
					}
				}
			}
		}
	}
	return apierr.NewForbidden(code, message, reason, string(missingPerm), ContextFixableByRoles(ctx, missingPerm))
}

func forbiddenErrorWithCode(c fiber.Ctx, code apierr.Code, message string, scopes []authorization.Scope, perms ...authorization.Permission) error {
	if c == nil {
		return contextForbiddenErrorWithCode(context.Background(), code, message, scopes, perms...)
	}
	if CheckerFromCtx(c) == nil {
		return contextForbiddenErrorWithCode(c.Context(), code, message, scopes, perms...)
	}
	missingPerm := firstNonEmptyPermission(perms...)
	reason := "forbidden"
	if len(scopes) > 0 {
		if lister, ok := CheckerFromCtx(c).(ScopeLister); ok {
			principal := PrincipalFromCtx(c).AuthorizationPrincipal()
			if held, matched := holdsAnyPermissionAnywhere(c.Context(), lister, principal, perms...); held {
				reason = "scope"
				if matched != "" {
					missingPerm = matched
				}
			}
		}
	}
	return apierr.NewForbidden(code, message, reason, string(missingPerm), FixableByRoles(c, missingPerm))
}

// ContextForbiddenError builds a structured 403 apierr.Forbidden failure
// carrying reason ("scope" when held elsewhere, else "forbidden"),
// missing_permission, and fixable_by from ctx.
func ContextForbiddenError(ctx context.Context, perm authorization.Permission, scopes ...authorization.Scope) error {
	return contextForbiddenErrorWithCode(ctx, apierr.Forbidden, "insufficient permission", scopes, perm)
}

// ContextForbiddenAnyError builds a structured 403 apierr.Forbidden failure for
// operations that accept any of perms, detecting "scope" when the caller on ctx
// holds at least one of perms in another scope.
func ContextForbiddenAnyError(ctx context.Context, scopes []authorization.Scope, perms ...authorization.Permission) error {
	return contextForbiddenErrorWithCode(ctx, apierr.Forbidden, "insufficient permission", scopes, perms...)
}

// ContextPermissionRequiredError builds a structured 403 apierr.PermissionRequired
// failure carrying reason, missing_permission, and fixable_by from ctx.
func ContextPermissionRequiredError(ctx context.Context, message string, perm authorization.Permission, scopes ...authorization.Scope) error {
	return contextForbiddenErrorWithCode(ctx, apierr.PermissionRequired, message, scopes, perm)
}

// ForbiddenError builds a structured 403 apierr.Forbidden failure carrying
// reason ("scope" when held elsewhere, else "forbidden"), missing_permission
// and fixable_by.
func ForbiddenError(c fiber.Ctx, perm authorization.Permission, scopes ...authorization.Scope) error {
	return forbiddenErrorWithCode(c, apierr.Forbidden, "insufficient permission", scopes, perm)
}

// ForbiddenAnyError builds a structured 403 apierr.Forbidden failure for
// endpoints that accept any of perms, detecting "scope" when the caller holds
// at least one of perms in another scope.
func ForbiddenAnyError(c fiber.Ctx, scopes []authorization.Scope, perms ...authorization.Permission) error {
	return forbiddenErrorWithCode(c, apierr.Forbidden, "insufficient permission", scopes, perms...)
}

// PermissionRequiredError builds a structured 403 apierr.PermissionRequired
// failure carrying reason, missing_permission and fixable_by while preserving
// the existing error code and message.
func PermissionRequiredError(c fiber.Ctx, message string, perm authorization.Permission, scopes ...authorization.Scope) error {
	return forbiddenErrorWithCode(c, apierr.PermissionRequired, message, scopes, perm)
}
