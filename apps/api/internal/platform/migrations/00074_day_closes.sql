-- +goose Up
-- Sales day close per site and business date, per-site payment-method/channel
-- money-account mappings, and append-only day close revisions (Money doc §17,
-- §21; manovaspace/falak#529).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on referenced tables briefly while creating
-- foreign keys as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.channels NO FORCE ROW LEVEL SECURITY;

-- 1. Per-site mapping from payment method (+ optional marketplace channel) to
--    money_account_id. Cross-module money_account_id is validated via Go ports
--    (ADR-052) rather than a cross-schema foreign key.
CREATE TABLE IF NOT EXISTS sales.payment_method_accounts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  site_id uuid NOT NULL,
  payment_method varchar(32) NOT NULL CHECK (payment_method IN (
    'cash', 'card_on_pos', 'card_to_card', 'bank_transfer',
    'cheque', 'online_gateway', 'marketplace', 'wallet', 'other'
  )),
  channel_id uuid,
  money_account_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payment_method_accounts_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT payment_method_accounts_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payment_method_accounts_org_channel_fkey FOREIGN KEY (org_id, channel_id)
    REFERENCES sales.channels (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS payment_method_accounts_default_uq
  ON sales.payment_method_accounts (org_id, site_id, payment_method)
  WHERE channel_id IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS payment_method_accounts_channel_uq
  ON sales.payment_method_accounts (org_id, site_id, payment_method, channel_id)
  WHERE channel_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payment_method_accounts_org_site_idx
  ON sales.payment_method_accounts (org_id, site_id);

-- 2. Day close header per (org_id, site_id, business_date).
CREATE TABLE IF NOT EXISTS sales.day_closes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  site_id uuid NOT NULL,
  business_date date NOT NULL,
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  notes text,
  closed_at timestamptz,
  closed_by_subject varchar(128),
  reopened_at timestamptz,
  reopened_by_subject varchar(128),
  reopen_reason text,
  created_by_subject varchar(128) NOT NULL CHECK (char_length(btrim(created_by_subject)) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT day_closes_org_site_date_key UNIQUE (org_id, site_id, business_date),
  CONSTRAINT day_closes_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT day_closes_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT day_closes_closed_fields_check CHECK (
    (status = 'closed') = (closed_at IS NOT NULL)
    AND (closed_at IS NULL) = (closed_by_subject IS NULL)
  ),
  CONSTRAINT day_closes_reopen_fields_check CHECK (
    (reopened_at IS NULL) = (reopened_by_subject IS NULL)
    AND (reopen_reason IS NULL OR char_length(btrim(reopen_reason)) BETWEEN 1 AND 500)
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS day_closes_org_date_idx
  ON sales.day_closes (org_id, business_date DESC, site_id, id);

-- 3. Day close breakdown lines by payment method and optional channel.
CREATE TABLE IF NOT EXISTS sales.day_close_lines (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  day_close_id uuid NOT NULL,
  channel_id uuid,
  payment_method varchar(32) NOT NULL CHECK (payment_method IN (
    'cash', 'card_on_pos', 'card_to_card', 'bank_transfer',
    'cheque', 'online_gateway', 'marketplace', 'wallet', 'other'
  )),
  amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
  order_count integer CHECK (order_count IS NULL OR order_count >= 0),
  position integer NOT NULL DEFAULT 0 CHECK (position >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT day_close_lines_unique UNIQUE NULLS NOT DISTINCT (org_id, day_close_id, payment_method, channel_id),
  CONSTRAINT day_close_lines_org_day_close_fkey FOREIGN KEY (org_id, day_close_id)
    REFERENCES sales.day_closes (org_id, id) ON DELETE CASCADE,
  CONSTRAINT day_close_lines_org_channel_fkey FOREIGN KEY (org_id, channel_id)
    REFERENCES sales.channels (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS day_close_lines_org_dc_pos_idx
  ON sales.day_close_lines (org_id, day_close_id, position ASC, id ASC);

-- 4. Append-only revision history for day closes (#488 / revisions.Recorder).
CREATE TABLE IF NOT EXISTS sales.day_close_revisions (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  day_close_id uuid NOT NULL,
  revision integer NOT NULL CHECK (revision >= 1),
  parent_revision integer CHECK (parent_revision IS NULL OR parent_revision >= 1),
  restored_from integer,
  action varchar(32) NOT NULL CHECK (action IN ('created', 'updated', 'closed', 'reopened')),
  actor_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  snapshot jsonb NOT NULL,
  changes jsonb NOT NULL DEFAULT '[]'::jsonb,
  details jsonb,
  CONSTRAINT day_close_revisions_org_dc_fkey FOREIGN KEY (org_id, day_close_id)
    REFERENCES sales.day_closes (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT day_close_revisions_org_dc_rev_key UNIQUE (org_id, day_close_id, revision)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS day_close_revisions_org_dc_idx
  ON sales.day_close_revisions (org_id, day_close_id, revision DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sales.day_close_revisions_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'sales.day_close_revisions is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS day_close_revisions_append_only ON sales.day_close_revisions;
CREATE TRIGGER day_close_revisions_append_only
  BEFORE UPDATE OR DELETE ON sales.day_close_revisions
  FOR EACH ROW EXECUTE FUNCTION sales.day_close_revisions_append_only();

-- Restore FORCE ROW LEVEL SECURITY on referenced tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.channels FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;

-- Enable + force RLS and tenant_isolation policy on all four tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.payment_method_accounts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.payment_method_accounts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.payment_method_accounts;
CREATE POLICY tenant_isolation ON sales.payment_method_accounts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_closes;
CREATE POLICY tenant_isolation ON sales.day_closes
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_lines;
CREATE POLICY tenant_isolation ON sales.day_close_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_revisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_revisions;
CREATE POLICY tenant_isolation ON sales.day_close_revisions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants: day_close_revisions is SELECT, INSERT only (append-only).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping day_closes grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA sales TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON sales.payment_method_accounts TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON sales.day_closes TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON sales.day_close_lines TO %I', app_role);
  EXECUTE format('REVOKE ALL ON sales.day_close_revisions FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON sales.day_close_revisions TO %I', app_role);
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
    EXECUTE format('REVOKE ALL ON sales.day_close_revisions FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON sales.day_close_lines FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON sales.day_closes FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON sales.payment_method_accounts FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS day_close_revisions_append_only ON sales.day_close_revisions;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS sales.day_close_revisions_append_only();

DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_revisions;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_lines;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_closes;
DROP POLICY IF EXISTS tenant_isolation ON sales.payment_method_accounts;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.day_close_revisions_org_dc_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.day_close_lines_org_dc_pos_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.day_closes_org_date_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.payment_method_accounts_org_site_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.payment_method_accounts_channel_uq;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS sales.payment_method_accounts_default_uq;

-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS sales.day_close_revisions;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS sales.day_close_lines;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS sales.day_closes;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS sales.payment_method_accounts;
