-- +goose Up
-- Falak roles granted with an invitation. POST /members/invites may name one
-- Falak role for a member-tier invitation. The role is stored here, keyed by the
-- Orbit invitation id, and granted when the invitation is accepted through
-- Falak. The row is deleted after the grant and when the invitation is revoked.
-- The role must exist in the same organization; deleting the role removes the
-- stored invitation roles with it.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.invite_roles (
  org_id uuid NOT NULL,
  invite_id text NOT NULL CHECK (char_length(invite_id) BETWEEN 1 AND 128),
  role_key text NOT NULL,
  created_by text NOT NULL CHECK (char_length(created_by) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, invite_id),
  CONSTRAINT invite_roles_org_role_fkey FOREIGN KEY (org_id, role_key)
    REFERENCES identity.roles (org_id, key) ON DELETE CASCADE
);

-- Supports the cascade from identity.roles and the role lookup by key.
-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction; the table is created in this migration and empty
CREATE INDEX IF NOT EXISTS invite_roles_org_role_idx
  ON identity.invite_roles (org_id, role_key);

-- Same policy shape as 00029: FORCE applies it to the table owner too.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON identity.invite_roles;
CREATE POLICY tenant_isolation ON identity.invite_roles
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Default privileges from 00030 and 00037 cover only roles that existed when
-- they ran. Grant the runtime role explicitly, as 00043 does, so a runtime role
-- introduced later is complete after one migrate up. FORCE row-level security
-- still applies to every statement the role runs.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping invite_roles grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.invite_roles TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rolling back the migration discards only the invitation roles it added
DROP TABLE IF EXISTS identity.invite_roles;
