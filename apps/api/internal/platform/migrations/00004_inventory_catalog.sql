-- +goose Up
ALTER TABLE categories
  ADD COLUMN parent_id UUID REFERENCES categories(id) ON DELETE RESTRICT,
  ADD COLUMN path LTREE,
  ADD COLUMN depth INT NOT NULL DEFAULT 0,
  ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE categories
SET path = text2ltree(
  CASE WHEN slug ~ '^[0-9]' THEN 'c_' ELSE '' END ||
  regexp_replace(lower(slug), '[^a-z0-9_]', '_', 'g')
);
ALTER TABLE categories ALTER COLUMN path SET NOT NULL;
CREATE INDEX categories_parent_idx ON categories(parent_id);
CREATE INDEX categories_path_idx ON categories USING GIST(path);

ALTER TABLE locations
  ADD COLUMN is_facility BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN zone_slug VARCHAR(50) NOT NULL DEFAULT 'inventory_storage',
  ADD COLUMN class_slug VARCHAR(50) NOT NULL DEFAULT 'perishable',
  ADD COLUMN storage_capability VARCHAR(50),
  ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
UPDATE locations
SET is_facility = parent_id IS NULL;
CREATE INDEX locations_parent_idx ON locations(parent_id);

ALTER TABLE items
  ADD COLUMN storage_requirement VARCHAR(50) NOT NULL DEFAULT 'ambient',
  ADD COLUMN warn_threshold NUMERIC(12,3),
  ADD COLUMN image_slug VARCHAR(100);

ALTER TABLE item_location_settings
  ADD COLUMN warn_threshold NUMERIC(12,3);

CREATE TABLE inventory_movement_batches (
  id UUID PRIMARY KEY,
  request_id UUID NOT NULL UNIQUE,
  request_hash CHAR(64) NOT NULL,
  action VARCHAR(20) NOT NULL CHECK (action IN ('receive','transfer','waste','consume','adjust')),
  operator_id VARCHAR(128) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE stock_movements
  ADD COLUMN batch_id UUID REFERENCES inventory_movement_batches(id) ON DELETE RESTRICT;
CREATE INDEX stock_movements_batch_idx ON stock_movements(batch_id);
CREATE INDEX stock_movements_item_location_idx ON stock_movements(item_id, location_id, created_at);

-- +goose Down
DROP INDEX stock_movements_item_location_idx;
DROP INDEX stock_movements_batch_idx;
ALTER TABLE stock_movements DROP COLUMN batch_id;
DROP TABLE inventory_movement_batches;
ALTER TABLE item_location_settings DROP COLUMN warn_threshold;
ALTER TABLE items DROP COLUMN image_slug;
ALTER TABLE items DROP COLUMN warn_threshold;
ALTER TABLE items DROP COLUMN storage_requirement;
DROP INDEX locations_parent_idx;
ALTER TABLE locations DROP COLUMN updated_at;
ALTER TABLE locations DROP COLUMN storage_capability;
ALTER TABLE locations DROP COLUMN class_slug;
ALTER TABLE locations DROP COLUMN zone_slug;
ALTER TABLE locations DROP COLUMN is_facility;
DROP INDEX categories_path_idx;
DROP INDEX categories_parent_idx;
ALTER TABLE categories DROP COLUMN is_active;
ALTER TABLE categories DROP COLUMN depth;
ALTER TABLE categories DROP COLUMN path;
ALTER TABLE categories DROP COLUMN parent_id;
