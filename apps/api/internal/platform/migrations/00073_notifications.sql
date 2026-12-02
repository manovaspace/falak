-- +goose Up
-- Core in-app notifications schema (manovaspace/falak#528):
--   * notifications.notifications: per-organization, per-recipient-subject
--     in-app notifications with optional link ref and idempotent dedup_key.
--   * Forced tenant_isolation RLS and falak.app_role grants.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS notifications;

CREATE TABLE IF NOT EXISTS notifications.notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  recipient_subject text NOT NULL CHECK (char_length(btrim(recipient_subject)) > 0),
  kind text NOT NULL CHECK (char_length(btrim(kind)) BETWEEN 1 AND 64),
  title_key text NOT NULL CHECK (char_length(btrim(title_key)) BETWEEN 1 AND 128),
  params jsonb NOT NULL DEFAULT '{}'::jsonb,
  link_module text,
  link_type text,
  link_id uuid,
  dedup_key text,
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS notifications_org_recipient_dedup_uq
  ON notifications.notifications (org_id, recipient_subject, dedup_key)
  WHERE dedup_key IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS notifications_org_recipient_read_created_idx
  ON notifications.notifications (org_id, recipient_subject, read_at NULLS FIRST, created_at DESC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS notifications_org_recipient_created_idx
  ON notifications.notifications (org_id, recipient_subject, created_at DESC);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE notifications.notifications ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE notifications.notifications FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON notifications.notifications;
CREATE POLICY tenant_isolation ON notifications.notifications
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping notifications grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA notifications TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA notifications TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA notifications GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP POLICY IF EXISTS tenant_isolation ON notifications.notifications;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS notifications.notifications_org_recipient_created_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS notifications.notifications_org_recipient_read_created_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS notifications.notifications_org_recipient_dedup_uq;

-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS notifications.notifications;

DROP SCHEMA IF EXISTS notifications;
