package expenses

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestValidAttachmentKindForPayment(t *testing.T) {
	if !validAttachmentKindForOwner(AttachmentOwnerPayment, AttachmentKindReceipt) {
		t.Fatal("expected receipt to be valid for payment")
	}
	if !validAttachmentKindForOwner(AttachmentOwnerPayment, AttachmentKindOther) {
		t.Fatal("expected other to be valid for payment")
	}
	for _, kind := range []string{
		AttachmentKindNonPaymentCertificate,
		AttachmentKindFrontPhoto,
		AttachmentKindBackPhoto,
		AttachmentKindSayadScreenshot,
	} {
		if validAttachmentKindForOwner(AttachmentOwnerPayment, kind) {
			t.Fatalf("expected %q to be invalid for payment", kind)
		}
	}
}

func TestPaymentAttachAllowedActions(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	site := uuid.NewString()
	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	store.SetAssignments(orgID, "cashier", []authorization.Assignment{
		{OrgID: orgID, Subject: "cashier", RoleKey: string(identity.RoleCashier), Scope: identity.SiteScope(site)},
	})
	authz := authorization.NewRBAC(catalog, store)

	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	adminEval := newActionEvaluator(adminCtx, Handler{})
	cashierCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "cashier", OrgID: orgID})
	cashierEval := newActionEvaluator(cashierCtx, Handler{})

	now := time.Now().UTC()
	fp := FinancePayment{
		ID:                    uuid.NewString(),
		SiteID:                &site,
		PaidAt:                now,
		UnallocatedMinorUnits: "0",
	}
	if !slices.Contains(computeFinancePaymentAllowedActionsWithEval(adminEval, fp), ActionAttach) {
		t.Fatalf("expected ActionAttach for admin on active finance payment")
	}
	if slices.Contains(computeFinancePaymentAllowedActionsWithEval(cashierEval, fp), ActionAttach) {
		t.Fatalf("expected cashier without finance.payments.record to disallow attach")
	}

	// Voided payment must not allow attach.
	voided := fp
	voided.VoidedAt = &now
	if slices.Contains(computeFinancePaymentAllowedActionsWithEval(adminEval, voided), ActionAttach) {
		t.Fatal("expected voided finance payment to disallow attach")
	}

	// Payroll-sourced payment must not allow attach.
	payroll := fp
	payroll.PayrollSourced = true
	if slices.Contains(computeFinancePaymentAllowedActionsWithEval(adminEval, payroll), ActionAttach) {
		t.Fatal("expected payroll finance payment to disallow attach")
	}

	// Full attachment list must not allow attach.
	full := fp
	full.Attachments = make([]Attachment, MaxAttachmentsPerOwner)
	if slices.Contains(computeFinancePaymentAllowedActionsWithEval(adminEval, full), ActionAttach) {
		t.Fatal("expected finance payment at max attachments to disallow attach")
	}

	// EntryPayment active vs voided parent entry.
	ep := EntryPayment{
		ID:     uuid.NewString(),
		PaidAt: now,
		siteID: &site,
	}
	if !slices.Contains(computeEntryPaymentAllowedActionsWithEval(adminEval, &site, "posted", ep), ActionAttach) {
		t.Fatal("expected active entry payment to allow attach")
	}
	if slices.Contains(computeEntryPaymentAllowedActionsWithEval(adminEval, &site, "void", ep), ActionAttach) {
		t.Fatal("expected voided parent entry payment to disallow attach")
	}
}
