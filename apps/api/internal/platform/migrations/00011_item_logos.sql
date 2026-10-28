-- +goose Up
-- Assigns food-set logos (apps/web/public/items/<slug>/logo.svg) to the demo
-- items seeded by cmd/seed. Rows that already have a logo are left unchanged.
UPDATE items SET image_slug = v.slug
FROM (VALUES
  ('RAW-CHK-01', 'chicken'),
  ('PRD-POT-01', 'potato'),
  ('SAU-FRY-01', 'sauce'),
  ('PKG-BOX-L', 'fry-box'),
  ('BEV-COL-01', 'soda')
) AS v(sku, slug)
WHERE items.sku = v.sku AND items.image_slug IS NULL;

-- +goose Down
UPDATE items SET image_slug = NULL
FROM (VALUES
  ('RAW-CHK-01', 'chicken'),
  ('PRD-POT-01', 'potato'),
  ('SAU-FRY-01', 'sauce'),
  ('PKG-BOX-L', 'fry-box'),
  ('BEV-COL-01', 'soda')
) AS v(sku, slug)
WHERE items.sku = v.sku AND items.image_slug = v.slug;
