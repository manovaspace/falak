-- Receive allocations: the bill's stock receipts. Insert, unlink on void, read for the
-- read model, outcome updates from inventory, and the correction of refused lines.

-- name: InsertReceiveAllocation :exec
INSERT INTO expenses.receive_allocations
  (org_id, expense_id, line_id, allocation_index, item_id, location_id, quantity, request_id)
VALUES (sqlc.arg(org_id), sqlc.arg(expense_id), sqlc.arg(line_id), sqlc.arg(allocation_index),
  sqlc.arg(item_id), sqlc.arg(location_id), sqlc.arg(quantity), sqlc.arg(request_id));

-- name: ListUnlinkedReceiveLineIDs :many
SELECT DISTINCT line_id FROM expenses.receive_allocations
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id) AND unlinked_at IS NULL;

-- name: UnlinkReceiveAllocations :exec
UPDATE expenses.receive_allocations SET unlinked_at = now(), updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id) AND unlinked_at IS NULL;

-- name: ListActiveReceiveAllocations :many
SELECT line_id, allocation_index, location_id, quantity::text AS quantity, status,
  COALESCE(error_code, '') AS error_code, COALESCE(inventory_batch_id::text, '')::text AS inventory_batch_id,
  COALESCE(received_quantity::text, '')::text AS received_quantity
FROM expenses.receive_allocations
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id) AND unlinked_at IS NULL
ORDER BY line_id, allocation_index;

-- name: MarkReceiveAllocationRecorded :exec
UPDATE expenses.receive_allocations
SET status = 'recorded', inventory_batch_id = sqlc.arg(batch_id)::uuid, received_quantity = quantity, error_code = NULL, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND request_id = sqlc.arg(request_id) AND unlinked_at IS NULL AND status <> 'recorded';

-- name: MarkReceiveAllocationFailed :exec
UPDATE expenses.receive_allocations
SET status = 'failed', error_code = sqlc.arg(error_code)::text, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND request_id = sqlc.arg(request_id) AND unlinked_at IS NULL AND status <> 'recorded';

-- name: CountReceiveAllocations :one
SELECT count(*) FROM expenses.receive_allocations
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id);

-- name: LockExpenseStatusAndTypeForUpdate :one
SELECT record_status, type FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(expense_id) FOR UPDATE;

-- name: ListReceiveAllocationStatusesForLine :many
SELECT allocation_index, status FROM expenses.receive_allocations
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id) AND line_id = sqlc.arg(line_id) AND unlinked_at IS NULL
ORDER BY allocation_index;

-- name: CorrectReceiveAllocation :execrows
UPDATE expenses.receive_allocations
SET item_id = sqlc.arg(item_id), location_id = sqlc.arg(location_id), quantity = sqlc.arg(quantity), status = 'pending', error_code = NULL, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND expense_id = sqlc.arg(expense_id) AND line_id = sqlc.arg(line_id)
  AND allocation_index = sqlc.arg(allocation_index) AND unlinked_at IS NULL AND status = 'failed';
