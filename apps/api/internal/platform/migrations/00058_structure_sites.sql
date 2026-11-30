-- +goose Up
-- Core structure.sites table and mandatory site_id on inventory.locations (ADR-080).
-- Every existing organization receives one initial active site «مرکز اصلی», and
-- every existing inventory location is backfilled to its organization's default site.
--
-- Edited in place (2026-11-30): this migration failed and rolled back on the
-- shared demo database (where migrations run as the non-superuser table owner
-- without BYPASSRLS) because ENABLE/FORCE RLS on structure.sites ran before the
-- cross-tenant backfill UPDATE on inventory.locations. RLS on structure.sites
-- and FORCE RLS on inventory.locations are now applied after the backfill and
-- foreign-key validation complete inside the same transaction.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS structure;

CREATE TABLE IF NOT EXISTS structure.sites (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    name varchar(120) NOT NULL CHECK (char_length(btrim(name)) > 0),
    type varchar(30) NOT NULL CHECK (type IN ('branch', 'production', 'warehouse', 'office', 'virtual')),
    active boolean NOT NULL DEFAULT TRUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sites_org_id_id_key UNIQUE (org_id, id)
);

-- squawk-ignore require-concurrent-index-creation -- the table is created empty in this transaction
CREATE INDEX IF NOT EXISTS sites_org_active_idx ON structure.sites (org_id, active, created_at, id);

-- Lift FORCE ROW LEVEL SECURITY temporarily for the cross-tenant backfill inside
-- this migration transaction (migration runs as table owner), then restore it.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.locations NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

INSERT INTO structure.sites (id, org_id, name, type, active)
SELECT gen_random_uuid(), orgs.org_id, 'مرکز اصلی', 'branch', TRUE
FROM (
    SELECT org_id FROM provisioning.orgs WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM inventory.locations WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM identity.roles WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM expenses.expenses WHERE org_id IS NOT NULL
    UNION
    SELECT NULLIF(current_setting('falak.default_org_id', true), '')::uuid
) AS orgs(org_id)
WHERE orgs.org_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM structure.sites s WHERE s.org_id = orgs.org_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.roles FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA structure TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA structure TO %I', app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA structure GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.locations ADD COLUMN IF NOT EXISTS site_id uuid;

-- Backfill every existing location to its organization's initial site while
-- structure.sites has RLS disabled and inventory.locations has FORCE RLS lifted.
UPDATE inventory.locations l
SET site_id = (
    SELECT s.id
    FROM structure.sites s
    WHERE s.org_id = l.org_id
    ORDER BY s.created_at, s.id
    LIMIT 1
)
WHERE l.site_id IS NULL;

-- squawk-ignore prefer-robust-stmts -- backfilled every existing row above
ALTER TABLE inventory.locations ALTER COLUMN site_id SET NOT NULL;

-- squawk-ignore prefer-robust-stmts -- validated right below inside the same transaction
ALTER TABLE inventory.locations
    ADD CONSTRAINT locations_org_site_fkey
    FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.locations VALIDATE CONSTRAINT locations_org_site_fkey;

-- squawk-ignore require-concurrent-index-creation -- existing tenant catalog tables are small and updated in a transaction
CREATE INDEX IF NOT EXISTS locations_org_site_idx ON inventory.locations (org_id, site_id);

-- Enforce tenant isolation on structure.sites and restore FORCE RLS on
-- inventory.locations only after all cross-tenant reads and constraint
-- validations in this transaction are complete.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON structure.sites;
CREATE POLICY tenant_isolation ON structure.sites
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.locations FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore require-concurrent-index-creation, prefer-robust-stmts -- rollback removes the index added above
DROP INDEX IF EXISTS inventory.locations_org_site_idx;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops the FK added above
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_org_site_fkey;
-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes site_id column added above
ALTER TABLE inventory.locations DROP COLUMN IF EXISTS site_id;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA structure REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA structure FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA structure FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON structure.sites;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS structure.sites;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS structure;
