package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// UnbilledReceiveGraceDays is the age after which a receive with no bill opens an
// unbilled_receive discrepancy (Money doc §15, ADR-084).
const UnbilledReceiveGraceDays = 7

// ReceiveDiscrepancies is the narrow port expenses uses to keep purchase
// discrepancies in step with bill lines and receives (ADR-052, ADR-084). Expenses
// decides nothing about them: it reads its own facts and asks the discrepancies
// module to judge. The app adapter implements it over the discrepancies module.
// Every call runs after the bill or link change has committed, and a failure is
// logged, never returned to the caller, so a discrepancy problem cannot block a bill
// or a receive.
type ReceiveDiscrepancies interface {
	// ReconcileBillLine makes the quantity and price records of one bill line match
	// its facts.
	ReconcileBillLine(ctx context.Context, facts BillLineDiscrepancyFacts) error
	// JudgeUnbilledReceive makes the unbilled_receive record of one receive match
	// its state: open with the uncovered quantity, or closed.
	JudgeUnbilledReceive(ctx context.Context, facts UnbilledReceiveDiscrepancyFacts) error
	// DismissBillLines closes the open quantity and price records of bill lines that
	// no longer exist, because an edit removed them (#676).
	DismissBillLines(ctx context.Context, lineIDs []uuid.UUID, actor, reason string) error
}

// removedBillLineReason is the resolution note of a record whose bill line an edit removed.
const removedBillLineReason = "bill line removed from the bill"

// UnitConversionReader is optionally implemented by ReceiveDiscrepancies adapters
// to resolve supplier-unit conversion factors for payableReduction (#1443 Q6A).
type UnitConversionReader interface {
	LookupUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string) (factor string, found bool, err error)
}

// BillLineDiscrepancyFacts is the state of one bill line and its receives. Quantities
// are decimal strings. ReceivedKnown is false while a receive of the line is pending
// or failed. ClosingBatchID names the receive that caused the check, when there is one.
type BillLineDiscrepancyFacts struct {
	ExpenseID        uuid.UUID
	LineID           uuid.UUID
	SiteID           *uuid.UUID
	SupplierPartyID  *uuid.UUID
	ItemID           uuid.UUID
	CategoryID       *uuid.UUID
	Posted           bool
	Unit             string
	SupplierUnit     string
	ConversionFactor string
	Billed           string
	Received         string
	ReceivedKnown    bool
	HasReceipts      bool
	BillPrice        string
	PriceBaseline    string
	ClosingBatchID   *uuid.UUID
	Actor            string
	DetectedAt       time.Time
}

// UnbilledReceiveDiscrepancyFacts is the state of one receive with respect to bills.
// Open is false when the receive is covered by a bill line, voided, or still inside the
// grace period; the record then closes. Quantity is the uncovered stock quantity.
// ClosingLineID names the bill line that covered the receive, when a link caused the check.
type UnbilledReceiveDiscrepancyFacts struct {
	BatchID       uuid.UUID
	SiteID        *uuid.UUID
	ReceivedAt    time.Time
	Open          bool
	Quantity      string
	Unit          string
	ClosingLineID *uuid.UUID
	Actor         string
}

// WithReceiveDiscrepancies sets the purchase discrepancy port. A nil port leaves
// every reconciliation out; bills and receives still work.
func (s *PostgresStore) WithReceiveDiscrepancies(port ReceiveDiscrepancies) *PostgresStore {
	s.receiveDiscrepancies = port
	return s
}

// WithItems sets the inventory item port used to read each item's stock unit
// when reconciling supplier units (#675).
func (s *PostgresStore) WithItems(items ItemPort) *PostgresStore {
	s.itemPort = items
	return s
}

// billLineSnapshot is the read side of one bill line: the bill, the item, the
// received total and the price baseline. priceBaseline is empty when the item has no
// earlier posted purchase.
type billLineSnapshot struct {
	itemID           uuid.UUID
	siteID           *uuid.UUID
	supplierPartyID  *uuid.UUID
	supplierUnit     string
	conversionFactor string
	billed           string
	billPrice        string
	recordStatus     string
	allocCount       int
	allocOpen        int
	linkCount        int
	received         string
	priceBaseline    string
}

// loadBillLineSnapshot reads one bill line. It returns false when the line has no
// item, because only a line with an item has stock to compare.
func (s *PostgresStore) loadBillLineSnapshot(ctx context.Context, orgID, expenseID, lineID uuid.UUID) (billLineSnapshot, bool, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return billLineSnapshot{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	row, err := q.GetBillLineForDiscrepancies(ctx, sqlcgen.GetBillLineForDiscrepanciesParams{
		OrgID:     orgID,
		LineID:    lineID,
		ExpenseID: expenseID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return billLineSnapshot{}, false, nil
	}
	if err != nil {
		return billLineSnapshot{}, false, fmt.Errorf("expenses: read bill line for discrepancies: %w", err)
	}
	if !row.ItemID.Valid {
		return billLineSnapshot{}, false, nil
	}
	snap := billLineSnapshot{
		itemID:       row.ItemID.UUID,
		billed:       row.Quantity,
		billPrice:    row.UnitPrice,
		recordStatus: row.RecordStatus,
		allocCount:   int(row.AllocCount),
		allocOpen:    int(row.AllocOpen),
		linkCount:    int(row.LinkCount),
		received:     row.Received,
	}
	if row.SiteID.Valid {
		site := row.SiteID.UUID
		snap.siteID = &site
	}
	if row.ProviderID.Valid {
		provider := row.ProviderID.UUID
		snap.supplierPartyID = &provider
	}
	if row.SupplierUnit.Valid {
		snap.supplierUnit = row.SupplierUnit.String
	}
	if snap.supplierUnit != "" && snap.supplierPartyID != nil && *snap.supplierPartyID != uuid.Nil {
		if reader, ok := s.receiveDiscrepancies.(UnitConversionReader); ok {
			if factor, found, convErr := reader.LookupUnitConversion(ctx, *snap.supplierPartyID, snap.itemID, snap.supplierUnit); convErr == nil && found {
				snap.conversionFactor = factor
			}
		}
	}
	baselineRow, err := q.GetPriceBaselineForItem(ctx, sqlcgen.GetPriceBaselineForItemParams{
		OrgID:     orgID,
		ItemID:    uuid.NullUUID{UUID: snap.itemID, Valid: true},
		ExpenseID: expenseID,
	})
	switch {
	case err == nil:
		snap.priceBaseline = baselineRow.UnitPrice
		if baselineRow.SupplierUnit.Valid && baselineRow.SupplierUnit.String != "" && baselineRow.SupplierPartyID.Valid {
			if reader, ok := s.receiveDiscrepancies.(UnitConversionReader); ok {
				if factor, found, convErr := reader.LookupUnitConversion(ctx, baselineRow.SupplierPartyID.UUID, snap.itemID, baselineRow.SupplierUnit.String); convErr == nil && found {
					if priceRat, pErr := parseDecimal(baselineRow.UnitPrice); pErr == nil {
						if factorRat, fErr := parseDecimal(factor); fErr == nil && factorRat.Sign() > 0 {
							norm := new(big.Rat).Quo(priceRat, factorRat)
							snap.priceBaseline = norm.FloatString(6)
						}
					}
				}
			}
		}
	case errors.Is(err, sql.ErrNoRows):
	default:
		return billLineSnapshot{}, false, fmt.Errorf("expenses: read price baseline: %w", err)
	}
	return snap, true, nil
}

// ReconcileBillsForUnitConversion re-reconciles every posted bill line matching the
// updated supplier unit conversion (#1443 Q7A). Best effort: failures are logged.
func (s *PostgresStore) ReconcileBillsForUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		slog.Default().Warn("unit conversion reconcile: begin tx failed", "error", err.Error())
		return
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT el.expense_id, el.id
		FROM expenses.expense_lines el
		JOIN expenses.expenses e ON e.org_id = el.org_id AND e.id = el.expense_id
		WHERE el.org_id = $1
		  AND e.record_status = 'posted'
		  AND COALESCE(e.counterparty_party_id, e.provider_id) = $2
		  AND el.item_id = $3
		  AND lower(btrim(el.supplier_unit)) = lower(btrim($4))`,
		orgID, supplierPartyID, itemID, supplierUnit)
	if err != nil {
		_ = tx.Rollback()
		slog.Default().Warn("unit conversion reconcile: query lines failed", "error", err.Error())
		return
	}
	type pair struct{ expenseID, lineID uuid.UUID }
	byExpense := make(map[uuid.UUID][]uuid.UUID)
	var order []uuid.UUID
	for rows.Next() {
		var p pair
		if scanErr := rows.Scan(&p.expenseID, &p.lineID); scanErr != nil {
			_ = rows.Close()
			_ = tx.Rollback()
			slog.Default().Warn("unit conversion reconcile: scan line failed", "error", scanErr.Error())
			return
		}
		if _, seen := byExpense[p.expenseID]; !seen {
			order = append(order, p.expenseID)
		}
		byExpense[p.expenseID] = append(byExpense[p.expenseID], p.lineID)
	}
	_ = rows.Close()
	_ = tx.Rollback()
	for _, expenseID := range order {
		s.ReconcileBillLinesAfterCommit(ctx, orgID, expenseID, byExpense[expenseID], nil, "system")
	}
}

// ReconcileBillLinesAfterCommit re-judges the given bill lines (all lines when
// lineIDs is empty) after a change has committed. It is best effort: every failure
// is logged and the caller's result stands.
func (s *PostgresStore) ReconcileBillLinesAfterCommit(ctx context.Context, orgID, expenseID uuid.UUID, lineIDs []uuid.UUID, closingBatch *uuid.UUID, actor string) {
	ctx = tenancy.WithOrg(ctx, orgID)
	// The payable follows the received quantity whether or not the purchase discrepancy
	// port is wired, so it refreshes first (#674).
	if err := s.refreshPayableReduction(ctx, orgID, expenseID); err != nil {
		slog.Default().Warn("purchase payable: refresh received shortfall failed", "expense_id", expenseID.String(), "error", err.Error())
	}
	if s.receiveDiscrepancies == nil {
		return
	}
	if len(lineIDs) == 0 {
		all, err := s.billLineIDs(ctx, orgID, expenseID)
		if err != nil {
			slog.Default().Warn("purchase discrepancies: list bill lines failed", "expense_id", expenseID.String(), "error", err.Error())
			return
		}
		lineIDs = all
	}
	for _, lineID := range lineIDs {
		if err := s.reconcileBillLine(ctx, orgID, expenseID, lineID, closingBatch, actor); err != nil {
			slog.Default().Warn("purchase discrepancies: reconcile bill line failed", "expense_id", expenseID.String(), "line_id", lineID.String(), "error", err.Error())
		}
	}
}

func (s *PostgresStore) billLineIDs(ctx context.Context, orgID, expenseID uuid.UUID) ([]uuid.UUID, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	return sqlcgen.New(tx).ListBillLineIDsForExpense(ctx, sqlcgen.ListBillLineIDsForExpenseParams{
		OrgID:     orgID,
		ExpenseID: expenseID,
	})
}

// reconcileBillLine builds the facts of one line and hands them to the port.
func (s *PostgresStore) reconcileBillLine(ctx context.Context, orgID, expenseID, lineID uuid.UUID, closingBatch *uuid.UUID, actor string) error {
	snap, ok, err := s.loadBillLineSnapshot(ctx, orgID, expenseID, lineID)
	if err != nil || !ok {
		return err
	}
	posted := snap.recordStatus == "posted"
	stockUnit := discrepancyUnit
	if s.itemPort != nil {
		if item, itemErr := s.itemPort.GetItem(ctx, snap.itemID); itemErr == nil && item != nil && item.Unit != "" {
			stockUnit = item.Unit
		}
	}
	facts := BillLineDiscrepancyFacts{
		ExpenseID:        expenseID,
		LineID:           lineID,
		SiteID:           snap.siteID,
		SupplierPartyID:  snap.supplierPartyID,
		ItemID:           snap.itemID,
		Posted:           posted,
		Unit:             stockUnit,
		SupplierUnit:     snap.supplierUnit,
		ConversionFactor: snap.conversionFactor,
		Billed:           snap.billed,
		Received:         snap.received,
		ReceivedKnown:    snap.allocOpen == 0,
		HasReceipts:      snap.allocCount > 0 || snap.linkCount > 0,
		ClosingBatchID:   closingBatch,
		Actor:            actor,
		DetectedAt:       time.Now().UTC(),
	}
	if posted {
		billPrice := snap.billPrice
		if snap.conversionFactor != "" {
			if priceRat, pErr := parseDecimal(snap.billPrice); pErr == nil {
				if factorRat, fErr := parseDecimal(snap.conversionFactor); fErr == nil && factorRat.Sign() > 0 {
					billPrice = new(big.Rat).Quo(priceRat, factorRat).FloatString(6)
				}
			}
		}
		facts.BillPrice = billPrice
		facts.PriceBaseline = snap.priceBaseline
	}
	return s.receiveDiscrepancies.ReconcileBillLine(ctx, facts)
}

// discrepancyUnit labels a purchase discrepancy. The bill line has no unit of its own
// yet, so quantities are read in the item's stock unit (see the report on issue 622).
const discrepancyUnit = "unit"

// unbilledCandidate is one receive that is past the grace period, not voided and has
// at least one stock line that no active bill link covers.
type unbilledCandidate struct {
	batchID    uuid.UUID
	siteID     uuid.UUID
	receivedAt time.Time
	quantity   string
}

// unbilledCandidates lists the receives that should carry an open unbilled_receive
// record as of asOf: received at or before asOf minus the grace period. batchID
// narrows the list to one receive.
func (s *PostgresStore) unbilledCandidates(ctx context.Context, orgID uuid.UUID, asOf time.Time, batchID *uuid.UUID) ([]unbilledCandidate, error) {
	cutoff := asOf.Add(-time.Duration(UnbilledReceiveGraceDays) * 24 * time.Hour)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := sqlcgen.New(tx).ListUnbilledReceiptCandidates(ctx, sqlcgen.ListUnbilledReceiptCandidatesParams{
		OrgID:          orgID,
		ReceivedBefore: cutoff,
		BatchID:        nullUUIDFromPtr(batchID),
	})
	if err != nil {
		return nil, fmt.Errorf("expenses: list unbilled receipts: %w", err)
	}
	out := make([]unbilledCandidate, 0, len(rows))
	for _, row := range rows {
		out = append(out, unbilledCandidate{
			batchID:    row.BatchID,
			siteID:     row.SiteID,
			receivedAt: row.ReceivedAt,
			quantity:   row.UncoveredQuantity,
		})
	}
	return out, nil
}

// judgeUnbilledReceipt makes the unbilled_receive record of one receive match its
// state as of asOf. closingLine is the bill line that covered the receive, when a link
// caused the judgement; nil for an unlink, a void or the sweep.
func (s *PostgresStore) judgeUnbilledReceipt(ctx context.Context, orgID, batchID uuid.UUID, closingLine *uuid.UUID, actor string, asOf time.Time) error {
	candidates, err := s.unbilledCandidates(ctx, orgID, asOf, &batchID)
	if err != nil {
		return err
	}
	facts := UnbilledReceiveDiscrepancyFacts{
		BatchID:       batchID,
		Unit:          "",
		ClosingLineID: closingLine,
		Actor:         actor,
	}
	if len(candidates) == 1 {
		c := candidates[0]
		site := c.siteID
		facts.Open = true
		facts.SiteID = &site
		facts.ReceivedAt = c.receivedAt
		facts.Quantity = c.quantity
	}
	return s.receiveDiscrepancies.JudgeUnbilledReceive(ctx, facts)
}

// judgeUnbilledAfterLink re-judges the unbilled record of each receive that a link
// touched, then re-judges the bill line. A receive the line fully covers closes; one
// with an uncovered remainder past the grace period reopens with that remainder. It is
// best effort.
func (s *PostgresStore) judgeUnbilledAfterLink(ctx context.Context, orgID, expenseID, lineID uuid.UUID, batchIDs []uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	line := lineID
	for _, batchID := range batchIDs {
		if err := s.judgeUnbilledReceipt(ctx, orgID, batchID, &line, actor, time.Now().UTC()); err != nil {
			slog.Default().Warn("purchase discrepancies: judge unbilled receive failed", "batch_id", batchID.String(), "error", err.Error())
		}
	}
	var closing *uuid.UUID
	if len(batchIDs) > 0 {
		last := batchIDs[len(batchIDs)-1]
		closing = &last
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, expenseID, []uuid.UUID{lineID}, closing, actor)
}

// judgeUnbilledAfterUnlink re-judges the unbilled record of a receive whose link to a
// bill line was released, then re-judges the line. A receive still past the grace period
// with no other bill line covering it reopens at once, instead of waiting for the daily
// sweep. It is best effort.
func (s *PostgresStore) judgeUnbilledAfterUnlink(ctx context.Context, orgID, expenseID, lineID, batchID uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	if err := s.judgeUnbilledReceipt(ctx, orgID, batchID, nil, actor, time.Now().UTC()); err != nil {
		slog.Default().Warn("purchase discrepancies: judge unlinked receive failed", "batch_id", batchID.String(), "error", err.Error())
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, expenseID, []uuid.UUID{lineID}, nil, actor)
}

// SweepUnbilledReceives judges the unbilled receives older than the grace period as
// of asOf and opens the records they need. It implements the daily sweep of the
// discrepancies ageing runner. Opening is idempotent: a receive that already has its
// record is left alone.
func (s *PostgresStore) SweepUnbilledReceives(ctx context.Context, orgID uuid.UUID, asOf time.Time) (int, error) {
	if s.receiveDiscrepancies == nil {
		return 0, nil
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	candidates, err := s.unbilledCandidates(ctx, orgID, asOf, nil)
	if err != nil {
		return 0, err
	}
	opened := 0
	var lastErr error
	for _, c := range candidates {
		site := c.siteID
		err := s.receiveDiscrepancies.JudgeUnbilledReceive(ctx, UnbilledReceiveDiscrepancyFacts{
			BatchID:    c.batchID,
			SiteID:     &site,
			ReceivedAt: c.receivedAt,
			Open:       true,
			Quantity:   c.quantity,
			Unit:       "",
			Actor:      "system",
		})
		if err != nil {
			lastErr = err
			slog.Default().Warn("purchase discrepancies: open unbilled receive failed", "batch_id", c.batchID.String(), "error", err.Error())
			continue
		}
		opened++
	}
	return opened, lastErr
}

// activeLinkedLine is one bill line with an active receipt link to a receive.
type activeLinkedLine struct {
	expenseID uuid.UUID
	lineID    uuid.UUID
}

// activeLinkedLinesTx lists the bill lines that an active link ties to a receive,
// read before the receive is voided so that they can be re-judged afterwards.
func activeLinkedLinesTx(ctx context.Context, tx *sql.Tx, org, batchID uuid.UUID) ([]activeLinkedLine, error) {
	rows, err := sqlcgen.New(tx).ListActiveLinkedLinesForReceipt(ctx, sqlcgen.ListActiveLinkedLinesForReceiptParams{
		OrgID:   org,
		BatchID: batchID,
	})
	if err != nil {
		return nil, fmt.Errorf("expenses: list linked lines: %w", err)
	}
	out := make([]activeLinkedLine, 0, len(rows))
	for _, row := range rows {
		out = append(out, activeLinkedLine{expenseID: row.ExpenseID, lineID: row.LineID})
	}
	return out, nil
}

// reconcileVoidedReceiveAfterCommit closes the unbilled record of a voided receive and
// re-judges the bill lines it had been linked to. Best effort.
func (s *PostgresStore) reconcileVoidedReceiveAfterCommit(ctx context.Context, org, batchID uuid.UUID, lines []activeLinkedLine, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, org)
	if err := s.judgeUnbilledReceipt(ctx, org, batchID, nil, actor, time.Now().UTC()); err != nil {
		slog.Default().Warn("purchase discrepancies: close voided receive failed", "batch_id", batchID.String(), "error", err.Error())
	}
	for _, l := range lines {
		s.ReconcileBillLinesAfterCommit(ctx, org, l.expenseID, []uuid.UUID{l.lineID}, nil, actor)
	}
}

// reconcileAllocationAfterOutcome re-judges the bill line of a bill-first receive
// allocation whose outcome has committed. The batch is the closing receive when the
// outcome is a recorded one. Best effort.
func (s *PostgresStore) reconcileAllocationAfterOutcome(ctx context.Context, org uuid.UUID, requestID uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		slog.Default().Warn("purchase discrepancies: read allocation failed", "error", err.Error())
		return
	}
	alloc, err := sqlcgen.New(tx).GetReceiveAllocationForOutcome(ctx, sqlcgen.GetReceiveAllocationForOutcomeParams{
		OrgID:     org,
		RequestID: requestID,
	})
	_ = tx.Rollback()
	if errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		slog.Default().Warn("purchase discrepancies: read allocation failed", "error", err.Error())
		return
	}
	var closing *uuid.UUID
	if alloc.InventoryBatchID.Valid {
		id := alloc.InventoryBatchID.UUID
		closing = &id
	}
	s.ReconcileBillLinesAfterCommit(ctx, org, alloc.ExpenseID, []uuid.UUID{alloc.LineID}, closing, actor)
}

// activeReceiptBatchesTx lists the receives a bill is linked to, read before the bill
// is voided, because the void releases those links.
func activeReceiptBatchesTx(ctx context.Context, tx *sql.Tx, org, expenseID uuid.UUID) ([]uuid.UUID, error) {
	batches, err := sqlcgen.New(tx).ListActiveReceiptBatchesForExpense(ctx, sqlcgen.ListActiveReceiptBatchesForExpenseParams{
		OrgID:     org,
		ExpenseID: expenseID,
	})
	if err != nil {
		return nil, fmt.Errorf("expenses: list receipts of bill: %w", err)
	}
	return batches, nil
}

// dismissRemovedBillLinesAfterCommit closes the discrepancy records of bill lines that an
// edit removed from the bill, so no open record points at a line that is gone (#676).
// Best effort: a failure is logged and never undoes the committed edit.
func (s *PostgresStore) dismissRemovedBillLinesAfterCommit(ctx context.Context, org uuid.UUID, lineIDs []uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil || len(lineIDs) == 0 {
		return
	}
	ctx = tenancy.WithOrg(ctx, org)
	if err := s.receiveDiscrepancies.DismissBillLines(ctx, lineIDs, actor, removedBillLineReason); err != nil {
		slog.Default().Warn("purchase discrepancies: dismiss removed bill lines failed", "line_count", len(lineIDs), "error", err.Error())
	}
}

// judgeReleasedReceiptsAfterCommit re-judges the unbilled record of each receive whose
// link a bill void released. Those receives return to the unbilled list at once. Best effort.
func (s *PostgresStore) judgeReleasedReceiptsAfterCommit(ctx context.Context, org, expenseID uuid.UUID, batchIDs []uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, org)
	for _, batchID := range batchIDs {
		if err := s.judgeUnbilledReceipt(ctx, org, batchID, nil, actor, time.Now().UTC()); err != nil {
			slog.Default().Warn("purchase discrepancies: judge released receive failed", "expense_id", expenseID.String(), "batch_id", batchID.String(), "error", err.Error())
		}
	}
}
