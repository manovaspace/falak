package app

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// discrepancyReceiveAdapter implements expenses.ReceiveDiscrepancies over the
// discrepancies module store (ADR-052, ADR-084). It maps expenses facts to
// discrepancies inputs at the composition root. ConversionFactor is left empty so
// the discrepancies default applies.
type discrepancyReceiveAdapter struct {
	store *discrepancies.PostgresStore
}

var _ expenses.ReceiveDiscrepancies = (*discrepancyReceiveAdapter)(nil)

func newDiscrepancyReceiveAdapter(store *discrepancies.PostgresStore) *discrepancyReceiveAdapter {
	return &discrepancyReceiveAdapter{store: store}
}

func (a *discrepancyReceiveAdapter) ReconcileBillLine(ctx context.Context, facts expenses.BillLineDiscrepancyFacts) error {
	var closing *refs.Ref
	if facts.ClosingBatchID != nil {
		closing = &refs.Ref{Module: "inventory", Type: "receive_batch", ID: *facts.ClosingBatchID, Version: 0}
	}
	_, err := a.store.ReconcileBillLine(ctx, discrepancies.BillLineFacts{
		ExpenseID:     facts.ExpenseID,
		LineID:        facts.LineID,
		SiteID:        facts.SiteID,
		ItemID:        facts.ItemID,
		Unit:          facts.Unit,
		Billed:        facts.Billed,
		Received:      facts.Received,
		ReceivedKnown: facts.ReceivedKnown,
		HasReceipts:   facts.HasReceipts,
		BillPrice:     facts.BillPrice,
		PriceBaseline: facts.PriceBaseline,
		ClosingRef:    closing,
		Actor:         facts.Actor,
		DetectedAt:    facts.DetectedAt,
	})
	return err
}

func (a *discrepancyReceiveAdapter) OpenUnbilledReceive(ctx context.Context, facts expenses.UnbilledReceiveDiscrepancyFacts) error {
	return a.store.OpenUnbilledReceive(ctx, facts.BatchID, facts.SiteID, facts.ReceivedAt, facts.Quantity, facts.Unit, facts.Actor)
}

func (a *discrepancyReceiveAdapter) CloseUnbilledReceive(ctx context.Context, batchID uuid.UUID, closingLineID *uuid.UUID, actor string) error {
	var closing *refs.Ref
	if closingLineID != nil {
		closing = &refs.Ref{Module: "expenses", Type: "expense_line", ID: *closingLineID, Version: 0}
	}
	return a.store.CloseUnbilledReceive(ctx, batchID, closing, actor)
}
