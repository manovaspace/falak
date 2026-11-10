-- +goose Up
-- ADR-061: staff console support.
-- 1. Adds reason to identity.iam_audit.
-- 2. Adds name and slug to provisioning.orgs for search.
-- 3. Creates entitlements.org_limit_overrides with RLS and console list readers.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. IAM audit reason
ALTER TABLE identity.iam_audit ADD COLUMN IF NOT EXISTS reason text NOT NULL DEFAULT '';
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.iam_audit NO FORCE ROW LEVEL SECURITY;

-- 2. Tenant name and slug in provisioning
ALTER TABLE provisioning.orgs ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';
ALTER TABLE provisioning.orgs ADD COLUMN IF NOT EXISTS slug text NOT NULL DEFAULT '';

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed
CREATE INDEX IF NOT EXISTS orgs_slug_idx ON provisioning.orgs (slug) WHERE slug <> '';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs NO FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON provisioning.orgs;
CREATE POLICY tenant_isolation ON provisioning.orgs
  USING (current_setting('app.org_id', true) IS NULL OR org_id = current_setting('app.org_id', true)::uuid)
  WITH CHECK (current_setting('app.org_id', true) IS NULL OR org_id = current_setting('app.org_id', true)::uuid);

-- 3. Entitlement limit overrides
CREATE TABLE IF NOT EXISTS entitlements.org_limit_overrides (
  org_id uuid PRIMARY KEY,
  limit_seats bigint CHECK (limit_seats >= 0),
  limit_active_items bigint CHECK (limit_active_items >= 0),
  limit_receipts_per_month bigint CHECK (limit_receipts_per_month >= 0),
  limit_storage_bytes bigint CHECK (limit_storage_bytes >= 0),
  changed_by text NOT NULL,
  reason text NOT NULL DEFAULT '',
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_limit_overrides ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.org_limit_overrides NO FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON entitlements.org_limit_overrides;
CREATE POLICY tenant_isolation ON entitlements.org_limit_overrides
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping org_limit_overrides grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA entitlements TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON entitlements.org_limit_overrides TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- 4. Console SECURITY DEFINER readers
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entitlements.list_org_limit_overrides()
RETURNS TABLE (
  org_id uuid,
  limit_seats bigint,
  limit_active_items bigint,
  limit_receipts_per_month bigint,
  limit_storage_bytes bigint,
  changed_by text,
  reason text,
  updated_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
AS $$
  SELECT org_id, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, changed_by, reason, updated_at
  FROM entitlements.org_limit_overrides
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_org_limit_overrides() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_org_limit_overrides() TO PUBLIC;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.list_iam_audit(
  target_org uuid,
  filter_action text,
  cursor_before timestamptz,
  row_limit int
)
RETURNS TABLE (
  id uuid,
  org_id uuid,
  actor_subject text,
  action text,
  target_type text,
  target_id text,
  before jsonb,
  after jsonb,
  reason text,
  created_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, identity
AS $$
  SELECT id, org_id, actor_subject, action, target_type, target_id, before, after, reason, created_at
  FROM identity.iam_audit
  WHERE (target_org IS NULL OR org_id = target_org)
    AND (filter_action IS NULL OR filter_action = '' OR action = filter_action)
    AND (cursor_before IS NULL OR created_at < cursor_before)
  ORDER BY created_at DESC, id DESC
  LIMIT LEAST(GREATEST(COALESCE(row_limit, 50), 1), 100);
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION identity.list_iam_audit(uuid, text, timestamptz, int) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity.list_iam_audit(uuid, text, timestamptz, int) TO PUBLIC;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-function -- rollback drops only functions added by this migration
DROP FUNCTION IF EXISTS identity.list_iam_audit(uuid, text, timestamptz, int);
-- squawk-ignore ban-drop-function -- rollback drops only functions added by this migration
DROP FUNCTION IF EXISTS entitlements.list_org_limit_overrides();

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS entitlements.org_limit_overrides;

DROP POLICY IF EXISTS tenant_isolation ON provisioning.orgs;
CREATE POLICY tenant_isolation ON provisioning.orgs
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs FORCE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS provisioning.orgs_slug_idx;
ALTER TABLE provisioning.orgs DROP COLUMN IF EXISTS slug;
ALTER TABLE provisioning.orgs DROP COLUMN IF EXISTS name;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.iam_audit FORCE ROW LEVEL SECURITY;
ALTER TABLE identity.iam_audit DROP COLUMN IF EXISTS reason;
