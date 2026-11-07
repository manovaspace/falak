-- +goose Up
-- People (payroll and KPI records) moves from browser storage to the API.
-- One versioned JSON document per organization keeps the web's domain model
-- (employees, KPI categories, evaluations) unchanged; the document is replaced
-- under optimistic concurrency, so two managers cannot silently overwrite each
-- other. A relational model can replace it later without changing the route.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS people;

CREATE TABLE IF NOT EXISTS people.org_state (
    org_id uuid PRIMARY KEY,
    version bigint NOT NULL DEFAULT 1 CHECK (version >= 1),
    state jsonb NOT NULL,
    updated_by text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT org_state_is_object CHECK (jsonb_typeof(state) = 'object')
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.org_state;
CREATE POLICY tenant_isolation ON people.org_state
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- People is a subscribable module: the entitlement table must accept it.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- the check is replaced by a wider one in the same transaction
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- the table has one row per organization and module
ALTER TABLE entitlements.org_modules ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people'));

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA people TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA people TO %I', app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA people GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
  END IF;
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
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA people REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA people FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA people FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring the narrower check; a people entitlement row would block it, so remove those first
DELETE FROM entitlements.org_modules WHERE module = 'people';
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring the 00023 check
ALTER TABLE entitlements.org_modules ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance'));

-- squawk-ignore ban-drop-table -- rolling back the migration discards the documents it created
DROP TABLE IF EXISTS people.org_state;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS people;
