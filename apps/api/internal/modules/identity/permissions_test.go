package identity

import (
	"context"
	"slices"
	"testing"

	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

// TestSystemRolesMatchLegacyEvaluator is the golden cross-check for F06. For
// every system role and every catalog permission, the v2 Authorizer must make
// the same decision as the v1 Evaluator the product used before roles became
// data.
func TestSystemRolesMatchLegacyEvaluator(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	roles := SystemRoles()
	if err := authorization.ValidateRoles(catalog, roles); err != nil {
		t.Fatalf("system roles do not validate: %v", err)
	}
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	const orgID = "6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10"
	store := memstore.New()
	store.SetRoles(orgID, roles)
	authz := authorization.NewRBAC(catalog, store)
	resource := authorization.Resource{OrgID: orgID}

	for _, role := range roles {
		role := role
		t.Run(role.Key, func(t *testing.T) {
			subject := "subject-" + role.Key
			store.SetAssignments(orgID, subject, []authorization.Assignment{
				{OrgID: orgID, Subject: subject, RoleKey: role.Key},
			})
			principal := authorization.Principal{Subject: subject, OrgID: orgID}
			for _, spec := range catalog.All() {
				decision, err := authz.Check(context.Background(), principal, spec.Key, resource)
				if err != nil {
					t.Fatalf("check %s: %v", spec.Key, err)
				}
				allows := evaluator.Allows([]authorization.Role{authorization.Role(role.Key)}, spec.Key) //nolint:staticcheck // v1 is the reference implementation; v2 adds one-level implies.
				want := allows || impliedByRole(role.Permissions, spec.Key)
				if decision.Allowed != want {
					t.Errorf("role %s permission %s: v2 allowed=%v, want=%v", role.Key, spec.Key, decision.Allowed, want)
				}
			}
		})
	}
}

func impliedByRole(rolePermissions []authorization.Permission, target authorization.Permission) bool {
	granted := make(map[authorization.Permission]struct{}, len(rolePermissions))
	for _, perm := range rolePermissions {
		granted[perm] = struct{}{}
	}
	for _, spec := range RegisteredPermissions() {
		if _, ok := granted[spec.Key]; !ok {
			continue
		}
		for _, implied := range spec.Implies {
			if implied == target {
				return true
			}
		}
	}
	return false
}

// TestOwnerRoleIsAdminSuperset pins the owner model: owner holds every admin
// permission plus users.admins.manage, and nothing else.
func TestOwnerRoleIsAdminSuperset(t *testing.T) {
	roles := SystemRoles()
	var admin, owner *authorization.RoleDef
	for i := range roles {
		switch roles[i].Key {
		case string(RoleAdmin):
			admin = &roles[i]
		case string(RoleOwner):
			owner = &roles[i]
		}
	}
	if admin == nil || owner == nil {
		t.Fatalf("system roles = %+v, want admin and owner", roles)
	}
	if !owner.System {
		t.Fatal("owner must be a system role")
	}
	adminPermissions := make(map[authorization.Permission]struct{}, len(admin.Permissions))
	for _, permission := range admin.Permissions {
		adminPermissions[permission] = struct{}{}
	}
	ownerPermissions := make(map[authorization.Permission]struct{}, len(owner.Permissions))
	for _, permission := range owner.Permissions {
		ownerPermissions[permission] = struct{}{}
	}
	for permission := range adminPermissions {
		if _, ok := ownerPermissions[permission]; !ok {
			t.Errorf("owner is missing admin permission %s", permission)
		}
	}
	// Owner-only permissions: users.admins.manage grants the Admin role, and
	// settings.modules.manage changes the modules the organization pays for
	// (ADR-061).
	ownerOnly := map[authorization.Permission]bool{
		PermUsersAdminsManage:     true,
		PermSettingsModulesManage: true,
		PermTenantDataManage:      true,
	}
	for permission := range ownerOnly {
		if _, ok := ownerPermissions[permission]; !ok {
			t.Errorf("owner is missing %s", permission)
		}
		if _, ok := adminPermissions[permission]; ok {
			t.Errorf("admin must not hold %s", permission)
		}
	}
	for permission := range ownerPermissions {
		if _, ok := adminPermissions[permission]; ok {
			continue
		}
		if !ownerOnly[permission] {
			t.Errorf("owner has unexpected permission %s", permission)
		}
	}
}

// TestPermissionsForRolesMatchesEvaluator keeps the session response aligned
// with the same role definitions.
func TestPermissionsForRolesMatchesEvaluator(t *testing.T) {
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	roles := []authorization.Role{RoleStaff, RoleSupervisor, RoleAdmin, RoleOwner, RoleDeveloper}
	want := evaluator.Permissions(roles) //nolint:staticcheck // v1 is the reference implementation.
	got := PermissionsForRoles(roles)
	if len(got) != len(want) {
		t.Fatalf("permissions = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("permissions = %v, want %v", got, want)
		}
	}
}

func TestSessionScopedAccessTracksScopesAndImplies(t *testing.T) {
	store := fakeMemberStore{
		grants: map[string][]AssignmentEntry{
			"mixed": {
				{Subject: "mixed", Role: "staff", ScopeType: ""},
				{Subject: "mixed", Role: "supervisor", ScopeType: string(ScopeSite), ScopeID: "site-1"},
			},
		},
	}
	roles, perms, scoped, err := SessionScopedAccess(context.Background(), store, "mixed")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(roles, []string{"staff", "supervisor"}) {
		t.Fatalf("roles = %v", roles)
	}
	if !slices.Contains(perms, string(PermMovementsReadAll)) || !slices.Contains(perms, string(PermMovementsReadOwn)) {
		t.Fatalf("perms missing movement permissions: %v", perms)
	}
	byPerm := make(map[string]ScopedPermission, len(scoped))
	for _, s := range scoped {
		byPerm[s.Permission] = s
	}
	// movements.read.own is implied by org-wide staff -> all=true.
	if own := byPerm[string(PermMovementsReadOwn)]; !own.All || len(own.Sites) != 0 {
		t.Fatalf("movements.read.own = %+v, want All=true", own)
	}
	// movements.read.all is only from site-1 supervisor -> All=false, Sites=["site-1"].
	if all := byPerm[string(PermMovementsReadAll)]; all.All || !slices.Equal(all.Sites, []string{"site-1"}) {
		t.Fatalf("movements.read.all = %+v, want All=false Sites=[site-1]", all)
	}
}
