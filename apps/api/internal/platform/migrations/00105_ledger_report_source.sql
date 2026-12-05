-- +goose Up
-- Report source flag (ADR-088, milestone #460 slice 4, manovaspace/falak#836).
-- One row per organization that reads its reports from the ledger journal. The
-- default is the entry-based path ('entries'); a missing row means 'entries'.
-- The flag changes where reports read their numbers, never the numbers
-- themselves once parity holds.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS ledger.report_settings (
  org_id uuid PRIMARY KEY,
  report_source text NOT NULL DEFAULT 'entries' CHECK (report_source IN ('entries', 'ledger')),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.report_settings ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.report_settings FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON ledger.report_settings;
CREATE POLICY tenant_isolation ON ledger.report_settings
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ledger.report_settings TO %I', app_role);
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
    EXECUTE format('REVOKE ALL ON ledger.report_settings FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS ledger.report_settings;
