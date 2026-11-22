-- +goose Up
-- Orbit Auth lifecycle state, written by the provisioning consumer and read by
-- the request gate on every authenticated request.
--
-- identity.membership_states holds one row per (organization, subject) that an
-- Orbit membership event has touched. Its status and tier each carry their own
-- occurred_at (status_at, tier_at): a write applies only when the event is
-- strictly newer than the stored value, so events of one organization that
-- arrive out of order, or twice, leave the same state. No row means active.
-- The table is tenant-scoped, so it uses the same forced row-level security
-- policy as the other identity tables.
--
-- identity.account_states holds one row per Orbit account that a user.disabled
-- or user.enabled event has touched. An account spans tenants and has no org_id,
-- so there is no tenant predicate to force. Row-level security is therefore NOT
-- enabled on it: a policy would be either always true or always false, and an
-- always-true policy only hides the intent. Its guard is the same ordering rule
-- (status_at), and the runtime role is granted table access only.
--
-- provisioning.orgs gains status and status_at for org.suspended and
-- org.reactivated. The table keeps its existing policy from 00053, unchanged:
-- the policy is written for rows that carry org_id, and the new columns do not
-- change which rows a tenant can see.
--
-- No backfill: no row means active, and the new org status defaults to active.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.membership_states (
  org_id uuid NOT NULL,
  subject text NOT NULL CHECK (char_length(subject) BETWEEN 1 AND 128),
  status text NOT NULL CHECK (status IN ('active', 'suspended', 'removed')),
  status_at timestamptz NOT NULL,
  tier text NULL CHECK (tier IN ('owner', 'admin', 'member')),
  tier_at timestamptz NULL,
  PRIMARY KEY (org_id, subject),
  CONSTRAINT membership_states_tier_pair CHECK ((tier IS NULL) = (tier_at IS NULL))
);

-- Same policy shape as 00052: FORCE applies it to the table owner too.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.membership_states ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.membership_states FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON identity.membership_states;
CREATE POLICY tenant_isolation ON identity.membership_states
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

CREATE TABLE IF NOT EXISTS identity.account_states (
  subject text PRIMARY KEY CHECK (char_length(subject) BETWEEN 1 AND 128),
  status text NOT NULL CHECK (status IN ('active', 'disabled')),
  status_at timestamptz NOT NULL
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended'));
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs ADD COLUMN IF NOT EXISTS status_at timestamptz NULL;

-- Default privileges from 00030 and 00037 cover only roles that existed when
-- they ran. Grant the runtime role explicitly, as 00052 does.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping membership and account state grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.membership_states TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.account_states TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs DROP COLUMN IF EXISTS status_at;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs DROP COLUMN IF EXISTS status;

-- squawk-ignore ban-drop-table -- rolling back the migration discards only the membership and account states it added
DROP TABLE IF EXISTS identity.account_states;
-- squawk-ignore ban-drop-table -- rolling back the migration discards only the membership states it added
DROP TABLE IF EXISTS identity.membership_states;
