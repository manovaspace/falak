-- name: ListExpenseStorageObjects :many
SELECT id, object_key, original_filename, media_type, size_bytes, sha256
FROM expenses.attachments
WHERE org_id = $1
ORDER BY object_key;
