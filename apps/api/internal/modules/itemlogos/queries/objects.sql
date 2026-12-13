-- name: EnsureItemLogoObject :exec
INSERT INTO itemlogos.objects (org_id, slug)
VALUES ($1, $2) ON CONFLICT (org_id, slug) DO NOTHING;

-- name: LockItemLogoObject :one
SELECT object_key FROM itemlogos.objects WHERE org_id = $1 AND slug = $2 FOR UPDATE;

-- name: GetItemLogoObject :one
SELECT object_key FROM itemlogos.objects WHERE org_id = $1 AND slug = $2;

-- name: SetItemLogoObject :exec
UPDATE itemlogos.objects SET object_key = $3, updated_at = now()
WHERE org_id = $1 AND slug = $2;

-- name: ListItemLogoObjects :many
SELECT slug, object_key FROM itemlogos.objects
WHERE org_id = $1 ORDER BY slug;
