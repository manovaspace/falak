-- +goose Up
-- Expand-first step for simplifying MoneyAccount kinds:
-- petty_cash becomes a composable flag (`is_petty_cash`) on bank_account / cash_box.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE expenses.accounts
  ADD COLUMN IF NOT EXISTS is_petty_cash boolean NOT NULL DEFAULT false;

-- Lift FORCE ROW LEVEL SECURITY briefly for the cross-tenant backfill and
-- constraint validation as table owner, then restore it immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.accounts
SET is_petty_cash = TRUE
WHERE kind = 'petty_cash'
  AND is_petty_cash = FALSE;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.accounts
  ADD CONSTRAINT accounts_petty_holder_check
    CHECK (NOT is_petty_cash OR holder_party_id IS NOT NULL) NOT VALID;

ALTER TABLE expenses.accounts
  VALIDATE CONSTRAINT accounts_petty_holder_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;

-- +goose Down
ALTER TABLE expenses.accounts
  DROP CONSTRAINT IF EXISTS accounts_petty_holder_check,
  DROP COLUMN IF EXISTS is_petty_cash;
