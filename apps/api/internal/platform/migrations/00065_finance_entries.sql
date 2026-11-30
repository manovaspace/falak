-- +goose Up
-- Evolve expenses.expenses in place into unified finance entries (Money doc §2,
-- §3, §5, §21, §26; ADR-079, ADR-082, ADR-083, manovaspace/falak#493):
--   * Add type ('in', 'out', 'transfer', 'opening', 'adjustment', 'reversal'),
--     period_from/period_to, counterparty_party_id, person_party_id,
--     to_money_account_id, and source_* columns while preserving existing UUIDs
--     as type='out'.
--   * Backfill counterparty_party_id = provider_id when a matching party exists.
--   * Add optional category_id and site_id on expenses.expense_lines.
--   * Add expenses.entry_allocations for entry-level and line-level site splits.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Add entry columns to expenses.expenses in place.
-- squawk-ignore adding-not-nullable-field -- constant default 'out' on existing table
ALTER TABLE expenses.expenses
  ADD COLUMN IF NOT EXISTS type text NOT NULL DEFAULT 'out',
  ADD COLUMN IF NOT EXISTS period_from date,
  ADD COLUMN IF NOT EXISTS period_to date,
  ADD COLUMN IF NOT EXISTS counterparty_party_id uuid,
  ADD COLUMN IF NOT EXISTS person_party_id uuid,
  ADD COLUMN IF NOT EXISTS to_money_account_id uuid,
  ADD COLUMN IF NOT EXISTS source_module text,
  ADD COLUMN IF NOT EXISTS source_type text,
  ADD COLUMN IF NOT EXISTS source_id uuid,
  ADD COLUMN IF NOT EXISTS source_version integer;

-- 2. Add optional category_id and site_id to expenses.expense_lines and a
--    composite (org_id, id) unique key so entry_allocations can reference lines.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines
  ADD COLUMN IF NOT EXISTS category_id uuid,
  ADD COLUMN IF NOT EXISTS site_id uuid;

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'expenses' AND t.relname = 'expense_lines' AND c.conname = 'expense_lines_org_id_id_key'
  ) THEN
    ALTER TABLE expenses.expense_lines ADD CONSTRAINT expense_lines_org_id_id_key UNIQUE (org_id, id);
  END IF;
END
$$;
-- +goose StatementEnd

-- 3. Lift FORCE ROW LEVEL SECURITY around cross-tenant backfill and constraint
--    validation as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.expenses e
SET counterparty_party_id = e.provider_id
WHERE e.counterparty_party_id IS NULL
  AND e.provider_id IS NOT NULL
  AND EXISTS (
    SELECT 1
    FROM parties.parties p
    WHERE p.org_id = e.org_id AND p.id = e.provider_id
  );

-- Update expenses_posted_fields_required (keeping its constraint name) so
-- posted non-in/out entries (transfers, system entries) may omit category_id
-- while posted in/out entries still require category_id.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expenses DROP CONSTRAINT IF EXISTS expenses_posted_fields_required;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_posted_fields_required
    CHECK (
      record_status = 'draft' OR (
        (type NOT IN ('in', 'out') OR category_id IS NOT NULL)
        AND entered_amount IS NOT NULL AND entered_amount > 0
        AND amount_minor_units IS NOT NULL AND amount_minor_units > 0
        AND purchase_at IS NOT NULL
        AND draft_paid_amount IS NULL
        AND draft_payment_method IS NULL
        AND draft_paid_at IS NULL
      )
    ) NOT VALID,
  ADD CONSTRAINT expenses_type_check
    CHECK (type IN ('in', 'out', 'transfer', 'opening', 'adjustment', 'reversal')) NOT VALID,
  ADD CONSTRAINT expenses_period_pair_check
    CHECK ((period_from IS NULL AND period_to IS NULL) OR (period_from IS NOT NULL AND period_to IS NOT NULL AND period_from <= period_to)) NOT VALID,
  ADD CONSTRAINT expenses_source_ref_check
    CHECK (
      (source_module IS NULL AND source_type IS NULL AND source_id IS NULL AND source_version IS NULL)
      OR (
        source_module IS NOT NULL AND char_length(btrim(source_module)) BETWEEN 1 AND 64
        AND source_type IS NOT NULL AND char_length(btrim(source_type)) BETWEEN 1 AND 64
        AND source_id IS NOT NULL
        AND source_version IS NOT NULL AND source_version >= 0
      )
    ) NOT VALID,
  ADD CONSTRAINT expenses_transfer_shape_check
    CHECK (
      type <> 'transfer' OR (
        account_id IS NOT NULL
        AND to_money_account_id IS NOT NULL
        AND account_id <> to_money_account_id
        AND category_id IS NULL
        AND counterparty_party_id IS NULL
        AND provider_id IS NULL
        AND site_id IS NULL
      )
    ) NOT VALID,
  ADD CONSTRAINT expenses_non_transfer_to_account_check
    CHECK (type = 'transfer' OR to_money_account_id IS NULL) NOT VALID,
  ADD CONSTRAINT expenses_org_counterparty_party_fkey
    FOREIGN KEY (org_id, counterparty_party_id) REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT expenses_org_person_party_fkey
    FOREIGN KEY (org_id, person_party_id) REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT expenses_org_to_money_account_fkey
    FOREIGN KEY (org_id, to_money_account_id) REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_lines
  ADD CONSTRAINT expense_lines_org_category_fkey
    FOREIGN KEY (org_id, category_id) REFERENCES expenses.expense_categories (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT expense_lines_org_site_fkey
    FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_posted_fields_required;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_type_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_period_pair_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_source_ref_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_transfer_shape_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_non_transfer_to_account_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_org_counterparty_party_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_org_person_party_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_org_to_money_account_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines VALIDATE CONSTRAINT expense_lines_org_category_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines VALIDATE CONSTRAINT expense_lines_org_site_fkey;

-- Restore FORCE ROW LEVEL SECURITY on all touched existing tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expenses_org_type_idx
  ON expenses.expenses (org_id, type, purchase_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expenses_org_counterparty_party_idx
  ON expenses.expenses (org_id, counterparty_party_id)
  WHERE counterparty_party_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expenses_org_person_party_idx
  ON expenses.expenses (org_id, person_party_id)
  WHERE person_party_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expenses_org_to_money_account_idx
  ON expenses.expenses (org_id, to_money_account_id)
  WHERE to_money_account_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expenses_org_source_ref_idx
  ON expenses.expenses (org_id, source_module, source_type, source_id)
  WHERE source_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expense_lines_org_category_idx
  ON expenses.expense_lines (org_id, category_id)
  WHERE category_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- existing tenant tables are small and updated in transaction
CREATE INDEX IF NOT EXISTS expense_lines_org_site_idx
  ON expenses.expense_lines (org_id, site_id)
  WHERE site_id IS NOT NULL;

-- 4. Site allocations for entries and entry lines.
CREATE TABLE IF NOT EXISTS expenses.entry_allocations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  entry_id uuid NOT NULL,
  line_id uuid,
  site_id uuid NOT NULL,
  basis_points integer NOT NULL CHECK (basis_points BETWEEN 1 AND 10000),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT entry_allocations_entry_line_site_uq UNIQUE NULLS NOT DISTINCT (entry_id, line_id, site_id),
  CONSTRAINT entry_allocations_org_entry_fkey FOREIGN KEY (org_id, entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE,
  CONSTRAINT entry_allocations_org_line_fkey FOREIGN KEY (org_id, line_id) REFERENCES expenses.expense_lines (org_id, id) ON DELETE CASCADE,
  CONSTRAINT entry_allocations_org_site_fkey FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS entry_allocations_org_entry_idx
  ON expenses.entry_allocations (org_id, entry_id);
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS entry_allocations_org_site_idx
  ON expenses.entry_allocations (org_id, site_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_allocations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_allocations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.entry_allocations;
CREATE POLICY tenant_isolation ON expenses.entry_allocations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping entry_allocations grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.entry_allocations TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.entry_allocations NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.expenses WHERE type <> 'out') THEN
    RAISE EXCEPTION 'cannot roll back finance entries: non-out entries exist';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.entry_allocations) THEN
    RAISE EXCEPTION 'cannot roll back finance entries: entry allocations exist';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.expense_lines WHERE category_id IS NOT NULL OR site_id IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back finance entries: line category or site references exist';
  END IF;
  IF EXISTS (
    SELECT 1
    FROM expenses.expenses
    WHERE period_from IS NOT NULL
       OR period_to IS NOT NULL
       OR person_party_id IS NOT NULL
       OR source_id IS NOT NULL
       OR counterparty_party_id IS DISTINCT FROM provider_id
  ) THEN
    RAISE EXCEPTION 'cannot roll back finance entries: entry fields in use';
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON expenses.entry_allocations;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.entry_allocations;

-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expense_lines_org_site_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expense_lines_org_category_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expenses_org_source_ref_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expenses_org_to_money_account_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expenses_org_person_party_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expenses_org_counterparty_party_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expenses_org_type_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.expense_lines
  DROP CONSTRAINT IF EXISTS expense_lines_org_site_fkey,
  DROP CONSTRAINT IF EXISTS expense_lines_org_category_fkey,
  DROP CONSTRAINT IF EXISTS expense_lines_org_id_id_key;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE expenses.expense_lines
  DROP COLUMN IF EXISTS site_id,
  DROP COLUMN IF EXISTS category_id;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00059 constraint and drops new constraints
ALTER TABLE expenses.expenses
  DROP CONSTRAINT IF EXISTS expenses_org_to_money_account_fkey,
  DROP CONSTRAINT IF EXISTS expenses_org_person_party_fkey,
  DROP CONSTRAINT IF EXISTS expenses_org_counterparty_party_fkey,
  DROP CONSTRAINT IF EXISTS expenses_non_transfer_to_account_check,
  DROP CONSTRAINT IF EXISTS expenses_transfer_shape_check,
  DROP CONSTRAINT IF EXISTS expenses_source_ref_check,
  DROP CONSTRAINT IF EXISTS expenses_period_pair_check,
  DROP CONSTRAINT IF EXISTS expenses_type_check,
  DROP CONSTRAINT IF EXISTS expenses_posted_fields_required;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expenses
  ADD CONSTRAINT expenses_posted_fields_required
    CHECK (
      record_status = 'draft' OR (
        category_id IS NOT NULL
        AND entered_amount IS NOT NULL AND entered_amount > 0
        AND amount_minor_units IS NOT NULL AND amount_minor_units > 0
        AND purchase_at IS NOT NULL
        AND draft_paid_amount IS NULL
        AND draft_payment_method IS NULL
        AND draft_paid_at IS NULL
      )
    ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses VALIDATE CONSTRAINT expenses_posted_fields_required;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE expenses.expenses
  DROP COLUMN IF EXISTS source_version,
  DROP COLUMN IF EXISTS source_id,
  DROP COLUMN IF EXISTS source_type,
  DROP COLUMN IF EXISTS source_module,
  DROP COLUMN IF EXISTS to_money_account_id,
  DROP COLUMN IF EXISTS person_party_id,
  DROP COLUMN IF EXISTS counterparty_party_id,
  DROP COLUMN IF EXISTS period_to,
  DROP COLUMN IF EXISTS period_from,
  DROP COLUMN IF EXISTS type;
