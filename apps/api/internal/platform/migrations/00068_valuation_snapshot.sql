-- +goose Up
-- Reference-unit valuation snapshots in USD and 18k gold with platform rate feed
-- (Money doc §16, §26; ADR-085, ADR-083; manovaspace/falak#497):
--   * Create global schema `rates` with `rates.reference_units` and
--     insert-only `rates.rate_quotes`.
--   * Drop unused tenant-scoped `expenses.exchange_rates` (refusing if non-empty).
--   * Create tenant-scoped `expenses.org_valuation_units` (backfilling USD and
--     GOLD_18K_GRAM for existing orgs) and `expenses.valuations` with forced RLS.
--   * Extend `expenses.expense_revisions` action check with `valuation_overridden`.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Global platform schema `rates` (no org_id, no RLS).
CREATE SCHEMA IF NOT EXISTS rates;

CREATE TABLE IF NOT EXISTS rates.reference_units (
  code varchar(32) PRIMARY KEY,
  name text NOT NULL,
  kind text NOT NULL CHECK (kind IN ('currency', 'metal')),
  decimals smallint NOT NULL CHECK (decimals BETWEEN 0 AND 6)
);

INSERT INTO rates.reference_units (code, name, kind, decimals)
VALUES
  ('USD', 'دلار آمریکا', 'currency', 2),
  ('GOLD_18K_GRAM', 'طلای ۱۸ عیار (گرم)', 'metal', 3)
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS rates.rate_quotes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  unit_code varchar(32) NOT NULL REFERENCES rates.reference_units (code) ON DELETE RESTRICT,
  rate_in_irr numeric(24,4) NOT NULL CHECK (rate_in_irr > 0),
  quoted_at timestamptz NOT NULL,
  fetched_at timestamptz NOT NULL DEFAULT now(),
  source varchar(32) NOT NULL CHECK (source IN ('tgju', 'manual')),
  source_version varchar(64) NOT NULL,
  source_key varchar(64) NOT NULL,
  is_manual boolean NOT NULL DEFAULT false,
  manual_actor varchar(128),
  manual_reason varchar(500),
  CONSTRAINT rate_quotes_unit_source_quoted_uq UNIQUE (unit_code, source, quoted_at),
  CONSTRAINT rate_quotes_manual_source_check CHECK (is_manual = (source = 'manual')),
  CONSTRAINT rate_quotes_manual_fields_check CHECK (
    (NOT is_manual AND manual_actor IS NULL AND manual_reason IS NULL)
    OR (
      is_manual
      AND manual_actor IS NOT NULL AND char_length(btrim(manual_actor)) > 0
      AND manual_reason IS NOT NULL AND char_length(btrim(manual_reason)) BETWEEN 1 AND 500
    )
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS rate_quotes_unit_quoted_idx
  ON rates.rate_quotes (unit_code, quoted_at DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rates.rate_quotes_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'rates.rate_quotes is insert-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS rate_quotes_append_only ON rates.rate_quotes;
CREATE TRIGGER rate_quotes_append_only
  BEFORE UPDATE OR DELETE ON rates.rate_quotes
  FOR EACH ROW EXECUTE FUNCTION rates.rate_quotes_append_only();

-- 2. Drop unused expenses.exchange_rates (refuse if it contains any rows).
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.exchange_rates NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.exchange_rates) THEN
    RAISE EXCEPTION 'cannot drop expenses.exchange_rates: table contains rows';
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON expenses.exchange_rates;
-- squawk-ignore ban-drop-table -- unused table replaced by rates.rate_quotes after emptiness check
DROP TABLE IF EXISTS expenses.exchange_rates;

-- 3. Tenant valuation unit preferences (backfilled before enabling RLS).
CREATE TABLE IF NOT EXISTS expenses.org_valuation_units (
  org_id uuid NOT NULL,
  unit_code varchar(32) NOT NULL REFERENCES rates.reference_units (code) ON DELETE RESTRICT,
  position integer NOT NULL CHECK (position >= 0),
  PRIMARY KEY (org_id, unit_code)
);

-- Lift FORCE ROW LEVEL SECURITY temporarily while discovering org IDs across
-- existing tables as the table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

INSERT INTO expenses.org_valuation_units (org_id, unit_code, position)
SELECT orgs.org_id, defaults.unit_code, defaults.position
FROM (
  SELECT org_id FROM provisioning.orgs WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM structure.sites WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM expenses.expenses WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM expenses.expense_categories WHERE org_id IS NOT NULL
  UNION
  SELECT NULLIF(current_setting('falak.default_org_id', true), '')::uuid
) AS orgs(org_id)
CROSS JOIN (
  VALUES ('USD', 0), ('GOLD_18K_GRAM', 1)
) AS defaults(unit_code, position)
WHERE orgs.org_id IS NOT NULL
ON CONFLICT (org_id, unit_code) DO NOTHING;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_valuation_units ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_valuation_units FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.org_valuation_units;
CREATE POLICY tenant_isolation ON expenses.org_valuation_units
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- 4. Tenant valuation snapshots.
CREATE TABLE IF NOT EXISTS expenses.valuations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  record_type text NOT NULL CHECK (record_type IN ('entry', 'payment')),
  record_id uuid NOT NULL,
  unit_code varchar(32) NOT NULL REFERENCES rates.reference_units (code) ON DELETE RESTRICT,
  rate_quote_id uuid REFERENCES rates.rate_quotes (id) ON DELETE RESTRICT,
  rate_in_irr numeric(24,4) CHECK (rate_in_irr IS NULL OR rate_in_irr > 0),
  quoted_at timestamptz,
  equivalent_amount numeric(30,6),
  is_stale boolean NOT NULL DEFAULT false,
  is_manual_override boolean NOT NULL DEFAULT false,
  override_actor varchar(128),
  override_reason varchar(500),
  computed_at timestamptz NOT NULL DEFAULT now(),
  record_version integer NOT NULL DEFAULT 1 CHECK (record_version >= 1),
  superseded_at timestamptz,
  superseded_reason text CHECK (superseded_reason IS NULL OR superseded_reason IN ('edited', 'overridden')),
  CONSTRAINT valuations_superseded_pair_check CHECK ((superseded_at IS NULL) = (superseded_reason IS NULL)),
  CONSTRAINT valuations_rate_equivalent_pair_check CHECK ((rate_in_irr IS NULL) = (equivalent_amount IS NULL)),
  CONSTRAINT valuations_override_fields_check CHECK (
    (NOT is_manual_override AND override_actor IS NULL AND override_reason IS NULL)
    OR (
      is_manual_override
      AND rate_quote_id IS NULL
      AND rate_in_irr IS NOT NULL
      AND equivalent_amount IS NOT NULL
      AND NOT is_stale
      AND override_actor IS NOT NULL AND char_length(btrim(override_actor)) > 0
      AND override_reason IS NOT NULL AND char_length(btrim(override_reason)) BETWEEN 1 AND 500
    )
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS valuations_current_uq
  ON expenses.valuations (org_id, record_type, record_id, unit_code)
  WHERE superseded_at IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS valuations_record_idx
  ON expenses.valuations (org_id, record_type, record_id, computed_at DESC, id DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.valuations_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'expenses.valuations is append-only: valuation % cannot be deleted', OLD.id;
  END IF;
  IF OLD.superseded_at IS NOT NULL THEN
    RAISE EXCEPTION 'expenses.valuations is append-only: superseded valuation % cannot be changed', OLD.id;
  END IF;
  IF NEW.superseded_at IS NULL OR NEW.superseded_reason IS NULL THEN
    RAISE EXCEPTION 'expenses.valuations is append-only: valuation % may only be updated to supersede it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.record_type IS DISTINCT FROM OLD.record_type
    OR NEW.record_id IS DISTINCT FROM OLD.record_id
    OR NEW.unit_code IS DISTINCT FROM OLD.unit_code
    OR NEW.rate_quote_id IS DISTINCT FROM OLD.rate_quote_id
    OR NEW.rate_in_irr IS DISTINCT FROM OLD.rate_in_irr
    OR NEW.quoted_at IS DISTINCT FROM OLD.quoted_at
    OR NEW.equivalent_amount IS DISTINCT FROM OLD.equivalent_amount
    OR NEW.is_stale IS DISTINCT FROM OLD.is_stale
    OR NEW.is_manual_override IS DISTINCT FROM OLD.is_manual_override
    OR NEW.override_actor IS DISTINCT FROM OLD.override_actor
    OR NEW.override_reason IS DISTINCT FROM OLD.override_reason
    OR NEW.computed_at IS DISTINCT FROM OLD.computed_at
    OR NEW.record_version IS DISTINCT FROM OLD.record_version
  THEN
    RAISE EXCEPTION 'expenses.valuations is append-only: recorded fields of valuation % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS valuations_append_only ON expenses.valuations;
CREATE TRIGGER valuations_append_only
  BEFORE UPDATE OR DELETE ON expenses.valuations
  FOR EACH ROW EXECUTE FUNCTION expenses.valuations_append_only();

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.valuations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.valuations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.valuations;
CREATE POLICY tenant_isolation ON expenses.valuations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- 5. Allow 'valuation_overridden' action in expenses.expense_revisions.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expense_revisions DROP CONSTRAINT IF EXISTS expense_revisions_action_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_revisions
  ADD CONSTRAINT expense_revisions_action_check
    CHECK (action IN ('created', 'updated', 'restored', 'payment_recorded', 'payment_voided', 'voided', 'valuation_overridden')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions VALIDATE CONSTRAINT expense_revisions_action_check;

-- 6. Runtime role grants.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping valuation grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA rates TO %I', app_role);
  EXECUTE format('REVOKE ALL ON rates.reference_units FROM %I', app_role);
  EXECUTE format('GRANT SELECT ON rates.reference_units TO %I', app_role);
  EXECUTE format('REVOKE ALL ON rates.rate_quotes FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON rates.rate_quotes TO %I', app_role);

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.org_valuation_units TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.valuations TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.valuations NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.valuations)
     OR EXISTS (SELECT 1 FROM expenses.expense_revisions WHERE action = 'valuation_overridden') THEN
    RAISE EXCEPTION 'cannot roll back valuations: valuations recorded since migration';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expense_revisions DROP CONSTRAINT IF EXISTS expense_revisions_action_check;
-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_revisions
  ADD CONSTRAINT expense_revisions_action_check
    CHECK (action IN ('created', 'updated', 'restored', 'payment_recorded', 'payment_voided', 'voided')) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions VALIDATE CONSTRAINT expense_revisions_action_check;

DROP POLICY IF EXISTS tenant_isolation ON expenses.valuations;
DROP TRIGGER IF EXISTS valuations_append_only ON expenses.valuations;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS expenses.valuations_append_only();
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.valuations_record_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.valuations_current_uq;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.valuations;

DROP POLICY IF EXISTS tenant_isolation ON expenses.org_valuation_units;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.org_valuation_units;

DROP TRIGGER IF EXISTS rate_quotes_append_only ON rates.rate_quotes;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS rates.rate_quotes_append_only();
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS rates.rate_quotes_unit_quoted_idx;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS rates.rate_quotes;

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS rates.reference_units;
DROP SCHEMA IF EXISTS rates;

-- Recreate expenses.exchange_rates exactly as it stood after 00003/00019/00028/00029/00050.
CREATE TABLE IF NOT EXISTS expenses.exchange_rates (
  id UUID PRIMARY KEY,
  org_id UUID NOT NULL,
  base_currency CHAR(3) NOT NULL REFERENCES expenses.currencies (code),
  quote_currency CHAR(3) NOT NULL REFERENCES expenses.currencies (code),
  rate NUMERIC(24,10) NOT NULL CHECK (rate > 0),
  effective_at TIMESTAMPTZ NOT NULL,
  source VARCHAR(100),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT exchange_rates_base_currency_quote_currency_effective_at_key UNIQUE (org_id, base_currency, quote_currency, effective_at)
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.exchange_rates ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.exchange_rates FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.exchange_rates;
CREATE POLICY tenant_isolation ON expenses.exchange_rates
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.exchange_rates TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd
