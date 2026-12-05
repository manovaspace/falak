-- +goose Up
-- Fiscal periods and late corrections (ADR-088, milestone #460 slice 3,
-- manovaspace/falak#835). One row per organization per Jalali month, created when
-- the month is first closed. The Jalali year and month are data: the ledger reads
-- them from the business date (Asia/Tehran), not from a Gregorian range. A closed
-- period refuses postings; reopening it is a separate permission. A late correction
-- of a closed-period entry points at its original through corrects_source_id.
-- corrects_source_id is a journal entry of the same organization (a composite key),
-- null for every entry that is not a late correction.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS ledger.fiscal_periods (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  jalali_year integer NOT NULL CHECK (jalali_year BETWEEN 1 AND 9999),
  jalali_month integer NOT NULL CHECK (jalali_month BETWEEN 1 AND 12),
  status text NOT NULL CHECK (status IN ('open', 'closed')),
  closed_at timestamptz,
  closed_by text,
  reopened_at timestamptz,
  reopened_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT fiscal_periods_org_month_key UNIQUE (org_id, jalali_year, jalali_month),
  CONSTRAINT fiscal_periods_org_id_id_key UNIQUE (org_id, id)
);

-- Row-level security, as in 00103.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.fiscal_periods ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.fiscal_periods FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON ledger.fiscal_periods;
CREATE POLICY tenant_isolation ON ledger.fiscal_periods
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- The correction pointer on journal entries.
ALTER TABLE ledger.journal_entries ADD COLUMN IF NOT EXISTS corrects_source_id uuid;
ALTER TABLE ledger.journal_entries ADD CONSTRAINT journal_entries_not_self_corrects
  CHECK (corrects_source_id IS NULL OR corrects_source_id <> id);
-- The foreign key validation reads journal_entries under FORCE ROW LEVEL SECURITY.
-- A non-superuser owner has an empty app.org_id, which the tenant policy cannot cast
-- to uuid, so set a transaction-local nil org first. The new column is null on every
-- existing row, so nothing needs to be visible for the validation.
SELECT set_config('app.org_id', '00000000-0000-0000-0000-000000000000', true);
ALTER TABLE ledger.journal_entries ADD CONSTRAINT journal_entries_org_corrects_fkey
  FOREIGN KEY (org_id, corrects_source_id) REFERENCES ledger.journal_entries (org_id, id) ON DELETE RESTRICT;

-- Runtime role grants (the app role reads and writes the new table).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ledger.fiscal_periods TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The guard reads cross-tenant rows as the owner with no app.org_id, so it lifts
-- FORCE row-level security on the tables it reads and restores it afterwards only
-- on the tables that had it before (same shape as 00103).
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'ledger.fiscal_periods'::regclass,
      'ledger.journal_entries'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM ledger.fiscal_periods)
    OR EXISTS (SELECT 1 FROM ledger.journal_entries WHERE corrects_source_id IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back fiscal periods: period rows or late corrections exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

ALTER TABLE ledger.journal_entries DROP COLUMN IF EXISTS corrects_source_id;
DROP TABLE IF EXISTS ledger.fiscal_periods;
