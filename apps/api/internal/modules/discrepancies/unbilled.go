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

// UnbilledReceiveInput is the desired state of the unbilled_receive record of one
// receive batch (ADR-084). Open is false when the receive is covered by a bill line,
// voided or still inside the grace period: the record then closes. Quantity is the
// uncovered stock quantity, which is the difference of an open record. Closing, when
// set, is the reference recorded on every record this judgement closes.
type UnbilledReceiveInput struct {
	BatchID    uuid.UUID
	SiteID     *uuid.UUID
	ReceivedAt time.Time
	Open       bool
	Quantity   string
	Unit       string
	Closing    *refs.Ref
	Actor      string
}

// JudgeUnbilledReceive makes the unbilled_receive records of one receive batch match
// its current state. It is the only writer of unbilled_receive records, so a link, an
// unlink, a void and the daily sweep all reach the same decision. An open record with
// the same difference is kept; a different one is replaced; a closed variance the owner
// accepted is not reopened.
func (s *PostgresStore) JudgeUnbilledReceive(ctx context.Context, in UnbilledReceiveInput) error {
	if in.BatchID == uuid.Nil {
		return fmt.Errorf("%w: batch id is required", ErrInvalid)
	}
	source := refs.Ref{Module: SourceModuleInventory, Type: SourceTypeReceiveBatch, ID: in.BatchID, Version: 0}
	var desired *OpenInput
	if in.Open {
		if in.Quantity == "" {
			return fmt.Errorf("%w: quantity is required for an open unbilled receive", ErrInvalid)
		}
		unit := in.Unit
		if unit == "" {
			unit = "unit"
		}
		desired = &OpenInput{
			SiteID:       in.SiteID,
			Kind:         KindUnbilledReceive,
			Expected:     "0",
			Actual:       in.Quantity,
			Difference:   in.Quantity,
			Unit:         unit,
			DetectedAt:   timePtr(in.ReceivedAt),
			AssignedRole: DefaultOwnerRole(KindUnbilledReceive),
		}
	}
	_, err := s.ReconcileSource(ctx, source, desired, in.Closing, in.Actor, "")
	return err
}
