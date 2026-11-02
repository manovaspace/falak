package identity

import authorization "github.com/manovaspace/orbit-auth/authorization"

const (
	RoleDeveloper   = authorization.Role("developer")
	RoleSystemAdmin = RoleDeveloper
	RoleAdmin       = authorization.Role("admin")
	RoleSupervisor  = authorization.Role("supervisor")
	RoleStaff       = authorization.Role("staff")

	// Granular permissions
	PermInventoryCatalogManage = authorization.Permission("inventory.catalog.manage")
	PermInventoryCatalogRead   = authorization.Permission("inventory.catalog.read")
	PermInventoryWrite         = authorization.Permission("inventory.write")
	PermInventoryBalanceRead   = authorization.Permission("inventory.balance.read")
	PermInventoryAdjust        = authorization.Permission("inventory.adjust")
	PermMovementsReadOwn       = authorization.Permission("movements.read.own")
	PermMovementsReadAll       = authorization.Permission("movements.read.all")
	PermReceiptsRead           = authorization.Permission("receipts.read")
	PermReceiptsWrite          = authorization.Permission("receipts.write")
	PermReceiptsExport         = authorization.Permission("receipts.export")
	// Recording and voiding a payment moves money; it is narrower than editing
	// receipt metadata so a future role can keep one without the other.
	PermReceiptsPaymentsRecord = authorization.Permission("receipts.payments.record")
	PermUsersStaffManage       = authorization.Permission("users.staff.manage")
	PermUsersAdminsManage      = authorization.Permission("users.admins.manage")
	PermSystemManage           = authorization.Permission("system.manage")
	PermReportsRead            = authorization.Permission("reports.read")

	// Legacy aliases
	PermissionCatalogManage  = PermInventoryCatalogManage
	PermissionInventoryRead  = PermInventoryCatalogRead
	PermissionInventoryWrite = PermInventoryWrite
	PermissionReceiptsRead   = PermReceiptsRead
	PermissionReceiptsWrite  = PermReceiptsWrite
	PermissionReceiptsExport = PermReceiptsExport
	PermissionRolesManage    = PermUsersStaffManage
	// PermissionReceiptsPaymentsRecord guards recording and voiding payments.
	PermissionReceiptsPaymentsRecord = PermReceiptsPaymentsRecord
)

//nolint:staticcheck // orbit-auth v0.3.0 deprecates Evaluator; the scoped Authorizer migration is a later task.
func NewEvaluator() (*authorization.Evaluator, error) {
	return authorization.NewEvaluator(authorization.Policy{ //nolint:staticcheck // scoped Authorizer migration is a later task.
		RoleSystemAdmin: {
			PermInventoryCatalogManage,
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermMovementsReadAll,
			PermMovementsReadOwn,
			PermReceiptsRead,
			PermReceiptsWrite,
			PermReceiptsExport,
			PermReceiptsPaymentsRecord,
			PermUsersStaffManage,
			PermUsersAdminsManage,
			PermSystemManage,
			PermReportsRead,
		},
		RoleAdmin: {
			PermInventoryCatalogManage,
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermMovementsReadAll,
			PermReceiptsRead,
			PermReceiptsWrite,
			PermReceiptsExport,
			PermReceiptsPaymentsRecord,
			PermUsersStaffManage,
			PermReportsRead,
		},
		RoleSupervisor: {
			PermInventoryCatalogRead,
			PermInventoryBalanceRead,
			PermInventoryAdjust,
			PermInventoryWrite,
			PermMovementsReadAll,
		},
		RoleStaff: {
			PermInventoryCatalogRead,
			PermInventoryWrite,
			PermMovementsReadOwn,
		},
	})
}
