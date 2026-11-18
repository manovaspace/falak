package identity

import (
	"sort"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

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

// permissionSpecs is the product's permission catalog. A permission that is
// not declared here is never granted, even if a role references it.
var permissionSpecs = []authorization.PermissionSpec{
	{Key: PermInventoryCatalogManage, Description: "Create and edit the inventory catalog"},
	{Key: PermInventoryCatalogRead, Description: "Read the inventory catalog"},
	{Key: PermInventoryWrite, Description: "Record inventory movements"},
	{Key: PermInventoryBalanceRead, Description: "Read inventory balances"},
	{Key: PermInventoryAdjust, Description: "Record inventory adjustments"},
	{Key: PermMovementsReadOwn, Description: "Read the caller's movements"},
	{Key: PermMovementsReadAll, Description: "Read all movements"},
	{Key: PermExpensesRead, Description: "Read expenses"},
	{Key: PermExpensesWrite, Description: "Create and edit expenses"},
	{Key: PermExpensesExport, Description: "Export expenses"},
	{Key: PermExpensesPaymentsRecord, Description: "Record and void expense payments"},
	{Key: PermExpensesCategoriesManage, Description: "Create and manage expense categories"},
	{Key: PermExpensesHistoryRead, Description: "Read expense version history"},
	{Key: PermExpensesHistoryRestore, Description: "Restore an earlier expense version"},
	{Key: PermUsersStaffManage, Description: "Assign staff roles"},
	{Key: PermUsersAdminsManage, Description: "Assign admin and developer roles"},
	{Key: PermSystemManage, Description: "Manage system settings"},
	{Key: PermReportsRead, Description: "Read reports"},
	{Key: PermPeopleManage, Description: "Read and change payroll and KPI records"},
	{Key: PermSettingsBrandingManage, Description: "Change the organization's branding"},
	{Key: PermSettingsModulesManage, Description: "Turn modules on or off and request plan upgrades"},
	{Key: PermIAMRolesRead, Description: "Read the permission catalog, roles and assignments"},
	{Key: PermIAMRolesManage, Description: "Create, edit and delete custom roles"},
	{Key: PermIAMAssignmentsManage, Description: "Assign and revoke roles"},
	{Key: PermIAMAuditRead, Description: "Read the access-change audit log"},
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

// NewCatalog builds the immutable permission catalog. It is the single source
// of truth for permissions a role may reference.
func NewCatalog() (*authorization.Catalog, error) {
	return authorization.NewCatalog(permissionSpecs...)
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
