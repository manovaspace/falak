-- +goose Up
-- Extend expenses.attachments to allow owner_type = 'payment' with a stored
-- generated payment_id column and org-scoped FK to expenses.payments
-- (manovaspace/falak#1440).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY briefly while adding cross-table FK and validating constraints.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- widen owner_type enum inside transaction
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_owner_type_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.attachments
  ADD COLUMN IF NOT EXISTS payment_id uuid GENERATED ALWAYS AS (CASE WHEN owner_type = 'payment' THEN owner_id END) STORED,
  ADD CONSTRAINT attachments_owner_type_check
    CHECK (owner_type IN ('entry', 'cheque', 'payment')) NOT VALID,
  ADD CONSTRAINT attachments_org_payment_fkey
    FOREIGN KEY (org_id, payment_id) REFERENCES expenses.payments (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_owner_type_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_org_payment_fkey;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS attachments_org_payment_idx
  ON expenses.attachments (org_id, payment_id)
  WHERE payment_id IS NOT NULL;

-- Restore FORCE ROW LEVEL SECURITY immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM expenses.attachments
    WHERE owner_type = 'payment'
  ) THEN
    RAISE EXCEPTION 'cannot roll back payment_attachments: payment attachments exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS expenses.attachments_org_payment_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00086 constraints
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_org_payment_fkey,
  DROP CONSTRAINT IF EXISTS attachments_owner_type_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes generated column added above
ALTER TABLE expenses.attachments
  DROP COLUMN IF EXISTS payment_id;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.attachments
  ADD CONSTRAINT attachments_owner_type_check
    CHECK (owner_type IN ('entry', 'cheque')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_owner_type_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;
