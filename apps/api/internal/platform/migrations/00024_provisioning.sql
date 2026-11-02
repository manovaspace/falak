-- +goose Up
-- ADR-045 D11: a product provisions an organization from auth.org.created
-- before it serves that organization. The consumer writes this row; the
-- migration seeds every organization that already owns identity data plus the
-- migration-time default organization, matching the entitlements seed.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS provisioning;

CREATE TABLE IF NOT EXISTS provisioning.orgs (
  org_id uuid PRIMARY KEY,
  provisioned_at timestamptz NOT NULL DEFAULT now(),
  source text NOT NULL DEFAULT ''
);

INSERT INTO provisioning.orgs (org_id, source)
SELECT orgs.org_id, 'migration'
FROM (
  SELECT org_id FROM identity.fryto_access_subjects WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.fryto_user_roles WHERE org_id IS NOT NULL
  UNION
  SELECT org_id FROM identity.roles WHERE org_id IS NOT NULL
  UNION
  SELECT NULLIF(current_setting('fryto.default_org_id', true), '')::uuid
) AS orgs(org_id)
WHERE orgs.org_id IS NOT NULL
ON CONFLICT (org_id) DO NOTHING;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS provisioning.orgs;
-- squawk-ignore ban-drop-schema -- rollback: the provisioning schema is empty after the table is dropped
DROP SCHEMA IF EXISTS provisioning;
