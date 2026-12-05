package inventory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/inbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// The bill-first receive consumer's SQL. It lives in a store_ file because the
// lint rule keeps driver calls inside the store (ADR-082 consumer, #620).

// ValidateReceive is the read-only ValidateReceive port (ADR-082). It answers
// for each check whether the item and location are active and the item's storage
// requirement fits the location. It writes nothing.
func (s *PostgresStore) ValidateReceive(ctx context.Context, checks []ReceiveCheck) ([]ReceiveVerdict, error) {
	verdicts := make([]ReceiveVerdict, len(checks))
	for i, check := range checks {
		verdict, err := receiveVerdict(ctx, s.db, orgID(ctx), check)
		if err != nil {
			return nil, err
		}
		verdicts[i] = verdict
	}
	return verdicts, nil
}

// receiveVerdict reads the item and location through q. The consumer calls it on
// its transaction so the answer and the write see the same rows.
func receiveVerdict(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, org uuid.UUID, check ReceiveCheck) (ReceiveVerdict, error) {
	var (
		itemActive  bool
		requirement string
		locActive   bool
		capability  sql.NullString
		siteID      uuid.UUID
	)
	err := q.QueryRowContext(ctx, `SELECT i.is_active AND c.is_active, i.storage_requirement,
		l.is_active, l.storage_capability, l.site_id
		FROM inventory.items i
		JOIN inventory.categories c ON c.id=i.category_id AND c.org_id=$3
		JOIN inventory.locations l ON l.id=$2 AND l.org_id=$3
		WHERE i.id=$1 AND i.org_id=$3`, check.ItemID, check.LocationID, org,
	).Scan(&itemActive, &requirement, &locActive, &capability, &siteID)
	if errors.Is(err, sql.ErrNoRows) {
		// One query reads both rows; when neither side of the join is there, the
		// item decides which code is reported.
		exists, itemErr := itemExists(ctx, q, org, check.ItemID)
		if itemErr != nil {
			return ReceiveVerdict{}, itemErr
		}
		if !exists {
			return ReceiveVerdict{Refusal: apierr.ItemNotFound}, nil
		}
		return ReceiveVerdict{Refusal: apierr.LocationNotFound}, nil
	}
	if err != nil {
		return ReceiveVerdict{}, err
	}
	if !itemActive {
		return ReceiveVerdict{Refusal: apierr.ItemNotFound}, nil
	}
	if !locActive {
		return ReceiveVerdict{Refusal: apierr.LocationNotFound}, nil
	}
	if !storageFits(capability.String, requirement) {
		return ReceiveVerdict{Refusal: apierr.StorageMismatch}, nil
	}
	site := siteID
	return ReceiveVerdict{SiteID: &site}, nil
}

func itemExists(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, org, itemID uuid.UUID) (bool, error) {
	var found bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.items WHERE id=$1 AND org_id=$2)`, itemID, org).Scan(&found); err != nil {
		return false, err
	}
	return found, nil
}

// ApplyPurchaseEvent consumes one finance purchase event. Every envelope runs in
// one transaction: the inbox claim, the receive batches, the links and the
// outcome events. A replayed envelope returns at the claim and writes nothing.
func (s *PostgresStore) ApplyPurchaseEvent(ctx context.Context, env messagebus.Envelope) error {
	org, actor, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	ctx = tenancy.WithOrg(ctx, org)
	switch env.Type {
	case SubjectPurchasePosted:
		return s.applyPurchasePosted(ctx, env, org, actor)
	case SubjectPurchaseVoided:
		return s.applyPurchaseVoided(ctx, env, org)
	default:
		return fmt.Errorf("%w: unexpected subject %s", ErrMalformedEvent, env.Type)
	}
}

func (s *PostgresStore) applyPurchasePosted(ctx context.Context, env messagebus.Envelope, org uuid.UUID, actor string) error {
	var payload PurchasePostedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	expenseID, err := uuid.Parse(payload.ExpenseID)
	if err != nil {
		return fmt.Errorf("%w: expense_id", ErrMalformedEvent)
	}
	type unit struct {
		lineID uuid.UUID
		index  int
		check  ReceiveCheck
		qty    quantity.Milli
	}
	var units []unit
	for _, line := range payload.Lines {
		lineID, err := uuid.Parse(line.LineID)
		if err != nil {
			return fmt.Errorf("%w: line_id", ErrMalformedEvent)
		}
		// The allocation index is the position in the list. The client value is
		// not trusted: finance assigns the same positions, so the request ids match.
		for index, alloc := range line.Allocations {
			itemID, err := uuid.Parse(alloc.ItemID)
			if err != nil {
				return fmt.Errorf("%w: item_id", ErrMalformedEvent)
			}
			locationID, err := uuid.Parse(alloc.LocationID)
			if err != nil {
				return fmt.Errorf("%w: location_id", ErrMalformedEvent)
			}
			qty, err := quantity.Parse(alloc.Quantity)
			if err != nil || qty <= 0 || !qty.InRange() {
				return fmt.Errorf("%w: quantity", ErrMalformedEvent)
			}
			units = append(units, unit{lineID: lineID, index: index, check: ReceiveCheck{ItemID: itemID, LocationID: locationID}, qty: qty})
		}
	}

	// The display name is resolved before the transaction opens, as the manual
	// movement path does: the identity port may use the same connection pool.
	operatorName, err := s.operatorName(ctx, actor, len(units) > 0)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockPurchase(ctx, tx, org, expenseID); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaInventory, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	locations := make([]uuid.UUID, 0, len(units))
	seen := make(map[uuid.UUID]struct{}, len(units))
	for _, u := range units {
		if _, ok := seen[u.check.LocationID]; ok {
			continue
		}
		seen[u.check.LocationID] = struct{}{}
		locations = append(locations, u.check.LocationID)
	}
	// Lock the destinations so a location deactivated by a concurrent request is
	// seen by the verdict below, as the manual movement path does.
	if err := lockReceiveLocations(ctx, tx, org, locations); err != nil {
		return err
	}
	for _, u := range units {
		voided, err := lineVoidedTx(ctx, tx, org, u.lineID)
		if err != nil {
			return err
		}
		if voided {
			// The bill was voided before this event reached inventory (finding 1).
			// Nothing is recorded for the line and no outcome is emitted; finance
			// already released the allocation.
			continue
		}
		requestID := refs.ReceiveRequestID(org, expenseID, u.lineID, u.index)
		outcome := ReceiveOutcomePayload{
			ExpenseID: expenseID.String(), LineID: u.lineID.String(), AllocationIndex: u.index, RequestID: requestID.String(),
		}
		verdict, err := receiveVerdict(ctx, tx, org, u.check)
		if err != nil {
			return err
		}
		if verdict.Refusal != "" {
			outcome.ErrorCode = string(verdict.Refusal)
			// A refusal is a pure function of the allocation, so a replay under a
			// new envelope id must not emit the same refusal twice.
			already, err := refusalEmitted(ctx, tx, outcome)
			if err != nil {
				return err
			}
			if already {
				continue
			}
			if err := emitOutcome(ctx, tx, SubjectReceiveRefused, org, actor, expenseID, outcome); err != nil {
				return err
			}
			continue
		}
		batchID, recorded, err := insertReceiveBatchTx(ctx, tx, org, actor, operatorName, requestID, expenseID, u.lineID, u.index, u.check, u.qty)
		if err != nil {
			return err
		}
		if !recorded {
			// An earlier envelope already recorded this allocation. The unique
			// request id keeps the stock from being recorded twice.
			continue
		}
		id := batchID.String()
		outcome.BatchID = &id
		if err := emitOutcome(ctx, tx, SubjectReceiveRecorded, org, actor, expenseID, outcome); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *PostgresStore) applyPurchaseVoided(ctx context.Context, env messagebus.Envelope, org uuid.UUID) error {
	var payload PurchaseVoidedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	expenseID, err := uuid.Parse(payload.ExpenseID)
	if err != nil {
		return fmt.Errorf("%w: expense_id", ErrMalformedEvent)
	}
	lineIDs := make([]uuid.UUID, 0, len(payload.LineIDs))
	for _, raw := range payload.LineIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return fmt.Errorf("%w: line_ids", ErrMalformedEvent)
		}
		lineIDs = append(lineIDs, id)
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockPurchase(ctx, tx, org, expenseID); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaInventory, env)
	if err != nil {
		return err
	}
	if claimed && len(lineIDs) > 0 {
		// The tombstone makes a posted event that arrives later record nothing for
		// these lines (finding 1). It is written whether or not a link exists yet.
		for _, lineID := range lineIDs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.voided_purchase_lines(org_id,line_id,expense_id)
				VALUES($1,$2,$3) ON CONFLICT(org_id,line_id) DO NOTHING`, org, lineID, expenseID); err != nil {
				return fmt.Errorf("inventory: void tombstone: %w", err)
			}
		}
		// Only the link is released. The receive batch and its stock stay as they
		// were: a voided bill never reverses physical stock.
		if _, err := tx.ExecContext(ctx, `UPDATE inventory.links
			SET unlinked_at=now(), unlinked_reason='bill_voided'
			WHERE org_id=$1 AND remote_module='finance' AND remote_type='expense_line'
			  AND remote_id = ANY($2) AND unlinked_at IS NULL`, org, lineIDs); err != nil {
			return fmt.Errorf("inventory: unlink purchase: %w", err)
		}
	}
	return tx.Commit()
}

// insertReceiveBatchTx records one receive batch with its inbound movement and
// its link to the bill line. It writes through the same ledger writer as the
// manual receive path (appendLedgerTx) and reports false when the request id
// already has a batch; the caller then writes nothing for the allocation.
func insertReceiveBatchTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, actor, operatorName string, requestID, expenseID, lineID uuid.UUID, index int, check ReceiveCheck, qty quantity.Milli) (uuid.UUID, bool, error) {
	digest, err := json.Marshal(struct {
		Action, Expense, Line, Item, Location, Quantity string
		Index                                           int
	}{models.InventoryActionReceive, expenseID.String(), lineID.String(), check.ItemID.String(), check.LocationID.String(), qty.String(), index})
	if err != nil {
		return uuid.Nil, false, err
	}
	sum := sha256.Sum256(digest)
	requestHash := hex.EncodeToString(sum[:])

	batchID := uuid.New()
	createdAt := nowUTC()
	var inserted uuid.UUID
	err = tx.QueryRowContext(ctx, `INSERT INTO inventory.inventory_movement_batches(id,request_id,request_hash,action,operator_id,created_at,org_id)
		VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(org_id,request_id) DO NOTHING RETURNING id`,
		batchID, requestID, requestHash, models.InventoryActionReceive, actor, createdAt, org).Scan(&inserted)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	if _, err := appendLedgerTx(ctx, tx, org, batchID, createdAt, actor, operatorName, []movementRow{{
		itemID: check.ItemID, locationID: check.LocationID, typeName: models.MovementInbound, quantity: qty,
	}}); err != nil {
		return uuid.Nil, false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.links(org_id,local_type,local_id,remote_module,remote_type,remote_id,remote_version,relation)
		VALUES($1,'receive_batch',$2,'finance','expense_line',$3,1,'matches')`,
		org, batchID, lineID); err != nil {
		return uuid.Nil, false, err
	}
	return batchID, true, nil
}

// operatorName resolves the display name of the acting subject for the ledger,
// the same way the manual receive path does. It asks the identity port only when
// there is something to record.
func (s *PostgresStore) operatorName(ctx context.Context, subject string, needed bool) (string, error) {
	if !needed || s.identity == nil {
		return subject, nil
	}
	name, err := s.identity.DisplayName(ctx, subject)
	if err != nil {
		return "", err
	}
	if name == "" {
		return subject, nil
	}
	return name, nil
}

// lockReceiveLocations takes the row locks of the destinations that exist. Unlike
// lockLocations it does not fail on a missing id: the verdict refuses a missing
// location with location_not_found, and that refusal is an outcome, not an error.
func lockReceiveLocations(ctx context.Context, tx *sql.Tx, org uuid.UUID, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM inventory.locations WHERE id = ANY($1) AND org_id=$2 ORDER BY id FOR UPDATE`, ids, org)
	if err != nil {
		return fmt.Errorf("inventory: lock receive locations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

// lockPurchase takes the per-bill advisory lock for the rest of the transaction.
// The posted and the void consumer both take it before they read tombstones or
// links, so the two cannot interleave for one bill (finding 1).
func lockPurchase(ctx context.Context, tx *sql.Tx, org, expenseID uuid.UUID) error {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, purchaseLockKey(org, expenseID)); err != nil {
		return fmt.Errorf("inventory: lock purchase: %w", err)
	}
	return nil
}

// lineVoidedTx reports whether the bill line has been voided in inventory.
func lineVoidedTx(ctx context.Context, tx *sql.Tx, org, lineID uuid.UUID) (bool, error) {
	var voided bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.voided_purchase_lines WHERE org_id=$1 AND line_id=$2)`, org, lineID).Scan(&voided); err != nil {
		return false, err
	}
	return voided, nil
}

// refusalEmitted reports whether an outbox row already carries this refusal for
// the same allocation request and error code.
func refusalEmitted(ctx context.Context, tx *sql.Tx, outcome ReceiveOutcomePayload) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM public.outbox_events
		WHERE subject = $1 AND envelope->'payload'->>'request_id' = $2 AND envelope->'payload'->>'error_code' = $3)`,
		SubjectReceiveRefused, outcome.RequestID, outcome.ErrorCode).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check emitted refusal: %w", err)
	}
	return exists, nil
}

// emitOutcome writes an inventory outcome event in the consumer's transaction.
func emitOutcome(ctx context.Context, tx *sql.Tx, subject string, org uuid.UUID, actor string, expenseID uuid.UUID, payload ReceiveOutcomePayload) error {
	env, err := outbox.NewCrossModuleEnvelope(subject, expenseID, org, actor, payload)
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, subject, env)
}

// ReceiveRecordedPayload is the body of inventory.receive.recorded for a receive
// first (invoice later). It carries no expense id: finance tells it apart from the
// bill-first outcome by that absence. Quantities are exact decimal strings.
type ReceiveRecordedPayload struct {
	BatchID         string                `json:"batch_id"`
	SiteID          string                `json:"site_id"`
	SupplierPartyID *string               `json:"supplier_party_id,omitempty"`
	ReceivedAt      time.Time             `json:"received_at"`
	Lines           []ReceiveRecordedLine `json:"lines"`
}

// ReceiveRecordedLine is one stock row of a receive first, in request order.
type ReceiveRecordedLine struct {
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Quantity   string `json:"quantity"`
}

// emitReceiveRecordedTx writes the receive-first event in the transaction that
// records the batch. Every stock row of an invoice-later receive must sit on one
// site: finance lists the receipt per site, so a split receive is refused.
func emitReceiveRecordedTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, actor string, batchID uuid.UUID, receivedAt time.Time, supplierID *uuid.UUID, rows []movementRow) error {
	siteID, err := receiptSiteTx(ctx, tx, org, rows)
	if err != nil {
		return err
	}
	payload := ReceiveRecordedPayload{BatchID: batchID.String(), SiteID: siteID.String(), ReceivedAt: receivedAt.UTC()}
	if supplierID != nil {
		id := supplierID.String()
		payload.SupplierPartyID = &id
	}
	payload.Lines = make([]ReceiveRecordedLine, 0, len(rows))
	for _, row := range rows {
		payload.Lines = append(payload.Lines, ReceiveRecordedLine{
			ItemID: row.itemID.String(), LocationID: row.locationID.String(), Quantity: row.quantity.String(),
		})
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectReceiveRecorded, batchID, org, actor, payload)
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, SubjectReceiveRecorded, env)
}

// receiptSiteTx returns the one site all rows of a receive sit on. Zero or
// several sites are refused as invalid input.
func receiptSiteTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, rows []movementRow) (uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	seen := make(map[uuid.UUID]struct{}, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.locationID]; ok {
			continue
		}
		seen[row.locationID] = struct{}{}
		ids = append(ids, row.locationID)
	}
	siteRows, err := tx.QueryContext(ctx, `SELECT DISTINCT site_id FROM inventory.locations WHERE org_id=$1 AND id = ANY($2)`, org, ids)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = siteRows.Close() }()
	var sites []uuid.UUID
	for siteRows.Next() {
		var site uuid.UUID
		if err := siteRows.Scan(&site); err != nil {
			return uuid.Nil, err
		}
		sites = append(sites, site)
	}
	if err := siteRows.Err(); err != nil {
		return uuid.Nil, err
	}
	if len(sites) != 1 {
		return uuid.Nil, fmt.Errorf("%w: a receive with an invoice to come must use one site", ErrInvalid)
	}
	return sites[0], nil
}
