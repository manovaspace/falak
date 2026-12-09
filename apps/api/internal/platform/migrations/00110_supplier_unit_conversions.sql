-- +goose Up
-- Supplier unit on bill lines and per-supplier/item unit conversion table
-- (manovaspace/falak#675, decision 2026-12-08 PR #1164).
--   * expenses.expense_lines.supplier_unit: optional supplier unit (nullable;
--     empty/null means the item's stock unit).
--   * discrepancies.supplier_unit_conversions: per (org_id, supplier_party_id,
--     item_id, supplier_unit) conversion factor to stock_unit, edited by
--     inventory.catalog.manage.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- small table altered in this transaction
ALTER TABLE expenses.expense_lines
  ADD COLUMN IF NOT EXISTS supplier_unit text;

-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- validated in transaction; nullable column
ALTER TABLE expenses.expense_lines
  DROP CONSTRAINT IF EXISTS expense_lines_supplier_unit_check,
  ADD CONSTRAINT expense_lines_supplier_unit_check CHECK (
    supplier_unit IS NULL OR char_length(btrim(supplier_unit)) BETWEEN 1 AND 32
  );

CREATE TABLE IF NOT EXISTS discrepancies.supplier_unit_conversions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  supplier_party_id uuid NOT NULL,
  item_id uuid NOT NULL,
  supplier_unit text NOT NULL CHECK (char_length(btrim(supplier_unit)) BETWEEN 1 AND 32),
  stock_unit text NOT NULL CHECK (char_length(btrim(stock_unit)) BETWEEN 1 AND 32),
  factor numeric(24,6) NOT NULL CHECK (factor > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT supplier_unit_conversions_org_supplier_item_unit_key
    UNIQUE (org_id, supplier_party_id, item_id, supplier_unit)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS supplier_unit_conversions_org_item_idx
  ON discrepancies.supplier_unit_conversions (org_id, item_id);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.supplier_unit_conversions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE discrepancies.supplier_unit_conversions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON discrepancies.supplier_unit_conversions;
CREATE POLICY tenant_isolation ON discrepancies.supplier_unit_conversions
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping supplier_unit_conversions grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON discrepancies.supplier_unit_conversions TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP POLICY IF EXISTS tenant_isolation ON discrepancies.supplier_unit_conversions;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS discrepancies.supplier_unit_conversions_org_item_idx;
-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS discrepancies.supplier_unit_conversions;

ALTER TABLE expenses.expense_lines
  DROP CONSTRAINT IF EXISTS expense_lines_supplier_unit_check,
  DROP COLUMN IF EXISTS supplier_unit;
