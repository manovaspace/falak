-- +goose Up
ALTER TABLE fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_role_check;
ALTER TABLE fryto_user_roles ADD CONSTRAINT fryto_user_roles_role_check CHECK (role IN ('system_admin', 'admin', 'supervisor', 'staff'));

CREATE TABLE IF NOT EXISTS reasons (
  id UUID PRIMARY KEY,
  slug VARCHAR(50) UNIQUE,
  name_fa VARCHAR(100) NOT NULL,
  name_en VARCHAR(100) NOT NULL,
  type VARCHAR(20) NOT NULL CHECK (type IN ('waste', 'consume')),
  is_other BOOLEAN NOT NULL DEFAULT false,
  is_active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE items ADD COLUMN IF NOT EXISTS glyph VARCHAR(20) DEFAULT '';
ALTER TABLE items ADD COLUMN IF NOT EXISTS color VARCHAR(20) DEFAULT 'sage';

-- +goose Down
ALTER TABLE items DROP COLUMN IF EXISTS color;
ALTER TABLE items DROP COLUMN IF EXISTS glyph;
DROP TABLE IF EXISTS reasons;
ALTER TABLE fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_role_check;
ALTER TABLE fryto_user_roles ADD CONSTRAINT fryto_user_roles_role_check CHECK (role IN ('admin', 'manager', 'staff'));
