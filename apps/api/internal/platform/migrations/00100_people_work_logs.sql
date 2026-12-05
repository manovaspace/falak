-- +goose Up
-- Hourly and daily pay (manovaspace/falak#545, money design section 10.3). An hourly or
-- daily engagement is paid from a rate history: people.engagement_rates holds each rate with
-- the date it takes effect, so a rate change mid-period is a new row, never an edit. The rate
-- is per hour for hourly engagements and per shift for daily ones. people.work_logs records
-- what a party worked at one site on one day under one engagement. Logs and rates are
-- append-only. The triggers check each row against its engagement (type, dates, rate in
-- effect), which a foreign key alone cannot. Amounts are Rial minor units (currency IRR), as
-- in people.payslips. parties.engagements gets one unique key and no column change.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- A payslip line can carry the pay of work logs (kind 'work'), added to the check that 00093
-- wrote. The new value only widens the set, so existing lines stay valid.
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small table validated in transaction; existing rows satisfy the wider set
ALTER TABLE people.payslip_lines
  DROP CONSTRAINT IF EXISTS payslip_lines_kind_check,
  ADD CONSTRAINT payslip_lines_kind_check CHECK (kind IN ('base', 'allowance', 'kpi_bonus', 'deduction', 'work'));

-- Composite key so a work log can name its engagement together with its party and site.
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- additive key on a small table in this transaction
ALTER TABLE parties.engagements
  DROP CONSTRAINT IF EXISTS engagements_org_id_party_site_key,
  ADD CONSTRAINT engagements_org_id_party_site_key UNIQUE (org_id, id, party_id, site_id);

CREATE TABLE IF NOT EXISTS people.engagement_rates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  engagement_id uuid NOT NULL,
  effective_from date NOT NULL,
  rate_minor_units numeric(30,0) NOT NULL CHECK (rate_minor_units >= 0),
  created_by_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT engagement_rates_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT engagement_rates_org_engagement_from_key UNIQUE (org_id, engagement_id, effective_from),
  CONSTRAINT engagement_rates_org_engagement_fkey FOREIGN KEY (org_id, engagement_id)
    REFERENCES parties.engagements (org_id, id) ON DELETE RESTRICT
);

-- A rate row belongs to an hourly or daily engagement only.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.engagement_rates_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  eng_type text;
BEGIN
  IF TG_OP <> 'INSERT' THEN
    RAISE EXCEPTION 'people.engagement_rates is append-only: % is not allowed', TG_OP;
  END IF;
  SELECT e.type INTO eng_type
  FROM parties.engagements e
  WHERE e.org_id = NEW.org_id AND e.id = NEW.engagement_id;
  IF eng_type IS NULL OR eng_type NOT IN ('hourly', 'daily') THEN
    RAISE EXCEPTION 'engagement % is not hourly or daily and carries no rate', NEW.engagement_id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS engagement_rates_guard ON people.engagement_rates;
CREATE TRIGGER engagement_rates_guard
  BEFORE INSERT OR UPDATE OR DELETE ON people.engagement_rates
  FOR EACH ROW EXECUTE FUNCTION people.engagement_rates_guard();

CREATE TABLE IF NOT EXISTS people.work_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  engagement_id uuid NOT NULL,
  party_id uuid NOT NULL,
  site_id uuid NOT NULL,
  log_date date NOT NULL,
  minutes integer CHECK (minutes IS NULL OR minutes BETWEEN 1 AND 1440),
  shifts integer CHECK (shifts IS NULL OR shifts BETWEEN 1 AND 10),
  note varchar(500) CHECK (note IS NULL OR char_length(note) <= 500),
  recorded_by_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT work_logs_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT work_logs_quantity_check CHECK ((minutes IS NULL) <> (shifts IS NULL)),
  CONSTRAINT work_logs_org_engagement_day_key UNIQUE (org_id, engagement_id, log_date),
  CONSTRAINT work_logs_org_engagement_fkey FOREIGN KEY (org_id, engagement_id, party_id, site_id)
    REFERENCES parties.engagements (org_id, id, party_id, site_id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS work_logs_org_site_date_idx
  ON people.work_logs (org_id, site_id, log_date);

-- A log is checked against its engagement when it is written: the engagement must be hourly
-- (minutes) or daily (shifts), a rate must be in effect on the log date, and the log date
-- must fall inside the engagement dates.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.work_logs_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  eng_type text;
  eng_starts date;
  eng_ends date;
BEGIN
  IF TG_OP <> 'INSERT' THEN
    RAISE EXCEPTION 'people.work_logs is append-only: % is not allowed', TG_OP;
  END IF;
  SELECT e.type, e.starts_on, e.ends_on
    INTO eng_type, eng_starts, eng_ends
  FROM parties.engagements e
  WHERE e.org_id = NEW.org_id AND e.id = NEW.engagement_id;
  IF NOT EXISTS (
    SELECT 1 FROM people.engagement_rates r
    WHERE r.org_id = NEW.org_id AND r.engagement_id = NEW.engagement_id AND r.effective_from <= NEW.log_date
  ) THEN
    RAISE EXCEPTION 'work log for engagement % cannot be recorded: no rate is in effect on %', NEW.engagement_id, NEW.log_date;
  END IF;
  IF eng_type = 'hourly' AND NEW.minutes IS NULL THEN
    RAISE EXCEPTION 'hourly engagement % records minutes, not shifts', NEW.engagement_id;
  END IF;
  IF eng_type = 'daily' AND NEW.shifts IS NULL THEN
    RAISE EXCEPTION 'daily engagement % records shifts, not minutes', NEW.engagement_id;
  END IF;
  IF (eng_starts IS NOT NULL AND NEW.log_date < eng_starts)
     OR (eng_ends IS NOT NULL AND NEW.log_date > eng_ends) THEN
    RAISE EXCEPTION 'work log date % is outside engagement %', NEW.log_date, NEW.engagement_id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS work_logs_guard ON people.work_logs;
CREATE TRIGGER work_logs_guard
  BEFORE INSERT OR UPDATE OR DELETE ON people.work_logs
  FOR EACH ROW EXECUTE FUNCTION people.work_logs_guard();

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.engagement_rates ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.engagement_rates FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.engagement_rates;
CREATE POLICY tenant_isolation ON people.engagement_rates
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.work_logs ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.work_logs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.work_logs;
CREATE POLICY tenant_isolation ON people.work_logs
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants: logs are inserted and read, never changed or removed.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA people TO %I', app_role);
    EXECUTE format('REVOKE ALL ON people.work_logs FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON people.work_logs TO %I', app_role);
    EXECUTE format('REVOKE ALL ON people.engagement_rates FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON people.engagement_rates TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Refuses while logs exist, so a rollback cannot lose hours or shifts. Take a dump first.
-- FORCE RLS is lifted only so the check sees every organization.
ALTER TABLE people.work_logs NO FORCE ROW LEVEL SECURITY;
ALTER TABLE people.engagement_rates NO FORCE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM people.work_logs) OR EXISTS (SELECT 1 FROM people.engagement_rates) THEN
    RAISE EXCEPTION 'cannot roll back work logs: people.work_logs or people.engagement_rates has rows; dump and clear them first';
  END IF;
END
$$;
-- +goose StatementEnd

-- Restore the 00093 kind set; refuse while a work line exists, so no line is lost.
-- +goose StatementBegin
DO $$
DECLARE
  org_row record;
BEGIN
  -- Forced RLS hides rows unless app.org_id is set, so check each org in turn.
  FOR org_row IN SELECT org_id FROM provisioning.orgs ORDER BY org_id LOOP
    PERFORM set_config('app.org_id', org_row.org_id::text, true);
    IF EXISTS (SELECT 1 FROM people.payslip_lines WHERE kind = 'work') THEN
      RAISE EXCEPTION 'cannot roll back work logs: people.payslip_lines has work lines; regenerate or void those payslips first';
    END IF;
  END LOOP;
  PERFORM set_config('app.org_id', '', true);
END
$$;
-- +goose StatementEnd
ALTER TABLE people.payslip_lines
  DROP CONSTRAINT IF EXISTS payslip_lines_kind_check,
  ADD CONSTRAINT payslip_lines_kind_check CHECK (kind IN ('base', 'allowance', 'kpi_bonus', 'deduction'));

DROP TRIGGER IF EXISTS work_logs_guard ON people.work_logs;
DROP TRIGGER IF EXISTS engagement_rates_guard ON people.engagement_rates;
DROP TABLE IF EXISTS people.work_logs;
DROP TABLE IF EXISTS people.engagement_rates;
DROP FUNCTION IF EXISTS people.work_logs_guard();
DROP FUNCTION IF EXISTS people.engagement_rates_guard();

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring the parties table as 00093 left it
ALTER TABLE parties.engagements DROP CONSTRAINT IF EXISTS engagements_org_id_party_site_key;
