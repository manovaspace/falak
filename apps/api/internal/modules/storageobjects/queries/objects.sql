-- name: EnsureStorageAccount :exec
INSERT INTO storageobjects.org_accounts (org_id) VALUES ($1) ON CONFLICT (org_id) DO NOTHING;

-- name: LockStorageAccount :one
SELECT * FROM storageobjects.org_accounts WHERE org_id = $1 FOR UPDATE;

-- name: GetStorageAccount :one
SELECT * FROM storageobjects.org_accounts WHERE org_id = $1;

-- name: InitializeStorageAccount :exec
UPDATE storageobjects.org_accounts SET backfill_version = $2, backfilled_at = now() WHERE org_id = $1;

-- name: GetStorageOperation :one
SELECT * FROM storageobjects.objects WHERE org_id = $1 AND operation_id = $2;

-- name: LockStorageObject :one
SELECT * FROM storageobjects.objects WHERE org_id = $1 AND id = $2 FOR UPDATE;

-- name: LockStorageObjectByKey :one
SELECT * FROM storageobjects.objects WHERE org_id = $1 AND object_key = $2 FOR UPDATE;

-- name: InsertStorageObject :one
INSERT INTO storageobjects.objects (
    id, org_id, object_key, operation_id, input_fingerprint, source_module, resource_type, resource_id,
    filename, media_type, size_bytes, sha256, normalizer_version, state, retained, attempt_token
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: StartStorageUpload :execrows
UPDATE storageobjects.objects SET state = 'uploading', updated_at = now()
WHERE org_id = $1 AND id = $2 AND attempt_token = $3 AND state = 'reserved';

-- name: FinishStorageUpload :execrows
UPDATE storageobjects.objects SET state = 'uploaded', updated_at = now()
WHERE org_id = $1 AND id = $2 AND attempt_token = $3 AND state = 'uploading';

-- name: QuarantineStorageUpload :execrows
UPDATE storageobjects.objects SET state = 'quarantined', updated_at = now()
WHERE org_id = $1 AND id = $2 AND attempt_token = $3 AND state = 'uploading';

-- name: RetainStorageObject :exec
UPDATE storageobjects.objects SET state = 'retained', retained = true, updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: RetireStorageObject :exec
UPDATE storageobjects.objects SET state = 'pending_delete', delete_after = now(), updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: CancelStorageReservation :execrows
UPDATE storageobjects.objects SET state = 'deleted', updated_at = now()
WHERE org_id = $1 AND id = $2 AND attempt_token = $3 AND state = 'reserved';

-- name: LookupStorageObject :one
SELECT * FROM storageobjects.objects WHERE org_id = $1 AND object_key = $2;

-- name: ListStorageObjects :many
SELECT * FROM storageobjects.objects
WHERE org_id = sqlc.arg(org_id) AND id > sqlc.arg(after_id)::uuid
ORDER BY id LIMIT sqlc.arg(page_size)::integer;

-- name: StorageRetainedUsage :one
SELECT coalesce(sum(size_bytes), 0)::bigint FROM storageobjects.objects
WHERE org_id = $1 AND retained AND state <> 'deleted';

-- name: StorageCapacityUsage :one
SELECT coalesce(sum(size_bytes), 0)::bigint FROM storageobjects.objects
WHERE org_id = $1 AND state <> 'deleted';

-- name: ClaimStorageDeletion :one
WITH candidate AS (
    SELECT id FROM storageobjects.objects
    WHERE org_id = $1 AND state = 'pending_delete' AND delete_after <= now()
    ORDER BY delete_after, id LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE storageobjects.objects AS object
SET delete_claim = sqlc.arg(claim)::uuid, delete_after = now() + interval '5 minutes',
    delete_attempts = delete_attempts + 1, updated_at = now()
FROM candidate WHERE object.org_id = $1 AND object.id = candidate.id RETURNING object.*;

-- name: FailStorageDeletion :exec
UPDATE storageobjects.objects SET delete_claim = NULL, delete_after = now() + interval '1 minute', updated_at = now()
WHERE org_id = $1 AND id = $2 AND delete_claim = $3 AND state = 'pending_delete';

-- name: CompleteStorageDeletion :exec
UPDATE storageobjects.objects SET state = 'deleted', delete_claim = NULL, updated_at = now()
WHERE org_id = $1 AND id = $2;
