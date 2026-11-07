-- +goose Up
-- ADR-045 D4: the application role is not the database owner. Migrations run
-- as the owner, which owns every table; the API connects as the login-only
-- role fryto_ops, which owns no table and is not a superuser. It therefore has
-- no implicit privilege, and these grants are the only reason it can read or
-- write. FORCE row-level security from 00029 still applies to every statement
-- the role runs; nothing here bypasses a tenant policy.
--
-- The role does not exist in every environment (integration tests connect as
-- the owner), so the whole block is a no-op there instead of failing.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
  target_schema text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping application grants', app_role;
    RETURN;
  END IF;

  FOREACH target_schema IN ARRAY ARRAY[
    'receipts', 'inventory', 'identity', 'entitlements', 'provisioning', 'branding'
  ]
  LOOP
    EXECUTE format('GRANT USAGE ON SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', target_schema, app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO %I', target_schema, app_role);
  END LOOP;

  -- public holds only goose_db_version. The application role may read the
  -- ledger so an idempotent `migrate up` can confirm the schema is current and
  -- exit without DDL; it may never write it, because migrations that change the
  -- schema are applied by the owner.
  EXECUTE format('GRANT USAGE ON SCHEMA public TO %I', app_role);
  EXECUTE format('GRANT SELECT ON public.goose_db_version TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
  target_schema text;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping application grant revoke', app_role;
    RETURN;
  END IF;

  FOREACH target_schema IN ARRAY ARRAY[
    'receipts', 'inventory', 'identity', 'entitlements', 'provisioning', 'branding'
  ]
  LOOP
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM %I', target_schema, app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I REVOKE USAGE, SELECT ON SEQUENCES FROM %I', target_schema, app_role);
    EXECUTE format('REVOKE ALL ON ALL SEQUENCES IN SCHEMA %I FROM %I', target_schema, app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA %I FROM %I', target_schema, app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM %I', target_schema, app_role);
  END LOOP;

  EXECUTE format('REVOKE SELECT ON public.goose_db_version FROM %I', app_role);
  EXECUTE format('REVOKE USAGE ON SCHEMA public FROM %I', app_role);
END
$$;
-- +goose StatementEnd
