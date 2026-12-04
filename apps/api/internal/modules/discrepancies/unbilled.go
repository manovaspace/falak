package discrepancies

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// UnbilledGraceDays is the default age after which a receive with no bill opens an
// unbilled_receive discrepancy (Money doc §15).
const UnbilledGraceDays = 7

// OpenUnbilledReceive opens (or keeps) the unbilled_receive record of one receive
// batch. The batch is the source; expected is zero and the actual received quantity
// is the difference. An open record of the same difference is left alone.
func (s *PostgresStore) OpenUnbilledReceive(ctx context.Context, batchID uuid.UUID, siteID *uuid.UUID, receivedAt time.Time, quantity, unit, actor string) error {
	if batchID == uuid.Nil {
		return fmt.Errorf("%w: batch id is required", ErrInvalid)
	}
	if unit == "" {
		unit = "unit"
	}
	source := refs.Ref{Module: SourceModuleInventory, Type: SourceTypeReceiveBatch, ID: batchID, Version: 0}
	desired := &OpenInput{
		SiteID:       siteID,
		Kind:         KindUnbilledReceive,
		Expected:     "0",
		Actual:       quantity,
		Difference:   quantity,
		Unit:         unit,
		DetectedAt:   timePtr(receivedAt),
		AssignedRole: DefaultOwnerRole(KindUnbilledReceive),
	}
	_, err := s.ReconcileSource(ctx, source, desired, nil, actor, "")
	return err
}

// CloseUnbilledReceive closes the unbilled_receive record of a receive batch once a
// bill line links it. The closing reference is the bill line (ADR-084 self-closing).
// A nil closing ref means the batch closed without a bill line (for example a voided
// receive).
func (s *PostgresStore) CloseUnbilledReceive(ctx context.Context, batchID uuid.UUID, closing *refs.Ref, actor string) error {
	if batchID == uuid.Nil {
		return fmt.Errorf("%w: batch id is required", ErrInvalid)
	}
	source := refs.Ref{Module: SourceModuleInventory, Type: SourceTypeReceiveBatch, ID: batchID, Version: 0}
	_, err := s.ReconcileSource(ctx, source, nil, closing, actor, "")
	return err
}
