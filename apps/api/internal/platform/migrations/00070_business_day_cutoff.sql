-- +goose Up
-- Organization business-day cut-off hour and optional per-site override
-- (Money doc §17, §21; owner answer 25; manovaspace/falak#525).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS structure.org_settings (
    org_id uuid PRIMARY KEY,
    business_day_cutoff time NOT NULL DEFAULT '04:00:00' CHECK (date_part('second', business_day_cutoff) = 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites ADD COLUMN IF NOT EXISTS business_day_cutoff time;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE structure.sites
    ADD CONSTRAINT sites_business_day_cutoff_check
    CHECK (business_day_cutoff IS NULL OR date_part('second', business_day_cutoff) = 0) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites VALIDATE CONSTRAINT sites_business_day_cutoff_check;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON structure.org_settings TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.org_settings ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.org_settings FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON structure.org_settings;
CREATE POLICY tenant_isolation ON structure.org_settings
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON structure.org_settings FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON structure.org_settings;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS structure.org_settings;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops the constraint added above
ALTER TABLE structure.sites DROP CONSTRAINT IF EXISTS sites_business_day_cutoff_check;
-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes business_day_cutoff column added above
ALTER TABLE structure.sites DROP COLUMN IF EXISTS business_day_cutoff;
