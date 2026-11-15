-- +goose Up
-- Receipt version history. Every change to a receipt appends one row to
-- receipts.receipt_revisions, and the receipt carries version, equal to its
-- latest revision, so an edit can say which version it started from. Rows are
-- append-only: the runtime role may read and insert them and nothing else.
-- The pattern is shared by every module that keeps a history (see
-- apps/api/internal/platform/revisions).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Existing receipts start at version 1. Without revision rows, the first write
-- stores a baseline revision 1 in the same transaction (see the receipts module).
-- squawk-ignore adding-not-nullable-field -- the column has a constant default; PostgreSQL 11+ adds it without rewriting the table
ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 1;

-- The foreign key is declared inside CREATE TABLE on an empty new table, so no
-- existing receipt row is scanned or locked by it. Deleting a receipt is refused
-- while its history exists (no ON DELETE clause).
CREATE TABLE IF NOT EXISTS receipts.receipt_revisions (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  receipt_id uuid NOT NULL,
  revision integer NOT NULL CHECK (revision >= 1),
  parent_revision integer CHECK (parent_revision IS NULL OR parent_revision >= 1),
  restored_from integer,
  action text NOT NULL CHECK (action IN ('created','updated','restored','payment_recorded','payment_voided')),
  actor_subject text NOT NULL CHECK (char_length(actor_subject) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  snapshot jsonb NOT NULL,
  changes jsonb NOT NULL DEFAULT '[]'::jsonb,
  details jsonb,
  CONSTRAINT receipt_revisions_unique UNIQUE (org_id, receipt_id, revision),
  CONSTRAINT receipt_revisions_receipt_fkey FOREIGN KEY (org_id, receipt_id)
    REFERENCES receipts.receipts (org_id, id),
  CHECK ((action = 'restored') = (restored_from IS NOT NULL))
);

-- Same policy shape as the other receipts tables (00029, 00043).
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_revisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON receipts.receipt_revisions;
CREATE POLICY tenant_isolation ON receipts.receipt_revisions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Default privileges from 00030 and 00037 grant the runtime role every table
-- right on tables created in the receipts schema, so the append-only grant is
-- applied explicitly: REVOKE everything, then SELECT and INSERT only.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping receipt_revisions grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA receipts TO %I', app_role);
  EXECUTE format('REVOKE ALL ON receipts.receipt_revisions FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON receipts.receipt_revisions TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rolling back the migration discards the revision history it created
DROP TABLE IF EXISTS receipts.receipt_revisions;
-- squawk-ignore ban-drop-column -- rolling back the migration removes the version column it added
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS version;
