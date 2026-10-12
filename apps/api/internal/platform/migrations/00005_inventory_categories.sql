-- +goose Up
-- Add the category slugs used by the Inventory UI while preserving existing
-- category IDs and their item references. Stable IDs make this seed repeatable.
INSERT INTO categories (id, slug, name_fa, name_en, icon, sort_order, path, depth, is_active)
VALUES
  (md5('fryto-category-food')::uuid, 'food', 'خوراکی', 'Food', 'food', 0, 'c_food', 0, TRUE),
  (md5('fryto-category-non_food')::uuid, 'non_food', 'غیرخوراکی', 'Non-food', 'category', 1, 'c_non_food', 0, TRUE)
ON CONFLICT (slug) DO NOTHING;

WITH category_seed(slug, name_fa, name_en, icon, parent_slug, sort_order) AS (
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
INSERT INTO categories (id, slug, name_fa, name_en, icon, sort_order, parent_id, path, depth, is_active)
SELECT md5('fryto-category-' || seed.slug)::uuid,
       seed.slug, seed.name_fa, seed.name_en, seed.icon, seed.sort_order,
       parent.id,
       text2ltree(parent.path::text || '.c_' || seed.slug),
       1, TRUE
FROM category_seed seed
JOIN categories parent ON parent.slug = seed.parent_slug
ON CONFLICT (slug) DO NOTHING;

-- Existing common categories retain their IDs, localized names, and item links.
WITH parents(parent_slug, child_slug) AS (
  VALUES ('food', 'produce'), ('food', 'beverages'),
         ('non_food', 'packaging')
)
UPDATE categories child
SET parent_id = parent.id,
    path = text2ltree(parent.path::text || '.c_' || child.slug),
    depth = 1
FROM parents mapping
JOIN categories parent ON parent.slug = mapping.parent_slug
WHERE child.slug = mapping.child_slug;

-- +goose Down
-- Preserve categories and item assignments created after this seed. The
-- rollback removes only the deterministic rows created by this migration.
UPDATE categories
SET parent_id = NULL, path = text2ltree('c_' || slug), depth = 0
WHERE slug IN ('produce', 'beverages', 'packaging');

DELETE FROM categories
WHERE id = md5('fryto-category-' || slug)::uuid
  AND slug IN (
    'protein', 'seafood', 'dairy_eggs', 'bakery',
    'dry_goods', 'oils_fats', 'sauces_condiments', 'spices', 'disposables',
    'cleaning_chemicals', 'smallwares', 'equipment', 'uniforms', 'office', 'other'
  )
  AND NOT EXISTS (SELECT 1 FROM items WHERE items.category_id = categories.id)
  AND NOT EXISTS (SELECT 1 FROM categories child WHERE child.parent_id = categories.id);

DELETE FROM categories
WHERE id = md5('fryto-category-' || slug)::uuid
  AND slug IN ('food', 'non_food')
  AND NOT EXISTS (SELECT 1 FROM items WHERE items.category_id = categories.id)
  AND NOT EXISTS (SELECT 1 FROM categories child WHERE child.parent_id = categories.id);
