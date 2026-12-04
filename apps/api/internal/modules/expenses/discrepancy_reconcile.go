package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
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
	// OpenUnbilledReceive opens or keeps the unbilled_receive record of a receive.
	OpenUnbilledReceive(ctx context.Context, facts UnbilledReceiveDiscrepancyFacts) error
	// CloseUnbilledReceive closes the unbilled_receive record of a receive. A nil
	// closing line means the receive was voided and no bill line closes it.
	CloseUnbilledReceive(ctx context.Context, batchID uuid.UUID, closingLineID *uuid.UUID, actor string) error
}

// BillLineDiscrepancyFacts is the state of one bill line and its receives. Quantities
// are decimal strings. ReceivedKnown is false while a receive of the line is pending
// or failed. ClosingBatchID names the receive that caused the check, when there is one.
type BillLineDiscrepancyFacts struct {
	ExpenseID      uuid.UUID
	LineID         uuid.UUID
	SiteID         *uuid.UUID
	ItemID         uuid.UUID
	Unit           string
	Billed         string
	Received       string
	ReceivedKnown  bool
	HasReceipts    bool
	BillPrice      string
	PriceBaseline  string
	ClosingBatchID *uuid.UUID
	Actor          string
	DetectedAt     time.Time
}

// UnbilledReceiveDiscrepancyFacts describes one receive with no bill.
type UnbilledReceiveDiscrepancyFacts struct {
	BatchID    uuid.UUID
	SiteID     *uuid.UUID
	ReceivedAt time.Time
	Quantity   string
	Unit       string
	Actor      string
}

// WithReceiveDiscrepancies sets the purchase discrepancy port. A nil port leaves
// every reconciliation out; bills and receives still work.
func (s *PostgresStore) WithReceiveDiscrepancies(port ReceiveDiscrepancies) *PostgresStore {
	s.receiveDiscrepancies = port
	return s
}

// billLineSnapshot is the read side of one bill line: the bill, the item, the
// received total and the price baseline.
type billLineSnapshot struct {
	itemID        uuid.UUID
	siteID        *uuid.UUID
	billed        string
	billPrice     string
	recordStatus  string
	allocCount    int
	allocOpen     int
	linkCount     int
	received      string
	priceBaseline sql.NullString
}

const billLineSnapshotSQL = `SELECT el.item_id::text, e.site_id::text, el.quantity::text, el.unit_price::text, e.record_status,
  (SELECT COUNT(*) FROM expenses.receive_allocations a
     WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL),
  (SELECT COUNT(*) FROM expenses.receive_allocations a
     WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL AND a.status <> 'recorded'),
  (SELECT COUNT(DISTINCT l.id) FROM expenses.receipt_links l
     WHERE l.org_id = el.org_id AND l.line_id = el.id AND l.unlinked_at IS NULL),
  ((SELECT COALESCE(SUM(a.received_quantity), 0) FROM expenses.receive_allocations a
      WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL AND a.status = 'recorded')
   + (SELECT COALESCE(SUM(rl.quantity), 0) FROM expenses.receipt_links l
      JOIN expenses.unbilled_receipt_lines rl ON rl.org_id = l.org_id AND rl.batch_id = l.batch_id AND rl.item_id = el.item_id
      WHERE l.org_id = el.org_id AND l.line_id = el.id AND l.unlinked_at IS NULL))::text,
  (SELECT p.unit_price::text FROM expenses.expense_lines p
     JOIN expenses.expenses pe ON pe.org_id = p.org_id AND pe.id = p.expense_id
     WHERE p.org_id = el.org_id AND p.item_id = el.item_id AND p.expense_id <> el.expense_id
       AND pe.record_status = 'posted' AND pe.type = 'out'
     ORDER BY pe.purchase_at DESC, pe.created_at DESC LIMIT 1)
FROM expenses.expense_lines el
JOIN expenses.expenses e ON e.org_id = el.org_id AND e.id = el.expense_id
WHERE el.org_id = $1 AND el.id = $2 AND el.expense_id = $3`

// loadBillLineSnapshot reads one bill line. It returns false when the line has no
// item, because only a line with an item has stock to compare.
func (s *PostgresStore) loadBillLineSnapshot(ctx context.Context, orgID, expenseID, lineID uuid.UUID) (billLineSnapshot, bool, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return billLineSnapshot{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	var (
		item, site, billed, price sql.NullString
		snap                      billLineSnapshot
	)
	err = tx.QueryRowContext(ctx, billLineSnapshotSQL, orgID, lineID, expenseID).Scan(
		&item, &site, &billed, &price, &snap.recordStatus,
		&snap.allocCount, &snap.allocOpen, &snap.linkCount, &snap.received, &snap.priceBaseline,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return billLineSnapshot{}, false, nil
	}
	if err != nil {
		return billLineSnapshot{}, false, fmt.Errorf("expenses: read bill line for discrepancies: %w", err)
	}
	if !item.Valid {
		return billLineSnapshot{}, false, nil
	}
	itemID, err := uuid.Parse(item.String)
	if err != nil {
		return billLineSnapshot{}, false, fmt.Errorf("expenses: bill line item id: %w", err)
	}
	snap.itemID = itemID
	if site.Valid {
		siteID, err := uuid.Parse(site.String)
		if err != nil {
			return billLineSnapshot{}, false, fmt.Errorf("expenses: bill site id: %w", err)
		}
		snap.siteID = &siteID
	}
	snap.billed = billed.String
	snap.billPrice = price.String
	return snap, true, nil
}

// ReconcileBillLinesAfterCommit re-judges the given bill lines (all lines when
// lineIDs is empty) after a change has committed. It is best effort: every failure
// is logged and the caller's result stands.
func (s *PostgresStore) ReconcileBillLinesAfterCommit(ctx context.Context, orgID, expenseID uuid.UUID, lineIDs []uuid.UUID, closingBatch *uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, orgID)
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
	rows, err := tx.QueryContext(ctx, `SELECT id FROM expenses.expense_lines WHERE org_id=$1 AND expense_id=$2 ORDER BY id`, orgID, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// reconcileBillLine builds the facts of one line and hands them to the port.
func (s *PostgresStore) reconcileBillLine(ctx context.Context, orgID, expenseID, lineID uuid.UUID, closingBatch *uuid.UUID, actor string) error {
	snap, ok, err := s.loadBillLineSnapshot(ctx, orgID, expenseID, lineID)
	if err != nil || !ok {
		return err
	}
	posted := snap.recordStatus == "posted"
	facts := BillLineDiscrepancyFacts{
		ExpenseID:      expenseID,
		LineID:         lineID,
		SiteID:         snap.siteID,
		ItemID:         snap.itemID,
		Unit:           discrepancyUnit,
		Billed:         snap.billed,
		Received:       snap.received,
		ReceivedKnown:  snap.allocOpen == 0,
		HasReceipts:    snap.allocCount > 0 || snap.linkCount > 0,
		ClosingBatchID: closingBatch,
		Actor:          actor,
		DetectedAt:     time.Now().UTC(),
	}
	if posted {
		facts.BillPrice = snap.billPrice
		if snap.priceBaseline.Valid {
			facts.PriceBaseline = snap.priceBaseline.String
		}
	}
	return s.receiveDiscrepancies.ReconcileBillLine(ctx, facts)
}

// discrepancyUnit labels a purchase discrepancy. The bill line has no unit of its own
// yet, so quantities are read in the item's stock unit (see the report on issue 622).
const discrepancyUnit = "unit"

// closeUnbilledAfterCommit closes the unbilled record of each linked receive, then
// re-judges the line. It is best effort.
func (s *PostgresStore) closeUnbilledAfterCommit(ctx context.Context, orgID, expenseID, lineID uuid.UUID, batchIDs []uuid.UUID, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	line := lineID
	for _, batchID := range batchIDs {
		if err := s.receiveDiscrepancies.CloseUnbilledReceive(ctx, batchID, &line, actor); err != nil {
			slog.Default().Warn("purchase discrepancies: close unbilled receive failed", "batch_id", batchID.String(), "error", err.Error())
		}
	}
	var closing *uuid.UUID
	if len(batchIDs) > 0 {
		last := batchIDs[len(batchIDs)-1]
		closing = &last
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, expenseID, []uuid.UUID{lineID}, closing, actor)
}

// SweepUnbilledReceives opens unbilled_receive records for receipts older than the
// grace period that no bill line covers and that no void holds. It implements the
// daily sweep of the discrepancies ageing runner. Opening is idempotent: a receipt
// that already has its record is left alone.
func (s *PostgresStore) SweepUnbilledReceives(ctx context.Context, orgID uuid.UUID, asOf time.Time) (int, error) {
	if s.receiveDiscrepancies == nil {
		return 0, nil
	}
	ctx = tenancy.WithOrg(ctx, orgID)
	type candidate struct {
		batchID    uuid.UUID
		siteID     uuid.UUID
		receivedAt time.Time
		quantity   string
	}
	cutoff := asOf.Add(-time.Duration(UnbilledReceiveGraceDays) * 24 * time.Hour)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.batch_id, r.site_id, r.received_at,
		COALESCE((SELECT SUM(rl.quantity) FROM expenses.unbilled_receipt_lines rl
		  WHERE rl.org_id = r.org_id AND rl.batch_id = r.batch_id), 0)::text
		FROM expenses.unbilled_receipts r
		WHERE r.org_id = $1 AND r.received_at <= $2
		  AND NOT EXISTS (SELECT 1 FROM expenses.voided_receipts v WHERE v.org_id = r.org_id AND v.batch_id = r.batch_id)
		  AND `+uncoveredReceiptLineSQL+`
		ORDER BY r.received_at, r.batch_id`, orgID, cutoff)
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("expenses: list unbilled receipts: %w", err)
	}
	var found []candidate
	for rows.Next() {
		var c candidate
		var site uuid.UUID
		if err := rows.Scan(&c.batchID, &site, &c.receivedAt, &c.quantity); err != nil {
			_ = rows.Close()
			_ = tx.Rollback()
			return 0, fmt.Errorf("expenses: scan unbilled receipt: %w", err)
		}
		c.siteID = site
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		_ = tx.Rollback()
		return 0, err
	}
	_ = rows.Close()
	if err := tx.Commit(); err != nil {
		return 0, err
	}

	opened := 0
	var lastErr error
	for _, c := range found {
		site := c.siteID
		err := s.receiveDiscrepancies.OpenUnbilledReceive(ctx, UnbilledReceiveDiscrepancyFacts{
			BatchID:    c.batchID,
			SiteID:     &site,
			ReceivedAt: c.receivedAt,
			Quantity:   c.quantity,
			Unit:       discrepancyUnit,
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
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT expense_id, line_id FROM expenses.receipt_links
		WHERE org_id=$1 AND batch_id=$2 AND unlinked_at IS NULL`, org, batchID)
	if err != nil {
		return nil, fmt.Errorf("expenses: list linked lines: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []activeLinkedLine
	for rows.Next() {
		var l activeLinkedLine
		if err := rows.Scan(&l.expenseID, &l.lineID); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// reconcileVoidedReceiveAfterCommit closes the unbilled record of a voided receive and
// re-judges the bill lines it had been linked to. Best effort.
func (s *PostgresStore) reconcileVoidedReceiveAfterCommit(ctx context.Context, org, batchID uuid.UUID, lines []activeLinkedLine, actor string) {
	if s.receiveDiscrepancies == nil {
		return
	}
	ctx = tenancy.WithOrg(ctx, org)
	if err := s.receiveDiscrepancies.CloseUnbilledReceive(ctx, batchID, nil, actor); err != nil {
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
	var expenseID, lineID uuid.UUID
	var batch sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT a.expense_id, a.line_id, a.inventory_batch_id::text
		FROM expenses.receive_allocations a WHERE a.org_id=$1 AND a.request_id=$2`, org, requestID).Scan(&expenseID, &lineID, &batch)
	_ = tx.Rollback()
	if errors.Is(err, sql.ErrNoRows) {
		return
	}
	if err != nil {
		slog.Default().Warn("purchase discrepancies: read allocation failed", "error", err.Error())
		return
	}
	var closing *uuid.UUID
	if batch.Valid {
		if id, err := uuid.Parse(batch.String); err == nil {
			closing = &id
		}
	}
	s.ReconcileBillLinesAfterCommit(ctx, org, expenseID, []uuid.UUID{lineID}, closing, actor)
}
