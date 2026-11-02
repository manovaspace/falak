-- +goose Up
-- ADR-045 D8: an organization's modules are an entitlement checked before the
-- permission. Inventory and finance are the two modules this release knows.
-- Billing later owns the subscription; today an operator sets the rows through
-- cmd/entitlements.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS entitlements;

CREATE TABLE IF NOT EXISTS entitlements.org_modules (
  org_id uuid NOT NULL,
  module text NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  valid_until timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, module),
  CONSTRAINT org_modules_module_valid CHECK (module IN ('inventory', 'finance'))
);

-- Every organization that already owns identity data, plus the migration-time
-- default organization, starts with both modules enabled. ON CONFLICT keeps
-- the Up section idempotent and never overwrites an operator's choice.
INSERT INTO entitlements.org_modules (org_id, module, enabled)
SELECT orgs.org_id, modules.module, TRUE
FROM (
  SELECT org_id FROM identity.fryto_access_subjects WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.fryto_user_roles WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.roles WHERE org_id IS NOT NULL
  UNION
  SELECT NULLIF(current_setting('fryto.default_org_id', true), '')::uuid
) AS orgs(org_id)
CROSS JOIN (VALUES ('inventory'), ('finance')) AS modules(module)
WHERE orgs.org_id IS NOT NULL
ON CONFLICT (org_id, module) DO NOTHING;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS entitlements.org_modules;
