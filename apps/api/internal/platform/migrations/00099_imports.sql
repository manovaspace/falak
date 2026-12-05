-- +goose Up
-- Imports (money design section 20, manovaspace/falak#832): schema imports, import
-- batches and staged lines. A batch is one source delivery scoped to a site or an
-- account. A staged line is one external record of a batch, kept with its raw
-- values until a person reviews it. The unique (org, source, external id) key makes
-- a repeated external id a no-op: the second import reports it as already seen.
-- RLS on both tables, and the 'imports' entitlement registration in the module
-- checks (not in any plan yet; the owner enables it).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS imports;

CREATE TABLE IF NOT EXISTS imports.batches (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  scope_kind text NOT NULL CHECK (scope_kind IN ('site', 'account')),
  site_id uuid,
  account_id uuid,
  source_key text NOT NULL CHECK (source_key ~ '^[a-z][a-z0-9_]{0,63}$'),
  period_start date NOT NULL,
  period_end date NOT NULL,
  idempotency_key text NOT NULL CHECK (char_length(btrim(idempotency_key)) BETWEEN 1 AND 128),
  status text NOT NULL DEFAULT 'staged' CHECK (status IN ('staged', 'reviewed')),
  created_by varchar(128) NOT NULL CHECK (char_length(btrim(created_by)) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT batches_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT batches_org_idempotency_key UNIQUE (org_id, idempotency_key),
  CONSTRAINT batches_scope_check CHECK (
    (scope_kind = 'site' AND site_id IS NOT NULL AND account_id IS NULL)
    OR (scope_kind = 'account' AND account_id IS NOT NULL AND site_id IS NULL)
  ),
  CONSTRAINT batches_period_check CHECK (period_end >= period_start),
  CONSTRAINT batches_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS batches_org_site_created_idx
  ON imports.batches (org_id, site_id, created_at, id);

CREATE TABLE IF NOT EXISTS imports.staged_lines (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  source_key text NOT NULL CHECK (source_key ~ '^[a-z][a-z0-9_]{0,63}$'),
  external_id text NOT NULL CHECK (char_length(btrim(external_id)) BETWEEN 1 AND 200),
  line_no integer NOT NULL CHECK (line_no >= 1),
  raw_values jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(raw_values) = 'object'),
  mapping_result jsonb NOT NULL DEFAULT 'null'::jsonb CHECK (jsonb_typeof(mapping_result) IN ('object', 'null')),
  suggested_match jsonb NOT NULL DEFAULT 'null'::jsonb CHECK (jsonb_typeof(suggested_match) IN ('object', 'null')),
  review_state text NOT NULL DEFAULT 'pending'
    CHECK (review_state IN ('pending', 'accepted_as_draft', 'matched', 'skipped')),
  matched_record_id uuid,
  reviewed_by varchar(128),
  reviewed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT staged_lines_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT staged_lines_org_source_external_key UNIQUE (org_id, source_key, external_id),
  CONSTRAINT staged_lines_org_batch_fkey FOREIGN KEY (org_id, batch_id)
    REFERENCES imports.batches (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT staged_lines_review_check CHECK (
    (review_state = 'pending' AND reviewed_at IS NULL AND reviewed_by IS NULL AND matched_record_id IS NULL)
    OR (review_state = 'matched' AND matched_record_id IS NOT NULL AND reviewed_at IS NOT NULL AND reviewed_by IS NOT NULL)
    OR (review_state IN ('accepted_as_draft', 'skipped') AND matched_record_id IS NULL AND reviewed_at IS NOT NULL AND reviewed_by IS NOT NULL)
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS staged_lines_org_batch_line_idx
  ON imports.staged_lines (org_id, batch_id, line_no);

-- Row-level security: both tables are tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE imports.batches ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE imports.batches FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON imports.batches;
CREATE POLICY tenant_isolation ON imports.batches
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE imports.staged_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE imports.staged_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON imports.staged_lines;
CREATE POLICY tenant_isolation ON imports.staged_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Register the 'imports' entitlement in the module checks. No plan includes it yet.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets', 'imports'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets', 'imports'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS plans_modules_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small catalog table updated in transaction
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people', 'sales', 'assets', 'imports']::text[]);

-- Runtime role grants (the app role reads and writes both tables).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA imports TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON imports.batches TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON imports.staged_lines TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The guard reads cross-tenant rows as the owner with no app.org_id, so it lifts
-- FORCE ROW LEVEL SECURITY on the tables it reads and restores it afterwards only
-- on the tables that had it before (same shape as 00089).
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'entitlements.org_modules'::regclass,
      'entitlements.module_requests'::regclass,
      'imports.batches'::regclass,
      'imports.staged_lines'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM entitlements.org_modules WHERE module = 'imports') THEN
    RAISE EXCEPTION 'cannot roll back imports module: entitlements.org_modules has imports rows';
  END IF;
  IF EXISTS (SELECT 1 FROM entitlements.module_requests WHERE module = 'imports') THEN
    RAISE EXCEPTION 'cannot roll back imports module: entitlements.module_requests has imports rows';
  END IF;
  IF EXISTS (SELECT 1 FROM imports.batches) OR EXISTS (SELECT 1 FROM imports.staged_lines) THEN
    RAISE EXCEPTION 'cannot roll back imports module: import rows exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS plans_modules_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people', 'sales', 'assets']::text[]);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00089 check
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets'));

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA imports FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA imports FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS imports.staged_lines;
DROP TABLE IF EXISTS imports.batches;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS imports;
