package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var systemRoleNames = map[string]string{
	string(RoleDeveloper):   "Developer",
	string(RoleOwner):       "Owner",
	string(RoleAdmin):       "Admin",
	string(RoleSiteManager): "Site manager",
	string(RoleAccountant):  "Accountant",
	string(RoleCashier):     "Cashier",
	string(RoleSupervisor):  "Supervisor",
	string(RoleStaff):       "Staff",
	string(RoleMCPUser):     "MCP user",
}

// SyncSystemRoles upserts the nine system roles from code into every
// organization that already owns an identity row. It also includes the given
// default organization so a fresh deployment has roles before its first
// assignment. Every write is idempotent, so it is safe to call from
// cmd/migrate and at process start-up.
func SyncSystemRoles(ctx context.Context, db *sql.DB, defaultOrgID uuid.UUID) error {
	roles, err := validatedSystemRoles()
	if err != nil {
		return err
	}

	orgs, err := identityOrganizations(ctx, db)
	if err != nil {
		return err
	}
	if defaultOrgID != uuid.Nil {
		orgs = append(orgs, defaultOrgID)
	}
	orgs = uniqueOrganizations(orgs)

	for _, org := range orgs {
		if err := syncOrganizationRoles(ctx, db, org, roles); err != nil {
			return fmt.Errorf("sync system roles for organization %s: %w", org, err)
		}
	}
	return nil
}

// identityOrganizations returns every organization that already owns an
// access subject or a legacy role assignment. It is intentionally a
// cross-tenant read, so it goes through the narrow SECURITY DEFINER function
// created by 00028 instead of reading the RLS-protected tables directly.
func identityOrganizations(ctx context.Context, db *sql.DB) ([]uuid.UUID, error) {
	rows, err := db.QueryContext(ctx, `SELECT * FROM identity.list_authorization_orgs()`)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	orgs := make([]uuid.UUID, 0)
	for rows.Next() {
		var org uuid.UUID
		if err := rows.Scan(&org); err != nil {
			return nil, fmt.Errorf("scan organization: %w", err)
		}
		orgs = append(orgs, org)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	return orgs, nil
}

func uniqueOrganizations(orgs []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(orgs))
	result := make([]uuid.UUID, 0, len(orgs))
	for _, org := range orgs {
		if org == uuid.Nil {
			continue
		}
		if _, ok := seen[org]; ok {
			continue
		}
		seen[org] = struct{}{}
		result = append(result, org)
	}
	return result
}

// SyncOrganizationRolesTx writes the eight system roles and their permissions for
// one organization inside the caller's transaction. Event-driven provisioning
// uses it so the roles, the default entitlements and the provisioning row
// commit together. It is idempotent and safe to call twice.
func SyncOrganizationRolesTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	roles, err := validatedSystemRoles()
	if err != nil {
		return err
	}
	return upsertOrganizationRoles(ctx, tx, orgID, roles)
}

func validatedSystemRoles() ([]authorization.RoleDef, error) {
	catalog, err := NewCatalog()
	if err != nil {
		return nil, fmt.Errorf("build authorization catalog: %w", err)
	}
	roles := SystemRoles()
	if err := authorization.ValidateRoles(catalog, roles); err != nil {
		return nil, fmt.Errorf("validate system roles: %w", err)
	}
	return roles, nil
}

func syncOrganizationRoles(ctx context.Context, db *sql.DB, orgID uuid.UUID, roles []authorization.RoleDef) error {
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := upsertOrganizationRoles(orgCtx, tx, orgID, roles); err != nil {
		return err
	}
	return tx.Commit()
}

func upsertOrganizationRoles(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, roles []authorization.RoleDef) error {
	queries := sqlcgen.New(tx)

	for _, role := range roles {
		if err := queries.UpsertAuthorizationRole(ctx, sqlcgen.UpsertAuthorizationRoleParams{
			OrgID:  orgID,
			Key:    role.Key,
			Name:   systemRoleName(role.Key),
			System: role.System,
		}); err != nil {
			return err
		}
		if err := queries.DeleteAuthorizationRolePermissions(ctx, sqlcgen.DeleteAuthorizationRolePermissionsParams{
			OrgID:   orgID,
			RoleKey: role.Key,
		}); err != nil {
			return err
		}
		for _, permission := range role.Permissions {
			if err := queries.InsertAuthorizationRolePermission(ctx, sqlcgen.InsertAuthorizationRolePermissionParams{
				OrgID:      orgID,
				RoleKey:    role.Key,
				Permission: string(permission),
			}); err != nil {
				return err
			}
		}
	}
	// Organization amount-limit defaults are seeded once and never overwritten.
	return seedAmountLimitDefaultsTx(ctx, tx, orgID)
}

func systemRoleName(key string) string {
	if name, ok := systemRoleNames[key]; ok {
		return name
	}
	return key
}
