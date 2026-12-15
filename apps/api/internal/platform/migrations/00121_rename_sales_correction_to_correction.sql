-- +goose Up
-- Rename the default sales_correction category label from "Sales Correction" /
-- "اصلاح فروش" to "Correction" / "اصلاح" since it applies to both in and out flows.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.standard_categories
SET name_fa = 'اصلاح',
    name_en = 'Correction'
WHERE code = 'sales_correction'
  AND name_fa = 'اصلاح فروش';

UPDATE expenses.expense_categories
SET name_fa = 'اصلاح',
    name_en = 'Correction'
WHERE standard_category_code = 'sales_correction'
  AND name_fa = 'اصلاح فروش'
  AND name_en = 'Sales Correction';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.standard_categories
SET name_fa = 'اصلاح فروش',
    name_en = 'Sales Correction'
WHERE code = 'sales_correction'
  AND name_fa = 'اصلاح';

UPDATE expenses.expense_categories
SET name_fa = 'اصلاح فروش',
    name_en = 'Sales Correction'
WHERE standard_category_code = 'sales_correction'
  AND name_fa = 'اصلاح'
  AND name_en = 'Correction';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;
