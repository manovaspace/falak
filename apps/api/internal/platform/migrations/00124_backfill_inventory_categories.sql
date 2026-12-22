-- +goose Up
-- Idempotently seed the default restaurant inventory.categories template (2 roots
-- + 18 children, matching 00005_inventory_categories.sql and
-- apps/api/internal/modules/inventory/store_template.go) for existing orgs in
-- provisioning.orgs that currently have 0 rows in inventory.categories
-- (manovaspace/falak#1487).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.categories NO FORCE ROW LEVEL SECURITY;

WITH target_orgs AS (
  SELECT o.org_id
  FROM provisioning.orgs o
  WHERE NOT EXISTS (
    SELECT 1
    FROM inventory.categories c
    WHERE c.org_id = o.org_id
  )
),
inserted_roots AS (
  INSERT INTO inventory.categories (id, org_id, slug, name_fa, name_en, icon, sort_order, path, depth, is_active)
  SELECT
    md5('falak-inventory-category-' || t.org_id::text || '-' || r.slug)::uuid,
    t.org_id,
    r.slug,
    r.name_fa,
    r.name_en,
    r.icon,
    r.sort_order,
    text2ltree('c_' || r.slug),
    0,
    TRUE
  FROM target_orgs t
  CROSS JOIN (
    VALUES
      ('food', 'خوراکی', 'Food', 'food', 0),
      ('non_food', 'غیرخوراکی', 'Non-food', 'category', 1)
  ) AS r(slug, name_fa, name_en, icon, sort_order)
  ON CONFLICT (org_id, slug) DO NOTHING
  RETURNING id, org_id, slug, path
),
category_seed(slug, name_fa, name_en, icon, parent_slug, sort_order) AS (
  VALUES
    ('protein', 'پروتئین', 'Protein', 'meat', 'food', 1),
    ('seafood', 'غذای دریایی', 'Seafood', 'fish', 'food', 2),
    ('dairy_eggs', 'لبنیات و تخم‌مرغ', 'Dairy & Eggs', 'egg', 'food', 3),
    ('produce', 'میوه و سبزی', 'Produce', 'apple', 'food', 4),
    ('bakery', 'نانوایی', 'Bakery', 'bread', 'food', 5),
    ('dry_goods', 'کالای خشک', 'Dry Goods', 'package', 'food', 6),
    ('oils_fats', 'روغن و چربی', 'Oils & Fats', 'droplet', 'food', 7),
    ('sauces_condiments', 'سس و چاشنی', 'Sauces & Condiments', 'bottle', 'food', 8),
    ('spices', 'ادویه', 'Spices', 'sparkles', 'food', 9),
    ('beverages', 'نوشیدنی', 'Beverages', 'cup', 'food', 10),
    ('disposables', 'یک‌بارمصرف', 'Disposables', 'package', 'non_food', 1),
    ('packaging', 'بسته‌بندی', 'Packaging', 'box', 'non_food', 2),
    ('cleaning_chemicals', 'مواد شوینده', 'Cleaning Chemicals', 'spray', 'non_food', 3),
    ('smallwares', 'ابزار کوچک', 'Smallwares', 'utensils', 'non_food', 4),
    ('equipment', 'تجهیزات', 'Equipment', 'wrench', 'non_food', 5),
    ('uniforms', 'لباس کار', 'Uniforms', 'shirt', 'non_food', 6),
    ('office', 'اداری', 'Office', 'briefcase', 'non_food', 7),
    ('other', 'سایر', 'Other', 'ellipsis', 'non_food', 8)
)
INSERT INTO inventory.categories (id, org_id, parent_id, slug, name_fa, name_en, icon, sort_order, path, depth, is_active)
SELECT
  md5('falak-inventory-category-' || parent.org_id::text || '-' || seed.slug)::uuid,
  parent.org_id,
  parent.id,
  seed.slug,
  seed.name_fa,
  seed.name_en,
  seed.icon,
  seed.sort_order,
  text2ltree(parent.path::text || '.c_' || seed.slug),
  1,
  TRUE
FROM category_seed seed
JOIN inserted_roots parent ON parent.slug = seed.parent_slug
ON CONFLICT (org_id, slug) DO NOTHING;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.categories FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs FORCE ROW LEVEL SECURITY;

-- +goose Down
-- Data backfill cannot distinguish seeded rows that tenants may subsequently
-- edit or attach items to, so down is a safe no-op.
SELECT 1;
