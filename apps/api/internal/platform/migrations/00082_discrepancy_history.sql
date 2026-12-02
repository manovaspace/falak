-- +goose Up
-- Append-only discrepancy history table recording creation, assignee/role
-- changes, due-date changes, resolution, dismissal, and auto-closing with
-- actor and timestamp (Decision 11; manovaspace/falak#570).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on discrepancies.discrepancies briefly while
-- creating the foreign key as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancies NO FORCE ROW LEVEL SECURITY;

CREATE TABLE IF NOT EXISTS discrepancies.discrepancy_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  seq bigint GENERATED ALWAYS AS IDENTITY,
  org_id uuid NOT NULL,
  discrepancy_id uuid NOT NULL,
  event_kind text NOT NULL CHECK (event_kind IN (
    'opened',
    'reassigned',
    'due_on_changed',
    'resolved',
    'dismissed',
    'auto_closed'
  )),
  actor_subject text,
  previous_assigned_role text,
  new_assigned_role text,
  previous_assignee_subject text,
  new_assignee_subject text,
  previous_due_on date,
  new_due_on date,
  resolution_kind text,
  note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT discrepancy_history_org_discrepancy_fkey FOREIGN KEY (org_id, discrepancy_id)
    REFERENCES discrepancies.discrepancies (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancies FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancy_history_org_disc_created_idx
  ON discrepancies.discrepancy_history (org_id, discrepancy_id, created_at ASC, seq ASC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION discrepancies.discrepancy_history_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'discrepancies.discrepancy_history is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS discrepancy_history_append_only ON discrepancies.discrepancy_history;
CREATE TRIGGER discrepancy_history_append_only
  BEFORE UPDATE OR DELETE ON discrepancies.discrepancy_history
  FOR EACH ROW EXECUTE FUNCTION discrepancies.discrepancy_history_append_only();

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancy_history ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancy_history FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancy_history;
CREATE POLICY tenant_isolation ON discrepancies.discrepancy_history
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants: discrepancy_history is SELECT, INSERT only (append-only).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping discrepancy_history grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA discrepancies TO %I', app_role);
  EXECUTE format('REVOKE ALL ON discrepancies.discrepancy_history FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON discrepancies.discrepancy_history TO %I', app_role);
  EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA discrepancies TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA discrepancies GRANT USAGE, SELECT ON SEQUENCES TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON discrepancies.discrepancy_history FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA discrepancies FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS discrepancy_history_append_only ON discrepancies.discrepancy_history;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS discrepancies.discrepancy_history_append_only();

DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancy_history;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS discrepancies.discrepancy_history_org_disc_created_idx;

-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS discrepancies.discrepancy_history;
