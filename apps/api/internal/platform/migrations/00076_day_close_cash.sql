-- +goose Up
-- Day close cash box count, tip box count, tips splits, and cash over/short
-- discrepancy linkage (Money doc §17, §21; manovaspace/falak#530).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Extend sales.day_closes with cash box & tip box count columns and cross-module
--    references (cash_box_id, tip_box_id, discrepancy_id validated via Go ports, ADR-052).
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes
  ADD COLUMN IF NOT EXISTS opening_cash_minor bigint,
  ADD COLUMN IF NOT EXISTS counted_cash_minor bigint,
  ADD COLUMN IF NOT EXISTS expected_cash_minor bigint,
  ADD COLUMN IF NOT EXISTS over_short_minor bigint,
  ADD COLUMN IF NOT EXISTS cash_box_id uuid,
  ADD COLUMN IF NOT EXISTS tip_box_opening_minor bigint,
  ADD COLUMN IF NOT EXISTS tip_box_counted_minor bigint,
  ADD COLUMN IF NOT EXISTS tip_box_expected_minor bigint,
  ADD COLUMN IF NOT EXISTS tip_box_over_short_minor bigint,
  ADD COLUMN IF NOT EXISTS tip_box_id uuid,
  ADD COLUMN IF NOT EXISTS discrepancy_id uuid;

-- Lift FORCE ROW LEVEL SECURITY temporarily while validating constraints and
-- creating the child FK on sales.day_close_tips, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE sales.day_closes
  ADD CONSTRAINT day_closes_counted_cash_check
    CHECK (counted_cash_minor IS NULL OR counted_cash_minor >= 0) NOT VALID,
  ADD CONSTRAINT day_closes_over_short_check
    CHECK (
      over_short_minor IS NULL OR (
        expected_cash_minor IS NOT NULL
        AND counted_cash_minor IS NOT NULL
        AND over_short_minor = counted_cash_minor - expected_cash_minor
      )
    ) NOT VALID,
  ADD CONSTRAINT day_closes_tip_box_counted_check
    CHECK (tip_box_counted_minor IS NULL OR tip_box_counted_minor >= 0) NOT VALID,
  ADD CONSTRAINT day_closes_tip_box_over_short_check
    CHECK (
      tip_box_over_short_minor IS NULL OR (
        tip_box_expected_minor IS NOT NULL
        AND tip_box_counted_minor IS NOT NULL
        AND tip_box_over_short_minor = tip_box_counted_minor - tip_box_expected_minor
      )
    ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes VALIDATE CONSTRAINT day_closes_counted_cash_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes VALIDATE CONSTRAINT day_closes_over_short_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes VALIDATE CONSTRAINT day_closes_tip_box_counted_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes VALIDATE CONSTRAINT day_closes_tip_box_over_short_check;

-- squawk-ignore require-concurrent-index-creation -- partial index added in transaction
CREATE INDEX IF NOT EXISTS day_closes_org_discrepancy_idx
  ON sales.day_closes (org_id, discrepancy_id)
  WHERE discrepancy_id IS NOT NULL;

-- 2. Create sales.day_close_tips for per-payment-method tips and optional per-person splits
--    (person_party_id IS NULL indicates 'shared'; cross-module party validated via PartyReader).
CREATE TABLE IF NOT EXISTS sales.day_close_tips (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  day_close_id uuid NOT NULL,
  payment_method varchar(32) NOT NULL CHECK (payment_method IN (
    'cash', 'card_on_pos', 'card_to_card', 'bank_transfer',
    'cheque', 'online_gateway', 'marketplace', 'wallet', 'other'
  )),
  person_party_id uuid,
  split_mode text NOT NULL CHECK (
    (split_mode = 'shared' AND person_party_id IS NULL)
    OR (split_mode = 'person' AND person_party_id IS NOT NULL)
  ),
  amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
  position integer NOT NULL DEFAULT 0 CHECK (position >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT day_close_tips_unique UNIQUE NULLS NOT DISTINCT (org_id, day_close_id, payment_method, person_party_id),
  CONSTRAINT day_close_tips_org_day_close_fkey FOREIGN KEY (org_id, day_close_id)
    REFERENCES sales.day_closes (org_id, id) ON DELETE CASCADE
);

-- Restore FORCE ROW LEVEL SECURITY on sales.day_closes immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_closes FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS day_close_tips_org_dc_pos_idx
  ON sales.day_close_tips (org_id, day_close_id, position ASC, id ASC);

-- 3. Enable + force RLS and tenant_isolation policy on sales.day_close_tips.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_tips ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.day_close_tips FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_tips;
CREATE POLICY tenant_isolation ON sales.day_close_tips
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- 4. Runtime role grants on sales.day_close_tips.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping day_close_tips grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON sales.day_close_tips TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON sales.day_close_tips FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON sales.day_close_tips;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS sales.day_close_tips_org_dc_pos_idx;
-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS sales.day_close_tips;

-- squawk-ignore require-concurrent-index-deletion -- rollback drops index added by this migration
DROP INDEX IF EXISTS sales.day_closes_org_discrepancy_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE sales.day_closes
  DROP CONSTRAINT IF EXISTS day_closes_tip_box_over_short_check,
  DROP CONSTRAINT IF EXISTS day_closes_tip_box_counted_check,
  DROP CONSTRAINT IF EXISTS day_closes_over_short_check,
  DROP CONSTRAINT IF EXISTS day_closes_counted_cash_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE sales.day_closes
  DROP COLUMN IF EXISTS discrepancy_id,
  DROP COLUMN IF EXISTS tip_box_id,
  DROP COLUMN IF EXISTS tip_box_over_short_minor,
  DROP COLUMN IF EXISTS tip_box_expected_minor,
  DROP COLUMN IF EXISTS tip_box_counted_minor,
  DROP COLUMN IF EXISTS tip_box_opening_minor,
  DROP COLUMN IF EXISTS cash_box_id,
  DROP COLUMN IF EXISTS over_short_minor,
  DROP COLUMN IF EXISTS expected_cash_minor,
  DROP COLUMN IF EXISTS counted_cash_minor,
  DROP COLUMN IF EXISTS opening_cash_minor;
