-- Static draft queries used by store_drafts.go. Every query is scoped by org_id.
-- Optional filters are flag- or NULL-gated, so the list and count stay static too.
-- The dynamic UPDATE builder stays in Go; these cover the reads, list and count,
-- row locks, writes, audit and tombstone statements.

-- name: GetDraftRow :one
-- Nullable columns are read raw so sqlc keeps them nullable; the account display name
-- and the first-attachment fields are built in Go (see draftFromRow).
SELECT r.id, r.record_status, r.title, r.category_id, c.name_fa, c.name_en,
  r.currency_code, r.denomination_code, r.entered_amount, r.amount_minor_units,
  r.quantity, r.quantity_unit, r.notes, r.purchase_at, r.due_on, r.account_id,
  pa.holder_name, pa.bank_name, pa.label,
  r.provider_id, rc.name AS provider_name, r.site_id,
  r.draft_paid_amount, r.draft_payment_method, r.draft_paid_at, r.draft_paid_all,
  r.draft_step, r.uploader_subject, ''::text AS uploader_name,
  COALESCE(first_att.original_filename, '')::text AS first_filename,
  COALESCE(first_att.media_type, '')::text AS first_media_type,
  COALESCE(first_att.size_bytes, 0)::bigint AS first_size_bytes,
  COALESCE(first_att.object_key, '')::text AS first_object_key,
  r.extras, r.created_at, r.updated_at, att.attachment_count, att.has_receipt,
  COALESCE(r.source_module, '')::text AS source_module, r.type
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id
LEFT JOIN expenses.providers rc ON rc.org_id=r.org_id AND rc.id=r.provider_id
LEFT JOIN LATERAL (
  SELECT COUNT(*)::int AS attachment_count,
    COUNT(*) FILTER (WHERE a.kind = 'receipt') > 0 AS has_receipt
  FROM expenses.attachments a
  WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN LATERAL (
  SELECT a.original_filename, a.media_type, a.size_bytes, a.object_key
  FROM expenses.attachments a
  WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
) first_att ON TRUE
WHERE r.org_id = sqlc.arg(org_id)
  AND r.id = sqlc.arg(id)
  AND r.record_status = 'draft'
  AND (r.type = 'out' OR (sqlc.arg(include_asset_sale)::boolean AND r.type = 'in' AND r.source_type = 'asset_disposal'));

-- name: CountDrafts :one
-- Filters are flag-gated, so one static query covers every list combination. The
-- site scope is restrictive only when restrict_sites is true; an empty CSV then
-- matches no draft unless the owner clause admits it.
SELECT count(*)
FROM expenses.expenses r
WHERE r.org_id = sqlc.arg(org_id)
  AND r.record_status = 'draft'
  AND ((NOT sqlc.arg(asset_sale)::boolean AND r.type = 'out')
       OR (sqlc.arg(asset_sale)::boolean AND r.type = 'in' AND r.source_type = 'asset_disposal'))
  AND (NOT sqlc.arg(author_only)::boolean OR r.uploader_subject = sqlc.arg(author)::text)
  AND (NOT sqlc.arg(stale_only)::boolean OR r.created_at < now() - interval '30 days')
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
       OR (sqlc.arg(owner_scope)::boolean
           AND r.uploader_subject = sqlc.arg(owner_subject)::text
           AND (sqlc.arg(own_all_sites)::boolean
                OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[]))));

-- name: ListDrafts :many
-- Same row shape and filters as CountDrafts. The first-attachment fields and the
-- account display name are built in Go (see draftFromRow), as for GetDraftRow.
SELECT r.id, r.record_status, r.title, r.category_id, c.name_fa, c.name_en,
  r.currency_code, r.denomination_code, r.entered_amount, r.amount_minor_units,
  r.quantity, r.quantity_unit, r.notes, r.purchase_at, r.due_on, r.account_id,
  pa.holder_name, pa.bank_name, pa.label,
  r.provider_id, rc.name AS provider_name, r.site_id,
  r.draft_paid_amount, r.draft_payment_method, r.draft_paid_at, r.draft_paid_all,
  r.draft_step, r.uploader_subject, ''::text AS uploader_name,
  COALESCE(first_att.original_filename, '')::text AS first_filename,
  COALESCE(first_att.media_type, '')::text AS first_media_type,
  COALESCE(first_att.size_bytes, 0)::bigint AS first_size_bytes,
  COALESCE(first_att.object_key, '')::text AS first_object_key,
  r.extras, r.created_at, r.updated_at, att.attachment_count, att.has_receipt,
  COALESCE(r.source_module, '')::text AS source_module, r.type
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id
LEFT JOIN expenses.providers rc ON rc.org_id=r.org_id AND rc.id=r.provider_id
LEFT JOIN LATERAL (
  SELECT COUNT(*)::int AS attachment_count,
    COUNT(*) FILTER (WHERE a.kind = 'receipt') > 0 AS has_receipt
  FROM expenses.attachments a
  WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN LATERAL (
  SELECT a.original_filename, a.media_type, a.size_bytes, a.object_key
  FROM expenses.attachments a
  WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
) first_att ON TRUE
WHERE r.org_id = sqlc.arg(org_id)
  AND r.record_status = 'draft'
  AND ((NOT sqlc.arg(asset_sale)::boolean AND r.type = 'out')
       OR (sqlc.arg(asset_sale)::boolean AND r.type = 'in' AND r.source_type = 'asset_disposal'))
  AND (NOT sqlc.arg(author_only)::boolean OR r.uploader_subject = sqlc.arg(author)::text)
  AND (NOT sqlc.arg(stale_only)::boolean OR r.created_at < now() - interval '30 days')
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
       OR (sqlc.arg(owner_scope)::boolean
           AND r.uploader_subject = sqlc.arg(owner_subject)::text
           AND (sqlc.arg(own_all_sites)::boolean
                OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[]))))
ORDER BY r.updated_at DESC, r.created_at DESC, r.id DESC
LIMIT sqlc.arg(page_size)::bigint OFFSET sqlc.arg(page_offset)::bigint;

-- name: LockDraftUploader :one
SELECT uploader_subject FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND record_status = 'draft' AND type = 'out'
FOR UPDATE;

-- name: LockPostableExpense :one
SELECT record_status, type, uploader_subject, COALESCE(source_type, '')::text AS source_type
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: LockDeletableDraft :one
SELECT title, category_id, entered_amount,
  uploader_subject, created_at, updated_at, type, COALESCE(source_type, '')::text AS source_type, source_id
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND record_status = 'draft'
  AND (type = 'out' OR (type = 'in' AND source_type = 'asset_disposal'))
FOR UPDATE;

-- name: GetDraftFirstFilename :one
SELECT original_filename FROM expenses.attachments
WHERE org_id = sqlc.arg(org_id) AND owner_type = 'entry' AND owner_id = sqlc.arg(owner_id) AND removed_at IS NULL
ORDER BY position ASC, created_at ASC, id ASC
LIMIT 1;

-- name: InsertDraftExpense :execrows
INSERT INTO expenses.expenses(
  id, org_id, type, record_status, posted_at, title, category_id, currency_code, denomination_code,
  entered_amount, amount_minor_units, quantity, quantity_unit, notes, purchase_at, due_on,
  account_id, provider_id, counterparty_party_id, site_id, draft_paid_amount, draft_payment_method, draft_paid_at, draft_paid_all, draft_step,
  uploader_subject, extras, source_module, source_type, source_id, source_version
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(type), 'draft', NULL, sqlc.narg(title), sqlc.narg(category_id), 'IRR', 'toman',
  sqlc.narg(entered_amount), sqlc.narg(amount_minor_units), sqlc.narg(quantity), sqlc.narg(quantity_unit), sqlc.narg(notes), sqlc.narg(purchase_at), sqlc.narg(due_on),
  sqlc.narg(account_id), sqlc.narg(provider_id), sqlc.narg(counterparty_party_id), sqlc.narg(site_id), sqlc.narg(paid_amount), sqlc.narg(payment_method), sqlc.narg(paid_at), sqlc.arg(paid_all), sqlc.arg(step),
  sqlc.arg(uploader_subject), sqlc.arg(extras), sqlc.narg(source_module), sqlc.narg(source_type), sqlc.narg(source_id), sqlc.narg(source_version)
)
ON CONFLICT (org_id, source_id) WHERE source_type = 'asset_disposal' DO NOTHING;

-- name: PostDraftExpense :exec
UPDATE expenses.expenses SET
  record_status = 'posted',
  posted_at = now(),
  version = 1,
  title = sqlc.narg(title),
  category_id = sqlc.arg(category_id),
  entered_amount = sqlc.narg(entered_amount),
  amount_minor_units = sqlc.narg(amount_minor_units),
  quantity = sqlc.narg(quantity),
  quantity_unit = sqlc.narg(quantity_unit),
  notes = sqlc.narg(notes),
  purchase_at = sqlc.narg(purchase_at),
  due_on = sqlc.narg(due_on),
  account_id = sqlc.narg(account_id),
  provider_id = sqlc.narg(provider_id),
  counterparty_party_id = sqlc.narg(counterparty_party_id),
  site_id = sqlc.narg(site_id),
  extras = sqlc.arg(extras),
  creation_key = sqlc.narg(creation_key),
  creation_hash = sqlc.narg(creation_hash),
  draft_paid_amount = NULL,
  draft_payment_method = NULL,
  draft_paid_at = NULL,
  draft_paid_all = false,
  draft_step = 0,
  updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND record_status = 'draft' AND (type = 'out' OR source_type = 'asset_disposal');

-- name: InsertDraftDeletedAudit :exec
INSERT INTO expenses.expense_audit(org_id, actor_subject, action, target_type, target_id, before)
VALUES (sqlc.arg(org_id), sqlc.arg(actor_subject), 'draft.deleted', 'expense_draft', sqlc.arg(target_id), sqlc.arg(before)::jsonb);

-- name: InsertAssetDisposalTombstone :exec
INSERT INTO expenses.asset_disposal_tombstones(org_id, source_id, deleted_by)
VALUES (sqlc.arg(org_id), sqlc.arg(source_id), sqlc.arg(deleted_by))
ON CONFLICT (org_id, source_id) DO NOTHING;

-- name: DeleteDraftExpense :exec
DELETE FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND record_status = 'draft'
  AND (type = 'out' OR (type = 'in' AND source_type = 'asset_disposal'));
