-- +goose Up
-- Link finance payments to payment cheques (Money doc §6, §7, §18.3–18.4;
-- manovaspace/falak#604):
--   * Add nullable cheque_id to expenses.payments with org-scoped FK to
--     expenses.cheques and require method = 'cheque' whenever cheque_id is set.
--   * Enforce at most one non-voided payment per (org_id, cheque_id, direction)
--     so an issued/received cheque cannot double-pay in the same direction
--     while a transferred received cheque may link an out payment.
--   * Extend expenses.payments_append_only() to keep cheque_id immutable.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on touched tables briefly while adding
-- the foreign key and validating constraints as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments
  ADD COLUMN IF NOT EXISTS cheque_id uuid;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.payments
  ADD CONSTRAINT payments_org_cheque_fkey
    FOREIGN KEY (org_id, cheque_id) REFERENCES expenses.cheques (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT payments_cheque_id_requires_cheque_method_check
    CHECK (cheque_id IS NULL OR method = 'cheque') NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments VALIDATE CONSTRAINT payments_org_cheque_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments VALIDATE CONSTRAINT payments_cheque_id_requires_cheque_method_check;

-- Restore FORCE ROW LEVEL SECURITY on touched tables immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS payments_org_cheque_idx
  ON expenses.payments (org_id, cheque_id)
  WHERE cheque_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- partial unique index added in transaction
CREATE UNIQUE INDEX IF NOT EXISTS payments_org_cheque_direction_active_uq
  ON expenses.payments (org_id, cheque_id, direction)
  WHERE voided_at IS NULL AND cheque_id IS NOT NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.voided_at IS NULL THEN
    RAISE EXCEPTION 'payments is append-only: payment % may only be updated to void it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.direction IS DISTINCT FROM OLD.direction
    OR NEW.money_account_id IS DISTINCT FROM OLD.money_account_id
    OR NEW.cheque_id IS DISTINCT FROM OLD.cheque_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.counterparty_party_id IS DISTINCT FROM OLD.counterparty_party_id
    OR NEW.payment_detail_id IS DISTINCT FROM OLD.payment_detail_id
    OR NEW.site_id IS DISTINCT FROM OLD.site_id
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
    OR NEW.request_hash IS DISTINCT FROM OLD.request_hash
  THEN
    RAISE EXCEPTION 'payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.payments WHERE cheque_id IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back cheque_payments: cheque-linked payments exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.voided_at IS NULL THEN
    RAISE EXCEPTION 'payments is append-only: payment % may only be updated to void it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.direction IS DISTINCT FROM OLD.direction
    OR NEW.money_account_id IS DISTINCT FROM OLD.money_account_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.counterparty_party_id IS DISTINCT FROM OLD.counterparty_party_id
    OR NEW.payment_detail_id IS DISTINCT FROM OLD.payment_detail_id
    OR NEW.site_id IS DISTINCT FROM OLD.site_id
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
    OR NEW.request_hash IS DISTINCT FROM OLD.request_hash
  THEN
    RAISE EXCEPTION 'payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS expenses.payments_org_cheque_direction_active_uq;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS expenses.payments_org_cheque_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.payments
  DROP CONSTRAINT IF EXISTS payments_cheque_id_requires_cheque_method_check,
  DROP CONSTRAINT IF EXISTS payments_org_cheque_fkey;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes column added above
ALTER TABLE expenses.payments
  DROP COLUMN IF EXISTS cheque_id;
