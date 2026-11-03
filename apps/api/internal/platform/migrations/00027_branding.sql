-- +goose Up
-- Tenant branding: display name, palette and optional logo/icon object keys.
-- Branding is configuration, not a subscribable module; a provisioned
-- organization always owns exactly one row per organization.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS branding;

CREATE TABLE IF NOT EXISTS branding.org_branding (
  org_id uuid PRIMARY KEY,
  display_name text,
  primary_color text,
  accent_color text,
  primary_foreground text,
  logo_key text,
  icon_key text,
  updated_by text NOT NULL DEFAULT '',
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT org_branding_display_name_length CHECK (
    display_name IS NULL OR (char_length(display_name) BETWEEN 1 AND 60)
  ),
  CONSTRAINT org_branding_primary_color_format CHECK (
    primary_color IS NULL OR primary_color ~ '^#[0-9A-F]{6}$'
  ),
  CONSTRAINT org_branding_accent_color_format CHECK (
    accent_color IS NULL OR accent_color ~ '^#[0-9A-F]{6}$'
  ),
  CONSTRAINT org_branding_primary_foreground_format CHECK (
    primary_foreground IS NULL OR primary_foreground ~ '^#[0-9A-F]{6}$'
  ),
  CONSTRAINT org_branding_primary_pair CHECK (
    (primary_color IS NULL) = (primary_foreground IS NULL)
  )
);

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS branding.org_branding;
-- squawk-ignore ban-drop-schema -- rollback: the branding schema is empty after the table is dropped
DROP SCHEMA IF EXISTS branding;
