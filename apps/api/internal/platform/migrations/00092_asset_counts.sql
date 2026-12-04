-- +goose Up
-- Asset counts (اموال‌گردانی): one count per site, the lines recorded against
-- it, and the one-open-count-per-site rule. Closing a count writes discrepancies
-- through the discrepancies port; asset changes happen only on resolution
-- (design 2026-11-27-assets-module.md section 7). Every table is tenant-keyed,
-- forced under RLS, and granted like 00089.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS assets.asset_counts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  site_id uuid NOT NULL,
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
  opened_by varchar(128) NOT NULL CHECK (char_length(btrim(opened_by)) BETWEEN 1 AND 128),
  opened_at timestamptz NOT NULL DEFAULT now(),
  closed_by varchar(128) CHECK (closed_by IS NULL OR char_length(btrim(closed_by)) BETWEEN 1 AND 128),
  closed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_counts_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT asset_counts_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_counts_closed_check CHECK (
    (status = 'closed') = (closed_at IS NOT NULL AND closed_by IS NOT NULL)
  )
);

-- At most one open count per site and organization.
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS asset_counts_one_open_per_site
  ON assets.asset_counts (org_id, site_id) WHERE status = 'open';

CREATE TABLE IF NOT EXISTS assets.asset_count_lines (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  count_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  result text NOT NULL CHECK (result IN ('found', 'missing', 'damaged', 'wrong_location', 'unexpected')),
  note text CHECK (note IS NULL OR char_length(note) <= 1000),
  found_location_label text CHECK (found_location_label IS NULL OR char_length(found_location_label) <= 120),
  recorded_by varchar(128) NOT NULL CHECK (char_length(btrim(recorded_by)) BETWEEN 1 AND 128),
  recorded_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_count_lines_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT asset_count_lines_org_count_asset_key UNIQUE (org_id, count_id, asset_id),
  CONSTRAINT asset_count_lines_org_count_fkey FOREIGN KEY (org_id, count_id)
    REFERENCES assets.asset_counts (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_count_lines_org_asset_fkey FOREIGN KEY (org_id, asset_id)
    REFERENCES assets.assets (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_count_lines_wrong_location_check CHECK (
    result <> 'wrong_location' OR found_location_label IS NOT NULL
  )
);

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_counts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_counts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_counts;
CREATE POLICY tenant_isolation ON assets.asset_counts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_count_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_count_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_count_lines;
CREATE POLICY tenant_isolation ON assets.asset_count_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants, same shape as 00089.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.asset_counts TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.asset_count_lines TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Same guard shape as 00089: lift FORCE on the tables it reads as the owner,
-- refuse when counts exist, then restore FORCE only where it was set before.
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'assets.asset_counts'::regclass,
      'assets.asset_count_lines'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM assets.asset_counts) OR EXISTS (SELECT 1 FROM assets.asset_count_lines) THEN
    RAISE EXCEPTION 'cannot roll back asset counts: count rows exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS assets.asset_count_lines;
DROP TABLE IF EXISTS assets.asset_counts;
