-- +goose Up
-- The staff console reads provisioning.orgs without an organization. A pooled
-- connection that carried one earlier leaves app.org_id as an empty string, not
-- NULL, so the policy cast '' to uuid and the read failed. Treat both as unset.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP POLICY IF EXISTS tenant_isolation ON provisioning.orgs;
CREATE POLICY tenant_isolation ON provisioning.orgs
  USING (nullif(current_setting('app.org_id', true), '') IS NULL OR org_id = nullif(current_setting('app.org_id', true), '')::uuid)
  WITH CHECK (nullif(current_setting('app.org_id', true), '') IS NULL OR org_id = nullif(current_setting('app.org_id', true), '')::uuid);

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON provisioning.orgs;
CREATE POLICY tenant_isolation ON provisioning.orgs
  USING (current_setting('app.org_id', true) IS NULL OR org_id = current_setting('app.org_id', true)::uuid)
  WITH CHECK (current_setting('app.org_id', true) IS NULL OR org_id = current_setting('app.org_id', true)::uuid);
