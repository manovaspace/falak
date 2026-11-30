-- +goose Up
-- Finance categories: 10 closed natures, 3-level hierarchy, 6 core-field
-- toggles, global standard_categories mapping, 10-field extras cap on
-- expenses.org_field_configs, and widened expenses.expense_audit for
-- before/after category audit entries (ADR-079, ADR-053, manovaspace/falak#490).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Global standard category catalog (no org_id, read-only for runtime role).
CREATE TABLE IF NOT EXISTS expenses.standard_categories (
  code text PRIMARY KEY CHECK (char_length(btrim(code)) BETWEEN 1 AND 64),
  nature text NOT NULL CHECK (nature IN (
    'sales', 'cost_of_sales', 'staff', 'operating', 'other_income',
    'tax', 'assets', 'owner', 'financing', 'held_for_others'
  )),
  name_fa text NOT NULL CHECK (char_length(btrim(name_fa)) BETWEEN 1 AND 100),
  name_en text NOT NULL CHECK (char_length(btrim(name_en)) BETWEEN 1 AND 100),
  sort_order int NOT NULL DEFAULT 0
);

INSERT INTO expenses.standard_categories (code, nature, name_fa, name_en, sort_order) VALUES
  ('sales_correction', 'sales', 'اصلاح فروش', 'Sales Correction', 1),
  ('ingredients', 'cost_of_sales', 'مواد اولیه', 'Ingredients', 10),
  ('food_ingredients', 'cost_of_sales', 'خوراکی', 'Food & Beverage', 11),
  ('meat_poultry', 'cost_of_sales', 'گوشت و مرغ', 'Meat & Poultry', 12),
  ('bread', 'cost_of_sales', 'نان', 'Bread', 13),
  ('produce', 'cost_of_sales', 'سبزیجات و میوه', 'Produce', 14),
  ('beverages', 'cost_of_sales', 'نوشیدنی', 'Beverages', 15),
  ('packaging', 'cost_of_sales', 'بسته‌بندی و یکبار مصرف', 'Packaging & Disposables', 16),
  ('salary', 'staff', 'حقوق', 'Salary', 20),
  ('overtime_bonus', 'staff', 'اضافه‌کار و پاداش', 'Overtime & Bonus', 21),
  ('employer_insurance', 'staff', 'بیمه کار', 'Employer Insurance', 22),
  ('staff_meals', 'staff', 'غذای پرسنل', 'Staff Meals', 23),
  ('rent', 'operating', 'اجاره', 'Rent', 30),
  ('utilities', 'operating', 'انرژی و قبوض', 'Energy & Utilities', 31),
  ('water', 'operating', 'آب', 'Water', 32),
  ('electricity', 'operating', 'برق', 'Electricity', 33),
  ('gas', 'operating', 'گاز', 'Gas', 34),
  ('logistics', 'operating', 'لجستیک', 'Logistics', 35),
  ('repairs_maintenance', 'operating', 'تعمیرات و نگهداری', 'Repairs & Maintenance', 36),
  ('cleaning_supplies', 'operating', 'شوینده و بهداشتی', 'Cleaning Supplies', 37),
  ('consumables', 'operating', 'لوازم مصرفی', 'Consumables', 38),
  ('rd', 'operating', 'تحقیق و توسعه', 'Research & Development', 39),
  ('marketing', 'operating', 'بازاریابی', 'Marketing', 40),
  ('bank_platform_fees', 'operating', 'کارمزد بانک و پلتفرم', 'Bank & Platform Fees', 41),
  ('services', 'operating', 'خدمات', 'Services', 42),
  ('property_insurance', 'operating', 'بیمه اموال', 'Property Insurance', 43),
  ('other', 'operating', 'سایر', 'Other', 44),
  ('other_income', 'other_income', 'سایر درآمدها', 'Other Income', 50),
  ('income_tax', 'tax', 'مالیات بر درآمد', 'Income Tax', 60),
  ('municipal_levies', 'tax', 'عوارض شهرداری', 'Municipal Levies', 61),
  ('equipment', 'assets', 'تجهیزات', 'Equipment', 70),
  ('renovation_interior', 'assets', 'بازسازی و طراحی داخلی', 'Renovation & Interior Design', 71),
  ('owner_withdrawal', 'owner', 'برداشت مدیر', 'Owner Withdrawal', 80),
  ('owner_contribution', 'owner', 'آورده شرکا', 'Owner Contribution', 81),
  ('deposit_lease', 'financing', 'رهن و ودیعه', 'Security Deposit', 90),
  ('loan', 'financing', 'وام', 'Loan', 91),
  ('staff_advance', 'financing', 'مساعده پرسنل', 'Staff Advance', 92),
  ('tips', 'held_for_others', 'انعام', 'Tips', 100)
ON CONFLICT (code) DO NOTHING;

-- 2. Extend expenses.expense_categories with nature, hierarchy, toggles, and
-- optional standard_category_code. Existing rows keep their IDs, slugs, names,
-- and expense references; toggles default to optional to preserve existing behavior.
-- squawk-ignore adding-not-nullable-field -- constant defaults on small catalog table
ALTER TABLE expenses.expense_categories
  ADD COLUMN IF NOT EXISTS nature text,
  ADD COLUMN IF NOT EXISTS parent_id uuid,
  ADD COLUMN IF NOT EXISTS depth smallint NOT NULL DEFAULT 1,
  ADD COLUMN IF NOT EXISTS field_toggles jsonb NOT NULL DEFAULT '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
  ADD COLUMN IF NOT EXISTS standard_category_code text;

-- Lift FORCE ROW LEVEL SECURITY briefly for cross-tenant backfill and constraint
-- validation as table owner, then restore it immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.expense_categories
SET
  nature = CASE slug
    WHEN 'ingredients' THEN 'cost_of_sales'
    WHEN 'produce' THEN 'cost_of_sales'
    WHEN 'packaging' THEN 'cost_of_sales'
    WHEN 'equipment' THEN 'assets'
    WHEN 'utilities' THEN 'operating'
    WHEN 'other' THEN 'operating'
    ELSE 'operating'
  END,
  standard_category_code = CASE slug
    WHEN 'ingredients' THEN 'ingredients'
    WHEN 'produce' THEN 'produce'
    WHEN 'packaging' THEN 'packaging'
    WHEN 'equipment' THEN 'equipment'
    WHEN 'utilities' THEN 'utilities'
    WHEN 'other' THEN 'other'
    ELSE standard_category_code
  END
WHERE nature IS NULL;

-- squawk-ignore prefer-robust-stmts -- backfilled every existing row above
ALTER TABLE expenses.expense_categories
  ALTER COLUMN nature SET NOT NULL,
  ALTER COLUMN nature SET DEFAULT 'operating';

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_categories
  ADD CONSTRAINT expense_categories_nature_check
    CHECK (nature IN (
      'sales', 'cost_of_sales', 'staff', 'operating', 'other_income',
      'tax', 'assets', 'owner', 'financing', 'held_for_others'
    )) NOT VALID,
  ADD CONSTRAINT expense_categories_depth_check
    CHECK (depth BETWEEN 1 AND 3) NOT VALID,
  ADD CONSTRAINT expense_categories_parent_depth_check
    CHECK ((parent_id IS NULL AND depth = 1) OR (parent_id IS NOT NULL AND depth BETWEEN 2 AND 3)) NOT VALID,
  ADD CONSTRAINT expense_categories_parent_not_self_check
    CHECK (parent_id IS NULL OR parent_id <> id) NOT VALID,
  ADD CONSTRAINT expense_categories_org_parent_fkey
    FOREIGN KEY (org_id, parent_id) REFERENCES expenses.expense_categories (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT expense_categories_standard_code_fkey
    FOREIGN KEY (standard_category_code) REFERENCES expenses.standard_categories (code) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT expense_categories_field_toggles_check
    CHECK (
      jsonb_typeof(field_toggles) = 'object'
      AND (field_toggles->>'counterparty') IN ('required', 'optional', 'hidden')
      AND (field_toggles->>'person') IN ('required', 'optional', 'hidden')
      AND (field_toggles->>'site') IN ('required', 'optional', 'hidden')
      AND (field_toggles->>'item_lines') IN ('required', 'optional', 'hidden')
      AND (field_toggles->>'attachment') IN ('required', 'optional', 'hidden')
      AND (field_toggles->>'period') IN ('required', 'optional', 'hidden')
    ) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_nature_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_depth_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_parent_depth_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_parent_not_self_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_org_parent_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_standard_code_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories VALIDATE CONSTRAINT expense_categories_field_toggles_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- small tenant catalog table updated in transaction
CREATE INDEX IF NOT EXISTS expense_categories_org_parent_idx
  ON expenses.expense_categories (org_id, parent_id);

-- 3. Enforce up to 10 custom fields per organization in expenses.org_field_configs.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_field_configs NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.org_field_configs
  ADD CONSTRAINT org_field_configs_fields_cap_check
    CHECK (jsonb_typeof(fields) = 'array' AND jsonb_array_length(fields) <= 10) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_field_configs VALIDATE CONSTRAINT org_field_configs_fields_cap_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_field_configs FORCE ROW LEVEL SECURITY;

-- 4. Widen expenses.expense_audit for category before/after audit entries.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit ADD COLUMN IF NOT EXISTS after jsonb;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expense_audit
  DROP CONSTRAINT IF EXISTS expense_audit_action_check,
  DROP CONSTRAINT IF EXISTS expense_audit_target_type_check;

-- Defensive sweep in case PostgreSQL named inline CHECKs differently.
-- +goose StatementBegin
DO $$
DECLARE
  con record;
BEGIN
  FOR con IN
    SELECT c.conname
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'expenses'
      AND t.relname = 'expense_audit'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ~ 'draft\.deleted|expense_draft'
      AND c.conname NOT IN ('expense_audit_action_check', 'expense_audit_target_type_check')
  LOOP
    EXECUTE format('ALTER TABLE expenses.expense_audit DROP CONSTRAINT IF EXISTS %I', con.conname);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_audit
  ADD CONSTRAINT expense_audit_action_check
    CHECK (action IN ('draft.deleted', 'category.created', 'category.updated')) NOT VALID,
  ADD CONSTRAINT expense_audit_target_type_check
    CHECK (target_type IN ('expense_draft', 'expense_category')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_action_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_target_type_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit FORCE ROW LEVEL SECURITY;

-- 5. Runtime role grants: SELECT only on global standard_categories, keep
-- SELECT + INSERT on append-only expense_audit.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping standard_categories grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('REVOKE ALL ON expenses.standard_categories FROM %I', app_role);
  EXECUTE format('GRANT SELECT ON expenses.standard_categories TO %I', app_role);
  EXECUTE format('REVOKE ALL ON expenses.expense_audit FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.expense_audit TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE RLS for rollback checks and constraint updates as owner.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.expense_audit WHERE target_type = 'expense_category' OR action IN ('category.created', 'category.updated')) THEN
    RAISE EXCEPTION 'cannot roll back finance categories: category audit rows exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores previous audit constraints
ALTER TABLE expenses.expense_audit
  DROP CONSTRAINT IF EXISTS expense_audit_target_type_check,
  DROP CONSTRAINT IF EXISTS expense_audit_action_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expense_audit
  ADD CONSTRAINT expense_audit_action_check CHECK (action IN ('draft.deleted')) NOT VALID,
  ADD CONSTRAINT expense_audit_target_type_check CHECK (target_type IN ('expense_draft')) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_action_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_target_type_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback drops column added above
ALTER TABLE expenses.expense_audit DROP COLUMN IF EXISTS after;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_field_configs NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraint added above
ALTER TABLE expenses.org_field_configs DROP CONSTRAINT IF EXISTS org_field_configs_fields_cap_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.org_field_configs FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-deletion, prefer-robust-stmts -- rollback removes index added above
DROP INDEX IF EXISTS expenses.expense_categories_org_parent_idx;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.expense_categories
  DROP CONSTRAINT IF EXISTS expense_categories_field_toggles_check,
  DROP CONSTRAINT IF EXISTS expense_categories_standard_code_fkey,
  DROP CONSTRAINT IF EXISTS expense_categories_org_parent_fkey,
  DROP CONSTRAINT IF EXISTS expense_categories_parent_not_self_check,
  DROP CONSTRAINT IF EXISTS expense_categories_parent_depth_check,
  DROP CONSTRAINT IF EXISTS expense_categories_depth_check,
  DROP CONSTRAINT IF EXISTS expense_categories_nature_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback drops columns added above
ALTER TABLE expenses.expense_categories
  DROP COLUMN IF EXISTS standard_category_code,
  DROP COLUMN IF EXISTS field_toggles,
  DROP COLUMN IF EXISTS depth,
  DROP COLUMN IF EXISTS parent_id,
  DROP COLUMN IF EXISTS nature;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON expenses.standard_categories FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.standard_categories;
