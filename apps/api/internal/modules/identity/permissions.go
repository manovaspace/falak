package identity

import authorization "github.com/manovaspace/orbit-auth/authorization"

const (
	RoleAdmin                = authorization.Role("admin")
	RoleManager              = authorization.Role("manager")
	RoleStaff                = authorization.Role("staff")
	PermissionCatalogManage  = authorization.Permission("inventory.catalog.manage")
	PermissionInventoryRead  = authorization.Permission("inventory.read")
	PermissionInventoryWrite = authorization.Permission("inventory.write")
	PermissionReceiptsRead   = authorization.Permission("receipts.read")
	PermissionReceiptsWrite  = authorization.Permission("receipts.write")
	PermissionReceiptsExport = authorization.Permission("receipts.export")
	PermissionRolesManage    = authorization.Permission("users.roles.manage")
)

func NewEvaluator() (*authorization.Evaluator, error) {
	return authorization.NewEvaluator(authorization.Policy{
		RoleAdmin:   {PermissionCatalogManage, PermissionInventoryRead, PermissionInventoryWrite, PermissionReceiptsRead, PermissionReceiptsWrite, PermissionReceiptsExport, PermissionRolesManage},
		RoleManager: {PermissionInventoryRead, PermissionInventoryWrite, PermissionReceiptsRead, PermissionReceiptsWrite, PermissionReceiptsExport},
		RoleStaff:   {PermissionInventoryRead, PermissionInventoryWrite},
	})
}
