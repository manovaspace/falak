-- +goose Up
-- Payable generation of a bill (manovaspace/falak#693, ledger posting contract section 6,
-- D14). The journal key of a bill is (expense, version, generation): every change of the
-- received shortfall moves the bill's payable to a new generation, so the journal reverses
-- the live posting under its key and posts the new one under the next key. Zero for every
-- existing row, so a bill keeps the journal key it already has until its shortfall moves.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS payable_ledger_generation integer NOT NULL DEFAULT 0;

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small tenant table validated in transaction
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_payable_ledger_generation_check,
  ADD CONSTRAINT expenses_payable_ledger_generation_check CHECK (payable_ledger_generation >= 0);

-- +goose Down
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_payable_ledger_generation_check;
ALTER TABLE expenses.expenses DROP COLUMN IF EXISTS payable_ledger_generation;
