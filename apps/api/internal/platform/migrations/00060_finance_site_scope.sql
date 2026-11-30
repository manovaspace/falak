-- +goose Up
-- Add optional site_id to expenses.expenses and expenses.expense_payments (ADR-080, ADR-089, manovaspace/falak#467).
-- NULL means organization-wide overhead, visible only to organization-scoped grants.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses ADD COLUMN IF NOT EXISTS site_id uuid;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments ADD COLUMN IF NOT EXISTS site_id uuid;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_org_site_fkey
  FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID;
-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_payments
  ADD CONSTRAINT expense_payments_org_site_fkey
  FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID;

-- Lift FORCE ROW LEVEL SECURITY briefly on both the referencing tables and the
-- referenced structure.sites table while validating foreign-key constraints as
-- table owner.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_org_site_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments VALIDATE CONSTRAINT expense_payments_org_site_fkey;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in a transaction
CREATE INDEX IF NOT EXISTS expenses_org_site_idx ON expenses.expenses (org_id, site_id);
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in a transaction
CREATE INDEX IF NOT EXISTS expense_payments_org_site_idx ON expenses.expense_payments (org_id, site_id);

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore require-concurrent-index-deletion -- rollback removes the index added above
DROP INDEX IF EXISTS expenses.expense_payments_org_site_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes the index added above
DROP INDEX IF EXISTS expenses.expenses_org_site_idx;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops the FK added above
ALTER TABLE expenses.expense_payments DROP CONSTRAINT IF EXISTS expense_payments_org_site_fkey;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops the FK added above
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_org_site_fkey;
-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes site_id column added above
ALTER TABLE expenses.expense_payments DROP COLUMN IF EXISTS site_id;
-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes site_id column added above
ALTER TABLE expenses.expenses DROP COLUMN IF EXISTS site_id;
