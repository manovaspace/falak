package identity

import (
	"context"
	"testing"

	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestContextHasPermission(t *testing.T) {
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	locAllowed := uuid.NewString()
	locDenied := uuid.NewString()

	store := memstore.New()
	store.SetRoles(orgID, SystemRoles())
	store.SetAssignments(orgID, "staff-loc", []authorization.Assignment{
		{OrgID: orgID, Subject: "staff-loc", RoleKey: string(RoleStaff), Scope: LocationScope(locAllowed)},
	})
	store.SetAssignments(orgID, "admin-user", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin-user", RoleKey: string(RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorizer/principal fails closed.
	allowed, err := ContextHasPermission(context.Background(), PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("missing context = (%t, %v), want (false, nil)", allowed, err)
	}

	// Empty subject fails closed.
	emptySubjectCtx := WithAuthorization(context.Background(), authz, authorization.Principal{OrgID: orgID})
	allowed, err = ContextHasPermission(emptySubjectCtx, PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("empty subject = (%t, %v), want (false, nil)", allowed, err)
	}

	// Admin holds expenses.read org-wide.
	adminCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin-user", OrgID: orgID})
	allowed, err = ContextHasPermission(adminCtx, PermExpensesRead)
	if err != nil || !allowed {
		t.Fatalf("admin expenses.read = (%t, %v), want (true, nil)", allowed, err)
	}

	// Location-scoped staff holds inventory.read only on locAllowed.
	staffCtx := WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "staff-loc", OrgID: orgID})
	allowed, err = ContextHasPermission(staffCtx, PermExpensesRead)
	if err != nil || allowed {
		t.Fatalf("staff expenses.read = (%t, %v), want (false, nil)", allowed, err)
	}
	allowed, err = ContextHasPermission(staffCtx, PermInventoryCatalogRead, LocationScope(locAllowed))
	if err != nil || !allowed {
		t.Fatalf("staff inventory.catalog.read on allowed loc = (%t, %v), want (true, nil)", allowed, err)
	}
	allowed, err = ContextHasPermission(staffCtx, PermInventoryCatalogRead, LocationScope(locAllowed), LocationScope(locDenied))
	if err != nil || allowed {
		t.Fatalf("staff inventory.catalog.read across denied loc = (%t, %v), want (false, nil)", allowed, err)
	}
}
