-- +goose Up
-- People payslips post money (manovaspace/falak#544, money design sections 11-12).
-- Approving a payslip posts one `out` expense entry of nature staff with
-- source (people, payslip, payslip id, version); paying it records a payment from a
-- money account against that entry. The payslip keeps the ids of both rows and the
-- version the entry was posted at, so a later change to the People document is
-- visible as "behind". No new tables: the grants and forced RLS of
-- people.payslips already cover these columns.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE people.payslips
  ADD COLUMN IF NOT EXISTS finance_entry_id uuid,
  ADD COLUMN IF NOT EXISTS finance_source_version integer CHECK (finance_source_version IS NULL OR finance_source_version >= 1),
  ADD COLUMN IF NOT EXISTS finance_payment_id uuid,
  ADD COLUMN IF NOT EXISTS money_account_id uuid,
  ADD COLUMN IF NOT EXISTS paid_at timestamptz,
  ADD COLUMN IF NOT EXISTS document_draft_hash varchar(64) CHECK (document_draft_hash IS NULL OR char_length(document_draft_hash) = 64);

-- Pay state is complete or absent: a paid payslip names its payment, its account and its instant.
ALTER TABLE people.payslips
  ADD CONSTRAINT payslips_paid_state_check CHECK (
    (status <> 'paid') OR (finance_payment_id IS NOT NULL AND money_account_id IS NOT NULL AND paid_at IS NOT NULL)
  );

-- One entry and one payment per payslip, per organization.
-- squawk-ignore require-concurrent-index-creation -- table is small and the index is created in the transaction
CREATE UNIQUE INDEX IF NOT EXISTS payslips_org_finance_entry_key
  ON people.payslips (org_id, finance_entry_id) WHERE finance_entry_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- table is small and the index is created in the transaction
CREATE UNIQUE INDEX IF NOT EXISTS payslips_org_finance_payment_key
  ON people.payslips (org_id, finance_payment_id) WHERE finance_payment_id IS NOT NULL;

-- A payslip posts at most one live entry: the database refuses a second posted salary
-- entry for the same payslip, even if the store check is bypassed.
-- squawk-ignore require-concurrent-index-creation -- expenses.expenses is written only inside this transaction for the new key
CREATE UNIQUE INDEX IF NOT EXISTS expenses_people_payslip_posted_key
  ON expenses.expenses (org_id, source_id)
  WHERE source_module = 'people' AND source_type = 'payslip' AND record_status = 'posted';

-- Revisions record the pay step and its reversal too.
ALTER TABLE people.payslip_revisions DROP CONSTRAINT IF EXISTS payslip_revisions_action_check;
ALTER TABLE people.payslip_revisions
  ADD CONSTRAINT payslip_revisions_action_check CHECK (action IN ('created', 'updated', 'approved', 'paid', 'payment_voided', 'voided'));

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Refuses while paid payslips, paid revisions or reversed payments exist: their
-- payments and revisions must not be lost by a rollback. Take a dump first (docs/migrations.md).
-- +goose StatementBegin
DO $$
DECLARE
  org_row record;
BEGIN
  -- Forced RLS hides rows unless app.org_id is set, so check each org in turn.
  FOR org_row IN SELECT org_id FROM provisioning.orgs ORDER BY org_id LOOP
    PERFORM set_config('app.org_id', org_row.org_id::text, true);
    IF EXISTS (SELECT 1 FROM people.payslips WHERE status = 'paid')
       OR EXISTS (SELECT 1 FROM people.payslip_revisions WHERE action IN ('paid', 'payment_voided')) THEN
      RAISE EXCEPTION 'cannot roll back payslip payments: paid payslips, paid or reversed revisions exist';
    END IF;
  END LOOP;
  PERFORM set_config('app.org_id', '', true);
END
$$;
-- +goose StatementEnd

DROP INDEX IF EXISTS expenses.expenses_people_payslip_posted_key;

ALTER TABLE people.payslip_revisions DROP CONSTRAINT IF EXISTS payslip_revisions_action_check;
ALTER TABLE people.payslip_revisions
  ADD CONSTRAINT payslip_revisions_action_check CHECK (action IN ('created', 'updated', 'approved', 'voided'));

ALTER TABLE people.payslips DROP CONSTRAINT IF EXISTS payslips_paid_state_check;
DROP INDEX IF EXISTS people.payslips_org_finance_payment_key;
DROP INDEX IF EXISTS people.payslips_org_finance_entry_key;
ALTER TABLE people.payslips
  DROP COLUMN IF EXISTS document_draft_hash,
  DROP COLUMN IF EXISTS paid_at,
  DROP COLUMN IF EXISTS money_account_id,
  DROP COLUMN IF EXISTS finance_payment_id,
  DROP COLUMN IF EXISTS finance_source_version,
  DROP COLUMN IF EXISTS finance_entry_id;
