-- Static SQL used by store_payments.go. Every query is scoped by org_id.
-- Array predicates take the CSV form used by the other expenses queries; the
-- committed-cheque rule mirrors committedPaymentChequeCondition for the
-- payment that settles an entry.

-- name: FindPaymentByIdempotencyKey :one
SELECT id, request_hash
FROM expenses.payments
WHERE org_id = $1 AND idempotency_key = $2;

-- name: LockChequeForPayment :one
SELECT ch.direction, ch.purpose, ch.money_account_id, ma.site_id, ch.amount_minor_units, ch.status
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = $1 AND ch.id = $2
FOR UPDATE OF ch;

-- name: ChequePaymentExistsForDirection :one
SELECT EXISTS(
  SELECT 1 FROM expenses.payments
  WHERE org_id = $1 AND cheque_id = $2 AND direction = $3 AND voided_at IS NULL
);

-- name: GetMoneyAccountIsActive :one
SELECT is_active FROM expenses.accounts WHERE org_id = $1 AND id = $2;

-- name: LockAllocationEntries :many
SELECT id, type, record_status, counterparty_party_id, (amount_minor_units - payable_reduction_minor_units)::bigint AS payable_minor
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[])
ORDER BY id ASC
FOR UPDATE;

-- name: CommittedPaidMinorForEntries :many
SELECT e.id AS entry_id,
  (COALESCE((
    SELECT SUM(pa.amount_minor_units)
    FROM expenses.payment_allocations pa
    JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
    WHERE pa.org_id = e.org_id
      AND pa.entry_id = e.id
      AND p.voided_at IS NULL
      AND (
        p.cheque_id IS NULL
        OR EXISTS (
          SELECT 1 FROM expenses.cheques ch
          WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
            AND (
              (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('drafted', 'registered', 'delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
              OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
            )
        )
      )
  ), 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = e.org_id AND (ca.target_entry_id = e.id OR ca.credit_entry_id = e.id)
  ), 0))::bigint AS paid_minor
FROM expenses.expenses e
WHERE e.org_id = sqlc.arg(org_id)
  AND e.id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[]);

-- name: InsertFinancePaymentIfNew :one
INSERT INTO expenses.payments(
  id, org_id, direction, money_account_id, cheque_id, entered_amount, amount_minor_units,
  paid_at, method, counterparty_party_id, payment_detail_id, site_id,
  reference, note, recorded_by_subject, idempotency_key, request_hash
) VALUES (
  $1, $2, $3, $4, $5, $6, $7,
  $8, $9, $10, $11, $12,
  $13, $14, $15, $16, $17
) ON CONFLICT (org_id, idempotency_key) DO NOTHING
RETURNING id;

-- name: GetChequeStatus :one
SELECT status FROM expenses.cheques WHERE org_id = $1 AND id = $2;

-- name: LockPaymentForAllocation :one
SELECT direction, counterparty_party_id, cheque_id, amount_minor_units::bigint AS amount_minor_units, voided_at
FROM expenses.payments
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: ListPaymentAllocationAmounts :many
SELECT entry_id, amount_minor_units::bigint AS amount_minor_units
FROM expenses.payment_allocations
WHERE org_id = $1 AND payment_id = $2;

-- name: LockPaymentForVoid :one
SELECT paid_at, amount_minor_units::text AS amount_minor_units, voided_at, money_account_id
FROM expenses.payments
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: CountPayrollAllocationsForPayment :one
SELECT count(*)
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
WHERE pa.org_id = $1 AND pa.payment_id = $2 AND e.source_module = 'people';

-- name: SetFinancePaymentVoided :exec
UPDATE expenses.payments
SET voided_at = now(), voided_by_subject = $3, void_reason = $4
WHERE org_id = $1 AND id = $2 AND voided_at IS NULL;

-- name: ListPaymentAllocationDetails :many
SELECT pa.payment_id::text AS payment_id, pa.id::text AS id, pa.entry_id::text AS entry_id,
  e.type AS entry_type, e.title AS entry_title, e.site_id AS entry_site_id,
  COALESCE(e.category_id::text, '')::text AS category_id,
  COALESCE(c.name_fa, '') AS category_name_fa,
  COALESCE(c.name_en, '') AS category_name_en,
  e.amount_minor_units::text AS entry_total_minor_units,
  pa.amount_minor_units::text AS amount_minor_units,
  pa.created_at,
  e.uploader_subject
FROM expenses.payment_allocations pa
JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
LEFT JOIN expenses.expense_categories c ON c.org_id = e.org_id AND c.id = e.category_id
WHERE pa.org_id = sqlc.arg(org_id)
  AND pa.payment_id = ANY(string_to_array(NULLIF(sqlc.arg(payment_ids_csv)::text, ''), ',')::uuid[])
ORDER BY pa.created_at ASC, pa.id ASC;

-- name: GetFinancePaymentByID :one
SELECT
  p.id::text AS id, p.direction, p.money_account_id,
  ma.label AS money_account_label, ma.holder_name AS money_account_holder_name, ma.bank_name AS money_account_bank_name,
  p.cheque_id, p.site_id, p.counterparty_party_id, p.payment_detail_id,
  p.entered_amount::text AS entered_amount, p.amount_minor_units::text AS amount_minor_units,
  p.paid_at, p.recorded_at, p.method, p.reference, p.note,
  p.recorded_by_subject, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash,'')::text AS request_hash
FROM expenses.payments p
LEFT JOIN expenses.accounts ma ON ma.org_id = p.org_id AND ma.id = p.money_account_id
WHERE p.org_id = $1 AND p.id = $2;

-- name: ListOpenEntriesForCounterparty :many
-- Open (unsettled) entries of one direction owed to or by one counterparty.
-- The payroll exclusion matches sqlNonPayrollRowPredicate("r") in payroll_scope.go.
-- The site clause matches applyExpenseSiteScope in site_scope.go: a restricted
-- caller sees its sites, plus its own rows on the own-visibility sites.
SELECT r.id, r.title,
  c.name_fa AS category_name_fa, c.name_en AS category_name_en,
  r.due_on, r.purchase_at AS occurred_at,
  r.amount_minor_units::bigint AS total_minor,
  (r.amount_minor_units - r.payable_reduction_minor_units - COALESCE(pay.paid, 0))::bigint AS remaining_minor
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
  WHERE pa.org_id = r.org_id AND pa.entry_id = r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR EXISTS (
        SELECT 1 FROM expenses.cheques ch
        WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
          AND (
            (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('drafted', 'registered', 'delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
            OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
          )
      )
    )
) pay_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(pay_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) pay
WHERE r.org_id = sqlc.arg(org_id)
  AND r.record_status = 'posted'
  AND r.type = sqlc.arg(direction)::text
  AND COALESCE(r.counterparty_party_id, r.provider_id) = sqlc.arg(counterparty_party_id)::uuid
  AND NOT (
    lower(btrim(COALESCE(r.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string'
        AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (COALESCE(r.extras, '{}'::jsonb) ? 'payroll_run_id'
        AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  )
  AND (r.amount_minor_units - r.payable_reduction_minor_units - COALESCE(pay.paid, 0)) > 0
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[])
    OR (sqlc.arg(own_all_sites)::boolean AND r.uploader_subject = sqlc.arg(owner_subject)::text)
    OR (
      r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[])
      AND r.uploader_subject = sqlc.arg(owner_subject)::text
    )
  )
ORDER BY COALESCE(r.due_on, (r.purchase_at AT TIME ZONE 'Asia/Tehran')::date) ASC, r.purchase_at ASC, r.id ASC;

-- Finance payment list and count. The WHERE clause is the same in both queries:
-- each optional filter is open when its narg is NULL or its flag is false, so
-- a missing filter matches every row. Payroll exclusion matches
-- sqlPayrollRowPredicate("e") in payroll_scope.go; the site scope is a restricted
-- caller's allowed sites as CSV, with no owner-visibility clause.

-- name: CountFinancePayments :one
SELECT count(*)
FROM expenses.payments p
WHERE p.org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(exclude_payroll)::boolean OR NOT EXISTS (
    SELECT 1 FROM expenses.payment_allocations pa
    JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
    WHERE pa.org_id = p.org_id AND pa.payment_id = p.id
      AND (
        lower(btrim(COALESCE(e.source_module, ''))) = 'people'
        OR (COALESCE(jsonb_typeof(COALESCE(e.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(e.extras->>'source_module', ''))) = 'people')
        OR COALESCE(COALESCE(e.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
        OR (COALESCE(e.extras, '{}'::jsonb) ? 'payroll_run_id' AND e.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
      )
  ))
  AND (sqlc.arg(include_voided)::boolean OR p.voided_at IS NULL)
  AND (sqlc.narg(direction)::text IS NULL OR p.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(counterparty_party_id)::uuid IS NULL OR p.counterparty_party_id = sqlc.narg(counterparty_party_id)::uuid)
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR p.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(entry_id)::uuid IS NULL OR EXISTS (
    SELECT 1 FROM expenses.payment_allocations pa2
    WHERE pa2.org_id = p.org_id AND pa2.payment_id = p.id AND pa2.entry_id = sqlc.narg(entry_id)::uuid
  ))
  AND (sqlc.narg(method)::text IS NULL OR p.method = sqlc.narg(method)::text)
  AND (sqlc.narg(paid_from)::timestamptz IS NULL OR p.paid_at >= sqlc.narg(paid_from)::timestamptz)
  AND (sqlc.narg(paid_to)::timestamptz IS NULL OR p.paid_at < sqlc.narg(paid_to)::timestamptz)
  AND (NOT sqlc.arg(unallocated_only)::boolean OR (
    p.amount_minor_units - COALESCE((
      SELECT SUM(pa2.amount_minor_units) FROM expenses.payment_allocations pa2
      WHERE pa2.org_id = p.org_id AND pa2.payment_id = p.id
    ), 0)
  ) > 0)
  AND (NOT sqlc.arg(restrict_sites)::boolean
    OR p.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: ListFinancePayments :many
SELECT
  p.id::text AS id, p.direction, p.money_account_id,
  ma.label AS money_account_label, ma.holder_name AS money_account_holder_name, ma.bank_name AS money_account_bank_name,
  p.cheque_id, p.site_id, p.counterparty_party_id, p.payment_detail_id,
  p.entered_amount::text AS entered_amount, p.amount_minor_units::text AS amount_minor_units,
  p.paid_at, p.recorded_at, p.method, p.reference, p.note,
  p.recorded_by_subject, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash,'')::text AS request_hash
FROM expenses.payments p
LEFT JOIN expenses.accounts ma ON ma.org_id = p.org_id AND ma.id = p.money_account_id
WHERE p.org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(exclude_payroll)::boolean OR NOT EXISTS (
    SELECT 1 FROM expenses.payment_allocations pa
    JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
    WHERE pa.org_id = p.org_id AND pa.payment_id = p.id
      AND (
        lower(btrim(COALESCE(e.source_module, ''))) = 'people'
        OR (COALESCE(jsonb_typeof(COALESCE(e.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(e.extras->>'source_module', ''))) = 'people')
        OR COALESCE(COALESCE(e.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
        OR (COALESCE(e.extras, '{}'::jsonb) ? 'payroll_run_id' AND e.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
      )
  ))
  AND (sqlc.arg(include_voided)::boolean OR p.voided_at IS NULL)
  AND (sqlc.narg(direction)::text IS NULL OR p.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(counterparty_party_id)::uuid IS NULL OR p.counterparty_party_id = sqlc.narg(counterparty_party_id)::uuid)
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR p.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(entry_id)::uuid IS NULL OR EXISTS (
    SELECT 1 FROM expenses.payment_allocations pa2
    WHERE pa2.org_id = p.org_id AND pa2.payment_id = p.id AND pa2.entry_id = sqlc.narg(entry_id)::uuid
  ))
  AND (sqlc.narg(method)::text IS NULL OR p.method = sqlc.narg(method)::text)
  AND (sqlc.narg(paid_from)::timestamptz IS NULL OR p.paid_at >= sqlc.narg(paid_from)::timestamptz)
  AND (sqlc.narg(paid_to)::timestamptz IS NULL OR p.paid_at < sqlc.narg(paid_to)::timestamptz)
  AND (NOT sqlc.arg(unallocated_only)::boolean OR (
    p.amount_minor_units - COALESCE((
      SELECT SUM(pa2.amount_minor_units) FROM expenses.payment_allocations pa2
      WHERE pa2.org_id = p.org_id AND pa2.payment_id = p.id
    ), 0)
  ) > 0)
  AND (NOT sqlc.arg(restrict_sites)::boolean
    OR p.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
ORDER BY p.paid_at DESC, p.recorded_at DESC, p.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);
