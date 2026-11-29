package identity

import (
	"fmt"
	"sort"
	"sync"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// PermissionRisk classifies the impact of granting a permission. High and
// critical permissions are flagged in the role editor and audit log.
type PermissionRisk string

const (
	RiskLow      PermissionRisk = "low"
	RiskMedium   PermissionRisk = "medium"
	RiskHigh     PermissionRisk = "high"
	RiskCritical PermissionRisk = "critical"
)

// ScopeType identifies where a permission grant can apply.
type ScopeType string

const (
	ScopeOrg      ScopeType = "org"
	ScopeSite     ScopeType = "site"
	ScopeLocation ScopeType = "location"
)

// PermissionSpec declares one permission with its catalog metadata (IAM design
// §3.1). Each module defines its specs in its own permissions.go and registers
// them at startup.
type PermissionSpec struct {
	Key             authorization.Permission
	Module          string
	TitleFA         string
	TitleEN         string
	DescriptionFA   string
	DescriptionEN   string
	Risk            PermissionRisk
	Scopes          []ScopeType
	Implies         []authorization.Permission
	RequiresModule  string
	SensitiveFields []string
	Privileged      bool
}

// Validate verifies that a permission spec carries required catalog metadata.
func (s PermissionSpec) Validate() error {
	if s.Key == "" {
		return fmt.Errorf("permission key is required")
	}
	if s.Module == "" {
		return fmt.Errorf("permission %q module is required", s.Key)
	}
	if s.TitleFA == "" || s.TitleEN == "" {
		return fmt.Errorf("permission %q requires both fa and en titles", s.Key)
	}
	if s.DescriptionFA == "" || s.DescriptionEN == "" {
		return fmt.Errorf("permission %q requires both fa and en descriptions", s.Key)
	}
	switch s.Risk {
	case RiskLow, RiskMedium, RiskHigh, RiskCritical:
	default:
		return fmt.Errorf("permission %q has invalid risk %q", s.Key, s.Risk)
	}
	if len(s.Scopes) == 0 {
		return fmt.Errorf("permission %q requires at least one scope", s.Key)
	}
	for _, scope := range s.Scopes {
		switch scope {
		case ScopeOrg, ScopeSite, ScopeLocation:
		default:
			return fmt.Errorf("permission %q has invalid scope %q", s.Key, scope)
		}
	}
	return nil
}

// SupportsScope reports whether the permission may be granted at scopeType.
// Organization-wide grants ("") are always allowed when ScopeOrg is supported.
func (s PermissionSpec) SupportsScope(scopeType ScopeType) bool {
	if scopeType == "" {
		scopeType = ScopeOrg
	}
	for _, supported := range s.Scopes {
		if supported == scopeType {
			return true
		}
	}
	return false
}

func clonePermissionSpec(s PermissionSpec) PermissionSpec {
	if len(s.Scopes) > 0 {
		s.Scopes = append([]ScopeType(nil), s.Scopes...)
	}
	if len(s.Implies) > 0 {
		s.Implies = append([]authorization.Permission(nil), s.Implies...)
	}
	if len(s.SensitiveFields) > 0 {
		s.SensitiveFields = append([]string(nil), s.SensitiveFields...)
	}
	return s
}

var (
	registryMu    sync.RWMutex
	registrySpecs []PermissionSpec
)

// RegisterPermissions adds module permission specs to the process-wide
// catalog registry. Duplicate keys are caught when building the catalog.
func RegisterPermissions(specs ...PermissionSpec) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for _, spec := range specs {
		registrySpecs = append(registrySpecs, clonePermissionSpec(spec))
	}
}

// RegisteredPermissions returns a deterministic, key-sorted copy of all
// registered permission specs.
func RegisteredPermissions() []PermissionSpec {
	registryMu.RLock()
	defer registryMu.RUnlock()
	result := make([]PermissionSpec, 0, len(registrySpecs))
	for _, spec := range registrySpecs {
		result = append(result, clonePermissionSpec(spec))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Key < result[j].Key })
	return result
}

func init() {
	RegisterPermissions(identityPermissionSpecs...)
}

const (
	RoleDeveloper   = authorization.Role("developer")
	RoleSystemAdmin = RoleDeveloper
	// RoleOwner is Admin plus the ability to grant or revoke the Admin role.
	// It has no other privilege difference from Admin.
	RoleOwner      = authorization.Role("owner")
	RoleAdmin      = authorization.Role("admin")
	RoleSupervisor = authorization.Role("supervisor")
	RoleStaff      = authorization.Role("staff")

	// Granular permissions
	PermInventoryCatalogManage = authorization.Permission("inventory.catalog.manage")
	PermInventoryCatalogRead   = authorization.Permission("inventory.catalog.read")
	PermInventoryWrite         = authorization.Permission("inventory.write")
	PermInventoryBalanceRead   = authorization.Permission("inventory.balance.read")
	PermInventoryAdjust        = authorization.Permission("inventory.adjust")
	PermMovementsReadOwn       = authorization.Permission("movements.read.own")
	PermMovementsReadAll       = authorization.Permission("movements.read.all")
	PermExpensesRead           = authorization.Permission("expenses.read")
	PermExpensesWrite          = authorization.Permission("expenses.write")
	PermExpensesExport         = authorization.Permission("expenses.export")
	// Recording and voiding a payment moves money; it is narrower than editing
	// expense metadata so a future role can keep one without the other.
	PermExpensesPaymentsRecord   = authorization.Permission("expenses.payments.record")
	PermExpensesCategoriesManage = authorization.Permission("expenses.categories.manage")
	// Version history: reading shows every change to a expense; restoring
	// appends a new revision that copies an older one.
	PermExpensesHistoryRead    = authorization.Permission("expenses.history.read")
	PermExpensesHistoryRestore = authorization.Permission("expenses.history.restore")
	PermUsersStaffManage       = authorization.Permission("users.staff.manage")
	PermUsersAdminsManage      = authorization.Permission("users.admins.manage")
	PermSystemManage           = authorization.Permission("system.manage")
	PermReportsRead            = authorization.Permission("reports.read")
	// People holds payroll and KPI records, so reading and changing them are one
	// permission held by managers only. The People module is a subscription.
	PermPeopleManage = authorization.Permission("people.manage")
	// Branding is tenant configuration: any member reads it, while changing
	// the display name, palette or images is an administrative setting.
	PermSettingsBrandingManage = authorization.Permission("settings.branding.manage")
	// Module switches decide which product areas an organization runs. A holder
	// turns on or off any module its plan allows, and asks for an upgrade for the
	// rest.
	PermSettingsModulesManage = authorization.Permission("settings.modules.manage")
	// Role administration is its own IAM surface: reading the catalog and
	// roles is separate from creating roles and from assigning them.
	PermIAMRolesRead         = authorization.Permission("iam.roles.read")
	PermIAMRolesManage       = authorization.Permission("iam.roles.manage")
	PermIAMAssignmentsManage = authorization.Permission("iam.assignments.manage")
	PermIAMAuditRead         = authorization.Permission("iam.audit.read")

	// Legacy aliases
	PermissionCatalogManage  = PermInventoryCatalogManage
	PermissionInventoryRead  = PermInventoryCatalogRead
	PermissionInventoryWrite = PermInventoryWrite
	PermissionExpensesRead   = PermExpensesRead
	PermissionExpensesWrite  = PermExpensesWrite
	PermissionExpensesExport = PermExpensesExport
	PermissionRolesManage    = PermUsersStaffManage
	// PermissionExpensesPaymentsRecord guards recording and voiding payments.
	PermissionExpensesPaymentsRecord = PermExpensesPaymentsRecord
)

// identityPermissionSpecs declares the identity, user-admin, system and
// legacy-reports permissions owned by the core identity module.
var identityPermissionSpecs = []PermissionSpec{
	{
		Key:           PermUsersStaffManage,
		Module:        "users",
		TitleFA:       "تخصیص نقش کارکنان",
		TitleEN:       "Assign staff roles",
		DescriptionFA: "تخصیص نقش‌های کارکنان",
		DescriptionEN: "Assign staff roles",
		Risk:          RiskHigh,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermUsersAdminsManage,
		Module:        "users",
		TitleFA:       "تخصیص نقش مدیر",
		TitleEN:       "Assign admin roles",
		DescriptionFA: "تخصیص نقش‌های مدیر و توسعه‌دهنده",
		DescriptionEN: "Assign admin and developer roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermSystemManage,
		Module:        "system",
		TitleFA:       "مدیریت تنظیمات سیستم",
		TitleEN:       "Manage system settings",
		DescriptionFA: "مدیریت تنظیمات سیستم",
		DescriptionEN: "Manage system settings",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Privileged:    true,
	},
	{
		Key:           PermReportsRead,
		Module:        "reports",
		TitleFA:       "مشاهده گزارش‌ها",
		TitleEN:       "View reports",
		DescriptionFA: "مشاهدهٔ گزارش‌ها",
		DescriptionEN: "Read reports",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
	},
	{
		Key:           PermIAMRolesRead,
		Module:        "iam",
		TitleFA:       "مشاهده نقش‌ها",
		TitleEN:       "View roles and catalog",
		DescriptionFA: "مشاهدهٔ فهرست دسترسی، نقش‌ها و انتساب‌ها",
		DescriptionEN: "Read the permission catalog, roles and assignments",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
	},
	{
		Key:           PermIAMRolesManage,
		Module:        "iam",
		TitleFA:       "مدیریت نقش‌ها",
		TitleEN:       "Manage custom roles",
		DescriptionFA: "ساخت، ویرایش و حذف نقش‌های سفارشی",
		DescriptionEN: "Create, edit and delete custom roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg},
		Implies:       []authorization.Permission{PermIAMRolesRead},
		Privileged:    true,
	},
	{
		Key:           PermIAMAssignmentsManage,
		Module:        "iam",
		TitleFA:       "تخصیص نقش",
		TitleEN:       "Manage role assignments",
		DescriptionFA: "تخصیص و لغو نقش‌ها",
		DescriptionEN: "Assign and revoke roles",
		Risk:          RiskCritical,
		Scopes:        []ScopeType{ScopeOrg, ScopeSite},
		Implies:       []authorization.Permission{PermIAMRolesRead},
		Privileged:    true,
	},
	{
		Key:           PermIAMAuditRead,
		Module:        "iam",
		TitleFA:       "مشاهده رویدادها",
		TitleEN:       "View access audit log",
		DescriptionFA: "مشاهدهٔ گزارش تغییرات دسترسی",
		DescriptionEN: "Read the access-change audit log",
		Risk:          RiskLow,
		Scopes:        []ScopeType{ScopeOrg},
	},
}

// adminRolePermissions is the shared grant set behind both Admin and Owner.
// Owner derives from this list instead of repeating it, so the two roles cannot
// drift apart.
var adminRolePermissions = []authorization.Permission{
	PermInventoryCatalogManage,
	PermInventoryCatalogRead,
	PermInventoryBalanceRead,
	PermInventoryAdjust,
	PermInventoryWrite,
	PermMovementsReadAll,
	PermExpensesRead,
	PermExpensesWrite,
	PermExpensesExport,
	PermExpensesPaymentsRecord,
	PermExpensesCategoriesManage,
	PermExpensesHistoryRead,
	PermExpensesHistoryRestore,
	PermUsersStaffManage,
	PermReportsRead,
	PermPeopleManage,
	PermSettingsBrandingManage,
	PermIAMRolesRead,
	PermIAMRolesManage,
	PermIAMAssignmentsManage,
	PermIAMAuditRead,
}

// systemRoleDefs are the five system roles seeded from code. Their grants are
// the policy this product has always enforced; changing one here changes what
// every organization receives at the next sync.
var systemRoleDefs = []authorization.RoleDef{
	{
		Key:    string(RoleDeveloper),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogManage,
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermMovementsReadAll,
			PermMovementsReadOwn,
			PermExpensesRead,
			PermExpensesWrite,
			PermExpensesExport,
			PermExpensesPaymentsRecord,
			PermExpensesCategoriesManage,
			PermExpensesHistoryRead,
			PermExpensesHistoryRestore,
			PermUsersStaffManage,
			PermUsersAdminsManage,
			PermSystemManage,
			PermReportsRead,
			PermPeopleManage,
			PermSettingsBrandingManage,
			PermSettingsModulesManage,
			PermIAMRolesRead,
			PermIAMRolesManage,
			PermIAMAssignmentsManage,
			PermIAMAuditRead,
		},
	},
	{
		Key:    string(RoleOwner),
		System: true,
		// Owner is Admin plus users.admins.manage, which grants and revokes the
		// Admin role, and settings.modules.manage, which changes the modules the
		// organization runs and pays for (ADR-061).
		Permissions: withPermission(withPermission(adminRolePermissions, PermUsersAdminsManage), PermSettingsModulesManage),
	},
	{
		Key:         string(RoleAdmin),
		System:      true,
		Permissions: adminRolePermissions,
	},
	{
		Key:    string(RoleSupervisor),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermMovementsReadAll,
		},
	},
	{
		Key:    string(RoleStaff),
		System: true,
		Permissions: []authorization.Permission{
			PermInventoryCatalogRead,
			PermInventoryWrite,
			PermMovementsReadOwn,
		},
	},
}

// withPermission returns a copy of permissions with extra appended once.
func withPermission(permissions []authorization.Permission, extra authorization.Permission) []authorization.Permission {
	result := append([]authorization.Permission(nil), permissions...)
	for _, permission := range result {
		if permission == extra {
			return result
		}
	}
	return append(result, extra)
}

// NewCatalog builds the immutable permission catalog from all registered
// module specs. It is the single source of truth for permissions a role may
// reference.
func NewCatalog() (*authorization.Catalog, error) {
	return NewCatalogFromSpecs(RegisteredPermissions())
}

// NewCatalogFromSpecs validates each spec's metadata and builds an
// authorization.Catalog, refusing duplicate keys, missing metadata, unknown
// implied keys, or implication cycles.
func NewCatalogFromSpecs(specs []PermissionSpec) (*authorization.Catalog, error) {
	authSpecs := make([]authorization.PermissionSpec, 0, len(specs))
	for _, spec := range specs {
		if err := spec.Validate(); err != nil {
			return nil, err
		}
		authSpecs = append(authSpecs, authorization.PermissionSpec{
			Key:         spec.Key,
			Description: spec.DescriptionEN,
			Implies:     spec.Implies,
		})
	}
	return authorization.NewCatalog(authSpecs...)
}

// ValidateStartup validates the permission catalog, every system role, and
// every permission key referenced by an HTTP route handler.
func ValidateStartup(specs []PermissionSpec, roles []authorization.RoleDef, handlerPermissions []authorization.Permission) (*authorization.Catalog, error) {
	catalog, err := NewCatalogFromSpecs(specs)
	if err != nil {
		return nil, err
	}
	if err := authorization.ValidateRoles(catalog, roles); err != nil {
		return nil, err
	}
	for _, permission := range handlerPermissions {
		if permission == "" {
			continue
		}
		if !catalog.Has(permission) {
			return nil, fmt.Errorf("handler references unknown permission %q", permission)
		}
	}
	return catalog, nil
}

// SystemRoles returns a copy of the five system role definitions. Role
// definitions are seeded from code into every organization.
func SystemRoles() []authorization.RoleDef {
	roles := make([]authorization.RoleDef, len(systemRoleDefs))
	for i, role := range systemRoleDefs {
		roles[i] = authorization.RoleDef{
			Key:         role.Key,
			System:      role.System,
			Permissions: append([]authorization.Permission(nil), role.Permissions...),
		}
	}
	return roles
}

// systemRoleKeys returns the keys of the system roles, in SystemRoles order.
// Role reads restrict to these keys, so custom roles never appear as
// assignments of the access subject.
func systemRoleKeys() []string {
	roles := SystemRoles()
	keys := make([]string, 0, len(roles))
	for _, role := range roles {
		if role.System {
			keys = append(keys, role.Key)
		}
	}
	return keys
}

// NewAuthorizer builds the scoped authorizer over a product-supplied store.
// The catalog and the system roles are validated before any request can use
// them.
func NewAuthorizer(store authorization.Store) (authorization.Authorizer, error) {
	catalog, err := NewCatalog()
	if err != nil {
		return nil, err
	}
	if err := authorization.ValidateRoles(catalog, SystemRoles()); err != nil {
		return nil, err
	}
	return authorization.NewRBAC(catalog, store), nil
}

// PermissionsForRoles returns the sorted, deduplicated permissions granted by
// the five system roles. It mirrors the legacy evaluator for the session
// response.
func PermissionsForRoles(roles []authorization.Role) []authorization.Permission {
	byRole := make(map[string]map[authorization.Permission]struct{}, len(systemRoleDefs))
	for _, role := range systemRoleDefs {
		permissions := make(map[authorization.Permission]struct{}, len(role.Permissions))
		for _, permission := range role.Permissions {
			permissions[permission] = struct{}{}
		}
		byRole[role.Key] = permissions
	}
	seen := make(map[authorization.Permission]struct{})
	for _, role := range roles {
		for permission := range byRole[string(role)] {
			seen[permission] = struct{}{}
		}
	}
	result := make([]authorization.Permission, 0, len(seen))
	for permission := range seen {
		result = append(result, permission)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// NewEvaluator builds the legacy static evaluator. It remains as the reference
// implementation for the golden authorization test and as a fallback for
// callers that have not been wired to the scoped Authorizer yet.
//
//nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator for compatibility.
func NewEvaluator() (*authorization.Evaluator, error) {
	policy := make(authorization.Policy, len(systemRoleDefs))
	for _, role := range systemRoleDefs {
		policy[authorization.Role(role.Key)] = role.Permissions
	}
	return authorization.NewEvaluator(policy) //nolint:staticcheck // Evaluator is the v1 reference implementation.
}
