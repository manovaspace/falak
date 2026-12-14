-- +goose Up
-- Append-only, tenant-isolated audit log for every delegated MCP tool call
-- (both allowed and denied decisions). Captures metadata, argument SHA-256
-- digest, and unmasked sensitivity categories without persisting raw PII or secrets.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.mcp_audit (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  subject text NOT NULL,
  client_id text NOT NULL,
  connection_id text NOT NULL,
  tool_name text NOT NULL,
  arguments_digest text NOT NULL,
  scopes text[] NOT NULL DEFAULT '{}',
  decision text NOT NULL CHECK (decision IN ('allowed', 'denied')),
  deny_reason text NOT NULL DEFAULT '',
  unmasked_categories text[] NOT NULL DEFAULT '{}',
  row_count integer NOT NULL DEFAULT 0,
  duration_ms integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS mcp_audit_org_created_idx
  ON identity.mcp_audit (org_id, created_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS mcp_audit_org_subject_created_idx
  ON identity.mcp_audit (org_id, subject, created_at DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS mcp_audit_org_decision_created_idx
  ON identity.mcp_audit (org_id, decision, created_at DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS mcp_audit_org_tool_created_idx
  ON identity.mcp_audit (org_id, tool_name, created_at DESC);

ALTER TABLE identity.mcp_audit ENABLE ROW LEVEL SECURITY;
ALTER TABLE identity.mcp_audit FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON identity.mcp_audit;
CREATE POLICY tenant_isolation ON identity.mcp_audit
  USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
  WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);

-- +goose StatementBegin
CREATE FUNCTION identity.mcp_audit_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'identity.mcp_audit is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER mcp_audit_append_only
  BEFORE UPDATE OR DELETE ON identity.mcp_audit
  FOR EACH ROW EXECUTE FUNCTION identity.mcp_audit_append_only();

-- +goose StatementBegin
DO $$
DECLARE
    app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
        EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
        EXECUTE format('GRANT SELECT, INSERT ON identity.mcp_audit TO %I', app_role);
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP TRIGGER IF EXISTS mcp_audit_append_only ON identity.mcp_audit;
DROP FUNCTION IF EXISTS identity.mcp_audit_append_only();
DROP POLICY IF EXISTS tenant_isolation ON identity.mcp_audit;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS identity.mcp_audit;
