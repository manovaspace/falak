-- +goose Up
-- Preset scope (scope_type, scope_id) and audit reason on identity.invite_roles
-- so site managers and admins can invite members directly into a site or
-- location and preserve the audit reason on acceptance (IAM design §9, §16.1;
-- issue #539).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles
  ADD COLUMN IF NOT EXISTS scope_type text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS scope_id text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS reason text NOT NULL DEFAULT '';

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles
  DROP COLUMN IF EXISTS reason,
  DROP COLUMN IF EXISTS scope_id,
  DROP COLUMN IF EXISTS scope_type;
