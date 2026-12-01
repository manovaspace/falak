-- +goose Up
-- Money account reconciliations (Money doc §7, §15; ADR-084; manovaspace/falak#531):
--   * Add nullable adjustment_direction ('in' | 'out') on expenses.expenses so
--     reconciliation adjustments can decrease or increase derived balances while
--     keeping NULL backward-compatible as 'in'.
--   * Create insert-only expenses.reconciliations with forced tenant_isolation
--     RLS, append-only trigger, and SELECT/INSERT grants for falak.app_role.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Add adjustment_direction to expenses.expenses.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS adjustment_direction text;

-- Lift FORCE ROW LEVEL SECURITY temporarily around constraint validation and
-- cross-table FK creation as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_adjustment_direction_check
    CHECK (adjustment_direction IS NULL OR adjustment_direction IN ('in', 'out')) NOT VALID,
  ADD CONSTRAINT expenses_adjustment_direction_type_check
    CHECK (adjustment_direction IS NULL OR type = 'adjustment') NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_adjustment_direction_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_adjustment_direction_type_check;

-- 2. Create expenses.reconciliations (insert-only ledger of counts).
CREATE TABLE IF NOT EXISTS expenses.reconciliations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  money_account_id uuid NOT NULL,
  counted_balance_minor bigint NOT NULL,
  system_balance_minor bigint NOT NULL,
  difference_minor bigint NOT NULL,
  reason text,
  reconciled_at timestamptz NOT NULL DEFAULT now(),
  reconciled_by_subject text NOT NULL,
  resulting_entry_id uuid,
  discrepancy_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT reconciliations_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT reconciliations_diff_check CHECK (difference_minor = counted_balance_minor - system_balance_minor),
  CONSTRAINT reconciliations_reason_when_diff_check CHECK (
    difference_minor = 0 OR (reason IS NOT NULL AND char_length(btrim(reason)) BETWEEN 1 AND 1000)
  ),
  CONSTRAINT reconciliations_reason_len_check CHECK (
    reason IS NULL OR char_length(reason) <= 1000
  ),
  CONSTRAINT reconciliations_actor_check CHECK (
    char_length(btrim(reconciled_by_subject)) BETWEEN 1 AND 128
  ),
  CONSTRAINT reconciliations_entry_when_diff_check CHECK (
    (difference_minor = 0 AND resulting_entry_id IS NULL AND discrepancy_id IS NULL)
    OR (difference_minor <> 0 AND resulting_entry_id IS NOT NULL)
  ),
  CONSTRAINT reconciliations_org_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT reconciliations_org_entry_fkey FOREIGN KEY (org_id, resulting_entry_id)
    REFERENCES expenses.expenses (org_id, id) ON DELETE RESTRICT
);

-- Restore FORCE ROW LEVEL SECURITY on touched existing tables immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS reconciliations_org_account_reconciled_idx
  ON expenses.reconciliations (org_id, money_account_id, reconciled_at DESC, id DESC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS reconciliations_org_discrepancy_idx
  ON expenses.reconciliations (org_id, discrepancy_id)
  WHERE discrepancy_id IS NOT NULL;

-- 3. Insert-only trigger (reconciliation rows are immutable).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.reconciliations_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'expenses.reconciliations is insert-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS reconciliations_append_only ON expenses.reconciliations;
CREATE TRIGGER reconciliations_append_only
  BEFORE UPDATE OR DELETE ON expenses.reconciliations
  FOR EACH ROW EXECUTE FUNCTION expenses.reconciliations_append_only();

-- 4. Forced tenant isolation RLS & runtime grants.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.reconciliations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.reconciliations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.reconciliations;
CREATE POLICY tenant_isolation ON expenses.reconciliations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping reconciliations grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('REVOKE ALL ON expenses.reconciliations FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.reconciliations TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.reconciliations NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.reconciliations) THEN
    RAISE EXCEPTION 'cannot roll back reconciliations: reconciliation rows exist';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.expenses WHERE adjustment_direction IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back reconciliations: entries with adjustment_direction exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON expenses.reconciliations;
DROP TRIGGER IF EXISTS reconciliations_append_only ON expenses.reconciliations;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS expenses.reconciliations_append_only();

-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.reconciliations_org_discrepancy_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.reconciliations_org_account_reconciled_idx;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.reconciliations;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_adjustment_direction_type_check,
  DROP CONSTRAINT IF EXISTS expenses_adjustment_direction_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes column added above
ALTER TABLE expenses.expenses
  DROP COLUMN IF EXISTS adjustment_direction;
