-- +goose Up
-- Assets module (equipment and fixed assets): schema assets, asset classes,
-- assets, the append-only asset_events history, the append-only asset_revisions
-- companion table written by the shared revisions Recorder, RLS on every table,
-- and the 'assets' entitlement registration (design 2026-11-27-assets-module.md).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS assets;

CREATE TABLE IF NOT EXISTS assets.asset_classes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 120),
  useful_life_months integer CHECK (useful_life_months IS NULL OR useful_life_months > 0),
  depreciation_method text NOT NULL DEFAULT 'none' CHECK (depreciation_method IN ('none', 'straight_line')),
  residual_percent integer CHECK (residual_percent IS NULL OR residual_percent BETWEEN 0 AND 100),
  service_interval_days integer CHECK (service_interval_days IS NULL OR service_interval_days > 0),
  is_active boolean NOT NULL DEFAULT true,
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_classes_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT asset_classes_org_name_key UNIQUE (org_id, name)
);

CREATE TABLE IF NOT EXISTS assets.assets (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  class_id uuid NOT NULL,
  code text NOT NULL CHECK (char_length(btrim(code)) BETWEEN 1 AND 40),
  name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 160),
  brand text CHECK (brand IS NULL OR char_length(brand) <= 120),
  model text CHECK (model IS NULL OR char_length(model) <= 120),
  serial text CHECK (serial IS NULL OR char_length(btrim(serial)) BETWEEN 1 AND 120),
  site_id uuid NOT NULL,
  location_label text CHECK (location_label IS NULL OR char_length(location_label) <= 120),
  custodian_party_id uuid,
  ownership text NOT NULL CHECK (ownership IN ('owned', 'leased', 'landlord', 'owner_lent')),
  acquired_on date NOT NULL,
  acquisition text NOT NULL CHECK (acquisition IN ('purchase', 'opening', 'owner_contribution', 'donation', 'found')),
  cost_minor_units bigint CHECK (cost_minor_units IS NULL OR cost_minor_units >= 0),
  quantity integer NOT NULL DEFAULT 1 CHECK (quantity >= 1),
  warranty_until date,
  insured_until date,
  insurance_ref text CHECK (insurance_ref IS NULL OR char_length(insurance_ref) <= 120),
  status text NOT NULL DEFAULT 'in_service' CHECK (status IN ('in_service', 'in_repair', 'idle', 'disposed', 'lost')),
  status_at timestamptz NOT NULL DEFAULT now(),
  disposal_kind text CHECK (disposal_kind IS NULL OR disposal_kind IN ('sale', 'scrap', 'donation', 'return_to_supplier', 'write_off')),
  notes text CHECK (notes IS NULL OR char_length(notes) <= 2000),
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT assets_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT assets_org_code_key UNIQUE (org_id, code),
  CONSTRAINT assets_org_class_fkey FOREIGN KEY (org_id, class_id)
    REFERENCES assets.asset_classes (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT assets_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT assets_org_custodian_fkey FOREIGN KEY (org_id, custodian_party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT assets_disposal_check CHECK ((status = 'disposed') = (disposal_kind IS NOT NULL)),
  CONSTRAINT assets_unit_check CHECK (
    quantity = 1 OR (serial IS NULL AND custodian_party_id IS NULL AND warranty_until IS NULL)
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS assets_org_site_status_idx
  ON assets.assets (org_id, site_id, status, code);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS assets_org_class_idx
  ON assets.assets (org_id, class_id);

CREATE TABLE IF NOT EXISTS assets.asset_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('acquired', 'edited', 'moved', 'assigned', 'status_changed', 'disposed')),
  occurred_at timestamptz NOT NULL DEFAULT now(),
  actor_subject varchar(128) NOT NULL CHECK (char_length(actor_subject) BETWEEN 1 AND 128),
  from_site_id uuid,
  to_site_id uuid,
  from_location_label text,
  to_location_label text,
  from_custodian_party_id uuid,
  to_custodian_party_id uuid,
  from_status text,
  to_status text,
  disposal_kind text,
  note text CHECK (note IS NULL OR char_length(note) <= 1000),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_events_org_asset_fkey FOREIGN KEY (org_id, asset_id)
    REFERENCES assets.assets (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS asset_events_org_asset_idx
  ON assets.asset_events (org_id, asset_id, occurred_at, id);

CREATE TABLE IF NOT EXISTS assets.asset_revisions (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  revision integer NOT NULL CHECK (revision >= 1),
  parent_revision integer CHECK (parent_revision IS NULL OR parent_revision >= 1),
  restored_from integer,
  action varchar(32) NOT NULL CHECK (action IN ('created', 'updated')),
  actor_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  snapshot jsonb NOT NULL,
  changes jsonb NOT NULL DEFAULT '[]'::jsonb,
  details jsonb,
  CONSTRAINT asset_revisions_org_asset_fkey FOREIGN KEY (org_id, asset_id)
    REFERENCES assets.assets (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_revisions_org_asset_rev_key UNIQUE (org_id, asset_id, revision)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS asset_revisions_org_asset_idx
  ON assets.asset_revisions (org_id, asset_id, revision DESC);

-- Append-only: history rows and revisions are never updated or deleted.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION assets.append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION '% is append-only: % is not allowed', TG_TABLE_SCHEMA || '.' || TG_TABLE_NAME, TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS asset_events_append_only ON assets.asset_events;
CREATE TRIGGER asset_events_append_only
  BEFORE UPDATE OR DELETE ON assets.asset_events
  FOR EACH ROW EXECUTE FUNCTION assets.append_only();

DROP TRIGGER IF EXISTS asset_revisions_append_only ON assets.asset_revisions;
CREATE TRIGGER asset_revisions_append_only
  BEFORE UPDATE OR DELETE ON assets.asset_revisions
  FOR EACH ROW EXECUTE FUNCTION assets.append_only();

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_classes ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_classes FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_classes;
CREATE POLICY tenant_isolation ON assets.asset_classes
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.assets ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.assets FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.assets;
CREATE POLICY tenant_isolation ON assets.assets
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_events FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_events;
CREATE POLICY tenant_isolation ON assets.asset_events
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_revisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_revisions;
CREATE POLICY tenant_isolation ON assets.asset_revisions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Register the 'assets' entitlement in the module checks and plan list.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small reference table updated in transaction
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales', 'assets'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS plans_modules_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small catalog table updated in transaction
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people', 'sales', 'assets']::text[]);

-- The pilot plan gets the module, as sales did in 00069. Existing organizations
-- keep their org_modules rows until someone enables the module for them.
UPDATE entitlements.plans
SET modules = array_append(modules, 'assets'),
    updated_at = now()
WHERE key = 'pilot'
  AND NOT ('assets' = ANY(modules));

-- Runtime role grants. Revisions and events are SELECT, INSERT only.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA assets TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.asset_classes TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.assets TO %I', app_role);
    EXECUTE format('REVOKE ALL ON assets.asset_events FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON assets.asset_events TO %I', app_role);
    EXECUTE format('REVOKE ALL ON assets.asset_revisions FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON assets.asset_revisions TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The guard reads cross-tenant rows as the owner with no app.org_id, so it
-- lifts FORCE ROW LEVEL SECURITY on the tables it reads and restores FORCE
-- afterwards only on the tables that had it before (same shape as 00069).
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'entitlements.org_modules'::regclass,
      'entitlements.module_requests'::regclass,
      'assets.assets'::regclass,
      'assets.asset_classes'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM entitlements.org_modules WHERE module = 'assets') THEN
    RAISE EXCEPTION 'cannot roll back assets module: entitlements.org_modules has assets rows';
  END IF;
  IF EXISTS (SELECT 1 FROM entitlements.module_requests WHERE module = 'assets') THEN
    RAISE EXCEPTION 'cannot roll back assets module: entitlements.module_requests has assets rows';
  END IF;
  IF EXISTS (SELECT 1 FROM assets.assets) OR EXISTS (SELECT 1 FROM assets.asset_classes) THEN
    RAISE EXCEPTION 'cannot roll back assets module: asset rows exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

UPDATE entitlements.plans
SET modules = array_remove(modules, 'assets'),
    updated_at = now()
WHERE 'assets' = ANY(modules);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.plans DROP CONSTRAINT IF EXISTS plans_modules_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.plans
  ADD CONSTRAINT plans_modules_check CHECK (modules <@ ARRAY['inventory', 'finance', 'people', 'sales']::text[]);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.module_requests DROP CONSTRAINT IF EXISTS module_requests_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.module_requests
  ADD CONSTRAINT module_requests_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales'));

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.org_modules DROP CONSTRAINT IF EXISTS org_modules_module_valid;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring 00069 check
ALTER TABLE entitlements.org_modules
  ADD CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance', 'people', 'sales'));

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA assets FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA assets FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS asset_revisions_append_only ON assets.asset_revisions;
DROP TRIGGER IF EXISTS asset_events_append_only ON assets.asset_events;
DROP TABLE IF EXISTS assets.asset_revisions;
DROP TABLE IF EXISTS assets.asset_events;
DROP TABLE IF EXISTS assets.assets;
DROP TABLE IF EXISTS assets.asset_classes;
DROP FUNCTION IF EXISTS assets.append_only();
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS assets;
