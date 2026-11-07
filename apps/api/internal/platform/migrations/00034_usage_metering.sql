-- +goose Up
-- ADR-055: Billable usage metering and organization projection.
-- Day-one meters: seats, active_items, receipts, storage_bytes.
-- Products emit usage events through the outbox and project them per organization.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS metering;

CREATE TABLE IF NOT EXISTS metering.org_usage_projections (
    org_id uuid NOT NULL,
    meter text NOT NULL,
    value bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, meter),
    CONSTRAINT org_usage_meter_valid CHECK (meter IN ('seats', 'active_items', 'receipts', 'storage_bytes'))
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON metering.org_usage_projections;
CREATE POLICY tenant_isolation ON metering.org_usage_projections
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

CREATE TABLE IF NOT EXISTS metering.processed_events (
    envelope_id text PRIMARY KEY,
    org_id uuid NOT NULL,
    meter text NOT NULL,
    delta bigint NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now()
);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA metering TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA metering TO %I', app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA metering GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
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
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA metering REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA metering FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA metering FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-table -- rollback drops only the tables added by this migration
DROP TABLE IF EXISTS metering.processed_events;
-- squawk-ignore ban-drop-table -- rollback drops only the tables added by this migration
DROP TABLE IF EXISTS metering.org_usage_projections;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS metering;
