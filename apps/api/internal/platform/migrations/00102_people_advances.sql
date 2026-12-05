-- +goose Up
-- Staff advances (manovaspace/falak#546, money design sections 3 and 7). An advance is an
-- `out` entry of nature financing (category slug staff_advance) paid from a money account;
-- it raises what the person owes on their current account. A payslip can carry an advance
-- settlement: the amount is kept here while the payslip is a draft, and when the payslip is
-- paid the settlement posts a financing `in` entry (the repayment) with a non-cash payment
-- and a non-cash payment against the salary entry, so the current account falls and the
-- salary entry is not left owing the settled amount. The settled amount is not paid in cash.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- A settlement is recorded in the payslip revisions as advance_set.
ALTER TABLE people.payslip_revisions DROP CONSTRAINT IF EXISTS payslip_revisions_action_check;
ALTER TABLE people.payslip_revisions
  ADD CONSTRAINT payslip_revisions_action_check CHECK (action IN ('created', 'updated', 'approved', 'paid', 'payment_voided', 'voided', 'advance_set'));

CREATE TABLE IF NOT EXISTS people.payslip_advance_settlements (
  org_id uuid NOT NULL,
  payslip_id uuid NOT NULL,
  party_id uuid NOT NULL,
  amount_minor_units bigint NOT NULL CHECK (amount_minor_units > 0 AND amount_minor_units % 10 = 0),
  repayment_entry_id uuid,
  repayment_payment_id uuid,
  offset_payment_id uuid,
  recorded_by_subject varchar(128) NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payslip_advance_settlements_pkey PRIMARY KEY (org_id, payslip_id),
  CONSTRAINT payslip_advance_settlements_payslip_fkey FOREIGN KEY (org_id, payslip_id)
    REFERENCES people.payslips (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payslip_advance_settlements_posted_state_check CHECK (
    (repayment_entry_id IS NULL) = (repayment_payment_id IS NULL)
    AND (repayment_entry_id IS NULL) = (offset_payment_id IS NULL)
  )
);

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_advance_settlements ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.payslip_advance_settlements FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.payslip_advance_settlements;
CREATE POLICY tenant_isolation ON people.payslip_advance_settlements
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants, as for the other payslip tables.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA people TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON people.payslip_advance_settlements TO %I', app_role);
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
  org_row record;
BEGIN
  -- Forced RLS hides rows unless app.org_id is set, so check each org in turn.
  FOR org_row IN SELECT org_id FROM provisioning.orgs ORDER BY org_id LOOP
    PERFORM set_config('app.org_id', org_row.org_id::text, true);
    IF EXISTS (SELECT 1 FROM people.payslip_advance_settlements)
       OR EXISTS (SELECT 1 FROM people.payslip_revisions WHERE action = 'advance_set') THEN
      RAISE EXCEPTION 'cannot roll back staff advances: settlements or advance revisions exist';
    END IF;
  END LOOP;
  PERFORM set_config('app.org_id', '', true);
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS people.payslip_advance_settlements;

ALTER TABLE people.payslip_revisions DROP CONSTRAINT IF EXISTS payslip_revisions_action_check;
ALTER TABLE people.payslip_revisions
  ADD CONSTRAINT payslip_revisions_action_check CHECK (action IN ('created', 'updated', 'approved', 'paid', 'payment_voided', 'voided'));
