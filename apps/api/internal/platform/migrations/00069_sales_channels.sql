-- +goose Up
-- Sales module schema, sales.channels table, default restaurant channel seed,
-- and 'sales' entitlement registration (Money doc §17, §17.1; manovaspace/falak#524).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS sales;

CREATE TABLE IF NOT EXISTS sales.channels (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('dine_in', 'takeaway', 'own_delivery', 'marketplace', 'online')),
  name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 120),
  party_id uuid,
  commission_basis_points integer CHECK (commission_basis_points IS NULL OR commission_basis_points BETWEEN 0 AND 10000),
  settlement_delay_days integer CHECK (settlement_delay_days IS NULL OR settlement_delay_days >= 0),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT channels_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT channels_marketplace_party_check CHECK (kind <> 'marketplace' OR party_id IS NOT NULL),
  CONSTRAINT channels_org_party_fkey FOREIGN KEY (org_id, party_id) REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS channels_org_active_idx
  ON sales.channels (org_id, is_active, created_at, id);

-- Lift FORCE ROW LEVEL SECURITY temporarily while discovering org IDs across
-- existing tables as the table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles NO FORCE ROW LEVEL SECURITY;

INSERT INTO sales.channels (org_id, kind, name)
SELECT orgs.org_id, defaults.kind, defaults.name
FROM (
  SELECT org_id FROM provisioning.orgs WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM structure.sites WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM expenses.expenses WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.roles WHERE org_id IS NOT NULL
  UNION
  SELECT NULLIF(current_setting('falak.default_org_id', true), '')::uuid
) AS orgs(org_id)
CROSS JOIN (
  VALUES ('dine_in', 'سالن'), ('takeaway', 'بیرون‌بر')
) AS defaults(kind, name)
WHERE orgs.org_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM sales.channels c WHERE c.org_id = orgs.org_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.channels ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.channels FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.channels;
CREATE POLICY tenant_isolation ON sales.channels
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Update entitlements constraints to accept 'sales', and add 'sales' to the
-- pilot plan idempotently.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales'));

-- +goose StatementBegin
DO $$
DECLARE
  con record;
BEGIN
  FOR con IN
    SELECT c.conname
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'entitlements'
      AND t.relname = 'plans'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ~ 'modules'
  LOOP
    EXECUTE format('ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS %I', con.conname);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small catalog table updated in transaction
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people', 'sales']::text[]);

UPDATE entitlements.plans
SET modules = array_append(modules, 'sales'),
    updated_at = now()
WHERE key = 'pilot'
  AND NOT ('sales' = ANY(modules));

-- Runtime role grants.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA sales TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA sales TO %I', app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA sales GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.channels NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_modules NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM sales.channels
    WHERE kind NOT IN ('dine_in', 'takeaway')
       OR (kind = 'dine_in' AND name <> 'سالن')
       OR (kind = 'takeaway' AND name <> 'بیرون‌بر')
       OR party_id IS NOT NULL
       OR commission_basis_points IS NOT NULL
       OR settlement_delay_days IS NOT NULL
       OR NOT is_active
  ) THEN
    RAISE EXCEPTION 'cannot roll back sales channels: non-seeded channels exist';
  END IF;
  IF EXISTS (SELECT 1 FROM entitlements.org_modules WHERE module = 'sales') THEN
    RAISE EXCEPTION 'cannot roll back sales module: entitlements.org_modules has sales rows';
  END IF;
  IF EXISTS (SELECT 1 FROM entitlements.module_requests WHERE module = 'sales') THEN
    RAISE EXCEPTION 'cannot roll back sales module: entitlements.module_requests has sales rows';
  END IF;
  IF EXISTS (SELECT 1 FROM entitlements.plans WHERE key <> 'pilot' AND 'sales' = ANY(modules)) THEN
    RAISE EXCEPTION 'cannot roll back sales module: non-pilot plans include sales';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_modules FORCE ROW LEVEL SECURITY;

UPDATE entitlements.plans
SET modules = array_remove(modules, 'sales'),
    updated_at = now()
WHERE key = 'pilot'
  AND 'sales' = ANY(modules);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring narrower 00039 check
ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS plans_modules_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00039 check
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people']::text[]);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring narrower 00040 check
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00040 check
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring narrower 00035 check
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00035 check
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people'));

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA sales REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA sales FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA sales FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON sales.channels;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS sales.channels_org_active_idx;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS sales.channels;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS sales;
