-- name: InsertAssetCount :one
INSERT INTO assets.asset_counts (id, org_id, site_id, opened_by)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(site_id), sqlc.arg(opened_by))
RETURNING id, org_id, site_id, status, opened_by, opened_at, closed_by, closed_at, created_at, updated_at;

-- name: GetAssetCount :one
SELECT id, org_id, site_id, status, opened_by, opened_at, closed_by, closed_at, created_at, updated_at
FROM assets.asset_counts
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);

-- name: GetAssetCountForUpdate :one
SELECT id, org_id, site_id, status, opened_by, opened_at, closed_by, closed_at, created_at, updated_at
FROM assets.asset_counts
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
FOR UPDATE;

-- name: ListAssetCounts :many
SELECT id, org_id, site_id, status, opened_by, opened_at, closed_by, closed_at, created_at, updated_at
FROM assets.asset_counts
WHERE org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
ORDER BY opened_at DESC, id DESC
LIMIT 200;

-- name: CloseAssetCount :exec
UPDATE assets.asset_counts
SET status = 'closed', closed_by = sqlc.arg(closed_by), closed_at = now(), updated_at = now()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND status = 'open';

-- name: InsertMissingCountLines :execrows
INSERT INTO assets.asset_count_lines (id, org_id, count_id, asset_id, result, recorded_by)
SELECT gen_random_uuid(), a.org_id, sqlc.arg(count_id), a.id, 'missing', sqlc.arg(recorded_by)
FROM assets.assets a
WHERE a.org_id = sqlc.arg(org_id)
  AND a.site_id = sqlc.arg(site_id)
  AND a.status IN ('in_service', 'idle', 'in_repair')
  AND NOT EXISTS (
    SELECT 1 FROM assets.asset_count_lines l
    WHERE l.org_id = a.org_id AND l.count_id = sqlc.arg(count_id) AND l.asset_id = a.id
  );

-- name: UpsertAssetCountLine :one
INSERT INTO assets.asset_count_lines (id, org_id, count_id, asset_id, result, note, found_location_label, recorded_by)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(count_id), sqlc.arg(asset_id), sqlc.arg(result), sqlc.narg(note), sqlc.narg(found_location_label), sqlc.arg(recorded_by))
ON CONFLICT (org_id, count_id, asset_id) DO UPDATE
SET result = EXCLUDED.result,
    note = EXCLUDED.note,
    found_location_label = EXCLUDED.found_location_label,
    recorded_by = EXCLUDED.recorded_by,
    recorded_at = now(),
    updated_at = now()
RETURNING id, org_id, count_id, asset_id, result, note, found_location_label, recorded_by, recorded_at, created_at, updated_at;

-- name: ListAssetCountLines :many
SELECT id, org_id, count_id, asset_id, result, note, found_location_label, recorded_by, recorded_at, created_at, updated_at
FROM assets.asset_count_lines
WHERE org_id = sqlc.arg(org_id) AND count_id = sqlc.arg(count_id)
ORDER BY recorded_at ASC, id ASC;

-- name: GetAssetCountLine :one
SELECT id, org_id, count_id, asset_id, result, note, found_location_label, recorded_by, recorded_at, created_at, updated_at
FROM assets.asset_count_lines
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);
