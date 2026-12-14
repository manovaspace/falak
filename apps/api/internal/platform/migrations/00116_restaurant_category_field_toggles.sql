-- +goose Up
-- Hide unused core fields in restaurant-template expense categories for
-- template-seeded organizations where the row still holds its seeded toggles
-- (manovaspace/falak#1343).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

WITH template_orgs AS (
  SELECT DISTINCT org_id
  FROM expenses.expense_categories
  WHERE slug = 'sales-correction'
),
updates(code, old_toggles, new_toggles) AS (
  VALUES
    (
      'sales_correction',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'ingredients',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'food_ingredients',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'meat_poultry',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'bread',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'produce',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'beverages',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'packaging',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'salary',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'overtime_bonus',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'employer_insurance',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'staff_meals',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'rent',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'utilities',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'water',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'electricity',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'gas',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'logistics',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'repairs_maintenance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'cleaning_supplies',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'consumables',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'rd',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'marketing',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'bank_platform_fees',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'services',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'property_insurance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'other',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'other_income',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'income_tax',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'municipal_levies',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'equipment',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'renovation_interior',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'owner_withdrawal',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"hidden","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'owner_contribution',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"hidden","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'deposit_lease',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'loan',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'staff_advance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'tips',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"optional","site":"optional","item_lines":"hidden","attachment":"hidden","period":"hidden"}'::jsonb
    )
)
UPDATE expenses.expense_categories AS c
SET field_toggles = u.new_toggles
FROM template_orgs AS t, updates AS u
WHERE c.org_id = t.org_id
  AND c.standard_category_code = u.code
  AND c.field_toggles = u.old_toggles;

-- squawk-ignore prefer-robust-stmts -- restore FORCE ROW LEVEL SECURITY in same transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_categories NO FORCE ROW LEVEL SECURITY;

WITH template_orgs AS (
  SELECT DISTINCT org_id
  FROM expenses.expense_categories
  WHERE slug = 'sales-correction'
),
updates(code, old_toggles, new_toggles) AS (
  VALUES
    (
      'sales_correction',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'ingredients',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'food_ingredients',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'meat_poultry',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'bread',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'produce',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'beverages',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'packaging',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'salary',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'overtime_bonus',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'employer_insurance',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'staff_meals',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'rent',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'utilities',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'water',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'electricity',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'gas',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'logistics',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'repairs_maintenance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'cleaning_supplies',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'consumables',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'rd',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'marketing',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'bank_platform_fees',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'services',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'property_insurance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'other',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'other_income',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'income_tax',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'municipal_levies',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'equipment',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'renovation_interior',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"optional","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'owner_withdrawal',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"hidden","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'owner_contribution',
      '{"counterparty":"optional","person":"required","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"hidden","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'deposit_lease',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'loan',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"optional","person":"hidden","site":"optional","item_lines":"hidden","attachment":"optional","period":"optional"}'::jsonb
    ),
    (
      'staff_advance',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"required","site":"optional","item_lines":"hidden","attachment":"optional","period":"hidden"}'::jsonb
    ),
    (
      'tips',
      '{"counterparty":"optional","person":"optional","site":"optional","item_lines":"optional","attachment":"optional","period":"optional"}'::jsonb,
      '{"counterparty":"hidden","person":"optional","site":"optional","item_lines":"hidden","attachment":"hidden","period":"hidden"}'::jsonb
    )
)
UPDATE expenses.expense_categories AS c
SET field_toggles = u.old_toggles
FROM template_orgs AS t, updates AS u
WHERE c.org_id = t.org_id
  AND c.standard_category_code = u.code
  AND c.field_toggles = u.new_toggles;

-- squawk-ignore prefer-robust-stmts -- restore FORCE ROW LEVEL SECURITY in same transaction
ALTER TABLE expenses.expense_categories FORCE ROW LEVEL SECURITY;
