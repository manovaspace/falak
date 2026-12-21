package app

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

type discrepancyMemberLookup struct{ db *sql.DB }

func newDiscrepancyMemberLookup(db *sql.DB) discrepancies.MemberLookup {
	if db == nil {
		return nil
	}
	return discrepancyMemberLookup{db: db}
}

func (l discrepancyMemberLookup) ListActiveMemberNames(ctx context.Context) ([]discrepancies.MemberLookupItem, error) {
	rows, err := identity.ListActiveMemberNames(ctx, l.db)
	if err != nil {
		return nil, err
	}
	out := make([]discrepancies.MemberLookupItem, len(rows))
	for i, row := range rows {
		out[i] = discrepancies.MemberLookupItem{Subject: row.Subject, DisplayName: row.DisplayName}
	}
	return out, nil
}

// discrepancyReceiveAdapter implements expenses.ReceiveDiscrepancies over the
// discrepancies module store (ADR-052, ADR-084). It maps expenses facts to
// discrepancies inputs at the composition root. ConversionFactor is left empty so
// the discrepancies default applies.
type discrepancyReceiveAdapter struct {
	store *discrepancies.PostgresStore
}

var _ expenses.ReceiveDiscrepancies = (*discrepancyReceiveAdapter)(nil)
var _ expenses.UnitConversionReader = (*discrepancyReceiveAdapter)(nil)

func newDiscrepancyReceiveAdapter(store *discrepancies.PostgresStore) *discrepancyReceiveAdapter {
	return &discrepancyReceiveAdapter{store: store}
}

func (a *discrepancyReceiveAdapter) LookupUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string) (string, bool, error) {
	conv, err := a.store.GetUnitConversion(ctx, supplierPartyID, itemID, supplierUnit)
	if errors.Is(err, discrepancies.ErrNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return conv.Factor, true, nil
}

func (a *discrepancyReceiveAdapter) ReconcileBillLine(ctx context.Context, facts expenses.BillLineDiscrepancyFacts) error {
	var closing *refs.Ref
	if facts.ClosingBatchID != nil {
		closing = &refs.Ref{Module: discrepancies.SourceModuleInventory, Type: discrepancies.SourceTypeReceiveBatch, ID: *facts.ClosingBatchID, Version: 0}
	}
	_, err := a.store.ReconcileBillLine(ctx, discrepancies.BillLineFacts{
		ExpenseID:        facts.ExpenseID,
		LineID:           facts.LineID,
		SiteID:           facts.SiteID,
		SupplierPartyID:  facts.SupplierPartyID,
		ItemID:           facts.ItemID,
		CategoryID:       facts.CategoryID,
		Posted:           facts.Posted,
		Unit:             facts.Unit,
		SupplierUnit:     facts.SupplierUnit,
		ConversionFactor: facts.ConversionFactor,
		Billed:           facts.Billed,
		Received:         facts.Received,
		ReceivedKnown:    facts.ReceivedKnown,
		HasReceipts:      facts.HasReceipts,
		BillPrice:        facts.BillPrice,
		PriceBaseline:    facts.PriceBaseline,
		ClosingRef:       closing,
		Actor:            facts.Actor,
		DetectedAt:       facts.DetectedAt,
	})
	return err
}

// DismissBillLines closes the quantity and price records of bill lines an edit removed.
// Their source no longer exists, so the records are dismissed with the reason, not
// resolved against a resulting reference (#676).
func (a *discrepancyReceiveAdapter) DismissBillLines(ctx context.Context, lineIDs []uuid.UUID, actor, reason string) error {
	for _, lineID := range lineIDs {
		for _, sourceType := range []string{discrepancies.SourceTypeBillLine, discrepancies.SourceTypeBillLinePrice, discrepancies.SourceTypeBillLineConversion} {
			source := refs.Ref{Module: discrepancies.SourceModuleFinance, Type: sourceType, ID: lineID, Version: 0}
			if _, err := a.store.DismissBySource(ctx, source, actor, reason); err != nil {
				return err
			}
		}
	}
	return nil
}

// JudgeUnbilledReceive hands the unbilled state of one receive to the discrepancies
// module. The bill line that covered the receive is the closing reference, named with
// the same module and type as every other bill line reference.
func (a *discrepancyReceiveAdapter) JudgeUnbilledReceive(ctx context.Context, facts expenses.UnbilledReceiveDiscrepancyFacts) error {
	var closing *refs.Ref
	if facts.ClosingLineID != nil {
		closing = &refs.Ref{Module: discrepancies.SourceModuleFinance, Type: discrepancies.SourceTypeBillLine, ID: *facts.ClosingLineID, Version: 0}
	}
	return a.store.JudgeUnbilledReceive(ctx, discrepancies.UnbilledReceiveInput{
		BatchID:    facts.BatchID,
		SiteID:     facts.SiteID,
		ReceivedAt: facts.ReceivedAt,
		Open:       facts.Open,
		Quantity:   facts.Quantity,
		Unit:       facts.Unit,
		Closing:    closing,
		Actor:      facts.Actor,
	})
}
