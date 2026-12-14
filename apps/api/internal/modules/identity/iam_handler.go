package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// RegisterIAM mounts the role-administration API under the group's /iam
// prefix. Reading the catalog, roles and assignments needs iam.roles.read;
// changing roles and assignments needs their own manage permission.
func RegisterIAM(app fiber.Router, authenticator Authenticator, repository Repository) {
	iam := app.Group("/iam")
	iam.Get("/permissions", authenticator.Middleware(PermIAMRolesRead), repository.ListPermissions)
	iam.Get("/roles", authenticator.Middleware(PermIAMRolesRead), repository.ListRoles)
	iam.Post("/roles", authenticator.Middleware(PermIAMRolesManage), repository.CreateRole)
	iam.Post("/roles/:key/clone", authenticator.Middleware(PermIAMRolesManage), repository.CloneRole)
	iam.Patch("/roles/:key", authenticator.Middleware(PermIAMRolesManage), repository.UpdateRole)
	iam.Delete("/roles/:key", authenticator.Middleware(PermIAMRolesManage), repository.DeleteRole)
	iam.Get("/amount-limits", authenticator.Middleware(PermIAMAssignmentsManage), repository.ListAmountLimits)
	iam.Put("/amount-limits/:role", authenticator.Middleware(PermIAMAssignmentsManage), repository.UpdateAmountLimit)
	iam.Get("/assignments", authenticator.Middleware(PermIAMRolesRead), repository.ListRoleAssignments)
	iam.Post("/assignments", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMAssignmentsManage), repository.CreateRoleAssignment)
	iam.Patch("/assignments/:id", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMAssignmentsManage), repository.UpdateRoleAssignment)
	iam.Delete("/assignments/:id", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMAssignmentsManage), repository.DeleteRoleAssignment)
	iam.Put("/members/:subject/display-name", authenticator.Middleware(PermIAMAssignmentsManage), repository.UpdateAccountDisplayName)
	iam.Get("/members/:subject/offboarding", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMMembersSuspend), repository.GetOffboarding)
	iam.Post("/members/:subject/offboarding/handover", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMMembersSuspend), repository.HandoverOffboarding)
	iam.Get("/audit", authenticator.Middleware(PermIAMAuditRead), repository.ListAudit)
	iam.Get("/mcp-audit", authenticator.Middleware(PermIAMAuditRead), repository.ListMCPAudit)
	iam.Get("/mcp-settings", authenticator.Middleware(PermIAMRolesRead), repository.GetMCPSettings)
	iam.Put("/mcp-settings", authenticator.Middleware(PermIAMAssignmentsManage), repository.UpdateMCPSettings)
	iam.Get("/access-requests", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMAssignmentsManage), repository.ListAccessRequests)
	iam.Post("/access-requests/:id/resolve", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMAssignmentsManage), repository.ResolveAccessRequest)
	app.Post("/me/access-requests", authenticator.Middleware(""), repository.CreateAccessRequest)
	iam.Get("/review/permissions/:permission", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMReviewRead), repository.ReviewPermission)
	iam.Get("/review/members/:subject", authenticator.MiddlewareAnyScopedAcrossSites(nil, PermIAMReviewRead), repository.ReviewMember)
}

// IAMPermission is one catalog entry with its full IAM design metadata.
type IAMPermission struct {
	Key                 string   `json:"key"`
	Module              string   `json:"module"`
	TitleFA             string   `json:"title_fa"`
	TitleEN             string   `json:"title_en"`
	Description         string   `json:"description"`
	DescriptionFA       string   `json:"description_fa"`
	DescriptionEN       string   `json:"description_en"`
	Risk                string   `json:"risk"`
	Scopes              []string `json:"scopes"`
	Implies             []string `json:"implies"`
	RequiresModule      string   `json:"requires_module,omitempty"`
	SensitiveFields     []string `json:"sensitive_fields,omitempty"`
	Privileged          bool     `json:"privileged"`
	SupportsAmountLimit bool     `json:"supports_amount_limit"`
}

// IAMPermissionGroup groups catalog permissions by module.
type IAMPermissionGroup struct {
	Module      string          `json:"module"`
	Permissions []IAMPermission `json:"permissions"`
}

// IAMRole is one role definition with its permission keys.
type IAMRole struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	System      bool     `json:"system"`
	Permissions []string `json:"permissions"`
	Grantable   bool     `json:"grantable"`
}

// IAMAssignment is one role grant. Scope is absent when the grant is
// organization-wide.
type IAMAssignment struct {
	ID                  string           `json:"id"`
	Subject             string           `json:"subject"`
	Role                string           `json:"role"`
	Scope               *AssignmentScope `json:"scope,omitempty"`
	ExpiresAt           *time.Time       `json:"expires_at,omitempty"`
	MaxAmountMinorUnits *int64           `json:"max_amount_minor_units,omitempty"`
	// MaxAmountSource is explicit or org_default. MaxAmountMinorUnits is the explicit
	// value only; EffectiveMaxAmountMinorUnits is the limit the grant applies.
	MaxAmountSource string `json:"max_amount_source"`
	// EffectiveMaxAmountMinorUnits is nil when the grant has no limit.
	EffectiveMaxAmountMinorUnits *int64 `json:"effective_max_amount_minor_units"`
}

type roleInput struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Reason      string   `json:"reason"`
}

type roleCloneInput struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type rolePatch struct {
	Name        *string   `json:"name"`
	Permissions *[]string `json:"permissions"`
	Reason      string    `json:"reason"`
}

type assignmentInput struct {
	Subject             string           `json:"subject"`
	Role                string           `json:"role"`
	Scope               *AssignmentScope `json:"scope"`
	ExpiresAt           json.RawMessage  `json:"expires_at"`
	MaxAmountMinorUnits json.RawMessage  `json:"max_amount_minor_units"`
	MaxAmount           json.RawMessage  `json:"max_amount"`
	MaxAmountSource     string           `json:"max_amount_source"`
	Reason              string           `json:"reason"`
}

type assignmentPatch struct {
	ExpiresAt           json.RawMessage `json:"expires_at"`
	MaxAmountMinorUnits json.RawMessage `json:"max_amount_minor_units"`
	MaxAmount           json.RawMessage `json:"max_amount"`
	MaxAmountSource     string          `json:"max_amount_source"`
	Reason              string          `json:"reason"`
}

// ListPermissions returns the permission catalog grouped by module and
// filtered to modules enabled for the organization.
func (r Repository) ListPermissions(c fiber.Ctx) error {
	specs := RegisteredPermissions()
	if _, err := NewCatalogFromSpecs(specs); err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}

	var enabledSet map[string]bool
	var switchableSet map[string]bool
	if r.Modules != nil {
		enabled, err := r.Modules(c.Context(), PrincipalFromCtx(c).OrgID)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load enabled modules")
		}
		enabledSet = make(map[string]bool, len(enabled))
		for _, module := range enabled {
			enabledSet[module] = true
		}
		switchableSet = make(map[string]bool, len(r.SwitchableModules))
		for _, module := range r.SwitchableModules {
			switchableSet[module] = true
		}
	}

	byModule := make(map[string][]IAMPermission)
	for _, spec := range specs {
		if switchableSet != nil {
			if switchableSet[spec.Module] && !enabledSet[spec.Module] {
				continue
			}
			if spec.RequiresModule != "" && switchableSet[spec.RequiresModule] && !enabledSet[spec.RequiresModule] {
				continue
			}
		}
		byModule[spec.Module] = append(byModule[spec.Module], iamPermission(spec))
	}

	modules := make([]string, 0, len(byModule))
	for module := range byModule {
		modules = append(modules, module)
	}
	sort.Strings(modules)

	groups := make([]IAMPermissionGroup, 0, len(modules))
	for _, module := range modules {
		perms := byModule[module]
		sort.Slice(perms, func(i, j int) bool { return perms[i].Key < perms[j].Key })
		groups = append(groups, IAMPermissionGroup{
			Module:      module,
			Permissions: perms,
		})
	}
	return c.JSON(groups)
}

func iamPermission(spec PermissionSpec) IAMPermission {
	scopes := make([]string, len(spec.Scopes))
	for i, scope := range spec.Scopes {
		scopes[i] = string(scope)
	}
	implies := make([]string, len(spec.Implies))
	for i, implied := range spec.Implies {
		implies[i] = string(implied)
	}
	var sensitive []string
	if len(spec.SensitiveFields) > 0 {
		sensitive = append([]string(nil), spec.SensitiveFields...)
	}
	return IAMPermission{
		Key:                 string(spec.Key),
		Module:              spec.Module,
		TitleFA:             spec.TitleFA,
		TitleEN:             spec.TitleEN,
		Description:         spec.DescriptionEN,
		DescriptionFA:       spec.DescriptionFA,
		DescriptionEN:       spec.DescriptionEN,
		Risk:                string(spec.Risk),
		Scopes:              scopes,
		Implies:             implies,
		RequiresModule:      spec.RequiresModule,
		SensitiveFields:     sensitive,
		Privileged:          spec.Privileged,
		SupportsAmountLimit: spec.SupportsAmountLimit,
	}
}

// ListRoles returns every role a tenant caller can see in its organization, with
// grantable indicating whether the caller can assign that role (organization-wide
// or at any of their assigned sites). The Manova-only developer role is omitted;
// its assignments still appear on the member and assignment views.
func (r Repository) ListRoles(c fiber.Ctx) error {
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list roles")
	}
	grantEvaluator, err := r.newRoleGrantEvaluator(c, roles)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	result := make([]IAMRole, 0, len(roles))
	for _, role := range roles {
		if manovaOnlyRole(role.Key) {
			continue
		}
		item := iamRole(role)
		item.Grantable = grantEvaluator(role.Key)
		result = append(result, item)
	}
	return c.JSON(result)
}

func (r Repository) newRoleGrantEvaluator(c fiber.Ctx, roles []RoleDefinition) (func(roleKey string) bool, error) {
	if r.Store == nil {
		return func(string) bool { return false }, nil
	}
	principal := PrincipalFromCtx(c)
	if principal.Subject == "" {
		return func(string) bool { return false }, nil
	}
	assignments, err := r.Store.ListRoleAssignmentEntries(c.Context(), principal.Subject)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check role permissions")
	}
	now := time.Now().UTC()
	if pg, ok := r.Store.(*PostgresAccessStore); ok {
		now = pg.now()
	}
	granted := make([]authorization.Assignment, 0, len(assignments))
	siteScopes := make([]authorization.Scope, 0)
	seenSites := make(map[string]struct{})
	for _, entry := range assignments {
		if entry.ExpiresAt != nil && !entry.ExpiresAt.After(now) {
			continue
		}
		granted = append(granted, authorization.Assignment{
			OrgID: principal.OrgID.String(), Subject: entry.Subject, RoleKey: entry.Role,
			Scope: authorization.Scope{Type: entry.ScopeType, ID: entry.ScopeID},
		})
		if entry.ScopeType == string(ScopeSite) && entry.ScopeID != "" {
			if _, ok := seenSites[entry.ScopeID]; !ok {
				seenSites[entry.ScopeID] = struct{}{}
				siteScopes = append(siteScopes, authorization.Scope{Type: string(ScopeSite), ID: entry.ScopeID})
			}
		}
	}
	if len(granted) == 0 {
		return func(string) bool { return false }, nil
	}
	catalog, err := NewCatalog()
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	definitions := make([]authorization.RoleDef, 0, len(roles))
	for _, role := range roles {
		definitions = append(definitions, authorization.RoleDef{
			Key: role.Key, System: role.System, Permissions: CanonicalPermissions(role.Permissions),
		})
	}
	canManageAdmins, err := ContextHasPermission(c.Context(), PermUsersAdminsManage)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check role permissions")
	}
	return func(roleKey string) bool {
		if manovaOnlyRole(roleKey) {
			return false
		}
		if privilegedRole(roles, roleKey) && !canManageAdmins {
			return false
		}
		target := authorization.Assignment{
			OrgID: principal.OrgID.String(), Subject: principal.Subject, RoleKey: roleKey,
		}
		if ok, err := canGrantWithScopes(c.Context(), catalog, granted, definitions, target, r.ScopeContainment); err == nil && ok {
			return true
		}
		for _, scope := range siteScopes {
			scopedTarget := authorization.Assignment{
				OrgID: principal.OrgID.String(), Subject: principal.Subject, RoleKey: roleKey, Scope: scope,
			}
			if ok, err := canGrantWithScopes(c.Context(), catalog, granted, definitions, scopedTarget, r.ScopeContainment); err == nil && ok {
				return true
			}
		}
		return false
	}, nil
}

// CreateRole creates a custom role from the permission catalog. The caller
// must hold every permission they put in the role.
func (r Repository) CreateRole(c fiber.Ctx) error {
	var request roleInput
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "role body is invalid")
	}
	key, name, permissions, err := normalizeRole(request.Key, request.Name, request.Permissions)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	for _, role := range roles {
		if role.Key == key {
			return middleware.RespondError(c, fiber.StatusConflict, apierr.RoleExists, "a role with this key already exists")
		}
	}
	definition := RoleDefinition{Key: key, Name: name, Permissions: permissions}
	roles = replaceRoleDefinition(roles, definition)
	if err := r.requireCanGrant(c, roles, key, "", ""); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(request.Reason, permissionsRequireAuditReason(permissions))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.Store.CreateRoleDefinition(withAuditReason(c.Context(), reason), definition, Subject(c)); err != nil {
		if errors.Is(err, ErrRoleExists) {
			return middleware.RespondError(c, fiber.StatusConflict, apierr.RoleExists, "a role with this key already exists")
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create role")
	}
	return c.Status(fiber.StatusCreated).JSON(iamRole(definition))
}

// CloneRole creates a custom role from an existing role template or custom
// role. The caller must be able to grant every cloned permission and hold
// users.admins.manage when the source role is privileged.
func (r Repository) CloneRole(c fiber.Ctx) error {
	sourceKey := strings.TrimSpace(c.Params("key"))
	if sourceKey == "" || len(sourceKey) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	var request roleCloneInput
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "role body is invalid")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	source, found := findRoleDefinition(roles, sourceKey)
	if !found {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if err := requireTenantManageable(roles, sourceKey); err != nil {
		return middleware.RespondFailure(c, err)
	}
	key, name, permissions, err := normalizeRole(request.Key, request.Name, permissionsToStrings(source.Permissions))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if _, exists := findRoleDefinition(roles, key); exists {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.RoleExists, "a role with this key already exists")
	}
	definition := RoleDefinition{Key: key, Name: name, Permissions: permissions}
	rolesWithClone := replaceRoleDefinition(roles, definition)
	if err := requirePrivilegedGrant(c, roles, sourceKey); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.requireCanGrant(c, rolesWithClone, key, "", ""); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, rolesWithClone, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(request.Reason, permissionsRequireAuditReason(permissions))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.Store.CloneRoleDefinition(withAuditReason(c.Context(), reason), sourceKey, definition, Subject(c)); err != nil {
		return roleWriteError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(iamRole(definition))
}

// UpdateRole changes a custom role. System roles are immutable.
func (r Repository) UpdateRole(c fiber.Ctx) error {
	var request rolePatch
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "role body is invalid")
	}
	if request.Name == nil && request.Permissions == nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "name or permissions is required")
	}
	key := strings.TrimSpace(c.Params("key"))
	if key == "" || len(key) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	index := -1
	for i, role := range roles {
		if role.Key == key {
			index = i
			break
		}
	}
	if index < 0 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	existing := roles[index]
	if err := requireTenantManageable(roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if existing.System {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.SystemRole, "system roles cannot be changed")
	}
	name := existing.Name
	if request.Name != nil {
		name = *request.Name
	}
	rawPermissions := permissionsToStrings(existing.Permissions)
	if request.Permissions != nil {
		rawPermissions = *request.Permissions
	}
	key, name, permissions, err := normalizeRole(key, name, rawPermissions)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	// A privileged role stays privileged only for users.admins.manage holders:
	// the current definition is checked before the replacement, the new
	// permission set after it.
	if err := requirePrivilegedGrant(c, roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	definition := RoleDefinition{Key: key, Name: name, Permissions: permissions}
	roles = replaceRoleDefinition(roles, definition)
	if err := r.requireCanGrant(c, roles, key, "", ""); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(request.Reason, permissionsRequireAuditReason(existing.Permissions) || permissionsRequireAuditReason(permissions))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.Store.UpdateRoleDefinition(withAuditReason(c.Context(), reason), key, name, permissions, Subject(c)); err != nil {
		return roleWriteError(c, err)
	}
	return c.JSON(iamRole(definition))
}

// DeleteRole removes a custom role. Without move_to, an assigned role is
// refused with 409 role_in_use. With move_to, holders are atomically reassigned
// to the target role before the custom role is deleted.
func (r Repository) DeleteRole(c fiber.Ctx) error {
	key := strings.TrimSpace(c.Params("key"))
	if key == "" || len(key) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	moveTo := strings.TrimSpace(c.Query("move_to"))
	rawReason := c.Query("reason")
	if len(c.Body()) > 0 {
		var body struct {
			MoveTo string `json:"move_to"`
			Reason string `json:"reason"`
		}
		if err := c.Bind().Body(&body); err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "role body is invalid")
		}
		if moveTo == "" {
			moveTo = strings.TrimSpace(body.MoveTo)
		}
		if strings.TrimSpace(rawReason) == "" {
			rawReason = body.Reason
		}
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	source, found := findRoleDefinition(roles, key)
	if !found {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if err := requireTenantManageable(roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if source.System {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.SystemRole, "system roles cannot be changed")
	}
	if moveTo == "" {
		if err := requirePrivilegedGrant(c, roles, key); err != nil {
			return middleware.RespondFailure(c, err)
		}
		if err := r.requireCanGrant(c, roles, key, "", ""); err != nil {
			return middleware.RespondFailure(c, err)
		}
		reason, err := normalizeAuditReason(rawReason, roleRequiresAuditReason(roles, key))
		if err != nil {
			return middleware.RespondFailure(c, err)
		}
		if err := r.Store.DeleteRoleDefinition(withAuditReason(c.Context(), reason), key, Subject(c)); err != nil {
			return roleWriteError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
	if len(moveTo) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if moveTo == key {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRole, "target role must differ from deleted role")
	}
	if _, found := findRoleDefinition(roles, moveTo); !found {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if err := requirePrivilegedGrant(c, roles, key); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, moveTo); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.requireCanGrant(c, roles, moveTo, "", ""); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(rawReason, roleRequiresAuditReason(roles, key) || roleRequiresAuditReason(roles, moveTo))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.Store.DeleteRoleDefinitionWithMove(withAuditReason(c.Context(), reason), key, moveTo, Subject(c)); err != nil {
		var failure *middleware.Failure
		if errors.As(err, &failure) {
			return middleware.RespondFailure(c, err)
		}
		return roleWriteError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ListRoleAssignments returns every grant held by one subject.
func (r Repository) ListRoleAssignments(c fiber.Ctx) error {
	subject := strings.TrimSpace(c.Query("subject"))
	if subject == "" || len(subject) > 128 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "subject is required and must be at most 128 characters")
	}
	entries, err := r.Store.ListRoleAssignmentEntries(c.Context(), subject)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list assignments")
	}
	result := make([]IAMAssignment, 0, len(entries))
	for _, entry := range entries {
		result = append(result, iamAssignment(entry))
	}
	return c.JSON(result)
}

// CreateRoleAssignment grants one role to one subject. The caller must be able
// to grant every permission of that role on the same scope and must hold
// users.admins.manage for a privileged role. The subject must be an active
// member of the organization in Orbit Auth.
func (r Repository) CreateRoleAssignment(c fiber.Ctx) error {
	var request assignmentInput
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "assignment body is invalid")
	}
	subject := strings.TrimSpace(request.Subject)
	if subject == "" || len(subject) > 128 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "subject is required and must be at most 128 characters")
	}
	roleKey := strings.TrimSpace(request.Role)
	if roleKey == "" || len(roleKey) > 64 {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	found := false
	for _, candidate := range roles {
		if candidate.Key == roleKey {
			found = true
			break
		}
	}
	if !found {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	}
	if err := requireTenantManageable(roles, roleKey); err != nil {
		return middleware.RespondFailure(c, err)
	}
	scopeType, scopeID, err := r.validateAssignmentScope(c.Context(), request.Scope)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	_, expiresAt, err := parseOptionalTimestamp(request.ExpiresAt)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	maxSet, maxAmount, err := parseThreeStateMaxAmount(request.MaxAmountMinorUnits, request.MaxAmount)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	source, explicitMax, err := limitForCreate(roleKey, maxSet, maxAmount, request.MaxAmountSource)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	effectiveMax, err := r.effectiveLimitFor(c, roleKey, source, explicitMax)
	if err != nil {
		return err
	}
	if err := r.requireCanGrantWithLimits(c, roles, roleKey, scopeType, scopeID, expiresAt, effectiveMax); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := validateRoleScopeSupport(roles, roleKey, scopeType); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, roleKey); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(request.Reason, roleRequiresAuditReason(roles, roleKey))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.requireActiveMember(c, subject); err != nil {
		return middleware.RespondFailure(c, err)
	}
	entry, err := r.Store.CreateRoleAssignmentEntry(c.Context(), CreateRoleAssignmentInput{
		Subject: subject, Role: roleKey, ScopeType: scopeType, ScopeID: scopeID,
		ExpiresAt: expiresAt, MaxAmountMinorUnits: explicitMax, MaxAmountSet: true, MaxAmountSource: source,
		ActorSubject: Subject(c),
		Reason:       reason,
	})
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		if errors.Is(err, ErrRoleNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create assignment")
	}
	return c.Status(fiber.StatusCreated).JSON(iamAssignment(entry))
}

// UpdateRoleAssignment updates or clears expires_at and/or
// max_amount_minor_units on one existing role assignment.
func (r Repository) UpdateRoleAssignment(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
	}
	var request assignmentPatch
	if err := c.Bind().Body(&request); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "assignment patch body is invalid")
	}
	setExpires, expiresAt, err := parseOptionalTimestamp(request.ExpiresAt)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	setMaxAmount, maxAmount, err := parseThreeStateMaxAmount(request.MaxAmountMinorUnits, request.MaxAmount)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	setSource := request.MaxAmountSource != ""
	if !setExpires && !setMaxAmount && !setSource {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "At least one of expires_at, max_amount_minor_units or max_amount_source is required.")
	}

	assignment, err := r.Store.GetRoleAssignmentEntry(c.Context(), id)
	switch {
	case errors.Is(err, ErrAssignmentNotFound):
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load assignment")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	if err := requireTenantManageable(roles, assignment.Role); err != nil {
		return middleware.RespondFailure(c, err)
	}
	nextExpires := assignment.ExpiresAt
	if setExpires {
		nextExpires = expiresAt
	}
	nextSource, nextExplicit, setValue, err := limitForPatch(assignment, setMaxAmount, maxAmount, setSource, request.MaxAmountSource)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	// An explicit assignment that keeps its value checks against that value, which
	// is also its effective limit.
	explicitForCheck := nextExplicit
	if nextSource == MaxAmountSourceExplicit && !setValue {
		explicitForCheck = assignment.MaxAmountMinorUnits
	}
	nextMaxAmount, err := r.effectiveLimitFor(c, assignment.Role, nextSource, explicitForCheck)
	if err != nil {
		return err
	}
	if err := r.requireCanGrantWithLimits(c, roles, assignment.Role, assignment.ScopeType, assignment.ScopeID, nextExpires, nextMaxAmount); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, assignment.Role); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(request.Reason, roleRequiresAuditReason(roles, assignment.Role))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	updated, err := r.Store.UpdateRoleAssignmentEntry(c.Context(), UpdateRoleAssignmentInput{
		ID:                  id,
		SetExpiresAt:        setExpires,
		ExpiresAt:           expiresAt,
		SetMaxAmount:        setValue,
		MaxAmountMinorUnits: nextExplicit,
		MaxAmountSource:     nextSource,
		ActorSubject:        Subject(c),
		Reason:              reason,
	})
	if err != nil {
		if errors.Is(err, ErrAssignmentNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update assignment")
	}
	return c.JSON(iamAssignment(updated))
}

// DeleteRoleAssignment revokes one grant by id. The caller must be able to grant
// the revoked role on its scope and, for a privileged role, must hold
// users.admins.manage. An id outside the caller's organization is not found.
func (r Repository) DeleteRoleAssignment(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
	}
	rawReason := c.Query("reason")
	if strings.TrimSpace(rawReason) == "" && len(c.Body()) > 0 {
		var body struct {
			Reason string `json:"reason"`
		}
		if err := c.Bind().Body(&body); err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAssignment, "assignment delete body is invalid")
		}
		rawReason = body.Reason
	}
	assignment, err := r.Store.GetRoleAssignmentEntry(c.Context(), id)
	switch {
	case errors.Is(err, ErrAssignmentNotFound):
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
	case err != nil:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load assignment")
	}
	roles, err := r.Store.ListRoleDefinitions(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load roles")
	}
	if err := requireTenantManageable(roles, assignment.Role); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.requireCanGrant(c, roles, assignment.Role, assignment.ScopeType, assignment.ScopeID); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := requirePrivilegedGrant(c, roles, assignment.Role); err != nil {
		return middleware.RespondFailure(c, err)
	}
	reason, err := normalizeAuditReason(rawReason, roleRequiresAuditReason(roles, assignment.Role))
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.Store.DeleteRoleAssignmentEntry(withAuditReason(c.Context(), reason), id, Subject(c)); err != nil {
		switch {
		case errors.Is(err, ErrAssignmentNotFound):
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.AssignmentNotFound, "assignment not found")
		case errors.Is(err, ErrLastAdmin):
			return middleware.RespondError(c, fiber.StatusConflict, apierr.LastAdmin, "at least one Falak admin must remain assigned")
		case errors.Is(err, ErrLastOwner):
			return middleware.RespondError(c, fiber.StatusConflict, apierr.LastOwner, "at least one owner must remain assigned")
		default:
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to delete assignment")
		}
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// UpdateAccountDisplayName lets a Falak member manager name another account.
// Only a holder of users.admins.manage can rename an Admin or Developer account.
func (r Repository) UpdateAccountDisplayName(c fiber.Ctx) error {
	var request struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(400, apierr.DisplayNameRequired, "display_name is required")
	}
	name, err := normalizeDisplayName(request.DisplayName)
	if err != nil {
		return err
	}
	subject := strings.TrimSpace(c.Params("subject"))
	if subject == "" || len(subject) > 128 {
		return apierr.New(400, apierr.InvalidSubject, "invalid subject")
	}
	ctx := c.Context()
	canManageAdmins, err := ContextHasPermission(ctx, PermUsersAdminsManage)
	if err != nil {
		return apierr.New(500, apierr.InternalError, "unable to save display name")
	}
	if !canManageAdmins {
		targetIsAdmin, err := r.Store.SubjectIsAdmin(ctx, subject)
		if err != nil {
			return apierr.New(500, apierr.InternalError, "unable to save display name")
		}
		if targetIsAdmin {
			return apierr.New(fiber.StatusForbidden, apierr.AccountRenameForbidden, "cannot rename admin or developer accounts")
		}
	}
	found, err := r.Store.UpdateDisplayName(ctx, subject, name)
	if err != nil {
		return apierr.New(500, apierr.InternalError, "unable to save display name")
	}
	if !found {
		return apierr.New(404, apierr.NotFound, "account not found")
	}
	return c.JSON(fiber.Map{"subject": subject, "display_name": name})
}

// IAMAuditPage is one newest-first page of the access audit log. next_cursor
// is absent on the last page.
type IAMAuditPage struct {
	Items      []IAMAuditEntry `json:"items"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	Total      int             `json:"total"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

// ListAudit returns one page of the caller organization's access changes.
// cursor pages from the previous response; page/page_size remain supported for
// the shared list contract.
func (r Repository) ListAudit(c fiber.Ctx) error {
	cursor, err := ParseAuditCursor(c.Query("cursor"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidCursor, "cursor is invalid")
	}
	action := strings.TrimSpace(c.Query("action"))
	if len(action) > 64 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidAction, "action must be at most 64 characters")
	}
	subject := strings.TrimSpace(c.Query("subject"))
	if len(subject) > 256 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "subject must be at most 256 characters")
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	query := AuditQuery{Action: action, Subject: subject, Cursor: cursor, PageSize: page.PageSize}
	if cursor == nil {
		query.Offset = page.Offset()
	}
	entries, total, err := r.Store.ListAuditEntries(c.Context(), query)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list access audit")
	}
	hasMore := len(entries) > page.PageSize
	if hasMore {
		entries = entries[:page.PageSize]
	}
	result := IAMAuditPage{Items: entries, Page: page.Page, PageSize: page.PageSize, Total: total}
	if hasMore {
		last := entries[len(entries)-1]
		result.NextCursor = EncodeAuditCursor(AuditCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return c.JSON(result)
}

// validateAssignmentScope normalizes and validates the optional scope shared
// by role assignment endpoints.
func (r Repository) validateAssignmentScope(ctx context.Context, scope *AssignmentScope) (string, string, error) {
	scopeType, scopeID, err := assignmentScope(scope)
	if err != nil {
		return "", "", err
	}
	switch scopeType {
	case "":
		return scopeType, scopeID, nil
	case string(ScopeSite):
		siteID, err := uuid.Parse(scopeID)
		if err != nil || siteID == uuid.Nil {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.SiteNotFound, Message: "site not found"}
		}
		if r.Sites == nil {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.SiteNotFound, Message: "site not found"}
		}
		exists, err := r.Sites.SiteExists(ctx, siteID)
		if err != nil {
			return "", "", apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to validate site scope")
		}
		if !exists {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.SiteNotFound, Message: "site not found"}
		}
		return scopeType, scopeID, nil
	case string(ScopeLocation):
		locationID, err := uuid.Parse(scopeID)
		if err != nil || locationID == uuid.Nil {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.LocationNotFound, Message: "location not found"}
		}
		if r.Locations == nil {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.LocationNotFound, Message: "location not found"}
		}
		exists, err := r.Locations.LocationExists(ctx, locationID)
		if err != nil {
			return "", "", apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to validate location scope")
		}
		if !exists {
			return "", "", &middleware.Failure{Status: fiber.StatusNotFound, Code: apierr.LocationNotFound, Message: "location not found"}
		}
		return scopeType, scopeID, nil
	default:
		return "", "", &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidScope, Message: "scope.type must be site or location"}
	}
}

// validateRoleScopeSupport ensures every permission in the target role
// supports the requested assignment scope (IAM §3.1).
func validateRoleScopeSupport(roles []RoleDefinition, roleKey, scopeType string) error {
	if scopeType == "" {
		return nil
	}
	var target *RoleDefinition
	for i := range roles {
		if roles[i].Key == roleKey {
			target = &roles[i]
			break
		}
	}
	if target == nil {
		return nil
	}
	specs := registeredSpecsByKey()
	for _, permission := range target.Permissions {
		canonical := CanonicalPermission(permission)
		spec, ok := specs[canonical]
		if !ok {
			continue
		}
		if !spec.SupportsScope(ScopeType(scopeType)) {
			return &middleware.Failure{
				Status:  fiber.StatusBadRequest,
				Code:    apierr.InvalidScope,
				Message: fmt.Sprintf("permission %s cannot be granted at %s scope", canonical, scopeType),
			}
		}
	}
	return nil
}

// requireCanGrant enforces ADR-045 D7 for a role definition and, when
// assigning, for one target scope.
func (r Repository) requireCanGrant(c fiber.Ctx, roles []RoleDefinition, roleKey, scopeType, scopeID string) error {
	_, _, _, err := r.evaluateCanGrant(c, roles, roleKey, scopeType, scopeID)
	return err
}

// requireCanGrantWithLimits enforces ADR-045 D7 plus assignment expiry and
// amount-limit delegation rules: a granter cannot grant a higher limit or
// unlimited when limited, and cannot grant a later expiry or no-expiry when
// expiring.
func (r Repository) requireCanGrantWithLimits(c fiber.Ctx, roles []RoleDefinition, roleKey, scopeType, scopeID string, targetExpiresAt *time.Time, targetMaxAmount *int64) error {
	activeGranter, catalog, definitions, err := r.evaluateCanGrant(c, roles, roleKey, scopeType, scopeID)
	if err != nil {
		return err
	}
	targetRole, found := findRoleDefinition(roles, roleKey)
	if !found {
		return escalationFixable(roles, roleKey)
	}
	var parentSiteID uuid.UUID
	if scopeType == string(ScopeLocation) && r.ScopeContainment != nil {
		if locID, parseErr := uuid.Parse(scopeID); parseErr == nil && locID != uuid.Nil {
			siteID, ok, lookupErr := resolveLocationSite(c.Context(), r.ScopeContainment, PrincipalFromCtx(c).OrgID.String(), locID)
			if lookupErr != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check scope containment")
			}
			if ok {
				parentSiteID = siteID
			}
		}
	}

	rolePermsByKey := make(map[string][]authorization.Permission, len(definitions))
	for _, def := range definitions {
		rolePermsByKey[def.Key] = def.Permissions
	}
	impliesByKey := catalogImpliesMap(catalog)
	specs := registeredSpecsByKey()

	for _, rawPerm := range targetRole.Permissions {
		perm := CanonicalPermission(rawPerm)
		spec := specs[perm]

		hasUnlimitedExpiry := false
		var maxGranterExpiry *time.Time
		hasUnlimitedAmount := false
		var maxGranterAmount *int64
		matched := false

		for _, entry := range activeGranter {
			if !assignmentScopeCovers(entry, scopeType, scopeID, parentSiteID) {
				continue
			}
			if !rolePermsGrant(impliesByKey, rolePermsByKey[entry.Role], perm) {
				continue
			}
			matched = true
			if entry.ExpiresAt == nil {
				hasUnlimitedExpiry = true
			} else if maxGranterExpiry == nil || entry.ExpiresAt.After(*maxGranterExpiry) {
				t := entry.ExpiresAt.UTC()
				maxGranterExpiry = &t
			}
			if entry.MaxAmountMinorUnits == nil {
				hasUnlimitedAmount = true
			} else if maxGranterAmount == nil || *entry.MaxAmountMinorUnits > *maxGranterAmount {
				v := *entry.MaxAmountMinorUnits
				maxGranterAmount = &v
			}
		}
		if !matched {
			return escalationFixable(roles, roleKey)
		}
		if !hasUnlimitedExpiry {
			if targetExpiresAt == nil || targetExpiresAt.UTC().After(*maxGranterExpiry) {
				return escalationFixable(roles, roleKey)
			}
		}
		if spec.SupportsAmountLimit && !hasUnlimitedAmount {
			if targetMaxAmount == nil || *targetMaxAmount > *maxGranterAmount {
				return escalationFixable(roles, roleKey)
			}
		}
	}
	return nil
}

func (r Repository) evaluateCanGrant(c fiber.Ctx, roles []RoleDefinition, roleKey, scopeType, scopeID string) ([]AssignmentEntry, *authorization.Catalog, []authorization.RoleDef, error) {
	principal := PrincipalFromCtx(c)
	assignments, err := r.Store.ListRoleAssignmentEntries(c.Context(), principal.Subject)
	if err != nil {
		return nil, nil, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check role escalation")
	}
	now := time.Now().UTC()
	if pg, ok := r.Store.(*PostgresAccessStore); ok {
		now = pg.now()
	}
	active := make([]AssignmentEntry, 0, len(assignments))
	granted := make([]authorization.Assignment, 0, len(assignments))
	for _, entry := range assignments {
		if entry.ExpiresAt != nil && !entry.ExpiresAt.After(now) {
			continue
		}
		active = append(active, entry)
		granted = append(granted, authorization.Assignment{
			OrgID: principal.OrgID.String(), Subject: entry.Subject, RoleKey: entry.Role,
			Scope: authorization.Scope{Type: entry.ScopeType, ID: entry.ScopeID},
		})
	}
	catalog, err := NewCatalog()
	if err != nil {
		return nil, nil, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	definitions := make([]authorization.RoleDef, 0, len(roles))
	for _, role := range roles {
		definitions = append(definitions, authorization.RoleDef{
			Key: role.Key, System: role.System, Permissions: CanonicalPermissions(role.Permissions),
		})
	}
	target := authorization.Assignment{
		OrgID: principal.OrgID.String(), Subject: principal.Subject, RoleKey: roleKey,
		Scope: authorization.Scope{Type: scopeType, ID: scopeID},
	}
	allowed, err := canGrantWithScopes(c.Context(), catalog, granted, definitions, target, r.ScopeContainment)
	if err != nil {
		return nil, nil, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check scope containment")
	}
	if !allowed {
		return nil, nil, nil, escalationFixable(roles, roleKey)
	}
	return active, catalog, definitions, nil
}

func assignmentScopeCovers(entry AssignmentEntry, targetType, targetID string, parentSiteID uuid.UUID) bool {
	if entry.ScopeType == "" {
		return true
	}
	if targetType == "" {
		return false
	}
	if entry.ScopeType == targetType && entry.ScopeID == targetID {
		return true
	}
	return targetType == string(ScopeLocation) && parentSiteID != uuid.Nil &&
		entry.ScopeType == string(ScopeSite) && entry.ScopeID == parentSiteID.String()
}

func rolePermsGrant(impliesByKey map[authorization.Permission][]authorization.Permission, perms []authorization.Permission, target authorization.Permission) bool {
	for _, p := range perms {
		canonical := CanonicalPermission(p)
		if canonical == target {
			return true
		}
		for _, implied := range impliesByKey[canonical] {
			if CanonicalPermission(implied) == target {
				return true
			}
		}
	}
	return false
}

// privilegedPermission reports whether holding permission alone makes a role
// privileged: any iam.* or users.* permission except a read-only one (a key
// ending in .read).
func privilegedPermission(permission authorization.Permission) bool {
	value := string(permission)
	if !strings.HasPrefix(value, "iam.") && !strings.HasPrefix(value, "users.") {
		return false
	}
	return !strings.HasSuffix(value, ".read")
}

// permissionsPrivileged reports whether any permission in the set is
// privileged. It is the permission half of privilegedRole and is also used on
// a role's permissions before and after a create or update.
func permissionsPrivileged(permissions []authorization.Permission) bool {
	for _, permission := range permissions {
		if privilegedPermission(permission) {
			return true
		}
	}
	return false
}

// privilegedRole reports whether granting or revoking roleKey needs
// users.admins.manage on top of requireCanGrant. The Owner, Admin and Developer
// roles are privileged, and so is any role that carries a privileged permission
// (see privilegedPermission). A role missing from roles is privileged too, so
// an unknown key fails closed.
func privilegedRole(roles []RoleDefinition, roleKey string) bool {
	switch roleKey {
	case string(RoleOwner), string(RoleAdmin), string(RoleDeveloper):
		return true
	}
	for _, role := range roles {
		if role.Key == roleKey {
			return permissionsPrivileged(role.Permissions)
		}
	}
	return true
}

// manovaOnlyRole reports whether roleKey is a Manova system role that no tenant
// caller can grant, revoke, rename or clone, whatever permissions the caller
// holds. Only the staff path assigns it: cmd/assign-role and the staff API.
func manovaOnlyRole(roleKey string) bool {
	return roleKey == string(RoleDeveloper)
}

// requireTenantManageable refuses a Manova-only role for every tenant caller,
// including one that holds users.admins.manage. It uses the escalation code,
// so the structured 403 has the same shape as any other refused role. Handlers
// call it before any other check on the role, so the refusal does not depend
// on the caller's permissions.
func requireTenantManageable(roles []RoleDefinition, roleKey string) error {
	if !manovaOnlyRole(roleKey) {
		return nil
	}
	return escalationFixable(roles, roleKey)
}

// requirePrivilegedGrant refuses a privileged role unless the caller holds
// users.admins.manage organization-wide. It reuses the escalation code, so an
// Admin sees the same refusal for a privileged role as for a role it cannot
// grant. A Manova-only role is refused even to a holder of users.admins.manage.
func requirePrivilegedGrant(c fiber.Ctx, roles []RoleDefinition, roleKey string) error {
	if err := requireTenantManageable(roles, roleKey); err != nil {
		return err
	}
	if !privilegedRole(roles, roleKey) {
		return nil
	}
	allowed, err := ContextHasPermission(c.Context(), PermUsersAdminsManage)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check role escalation")
	}
	if allowed {
		return nil
	}
	return escalationFixable(roles, roleKey)
}

func iamRole(role RoleDefinition) IAMRole {
	permissions := permissionsToStrings(role.Permissions)
	return IAMRole{Key: role.Key, Name: role.Name, System: role.System, Permissions: permissions}
}

func iamAssignment(entry AssignmentEntry) IAMAssignment {
	result := IAMAssignment{
		ID:                           entry.ID.String(),
		Subject:                      entry.Subject,
		Role:                         entry.Role,
		ExpiresAt:                    entry.ExpiresAt,
		MaxAmountMinorUnits:          entry.explicitMaxAmount(),
		MaxAmountSource:              sourceOrExplicit(entry.MaxAmountSource),
		EffectiveMaxAmountMinorUnits: cloneInt64Ptr(entry.MaxAmountMinorUnits),
	}
	if entry.ScopeType != "" {
		result.Scope = &AssignmentScope{Type: entry.ScopeType, ID: entry.ScopeID}
	}
	return result
}

func parseOptionalTimestamp(raw json.RawMessage) (bool, *time.Time, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return false, nil, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return true, nil, nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "expires_at must be an RFC3339 timestamp or null"}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return true, nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "expires_at must be an RFC3339 timestamp or null"}
	}
	u := parsed.UTC()
	return true, &u, nil
}

func parseThreeStateMaxAmount(rawPrimary, rawAlias json.RawMessage) (bool, *int64, error) {
	setPrimary, valPrimary, err := parseOneMaxAmount(rawPrimary)
	if err != nil {
		return false, nil, err
	}
	setAlias, valAlias, err := parseOneMaxAmount(rawAlias)
	if err != nil {
		return false, nil, err
	}
	if setPrimary && setAlias {
		if (valPrimary == nil) != (valAlias == nil) || (valPrimary != nil && *valPrimary != *valAlias) {
			return false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "max_amount_minor_units and max_amount cannot conflict"}
		}
	}
	if setPrimary {
		return true, valPrimary, nil
	}
	if setAlias {
		return true, valAlias, nil
	}
	return false, nil, nil
}

func parseOneMaxAmount(raw json.RawMessage) (bool, *int64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return false, nil, nil
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return true, nil, nil
	}
	var v int64
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil || dec.More() || v < 0 {
		return false, nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidAssignment, Message: "max_amount_minor_units must be a non-negative integer or null"}
	}
	return true, &v, nil
}

func permissionsToStrings(permissions []authorization.Permission) []string {
	result := make([]string, len(permissions))
	for i, permission := range permissions {
		result[i] = string(permission)
	}
	sort.Strings(result)
	return result
}

// normalizeRole trims the key and name, deduplicates and sorts permissions and
// rejects anything outside the catalog.
func normalizeRole(key, name string, rawPermissions []string) (string, string, []authorization.Permission, error) {
	key = strings.TrimSpace(key)
	name = strings.Join(strings.Fields(name), " ")
	if key == "" || len(key) > 64 || name == "" || len([]rune(name)) > 120 {
		return "", "", nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidRole, Message: "role is invalid"}
	}
	catalog, err := NewCatalog()
	if err != nil {
		return "", "", nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load permission catalog")
	}
	seen := make(map[authorization.Permission]struct{}, len(rawPermissions))
	permissions := make([]authorization.Permission, 0, len(rawPermissions))
	for _, raw := range rawPermissions {
		permission := CanonicalPermission(authorization.Permission(strings.TrimSpace(raw)))
		if !catalog.Has(permission) {
			return "", "", nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.UnknownPermission, Message: "permission is not in the catalog"}
		}
		if _, exists := seen[permission]; exists {
			continue
		}
		seen[permission] = struct{}{}
		permissions = append(permissions, permission)
	}
	sort.Slice(permissions, func(i, j int) bool { return permissions[i] < permissions[j] })
	if err := authorization.ValidateRoles(catalog, []authorization.RoleDef{{Key: key, Permissions: permissions}}); err != nil {
		return "", "", nil, &middleware.Failure{Status: fiber.StatusBadRequest, Code: apierr.InvalidRole, Message: "role is invalid"}
	}
	return key, name, permissions, nil
}

func findRoleDefinition(roles []RoleDefinition, key string) (RoleDefinition, bool) {
	for _, role := range roles {
		if role.Key == key {
			return role, true
		}
	}
	return RoleDefinition{}, false
}

func replaceRoleDefinition(roles []RoleDefinition, definition RoleDefinition) []RoleDefinition {
	result := make([]RoleDefinition, 0, len(roles)+1)
	replaced := false
	for _, role := range roles {
		if role.Key == definition.Key {
			result = append(result, definition)
			replaced = true
			continue
		}
		result = append(result, role)
	}
	if !replaced {
		result = append(result, definition)
	}
	return result
}

func roleWriteError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrRoleNotFound):
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RoleNotFound, "role not found")
	case errors.Is(err, ErrRoleSystem):
		return middleware.RespondError(c, fiber.StatusConflict, apierr.SystemRole, "system roles cannot be changed")
	case errors.Is(err, ErrRoleInUse):
		return middleware.RespondError(c, fiber.StatusConflict, apierr.RoleInUse, "role is still assigned")
	case errors.Is(err, ErrRoleExists):
		return middleware.RespondError(c, fiber.StatusConflict, apierr.RoleExists, "a role with this key already exists")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update role")
	}
}
