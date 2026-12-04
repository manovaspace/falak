package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/inbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// The receive-first SQL (ADR-082, #621): the projection of inventory's
// receive-first event, the void tombstone, the unbilled list and the links between
// bill lines and receipts. Every statement runs in a transaction bound to the
// organization, and the tables are owned by finance alone.

// ErrReceiptNotFound answers a link to a receipt that is not unbilled-or-linkable:
// it does not exist in this organization.
var ErrReceiptNotFound = errors.New("expenses: receipt not found")

// ErrReceiptVoided answers a link to a receipt whose receive was voided.
var ErrReceiptVoided = errors.New("expenses: receipt was voided")

// ErrReceiptAlreadyLinked answers a second active link of one receipt to one line.
var ErrReceiptAlreadyLinked = errors.New("expenses: receipt is already linked to this line")

// ErrReceiptItemMismatch answers a link whose receipt holds no stock of the line's item.
var ErrReceiptItemMismatch = errors.New("expenses: receipt holds no stock of the line item")

// ErrReceiptLineNotFound answers a link or unlink that names a bill line the bill
// does not have.
var ErrReceiptLineNotFound = errors.New("expenses: bill line not found")

// ErrReceiptLinkNotFound answers an unlink of a receipt that has no active link to the line.
var ErrReceiptLinkNotFound = errors.New("expenses: receipt link not found")

// SubjectReceiveVoided is the receive void finance consumes (ADR-082). No producer
// emits it in this release; the consumer keeps a void that arrives before its
// record as a tombstone, so the late record writes nothing.
const SubjectReceiveVoided = "inventory.receive.voided"

// uncoveredReceiptLineSQL is true when a stock line of the receipt (alias r) has no
// active link from a bill line with the same item. A receipt is unbilled while it
// has such a line and no void. The bill line is joined so a link is judged by its
// item, never by the receipt alone (finding 5).
const uncoveredReceiptLineSQL = `EXISTS (SELECT 1 FROM expenses.unbilled_receipt_lines rl
		WHERE rl.org_id=r.org_id AND rl.batch_id=r.batch_id
		  AND NOT EXISTS (SELECT 1 FROM expenses.receipt_links l
		    JOIN expenses.expense_lines el ON el.org_id=l.org_id AND el.id=l.line_id
		    WHERE l.org_id=r.org_id AND l.batch_id=r.batch_id AND l.unlinked_at IS NULL
		      AND el.item_id=rl.item_id))`

// receiptBatchLockKey names the advisory lock of one receipt in one organization.
// Link, receive void and receive projection take it, so a link cannot commit on a
// receipt whose void committed meanwhile (finding 4). A bill void does not take it:
// it locks only the bill row, and a link takes the bill row before this lock, so
// the two never wait on each other in a cycle.
func receiptBatchLockKey(org, batchID uuid.UUID) string {
	return "expenses.receipt:" + org.String() + ":" + batchID.String()
}

// lockReceiptBatchesTx takes the advisory locks of the given receipts for the rest
// of tx. Locks are taken in byte order of the batch id, each id once, so two
// transactions that name the same receipts cannot wait on each other.
func lockReceiptBatchesTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, batchIDs []uuid.UUID) error {
	ids := slices.Clone(batchIDs)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	ids = slices.Compact(ids)
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, receiptBatchLockKey(org, id)); err != nil {
			return fmt.Errorf("expenses: lock receipt: %w", err)
		}
	}
	return nil
}

// releaseBillReceiptLinksTx releases the active receipt links of a voided bill with
// the reason bill_voided. The receipts go back to the unbilled list (finding 1). The
// caller holds the bill row lock, which serializes it with a concurrent link.
func releaseBillReceiptLinksTx(ctx context.Context, tx *sql.Tx, org, expenseID uuid.UUID) error {
	if _, err := tx.ExecContext(ctx, `UPDATE expenses.receipt_links SET unlinked_at=now(), unlinked_reason='bill_voided'
		WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL`, org, expenseID); err != nil {
		return fmt.Errorf("expenses: release receipt links of voided bill: %w", err)
	}
	return nil
}

// receiveLinkedTx reports whether the bill's lines are referenced by receive state:
// a receive allocation row (linked or not) or an active receipt link. Replacing the
// lines is refused for either (finding 2: an unlinked receipt link keeps its history
// and does not block).
func receiveLinkedTx(ctx context.Context, tx *sql.Tx, org, expenseID uuid.UUID) (bool, error) {
	allocations, err := hasReceiveAllocationsTx(ctx, tx, org, expenseID)
	if err != nil || allocations {
		return allocations, err
	}
	var active bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.receipt_links
		WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL)`, org, expenseID).Scan(&active); err != nil {
		return false, err
	}
	return active, nil
}

// receiveRecordedPayload is the receive-first body of inventory.receive.recorded.
// It is the consumer side of inventory's ReceiveRecordedPayload; a bill-first
// outcome carries expense_id and never matches this shape.
type receiveRecordedPayload struct {
	BatchID         string                       `json:"batch_id"`
	SiteID          string                       `json:"site_id"`
	SupplierPartyID *string                      `json:"supplier_party_id,omitempty"`
	ReceivedAt      time.Time                    `json:"received_at"`
	Lines           []receiveRecordedLinePayload `json:"lines"`
}

type receiveRecordedLinePayload struct {
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Quantity   string `json:"quantity"`
}

type receiveVoidedPayload struct {
	BatchID string `json:"batch_id"`
}

// UnbilledReceipt is one receive first as finance holds it. Voided is set when the
// receive was voided. Linked is set when every stock line of the receipt has an
// active link from a bill line with the same item; such a receipt is off the
// unbilled list.
type UnbilledReceipt struct {
	BatchID      uuid.UUID
	SiteID       uuid.UUID
	SupplierName string
	ReceivedAt   time.Time
	Voided       bool
	Linked       bool
	Lines        []UnbilledReceiptLine
	supplierID   *uuid.UUID
}

// UnbilledReceiptLine is one stock row of a receipt. Quantities are exact.
type UnbilledReceiptLine struct {
	ItemID     uuid.UUID
	LocationID uuid.UUID
	Quantity   quantity.Milli
}

// UnbilledReceiptFilter narrows the unbilled list. RestrictSites limits it to
// SiteIDs (an empty list matches nothing); SiteID narrows it further.
type UnbilledReceiptFilter struct {
	RestrictSites bool
	SiteIDs       []uuid.UUID
	SiteID        *uuid.UUID
	Limit         int
}

// ReceiptLink is one active link of a bill line to a receipt.
type ReceiptLink struct {
	ID        uuid.UUID
	BatchID   uuid.UUID
	CreatedBy string
	CreatedAt time.Time
}

// isReceiveFirstOutcome reports whether an inventory.receive.recorded payload is
// the receive-first shape. Only that shape has no expense id.
func isReceiveFirstOutcome(payload json.RawMessage) bool {
	var probe struct {
		ExpenseID string `json:"expense_id"`
	}
	if err := json.Unmarshal(payload, &probe); err != nil {
		return false
	}
	return probe.ExpenseID == ""
}

// applyReceiveFirstRecorded projects one receive first into the unbilled list. The
// inbox claim and the projection share one transaction. A void tombstone for the
// batch wins: the record then writes nothing. The receipt and its lines are keyed
// by the batch, so a re-delivered event under a new envelope id changes nothing.
func (s *PostgresStore) applyReceiveFirstRecorded(ctx context.Context, env messagebus.Envelope, org uuid.UUID) error {
	var payload receiveRecordedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrReceiveMalformedEvent, err)
	}
	batchID, err := uuid.Parse(payload.BatchID)
	if err != nil {
		return fmt.Errorf("%w: batch_id", ErrReceiveMalformedEvent)
	}
	siteID, err := uuid.Parse(payload.SiteID)
	if err != nil {
		return fmt.Errorf("%w: site_id", ErrReceiveMalformedEvent)
	}
	var supplierID *uuid.UUID
	if payload.SupplierPartyID != nil {
		id, err := uuid.Parse(*payload.SupplierPartyID)
		if err != nil {
			return fmt.Errorf("%w: supplier_party_id", ErrReceiveMalformedEvent)
		}
		supplierID = &id
	}
	lines := make([]UnbilledReceiptLine, 0, len(payload.Lines))
	for _, raw := range payload.Lines {
		itemID, err := uuid.Parse(raw.ItemID)
		if err != nil {
			return fmt.Errorf("%w: item_id", ErrReceiveMalformedEvent)
		}
		locationID, err := uuid.Parse(raw.LocationID)
		if err != nil {
			return fmt.Errorf("%w: location_id", ErrReceiveMalformedEvent)
		}
		qty, err := quantity.Parse(raw.Quantity)
		if err != nil || qty <= 0 || !qty.InRange() {
			return fmt.Errorf("%w: quantity", ErrReceiveMalformedEvent)
		}
		lines = append(lines, UnbilledReceiptLine{ItemID: itemID, LocationID: locationID, Quantity: qty})
	}
	if len(lines) == 0 {
		return fmt.Errorf("%w: lines", ErrReceiveMalformedEvent)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockReceiptBatchesTx(ctx, tx, org, []uuid.UUID{batchID}); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaExpenses, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	var voided bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.voided_receipts WHERE org_id=$1 AND batch_id=$2)`, org, batchID).Scan(&voided); err != nil {
		return err
	}
	if voided {
		return tx.Commit()
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO expenses.unbilled_receipts (org_id, batch_id, site_id, supplier_party_id, received_at)
		VALUES ($1,$2,$3,$4,$5) ON CONFLICT (org_id, batch_id) DO NOTHING`,
		org, batchID, siteID, receiptUUIDArg(supplierID), payload.ReceivedAt.UTC())
	if err != nil {
		return fmt.Errorf("expenses: project receipt: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		// The receipt already exists: a replay under a new envelope id.
		return tx.Commit()
	}
	for index, line := range lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.unbilled_receipt_lines (org_id, batch_id, line_index, item_id, location_id, quantity)
			VALUES ($1,$2,$3,$4,$5,$6)`, org, batchID, index, line.ItemID, line.LocationID, line.Quantity); err != nil {
			return fmt.Errorf("expenses: project receipt line: %w", err)
		}
	}
	return tx.Commit()
}

// ApplyReceiveVoided consumes a receive void: a tombstone records it, and any active
// link to the receipt is released with the reason receive_voided. Stock is never
// touched here.
func (s *PostgresStore) ApplyReceiveVoided(ctx context.Context, env messagebus.Envelope) error {
	org, _, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrReceiveMalformedEvent, err)
	}
	var payload receiveVoidedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrReceiveMalformedEvent, err)
	}
	batchID, err := uuid.Parse(payload.BatchID)
	if err != nil {
		return fmt.Errorf("%w: batch_id", ErrReceiveMalformedEvent)
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockReceiptBatchesTx(ctx, tx, org, []uuid.UUID{batchID}); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaExpenses, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.voided_receipts (org_id, batch_id) VALUES ($1,$2)
		ON CONFLICT (org_id, batch_id) DO NOTHING`, org, batchID); err != nil {
		return fmt.Errorf("expenses: void tombstone: %w", err)
	}
	linked, err := activeLinkedLinesTx(ctx, tx, org, batchID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE expenses.receipt_links SET unlinked_at=now(), unlinked_reason='receive_voided'
		WHERE org_id=$1 AND batch_id=$2 AND unlinked_at IS NULL`, org, batchID); err != nil {
		return fmt.Errorf("expenses: release receipt links: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.reconcileVoidedReceiveAfterCommit(ctx, org, batchID, linked, "system")
	return nil
}

// UnbilledReceipts lists the receipts that no active link and no void holds, newest
// first, with their supplier names and lines.
func (s *PostgresStore) UnbilledReceipts(ctx context.Context, filter UnbilledReceiptFilter) ([]UnbilledReceipt, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	siteIDs := filter.SiteIDs
	if siteIDs == nil {
		siteIDs = []uuid.UUID{}
	}
	var siteArg any
	if filter.SiteID != nil {
		siteArg = *filter.SiteID
	}
	out, supplierIDs, err := s.unbilledReceiptsTx(ctx, siteArg, filter, siteIDs, limit)
	if err != nil {
		return nil, err
	}
	if s.partyReader != nil && len(supplierIDs) > 0 {
		names, err := s.partyReader.PartyNames(ctx, supplierIDs)
		if err != nil {
			return nil, err
		}
		for i := range out {
			if out[i].supplierID != nil {
				out[i].SupplierName = names[*out[i].supplierID]
			}
		}
	}
	return out, nil
}

// unbilledReceiptsTx reads the unbilled list inside one read transaction. It
// returns the supplier ids to name after the transaction closes.
func (s *PostgresStore) unbilledReceiptsTx(ctx context.Context, siteArg any, filter UnbilledReceiptFilter, siteIDs []uuid.UUID, limit int) ([]UnbilledReceipt, []uuid.UUID, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	org := tenancy.MustOrg(ctx)
	rows, err := tx.QueryContext(ctx, `SELECT r.batch_id, r.site_id, r.supplier_party_id, r.received_at
		FROM expenses.unbilled_receipts r
		WHERE r.org_id=$1
		  AND ($2::uuid IS NULL OR r.site_id=$2)
		  AND (NOT $3::bool OR r.site_id = ANY($4::uuid[]))
		  AND NOT EXISTS (SELECT 1 FROM expenses.voided_receipts v WHERE v.org_id=r.org_id AND v.batch_id=r.batch_id)
		  AND `+uncoveredReceiptLineSQL+`
		ORDER BY r.received_at DESC, r.batch_id DESC
		LIMIT $5`, org, siteArg, filter.RestrictSites, siteIDs, limit)
	if err != nil {
		return nil, nil, err
	}
	var out []UnbilledReceipt
	var supplierIDs []uuid.UUID
	for rows.Next() {
		var receipt UnbilledReceipt
		var supplier uuid.NullUUID
		if err := rows.Scan(&receipt.BatchID, &receipt.SiteID, &supplier, &receipt.ReceivedAt); err != nil {
			_ = rows.Close()
			return nil, nil, err
		}
		if supplier.Valid {
			id := supplier.UUID
			receipt.supplierID = &id
			supplierIDs = append(supplierIDs, id)
		}
		out = append(out, receipt)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, nil, err
	}
	_ = rows.Close()
	if len(out) == 0 {
		return out, nil, nil
	}
	ids := make([]uuid.UUID, 0, len(out))
	for _, receipt := range out {
		ids = append(ids, receipt.BatchID)
	}
	lines, err := receiptLinesTx(ctx, tx, org, ids)
	if err != nil {
		return nil, nil, err
	}
	for i := range out {
		out[i].Lines = lines[out[i].BatchID]
	}
	return out, supplierIDs, nil
}

// ReceiptsByBatch loads the receipts named by batchIDs with their state, keyed by
// batch id. A batch that does not exist is absent from the answer.
func (s *PostgresStore) ReceiptsByBatch(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]UnbilledReceipt, error) {
	out := make(map[uuid.UUID]UnbilledReceipt, len(batchIDs))
	if len(batchIDs) == 0 {
		return out, nil
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	org := tenancy.MustOrg(ctx)
	rows, err := tx.QueryContext(ctx, `SELECT r.batch_id, r.site_id, r.received_at,
		EXISTS(SELECT 1 FROM expenses.voided_receipts v WHERE v.org_id=r.org_id AND v.batch_id=r.batch_id),
		NOT `+uncoveredReceiptLineSQL+`
		FROM expenses.unbilled_receipts r WHERE r.org_id=$1 AND r.batch_id = ANY($2)`, org, batchIDs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var receipt UnbilledReceipt
		if err := rows.Scan(&receipt.BatchID, &receipt.SiteID, &receipt.ReceivedAt, &receipt.Voided, &receipt.Linked); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out[receipt.BatchID] = receipt
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	ids := make([]uuid.UUID, 0, len(out))
	for id := range out {
		ids = append(ids, id)
	}
	lines, err := receiptLinesTx(ctx, tx, org, ids)
	if err != nil {
		return nil, err
	}
	for id, receipt := range out {
		receipt.Lines = lines[id]
		out[id] = receipt
	}
	return out, nil
}

// receiptLinesTx loads the lines of the given receipts, in recorded order.
func receiptLinesTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, batchIDs []uuid.UUID) (map[uuid.UUID][]UnbilledReceiptLine, error) {
	out := make(map[uuid.UUID][]UnbilledReceiptLine, len(batchIDs))
	if len(batchIDs) == 0 {
		return out, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT batch_id, item_id, location_id, quantity::text
		FROM expenses.unbilled_receipt_lines WHERE org_id=$1 AND batch_id = ANY($2)
		ORDER BY batch_id, line_index`, org, batchIDs)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var batchID uuid.UUID
		var line UnbilledReceiptLine
		var qty string
		if err := rows.Scan(&batchID, &line.ItemID, &line.LocationID, &qty); err != nil {
			return nil, err
		}
		parsed, err := quantity.Parse(qty)
		if err != nil {
			return nil, err
		}
		line.Quantity = parsed
		out[batchID] = append(out[batchID], line)
	}
	return out, rows.Err()
}

// LinkReceipts links one bill line to the given receipts in one transaction. It
// locks the bill and the receipts, then refuses a voided receipt, a receipt with no
// stock of the line's item, and a second active link of the same receipt to the
// line. Links are only written here; inventory is not called.
func (s *PostgresStore) LinkReceipts(ctx context.Context, expenseID, lineID, itemID uuid.UUID, batchIDs []uuid.UUID, actor string) ([]ReceiptLink, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var recordStatus string
	if err := tx.QueryRowContext(ctx, `SELECT record_status FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`, org, expenseID).Scan(&recordStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExpenseNotFound
		}
		return nil, err
	}
	if recordStatus != "posted" {
		return nil, ErrExpenseVoided
	}
	var lineExists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.expense_lines WHERE org_id=$1 AND id=$2 AND expense_id=$3)`,
		org, lineID, expenseID).Scan(&lineExists); err != nil {
		return nil, err
	}
	if !lineExists {
		return nil, ErrReceiptLineNotFound
	}
	if err := lockReceiptBatchesTx(ctx, tx, org, batchIDs); err != nil {
		return nil, err
	}
	out := make([]ReceiptLink, 0, len(batchIDs))
	for _, batchID := range batchIDs {
		var exists, voided, hasItem, linked bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.unbilled_receipts WHERE org_id=$1 AND batch_id=$2),
			EXISTS(SELECT 1 FROM expenses.voided_receipts WHERE org_id=$1 AND batch_id=$2),
			EXISTS(SELECT 1 FROM expenses.unbilled_receipt_lines WHERE org_id=$1 AND batch_id=$2 AND item_id=$3),
			EXISTS(SELECT 1 FROM expenses.receipt_links WHERE org_id=$1 AND batch_id=$2 AND line_id=$4 AND unlinked_at IS NULL)`,
			org, batchID, itemID, lineID).Scan(&exists, &voided, &hasItem, &linked); err != nil {
			return nil, err
		}
		switch {
		case !exists:
			return nil, ErrReceiptNotFound
		case voided:
			return nil, ErrReceiptVoided
		case linked:
			return nil, ErrReceiptAlreadyLinked
		case !hasItem:
			return nil, ErrReceiptItemMismatch
		}
		link := ReceiptLink{ID: uuid.New(), BatchID: batchID, CreatedBy: actor, CreatedAt: time.Now().UTC()}
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.receipt_links (id, org_id, expense_id, line_id, batch_id, created_by, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, link.ID, org, expenseID, lineID, batchID, actor, link.CreatedAt); err != nil {
			return nil, fmt.Errorf("expenses: insert receipt link: %w", err)
		}
		out = append(out, link)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.closeUnbilledAfterCommit(ctx, org, expenseID, lineID, batchIDs, actor)
	return out, nil
}

// UnlinkReceipt releases the active link of one bill line to one receipt. The link
// row stays; only unlinked_at and the reason are set.
func (s *PostgresStore) UnlinkReceipt(ctx context.Context, expenseID, lineID, batchID uuid.UUID, actor string) error {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var recordStatus string
	if err := tx.QueryRowContext(ctx, `SELECT record_status FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`, org, expenseID).Scan(&recordStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExpenseNotFound
		}
		return err
	}
	if recordStatus != "posted" {
		return ErrExpenseVoided
	}
	res, err := tx.ExecContext(ctx, `UPDATE expenses.receipt_links SET unlinked_at=now(), unlinked_reason='unlinked_by_user'
		WHERE org_id=$1 AND expense_id=$2 AND line_id=$3 AND batch_id=$4 AND unlinked_at IS NULL`, org, expenseID, lineID, batchID)
	if err != nil {
		return fmt.Errorf("expenses: unlink receipt: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrReceiptLinkNotFound
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.ReconcileBillLinesAfterCommit(ctx, org, expenseID, []uuid.UUID{lineID}, nil, actor)
	return nil
}

// ActiveReceiptLinks lists the active links of one bill line, oldest first.
func (s *PostgresStore) ActiveReceiptLinks(ctx context.Context, expenseID, lineID uuid.UUID) ([]ReceiptLink, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `SELECT id, batch_id, created_by, created_at FROM expenses.receipt_links
		WHERE org_id=$1 AND expense_id=$2 AND line_id=$3 AND unlinked_at IS NULL
		ORDER BY created_at, id`, tenancy.MustOrg(ctx), expenseID, lineID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]ReceiptLink, 0)
	for rows.Next() {
		var link ReceiptLink
		if err := rows.Scan(&link.ID, &link.BatchID, &link.CreatedBy, &link.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	return out, rows.Err()
}

func receiptUUIDArg(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}
