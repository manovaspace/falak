-- +goose Up
-- ADR-061: a module outside the organization's plan shows "request upgrade".
-- The request is an append-only ask that staff resolve in the console. Approving
-- a request does not change the plan: the console calls SetSubscription for that.
-- One organization has at most one open request per module; the others are
-- kept as history with their final status.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The module check uses the same list as entitlements.org_modules
-- (migration 00035). The table is tenant data, so it carries org_id and the same
-- FORCE row-level security as entitlements.org_subscriptions.
CREATE TABLE IF NOT EXISTS entitlements.module_requests (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  module text NOT NULL,
  requested_by text NOT NULL,
  note text NOT NULL DEFAULT '',
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'approved', 'declined', 'cancelled')),
  resolved_by text,
  resolution_note text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  resolved_at timestamptz,
  CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people'))
);

-- At most one open request per organization and module. Resolved requests are
-- not in the index, so a module can be requested again after a decision.
-- squawk-ignore require-concurrent-index-creation -- the table is created empty in this migration, and goose runs it in a transaction where CONCURRENTLY is not allowed
CREATE UNIQUE INDEX IF NOT EXISTS module_requests_one_open
  ON entitlements.module_requests (org_id, module)
  WHERE status = 'open';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.module_requests ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE entitlements.module_requests FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON entitlements.module_requests;
CREATE POLICY tenant_isolation ON entitlements.module_requests
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- The app writes requests and their resolutions. The default privileges from
-- 00037 cover new tables for the runtime role; the grant is explicit here, as in
-- 00039, and the block is a no-op when the role does not exist.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping module request grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA entitlements TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON entitlements.module_requests TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- Console read: staff list requests for every organization, so the reader is the
-- same narrow SECURITY DEFINER shape as entitlements.list_org_subscriptions().
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entitlements.list_module_requests()
RETURNS TABLE (
  id uuid,
  org_id uuid,
  module text,
  requested_by text,
  note text,
  status text,
  resolved_by text,
  resolution_note text,
  created_at timestamptz,
  resolved_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
SET row_security = off
AS $$
  SELECT id, org_id, module, requested_by, note, status, resolved_by, resolution_note, created_at, resolved_at
  FROM entitlements.module_requests
  ORDER BY org_id, created_at, id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_module_requests() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_module_requests() TO PUBLIC;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-function -- rollback drops only the console reader added by this migration
DROP FUNCTION IF EXISTS entitlements.list_module_requests();
-- squawk-ignore ban-drop-table -- rollback drops only the request table added by this migration
DROP TABLE IF EXISTS entitlements.module_requests;
