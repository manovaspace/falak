-- +goose Up
-- Cheque bounce metadata, non-payment certificate attachments, follow-up fields,
-- bank-fee linkage, and discrepancy linkage (Money doc §15, §18.4, §18.5, §18.7;
-- manovaspace/falak#605):
--   * Extend expenses.attachments to allow owner_type = 'cheque' and kind = 'non_payment_certificate'
--     with a stored generated cheque_id column and org-scoped FK to expenses.cheques.
--   * Add bounce_reason, bounced_on, non_payment_certificate_attachment_id, follow_up_note,
--     follow_up_on, bank_fee_entry_id, and discrepancy_id to expenses.cheques.
--   * Allow 'follow_up' in expenses.cheque_events.kind so follow-up updates write events.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY briefly while adding cross-table FKs and validating constraints.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

-- 1. Extend expenses.attachments for cheque attachments.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- widen owner_type and kind enums inside transaction
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_owner_type_check,
  DROP CONSTRAINT IF EXISTS attachments_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.attachments
  ADD COLUMN IF NOT EXISTS cheque_id uuid GENERATED ALWAYS AS (CASE WHEN owner_type = 'cheque' THEN owner_id END) STORED,
  ADD CONSTRAINT attachments_org_id_id_key UNIQUE (org_id, id),
  ADD CONSTRAINT attachments_owner_type_check
    CHECK (owner_type IN ('entry', 'cheque')) NOT VALID,
  ADD CONSTRAINT attachments_kind_check
    CHECK (kind IN ('receipt', 'other', 'non_payment_certificate')) NOT VALID,
  ADD CONSTRAINT attachments_org_cheque_fkey
    FOREIGN KEY (org_id, cheque_id) REFERENCES expenses.cheques (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_owner_type_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_kind_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments VALIDATE CONSTRAINT attachments_org_cheque_fkey;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS attachments_org_cheque_idx
  ON expenses.attachments (org_id, cheque_id)
  WHERE cheque_id IS NOT NULL;

-- 2. Add bounce, certificate, follow-up, bank fee, and discrepancy fields to expenses.cheques.
-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD COLUMN IF NOT EXISTS bounce_reason text,
  ADD COLUMN IF NOT EXISTS bounced_on date,
  ADD COLUMN IF NOT EXISTS non_payment_certificate_attachment_id uuid,
  ADD COLUMN IF NOT EXISTS follow_up_note text,
  ADD COLUMN IF NOT EXISTS follow_up_on date,
  ADD COLUMN IF NOT EXISTS bank_fee_entry_id uuid,
  ADD COLUMN IF NOT EXISTS discrepancy_id uuid;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_bounce_reason_len_check
    CHECK (bounce_reason IS NULL OR char_length(bounce_reason) <= 1000) NOT VALID,
  ADD CONSTRAINT cheques_follow_up_note_len_check
    CHECK (follow_up_note IS NULL OR char_length(follow_up_note) <= 2000) NOT VALID,
  ADD CONSTRAINT cheques_org_certificate_attachment_fkey
    FOREIGN KEY (org_id, non_payment_certificate_attachment_id) REFERENCES expenses.attachments (org_id, id) ON DELETE SET NULL NOT VALID,
  ADD CONSTRAINT cheques_org_bank_fee_entry_fkey
    FOREIGN KEY (org_id, bank_fee_entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_bounce_reason_len_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_follow_up_note_len_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_org_certificate_attachment_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_org_bank_fee_entry_fkey;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS cheques_org_discrepancy_idx
  ON expenses.cheques (org_id, discrepancy_id)
  WHERE discrepancy_id IS NOT NULL;

-- 3. Allow follow_up events in expenses.cheque_events.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- widen kind enum inside transaction
ALTER TABLE expenses.cheque_events
  DROP CONSTRAINT IF EXISTS cheque_events_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheque_events
  ADD CONSTRAINT cheque_events_kind_check
    CHECK (kind IN (
      'created', 'register', 'deliver', 'confirm', 'deposit',
      'clear', 'bounce', 'transfer', 'cancel', 'return', 'reverse_bounce', 'follow_up'
    )) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events VALIDATE CONSTRAINT cheque_events_kind_check;

-- Restore FORCE ROW LEVEL SECURITY immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM expenses.attachments
    WHERE owner_type = 'cheque' OR kind = 'non_payment_certificate'
  ) THEN
    RAISE EXCEPTION 'cannot roll back cheque_bounce_follow_up: cheque attachments exist';
  END IF;
  IF EXISTS (
    SELECT 1 FROM expenses.cheques
    WHERE bounce_reason IS NOT NULL
       OR bounced_on IS NOT NULL
       OR non_payment_certificate_attachment_id IS NOT NULL
       OR follow_up_note IS NOT NULL
       OR follow_up_on IS NOT NULL
       OR bank_fee_entry_id IS NOT NULL
       OR discrepancy_id IS NOT NULL
  ) THEN
    RAISE EXCEPTION 'cannot roll back cheque_bounce_follow_up: bounce or follow-up metadata exists';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.cheque_events WHERE kind = 'follow_up') THEN
    RAISE EXCEPTION 'cannot roll back cheque_bounce_follow_up: follow_up cheque_events exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00083 check constraint
ALTER TABLE expenses.cheque_events
  DROP CONSTRAINT IF EXISTS cheque_events_kind_check;

-- squawk-ignore prefer-robust-stmts -- rollback restores 00083 check constraint
ALTER TABLE expenses.cheque_events
  ADD CONSTRAINT cheque_events_kind_check
    CHECK (kind IN (
      'created', 'register', 'deliver', 'confirm', 'deposit',
      'clear', 'bounce', 'transfer', 'cancel', 'return', 'reverse_bounce'
    ));

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS expenses.cheques_org_discrepancy_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.cheques
  DROP CONSTRAINT IF EXISTS cheques_org_bank_fee_entry_fkey,
  DROP CONSTRAINT IF EXISTS cheques_org_certificate_attachment_fkey,
  DROP CONSTRAINT IF EXISTS cheques_follow_up_note_len_check,
  DROP CONSTRAINT IF EXISTS cheques_bounce_reason_len_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE expenses.cheques
  DROP COLUMN IF EXISTS discrepancy_id,
  DROP COLUMN IF EXISTS bank_fee_entry_id,
  DROP COLUMN IF EXISTS follow_up_on,
  DROP COLUMN IF EXISTS follow_up_note,
  DROP COLUMN IF EXISTS non_payment_certificate_attachment_id,
  DROP COLUMN IF EXISTS bounced_on,
  DROP COLUMN IF EXISTS bounce_reason;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS expenses.attachments_org_cheque_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00067 constraints
ALTER TABLE expenses.attachments
  DROP CONSTRAINT IF EXISTS attachments_org_cheque_fkey,
  DROP CONSTRAINT IF EXISTS attachments_kind_check,
  DROP CONSTRAINT IF EXISTS attachments_owner_type_check,
  DROP CONSTRAINT IF EXISTS attachments_org_id_id_key;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes generated column added above
ALTER TABLE expenses.attachments
  DROP COLUMN IF EXISTS cheque_id;

-- squawk-ignore prefer-robust-stmts -- rollback restores 00067 check constraints
ALTER TABLE expenses.attachments
  ADD CONSTRAINT attachments_owner_type_check CHECK (owner_type IN ('entry')),
  ADD CONSTRAINT attachments_kind_check CHECK (kind IN ('receipt', 'other'));

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events FORCE ROW LEVEL SECURITY;
