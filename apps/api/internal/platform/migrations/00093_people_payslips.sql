-- +goose Up
-- People payslips (manovaspace/falak#543): one payslip per employee and period in
-- draft, approved, paid or void, its lines, and the append-only revisions the shared
-- Recorder writes. Pay is still computed from the People document; these rows record
-- what a generation produced. There is no backfill: the document holds no pay records.
-- Amounts are Rial minor units (currency IRR, ten Rials per Toman), as in expenses.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Composite tenant key for the payslip -> engagement foreign key below.
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- additive key on a small table in this transaction
ALTER TABLE parties.engagements
  ADD CONSTRAINT engagements_org_id_id_key UNIQUE (org_id, id);

CREATE TABLE IF NOT EXISTS people.payslips (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  period varchar(7) NOT NULL CHECK (period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  employee_id varchar(64) NOT NULL CHECK (char_length(btrim(employee_id)) BETWEEN 1 AND 64),
  party_id uuid NOT NULL,
  engagement_id uuid NOT NULL,
  status varchar(16) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'paid', 'void')),
  allowance_minor_units numeric(30,0) NOT NULL,
  gross_minor_units numeric(30,0) NOT NULL,
  kpi_bonus_minor_units numeric(30,0) NOT NULL,
  deduction_minor_units numeric(30,0) NOT NULL,
  net_minor_units numeric(30,0) NOT NULL,
  note varchar(500) CHECK (note IS NULL OR char_length(note) <= 500),
  void_reason varchar(500) CHECK (void_reason IS NULL OR char_length(btrim(void_reason)) BETWEEN 1 AND 500),
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payslips_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT payslips_org_party_fkey FOREIGN KEY (org_id, party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payslips_org_engagement_fkey FOREIGN KEY (org_id, engagement_id)
    REFERENCES parties.engagements (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payslips_void_state_check CHECK ((status = 'void') = (void_reason IS NOT NULL))
);

-- At most one live (non-void) payslip per employee and period.
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS payslips_org_employee_period_live_key
  ON people.payslips (org_id, employee_id, period) WHERE status <> 'void';

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payslips_org_period_idx
  ON people.payslips (org_id, period, employee_id);

CREATE TABLE IF NOT EXISTS people.payslip_lines (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  payslip_id uuid NOT NULL,
  position integer NOT NULL CHECK (position >= 1),
  kind varchar(16) NOT NULL CHECK (kind IN ('base', 'allowance', 'kpi_bonus', 'deduction')),
  code varchar(64) NOT NULL CHECK (char_length(btrim(code)) BETWEEN 1 AND 64),
  amount_minor_units numeric(30,0) NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payslip_lines_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT payslip_lines_org_payslip_position_key UNIQUE (org_id, payslip_id, position),
  CONSTRAINT payslip_lines_org_payslip_fkey FOREIGN KEY (org_id, payslip_id)
    REFERENCES people.payslips (org_id, id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS people.payslip_revisions (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  payslip_id uuid NOT NULL,
  revision integer NOT NULL CHECK (revision >= 1),
  parent_revision integer CHECK (parent_revision IS NULL OR parent_revision >= 1),
  restored_from integer,
  action varchar(32) NOT NULL CHECK (action IN ('created', 'updated', 'approved', 'voided')),
  actor_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  snapshot jsonb NOT NULL,
  changes jsonb NOT NULL DEFAULT '[]'::jsonb,
  details jsonb,
  CONSTRAINT payslip_revisions_org_payslip_fkey FOREIGN KEY (org_id, payslip_id)
    REFERENCES people.payslips (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payslip_revisions_org_payslip_rev_key UNIQUE (org_id, payslip_id, revision)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payslip_revisions_org_payslip_idx
  ON people.payslip_revisions (org_id, payslip_id, revision DESC);

-- Revisions are append-only.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.payslip_revisions_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'people.payslip_revisions is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payslip_revisions_append_only ON people.payslip_revisions;
CREATE TRIGGER payslip_revisions_append_only
  BEFORE UPDATE OR DELETE ON people.payslip_revisions
  FOR EACH ROW EXECUTE FUNCTION people.payslip_revisions_append_only();

-- A payslip that is not a draft refuses edits: its amounts, party, engagement,
-- period and note are frozen, it cannot go back to draft, a void one stays void,
-- and only a draft can be deleted. Status changes between approved, paid and void
-- are checked by the store.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.payslips_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    IF OLD.status <> 'draft' THEN
      RAISE EXCEPTION 'payslip % is %: only a draft payslip can be deleted', OLD.id, OLD.status;
    END IF;
    RETURN OLD;
  END IF;
  IF OLD.status <> 'draft' AND (
       NEW.period, NEW.employee_id, NEW.party_id, NEW.engagement_id,
       NEW.allowance_minor_units, NEW.gross_minor_units, NEW.kpi_bonus_minor_units,
       NEW.deduction_minor_units, NEW.net_minor_units, NEW.note
     ) IS DISTINCT FROM (
       OLD.period, OLD.employee_id, OLD.party_id, OLD.engagement_id,
       OLD.allowance_minor_units, OLD.gross_minor_units, OLD.kpi_bonus_minor_units,
       OLD.deduction_minor_units, OLD.net_minor_units, OLD.note
     ) THEN
    RAISE EXCEPTION 'payslip % is %: its amounts and details cannot change', OLD.id, OLD.status;
  END IF;
  IF OLD.status <> 'draft' AND NEW.status = 'draft' THEN
    RAISE EXCEPTION 'payslip % is %: it cannot return to draft', OLD.id, OLD.status;
  END IF;
  IF OLD.status = 'void' AND NEW.status <> 'void' THEN
    RAISE EXCEPTION 'payslip % is void and stays void', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payslips_guard ON people.payslips;
CREATE TRIGGER payslips_guard
  BEFORE UPDATE OR DELETE ON people.payslips
  FOR EACH ROW EXECUTE FUNCTION people.payslips_guard();

-- Lines belong to a draft payslip only: they can be written while the payslip is a draft.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION people.payslip_lines_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  parent_status text;
  parent_id uuid;
  parent_org uuid;
BEGIN
  IF TG_OP = 'DELETE' THEN
    parent_id := OLD.payslip_id;
    parent_org := OLD.org_id;
  ELSE
    parent_id := NEW.payslip_id;
    parent_org := NEW.org_id;
  END IF;
  SELECT p.status INTO parent_status
  FROM people.payslips p
  WHERE p.org_id = parent_org AND p.id = parent_id;
  IF parent_status IS DISTINCT FROM 'draft' THEN
    RAISE EXCEPTION 'payslip lines change only while the payslip is a draft (payslip %)', parent_id;
  END IF;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payslip_lines_guard ON people.payslip_lines;
CREATE TRIGGER payslip_lines_guard
  BEFORE INSERT OR UPDATE OR DELETE ON people.payslip_lines
  FOR EACH ROW EXECUTE FUNCTION people.payslip_lines_guard();

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslips ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslips FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.payslips;
CREATE POLICY tenant_isolation ON people.payslips
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.payslip_lines;
CREATE POLICY tenant_isolation ON people.payslip_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_revisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.payslip_revisions;
CREATE POLICY tenant_isolation ON people.payslip_revisions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants. Revisions are SELECT and INSERT only.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA people TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON people.payslips TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON people.payslip_lines TO %I', app_role);
    EXECUTE format('REVOKE ALL ON people.payslip_revisions FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON people.payslip_revisions TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Refuses while payslips exist, so a rollback cannot lose pay records. Take a dump
-- first (docs/migrations.md, people-payslips-rollback). FORCE RLS is lifted only so
-- the check sees every organization; the transaction restores nothing it needs.
ALTER TABLE people.payslips NO FORCE ROW LEVEL SECURITY;
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM people.payslips) THEN
    RAISE EXCEPTION 'cannot roll back payslips: people.payslips has rows; dump and clear them first';
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payslip_lines_guard ON people.payslip_lines;
DROP TRIGGER IF EXISTS payslips_guard ON people.payslips;
DROP TRIGGER IF EXISTS payslip_revisions_append_only ON people.payslip_revisions;
DROP TABLE IF EXISTS people.payslip_revisions;
DROP TABLE IF EXISTS people.payslip_lines;
DROP TABLE IF EXISTS people.payslips;
DROP FUNCTION IF EXISTS people.payslip_lines_guard();
DROP FUNCTION IF EXISTS people.payslips_guard();
DROP FUNCTION IF EXISTS people.payslip_revisions_append_only();

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- restoring the parties table as 00063 left it
ALTER TABLE parties.engagements DROP CONSTRAINT IF EXISTS engagements_org_id_id_key;
