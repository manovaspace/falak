-- name: ListStorageItemLogoSlugs :many
SELECT DISTINCT image_slug FROM inventory.items
WHERE org_id = $1 AND image_slug IS NOT NULL AND image_slug <> ''
ORDER BY image_slug;
