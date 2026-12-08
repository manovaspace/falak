-- name: LedgerEntryForJournal :one
-- The row a journal entry is built from. Reads only; the posting rules are in the
-- ledger package.
SELECT
  e.id,
  e.type,
  e.record_status,
  e.category_id,
  e.amount_minor_units::bigint AS amount_minor,
  COALESCE(e.purchase_at, e.posted_at) AS business_at,
  e.account_id,
  e.to_money_account_id,
  e.counterparty_party_id,
  e.person_party_id,
  e.site_id,
  e.adjustment_direction,
  e.voided_at,
  e.version,
  e.payable_reduction_minor_units::bigint AS payable_reduction_minor,
  e.payable_ledger_generation
FROM expenses.expenses e
WHERE e.org_id = $1 AND e.id = $2;

-- name: LedgerEntryPayments :many
-- Every payment allocated to an entry, voided or not: the money side of a
-- non-bill entry is the payment that was allocated when the entry was posted.
SELECT
  p.id,
  p.direction,
  p.money_account_id,
  p.counterparty_party_id,
  p.site_id,
  p.amount_minor_units::bigint AS amount_minor,
  p.paid_at,
  p.cheque_id,
  p.voided_at
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = $1 AND pa.entry_id = $2
ORDER BY p.paid_at, p.id;

-- name: LedgerMoneyAccount :one
SELECT a.kind, a.is_tip_box, a.holder_party_id
FROM expenses.accounts a
WHERE a.org_id = $1 AND a.id = $2;

-- name: LedgerPaymentForJournal :one
SELECT
  p.id,
  p.direction,
  COALESCE(p.money_account_id, ch.money_account_id) AS money_account_id,
  p.counterparty_party_id,
  COALESCE(p.site_id, ch.site_id) AS site_id,
  p.amount_minor_units::bigint AS amount_minor,
  p.paid_at,
  p.cheque_id,
  p.voided_at,
  ch.status AS cheque_status,
  ch.status_at AS cheque_status_at
FROM expenses.payments p
LEFT JOIN expenses.cheques ch ON ch.org_id = p.org_id AND ch.id = p.cheque_id
WHERE p.org_id = $1 AND p.id = $2;

-- name: LedgerPaymentAllocatedEntries :many
-- The entries a payment is allocated to, with what a bill rule needs: the entry
-- type, its category nature and its counterparty. Transfers and adjustments have
-- no category, so the nature is NULL for them.
SELECT
  e.id,
  e.type,
  c.nature,
  e.counterparty_party_id
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
LEFT JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
WHERE pa.org_id = $1 AND pa.payment_id = $2
ORDER BY e.id;

-- name: ListLedgerEntryIDs :many
-- Posted entries only. A voided entry is journaled by its write path (the original and
-- the reversal of the version it voids); the backfill does not post it.
SELECT e.id
FROM expenses.expenses e
WHERE e.org_id = $1 AND e.id > $2 AND e.record_status = 'posted'
ORDER BY e.id
LIMIT $3;

-- name: ListLedgerPaymentIDs :many
SELECT p.id
FROM expenses.payments p
WHERE p.org_id = $1 AND p.id > $2
ORDER BY p.id
LIMIT $3;
