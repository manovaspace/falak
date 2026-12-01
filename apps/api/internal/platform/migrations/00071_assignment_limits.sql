-- +goose Up
-- Assignment expiry (expires_at, expired_audited_at) and per-assignment amount
-- limits (max_amount_minor_units) on identity.role_assignments and
-- identity.invite_roles (IAM design §7, §16.3; issue #526).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments
  ADD COLUMN IF NOT EXISTS expires_at timestamptz,
  ADD COLUMN IF NOT EXISTS max_amount_minor_units numeric(30,0) CHECK (max_amount_minor_units IS NULL OR max_amount_minor_units >= 0),
  ADD COLUMN IF NOT EXISTS expired_audited_at timestamptz;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles
  ADD COLUMN IF NOT EXISTS expires_at timestamptz,
  ADD COLUMN IF NOT EXISTS max_amount_minor_units numeric(30,0) CHECK (max_amount_minor_units IS NULL OR max_amount_minor_units >= 0);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction
CREATE INDEX IF NOT EXISTS role_assignments_expiry_audit_idx
  ON identity.role_assignments (org_id, expires_at)
  WHERE expires_at IS NOT NULL AND expired_audited_at IS NULL;

-- Backfill existing cashier role assignments to the 10,000,000 toman
-- (100,000,000 minor units / Rials) default limit. Temporarily lift FORCE RLS
-- for the cross-tenant backfill inside this migration transaction, then restore
-- it immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments NO FORCE ROW LEVEL SECURITY;

UPDATE identity.role_assignments
SET max_amount_minor_units = 100000000
WHERE role_key = 'cashier' AND max_amount_minor_units IS NULL;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP INDEX IF EXISTS identity.role_assignments_expiry_audit_idx;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_roles
  DROP COLUMN IF EXISTS max_amount_minor_units,
  DROP COLUMN IF EXISTS expires_at;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments
  DROP COLUMN IF EXISTS expired_audited_at,
  DROP COLUMN IF EXISTS max_amount_minor_units,
  DROP COLUMN IF EXISTS expires_at;
