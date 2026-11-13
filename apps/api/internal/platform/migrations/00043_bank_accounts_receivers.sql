-- +goose Up
-- Bank accounts and receivers are organization-scoped reference lists that
-- receipts point at. Each row belongs to one organization; the tenant policy
-- and the runtime grants below follow the receipts tables in 00029 and 00037.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- A bank account belongs to exactly one person: holder_name is that person's
-- name, and holder_subject is set only when that person has a system account.
CREATE TABLE IF NOT EXISTS receipts.bank_accounts (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  holder_name text NOT NULL CHECK (char_length(btrim(holder_name)) BETWEEN 1 AND 120),
  holder_subject text CHECK (holder_subject IS NULL OR char_length(holder_subject) <= 128),
  bank_name text NOT NULL CHECK (char_length(btrim(bank_name)) BETWEEN 1 AND 80),
  account_ref text CHECK (account_ref IS NULL OR char_length(account_ref) <= 64),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT bank_accounts_org_id_id_key UNIQUE (org_id, id)
);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed; the table is new and empty
CREATE INDEX IF NOT EXISTS bank_accounts_org_active_holder_idx
  ON receipts.bank_accounts (org_id, is_active, holder_name);

CREATE TABLE IF NOT EXISTS receipts.receivers (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 120),
  description text CHECK (description IS NULL OR char_length(description) <= 500),
  phone text CHECK (phone IS NULL OR phone ~ '^[+0-9 -]{1,32}$'),
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT receivers_org_id_id_key UNIQUE (org_id, id)
);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed; the table is new and empty
CREATE INDEX IF NOT EXISTS receivers_org_active_name_idx
  ON receipts.receivers (org_id, is_active, name);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.bank_accounts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.bank_accounts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON receipts.bank_accounts;
CREATE POLICY tenant_isolation ON receipts.bank_accounts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receivers ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receivers FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON receipts.receivers;
CREATE POLICY tenant_isolation ON receipts.receivers
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Default privileges from 00030 and 00037 only cover roles that existed when
-- they ran. Grant the runtime role explicitly, as 00042 does, so a runtime role
-- introduced later is complete after one migrate up. FORCE row-level security
-- still applies to every statement the role runs.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping bank_accounts and receivers grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA receipts TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON receipts.bank_accounts TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON receipts.receivers TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rolling back the migration discards the reference lists it created
DROP TABLE IF EXISTS receipts.receivers;
-- squawk-ignore ban-drop-table -- rolling back the migration discards the reference lists it created
DROP TABLE IF EXISTS receipts.bank_accounts;
