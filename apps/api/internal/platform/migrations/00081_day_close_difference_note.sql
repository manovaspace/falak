-- +goose Up
-- Store difference_note on sales.day_closes when finalizing with a non-zero
-- cash or tip-box over/short difference (Money doc §15, §17; manovaspace/falak#569).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes
  ADD COLUMN IF NOT EXISTS difference_note text;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback drops only column added above
ALTER TABLE sales.day_closes
  DROP COLUMN IF EXISTS difference_note;
