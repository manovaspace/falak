-- +goose Up
-- Core discrepancies schema (Money doc §12, §15; ADR-084; manovaspace/falak#527):
--   * discrepancies.discrepancies: persistent mismatch records with closed 9 kinds,
--     open/resolved/dismissed status, expected/actual/difference/unit, owner role,
--     optional site_id referencing structure.sites, and resolution fields.
--   * discrepancies.discrepancy_refs: source and resulting refs (refs.Ref).
--   * discrepancies.tolerances: per-item or per-category percent and/or absolute tolerances.
--   * Forced tenant_isolation RLS and falak.app_role grants on all three tables.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS discrepancies;

-- Lift FORCE ROW LEVEL SECURITY on structure.sites around foreign-key
-- creation/validation as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;

CREATE TABLE IF NOT EXISTS discrepancies.discrepancies (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  site_id uuid,
  kind text NOT NULL CHECK (kind IN (
    'quantity_short',
    'quantity_over',
    'price_variance',
    'unbilled_receive',
    'cash_over_short',
    'settlement_mismatch',
    'reconciliation_difference',
    'cheque_bounced',
    'asset_count_difference'
  )),
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dismissed')),
  expected numeric(30,6) NOT NULL,
  actual numeric(30,6) NOT NULL,
  difference numeric(30,6) NOT NULL,
  unit text NOT NULL CHECK (char_length(btrim(unit)) BETWEEN 1 AND 32),
  detected_at timestamptz NOT NULL DEFAULT now(),
  assigned_role text NOT NULL CHECK (char_length(btrim(assigned_role)) BETWEEN 1 AND 64),
  assignee_subject text,
  due_on date,
  resolution_kind text,
  resolution_note text,
  resolved_by_subject text,
  resolved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT discrepancies_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT discrepancies_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;

CREATE TABLE IF NOT EXISTS discrepancies.discrepancy_refs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  discrepancy_id uuid NOT NULL,
  ref_role text NOT NULL CHECK (ref_role IN ('source', 'resulting')),
  module text NOT NULL CHECK (char_length(btrim(module)) BETWEEN 1 AND 64),
  type text NOT NULL CHECK (char_length(btrim(type)) BETWEEN 1 AND 64),
  record_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT discrepancy_refs_org_discrepancy_fkey FOREIGN KEY (org_id, discrepancy_id)
    REFERENCES discrepancies.discrepancies (org_id, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS discrepancies.tolerances (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  target_type text NOT NULL CHECK (target_type IN ('item', 'category')),
  target_id uuid NOT NULL,
  percent numeric(8,4) CHECK (percent IS NULL OR percent >= 0),
  absolute_amount numeric(24,6) CHECK (absolute_amount IS NULL OR absolute_amount >= 0),
  unit text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT tolerances_org_target_key UNIQUE (org_id, target_type, target_id),
  CONSTRAINT tolerances_threshold_present_check CHECK (
    percent IS NOT NULL OR (absolute_amount IS NOT NULL AND unit IS NOT NULL)
  ),
  CONSTRAINT tolerances_absolute_unit_check CHECK (
    absolute_amount IS NULL OR (unit IS NOT NULL AND char_length(btrim(unit)) BETWEEN 1 AND 32)
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancies_org_status_site_detected_idx
  ON discrepancies.discrepancies (org_id, status, site_id, detected_at DESC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancies_org_assigned_role_idx
  ON discrepancies.discrepancies (org_id, assigned_role);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancies_org_due_on_idx
  ON discrepancies.discrepancies (org_id, due_on);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancy_refs_org_role_target_idx
  ON discrepancies.discrepancy_refs (org_id, ref_role, module, type, record_id);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS discrepancy_refs_org_discrepancy_role_idx
  ON discrepancies.discrepancy_refs (org_id, discrepancy_id, ref_role, created_at);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancies ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancies FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancies;
CREATE POLICY tenant_isolation ON discrepancies.discrepancies
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancy_refs ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.discrepancy_refs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancy_refs;
CREATE POLICY tenant_isolation ON discrepancies.discrepancy_refs
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.tolerances ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.tolerances FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.tolerances;
CREATE POLICY tenant_isolation ON discrepancies.tolerances
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping discrepancies grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA discrepancies TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA discrepancies TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA discrepancies GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP POLICY IF EXISTS tenant_isolation ON discrepancies.tolerances;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancy_refs;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.discrepancies;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS discrepancies.discrepancy_refs_org_discrepancy_role_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS discrepancies.discrepancy_refs_org_role_target_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS discrepancies.discrepancies_org_due_on_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS discrepancies.discrepancies_org_assigned_role_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by tables dropped below
DROP INDEX IF EXISTS discrepancies.discrepancies_org_status_site_detected_idx;

-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS discrepancies.tolerances;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS discrepancies.discrepancy_refs;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS discrepancies.discrepancies;

DROP SCHEMA IF EXISTS discrepancies;
