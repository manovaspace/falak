-- +goose Up
-- ADR-045 D5-D6: permissions stay in code, roles and assignments become
-- organization-scoped data. The tables are intentionally expand-only:
-- identity.fryto_user_roles is kept for the previous binary and for the later
-- contract migration.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.roles (
  org_id uuid NOT NULL,
  key text NOT NULL,
  name text NOT NULL DEFAULT '',
  system boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (org_id, key)
);

CREATE TABLE IF NOT EXISTS identity.role_permissions (
  org_id uuid NOT NULL,
  role_key text NOT NULL,
  permission text NOT NULL,
  UNIQUE (org_id, role_key, permission)
);

CREATE TABLE IF NOT EXISTS identity.role_assignments (
  org_id uuid NOT NULL,
  subject text NOT NULL,
  role_key text NOT NULL,
  scope_type text NOT NULL DEFAULT '',
  scope_id text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (org_id, subject, role_key, scope_type, scope_id)
);

-- Copy the legacy assignments with an organization-wide scope. Existing rows
-- belong to the organization 00019 backfilled. Re-running the Up section is a
-- no-op because the unique key matches every copied row.
INSERT INTO identity.role_assignments (org_id, subject, role_key)
SELECT org_id, subject_id, role
FROM identity.fryto_user_roles
WHERE org_id IS NOT NULL
ON CONFLICT DO NOTHING;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS identity.role_assignments;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS identity.role_permissions;
-- squawk-ignore ban-drop-table -- rollback drops only tables added by this migration
DROP TABLE IF EXISTS identity.roles;
