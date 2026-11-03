-- +goose Up
-- +goose NO TRANSACTION
-- Role assignments are addressed by id in the IAM API. The expand tables from
-- 00021 kept the composite (org, subject, role, scope) key; an assignment id
-- lets the API revoke exactly one grant. The column is added nullable, filled,
-- then made NOT NULL so existing rows and a re-run are safe. CREATE INDEX
-- CONCURRENTLY cannot run inside a transaction, so goose's implicit transaction
-- is disabled.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE identity.role_assignments ADD COLUMN IF NOT EXISTS id uuid;

UPDATE identity.role_assignments SET id = gen_random_uuid() WHERE id IS NULL;

-- squawk-ignore prefer-robust-stmts, adding-not-nullable-field -- NO TRANSACTION is required for the concurrent indexes; every row was filled above
ALTER TABLE identity.role_assignments ALTER COLUMN id SET NOT NULL;
-- squawk-ignore prefer-robust-stmts -- NO TRANSACTION is required for the concurrent indexes
ALTER TABLE identity.role_assignments ALTER COLUMN id SET DEFAULT gen_random_uuid();

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS role_assignments_id_idx
  ON identity.role_assignments (id);

-- The last-holder guard and role_in_use check count one role across subjects.
CREATE INDEX CONCURRENTLY IF NOT EXISTS role_assignments_role_scope_idx
  ON identity.role_assignments (org_id, role_key, scope_type);

-- +goose Down
-- +goose NO TRANSACTION
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP INDEX CONCURRENTLY IF EXISTS identity.role_assignments_role_scope_idx;

DROP INDEX CONCURRENTLY IF EXISTS identity.role_assignments_id_idx;

-- squawk-ignore prefer-robust-stmts, ban-drop-default -- rollback removes only the default this migration added
ALTER TABLE identity.role_assignments ALTER COLUMN id DROP DEFAULT;
-- squawk-ignore ban-drop-column -- rollback drops only the column added by this migration
ALTER TABLE identity.role_assignments DROP COLUMN IF EXISTS id;
