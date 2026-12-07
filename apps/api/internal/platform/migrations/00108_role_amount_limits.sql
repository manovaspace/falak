-- +goose Up
-- Organization-wide default amount limit per role (manovaspace/falak#1102).
-- identity.role_amount_limits holds the default for each role that has an amount
-- limit concept (cashier today). A row with a NULL value means "no limit" at the
-- organization level; a missing row falls back to the code constant.
-- Assignments and invitations gain max_amount_source: 'explicit' keeps the stored
-- value, 'org_default' inherits the organization default at check time. For an
-- inheriting row the stored value is a snapshot of the effective limit, so a
-- previous binary still reads a capped value, never NULL (unlimited).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The backfill below reads and writes across organizations as the owner. The
-- tables it touches lose FORCE RLS for this transaction only and get it back
-- before the migration ends. The new table is created and seeded before RLS is
-- enabled on it.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments
  ADD COLUMN IF NOT EXISTS max_amount_source text NOT NULL DEFAULT 'explicit'
    CHECK (max_amount_source IN ('explicit', 'org_default'));

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles
  ADD COLUMN IF NOT EXISTS max_amount_source text NOT NULL DEFAULT 'explicit'
    CHECK (max_amount_source IN ('explicit', 'org_default'));

-- Existing cashier rows that hold the old constant inherit the organization
-- default from now on. Every other stored value stays explicit.
UPDATE identity.role_assignments
SET max_amount_source = 'org_default'
WHERE role_key = 'cashier' AND max_amount_minor_units = 100000000;

UPDATE identity.invite_roles
SET max_amount_source = 'org_default'
WHERE role_key = 'cashier' AND max_amount_minor_units = 100000000;

CREATE TABLE IF NOT EXISTS identity.role_amount_limits (
  org_id uuid NOT NULL,
  role_key text NOT NULL CHECK (char_length(role_key) BETWEEN 1 AND 64),
  max_amount_minor_units bigint CHECK (max_amount_minor_units IS NULL OR max_amount_minor_units >= 0),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by text NOT NULL CHECK (char_length(btrim(updated_by)) BETWEEN 1 AND 256),
  PRIMARY KEY (org_id, role_key)
);

-- Seed the cashier default with the constant every existing organization has
-- today. The organization set is every organization that owns identity rows or
-- a provisioning row.
INSERT INTO identity.role_amount_limits (org_id, role_key, max_amount_minor_units, updated_by)
SELECT o.org_id, 'cashier', 100000000, 'migration-00108'
FROM (
  SELECT org_id FROM identity.role_assignments
  UNION SELECT org_id FROM identity.invite_roles
  UNION SELECT org_id FROM identity.roles
  UNION SELECT org_id FROM provisioning.orgs
) o
ON CONFLICT (org_id, role_key) DO NOTHING;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs FORCE ROW LEVEL SECURITY;

-- Row-level security: tenant-owned and forced, the same policy as 00029.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_amount_limits ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_amount_limits FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON identity.role_amount_limits;
CREATE POLICY tenant_isolation ON identity.role_amount_limits
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants, same shape as 00092.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.role_amount_limits TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Dropping the table discards the organization defaults. Inheriting rows keep
-- their snapshot value in max_amount_minor_units, so a previous binary reads the
-- limit that was in effect; only the source marker goes away.
DROP TABLE IF EXISTS identity.role_amount_limits;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles DROP COLUMN IF EXISTS max_amount_source;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments DROP COLUMN IF EXISTS max_amount_source;
