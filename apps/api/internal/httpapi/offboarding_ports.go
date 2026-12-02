package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

type financeOffboardingBackend interface {
	ListMemberPettyCashAccounts(ctx context.Context, partyID uuid.UUID) ([]expenses.OffboardingPettyCashAccount, error)
	HandoverPettyCashAccount(ctx context.Context, accountID, fromPartyID, toPartyID uuid.UUID, actor string) error
	ListMemberOpenDrafts(ctx context.Context, subject string) ([]expenses.OffboardingDraft, error)
	HandoverDraft(ctx context.Context, draftID uuid.UUID, fromSubject, toSubject, actor string) error
}

type discrepancyOffboardingBackend interface {
	ListMemberOpenDiscrepancies(ctx context.Context, subject string) ([]discrepancies.OffboardingDiscrepancy, error)
	HandoverDiscrepancy(ctx context.Context, id uuid.UUID, fromSubject, toSubject string) error
}

type financeOffboardingPort struct {
	store financeOffboardingBackend
}

func (p financeOffboardingPort) ListMemberPettyCashAccounts(ctx context.Context, partyID uuid.UUID) ([]identity.OffboardingPettyCashAccount, error) {
	src, err := p.store.ListMemberPettyCashAccounts(ctx, partyID)
	if err != nil {
		return nil, err
	}
	out := make([]identity.OffboardingPettyCashAccount, len(src))
	for i, item := range src {
		out[i] = identity.OffboardingPettyCashAccount{
			ID:                item.ID,
			Label:             item.Label,
			Currency:          item.Currency,
			SiteID:            item.SiteID,
			BalanceMinorUnits: item.BalanceMinorUnits,
		}
	}
	return out, nil
}

func (p financeOffboardingPort) HandoverPettyCashAccount(ctx context.Context, accountID, fromPartyID, toPartyID uuid.UUID, actor string) error {
	err := p.store.HandoverPettyCashAccount(ctx, accountID, fromPartyID, toPartyID, actor)
	if errors.Is(err, expenses.ErrOffboardingItemNotFound) {
		return identity.ErrOffboardingItemNotFound
	}
	return err
}

func (p financeOffboardingPort) ListMemberOpenDrafts(ctx context.Context, subject string) ([]identity.OffboardingDraft, error) {
	src, err := p.store.ListMemberOpenDrafts(ctx, subject)
	if err != nil {
		return nil, err
	}
	out := make([]identity.OffboardingDraft, len(src))
	for i, item := range src {
		out[i] = identity.OffboardingDraft{
			ID:            item.ID,
			Title:         item.Title,
			SiteID:        item.SiteID,
			EnteredAmount: item.EnteredAmount,
			UpdatedAt:     item.UpdatedAt,
		}
	}
	return out, nil
}

func (p financeOffboardingPort) HandoverDraft(ctx context.Context, draftID uuid.UUID, fromSubject, toSubject, actor string) error {
	err := p.store.HandoverDraft(ctx, draftID, fromSubject, toSubject, actor)
	if errors.Is(err, expenses.ErrOffboardingItemNotFound) {
		return identity.ErrOffboardingItemNotFound
	}
	return err
}

type discrepancyOffboardingPort struct {
	store discrepancyOffboardingBackend
}

func (p discrepancyOffboardingPort) ListMemberOpenDiscrepancies(ctx context.Context, subject string) ([]identity.OffboardingDiscrepancy, error) {
	src, err := p.store.ListMemberOpenDiscrepancies(ctx, subject)
	if err != nil {
		return nil, err
	}
	out := make([]identity.OffboardingDiscrepancy, len(src))
	for i, item := range src {
		out[i] = identity.OffboardingDiscrepancy{
			ID:           item.ID,
			Kind:         string(item.Kind),
			SiteID:       item.SiteID,
			AssignedRole: item.AssignedRole,
			Difference:   item.Difference,
			Unit:         item.Unit,
			DetectedAt:   item.DetectedAt,
		}
	}
	return out, nil
}

func (p discrepancyOffboardingPort) HandoverDiscrepancy(ctx context.Context, id uuid.UUID, fromSubject, toSubject string) error {
	err := p.store.HandoverDiscrepancy(ctx, id, fromSubject, toSubject)
	if errors.Is(err, discrepancies.ErrOffboardingItemNotFound) {
		return identity.ErrOffboardingItemNotFound
	}
	return err
}

func newOffboardingPorts(dependencies RouteDependencies) identity.OffboardingPorts {
	var ports identity.OffboardingPorts
	if exp, ok := dependencies.ExpenseStore.(financeOffboardingBackend); ok && exp != nil {
		ports.Finance = financeOffboardingPort{store: exp}
	}
	if disc, ok := dependencies.DiscrepancyStore.(discrepancyOffboardingBackend); ok && disc != nil {
		ports.Discrepancies = discrepancyOffboardingPort{store: disc}
	}
	return ports
}
