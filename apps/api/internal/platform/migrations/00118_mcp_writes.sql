-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.mcp_settings (
    org_id uuid PRIMARY KEY,
    writes_enabled boolean NOT NULL DEFAULT false,
    max_write_amount_minor_units bigint NULL CHECK (max_write_amount_minor_units IS NULL OR max_write_amount_minor_units >= 0),
    updated_by text NOT NULL DEFAULT '' CHECK (char_length(updated_by) <= 256),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE identity.mcp_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.mcp_settings FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS mcp_settings_org_isolation ON identity.mcp_settings;
CREATE POLICY mcp_settings_org_isolation ON identity.mcp_settings
    USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
    WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);

ALTER TABLE identity.mcp_audit
    ADD COLUMN IF NOT EXISTS entity_type text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS entity_id text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS idempotency_key text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS confirmation_ref text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS amount_minor_units bigint NULL;

-- squawk-ignore require-concurrent-index-creation -- narrow partial index on idempotency_key
CREATE INDEX IF NOT EXISTS mcp_audit_org_idempotency_idx
    ON identity.mcp_audit (org_id, idempotency_key, created_at DESC)
    WHERE idempotency_key <> '';

-- +goose StatementBegin
DO $$
DECLARE
    app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
        EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE ON identity.mcp_settings TO %I', app_role);
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP INDEX IF EXISTS identity.mcp_audit_org_idempotency_idx;
ALTER TABLE identity.mcp_audit
    DROP COLUMN IF EXISTS amount_minor_units,
    DROP COLUMN IF EXISTS confirmation_ref,
    DROP COLUMN IF EXISTS idempotency_key,
    DROP COLUMN IF EXISTS entity_id,
    DROP COLUMN IF EXISTS entity_type;
DROP TABLE IF EXISTS identity.mcp_settings;
