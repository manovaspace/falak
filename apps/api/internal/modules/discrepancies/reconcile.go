package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	// SourceModuleFinance owns bill lines.
	SourceModuleFinance = "finance"
	// SourceModuleInventory owns receive batches.
	SourceModuleInventory = "inventory"
	// SourceTypeReceiveBatch is the inventory receive an unbilled record points at.
	SourceTypeReceiveBatch = "receive_batch"
	// ItemTargetType is the tolerance target type for an inventory item.
	ItemTargetType = "item"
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
	ItemID           uuid.UUID
	Unit             string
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
	tol, err := s.itemTolerance(ctx, facts.ItemID)
	if err != nil {
		return ReconcileResult{}, err
	}
	factor := facts.ConversionFactor
	if factor == "" {
		factor = DefaultConversionFactor
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return ReconcileResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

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
				Unit:         facts.Unit,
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
	if err := tx.Commit(); err != nil {
		return ReconcileResult{}, err
	}
	return total, nil
}

// itemTolerance returns the item's tolerance, or a zero tolerance (exact match) when
// none is configured.
func (s *PostgresStore) itemTolerance(ctx context.Context, itemID uuid.UUID) (Tolerance, error) {
	tol, err := s.GetTolerance(ctx, ItemTargetType, itemID)
	if errors.Is(err, ErrNotFound) {
		return Tolerance{}, nil
	}
	if err != nil {
		return Tolerance{}, err
	}
	return tol, nil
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

const openBySourceSQL = `SELECT d.id, d.kind, d.difference::text
FROM discrepancies.discrepancies d
WHERE d.org_id = $1
  AND d.status = 'open'
  AND EXISTS (
      SELECT 1
      FROM discrepancies.discrepancy_refs dr
      WHERE dr.org_id = d.org_id
        AND dr.discrepancy_id = d.id
        AND dr.ref_role = 'source'
        AND dr.module = $2
        AND dr.type = $3
        AND dr.record_id = $4
  )
ORDER BY d.detected_at, d.id`

func openDiscrepanciesBySource(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, source refs.Ref) ([]openSourceRow, error) {
	rows, err := tx.QueryContext(ctx, openBySourceSQL, orgID, source.Module, source.Type, source.ID)
	if err != nil {
		return nil, fmt.Errorf("discrepancies: list open by source: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []openSourceRow
	for rows.Next() {
		var row openSourceRow
		var kind string
		if err := rows.Scan(&row.id, &kind, &row.difference); err != nil {
			return nil, fmt.Errorf("discrepancies: scan open by source: %w", err)
		}
		row.kind = Kind(kind)
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// acceptedWithDifference reports whether the owner resolved a record of desired's
// kind and difference by hand (explained, written off, corrected or dismissed).
// Auto-closed records do not count: a self-closed variance may reopen.
const acceptedSQL = `SELECT EXISTS (
  SELECT 1
  FROM discrepancies.discrepancies d
  WHERE d.org_id = $1
    AND d.status <> 'open'
    AND d.resolution_kind IS NOT NULL
    AND d.resolution_kind <> 'auto_closed'
    AND d.kind = $2
    AND d.difference = $5::numeric
    AND EXISTS (
        SELECT 1
        FROM discrepancies.discrepancy_refs dr
        WHERE dr.org_id = d.org_id
          AND dr.discrepancy_id = d.id
          AND dr.ref_role = 'source'
          AND dr.module = $3
          AND dr.type = $4
          AND dr.record_id = $6
    )
)`

func acceptedWithDifference(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, source refs.Ref, desired *OpenInput) (bool, error) {
	var accepted bool
	err := tx.QueryRowContext(ctx, acceptedSQL, orgID, string(desired.Kind), source.Module, source.Type, desiredDifference(desired), source.ID).Scan(&accepted)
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
