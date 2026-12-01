-- name: InsertNotificationIdempotent :execrows
INSERT INTO notifications.notifications (
    id, org_id, recipient_subject, kind, title_key, params,
    link_module, link_type, link_id, dedup_key
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10
)
ON CONFLICT (org_id, recipient_subject, dedup_key) WHERE dedup_key IS NOT NULL
DO NOTHING;

-- name: ListNotifications :many
SELECT id, org_id, recipient_subject, kind, title_key, params,
       link_module, link_type, link_id, dedup_key, read_at, created_at
FROM notifications.notifications
WHERE org_id = $1
  AND recipient_subject = $2
  AND (NOT sqlc.arg(unread_only)::boolean OR read_at IS NULL)
ORDER BY (read_at IS NULL) DESC, created_at DESC, id DESC
LIMIT $3 OFFSET $4;

-- name: CountNotifications :one
SELECT COUNT(*) FILTER (WHERE NOT sqlc.arg(unread_only)::boolean OR read_at IS NULL)::int AS total,
       COUNT(*) FILTER (WHERE read_at IS NULL)::int AS unread_count
FROM notifications.notifications
WHERE org_id = $1
  AND recipient_subject = $2;

-- name: CountUnreadNotifications :one
SELECT COUNT(*)::int AS unread_count
FROM notifications.notifications
WHERE org_id = $1
  AND recipient_subject = $2
  AND read_at IS NULL;

-- name: MarkNotificationRead :one
UPDATE notifications.notifications
SET read_at = COALESCE(read_at, now())
WHERE org_id = $1
  AND recipient_subject = $2
  AND id = $3
RETURNING id, org_id, recipient_subject, kind, title_key, params,
          link_module, link_type, link_id, dedup_key, read_at, created_at;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications.notifications
SET read_at = now()
WHERE org_id = $1
  AND recipient_subject = $2
  AND read_at IS NULL;
