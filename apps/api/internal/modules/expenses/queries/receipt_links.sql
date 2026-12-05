-- Receipt link locks, guards, link writes and unlinks. Batch and line list queries
-- and the unbilled/voided writes stay in store_receipts.go.

-- name: AcquireReceiptBatchLock :exec
SELECT pg_advisory_xact_lock(hashtextextended($1::text, 0));

-- name: ExpenseLineExistsForExpense :one
SELECT EXISTS(SELECT 1 FROM expenses.expense_lines WHERE org_id = $1 AND id = $2 AND expense_id = $3) AS line_exists;

-- name: VoidedReceiptExists :one
SELECT EXISTS(SELECT 1 FROM expenses.voided_receipts WHERE org_id = $1 AND batch_id = $2) AS voided;

-- name: ReceiptBatchLinkState :one
SELECT
  EXISTS(SELECT 1 FROM expenses.unbilled_receipts ur WHERE ur.org_id = $1 AND ur.batch_id = $2) AS unbilled_exists,
  EXISTS(SELECT 1 FROM expenses.voided_receipts vr WHERE vr.org_id = $1 AND vr.batch_id = $2) AS voided,
  EXISTS(SELECT 1 FROM expenses.unbilled_receipt_lines rl WHERE rl.org_id = $1 AND rl.batch_id = $2 AND rl.item_id = $3) AS has_item,
  EXISTS(SELECT 1 FROM expenses.receipt_links l WHERE l.org_id = $1 AND l.batch_id = $2 AND l.line_id = $4 AND l.unlinked_at IS NULL) AS linked;

-- name: HasActiveReceiptLinksForExpense :one
SELECT EXISTS(SELECT 1 FROM expenses.receipt_links
  WHERE org_id = $1 AND expense_id = $2 AND unlinked_at IS NULL) AS active;

-- name: InsertReceiptLink :exec
INSERT INTO expenses.receipt_links (id, org_id, expense_id, line_id, batch_id, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ReleaseBillReceiptLinks :exec
UPDATE expenses.receipt_links SET unlinked_at = now(), unlinked_reason = 'bill_voided'
WHERE org_id = $1 AND expense_id = $2 AND unlinked_at IS NULL;

-- name: ReleaseReceiveVoidedReceiptLinks :exec
UPDATE expenses.receipt_links SET unlinked_at = now(), unlinked_reason = 'receive_voided'
WHERE org_id = $1 AND batch_id = $2 AND unlinked_at IS NULL;

-- name: UnlinkReceiptByUser :execrows
UPDATE expenses.receipt_links SET unlinked_at = now(), unlinked_reason = 'unlinked_by_user'
WHERE org_id = $1 AND expense_id = $2 AND line_id = $3 AND batch_id = $4 AND unlinked_at IS NULL;
