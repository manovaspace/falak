-- +goose Up
-- Expand-first step for simplifying MoneyAccount kinds:
-- petty_cash becomes a composable flag (`is_petty_cash`) on bank_account / cash_box.
ALTER TABLE expenses.accounts
  ADD COLUMN IF NOT EXISTS is_petty_cash boolean NOT NULL DEFAULT false;

UPDATE expenses.accounts
SET is_petty_cash = TRUE
WHERE kind = 'petty_cash'
  AND is_petty_cash = FALSE;

ALTER TABLE expenses.accounts
  ADD CONSTRAINT accounts_petty_holder_check
    CHECK (NOT is_petty_cash OR holder_party_id IS NOT NULL) NOT VALID;

ALTER TABLE expenses.accounts
  VALIDATE CONSTRAINT accounts_petty_holder_check;

-- +goose Down
ALTER TABLE expenses.accounts
  DROP CONSTRAINT IF EXISTS accounts_petty_holder_check,
  DROP COLUMN IF EXISTS is_petty_cash;
