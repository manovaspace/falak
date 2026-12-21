-- Purchase discrepancy reconciliation reads (Money doc §15.1, ADR-084). Expenses reads
-- its own bill lines and receipts here and hands the facts to the discrepancies module.

-- name: GetBillLineForDiscrepancies :one
-- One bill line with the facts a purchase judgement needs. A line without an item has
-- no stock to compare and is not found by the caller's check on item_id.
SELECT el.item_id,
  e.site_id,
  COALESCE(e.counterparty_party_id, e.provider_id) AS provider_id,
  el.supplier_unit,
  el.quantity::text AS quantity,
  el.unit_price::text AS unit_price,
  e.record_status,
  (SELECT COUNT(*)::bigint FROM expenses.receive_allocations a
     WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL)::bigint AS alloc_count,
  (SELECT COUNT(*)::bigint FROM expenses.receive_allocations a
     WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL AND a.status <> 'recorded')::bigint AS alloc_open,
  (SELECT COUNT(DISTINCT l.id)::bigint FROM expenses.receipt_links l
     WHERE l.org_id = el.org_id AND l.line_id = el.id AND l.unlinked_at IS NULL)::bigint AS link_count,
  ((SELECT COALESCE(SUM(a.received_quantity), 0) FROM expenses.receive_allocations a
      WHERE a.org_id = el.org_id AND a.line_id = el.id AND a.unlinked_at IS NULL AND a.status = 'recorded')
   + (SELECT COALESCE(SUM(rl.quantity), 0) FROM expenses.receipt_links l
      JOIN expenses.unbilled_receipt_lines rl ON rl.org_id = l.org_id AND rl.batch_id = l.batch_id AND rl.item_id = el.item_id
      WHERE l.org_id = el.org_id AND l.line_id = el.id AND l.unlinked_at IS NULL))::text AS received
FROM expenses.expense_lines el
JOIN expenses.expenses e ON e.org_id = el.org_id AND e.id = el.expense_id
WHERE el.org_id = sqlc.arg(org_id)
  AND el.id = sqlc.arg(line_id)
  AND el.expense_id = sqlc.arg(expense_id);

-- name: GetPriceBaselineForItem :one
-- The unit price of the latest posted purchase of an item, other than expense_id,
-- together with its supplier unit and party so callers normalize to stock unit (#1443 Q7A).
SELECT p.unit_price,
       p.supplier_unit,
       COALESCE(pe.counterparty_party_id, pe.provider_id) AS supplier_party_id
FROM expenses.expense_lines p
JOIN expenses.expenses pe ON pe.org_id = p.org_id AND pe.id = p.expense_id
WHERE p.org_id = sqlc.arg(org_id)
  AND p.item_id = sqlc.arg(item_id)
  AND p.expense_id <> sqlc.arg(expense_id)
  AND pe.record_status = 'posted'
  AND pe.type = 'out'
ORDER BY pe.purchase_at DESC, pe.created_at DESC
LIMIT 1;

-- name: ListBillLineIDsForExpense :many
SELECT id
FROM expenses.expense_lines
WHERE org_id = sqlc.arg(org_id)
  AND expense_id = sqlc.arg(expense_id)
ORDER BY id;

-- name: ListUnbilledReceiptCandidates :many
-- Receipts that are not voided, have at least one stock line no active bill link covers,
-- and were received at or before received_before. The sum is the uncovered quantity only:
-- a line already linked to a bill is not part of the unbilled difference.
WITH uncovered AS (
  SELECT rl.org_id, rl.batch_id, rl.quantity
  FROM expenses.unbilled_receipt_lines rl
  WHERE NOT EXISTS (
      SELECT 1
      FROM expenses.receipt_links l
      JOIN expenses.expense_lines el ON el.org_id = l.org_id AND el.id = l.line_id
      WHERE l.org_id = rl.org_id
        AND l.batch_id = rl.batch_id
        AND l.unlinked_at IS NULL
        AND el.item_id = rl.item_id
  )
)
SELECT r.batch_id, r.site_id, r.received_at, SUM(u.quantity)::text AS uncovered_quantity
FROM expenses.unbilled_receipts r
JOIN uncovered u ON u.org_id = r.org_id AND u.batch_id = r.batch_id
WHERE r.org_id = sqlc.arg(org_id)
  AND r.received_at <= sqlc.arg(received_before)
  AND (sqlc.narg(batch_id)::uuid IS NULL OR r.batch_id = sqlc.narg(batch_id)::uuid)
  AND NOT EXISTS (
      SELECT 1
      FROM expenses.voided_receipts v
      WHERE v.org_id = r.org_id AND v.batch_id = r.batch_id
  )
GROUP BY r.batch_id, r.site_id, r.received_at
ORDER BY r.received_at, r.batch_id;

-- name: GetReceiveAllocationForOutcome :one
SELECT expense_id, line_id, inventory_batch_id
FROM expenses.receive_allocations
WHERE org_id = sqlc.arg(org_id)
  AND request_id = sqlc.arg(request_id);

-- name: ListActiveLinkedLinesForReceipt :many
-- The bill lines an active link ties to a receive, read before the receive is voided.
SELECT DISTINCT expense_id, line_id
FROM expenses.receipt_links
WHERE org_id = sqlc.arg(org_id)
  AND batch_id = sqlc.arg(batch_id)
  AND unlinked_at IS NULL;

-- name: ListActiveReceiptBatchesForExpense :many
-- The receives a bill has an active link to. A bill void releases these links.
SELECT DISTINCT batch_id
FROM expenses.receipt_links
WHERE org_id = sqlc.arg(org_id)
  AND expense_id = sqlc.arg(expense_id)
  AND unlinked_at IS NULL
ORDER BY batch_id;
