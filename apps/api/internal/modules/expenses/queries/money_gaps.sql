-- Queries for D3 (party balances & aging), D4 (credit allocations), and D5 (entry installments).

-- name: ListEntryCreditAllocations :many
SELECT id, credit_entry_id, target_entry_id, amount_minor_units, created_at, created_by
FROM expenses.credit_allocations
WHERE org_id = sqlc.arg(org_id)
  AND (credit_entry_id = sqlc.arg(entry_id) OR target_entry_id = sqlc.arg(entry_id))
ORDER BY created_at ASC, id ASC;

-- name: InsertCreditAllocation :one
INSERT INTO expenses.credit_allocations (
  id, org_id, credit_entry_id, target_entry_id, amount_minor_units, created_by
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(credit_entry_id), sqlc.arg(target_entry_id), sqlc.arg(amount_minor_units), sqlc.narg(created_by)
)
RETURNING id, credit_entry_id, target_entry_id, amount_minor_units, created_at, created_by;

-- name: LockEntryForCreditAllocation :one
SELECT id, type, record_status, counterparty_party_id,
  COALESCE(amount_minor_units, 0)::bigint AS amount_minor_units,
  payable_reduction_minor_units::bigint AS payable_reduction_minor_units
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(entry_id)
FOR UPDATE;

-- name: SumEntrySettledForCreditAllocation :one
SELECT (
  COALESCE((
    SELECT SUM(pa2.amount_minor_units)
    FROM expenses.payment_allocations pa2
    JOIN expenses.payments p ON p.org_id = pa2.org_id AND p.id = pa2.payment_id
    WHERE pa2.org_id = sqlc.arg(org_id) AND pa2.entry_id = sqlc.arg(entry_id) AND p.voided_at IS NULL
      AND (
        p.cheque_id IS NULL
        OR EXISTS (
          SELECT 1 FROM expenses.cheques ch
          WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
            AND (
              (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
              OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
            )
        )
      )
  ), 0)
  + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = sqlc.arg(org_id) AND (ca.credit_entry_id = sqlc.arg(entry_id) OR ca.target_entry_id = sqlc.arg(entry_id))
  ), 0)
)::bigint AS settled_minor_units;

-- name: ListEntryInstallments :many
SELECT id, installment_no, due_on, amount_minor_units, note, created_at
FROM expenses.entry_installments
WHERE org_id = sqlc.arg(org_id) AND entry_id = sqlc.arg(entry_id)
ORDER BY installment_no ASC;

-- name: DeleteEntryInstallments :exec
DELETE FROM expenses.entry_installments
WHERE org_id = sqlc.arg(org_id) AND entry_id = sqlc.arg(entry_id);

-- name: InsertEntryInstallment :one
INSERT INTO expenses.entry_installments (
  id, org_id, entry_id, installment_no, due_on, amount_minor_units, note
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(entry_id), sqlc.arg(installment_no), sqlc.arg(due_on)::date, sqlc.arg(amount_minor_units), sqlc.narg(note)
)
RETURNING id, installment_no, due_on, amount_minor_units, note, created_at;

-- name: ListPartyBalances :many
WITH open_entries AS (
  SELECT
    r.counterparty_party_id,
    r.type,
    COALESCE(r.due_on, (r.purchase_at AT TIME ZONE 'Asia/Tehran')::date) AS ref_date,
    GREATEST(0,
      COALESCE(r.amount_minor_units, 0) - r.payable_reduction_minor_units
      - COALESCE(pay_raw.paid, 0)
      - COALESCE(cred.allocated, 0)
    )::bigint AS remaining_minor_units
  FROM expenses.expenses r
  LEFT JOIN LATERAL (
    SELECT COALESCE(SUM(alloc.amount_minor_units), 0) AS paid
    FROM expenses.payment_allocations alloc
    JOIN expenses.payments p ON p.org_id = alloc.org_id AND p.id = alloc.payment_id
    WHERE alloc.org_id = r.org_id AND alloc.entry_id = r.id AND p.voided_at IS NULL
      AND (
        p.cheque_id IS NULL
        OR EXISTS (
          SELECT 1 FROM expenses.cheques ch
          WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
            AND (
              (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
              OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
            )
        )
      )
  ) pay_raw ON TRUE
  LEFT JOIN LATERAL (
    SELECT COALESCE(SUM(ca.amount_minor_units), 0) AS allocated
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ) cred ON TRUE
  WHERE r.org_id = sqlc.arg(org_id)::uuid
    AND r.record_status = 'posted'
    AND r.type IN ('out', 'in')
    AND r.counterparty_party_id IS NOT NULL
    AND (NOT sqlc.arg(exclude_payroll)::boolean OR NOT (
      lower(btrim(COALESCE(r.source_module, ''))) = 'people'
      OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
      OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
      OR (jsonb_exists(COALESCE(r.extras, '{}'::jsonb), 'payroll_run_id') AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
    ))
    AND (NOT sqlc.arg(restrict_sites)::boolean OR (
      r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
      OR (sqlc.narg(own_subject)::text IS NOT NULL AND sqlc.arg(own_all_sites)::boolean AND r.uploader_subject = sqlc.narg(own_subject)::text)
      OR (sqlc.narg(own_subject)::text IS NOT NULL AND NOT sqlc.arg(own_all_sites)::boolean
        AND r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
        AND r.uploader_subject = sqlc.narg(own_subject)::text)
    ))
)
SELECT
  counterparty_party_id,
  COALESCE(SUM(CASE WHEN type = 'out' THEN remaining_minor_units ELSE 0 END), 0)::bigint AS payable_minor_units,
  COALESCE(SUM(CASE WHEN type = 'in' THEN remaining_minor_units ELSE 0 END), 0)::bigint AS receivable_minor_units,
  COALESCE(SUM(CASE WHEN type = 'in' THEN remaining_minor_units ELSE 0 END), 0)::bigint AS unapplied_credit_minor_units,
  COALESCE(SUM(CASE WHEN type = 'out' AND (sqlc.arg(today)::date - ref_date) <= 0 THEN remaining_minor_units ELSE 0 END), 0)::bigint AS current_minor_units,
  COALESCE(SUM(CASE WHEN type = 'out' AND (sqlc.arg(today)::date - ref_date) BETWEEN 1 AND 30 THEN remaining_minor_units ELSE 0 END), 0)::bigint AS days_1_30_minor_units,
  COALESCE(SUM(CASE WHEN type = 'out' AND (sqlc.arg(today)::date - ref_date) BETWEEN 31 AND 60 THEN remaining_minor_units ELSE 0 END), 0)::bigint AS days_31_60_minor_units,
  COALESCE(SUM(CASE WHEN type = 'out' AND (sqlc.arg(today)::date - ref_date) BETWEEN 61 AND 90 THEN remaining_minor_units ELSE 0 END), 0)::bigint AS days_61_90_minor_units,
  COALESCE(SUM(CASE WHEN type = 'out' AND (sqlc.arg(today)::date - ref_date) > 90 THEN remaining_minor_units ELSE 0 END), 0)::bigint AS days_90_plus_minor_units
FROM open_entries
WHERE remaining_minor_units > 0
GROUP BY counterparty_party_id
ORDER BY payable_minor_units DESC, receivable_minor_units DESC, counterparty_party_id ASC;
