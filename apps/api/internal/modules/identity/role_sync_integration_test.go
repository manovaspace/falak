package identity

import (
	"context"
	"database/sql"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestSyncSystemRolesSeedsEveryOrganization proves the Go sync creates the
// four system roles from code for every organization that already owns an
// identity row, and that running it again changes nothing.
func TestSyncSystemRolesSeedsEveryOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	for _, grant := range []struct {
		subject string
		org     uuid.UUID
		role    string
	}{
		{"sync-a", config.DefaultOrganizationID, "admin"},
		{"sync-b", identityOtherOrg, "staff"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by,org_id) VALUES($1,$2,'test',$3)`, grant.subject, grant.role, grant.org); err != nil {
			t.Fatalf("insert legacy assignment: %v", err)
		}
	}

	if err := SyncSystemRoles(context.Background(), db, config.DefaultOrganizationID); err != nil {
		t.Fatalf("seed system roles: %v", err)
	}
	assertSystemRoles(t, db, config.DefaultOrganizationID)
	assertSystemRoles(t, db, identityOtherOrg)

	before := roleRowCounts(t, db)
	if err := SyncSystemRoles(context.Background(), db, config.DefaultOrganizationID); err != nil {
		t.Fatalf("repeat seed system roles: %v", err)
	}
	after := roleRowCounts(t, db)
	if before != after {
		t.Fatalf("sync is not idempotent: role row counts changed from %v to %v", before, after)
	}
}

// TestReplaceAssignmentWritesRoleAssignments keeps the legacy administration
// API and the scoped authorizer's data in sync.
func TestReplaceAssignmentWritesRoleAssignments(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := SyncSystemRoles(context.Background(), db, config.DefaultOrganizationID); err != nil {
		t.Fatalf("seed system roles: %v", err)
	}

	ctx := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	store := NewPostgresAccessStore(db)
	if err := store.ReplaceAssignment(ctx, ReplaceAssignmentInput{
		Subject:         "dual-write",
		Roles:           []string{"admin", "supervisor"},
		ActorSubject:    "actor",
		CanManageAdmins: true,
	}); err != nil {
		t.Fatalf("replace assignment: %v", err)
	}

	rows, err := db.Query(`SELECT role_key, scope_type, scope_id FROM identity.role_assignments WHERE org_id=$1 AND subject=$2 ORDER BY role_key`, config.DefaultOrganizationID, "dual-write")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var roles []string
	for rows.Next() {
		var role, scopeType, scopeID string
		if err := rows.Scan(&role, &scopeType, &scopeID); err != nil {
			t.Fatal(err)
		}
		if scopeType != "" || scopeID != "" {
			t.Fatalf("role %s has scope %q/%q, want organization-wide", role, scopeType, scopeID)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(roles) != 2 || roles[0] != "admin" || roles[1] != "supervisor" {
		t.Fatalf("role assignments = %v, want [admin supervisor]", roles)
	}
}

func assertSystemRoles(t *testing.T, db *sql.DB, orgID uuid.UUID) {
	t.Helper()
	roles, err := NewPostgresAuthorizationStore(db).Roles(context.Background(), orgID.String())
	if err != nil {
		t.Fatalf("read roles for %s: %v", orgID, err)
	}
	want := rolePermissionSets(SystemRoles())
	got := rolePermissionSets(roles)
	if len(got) != len(want) {
		t.Fatalf("organization %s has %d roles, want %d: %v", orgID, len(got), len(want), got)
	}
	for key, permissions := range want {
		if !equalStrings(got[key], permissions) {
			t.Fatalf("organization %s role %s permissions = %v, want %v", orgID, key, got[key], permissions)
		}
	}
}

func rolePermissionSets(roles []authorization.RoleDef) map[string][]string {
	result := make(map[string][]string, len(roles))
	for _, role := range roles {
		permissions := make([]string, len(role.Permissions))
		for i, permission := range role.Permissions {
			permissions[i] = string(permission)
		}
		sort.Strings(permissions)
		result[role.Key] = permissions
	}
	return result
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func roleRowCounts(t *testing.T, db *sql.DB) [2]int {
	t.Helper()
	var roles, permissions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.roles`).Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.role_permissions`).Scan(&permissions); err != nil {
		t.Fatal(err)
	}
	return [2]int{roles, permissions}
}
