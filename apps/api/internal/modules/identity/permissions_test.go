package identity

import (
	"context"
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
				want := evaluator.Allows([]authorization.Role{authorization.Role(role.Key)}, spec.Key) //nolint:staticcheck // v1 is the reference implementation.
				if decision.Allowed != want {
					t.Errorf("role %s permission %s: v2 allowed=%v, v1 allowed=%v", role.Key, spec.Key, decision.Allowed, want)
				}
			}
		})
	}
}

// TestPermissionsForRolesMatchesEvaluator keeps the session response aligned
// with the same role definitions.
func TestPermissionsForRolesMatchesEvaluator(t *testing.T) {
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	roles := []authorization.Role{RoleStaff, RoleSupervisor, RoleAdmin, RoleDeveloper}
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
