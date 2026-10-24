-- +goose Up
CREATE EXTENSION IF NOT EXISTS ltree;

CREATE TABLE categories (
  id UUID PRIMARY KEY,
  slug VARCHAR(50) NOT NULL UNIQUE,
  name_fa VARCHAR(100) NOT NULL,
  name_en VARCHAR(100) NOT NULL,
  icon VARCHAR(50) NOT NULL DEFAULT 'package',
  sort_order INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE locations (
  id UUID PRIMARY KEY,
  parent_id UUID REFERENCES locations(id) ON DELETE RESTRICT,
  code VARCHAR(30) NOT NULL UNIQUE,
  name_fa VARCHAR(100) NOT NULL,
  name_en VARCHAR(100) NOT NULL,
  type VARCHAR(30) NOT NULL DEFAULT 'STORAGE',
  path LTREE NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE items (
  id UUID PRIMARY KEY,
  category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  sku VARCHAR(30) NOT NULL UNIQUE,
  name_fa VARCHAR(150) NOT NULL,
  name_en VARCHAR(150) NOT NULL,
  unit VARCHAR(15) NOT NULL DEFAULT 'kg',
  min_threshold NUMERIC(12,3) NOT NULL DEFAULT 0,
  target_stock NUMERIC(12,3) NOT NULL DEFAULT 0,
  cost_per_unit NUMERIC(15,2) NOT NULL DEFAULT 0,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE item_location_settings (
  id UUID PRIMARY KEY,
  item_id UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
  location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
  min_threshold NUMERIC(12,3) NOT NULL DEFAULT 0,
  target_stock NUMERIC(12,3) NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_item_location UNIQUE (item_id, location_id)
);
CREATE TABLE stock_movements (
  id UUID PRIMARY KEY,
  item_id UUID NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
  location_id UUID NOT NULL REFERENCES locations(id) ON DELETE RESTRICT,
  movement_type VARCHAR(20) NOT NULL,
  quantity NUMERIC(12,3) NOT NULL,
  reference_id VARCHAR(100),
  operator_id VARCHAR(128) NOT NULL,
  operator_name VARCHAR(100) NOT NULL,
  notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO categories (id, slug, name_fa, name_en, icon, sort_order) VALUES
 ('11111111-1111-1111-1111-111111111111','raw-ingredients','مواد اولیه','Raw Ingredients','egg',1),
 ('22222222-2222-2222-2222-222222222222','produce','میوه و سبزیجات','Produce','apple',2),
 ('33333333-3333-3333-3333-333333333333','sauces','سس‌ها و چاشنی‌ها','Sauces','container',3),
 ('44444444-4444-4444-4444-444444444444','packaging','بسته‌بندی','Packaging','box',4),
 ('55555555-5555-5555-5555-555555555555','beverages','نوشیدنی‌ها','Beverages','cup',5);
INSERT INTO locations (id, parent_id, code, name_fa, name_en, type, path) VALUES
 ('a1111111-1111-1111-1111-111111111111',NULL,'REST-MAIN','رستوران مرکزی','Main Restaurant','STORE','rest'),
 ('a2222222-2222-2222-2222-222222222222','a1111111-1111-1111-1111-111111111111','COLD-ROOM','سردخانه مرکزی','Central Cold Room','STORAGE','rest.cold_room'),
 ('a3333333-3333-3333-3333-333333333333','a2222222-2222-2222-2222-222222222222','FREEZER-1','فریزر ۱','Freezer #1','STORAGE','rest.cold_room.freezer_1'),
 ('a4444444-4444-4444-4444-444444444444','a3333333-3333-3333-3333-333333333333','FRZ-1-SHELF-B','طبقه B فریزر ۱','Shelf B, Freezer 1','STORAGE','rest.cold_room.freezer_1.shelf_b');

-- +goose Down
DROP TABLE stock_movements;
DROP TABLE item_location_settings;
DROP TABLE items;
DROP TABLE locations;
DROP TABLE categories;
