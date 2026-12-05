-- +goose Up
-- Payable on the received quantity (manovaspace/falak#674, money design section 15,
-- ADR-084). A bill line whose received quantity is below the billed quantity owes the
-- supplier only the received quantity times the bill unit price. The bill total
-- (amount_minor_units) stays as billed; the difference is stored here and subtracted
-- when the payable is read. The discrepancy reconcile keeps it current. Zero for every
-- existing row, so no bill changes until its receives are judged again.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS payable_reduction_minor_units bigint NOT NULL DEFAULT 0;

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small tenant table validated in transaction
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_payable_reduction_check,
  ADD CONSTRAINT expenses_payable_reduction_check CHECK (payable_reduction_minor_units >= 0);

-- +goose Down
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_payable_reduction_check;
ALTER TABLE expenses.expenses DROP COLUMN IF EXISTS payable_reduction_minor_units;
