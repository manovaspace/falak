-- +goose Up
-- Server-side expense drafts (ADR-083, manovaspace/falak#470, #451).
-- Adds record_status ('draft' | 'posted'), relaxes NOT NULL on fields optional
-- in partial drafts while enforcing full required fields when posted, and adds
-- the append-only expenses.expense_audit table for audited draft deletion.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore adding-not-nullable-field -- constant default on existing table
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS record_status text NOT NULL DEFAULT 'posted',
  ADD COLUMN IF NOT EXISTS posted_at timestamptz,
  ADD COLUMN IF NOT EXISTS draft_paid_amount numeric(24,8),
  ADD COLUMN IF NOT EXISTS draft_payment_method text,
  ADD COLUMN IF NOT EXISTS draft_paid_at timestamptz,
  ADD COLUMN IF NOT EXISTS draft_paid_all boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS draft_step smallint NOT NULL DEFAULT 0;

-- Drop the unconditional > 0 checks on entered_amount and amount_minor_units so
-- partial drafts can leave them NULL; replaced below with conditional checks.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_entered_amount_check;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_amount_minor_units_check;

-- Defensive sweep in case PostgreSQL gave the inline column CHECKs another name.
-- +goose StatementBegin
DO $$
DECLARE
  con record;
BEGIN
  FOR con IN
    SELECT c.conname
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'expenses'
      AND t.relname = 'expenses'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ~ 'entered_amount > 0|amount_minor_units > 0'
      AND c.conname NOT IN ('expenses_amounts_positive_when_set', 'expenses_posted_fields_required')
  LOOP
    EXECUTE format('ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS %I', con.conname);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses
  ALTER COLUMN category_id DROP NOT NULL,
  ALTER COLUMN entered_amount DROP NOT NULL,
  ALTER COLUMN amount_minor_units DROP NOT NULL,
  ALTER COLUMN purchase_at DROP NOT NULL;

-- Lift FORCE ROW LEVEL SECURITY for the backfill and constraint validation,
-- then restore it immediately in the same migration transaction.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.expenses
SET posted_at = created_at
WHERE record_status = 'posted' AND posted_at IS NULL;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_record_status_check
    CHECK (record_status IN ('draft', 'posted')) NOT VALID,
  ADD CONSTRAINT expenses_draft_step_check
    CHECK (draft_step IN (0, 1)) NOT VALID,
  ADD CONSTRAINT expenses_draft_payment_method_check
    CHECK (draft_payment_method IS NULL OR draft_payment_method IN ('cash', 'card', 'transfer', 'cheque', 'other')) NOT VALID,
  ADD CONSTRAINT expenses_draft_paid_amount_check
    CHECK (draft_paid_amount IS NULL OR draft_paid_amount > 0) NOT VALID,
  ADD CONSTRAINT expenses_amounts_positive_when_set
    CHECK ((entered_amount IS NULL AND amount_minor_units IS NULL) OR (entered_amount > 0 AND amount_minor_units > 0)) NOT VALID,
  ADD CONSTRAINT expenses_posted_fields_required
    CHECK (
      record_status = 'draft' OR (
        category_id IS NOT NULL
        AND entered_amount IS NOT NULL AND entered_amount > 0
        AND amount_minor_units IS NOT NULL AND amount_minor_units > 0
        AND purchase_at IS NOT NULL
        AND draft_paid_amount IS NULL
        AND draft_payment_method IS NULL
        AND draft_paid_at IS NULL
      )
    ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_record_status_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_draft_step_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_draft_payment_method_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_draft_paid_amount_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_amounts_positive_when_set;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_posted_fields_required;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- Partial index for listing an author's or organization's open drafts.
-- squawk-ignore require-concurrent-index-creation -- starts empty (all existing rows are posted) inside transaction
CREATE INDEX IF NOT EXISTS expenses_org_drafts_idx
  ON expenses.expenses (org_id, uploader_subject, updated_at DESC, id DESC)
  WHERE record_status = 'draft';

-- Append-only audit table for draft deletions (and future expense audit events).
-- No foreign key to expenses.expenses so audit rows survive draft deletion.
CREATE TABLE IF NOT EXISTS expenses.expense_audit (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  actor_subject text NOT NULL CHECK (char_length(actor_subject) BETWEEN 1 AND 128),
  action text NOT NULL CHECK (action IN ('draft.deleted')),
  target_type text NOT NULL CHECK (target_type IN ('expense_draft')),
  target_id uuid NOT NULL,
  before jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- squawk-ignore require-concurrent-index-creation -- table is created empty in this transaction
CREATE INDEX IF NOT EXISTS expense_audit_org_created_idx
  ON expenses.expense_audit (org_id, created_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- table is created empty in this transaction
CREATE INDEX IF NOT EXISTS expense_audit_org_target_idx
  ON expenses.expense_audit (org_id, target_id, created_at DESC);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.expense_audit;
CREATE POLICY tenant_isolation ON expenses.expense_audit
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
CREATE FUNCTION expenses.expense_audit_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'expenses.expense_audit is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER expense_audit_append_only
  BEFORE UPDATE OR DELETE ON expenses.expense_audit
  FOR EACH ROW EXECUTE FUNCTION expenses.expense_audit_append_only();

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping expense_audit grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA expenses TO %I', app_role);
  EXECUTE format('REVOKE ALL ON expenses.expense_audit FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.expense_audit TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY before checking for draft rows and re-validating
-- legacy CHECK constraints as the table owner, then restore it below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.expenses WHERE record_status = 'draft') THEN
    RAISE EXCEPTION 'cannot roll back expense drafts: draft rows exist';
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS expense_audit_append_only ON expenses.expense_audit;
DROP FUNCTION IF EXISTS expenses.expense_audit_append_only();
DROP POLICY IF EXISTS tenant_isolation ON expenses.expense_audit;
-- squawk-ignore ban-drop-table -- rollback drops only the audit table added by this migration
DROP TABLE IF EXISTS expenses.expense_audit;

-- squawk-ignore require-concurrent-index-deletion -- rollback runs in a transaction; partial draft index
DROP INDEX IF EXISTS expenses.expenses_org_drafts_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback removes constraints added above
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_posted_fields_required,
  DROP CONSTRAINT IF EXISTS expenses_amounts_positive_when_set,
  DROP CONSTRAINT IF EXISTS expenses_draft_paid_amount_check,
  DROP CONSTRAINT IF EXISTS expenses_draft_payment_method_check,
  DROP CONSTRAINT IF EXISTS expenses_draft_step_check,
  DROP CONSTRAINT IF EXISTS expenses_record_status_check;

-- squawk-ignore prefer-robust-stmts -- verified zero draft rows above
ALTER TABLE expenses.expenses
  ALTER COLUMN category_id SET NOT NULL,
  ALTER COLUMN entered_amount SET NOT NULL,
  ALTER COLUMN amount_minor_units SET NOT NULL,
  ALTER COLUMN purchase_at SET NOT NULL;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_entered_amount_check CHECK (entered_amount > 0) NOT VALID,
  ADD CONSTRAINT expenses_amount_minor_units_check CHECK (amount_minor_units > 0) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_entered_amount_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_amount_minor_units_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback drops columns added above
ALTER TABLE expenses.expenses
  DROP COLUMN IF EXISTS draft_step,
  DROP COLUMN IF EXISTS draft_paid_all,
  DROP COLUMN IF EXISTS draft_paid_at,
  DROP COLUMN IF EXISTS draft_payment_method,
  DROP COLUMN IF EXISTS draft_paid_amount,
  DROP COLUMN IF EXISTS posted_at,
  DROP COLUMN IF EXISTS record_status;
