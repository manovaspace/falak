-- +goose Up
CREATE TABLE receipt_categories (
  id UUID PRIMARY KEY,
  slug VARCHAR(50) NOT NULL UNIQUE,
  name_fa VARCHAR(100) NOT NULL,
  name_en VARCHAR(100) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO receipt_categories (id, slug, name_fa, name_en, sort_order) VALUES
 ('c1111111-1111-1111-1111-111111111111','ingredients','مواد اولیه','Ingredients',1),
 ('c2222222-2222-2222-2222-222222222222','produce','میوه و سبزیجات','Produce',2),
 ('c3333333-3333-3333-3333-333333333333','packaging','بسته‌بندی','Packaging',3),
 ('c4444444-4444-4444-4444-444444444444','equipment','تجهیزات','Equipment',4),
 ('c5555555-5555-5555-5555-555555555555','utilities','خدمات و قبوض','Utilities',5),
 ('c6666666-6666-6666-6666-666666666666','other','سایر','Other',6);

CREATE TABLE currencies (
  code CHAR(3) PRIMARY KEY,
  name VARCHAR(64) NOT NULL,
  minor_unit_scale SMALLINT NOT NULL CHECK (minor_unit_scale BETWEEN 0 AND 6),
  is_active BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE TABLE currency_denominations (
  currency_code CHAR(3) NOT NULL REFERENCES currencies(code),
  code VARCHAR(16) NOT NULL,
  label VARCHAR(32) NOT NULL,
  to_minor_unit NUMERIC(24,8) NOT NULL CHECK (to_minor_unit > 0),
  PRIMARY KEY(currency_code, code)
);
CREATE TABLE exchange_rates (
  id UUID PRIMARY KEY,
  base_currency CHAR(3) NOT NULL REFERENCES currencies(code),
  quote_currency CHAR(3) NOT NULL REFERENCES currencies(code),
  rate NUMERIC(24,10) NOT NULL CHECK (rate > 0),
  effective_at TIMESTAMPTZ NOT NULL,
  source VARCHAR(100),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(base_currency, quote_currency, effective_at)
);
INSERT INTO currencies (code, name, minor_unit_scale) VALUES ('IRR','Rial',0);
INSERT INTO currency_denominations (currency_code, code, label, to_minor_unit) VALUES ('IRR','toman','Toman',10);

CREATE TABLE receipts (
  id UUID PRIMARY KEY,
  title VARCHAR(200),
  category_id UUID NOT NULL REFERENCES receipt_categories(id) ON DELETE RESTRICT,
  currency_code CHAR(3) NOT NULL REFERENCES currencies(code),
  denomination_code VARCHAR(16) NOT NULL,
  entered_amount NUMERIC(24,8) NOT NULL CHECK (entered_amount > 0),
  amount_minor_units NUMERIC(30,0) NOT NULL CHECK (amount_minor_units > 0),
  quantity NUMERIC(20,6),
  quantity_unit VARCHAR(20),
  notes TEXT,
  purchase_at TIMESTAMPTZ NOT NULL,
  uploader_subject VARCHAR(128) NOT NULL,
  original_filename VARCHAR(255) NOT NULL,
  media_type VARCHAR(100) NOT NULL,
  file_size BIGINT NOT NULL CHECK (file_size > 0),
  object_key VARCHAR(128) NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  FOREIGN KEY(currency_code, denomination_code) REFERENCES currency_denominations(currency_code, code),
  CHECK ((quantity IS NULL AND quantity_unit IS NULL) OR (quantity > 0 AND quantity_unit IN ('kg','g','l','ml','count','pack')))
);
CREATE INDEX receipts_purchase_at_idx ON receipts(purchase_at DESC);
CREATE INDEX receipts_category_idx ON receipts(category_id, purchase_at DESC);

-- +goose Down
DROP TABLE receipts;
DROP TABLE exchange_rates;
DROP TABLE currency_denominations;
DROP TABLE currencies;
DROP TABLE receipt_categories;
