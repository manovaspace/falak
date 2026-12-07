package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
)

const movementSource = ` FROM inventory.stock_movements sm JOIN inventory.items i ON i.id=sm.item_id AND i.org_id=$1
		WHERE sm.org_id=$1 AND sm.movement_type <> 'TRANSFER_IN'
		AND ($2::text = '' OR i.sku ILIKE $2 OR i.name_fa ILIKE $2 OR i.name_en ILIKE $2 OR sm.operator_name ILIKE $2 OR sm.operator_id ILIKE $2 OR sm.operator_id = ANY($12::text[]))
		AND ($3::uuid[] IS NULL OR sm.item_id = ANY($3::uuid[]))
		AND ($4::text[] IS NULL OR sm.movement_type = ANY($4::text[]))
		AND ($5::timestamptz IS NULL OR sm.created_at >= $5) AND ($6::timestamptz IS NULL OR sm.created_at < $6)
		AND ($7::text = '' OR sm.operator_id=$7)
		AND ($8::uuid IS NULL OR i.category_id IN (
		       SELECT c.id FROM inventory.categories c JOIN inventory.categories root ON root.id=$8
		       WHERE c.org_id=$1 AND root.org_id=$1 AND c.path <@ root.path))
		AND ($9::uuid IS NULL OR sm.location_id=$9 OR (sm.movement_type='TRANSFER_OUT' AND EXISTS (
		       SELECT 1 FROM inventory.stock_movements incoming
		       WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN' AND incoming.location_id=$9 AND incoming.item_id=sm.item_id
		       AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		         OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id)))))
		AND ($10::text = '' OR sm.reason_code=$10)
		AND ($11::uuid IS NULL OR COALESCE(sm.batch_id, sm.id)=$11)
		AND (NOT $13::boolean OR (
		  ($14::uuid[] IS NOT NULL AND (
		    sm.location_id = ANY($14::uuid[]) OR (sm.movement_type='TRANSFER_OUT' AND EXISTS (
		      SELECT 1 FROM inventory.stock_movements incoming
		      WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN' AND incoming.location_id = ANY($14::uuid[]) AND incoming.item_id=sm.item_id
		      AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		        OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))))
		  ))
		  OR
		  (sm.operator_id = $15::text AND (
		    $16::boolean OR ($17::uuid[] IS NOT NULL AND (
		      sm.location_id = ANY($17::uuid[]) OR (sm.movement_type='TRANSFER_OUT' AND EXISTS (
		        SELECT 1 FROM inventory.stock_movements incoming
		        WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN' AND incoming.location_id = ANY($17::uuid[]) AND incoming.item_id=sm.item_id
		        AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		          OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))))
		    ))
		  ))
		))`

// The scalar destination lookup keeps a transfer as one logical operation and
// resolves its paired incoming row independently of filters and page bounds.
const movementSelection = `
		SELECT sm.id, sm.item_id, sm.location_id, sm.movement_type, sm.quantity::float8,
		       sm.reference_id, sm.batch_id, sm.operator_id, COALESCE(CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, ''), sm.notes, sm.reason_code, sm.created_at,
		       CASE WHEN sm.movement_type='TRANSFER_OUT' THEN (
		         SELECT incoming.location_id FROM inventory.stock_movements incoming
		         WHERE incoming.org_id=sm.org_id AND incoming.movement_type='TRANSFER_IN' AND incoming.item_id=sm.item_id
		         AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		           OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))
		         ORDER BY incoming.created_at,incoming.id LIMIT 1
		       ) END AS to_location_id`

const (
	movementOrder       = ` ORDER BY sm.created_at DESC, sm.id DESC`
	movementOrderOldest = ` ORDER BY sm.created_at ASC, sm.id ASC`
)

// movementFilterArgs binds the twelve positional parameters of movementSource.
// Empty lists bind as NULL so the SQL can skip the dimension. The final list is
// the subjects whose identity display name matches the search; the identity
// port answers it, so no query joins the identity table. The first parameter is
// always the request's organization.
func (s *PostgresStore) movementFilterArgs(ctx context.Context, filter MovementFilters) ([]any, error) {
	var itemIDs []string
	seen := map[uuid.UUID]bool{}
	ids := filter.ItemIDs
	if filter.ItemID != nil {
		ids = append(append([]uuid.UUID{}, ids...), *filter.ItemID)
	}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			itemIDs = append(itemIDs, id.String())
		}
	}
	var rowTypes []string
	types := filter.MovementTypes
	if filter.MovementType != "" {
		types = append(append([]string{}, types...), filter.MovementType)
	}
	for _, name := range types {
		rowTypes = append(rowTypes, movementTypeRows[name]...)
	}
	var matchingSubjects []string
	if pattern := searchPattern(filter.Q); pattern != "" && s.identity != nil {
		matched, err := s.identity.SubjectsMatching(ctx, pattern)
		if err != nil {
			return nil, err
		}
		matchingSubjects = matched
	}
	restrict := filter.Visibility.Restrict && !filter.Visibility.AllLocationsAll
	return []any{
		orgID(ctx),
		searchPattern(filter.Q),
		nilIfEmpty(itemIDs, len(ids) > 0),
		nilIfEmpty(rowTypes, len(types) > 0),
		filter.From,
		filter.To,
		filter.OperatorID,
		filter.CategoryID,
		filter.LocationID,
		filter.ReasonCode,
		filter.TransactionID,
		nilIfEmpty(matchingSubjects, filter.Q != ""),
		restrict,
		uuidSliceOrNil(filter.Visibility.ReadAllLocs),
		filter.Visibility.CallerSubject,
		filter.Visibility.AllLocationsOwn,
		uuidSliceOrNil(filter.Visibility.ReadOwnLocs),
	}, nil
}

// nilIfEmpty binds a list filter: NULL when the dimension is unused, the list
// (possibly empty, matching nothing) when it was requested.
func nilIfEmpty(values []string, requested bool) any {
	if !requested {
		return nil
	}
	if values == nil {
		return []string{}
	}
	return values
}

func scanMovementRows(rows *sql.Rows) ([]MovementOperation, error) {
	defer func() { _ = rows.Close() }()
	list := make([]MovementOperation, 0)
	for rows.Next() {
		var item MovementOperation
		if err := rows.Scan(&item.ID, &item.ItemID, &item.LocationID, &item.MovementType, &item.Quantity, &item.ReferenceID, &item.BatchID, &item.OperatorID, &item.OperatorName, &item.Notes, &item.ReasonCode, &item.CreatedAt, &item.ToLocationID); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *PostgresStore) applyMovementNames(ctx context.Context, list []MovementOperation) error {
	if s.identity == nil || len(list) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(list))
	for _, item := range list {
		subjects = append(subjects, item.OperatorID)
	}
	names, err := s.identity.DisplayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range list {
		if name := names[list[i].OperatorID]; name != "" {
			list[i].OperatorName = name
		}
	}
	return nil
}

func (s *PostgresStore) GetMovements(ctx context.Context, page pagination.Params, filter MovementFilters) (MovementPage, error) {
	order := movementOrder
	if filter.Oldest {
		order = movementOrderOldest
	}
	args, err := s.movementFilterArgs(ctx, filter)
	if err != nil {
		return MovementPage{}, err
	}
	// One predicate feeds both counts: total keeps paging on ledger rows while
	// op_total collapses each batch (and each legacy unbatched row) into one
	// operation.
	var total, operationTotal int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT COALESCE(sm.batch_id, sm.id))`+movementSource, args...).Scan(&total, &operationTotal); err != nil {
		return MovementPage{}, err
	}
	query := movementSelection + movementSource + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := s.db.QueryContext(ctx, query, append(args, page.PageSize, page.Offset())...)
	if err != nil {
		return MovementPage{}, err
	}
	list, err := scanMovementRows(rows)
	if err != nil {
		return MovementPage{}, err
	}
	if err := s.applyMovementNames(ctx, list); err != nil {
		return MovementPage{}, err
	}
	hasHiddenLines := false
	if filter.TransactionID != nil && filter.Visibility.Restrict && !filter.Visibility.AllLocationsAll && total > 0 {
		var fullTotal int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM inventory.stock_movements sm WHERE sm.org_id=$1 AND sm.movement_type <> 'TRANSFER_IN' AND COALESCE(sm.batch_id, sm.id)=$2`,
			orgID(ctx), *filter.TransactionID,
		).Scan(&fullTotal); err != nil {
			return MovementPage{}, err
		}
		hasHiddenLines = fullTotal > total
	}
	return MovementPage{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total, OperationTotal: operationTotal, HasHiddenLines: hasHiddenLines}, nil
}

func (s *PostgresStore) GetRecentMovements(ctx context.Context, limit int, operatorID string) ([]MovementOperation, error) {
	page := pagination.Params{Page: 1, PageSize: limit}
	args, err := s.movementFilterArgs(ctx, MovementFilters{OperatorID: operatorID})
	if err != nil {
		return nil, err
	}
	query := movementSelection + movementSource + movementOrder + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, page.PageSize, page.Offset())
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	list, err := scanMovementRows(rows)
	if err != nil {
		return nil, err
	}
	if err := s.applyMovementNames(ctx, list); err != nil {
		return nil, err
	}
	return list, nil
}

// recordMovementBatch owns the transaction: reserve or replay the idempotency
// key, run the application under locks, append the complete ledger, then commit.
func (s *PostgresStore) recordMovementBatch(ctx context.Context, request models.MovementBatchRequest, requestHash, subject string, prepare func(movementBatchTx) ([]movementRow, error)) (models.MovementBatch, error) {
	batchID := uuid.New()
	createdAt := nowUTC()
	org := orgID(ctx)

	// Resolve the name before opening the transaction: the identity port may
	// use the same connection pool, and a one-connection test pool would
	// deadlock if it ran while the transaction held the only connection.
	operatorName := ""
	if s.identity != nil {
		name, err := s.identity.DisplayName(ctx, subject)
		if err != nil {
			return models.MovementBatch{}, err
		}
		operatorName = name
	}
	// A replay answers the batch already recorded under this request id, before the
	// supplier is checked: a supplier deactivated since the first call must not turn
	// the replay into a refusal (finding 6). existingBatch still compares the hash.
	replayed, found, err := s.replayedBatch(ctx, request.RequestID, requestHash, subject)
	if err != nil {
		return models.MovementBatch{}, err
	}
	if found {
		return replayed, nil
	}
	// The supplier is checked before the transaction opens, for the same reason:
	// the directory may use the same connection pool.
	supplier, err := s.receiveSupplier(ctx, request)
	if err != nil {
		return models.MovementBatch{}, err
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return models.MovementBatch{}, err
	}
	defer func() { _ = tx.Rollback() }()
	insertedID := uuid.Nil
	err = tx.QueryRowContext(ctx, `
		INSERT INTO inventory.inventory_movement_batches(id,request_id,request_hash,action,operator_id,created_at,org_id,supplier_party_id,invoice_later)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(org_id,request_id) DO NOTHING RETURNING id`,
		batchID, request.RequestID, requestHash, request.Action, subject, createdAt, org, uuidOrNil(request.SupplierPartyID), request.InvoiceLater).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		return s.existingBatch(ctx, request.RequestID, requestHash, subject)
	}
	if err != nil {
		return models.MovementBatch{}, err
	}

	rows, err := prepare(sqlMovementBatchTx{tx: tx})
	if err != nil {
		return models.MovementBatch{}, err
	}

	movements, err := appendLedgerTx(ctx, tx, org, batchID, createdAt, subject, operatorName, rows)
	if err != nil {
		return models.MovementBatch{}, err
	}
	if request.InvoiceLater {
		// Receive first: the fact that goods arrived without a bill is announced to
		// finance in the same transaction as the stock (ADR-082).
		if err := emitReceiveRecordedTx(ctx, tx, org, subject, batchID, createdAt, request.SupplierPartyID, rows); err != nil {
			return models.MovementBatch{}, err
		}
	}
	result := models.MovementBatch{ID: batchID, RequestID: request.RequestID, Action: request.Action, CreatedAt: createdAt, Movements: movements, InvoiceLater: request.InvoiceLater}
	if supplier != nil {
		result.Supplier = supplier
	}
	if err := tx.Commit(); err != nil {
		return models.MovementBatch{}, err
	}
	return result, nil
}

// receiveSupplier checks the supplier of a receive against the parties directory
// and returns its name. A request without a supplier returns nil. A supplier that
// is not an active supplier party is refused as invalid input.
func (s *PostgresStore) receiveSupplier(ctx context.Context, request models.MovementBatchRequest) (*models.MovementBatchSupplier, error) {
	if request.SupplierPartyID == nil {
		return nil, nil
	}
	if s.suppliers == nil {
		return nil, fmt.Errorf("%w: supplier directory is not configured", ErrInvalid)
	}
	exists, err := s.suppliers.SupplierExists(ctx, *request.SupplierPartyID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: supplier must be an active supplier party", ErrInvalid)
	}
	names, err := s.suppliers.SupplierNames(ctx, []uuid.UUID{*request.SupplierPartyID})
	if err != nil {
		return nil, err
	}
	return &models.MovementBatchSupplier{Name: names[*request.SupplierPartyID]}, nil
}

func uuidOrNil(id *uuid.UUID) any {
	if id == nil {
		return nil
	}
	return *id
}

// appendLedgerTx appends the stock movements of one batch inside tx. It is the
// only writer of inventory.stock_movements for a batch, so the manual movement
// path and the purchase receive consumer write the same rows: the operator's
// display name, the batch reference and the stored exact quantity. The
// stock_movements trigger maintains inventory.stock_balances.
func appendLedgerTx(ctx context.Context, tx *sql.Tx, org, batchID uuid.UUID, createdAt time.Time, subject, operatorName string, rows []movementRow) ([]models.StockMovement, error) {
	movements := make([]models.StockMovement, 0, len(rows))
	ref := batchID.String()
	for _, row := range rows {
		movement := models.StockMovement{ID: newID(), ItemID: row.itemID, LocationID: row.locationID, MovementType: row.typeName, Quantity: row.quantity.Float64(), ReferenceID: &ref, BatchID: &batchID, OperatorID: subject, OperatorName: operatorName, Notes: row.notes, ReasonCode: row.reasonCode, CreatedAt: createdAt}
		// The exact Milli value is stored as NUMERIC text; Float64 is JSON only.
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.stock_movements(id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,notes,reason_code,created_at,org_id)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, movement.ID, movement.ItemID, movement.LocationID, movement.MovementType, row.quantity, movement.ReferenceID, movement.BatchID, movement.OperatorID, movement.OperatorName, movement.Notes, movement.ReasonCode, movement.CreatedAt, org); err != nil {
			return nil, err
		}
		movements = append(movements, movement)
	}
	return movements, nil
}

// replayedBatch returns the batch already recorded under requestID, when there is one.
func (s *PostgresStore) replayedBatch(ctx context.Context, requestID uuid.UUID, requestHash, subject string) (models.MovementBatch, bool, error) {
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.inventory_movement_batches WHERE request_id=$1 AND org_id=$2)`, requestID, orgID(ctx)).Scan(&exists); err != nil {
		return models.MovementBatch{}, false, err
	}
	if !exists {
		return models.MovementBatch{}, false, nil
	}
	batch, err := s.existingBatch(ctx, requestID, requestHash, subject)
	return batch, true, err
}

func (s *PostgresStore) existingBatch(ctx context.Context, requestID uuid.UUID, requestHash, subject string) (models.MovementBatch, error) {
	var result models.MovementBatch
	var oldHash, oldSubject string
	var supplierID uuid.NullUUID
	err := s.db.QueryRowContext(ctx, `SELECT id,request_id,request_hash,action,operator_id,created_at,supplier_party_id,invoice_later FROM inventory.inventory_movement_batches WHERE request_id=$1 AND org_id=$2`, requestID, orgID(ctx)).Scan(&result.ID, &result.RequestID, &oldHash, &result.Action, &oldSubject, &result.CreatedAt, &supplierID, &result.InvoiceLater)
	if err != nil {
		return models.MovementBatch{}, err
	}
	if oldHash != requestHash || oldSubject != subject {
		return models.MovementBatch{}, conflictError(apierr.RequestIDReused, "request_id was already used for a different operation")
	}
	if supplierID.Valid && s.suppliers != nil {
		names, err := s.suppliers.SupplierNames(ctx, []uuid.UUID{supplierID.UUID})
		if err != nil {
			return models.MovementBatch{}, err
		}
		result.Supplier = &models.MovementBatchSupplier{Name: names[supplierID.UUID]}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT sm.id,sm.item_id,sm.location_id,sm.movement_type,sm.quantity,sm.reference_id,sm.batch_id,sm.operator_id,COALESCE(CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END,''),sm.notes,sm.reason_code,sm.created_at FROM inventory.stock_movements sm WHERE sm.batch_id=$1 AND sm.org_id=$2 ORDER BY sm.created_at,sm.id`, result.ID, orgID(ctx))
	if err != nil {
		return models.MovementBatch{}, err
	}
	defer func() { _ = rows.Close() }()
	result.Movements = make([]models.StockMovement, 0)
	for rows.Next() {
		var movement models.StockMovement
		var amount quantity.Milli
		if err := rows.Scan(&movement.ID, &movement.ItemID, &movement.LocationID, &movement.MovementType, &amount, &movement.ReferenceID, &movement.BatchID, &movement.OperatorID, &movement.OperatorName, &movement.Notes, &movement.ReasonCode, &movement.CreatedAt); err != nil {
			return models.MovementBatch{}, err
		}
		movement.Quantity = amount.Float64()
		result.Movements = append(result.Movements, movement)
	}
	if err := rows.Err(); err != nil {
		return models.MovementBatch{}, err
	}
	if err := rows.Close(); err != nil {
		return models.MovementBatch{}, err
	}
	if s.identity != nil && len(result.Movements) > 0 {
		subjects := make([]string, 0, len(result.Movements))
		for _, movement := range result.Movements {
			subjects = append(subjects, movement.OperatorID)
		}
		names, err := s.identity.DisplayNames(ctx, subjects)
		if err != nil {
			return models.MovementBatch{}, err
		}
		for i := range result.Movements {
			if name := names[result.Movements[i].OperatorID]; name != "" {
				result.Movements[i].OperatorName = name
			}
		}
	}
	return result, nil
}

type sqlMovementBatchTx struct{ tx *sql.Tx }

func (t sqlMovementBatchTx) lockItems(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(ids) == 0 {
		return make(map[uuid.UUID]string), nil
	}
	rows, err := t.tx.QueryContext(ctx, `SELECT i.id, i.storage_requirement
FROM inventory.items i
JOIN inventory.categories c ON c.id=i.category_id AND c.org_id=$2
WHERE i.id = ANY($1) AND i.org_id=$2 AND i.is_active AND c.is_active
ORDER BY i.id
FOR UPDATE OF i`, ids, orgID(ctx))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make(map[uuid.UUID]string, len(ids))
	for rows.Next() {
		var (
			id          uuid.UUID
			requirement string
		)
		if err := rows.Scan(&id, &requirement); err != nil {
			return nil, err
		}
		items[id] = requirement
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) != len(ids) {
		return nil, ErrNotFound
	}
	return items, nil
}

func (t sqlMovementBatchTx) lockLocations(ctx context.Context, ids []uuid.UUID) error {
	return lockLocations(ctx, t.tx, ids)
}

func (t sqlMovementBatchTx) balance(ctx context.Context, itemID, locationID uuid.UUID) (quantity.Milli, error) {
	var balance quantity.Milli
	err := t.tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT quantity FROM inventory.stock_balances WHERE org_id=$3 AND item_id=$1 AND location_id=$2), 0)`, itemID, locationID, orgID(ctx)).Scan(&balance)
	return balance, err
}

func (t sqlMovementBatchTx) location(ctx context.Context, locationID uuid.UUID) (movementLocation, error) {
	var location movementLocation
	var capability sql.NullString
	err := t.tx.QueryRowContext(ctx, `SELECT is_active,storage_capability FROM inventory.locations WHERE id=$1 AND org_id=$2`, locationID, orgID(ctx)).Scan(&location.active, &capability)
	if errors.Is(err, sql.ErrNoRows) {
		return movementLocation{}, ErrNotFound
	}
	if err != nil {
		return movementLocation{}, err
	}
	location.capability = capability.String
	return location, nil
}

func lockLocations(ctx context.Context, tx *sql.Tx, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM inventory.locations WHERE id = ANY($1) AND org_id=$2 ORDER BY id FOR UPDATE`, ids, orgID(ctx))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	var count int
	for rows.Next() {
		var locked uuid.UUID
		if err := rows.Scan(&locked); err != nil {
			return err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count < len(ids) {
		return ErrNotFound
	}
	return nil
}
