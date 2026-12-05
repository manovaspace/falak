-- name: InsertImportBatch :one
INSERT INTO imports.batches (id, org_id, scope_kind, site_id, account_id, source_key, period_start, period_end, idempotency_key, created_by)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(scope_kind), sqlc.narg(site_id), sqlc.narg(account_id), sqlc.arg(source_key), sqlc.arg(period_start), sqlc.arg(period_end), sqlc.arg(idempotency_key), sqlc.arg(created_by))
ON CONFLICT (org_id, idempotency_key) DO NOTHING
RETURNING id, org_id, scope_kind, site_id, account_id, source_key, period_start, period_end, idempotency_key, status, created_by, created_at, updated_at;

-- name: GetImportBatchByKey :one
SELECT b.id, b.org_id, b.scope_kind, b.site_id, b.account_id, b.source_key, b.period_start, b.period_end, b.idempotency_key, b.status, b.created_by, b.created_at, b.updated_at,
       (SELECT count(*) FROM imports.staged_lines l WHERE l.org_id = b.org_id AND l.batch_id = b.id)::bigint AS line_count
FROM imports.batches b
WHERE b.org_id = sqlc.arg(org_id) AND b.idempotency_key = sqlc.arg(idempotency_key);

-- name: GetImportBatch :one
SELECT b.id, b.org_id, b.scope_kind, b.site_id, b.account_id, b.source_key, b.period_start, b.period_end, b.idempotency_key, b.status, b.created_by, b.created_at, b.updated_at,
       (SELECT count(*) FROM imports.staged_lines l WHERE l.org_id = b.org_id AND l.batch_id = b.id)::bigint AS line_count
FROM imports.batches b
WHERE b.org_id = sqlc.arg(org_id) AND b.id = sqlc.arg(id);

-- name: ListImportBatches :many
SELECT b.id, b.org_id, b.scope_kind, b.site_id, b.account_id, b.source_key, b.period_start, b.period_end, b.idempotency_key, b.status, b.created_by, b.created_at, b.updated_at,
       (SELECT count(*) FROM imports.staged_lines l WHERE l.org_id = b.org_id AND l.batch_id = b.id)::bigint AS line_count
FROM imports.batches b
WHERE b.org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR b.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.narg(site_id)::uuid IS NULL OR b.site_id = sqlc.narg(site_id)::uuid)
ORDER BY b.created_at DESC, b.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountImportBatches :one
SELECT count(*)::bigint
FROM imports.batches b
WHERE b.org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR b.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.narg(site_id)::uuid IS NULL OR b.site_id = sqlc.narg(site_id)::uuid);

-- name: InsertStagedLine :one
INSERT INTO imports.staged_lines (id, org_id, batch_id, source_key, external_id, line_no, raw_values, mapping_result, suggested_match)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(batch_id), sqlc.arg(source_key), sqlc.arg(external_id), sqlc.arg(line_no), sqlc.arg(raw_values), sqlc.arg(mapping_result), sqlc.arg(suggested_match))
ON CONFLICT (org_id, source_key, external_id) DO NOTHING
RETURNING id;

-- name: ListStagedLines :many
SELECT id, org_id, batch_id, source_key, external_id, line_no, raw_values, mapping_result, suggested_match, review_state, matched_record_id, reviewed_by, reviewed_at, created_at
FROM imports.staged_lines
WHERE org_id = sqlc.arg(org_id) AND batch_id = sqlc.arg(batch_id)
ORDER BY line_no ASC, id ASC;

-- name: GetStagedLineForUpdate :one
SELECT id, org_id, batch_id, source_key, external_id, line_no, raw_values, mapping_result, suggested_match, review_state, matched_record_id, reviewed_by, reviewed_at, created_at
FROM imports.staged_lines
WHERE org_id = sqlc.arg(org_id) AND batch_id = sqlc.arg(batch_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: UpdateStagedLineReview :one
UPDATE imports.staged_lines
SET review_state = sqlc.arg(review_state),
    matched_record_id = sqlc.narg(matched_record_id),
    reviewed_by = sqlc.arg(reviewed_by),
    reviewed_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id)
RETURNING id, org_id, batch_id, source_key, external_id, line_no, raw_values, mapping_result, suggested_match, review_state, matched_record_id, reviewed_by, reviewed_at, created_at;

-- name: RefreshImportBatchStatus :exec
UPDATE imports.batches b
SET status = CASE
      WHEN EXISTS (SELECT 1 FROM imports.staged_lines l WHERE l.org_id = b.org_id AND l.batch_id = b.id AND l.review_state = 'pending') THEN 'staged'
      ELSE 'reviewed'
    END,
    updated_at = now()
WHERE b.org_id = sqlc.arg(org_id) AND b.id = sqlc.arg(batch_id);
