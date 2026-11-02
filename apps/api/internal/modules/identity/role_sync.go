package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var systemRoleNames = map[string]string{
	string(RoleDeveloper):  "Developer",
	string(RoleAdmin):      "Admin",
	string(RoleSupervisor): "Supervisor",
	string(RoleStaff):      "Staff",
}

// SyncSystemRoles upserts the four system roles from code into every
// organization that already owns an identity row. It also includes the given
// default organization so a fresh deployment has roles before its first
// assignment. Every write is idempotent, so it is safe to call from
// cmd/migrate and at process start-up.
func SyncSystemRoles(ctx context.Context, db *sql.DB, defaultOrgID uuid.UUID) error {
	catalog, err := NewCatalog()
	if err != nil {
		return fmt.Errorf("build authorization catalog: %w", err)
	}
	roles := SystemRoles()
	if err := authorization.ValidateRoles(catalog, roles); err != nil {
		return fmt.Errorf("validate system roles: %w", err)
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
// access subject or a legacy role assignment.
func identityOrganizations(ctx context.Context, db *sql.DB) ([]uuid.UUID, error) {
	rows, err := sqlcgen.New(db).ListAuthorizationOrgs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	orgs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row.Valid {
			orgs = append(orgs, row.UUID)
		}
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

func syncOrganizationRoles(ctx context.Context, db *sql.DB, orgID uuid.UUID, roles []authorization.RoleDef) error {
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := sqlcgen.New(tx)

	for _, role := range roles {
		if err := queries.UpsertAuthorizationRole(orgCtx, sqlcgen.UpsertAuthorizationRoleParams{
			OrgID:  orgID,
			Key:    role.Key,
			Name:   systemRoleName(role.Key),
			System: role.System,
		}); err != nil {
			return err
		}
		if err := queries.DeleteAuthorizationRolePermissions(orgCtx, sqlcgen.DeleteAuthorizationRolePermissionsParams{
			OrgID:   orgID,
			RoleKey: role.Key,
		}); err != nil {
			return err
		}
		for _, permission := range role.Permissions {
			if err := queries.InsertAuthorizationRolePermission(orgCtx, sqlcgen.InsertAuthorizationRolePermissionParams{
				OrgID:      orgID,
				RoleKey:    role.Key,
				Permission: string(permission),
			}); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func systemRoleName(key string) string {
	if name, ok := systemRoleNames[key]; ok {
		return name
	}
	return key
}
