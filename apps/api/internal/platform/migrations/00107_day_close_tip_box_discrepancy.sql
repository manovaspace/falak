-- +goose Up
-- Tip-box discrepancy id on the day close (manovaspace/falak#1101). Finalize opens a second
-- cash_over_short discrepancy for a non-zero tip-box difference; this column keeps its id so
-- every read returns it, the same way sales.day_closes.discrepancy_id keeps the cash-box one.
-- No foreign key: the discrepancy lives in another module and is reached through its port
-- (the same rule as discrepancy_id in 00076). Every existing row stays NULL.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes
  ADD COLUMN IF NOT EXISTS tip_box_discrepancy_id uuid;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS day_closes_org_tip_box_discrepancy_idx
  ON sales.day_closes (org_id, tip_box_discrepancy_id)
  WHERE tip_box_discrepancy_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS sales.day_closes_org_tip_box_discrepancy_idx;
ALTER TABLE sales.day_closes DROP COLUMN IF EXISTS tip_box_discrepancy_id;
