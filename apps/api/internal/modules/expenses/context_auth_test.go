package expenses

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestExpensesContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.NewString()
	siteB := uuid.NewString()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "cashier-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "cashier-a", RoleKey: string(identity.RoleCashier), Scope: identity.SiteScope(siteA)},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed across masking, scope, and entry access.
	if canUnmaskMoneyAccountIdentifiers(context.Background()) {
		t.Fatal("canUnmaskMoneyAccountIdentifiers(background) = true, want false")
	}
	if canUnmaskPayroll(context.Background()) {
		t.Fatal("canUnmaskPayroll(background) = true, want false")
	}
	if err := requireSiteEntryAccess(context.Background(), &siteA, "cashier-a", identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err == nil {
		t.Fatal("requireSiteEntryAccess(background) = nil, want 403")
	}
	accNo := "123456789012"
	masked := maskMoneyAccount(MoneyAccount{AccountNumber: &accNo}, canUnmaskMoneyAccountIdentifiers(context.Background()))
	if masked.AccountNumber == nil || *masked.AccountNumber == accNo {
		t.Fatalf("maskMoneyAccount(background) = %v, want masked", masked.AccountNumber)
	}

	// Cashier on siteA: own entry on siteA allowed, other user's entry on siteA -> 404, siteB -> 403 scope.
	cashierCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "cashier-a", OrgID: orgID})
	if err := requireSiteEntryAccess(cashierCtx, &siteA, "cashier-a", identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err != nil {
		t.Fatalf("requireSiteEntryAccess(own siteA) = %v, want nil", err)
	}
	errOther := requireSiteEntryAccess(cashierCtx, &siteA, "someone-else", identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	var fOther *apierr.Failure
	if !errors.As(errOther, &fOther) || fOther.Status != 404 || fOther.Code != apierr.ExpenseNotFound {
		t.Fatalf("requireSiteEntryAccess(other owner) = %#v, want 404", errOther)
	}
	errSiteB := requireSiteEntryAccess(cashierCtx, &siteB, "cashier-a", identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	var fSiteB *apierr.Failure
	if !errors.As(errSiteB, &fSiteB) || fSiteB.Status != 403 || fSiteB.Reason != "scope" {
		t.Fatalf("requireSiteEntryAccess(siteB) = %#v, want 403 scope", errSiteB)
	}
	payrollTitle := "Payroll Run"
	maskedEntry := maskEntryForCaller(cashierCtx, Entry{SourceModule: ptrString("people"), Title: &payrollTitle})
	if maskedEntry.Title == nil || *maskedEntry.Title == payrollTitle {
		t.Fatalf("maskEntryForCaller(cashier payroll) = %v, want redacted", maskedEntry.Title)
	}

	// Admin: unmasked money accounts and payroll.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	if !canUnmaskMoneyAccountIdentifiers(adminCtx) || !canUnmaskPayroll(adminCtx) {
		t.Fatal("admin should unmask money account identifiers and payroll")
	}
}
