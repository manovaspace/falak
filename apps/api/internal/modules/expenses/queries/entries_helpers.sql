-- Static helpers used by store_entries.go. Every query is scoped by org_id.

-- name: MoneyAccountExists :one
SELECT EXISTS(SELECT 1 FROM expenses.accounts WHERE org_id=$1 AND id=$2);

-- name: SumEntryAllocatedMinor :one
SELECT COALESCE(SUM(pa.amount_minor_units),0)::text AS allocated_minor_units
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
WHERE pa.org_id=$1 AND pa.entry_id=$2 AND p.voided_at IS NULL;

-- name: ListEntryAccessByIDs :many
SELECT id, site_id, uploader_subject
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(entry_ids_csv)::text, ''), ',')::uuid[]);

-- name: InsertEntryPayment :exec
INSERT INTO expenses.payments(
  id, org_id, direction, money_account_id, cheque_id, counterparty_party_id, site_id,
  entered_amount, amount_minor_units, paid_at, method, reference, note,
  recorded_by_subject, idempotency_key, request_hash
) VALUES (
  $1, $2, $3, $4, $5, $6, $7,
  $8, $9, $10, $11, $12, $13,
  $14, $15, $16
);

-- name: InsertEntryPaymentAllocation :exec
INSERT INTO expenses.payment_allocations(
  id, org_id, payment_id, entry_id, amount_minor_units, recorded_by_subject
) VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetEntry :one
SELECT r.id, r.type, r.adjustment_direction, r.title,
  r.category_id, c.name_fa, c.name_en, c.nature,
  r.currency_code, r.denomination_code, r.entered_amount, r.amount_minor_units,
  r.quantity, r.quantity_unit, r.notes, r.reference_no, r.purchase_at, r.period_from, r.period_to,
  r.due_on, (COALESCE(pay.paid,0) + COALESCE(cred.allocated,0))::text AS amount_paid_minor_units, r.extras,
  r.account_id, pa.label AS account_label, pa.holder_name AS account_holder_name, pa.bank_name AS account_bank_name,
  r.to_money_account_id, pta.label AS to_account_label, pta.holder_name AS to_account_holder_name, pta.bank_name AS to_account_bank_name,
  r.provider_id, rc.name AS provider_name, r.counterparty_party_id, r.person_party_id,
  r.version, r.record_status, r.site_id, r.source_module, r.source_type, r.source_id, r.source_version,
  r.uploader_subject, first_att.original_filename AS first_filename, first_att.media_type AS first_media_type,
  first_att.size_bytes AS first_size_bytes, r.created_at,
  r.voided_at, r.voided_by_subject, r.void_reason, pa.site_id AS from_account_site_id, pta.site_id AS to_account_site_id,
  att.attachment_count, EXISTS (SELECT 1 FROM expenses.attachments ra WHERE ra.org_id=r.org_id AND ra.owner_type='entry' AND ra.owner_id=r.id AND ra.removed_at IS NULL AND ra.kind='receipt') AS has_receipt,
  r.payable_reduction_minor_units
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id
LEFT JOIN expenses.accounts pta ON pta.org_id=r.org_id AND pta.id=r.to_money_account_id
LEFT JOIN expenses.providers rc ON rc.org_id=r.org_id AND rc.id=r.provider_id
LEFT JOIN LATERAL (SELECT COALESCE(SUM(pa2.amount_minor_units),0) AS paid FROM expenses.payment_allocations pa2 JOIN expenses.payments p ON p.org_id=pa2.org_id AND p.id=pa2.payment_id WHERE pa2.org_id=r.org_id AND pa2.entry_id=r.id AND p.voided_at IS NULL AND (
	p.cheque_id IS NULL
	OR EXISTS (
		SELECT 1 FROM expenses.cheques ch
		WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
		  AND (
			(p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
			OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
		  )
	)
)) pay ON TRUE
LEFT JOIN LATERAL (
	SELECT COALESCE(SUM(ca.amount_minor_units),0) AS allocated
	FROM expenses.credit_allocations ca
	WHERE ca.org_id=r.org_id AND (ca.target_entry_id=r.id OR ca.credit_entry_id=r.id)
) cred ON TRUE
LEFT JOIN LATERAL (
	SELECT COUNT(*)::int AS attachment_count
	FROM expenses.attachments a
	WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN expenses.attachments first_att ON first_att.org_id=r.org_id AND first_att.id = (
	SELECT a.id FROM expenses.attachments a
	WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
	ORDER BY a.position ASC, a.created_at ASC, a.id ASC
	LIMIT 1
)
WHERE r.org_id=sqlc.arg(org_id) AND r.id=sqlc.arg(entry_id) AND r.record_status IN ('posted','void');

-- name: ListEntryPayments :many
SELECT p.id, p.money_account_id, ma.label AS money_account_label, ma.holder_name AS money_account_holder_name, ma.bank_name AS money_account_bank_name,
  p.cheque_id, p.site_id, p.direction,
  pa.amount_minor_units AS allocated_minor_units, p.amount_minor_units AS payment_total_minor_units, p.entered_amount,
  p.paid_at, p.recorded_at, p.method, p.reference, p.note,
  p.recorded_by_subject, p.voided_at, p.voided_by_subject, p.void_reason
FROM expenses.payment_allocations pa
JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
LEFT JOIN expenses.accounts ma ON ma.org_id=p.org_id AND ma.id=p.money_account_id
WHERE pa.org_id=sqlc.arg(org_id) AND pa.entry_id=sqlc.arg(entry_id)
ORDER BY p.paid_at ASC, p.recorded_at ASC, p.id ASC;

-- name: InsertEntryRecord :exec
INSERT INTO expenses.expenses(
  id, org_id, type, record_status, posted_at, title, category_id,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  quantity, quantity_unit, notes, reference_no, purchase_at, period_from, period_to, due_on,
  extras, account_id, provider_id, counterparty_party_id, person_party_id, site_id,
  uploader_subject, source_module, source_type, source_id, source_version
) VALUES (
  $1, $2, $3, 'posted', now(), $4, $5,
  'IRR', 'toman', $6, $7,
  $8, $9, $10, $11, $12, $13, $14, $15,
  $16, $17, $18, $19, $20, $21,
  $22, $23, $24, $25, $26
);

-- name: InsertTransferRecord :exec
INSERT INTO expenses.expenses(
  id, org_id, type, record_status, posted_at, title, notes,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, extras, account_id, to_money_account_id, uploader_subject
) VALUES (
  $1, $2, 'transfer', 'posted', now(), $3, $4,
  'IRR', 'toman', $5, $6,
  $7, $8, $9, $10, $11
);
