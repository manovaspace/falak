package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Source refs used by the purchase reconciliation (ADR-082, ADR-084). The module
// names match the owning modules; the types are source records, not tables.
const (
	// SourceTypeBillLine is the bill line whose received quantity is compared.
	SourceTypeBillLine = "document_line"
	// SourceTypeBillLinePrice is the bill line whose unit price is compared. It is a
	// separate source so a price record never closes with a quantity record.
	SourceTypeBillLinePrice = "document_line_price"
	// SourceTypeBillLineConversion is the bill line whose supplier unit lacks a
	// conversion to the item's stock unit (#675).
	SourceTypeBillLineConversion = "document_line_conversion"
	// MissingConversionReason is recorded when a bill line uses a supplier unit
	// without a conversion entry (#675).
	MissingConversionReason = "missing_conversion"
	// SourceModuleFinance owns bill lines.
	SourceModuleFinance = "finance"
	// SourceModuleInventory owns receive batches.
	SourceModuleInventory = "inventory"
	// SourceTypeReceiveBatch is the inventory receive an unbilled record points at.
	SourceTypeReceiveBatch = "receive_batch"
	// ItemTargetType is the tolerance target type for an inventory item.
	ItemTargetType = "item"
	// CategoryTargetType is the tolerance target type for an inventory category.
	CategoryTargetType = "category"
	// PriceVarianceUnit is the currency unit stored on price_variance discrepancies.
	PriceVarianceUnit = "toman"
)

// ReconcileResult reports what one reconciliation changed. Opened is uuid.Nil when
// nothing was opened.
type ReconcileResult struct {
	Opened uuid.UUID
	Closed int
}

// BillLineFacts is the state of one bill line and its receives, read by the
// expenses module and judged here. Quantities are decimal strings. ReceivedKnown is
// false while any receive of the line is pending or failed: the received side is
// incomplete, so the quantity record is left as it is.
type BillLineFacts struct {
	ExpenseID        uuid.UUID
	LineID           uuid.UUID
	SiteID           *uuid.UUID
	SupplierPartyID  *uuid.UUID
	ItemID           uuid.UUID
	CategoryID       *uuid.UUID
	Posted           bool
	Unit             string
	SupplierUnit     string
	Billed           string
	ConversionFactor string
	Received         string
	ReceivedKnown    bool
	HasReceipts      bool
	BillPrice        string
	PriceBaseline    string
	ClosingRef       *refs.Ref
	Actor            string
	DetectedAt       time.Time
}

// ReconcileSource makes the open discrepancies of one source match desired. desired
// nil closes every open discrepancy of the source. A non-nil desired closes the open
// ones of another kind, then opens desired unless an open one of its kind already
// carries the same difference. A closed variance the owner accepted with the same
// difference is not reopened, so a replay cannot undo a decision. closing, when set,
// is recorded as the resulting reference of every closed record.
func (s *PostgresStore) ReconcileSource(ctx context.Context, source refs.Ref, desired *OpenInput, closing *refs.Ref, actor, note string) (ReconcileResult, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return ReconcileResult{}, tenancy.ErrOrgRequired
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ReconcileResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := s.reconcileSourceTx(ctx, tx, orgID, source, desired, closing, actor, note)
	if err != nil {
		return ReconcileResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ReconcileResult{}, err
	}
	return res, nil
}

// ReconcileBillLine judges one bill line. The quantity record compares the billed
// quantity, converted to stock units, with the trusted received quantity; the price
// record compares the bill unit price with the baseline. Both run in one transaction.
// Replaying the same facts changes nothing, because each decision is a function of
// the current state.
func (s *PostgresStore) ReconcileBillLine(ctx context.Context, facts BillLineFacts) (ReconcileResult, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return ReconcileResult{}, tenancy.ErrOrgRequired
	}
	if facts.LineID == uuid.Nil || facts.ItemID == uuid.Nil {
		return ReconcileResult{}, fmt.Errorf("%w: line and item are required", ErrInvalid)
	}
	tol, err := s.itemTolerance(ctx, facts.ItemID, facts.CategoryID)
	if err != nil {
		return ReconcileResult{}, err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ReconcileResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	factor := facts.ConversionFactor
	var missingConvDesired *OpenInput
	supplierUnit := strings.TrimSpace(facts.SupplierUnit)
	stockUnit := strings.TrimSpace(facts.Unit)
	if factor == "" && supplierUnit != "" && !strings.EqualFold(supplierUnit, stockUnit) {
		var foundConv bool
		if facts.SupplierPartyID != nil && *facts.SupplierPartyID != uuid.Nil {
			conv, convErr := getUnitConversionTx(ctx, tx, orgID, *facts.SupplierPartyID, facts.ItemID, supplierUnit)
			if convErr == nil {
				factor = conv.Factor
				foundConv = true
			} else if !errors.Is(convErr, ErrNotFound) {
				return ReconcileResult{}, convErr
			}
		}
		if !foundConv && facts.Posted {
			factor = DefaultConversionFactor
			reason := MissingConversionReason
			missingConvDesired = &OpenInput{
				SiteID:       facts.SiteID,
				Kind:         KindPriceVariance,
				Expected:     "1",
				Actual:       "0",
				Difference:   "-1",
				Unit:         supplierUnit,
				DetectedAt:   timePtr(facts.DetectedAt),
				AssignedRole: DefaultOwnerRole(KindPriceVariance),
				Note:         &reason,
			}
		}
	}
	if factor == "" {
		factor = DefaultConversionFactor
	}

	lineRef := refs.Ref{Module: SourceModuleFinance, Type: SourceTypeBillLine, ID: facts.LineID, Version: 0}
	var total ReconcileResult

	if facts.ReceivedKnown {
		var quantityDesired *OpenInput
		if facts.HasReceipts {
			cmp, err := CompareQuantity(facts.Billed, facts.Received, factor, tol)
			if err != nil {
				return ReconcileResult{}, err
			}
			if cmp.Kind != "" {
				quantityDesired = &OpenInput{
					SiteID:       facts.SiteID,
					Kind:         cmp.Kind,
					Expected:     cmp.Expected,
					Actual:       cmp.Actual,
					Difference:   cmp.Difference,
					Unit:         facts.Unit,
					DetectedAt:   timePtr(facts.DetectedAt),
					AssignedRole: DefaultOwnerRole(cmp.Kind),
				}
			}
		}
		res, err := s.reconcileSourceTx(ctx, tx, orgID, lineRef, quantityDesired, facts.ClosingRef, facts.Actor, "")
		if err != nil {
			return ReconcileResult{}, err
		}
		total.Closed += res.Closed
		total.Opened = maxUUID(total.Opened, res.Opened)
	}

	priceRef := refs.Ref{Module: SourceModuleFinance, Type: SourceTypeBillLinePrice, ID: facts.LineID, Version: 0}
	var priceDesired *OpenInput
	if facts.PriceBaseline != "" && facts.BillPrice != "" {
		cmp, err := ComparePrice(facts.PriceBaseline, facts.BillPrice, tol)
		if err != nil {
			return ReconcileResult{}, err
		}
		if cmp.Outside {
			priceDesired = &OpenInput{
				SiteID:       facts.SiteID,
				Kind:         KindPriceVariance,
				Expected:     cmp.Expected,
				Actual:       cmp.Actual,
				Difference:   cmp.Difference,
				Unit:         PriceVarianceUnit,
				DetectedAt:   timePtr(facts.DetectedAt),
				AssignedRole: DefaultOwnerRole(KindPriceVariance),
			}
		}
	}
	res, err := s.reconcileSourceTx(ctx, tx, orgID, priceRef, priceDesired, nil, facts.Actor, "")
	if err != nil {
		return ReconcileResult{}, err
	}
	total.Closed += res.Closed
	total.Opened = maxUUID(total.Opened, res.Opened)

	convRef := refs.Ref{Module: SourceModuleFinance, Type: SourceTypeBillLineConversion, ID: facts.LineID, Version: 0}
	convRes, err := s.reconcileSourceTx(ctx, tx, orgID, convRef, missingConvDesired, nil, facts.Actor, "")
	if err != nil {
		return ReconcileResult{}, err
	}
	total.Closed += convRes.Closed
	total.Opened = maxUUID(total.Opened, convRes.Opened)

	if err := tx.Commit(); err != nil {
		return ReconcileResult{}, err
	}
	return total, nil
}

// itemTolerance returns the item's tolerance, falling back to its category tolerance,
// or a zero tolerance (exact match) when neither is configured.
func (s *PostgresStore) itemTolerance(ctx context.Context, itemID uuid.UUID, categoryID *uuid.UUID) (Tolerance, error) {
	tol, err := s.GetTolerance(ctx, ItemTargetType, itemID)
	if err == nil {
		return tol, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Tolerance{}, err
	}
	if categoryID != nil && *categoryID != uuid.Nil {
		catTol, catErr := s.GetTolerance(ctx, CategoryTargetType, *categoryID)
		if catErr == nil {
			return catTol, nil
		}
		if !errors.Is(catErr, ErrNotFound) {
			return Tolerance{}, catErr
		}
	}
	return Tolerance{}, nil
}

// reconcileSourceTx is ReconcileSource inside the caller's transaction. A
// transaction-scoped advisory lock per source serializes concurrent reconciliations
// of the same record, so two replays cannot both open a record.
func (s *PostgresStore) reconcileSourceTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, source refs.Ref, desired *OpenInput, closing *refs.Ref, actor, note string) (ReconcileResult, error) {
	if err := source.Validate(); err != nil {
		return ReconcileResult{}, fmt.Errorf("%w: source: %v", ErrInvalid, err)
	}
	if closing != nil {
		if err := closing.Validate(); err != nil {
			return ReconcileResult{}, fmt.Errorf("%w: closing: %v", ErrInvalid, err)
		}
	}
	if desired != nil && !ValidKind(desired.Kind) {
		return ReconcileResult{}, ErrInvalidKind
	}
	lockKey := fmt.Sprintf("discrepancy-source:%s:%s:%s:%s", orgID, source.Module, source.Type, source.ID)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey); err != nil {
		return ReconcileResult{}, fmt.Errorf("discrepancies: lock source: %w", err)
	}

	open, err := openDiscrepanciesBySource(ctx, tx, orgID, source)
	if err != nil {
		return ReconcileResult{}, err
	}
	var res ReconcileResult
	keep := false
	for _, o := range open {
		if desired != nil && o.kind == desired.Kind && o.difference == desiredDifference(desired) {
			keep = true
			continue
		}
		closed, err := closeOpenDiscrepancyTx(ctx, tx, orgID, o.id, closing, actor, note)
		if err != nil {
			return ReconcileResult{}, err
		}
		if closed {
			res.Closed++
		}
	}
	if desired == nil || keep {
		return res, nil
	}
	accepted, err := acceptedWithDifference(ctx, tx, orgID, source, desired)
	if err != nil {
		return ReconcileResult{}, err
	}
	if accepted {
		return res, nil
	}
	input := *desired
	input.SourceRefs = []refs.Ref{source}
	created, err := s.openTx(ctx, tx, input)
	if err != nil {
		return ReconcileResult{}, err
	}
	res.Opened = created.ID
	return res, nil
}

// openSourceRow is one open discrepancy on a source.
type openSourceRow struct {
	id         uuid.UUID
	kind       Kind
	difference string
}

// openDiscrepanciesBySource lists the open records of one source, oldest first.
func openDiscrepanciesBySource(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, source refs.Ref) ([]openSourceRow, error) {
	rows, err := sqlcgen.New(tx).ListOpenDiscrepanciesBySource(ctx, sqlcgen.ListOpenDiscrepanciesBySourceParams{
		OrgID:        orgID,
		SourceModule: source.Module,
		SourceType:   source.Type,
		SourceID:     source.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("discrepancies: list open by source: %w", err)
	}
	out := make([]openSourceRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, openSourceRow{id: row.ID, kind: Kind(row.Kind), difference: row.Difference})
	}
	return out, nil
}

// acceptedWithDifference reports whether the owner resolved a record of desired's
// kind and difference by hand (explained, written off, corrected or dismissed).
// Auto-closed records do not count: a self-closed variance may reopen.
func acceptedWithDifference(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, source refs.Ref, desired *OpenInput) (bool, error) {
	accepted, err := sqlcgen.New(tx).AcceptedDiscrepancyExistsForSource(ctx, sqlcgen.AcceptedDiscrepancyExistsForSourceParams{
		OrgID:        orgID,
		Kind:         string(desired.Kind),
		Difference:   desiredDifference(desired),
		SourceModule: source.Module,
		SourceType:   source.Type,
		SourceID:     source.ID,
	})
	if err != nil {
		return false, fmt.Errorf("discrepancies: check accepted variance: %w", err)
	}
	return accepted, nil
}

// closeOpenDiscrepancyTx closes one open record with the same steps as
// CloseBySourceTx: status, resulting reference and an auto_closed history entry.
func closeOpenDiscrepancyTx(ctx context.Context, tx *sql.Tx, orgID, discID uuid.UUID, closing *refs.Ref, actor, note string) (bool, error) {
	q := sqlcgen.New(tx)
	noteNull := nullStringFromTrimmed(note)
	actorNull := nullStringFromTrimmed(actor)
	affected, err := q.CloseDiscrepancyByID(ctx, sqlcgen.CloseDiscrepancyByIDParams{
		OrgID:             orgID,
		ID:                discID,
		ResolutionNote:    noteNull,
		ResolvedBySubject: actorNull,
	})
	if err != nil {
		return false, err
	}
	if affected == 0 {
		return false, nil
	}
	if closing != nil {
		if err := q.InsertDiscrepancyRef(ctx, sqlcgen.InsertDiscrepancyRefParams{
			ID:            uuid.New(),
			OrgID:         orgID,
			DiscrepancyID: discID,
			RefRole:       "resulting",
			Module:        closing.Module,
			Type:          closing.Type,
			RecordID:      closing.ID,
			Version:       closing.Version,
		}); err != nil {
			return false, err
		}
	}
	if _, err := q.InsertDiscrepancyHistory(ctx, sqlcgen.InsertDiscrepancyHistoryParams{
		ID:             uuid.New(),
		OrgID:          orgID,
		DiscrepancyID:  discID,
		EventKind:      string(HistoryEventAutoClosed),
		ActorSubject:   actorNull,
		ResolutionKind: sql.NullString{String: "auto_closed", Valid: true},
		Note:           noteNull,
	}); err != nil {
		return false, err
	}
	return true, nil
}

// desiredDifference is the difference text a new record would store.
func desiredDifference(in *OpenInput) string {
	if in == nil {
		return ""
	}
	if in.Difference != "" {
		if r, err := parseDecimalRat("difference", in.Difference); err == nil {
			return formatRatDecimal(r, 6)
		}
		return in.Difference
	}
	diff, err := computeDifference(in.Expected, in.Actual)
	if err != nil {
		return ""
	}
	return diff
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func maxUUID(a, b uuid.UUID) uuid.UUID {
	if b != uuid.Nil {
		return b
	}
	return a
}
