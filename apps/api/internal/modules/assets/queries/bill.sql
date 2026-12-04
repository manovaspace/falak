-- Bill-driven assets (manovaspace/falak#624): drafts, links, bill-line tombstones,
-- reminders and the server code counter. Transaction control (SAVEPOINT) stays in Go.

-- name: CountVoidedBillLine :one
SELECT count(*) FROM assets.voided_bill_lines
WHERE org_id = sqlc.arg(org_id) AND line_id = sqlc.arg(line_id);

-- name: TombstoneBillLine :exec
INSERT INTO assets.voided_bill_lines (org_id, line_id, expense_id)
VALUES (sqlc.arg(org_id), sqlc.arg(line_id), sqlc.arg(expense_id))
ON CONFLICT (org_id, line_id) DO NOTHING;

-- name: UnlinkOpenDraftsForBillLines :exec
UPDATE assets.asset_drafts
SET status = 'unlinked', decided_at = now(), version = version + 1, updated_at = now()
WHERE org_id = sqlc.arg(org_id)
  AND source_line_id = ANY(string_to_array(NULLIF(sqlc.arg(line_ids_csv)::text, ''), ',')::uuid[])
  AND status = 'open';

-- name: UnlinkLinksForBillLines :many
UPDATE assets.links
SET unlinked_at = now(), unlinked_reason = 'bill voided'
WHERE org_id = sqlc.arg(org_id)
  AND remote_line_id = ANY(string_to_array(NULLIF(sqlc.arg(line_ids_csv)::text, ''), ',')::uuid[])
  AND unlinked_at IS NULL
RETURNING asset_id, relation, remote_line_id;

-- name: InsertAssetDraft :exec
INSERT INTO assets.asset_drafts
  (id, org_id, source_expense_id, source_line_id, unit_index, site_id, description, quantity, split,
   cost_minor_units, currency_code, acquired_on, seller_party_id)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(source_expense_id), sqlc.arg(source_line_id),
        sqlc.arg(unit_index), sqlc.arg(site_id), sqlc.arg(description), sqlc.arg(quantity), sqlc.arg(split),
        sqlc.arg(cost_minor_units), sqlc.arg(currency_code), sqlc.arg(acquired_on), sqlc.narg(seller_party_id))
ON CONFLICT DO NOTHING;

-- name: InsertAssetLink :execrows
INSERT INTO assets.links
  (org_id, asset_id, relation, remote_module, remote_type, remote_expense_id, remote_line_id,
   amount_minor_units, currency_code, occurred_on, party_id)
VALUES (sqlc.arg(org_id), sqlc.arg(asset_id), sqlc.arg(relation), 'finance', 'expense_line',
        sqlc.arg(remote_expense_id), sqlc.arg(remote_line_id), sqlc.arg(amount_minor_units),
        sqlc.arg(currency_code), sqlc.arg(occurred_on), sqlc.narg(party_id))
ON CONFLICT (org_id, relation, asset_id, remote_line_id) WHERE unlinked_at IS NULL DO NOTHING;

-- name: InsertBillAssetEvent :exec
INSERT INTO assets.asset_events
  (id, org_id, asset_id, kind, occurred_at, actor_subject, amount_minor_units, party_id,
   source_module, source_type, source_id)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(asset_id), sqlc.arg(kind), sqlc.arg(occurred_at),
        sqlc.arg(actor_subject), sqlc.narg(amount_minor_units), sqlc.narg(party_id),
        sqlc.arg(source_module), sqlc.arg(source_type), sqlc.arg(source_id));

-- name: RecomputeAssetImprovementCost :exec
UPDATE assets.assets a SET
  cost_minor_units = CASE
    WHEN a.cost_minor_units IS NULL AND x.total = 0 THEN NULL
    ELSE COALESCE(a.cost_minor_units - a.improvement_minor_units, 0) + x.total
  END,
  improvement_minor_units = x.total,
  version = CASE WHEN a.improvement_minor_units IS DISTINCT FROM x.total THEN a.version + 1 ELSE a.version END,
  updated_at = now()
FROM (
  SELECT COALESCE(sum(amount_minor_units), 0)::bigint AS total
  FROM assets.links
  WHERE org_id = sqlc.arg(org_id) AND asset_id = sqlc.arg(asset_id)
    AND relation = 'improves' AND unlinked_at IS NULL
) x
WHERE a.org_id = sqlc.arg(org_id) AND a.id = sqlc.arg(asset_id);

-- name: NextAssetCodeNumber :one
INSERT INTO assets.code_counters (org_id, next_value)
VALUES (sqlc.arg(org_id), 2)
ON CONFLICT (org_id) DO UPDATE SET next_value = assets.code_counters.next_value + 1, updated_at = now()
RETURNING (next_value - 1)::bigint AS code_number;

-- name: ListOpenAssetDrafts :many
SELECT id, source_expense_id, source_line_id, unit_index, site_id, description,
       quantity, split, cost_minor_units, currency_code, acquired_on::text AS acquired_on,
       seller_party_id, status, asset_id, version, created_at
FROM assets.asset_drafts
WHERE org_id = sqlc.arg(org_id) AND status = 'open'
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
ORDER BY created_at, unit_index, id;

-- name: GetAssetDraft :one
SELECT id, source_expense_id, source_line_id, unit_index, site_id, description,
       quantity, split, cost_minor_units, currency_code, acquired_on::text AS acquired_on,
       seller_party_id, status, asset_id, version, created_at
FROM assets.asset_drafts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: LockAssetDraft :one
SELECT id, source_expense_id, source_line_id, unit_index, site_id, description,
       quantity, split, cost_minor_units, currency_code, acquired_on::text AS acquired_on,
       seller_party_id, status, asset_id, version, created_at
FROM assets.asset_drafts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: LockAssetDraftStatus :one
SELECT status FROM assets.asset_drafts
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: MarkAssetDraftCompleted :exec
UPDATE assets.asset_drafts
SET status = 'completed', asset_id = sqlc.arg(asset_id), completed_by = sqlc.arg(completed_by),
    decided_at = now(), version = version + 1, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: MarkAssetDraftDismissed :exec
UPDATE assets.asset_drafts
SET status = 'dismissed', completed_by = sqlc.arg(completed_by),
    decided_at = now(), version = version + 1, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: ListAssetBillLinks :many
SELECT id, asset_id, relation, remote_expense_id, remote_line_id, amount_minor_units, currency_code,
       occurred_on::text AS occurred_on, party_id, created_at, unlinked_at, unlinked_reason
FROM assets.links
WHERE org_id = sqlc.arg(org_id) AND asset_id = sqlc.arg(asset_id)
ORDER BY occurred_on DESC, created_at DESC, id;

-- name: ListAssetReminderCandidates :many
SELECT a.id, a.code, a.name, a.site_id,
       a.warranty_until, a.acquired_on::text AS acquired_on,
       c.service_interval_days,
       svc.last_at AS last_service_at
FROM assets.assets a
JOIN assets.asset_classes c ON c.org_id = a.org_id AND c.id = a.class_id
LEFT JOIN LATERAL (
  SELECT max(e.occurred_at) AS last_at FROM assets.asset_events e
  WHERE e.org_id = a.org_id AND e.asset_id = a.id AND e.kind IN ('serviced', 'repaired')
) svc ON true
WHERE a.org_id = sqlc.arg(org_id)
  AND a.status IN ('in_service', 'in_repair', 'idle')
  AND (NOT sqlc.arg(restrict_sites)::boolean
       OR a.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]));

-- name: LockAssetsForUpdate :many
SELECT id FROM assets.assets
WHERE org_id = sqlc.arg(org_id)
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(asset_ids_csv)::text, ''), ',')::uuid[])
ORDER BY id
FOR UPDATE;

-- name: LockAssetsLinkedToBillLines :many
SELECT a.id FROM assets.assets a
WHERE a.org_id = sqlc.arg(org_id)
  AND a.id IN (
    SELECT l.asset_id FROM assets.links l
    WHERE l.org_id = sqlc.arg(org_id)
      AND l.remote_line_id = ANY(string_to_array(NULLIF(sqlc.arg(line_ids_csv)::text, ''), ',')::uuid[])
      AND l.unlinked_at IS NULL)
ORDER BY a.id
FOR UPDATE OF a;
