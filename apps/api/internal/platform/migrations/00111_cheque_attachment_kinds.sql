-- +goose Up
-- Extend expenses.attachments.kind to allow front_photo, back_photo, and
-- sayad_screenshot for cheque attachments (manovaspace/falak#1231).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY briefly while replacing and validating the CHECK constraint.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- widen kind enum inside transaction
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.attachments
  ADD CONSTRAINT attachments_kind_check
    CHECK (kind IN (
      'receipt',
      'other',
      'non_payment_certificate',
      'front_photo',
      'back_photo',
      'sayad_screenshot'
    )) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_kind_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM expenses.attachments
    WHERE kind IN ('front_photo', 'back_photo', 'sayad_screenshot')
  ) THEN
    RAISE EXCEPTION 'cannot roll back cheque_attachment_kinds: attachments with front_photo, back_photo, or sayad_screenshot exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00086 kind check
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.attachments
  ADD CONSTRAINT attachments_kind_check
    CHECK (kind IN ('receipt', 'other', 'non_payment_certificate')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_kind_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;
