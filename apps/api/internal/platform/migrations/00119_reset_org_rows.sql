-- +goose Up
-- Tenant factory reset must remove rows from append-only and insert-only tables.
-- Their guard triggers and restricted grants protect normal application writes,
-- while a reset still has to delete the organization's own rows in one
-- transaction. This SECURITY DEFINER maintenance function performs the delete
-- with user triggers disabled on each table, scoped strictly to tables that
-- carry an org_id column, and re-enables the triggers immediately.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.reset_org_rows(p_org uuid, p_tables text[])
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog
AS $$
DECLARE
    table_name text;
    rel record;
    context_org uuid;
BEGIN
    context_org := nullif(pg_catalog.current_setting('app.org_id', true), '')::uuid;
    IF context_org IS NULL OR context_org <> p_org THEN
        RAISE EXCEPTION 'reset_org_rows: app.org_id must match the reset organization'
            USING ERRCODE = '42501';
    END IF;
    FOREACH table_name IN ARRAY p_tables LOOP
        SELECT c.oid, n.nspname AS schema_name, c.relname AS rel_name
          INTO rel
          FROM pg_catalog.pg_class c
          JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
         WHERE c.oid = pg_catalog.to_regclass(table_name);
        IF NOT FOUND THEN
            RAISE EXCEPTION 'reset_org_rows: unknown table %', table_name;
        END IF;
        IF rel.schema_name IN ('pg_catalog', 'information_schema') OR rel.schema_name LIKE 'pg_toast%' THEN
            RAISE EXCEPTION 'reset_org_rows: table % is not tenant data', table_name;
        END IF;
        IF NOT EXISTS (
            SELECT 1
              FROM pg_catalog.pg_attribute a
             WHERE a.attrelid = rel.oid
               AND a.attname = 'org_id'
               AND a.attnum > 0
               AND NOT a.attisdropped
        ) THEN
            RAISE EXCEPTION 'reset_org_rows: table % has no org_id column', table_name;
        END IF;

        EXECUTE format('ALTER TABLE %I.%I DISABLE TRIGGER USER', rel.schema_name, rel.rel_name);
        EXECUTE format('DELETE FROM %I.%I WHERE org_id = $1', rel.schema_name, rel.rel_name) USING p_org;
        EXECUTE format('ALTER TABLE %I.%I ENABLE TRIGGER USER', rel.schema_name, rel.rel_name);
    END LOOP;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.reset_org_rows(uuid, text[]) FROM PUBLIC;

-- +goose StatementBegin
DO $$
DECLARE
    app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
        EXECUTE format('GRANT EXECUTE ON FUNCTION public.reset_org_rows(uuid, text[]) TO %I', app_role);
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS public.reset_org_rows(uuid, text[]);
