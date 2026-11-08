-- +goose Up
-- ADR-045 D4: the runtime role is never the owner. The demo switches its API
-- processes to the non-owner login role named by falak.app_role (falak_app on
-- the demo). Earlier grant migrations (00030, 00034, 00035) cover the schemas
-- they introduced, but 00032 created public.outbox_events and its sequence with
-- no grant, so a non-owner runtime role could neither write nor relay the
-- outbox.
--
-- This migration re-applies every runtime grant, idempotently, so a newly
-- introduced runtime role is complete after one `migrate up` with APP_DB_ROLE
-- set to it. It closes the outbox gap from 00032. It grants privileges only;
-- FORCE row-level security from 00029 and 00035 still applies to every tenant
-- table the role touches, and the role gets no ownership, no BYPASSRLS and no
-- DDL rights.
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
    RAISE NOTICE 'role % does not exist; skipping runtime role grants', app_role;
    RETURN;
  END IF;

  FOREACH target_schema IN ARRAY ARRAY[
    'receipts', 'inventory', 'identity', 'entitlements', 'provisioning', 'branding', 'metering', 'people'
  ]
  LOOP
    EXECUTE format('GRANT USAGE ON SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO %I', target_schema, app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', target_schema, app_role);
    EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT USAGE, SELECT ON SEQUENCES TO %I', target_schema, app_role);
  END LOOP;

  -- public holds goose_db_version and the outbox. The ledger is read-only for
  -- the runtime role, as in 00030; the outbox is written by the producing
  -- transaction and read by the relay, so it needs the table and its identity
  -- sequence.
  EXECUTE format('GRANT USAGE ON SCHEMA public TO %I', app_role);
  EXECUTE format('GRANT SELECT ON public.goose_db_version TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON public.outbox_events TO %I', app_role);
  EXECUTE format('GRANT USAGE, SELECT ON SEQUENCE public.outbox_events_id_seq TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
-- This Down revokes only what 00037 adds that no earlier migration grants: the
-- outbox table and its sequence. Every other privilege in the Up section is
-- also granted by 00030, 00034 or 00035, and the Down of each of those revokes
-- its own grants; this Down leaves them alone.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping outbox grant revoke', app_role;
    RETURN;
  END IF;

  EXECUTE format('REVOKE SELECT, INSERT, UPDATE, DELETE ON public.outbox_events FROM %I', app_role);
  EXECUTE format('REVOKE USAGE, SELECT ON SEQUENCE public.outbox_events_id_seq FROM %I', app_role);
END
$$;
-- +goose StatementEnd
