-- +goose Up
-- Flatten ingredients hierarchy to 2 levels, add dairy & dry_goods, and
-- deactivate redundant/niche seeded defaults for existing template-seeded orgs.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

INSERT INTO expenses.standard_categories (code, nature, name_fa, name_en, sort_order)
VALUES
  ('dairy', 'cost_of_sales', 'لبنیات', 'Dairy', 12),
  ('dry_goods', 'cost_of_sales', 'خشکبار و ادویه', 'Dry Goods & Spices', 15)
ON CONFLICT (code) DO NOTHING;

-- Reparent food-ingredients children directly under ingredients (depth 2).
WITH parents AS (
  SELECT
    ing.org_id,
    ing.id AS ingredients_id,
    food.id AS food_id
  FROM expenses.expense_categories ing
  JOIN expenses.expense_categories food
    ON food.org_id = ing.org_id
   AND food.slug = 'food-ingredients'
  WHERE ing.slug = 'ingredients'
)
UPDATE expenses.expense_categories c
SET parent_id = p.ingredients_id,
    depth = 2
FROM parents p
WHERE c.org_id = p.org_id
  AND c.parent_id = p.food_id;

-- Add dairy and dry-goods under ingredients for template-seeded organizations.
INSERT INTO expenses.expense_categories (
  id, org_id, slug, parent_id, depth, nature, name_fa, name_en,
  standard_category_code, field_toggles, sort_order, is_active
)
SELECT
  gen_random_uuid(),
  ing.org_id,
  v.slug,
  ing.id,
  2,
  'cost_of_sales',
  v.name_fa,
  v.name_en,
  v.standard_code,
  '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb,
  v.sort_order,
  true
FROM expenses.expense_categories ing
CROSS JOIN (
  VALUES
    ('dairy', 'لبنیات', 'Dairy', 'dairy', 22),
    ('dry-goods', 'خشکبار و ادویه', 'Dry Goods & Spices', 'dry_goods', 25)
) AS v(slug, name_fa, name_en, standard_code, sort_order)
WHERE ing.slug = 'ingredients'
  AND EXISTS (
    SELECT 1 FROM expenses.expense_categories sc
    WHERE sc.org_id = ing.org_id AND sc.slug = 'sales-correction'
  )
ON CONFLICT (org_id, slug) DO NOTHING;

-- Soft-deactivate redundant/niche seeded categories when they have no active children.
UPDATE expenses.expense_categories c
SET is_active = false
WHERE c.slug IN ('food-ingredients', 'research-development', 'property-insurance')
  AND EXISTS (
    SELECT 1 FROM expenses.expense_categories sc
    WHERE sc.org_id = c.org_id AND sc.slug = 'sales-correction'
  )
  AND NOT EXISTS (
    SELECT 1 FROM expenses.expense_categories child
    WHERE child.parent_id = c.id AND child.is_active = true
  );

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.expense_categories
SET is_active = true
WHERE slug IN ('food-ingredients', 'research-development', 'property-insurance');

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;
