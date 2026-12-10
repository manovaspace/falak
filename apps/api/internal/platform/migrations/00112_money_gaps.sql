-- +goose Up
-- Money gaps (manovaspace/falak#1255):
--   D6: reference_no on expenses.expenses with partial unique index per (org_id, counterparty_party_id, btrim(reference_no))
--   D4: expenses.credit_allocations for linking credit/refund entries to target bills
--   D5: expenses.entry_installments for optional installment schedules on entries
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. D6: reference_no on expenses.expenses (covers both posted/void entries and drafts).
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS reference_no varchar(120);

-- squawk-ignore require-concurrent-index-creation -- goose wraps this migration in a transaction
CREATE UNIQUE INDEX IF NOT EXISTS expenses_org_counterparty_reference_no_uq
  ON expenses.expenses (org_id, counterparty_party_id, btrim(reference_no))
  WHERE reference_no IS NOT NULL AND btrim(reference_no) <> '' AND record_status <> 'void';

-- 2. D4: credit_allocations table.
CREATE TABLE IF NOT EXISTS expenses.credit_allocations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  credit_entry_id uuid NOT NULL,
  target_entry_id uuid NOT NULL,
  amount_minor_units bigint NOT NULL CHECK (amount_minor_units > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by text,
  CONSTRAINT credit_allocations_credit_target_uq UNIQUE (credit_entry_id, target_entry_id),
  CONSTRAINT credit_allocations_no_self_check CHECK (credit_entry_id <> target_entry_id),
  CONSTRAINT credit_allocations_org_credit_fkey FOREIGN KEY (org_id, credit_entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE,
  CONSTRAINT credit_allocations_org_target_fkey FOREIGN KEY (org_id, target_entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS credit_allocations_org_credit_idx
  ON expenses.credit_allocations (org_id, credit_entry_id);
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS credit_allocations_org_target_idx
  ON expenses.credit_allocations (org_id, target_entry_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.credit_allocations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.credit_allocations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.credit_allocations;
CREATE POLICY tenant_isolation ON expenses.credit_allocations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- 3. D5: entry_installments table.
CREATE TABLE IF NOT EXISTS expenses.entry_installments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  entry_id uuid NOT NULL,
  installment_no int NOT NULL CHECK (installment_no > 0),
  due_on date NOT NULL,
  amount_minor_units bigint NOT NULL CHECK (amount_minor_units > 0),
  note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT entry_installments_org_entry_no_uq UNIQUE (org_id, entry_id, installment_no),
  CONSTRAINT entry_installments_org_entry_fkey FOREIGN KEY (org_id, entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS entry_installments_org_entry_idx
  ON expenses.entry_installments (org_id, entry_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_installments ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_installments FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.entry_installments;
CREATE POLICY tenant_isolation ON expenses.entry_installments
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping credit_allocations and entry_installments grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.credit_allocations TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.entry_installments TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_installments NO FORCE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS expenses.entry_installments;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.credit_allocations NO FORCE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS expenses.credit_allocations;

DROP INDEX IF EXISTS expenses.expenses_org_counterparty_reference_no_uq;
ALTER TABLE expenses.expenses
  DROP COLUMN IF EXISTS reference_no;
