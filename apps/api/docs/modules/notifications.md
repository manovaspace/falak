# Notifications module

`internal/modules/notifications` owns per-organization, per-subject in-app
notifications and the authenticated member inbox API
(issue `manovaspace/falak#528`).

## Ownership

- Schema `notifications` holds one tenant-isolated table under forced row-level
  security (`app.org_id`):
  - `notifications.notifications`: `id`, `org_id`, `recipient_subject`,
    `kind`, `title_key`, `params` (`jsonb`), optional `link_module` / `link_type` /
    `link_id` (`refs.Ref`), optional `dedup_key`, `read_at`, and `created_at`.
- Unique partial index `notifications_org_recipient_dedup_uq` on
  `(org_id, recipient_subject, dedup_key) WHERE dedup_key IS NOT NULL` makes
  recurring notifications (such as daily overdue discrepancy alerts) strictly
  idempotent per organization, recipient, and dedup key.
- `notifications` is core infrastructure (not gated on a module entitlement).
  Routes authenticate via `Authenticator.Middleware("")` and isolate rows by
  both `org_id` (RLS + explicit `WHERE`) and `recipient_subject = identity.Subject(c)`.

## Ports & Boundaries (ADR-052)

- Other modules never query `notifications.*` SQL directly; they call
  `notifications.Port` (`Notify`), passing `database.WithTx(ctx, tx)` when
  emitting inside a caller transaction so rollbacks leave no phantom
  notifications.
- `notifications` never queries another module's tables directly.

## API Routes

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/me/notifications` | Member | Paginated list (`read_at IS NULL` first, then `created_at DESC`) plus `unread_count`; optional `?unread=true\|false` |
| `GET` | `/api/v1/me/notifications/unread-count` | Member | Current unread notification count for the authenticated subject |
| `POST` | `/api/v1/me/notifications/:id/read` | Member | Mark one notification owned by caller in current org as read (`404` otherwise) |
| `POST` | `/api/v1/me/notifications/read-all` | Member | Mark all unread notifications for caller in current org as read |
