-- +goose Up
-- Guarantee cheque register extensions on expenses.cheques and expenses.cheque_events
-- (Money doc §18.1, §18.3, §18.8; manovaspace/falak#606):
--   * Add optional site_id, guarantee_reason, and expected_return_on columns to
--     expenses.cheques with org-scoped site FK and strict payment-vs-guarantee
--     field & status constraints.
--   * Extend expenses.cheques.status with 'held' and 'enforced' (guarantees allow
--     only held, returned, enforced).
--   * Extend expenses.cheque_events.kind with 'enforce'.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on touched tables briefly while adding the
-- foreign key and validating constraints as table owner, then restore below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques
  ADD COLUMN IF NOT EXISTS site_id uuid,
  ADD COLUMN IF NOT EXISTS guarantee_reason text,
  ADD COLUMN IF NOT EXISTS expected_return_on date;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_org_site_fkey
    FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT cheques_guarantee_reason_check
    CHECK (guarantee_reason IS NULL OR guarantee_reason IN ('rent_deposit', 'employment', 'contract')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_org_site_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_guarantee_reason_check;

-- Replace status and direction-status checks so payment cheques keep their
-- exact lifecycle while guarantee cheques allow only held, returned, enforced.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replacing status check in transaction
ALTER TABLE expenses.cheques
  DROP CONSTRAINT IF EXISTS cheques_status_check,
  DROP CONSTRAINT IF EXISTS cheques_direction_status_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_status_check CHECK (status IN (
    'drafted', 'registered', 'delivered',
    'received', 'confirmed', 'deposited',
    'cleared', 'bounced', 'transferred', 'cancelled', 'returned',
    'held', 'enforced'
  )) NOT VALID,
  ADD CONSTRAINT cheques_direction_status_check CHECK (
    (
      purpose = 'payment' AND (
        (direction = 'issued' AND status IN ('drafted', 'registered', 'delivered', 'cleared', 'bounced', 'cancelled', 'returned'))
        OR (direction = 'received' AND status IN ('received', 'confirmed', 'deposited', 'cleared', 'bounced', 'transferred', 'returned'))
      )
    )
    OR
    (
      purpose = 'guarantee' AND status IN ('held', 'returned', 'enforced')
    )
  ) NOT VALID,
  ADD CONSTRAINT cheques_guarantee_fields_check CHECK (
    (
      purpose = 'payment'
      AND guarantee_reason IS NULL
      AND expected_return_on IS NULL
    )
    OR
    (
      purpose = 'guarantee'
      AND guarantee_reason IN ('rent_deposit', 'employment', 'contract')
      AND expected_return_on IS NOT NULL
      AND (
        (direction = 'issued' AND payee_party_id IS NOT NULL)
        OR (direction = 'received' AND drawer_party_id IS NOT NULL)
      )
    )
  ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_status_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_direction_status_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_guarantee_fields_check;

-- Restore FORCE ROW LEVEL SECURITY on touched tables immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;

-- Extend append-only cheque_events kinds with 'enforce'.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replacing kind check in transaction
ALTER TABLE expenses.cheque_events
  DROP CONSTRAINT IF EXISTS cheque_events_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheque_events
  ADD CONSTRAINT cheque_events_kind_check CHECK (kind IN (
    'created', 'register', 'deliver', 'confirm', 'deposit',
    'clear', 'bounce', 'transfer', 'cancel', 'return', 'reverse_bounce', 'follow_up',
    'enforce'
  )) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events VALIDATE CONSTRAINT cheque_events_kind_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS cheques_org_guarantee_return_idx
  ON expenses.cheques (org_id, status, expected_return_on ASC, id ASC)
  WHERE purpose = 'guarantee';

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS cheques_org_site_idx
  ON expenses.cheques (org_id, site_id)
  WHERE site_id IS NOT NULL;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.cheques WHERE purpose = 'guarantee')
    OR EXISTS (SELECT 1 FROM expenses.cheques WHERE site_id IS NOT NULL OR guarantee_reason IS NOT NULL OR expected_return_on IS NOT NULL)
    OR EXISTS (SELECT 1 FROM expenses.cheque_events WHERE kind = 'enforce') THEN
    RAISE EXCEPTION 'cannot roll back guarantee_cheques: guarantee cheque rows or events exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added above
DROP INDEX IF EXISTS expenses.cheques_org_site_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added above
DROP INDEX IF EXISTS expenses.cheques_org_guarantee_return_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring prior kind check
ALTER TABLE expenses.cheque_events
  DROP CONSTRAINT IF EXISTS cheque_events_kind_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheque_events
  ADD CONSTRAINT cheque_events_kind_check CHECK (kind IN (
    'created', 'register', 'deliver', 'confirm', 'deposit',
    'clear', 'bounce', 'transfer', 'cancel', 'return', 'reverse_bounce', 'follow_up'
  )) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events VALIDATE CONSTRAINT cheque_events_kind_check;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- restoring prior cheque checks
ALTER TABLE expenses.cheques
  DROP CONSTRAINT IF EXISTS cheques_guarantee_fields_check,
  DROP CONSTRAINT IF EXISTS cheques_direction_status_check,
  DROP CONSTRAINT IF EXISTS cheques_status_check,
  DROP CONSTRAINT IF EXISTS cheques_guarantee_reason_check,
  DROP CONSTRAINT IF EXISTS cheques_org_site_fkey;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_status_check CHECK (status IN (
    'drafted', 'registered', 'delivered',
    'received', 'confirmed', 'deposited',
    'cleared', 'bounced', 'transferred', 'cancelled', 'returned'
  )) NOT VALID,
  ADD CONSTRAINT cheques_direction_status_check CHECK (
    (direction = 'issued' AND status IN ('drafted', 'registered', 'delivered', 'cleared', 'bounced', 'cancelled', 'returned'))
    OR (direction = 'received' AND status IN ('received', 'confirmed', 'deposited', 'cleared', 'bounced', 'transferred', 'returned'))
  ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_status_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_direction_status_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE expenses.cheques
  DROP COLUMN IF EXISTS expected_return_on,
  DROP COLUMN IF EXISTS guarantee_reason,
  DROP COLUMN IF EXISTS site_id;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
