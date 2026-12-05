-- Static idempotency, expense and payment reads used by store_postgres.go.
-- Every query is scoped by org_id. The dynamic list builders in store_postgres.go
-- keep their composed SQL; these fixed-shape reads are generated here.

-- name: GetExpenseIDByCreationKey :one
SELECT id, COALESCE(creation_hash, '')::text AS creation_hash
FROM expenses.expenses
WHERE org_id = $1 AND creation_key = $2 AND record_status = 'posted' AND type = 'out';

-- name: GetExpenseByID :one
SELECT r.id, r.title, r.category_id, c.name_fa, c.name_en, r.currency_code, r.denomination_code,
  COALESCE(r.entered_amount::text, '')::text AS entered_amount,
  COALESCE(r.amount_minor_units::text, '')::text AS amount_minor_units,
  COALESCE(r.quantity::text, '')::text AS quantity, r.quantity_unit, r.notes, r.purchase_at, r.uploader_subject,
  first_att.original_filename AS first_filename, first_att.media_type AS first_media_type,
  first_att.size_bytes AS first_size_bytes, first_att.object_key AS first_object_key,
  r.created_at, COALESCE(r.due_on::text, '')::text AS due_on,
  COALESCE(pay.paid, 0)::text AS paid_minor_units, r.extras,
  r.account_id, pa.holder_name, pa.bank_name, pa.label,
  r.provider_id, rc.name AS provider_name, r.version, r.record_status, r.site_id,
  r.voided_at, r.voided_by_subject, r.void_reason,
  att.attachment_count, att.has_receipt::boolean AS has_receipt,
  COALESCE(r.source_module, '') AS source_module,
  r.payable_reduction_minor_units::text AS payable_reduction_minor_units
FROM expenses.expenses r
JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.providers rc ON rc.org_id = r.org_id AND rc.id = r.provider_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa2.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa2
  JOIN expenses.payments p ON p.org_id = pa2.org_id AND p.id = pa2.payment_id
  WHERE pa2.org_id = r.org_id AND pa2.entry_id = r.id AND p.voided_at IS NULL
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
) pay ON TRUE
LEFT JOIN LATERAL (
  SELECT COUNT(*)::int AS attachment_count, COALESCE(BOOL_OR(a.kind = 'receipt'), false) AS has_receipt
  FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN expenses.attachments first_att ON first_att.org_id = r.org_id AND first_att.id = (
  SELECT a.id
  FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
)
WHERE r.org_id = $1 AND r.id = $2 AND r.record_status IN ('posted', 'void') AND r.type = 'out';

-- name: UpdateExpenseExtras :exec
UPDATE expenses.expenses SET extras = $3, updated_at = now() WHERE id = $1 AND org_id = $2;

-- name: GetEntryPaymentByID :one
SELECT p.id, pa.entry_id::text AS entry_id,
  CASE WHEN pa.amount_minor_units = p.amount_minor_units THEN p.entered_amount::text ELSE (pa.amount_minor_units / 10.0)::numeric(24,8)::text END::text AS entered_amount,
  pa.amount_minor_units::text AS amount_minor_units, p.paid_at, p.recorded_at,
  CASE p.method WHEN 'card_to_card' THEN 'card' WHEN 'card_on_pos' THEN 'card' WHEN 'bank_transfer' THEN 'transfer' WHEN 'online_gateway' THEN 'other' WHEN 'marketplace' THEN 'other' WHEN 'wallet' THEN 'other' ELSE p.method END::text AS method,
  p.reference, p.note, p.recorded_by_subject, ''::text AS recorded_by_name, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash, '')::text AS request_hash, p.site_id
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE p.org_id = $1 AND p.id = $2 AND pa.entry_id = $3;

-- name: ListPaymentsForExpense :many
SELECT p.id, pa.entry_id::text AS entry_id,
  CASE WHEN pa.amount_minor_units = p.amount_minor_units THEN p.entered_amount::text ELSE (pa.amount_minor_units / 10.0)::numeric(24,8)::text END::text AS entered_amount,
  pa.amount_minor_units::text AS amount_minor_units, p.paid_at, p.recorded_at,
  CASE p.method WHEN 'card_to_card' THEN 'card' WHEN 'card_on_pos' THEN 'card' WHEN 'bank_transfer' THEN 'transfer' WHEN 'online_gateway' THEN 'other' WHEN 'marketplace' THEN 'other' WHEN 'wallet' THEN 'other' ELSE p.method END::text AS method,
  p.reference, p.note, p.recorded_by_subject, ''::text AS recorded_by_name, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash, '')::text AS request_hash, p.site_id
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
WHERE pa.org_id = $1 AND pa.entry_id = $2
ORDER BY p.paid_at, p.recorded_at, p.id;

-- name: ListPaymentsByIdempotencyKey :many
SELECT p.id, COALESCE(pa.entry_id::text, '')::text AS entry_id,
  CASE WHEN pa.amount_minor_units IS NULL OR pa.amount_minor_units = p.amount_minor_units THEN p.entered_amount::text ELSE (pa.amount_minor_units / 10.0)::numeric(24,8)::text END::text AS entered_amount,
  COALESCE(pa.amount_minor_units, p.amount_minor_units)::text AS amount_minor_units, p.paid_at, p.recorded_at,
  CASE p.method WHEN 'card_to_card' THEN 'card' WHEN 'card_on_pos' THEN 'card' WHEN 'bank_transfer' THEN 'transfer' WHEN 'online_gateway' THEN 'other' WHEN 'marketplace' THEN 'other' WHEN 'wallet' THEN 'other' ELSE p.method END::text AS method,
  p.reference, p.note, p.recorded_by_subject, ''::text AS recorded_by_name, p.voided_at, p.voided_by_subject, p.void_reason,
  COALESCE(p.request_hash, '')::text AS request_hash, p.site_id
FROM expenses.payments p
LEFT JOIN expenses.payment_allocations pa ON pa.org_id = p.org_id AND pa.payment_id = p.id
WHERE p.org_id = $1 AND p.idempotency_key = $2;
