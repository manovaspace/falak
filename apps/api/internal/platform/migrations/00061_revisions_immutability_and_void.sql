-- +goose Up
-- Expense terminal void state, revision immutability trigger/grants, and
-- complete insert-only + void-once payment trigger (ADR-083, manovaspace/falak#488).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- a. Terminal void state on expenses.expenses.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS voided_at timestamptz,
  ADD COLUMN IF NOT EXISTS voided_by_subject varchar(128),
  ADD COLUMN IF NOT EXISTS void_reason varchar(200);

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_record_status_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_record_status_check
    CHECK (record_status IN ('draft', 'posted', 'void')) NOT VALID,
  ADD CONSTRAINT expenses_void_fields_check
    CHECK (
      (record_status = 'void') = (voided_at IS NOT NULL)
      AND (voided_at IS NULL) = (voided_by_subject IS NULL)
      AND (void_reason IS NULL OR char_length(btrim(void_reason)) BETWEEN 3 AND 200)
    ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_record_status_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_void_fields_check;

-- b. Allow 'voided' revision action and enforce DB-level immutability on
-- expenses.expense_revisions (trigger + append-only grants + forced RLS).
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expense_revisions DROP CONSTRAINT IF EXISTS expense_revisions_action_check;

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
      AND t.relname = 'expense_revisions'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ~ 'payment_voided'
      AND c.conname <> 'expense_revisions_action_check'
  LOOP
    EXECUTE format('ALTER TABLE expenses.expense_revisions DROP CONSTRAINT IF EXISTS %I', con.conname);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_revisions
  ADD CONSTRAINT expense_revisions_action_check
    CHECK (action IN ('created', 'updated', 'restored', 'payment_recorded', 'payment_voided', 'voided')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions VALIDATE CONSTRAINT expense_revisions_action_check;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.expense_revisions_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'expenses.expense_revisions is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS expense_revisions_append_only ON expenses.expense_revisions;
CREATE TRIGGER expense_revisions_append_only
  BEFORE UPDATE OR DELETE ON expenses.expense_revisions
  FOR EACH ROW EXECUTE FUNCTION expenses.expense_revisions_append_only();

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping revision grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('REVOKE ALL ON expenses.expense_revisions FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.expense_revisions TO %I', app_role);
  EXECUTE format('REVOKE ALL ON expenses.expense_audit FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.expense_audit TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- c. Tighten expenses.expense_payments insert-only + void-once trigger to cover
-- org_id, request_hash, site_id, and reject non-void updates.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.expense_payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'expense_payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'expense_payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.voided_at IS NULL THEN
    RAISE EXCEPTION 'expense_payments is append-only: payment % may only be updated to void it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.expense_id IS DISTINCT FROM OLD.expense_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
    OR NEW.request_hash IS DISTINCT FROM OLD.request_hash
    OR NEW.site_id IS DISTINCT FROM OLD.site_id
  THEN
    RAISE EXCEPTION 'expense_payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY briefly while checking for voided rows as the
-- owner role, then restore it immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.expenses WHERE record_status = 'void') THEN
    RAISE EXCEPTION 'cannot roll back void expenses: voided rows exist';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.expense_revisions WHERE action = 'voided') THEN
    RAISE EXCEPTION 'cannot roll back void revisions: voided revision rows exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.expense_payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'expense_payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'expense_payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.expense_id IS DISTINCT FROM OLD.expense_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
  THEN
    RAISE EXCEPTION 'expense_payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS expense_revisions_append_only ON expenses.expense_revisions;
-- squawk-ignore ban-drop-function -- rollback drops the trigger function added above
DROP FUNCTION IF EXISTS expenses.expense_revisions_append_only();

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores previous action constraint
ALTER TABLE expenses.expense_revisions DROP CONSTRAINT IF EXISTS expense_revisions_action_check;
-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expense_revisions
  ADD CONSTRAINT expense_revisions_action_check
    CHECK (action IN ('created', 'updated', 'restored', 'payment_recorded', 'payment_voided')) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_revisions VALIDATE CONSTRAINT expense_revisions_action_check;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores previous status constraint
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_void_fields_check,
  DROP CONSTRAINT IF EXISTS expenses_record_status_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_record_status_check
    CHECK (record_status IN ('draft', 'posted')) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_record_status_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback drops columns added above
ALTER TABLE expenses.expenses
  DROP COLUMN IF EXISTS void_reason,
  DROP COLUMN IF EXISTS voided_by_subject,
  DROP COLUMN IF EXISTS voided_at;
