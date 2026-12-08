-- +goose Up
-- A wrong work log is voided, not deleted (manovaspace/falak#1176, decision 2026-12-08 item 3).
-- A void sets three columns on the row: when, by whom and the reason. The row and its trace
-- stay, and a voided log no longer counts for pay. The only change a row ever takes is that
-- void, once; every other column stays as it was written. The one-log-per-day rule now covers
-- live logs only, so the same engagement can record that day again after a void.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- small table altered in this transaction
ALTER TABLE people.work_logs
  ADD COLUMN IF NOT EXISTS voided_at timestamptz;
-- squawk-ignore prefer-robust-stmts -- small table altered in this transaction
ALTER TABLE people.work_logs
  ADD COLUMN IF NOT EXISTS voided_by_subject varchar(128);
-- squawk-ignore prefer-robust-stmts -- small table altered in this transaction
ALTER TABLE people.work_logs
  ADD COLUMN IF NOT EXISTS void_reason varchar(500);
-- A log is either live (no void columns) or voided with all three set, as payslips do.
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small table validated in transaction; no row is voided before this migration
ALTER TABLE people.work_logs
  DROP CONSTRAINT IF EXISTS work_logs_void_state_check,
  ADD CONSTRAINT work_logs_void_state_check CHECK (
    (voided_at IS NULL) = (void_reason IS NULL)
    AND (voided_at IS NULL) = (voided_by_subject IS NULL)
    AND (void_reason IS NULL OR char_length(btrim(void_reason)) BETWEEN 1 AND 500)
  );

-- One live log per engagement and day. A voided log does not hold the day, so the day can be
-- recorded again. The table-wide key from 00100 is replaced by this partial unique index.
ALTER TABLE people.work_logs DROP CONSTRAINT IF EXISTS work_logs_org_engagement_day_key;
-- squawk-ignore require-concurrent-index-creation -- small table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS work_logs_org_engagement_day_live_key
  ON people.work_logs (org_id, engagement_id, log_date)
  WHERE voided_at IS NULL;

-- A log is checked against its engagement when it is written: the engagement must be hourly
-- (minutes) or daily (shifts), a rate must be in effect on the log date, and the log date
-- must fall inside the engagement dates. The only update allowed is the void of a live log:
-- the void columns go from NULL to set, and every other column stays the same. Delete is
-- never allowed.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.work_logs_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  eng_type text;
  eng_starts date;
  eng_ends date;
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'people.work_logs is append-only: DELETE is not allowed';
  END IF;
  IF TG_OP = 'UPDATE' THEN
    IF OLD.voided_at IS NOT NULL THEN
      RAISE EXCEPTION 'work log % is void and cannot change', OLD.id;
    END IF;
    IF NEW.voided_at IS NULL THEN
      RAISE EXCEPTION 'work log % changes only by a void', OLD.id;
    END IF;
    IF ROW(NEW.id, NEW.org_id, NEW.engagement_id, NEW.party_id, NEW.site_id, NEW.log_date,
           NEW.minutes, NEW.shifts, NEW.note, NEW.recorded_by_subject, NEW.created_at)
       IS DISTINCT FROM
       ROW(OLD.id, OLD.org_id, OLD.engagement_id, OLD.party_id, OLD.site_id, OLD.log_date,
           OLD.minutes, OLD.shifts, OLD.note, OLD.recorded_by_subject, OLD.created_at) THEN
      RAISE EXCEPTION 'work log % can only change its void columns', OLD.id;
    END IF;
    RETURN NEW;
  END IF;
  IF NEW.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'work log % is recorded live; a void is set by an update', NEW.id;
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

-- Runtime role grants: a log is inserted and read, and a void sets only its three void columns.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT UPDATE (voided_at, voided_by_subject, void_reason) ON people.work_logs TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Refuses while a voided log exists, so a rollback cannot lose a void record. Take a dump
-- first. FORCE RLS is lifted only for this check so it sees every organization, then restored.
ALTER TABLE people.work_logs NO FORCE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM people.work_logs WHERE voided_at IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back work log voids: people.work_logs has voided rows; dump and clear them first';
  END IF;
END
$$;
-- +goose StatementEnd
ALTER TABLE people.work_logs FORCE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS people.work_logs_org_engagement_day_live_key;
ALTER TABLE people.work_logs
  ADD CONSTRAINT work_logs_org_engagement_day_key UNIQUE (org_id, engagement_id, log_date);

-- Restore the 00100 guard: no update or delete at all.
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

ALTER TABLE people.work_logs
  DROP CONSTRAINT IF EXISTS work_logs_void_state_check,
  DROP COLUMN IF EXISTS void_reason,
  DROP COLUMN IF EXISTS voided_by_subject,
  DROP COLUMN IF EXISTS voided_at;
