-- +goose Up
-- ADR-061: plans are data before billing. A plan is a global catalog row that
-- lists the modules it allows and the limits on the billable meters. Each
-- organization has one subscription to one plan, and its enabled modules must
-- always be a subset of that plan's modules. Billing and payment come later;
-- this migration only stores the catalog and the subscription.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The catalog is global: it has no org_id and no row-level security. A NULL
-- limit means unlimited.
CREATE TABLE IF NOT EXISTS entitlements.plans (
  key text PRIMARY KEY CHECK (key ~ '^[a-z][a-z0-9_-]{1,39}$'),
  name_fa text NOT NULL,
  name_en text NOT NULL,
  modules text[] NOT NULL CHECK (modules <@ ARRAY['inventory', 'finance', 'people']::text[]),
  limit_seats integer CHECK (limit_seats >= 0),
  limit_active_items integer CHECK (limit_active_items >= 0),
  limit_receipts_per_month integer CHECK (limit_receipts_per_month >= 0),
  limit_storage_bytes bigint CHECK (limit_storage_bytes >= 0),
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- One subscription per organization. It is tenant data, so it carries org_id
-- and the same FORCE row-level security as entitlements.org_modules.
CREATE TABLE IF NOT EXISTS entitlements.org_subscriptions (
  org_id uuid PRIMARY KEY,
  plan_key text NOT NULL REFERENCES entitlements.plans (key),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'trial', 'suspended')),
  started_at timestamptz NOT NULL DEFAULT now(),
  ends_at timestamptz,
  changed_by text NOT NULL,
  reason text NOT NULL DEFAULT '',
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_subscriptions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_subscriptions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON entitlements.org_subscriptions;
CREATE POLICY tenant_isolation ON entitlements.org_subscriptions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- The pilot plan keeps every module and has no limits, so every organization
-- that already has an entitlement row keeps its current access.
INSERT INTO entitlements.plans (key, name_fa, name_en, modules, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, active)
VALUES ('pilot', 'آزمایشی', 'Pilot', ARRAY['inventory', 'finance', 'people']::text[], NULL, NULL, NULL, NULL, true)
ON CONFLICT (key) DO NOTHING;

-- Subscribe every organization that has an entitlement row to pilot. FORCE
-- row-level security hides other tenants from the migration owner, so the
-- organization list comes from the narrow SECURITY DEFINER reader from 00028
-- (row_security off). Each insert then runs under that organization's own
-- app.org_id, which the policy above checks. The setting is transaction-local.
-- An existing subscription is never overwritten.
-- +goose StatementBegin
DO $$
DECLARE
  tenant record;
BEGIN
  FOR tenant IN
    SELECT DISTINCT e.org_id
    FROM entitlements.list_module_entitlements() AS e
  LOOP
    PERFORM set_config('app.org_id', tenant.org_id::text, true);
    INSERT INTO entitlements.org_subscriptions (org_id, plan_key, status, changed_by, reason)
    VALUES (tenant.org_id, 'pilot', 'active', 'migration:00039', '')
    ON CONFLICT (org_id) DO NOTHING;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- The runtime role reads the catalog and may not change it: the catalog is
-- written by operators through a migration or a reviewed command. The default
-- privileges from 00037 grant DML on every new table in the schema, so the
-- write rights are revoked explicitly. The subscription is written by the app.
-- The block is a no-op when the role does not exist, as in 00037.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping plan grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA entitlements TO %I', app_role);
  EXECUTE format('GRANT SELECT ON entitlements.plans TO %I', app_role);
  EXECUTE format('REVOKE INSERT, UPDATE, DELETE ON entitlements.plans FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON entitlements.org_subscriptions TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- Operator read: cmd/entitlements lists subscriptions for every organization and
-- has no request organization, so it uses the same narrow SECURITY DEFINER shape
-- as entitlements.list_module_entitlements().
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entitlements.list_org_subscriptions()
RETURNS TABLE (
  org_id uuid,
  plan_key text,
  status text,
  started_at timestamptz,
  ends_at timestamptz,
  updated_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
SET row_security = off
AS $$
  SELECT org_id, plan_key, status, started_at, ends_at, updated_at
  FROM entitlements.org_subscriptions
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_org_subscriptions() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_org_subscriptions() TO PUBLIC;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-function -- rollback drops only the operator reader added by this migration
DROP FUNCTION IF EXISTS entitlements.list_org_subscriptions();
-- squawk-ignore ban-drop-table -- rollback drops only the subscription table added by this migration
DROP TABLE IF EXISTS entitlements.org_subscriptions;
-- squawk-ignore ban-drop-table -- rollback drops only the plan catalog added by this migration
DROP TABLE IF EXISTS entitlements.plans;
