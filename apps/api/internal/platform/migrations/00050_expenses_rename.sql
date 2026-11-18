-- +goose Up
-- Product rename receipts -> expenses (module, schema, tables, columns and the
-- permission and metering keys that name them). Rows, indexes, grants and
-- row-level security follow the objects, so nothing is copied. Stored audit and
-- event rows (identity.iam_audit, metering.processed_events, outbox_events) keep
-- their historic names; only current state is renamed.
--
-- Every object name is checked before it is renamed. The explicit list covers
-- the names this repository created; the sweep at the end renames any remaining
-- object whose name still contains "receipt" (including names PostgreSQL
-- generated), so a re-run or a server-generated name cannot be left behind.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- a. Schema. The tables move into a new schema and the old one is dropped. The
-- end state is the same as ALTER SCHEMA ... RENAME: rows, indexes, grants and
-- row-level security follow the tables. It is written this way because sqlc
-- reads these migrations to type-check the queries and does not model a schema
-- rename.
CREATE SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receipts SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receipt_categories SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receipt_payments SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receipt_lines SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.org_field_configs SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.exchange_rates SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.currencies SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.currency_denominations SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.bank_accounts SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receivers SET SCHEMA expenses;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS receipts.receipt_revisions SET SCHEMA expenses;
-- squawk-ignore ban-drop-schema -- intentional: the receipts schema is empty once its tables have moved
DROP SCHEMA receipts;

-- b. Tables
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.receipts RENAME TO expenses;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.receipt_categories RENAME TO expense_categories;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.receipt_payments RENAME TO expense_payments;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.receipt_lines RENAME TO expense_lines;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.receipt_revisions RENAME TO expense_revisions;

-- c. Columns
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_payments RENAME COLUMN receipt_id TO expense_id;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_lines RENAME COLUMN receipt_id TO expense_id;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_revisions RENAME COLUMN receipt_id TO expense_id;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.org_field_configs RENAME COLUMN receipt_lines_enabled TO expense_lines_enabled;

-- d. Constraints and indexes named explicitly by earlier migrations. A name that
-- is not present is skipped here and handled by the sweep below.
-- +goose StatementBegin
DO $$
DECLARE
  item record;
BEGIN
  FOR item IN
    SELECT * FROM (VALUES
      ('expenses', 'receipts_pkey', 'expenses_pkey'),
      ('expenses', 'receipts_object_key_key', 'expenses_object_key_key'),
      ('expenses', 'receipts_org_id_id_key', 'expenses_org_id_id_key'),
      ('expenses', 'receipts_org_category_fkey', 'expenses_org_category_fkey'),
      ('expenses', 'receipts_file_fields_all_or_none', 'expenses_file_fields_all_or_none'),
      ('expenses', 'receipts_purchase_at_idx', 'expenses_purchase_at_idx'),
      ('expenses', 'receipts_category_idx', 'expenses_category_idx'),
      ('expenses', 'receipts_org_id_idx', 'expenses_org_id_idx'),
      ('expenses', 'receipts_title_trgm_idx', 'expenses_title_trgm_idx'),
      ('expenses', 'receipts_notes_trgm_idx', 'expenses_notes_trgm_idx'),
      ('expenses', 'receipts_filename_trgm_idx', 'expenses_filename_trgm_idx'),
      ('expense_categories', 'receipt_categories_pkey', 'expense_categories_pkey'),
      ('expense_categories', 'receipt_categories_slug_key', 'expense_categories_slug_key'),
      ('expense_categories', 'receipt_categories_org_id_id_key', 'expense_categories_org_id_id_key'),
      ('expense_categories', 'receipt_categories_org_name_fa_key', 'expense_categories_org_name_fa_key'),
      ('expense_categories', 'receipt_categories_org_name_en_key', 'expense_categories_org_name_en_key'),
      ('expense_payments', 'receipt_payments_pkey', 'expense_payments_pkey'),
      ('expense_payments', 'receipt_payments_org_id_id_key', 'expense_payments_org_id_id_key'),
      ('expense_payments', 'receipt_payments_org_idempotency_key_key', 'expense_payments_org_idempotency_key_key'),
      ('expense_payments', 'receipt_payments_org_receipt_fkey', 'expense_payments_org_expense_fkey'),
      ('expense_payments', 'receipt_payments_active_idx', 'expense_payments_active_idx'),
      ('expense_payments', 'receipt_payments_receipt_idx', 'expense_payments_expense_idx'),
      ('expense_payments', 'receipt_payments_org_id_idx', 'expense_payments_org_id_idx'),
      ('expense_lines', 'receipt_lines_pkey', 'expense_lines_pkey'),
      ('expense_lines', 'receipt_lines_receipt_id_fkey', 'expense_lines_expense_id_fkey'),
      ('expense_lines', 'receipt_lines_org_receipt_idx', 'expense_lines_org_expense_idx'),
      ('expense_lines', 'receipt_lines_item_id_idx', 'expense_lines_item_id_idx')
    ) AS v(table_name, old_name, new_name)
  LOOP
    IF EXISTS (
      SELECT 1
      FROM pg_constraint c
      JOIN pg_class t ON t.oid = c.conrelid
      JOIN pg_namespace n ON n.oid = t.relnamespace
      WHERE n.nspname = 'expenses' AND t.relname = item.table_name AND c.conname = item.old_name
    ) THEN
      EXECUTE format('ALTER TABLE expenses.%I RENAME CONSTRAINT %I TO %I', item.table_name, item.old_name, item.new_name);
    ELSIF EXISTS (
      SELECT 1
      FROM pg_class i
      JOIN pg_namespace n ON n.oid = i.relnamespace
      WHERE n.nspname = 'expenses' AND i.relname = item.old_name AND i.relkind = 'i'
    ) THEN
      EXECUTE format('ALTER INDEX expenses.%I RENAME TO %I', item.old_name, item.new_name);
    END IF;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- e. Append-only trigger and its function. The function moves to the expenses
-- schema with the new names; the body is the 00014 body with receipt names
-- replaced. The trigger is recreated so it calls the new function, then the old
-- function is dropped wherever it lives.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.expense_payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'expense_payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'expense_payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.expense_id IS DISTINCT FROM OLD.expense_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
  THEN
    RAISE EXCEPTION 'expense_payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS receipt_payments_append_only ON expenses.expense_payments;
CREATE TRIGGER expense_payments_append_only
  BEFORE UPDATE OR DELETE ON expenses.expense_payments
  FOR EACH ROW EXECUTE FUNCTION expenses.expense_payments_append_only();

-- +goose StatementBegin
DO $$
DECLARE
  old_fn record;
BEGIN
  FOR old_fn IN
    SELECT p.oid::regprocedure AS signature
    FROM pg_proc p
    JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE p.proname = 'receipt_payments_append_only' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    EXECUTE format('DROP FUNCTION %s', old_fn.signature);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- f. Entitlement limit columns. Renaming the column of org_limit_overrides breaks
-- the 00042 reader, whose RETURNS TABLE names the column; PostgreSQL cannot change
-- a function's return columns with CREATE OR REPLACE, so it is dropped and created
-- again with the same body and grants.
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE entitlements.plans RENAME COLUMN limit_receipts_per_month TO limit_expenses_per_month;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE entitlements.org_limit_overrides RENAME COLUMN limit_receipts_per_month TO limit_expenses_per_month;

-- squawk-ignore ban-drop-function -- intentional: the function is recreated with the same body and grants, or replaced by the renamed copy
DROP FUNCTION IF EXISTS entitlements.list_org_limit_overrides();
-- +goose StatementBegin
CREATE FUNCTION entitlements.list_org_limit_overrides()
RETURNS TABLE (
  org_id uuid,
  limit_seats bigint,
  limit_active_items bigint,
  limit_expenses_per_month bigint,
  limit_storage_bytes bigint,
  changed_by text,
  reason text,
  updated_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
AS $$
  SELECT org_id, limit_seats, limit_active_items, limit_expenses_per_month, limit_storage_bytes, changed_by, reason, updated_at
  FROM entitlements.org_limit_overrides
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_org_limit_overrides() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_org_limit_overrides() TO PUBLIC;

-- g. Usage meter. The projection stores one row per organization and meter, and
-- its CHECK names the meters. The constraint is dropped, the rows are rewritten
-- and the constraint is added again. metering.processed_events is an event log
-- and keeps its history.
-- squawk-ignore ban-drop-constraint -- intentional: the CHECK on meter names is dropped and re-added in the same migration
ALTER TABLE metering.org_usage_projections DROP CONSTRAINT IF EXISTS org_usage_meter_valid;
-- The tenant policy on these tables reads app.org_id, which this migration does
-- not set, so a forced row-level security policy would fail the cast on every row.
-- The table owner is exempt from row security only while it is not forced, so it
-- is lifted for the rewrite and restored straight after.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections NO FORCE ROW LEVEL SECURITY;
UPDATE metering.org_usage_projections SET meter = 'expenses' WHERE meter = 'receipts';
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections FORCE ROW LEVEL SECURITY;
-- squawk-ignore constraint-missing-not-valid -- intentional: the projection table has one row per organization and meter, so the validating scan is short
ALTER TABLE metering.org_usage_projections ADD CONSTRAINT org_usage_meter_valid
  CHECK (meter IN ('seats', 'active_items', 'expenses', 'storage_bytes'));

-- h. Permission keys stored as role data. The keys are rewritten in place; the
-- prefix is replaced and the rest of the key is kept. identity.role_permissions is
-- forced under row security for the same reason as the usage meter above.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions NO FORCE ROW LEVEL SECURITY;
UPDATE identity.role_permissions
SET permission = 'expenses.' || substring(permission FROM length('receipts.') + 1)
WHERE permission LIKE 'receipts.%';
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions FORCE ROW LEVEL SECURITY;

-- i. Runtime role grants. Grants follow the objects, so the renamed schema keeps
-- the 00030 and 00037 privileges; these statements state the same grants for the
-- new name and are idempotent. The append-only table expense_revisions is then
-- set back to SELECT and INSERT, as 00048 set receipt_revisions. The block is a
-- no-op when the role does not exist, as in 00037.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping expenses schema grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA expenses TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA expenses TO %I', app_role);
  EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA expenses TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA expenses GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA expenses GRANT USAGE, SELECT ON SEQUENCES TO %I', app_role);
  EXECUTE format('REVOKE ALL ON expenses.expense_revisions FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.expense_revisions TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- j. Sweep. Renames every remaining constraint, index, sequence, policy and
-- trigger whose name contains "receipt", in any schema. Names PostgreSQL
-- generated (for example receipts_pkey, *_check, *_not_null) are covered here.
-- Functions are not swept: the only receipt-named function was replaced above.
-- A NOT NULL constraint is renamed on a best-effort basis: its name is cosmetic.
-- +goose StatementBegin
DO $$
DECLARE
  item record;
BEGIN
  FOR item IN
    SELECT n.nspname AS schema_name, t.relname AS table_name, c.conname AS object_name, c.contype::text AS kind
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE c.conname LIKE '%receipt%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    IF item.kind = 'n' THEN
      BEGIN
        EXECUTE format('ALTER TABLE %I.%I RENAME CONSTRAINT %I TO %I', item.schema_name, item.table_name, item.object_name, replace(item.object_name, 'receipt', 'expense'));
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'kept NOT NULL constraint name %: %', item.object_name, SQLERRM;
      END;
    ELSE
      EXECUTE format('ALTER TABLE %I.%I RENAME CONSTRAINT %I TO %I', item.schema_name, item.table_name, item.object_name, replace(item.object_name, 'receipt', 'expense'));
    END IF;
  END LOOP;

  FOR item IN
    SELECT n.nspname AS schema_name, c.relname AS object_name, c.relkind::text AS kind
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind IN ('i', 'S') AND c.relname LIKE '%receipt%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    IF item.kind = 'S' THEN
      EXECUTE format('ALTER SEQUENCE %I.%I RENAME TO %I', item.schema_name, item.object_name, replace(item.object_name, 'receipt', 'expense'));
    ELSE
      EXECUTE format('ALTER INDEX %I.%I RENAME TO %I', item.schema_name, item.object_name, replace(item.object_name, 'receipt', 'expense'));
    END IF;
  END LOOP;

  FOR item IN
    SELECT n.nspname AS schema_name, t.relname AS table_name, p.polname AS object_name
    FROM pg_policy p
    JOIN pg_class t ON t.oid = p.polrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE p.polname LIKE '%receipt%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    EXECUTE format('ALTER POLICY %I ON %I.%I RENAME TO %I', item.object_name, item.schema_name, item.table_name, replace(item.object_name, 'receipt', 'expense'));
  END LOOP;

  FOR item IN
    SELECT n.nspname AS schema_name, t.relname AS table_name, g.tgname AS object_name
    FROM pg_trigger g
    JOIN pg_class t ON t.oid = g.tgrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE NOT g.tgisinternal AND g.tgname LIKE '%receipt%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    EXECUTE format('ALTER TRIGGER %I ON %I.%I RENAME TO %I', item.object_name, item.schema_name, item.table_name, replace(item.object_name, 'receipt', 'expense'));
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Reverses the rename. Each step mirrors the Up step in reverse order. The sweep
-- renames every object whose name contains "expense" back to "receipt"; it runs
-- before the schema and table names are restored, and no object created before
-- this migration contains "expense", so the mapping is exact. Stored audit and
-- event rows were never rewritten, so nothing is restored for them.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Permission keys and usage meter, back to the receipt names. Row security is lifted
-- for the owner's rewrites, as in the Up section.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions NO FORCE ROW LEVEL SECURITY;
UPDATE identity.role_permissions
SET permission = 'receipts.' || substring(permission FROM length('expenses.') + 1)
WHERE permission LIKE 'expenses.%';
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint -- intentional: the CHECK on meter names is dropped and re-added in the same migration
ALTER TABLE metering.org_usage_projections DROP CONSTRAINT IF EXISTS org_usage_meter_valid;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections NO FORCE ROW LEVEL SECURITY;
UPDATE metering.org_usage_projections SET meter = 'receipts' WHERE meter = 'expenses';
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.org_usage_projections FORCE ROW LEVEL SECURITY;
-- squawk-ignore constraint-missing-not-valid -- intentional: the projection table has one row per organization and meter, so the validating scan is short
ALTER TABLE metering.org_usage_projections ADD CONSTRAINT org_usage_meter_valid
  CHECK (meter IN ('seats', 'active_items', 'receipts', 'storage_bytes'));

-- Entitlement limit columns and the 00042 reader.
-- squawk-ignore ban-drop-function -- intentional: the function is recreated with the same body and grants, or replaced by the renamed copy
DROP FUNCTION IF EXISTS entitlements.list_org_limit_overrides();
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE entitlements.plans RENAME COLUMN limit_expenses_per_month TO limit_receipts_per_month;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE entitlements.org_limit_overrides RENAME COLUMN limit_expenses_per_month TO limit_receipts_per_month;

-- +goose StatementBegin
CREATE FUNCTION entitlements.list_org_limit_overrides()
RETURNS TABLE (
  org_id uuid,
  limit_seats bigint,
  limit_active_items bigint,
  limit_receipts_per_month bigint,
  limit_storage_bytes bigint,
  changed_by text,
  reason text,
  updated_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
AS $$
  SELECT org_id, limit_seats, limit_active_items, limit_receipts_per_month, limit_storage_bytes, changed_by, reason, updated_at
  FROM entitlements.org_limit_overrides
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_org_limit_overrides() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_org_limit_overrides() TO PUBLIC;

-- Append-only function and trigger, back to the receipt names in the receipts
-- schema. The old function is recreated in public, where 00014 created it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.receipt_payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'receipt_payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'receipt_payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.receipt_id IS DISTINCT FROM OLD.receipt_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
  THEN
    RAISE EXCEPTION 'receipt_payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS expense_payments_append_only ON expenses.expense_payments;
CREATE TRIGGER receipt_payments_append_only
  BEFORE UPDATE OR DELETE ON expenses.expense_payments
  FOR EACH ROW EXECUTE FUNCTION public.receipt_payments_append_only();
-- squawk-ignore ban-drop-function -- intentional: the function is recreated with the same body and grants, or replaced by the renamed copy
DROP FUNCTION IF EXISTS expenses.expense_payments_append_only();

-- Column names, back to receipt_id and receipt_lines_enabled.
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.org_field_configs RENAME COLUMN expense_lines_enabled TO receipt_lines_enabled;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_lines RENAME COLUMN expense_id TO receipt_id;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_payments RENAME COLUMN expense_id TO receipt_id;
-- squawk-ignore prefer-robust-stmts,renaming-column -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE expenses.expense_revisions RENAME COLUMN expense_id TO receipt_id;

-- Sweep back: every constraint, index, sequence, policy and trigger whose name
-- contains "expense" is renamed to "receipt". This runs in every schema, so the
-- entitlement limit constraints are included.
-- +goose StatementBegin
DO $$
DECLARE
  item record;
BEGIN
  FOR item IN
    SELECT n.nspname AS schema_name, t.relname AS table_name, c.conname AS object_name, c.contype::text AS kind
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE c.conname LIKE '%expense%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    IF item.kind = 'n' THEN
      BEGIN
        EXECUTE format('ALTER TABLE %I.%I RENAME CONSTRAINT %I TO %I', item.schema_name, item.table_name, item.object_name, replace(item.object_name, 'expense', 'receipt'));
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'kept NOT NULL constraint name %: %', item.object_name, SQLERRM;
      END;
    ELSE
      EXECUTE format('ALTER TABLE %I.%I RENAME CONSTRAINT %I TO %I', item.schema_name, item.table_name, item.object_name, replace(item.object_name, 'expense', 'receipt'));
    END IF;
  END LOOP;

  FOR item IN
    SELECT n.nspname AS schema_name, c.relname AS object_name, c.relkind::text AS kind
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE c.relkind IN ('i', 'S') AND c.relname LIKE '%expense%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    IF item.kind = 'S' THEN
      EXECUTE format('ALTER SEQUENCE %I.%I RENAME TO %I', item.schema_name, item.object_name, replace(item.object_name, 'expense', 'receipt'));
    ELSE
      EXECUTE format('ALTER INDEX %I.%I RENAME TO %I', item.schema_name, item.object_name, replace(item.object_name, 'expense', 'receipt'));
    END IF;
  END LOOP;

  FOR item IN
    SELECT n.nspname AS schema_name, t.relname AS table_name, p.polname AS object_name
    FROM pg_policy p
    JOIN pg_class t ON t.oid = p.polrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE p.polname LIKE '%expense%' AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  LOOP
    EXECUTE format('ALTER POLICY %I ON %I.%I RENAME TO %I', item.object_name, item.schema_name, item.table_name, replace(item.object_name, 'expense', 'receipt'));
  END LOOP;
END
$$;
-- +goose StatementEnd

-- Tables, then the schema. The schema is recreated and the tables move back, as
-- in the Up step, and the runtime role's privileges on the schema are restored.
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.expense_lines RENAME TO receipt_lines;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.expense_payments RENAME TO receipt_payments;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.expense_categories RENAME TO receipt_categories;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.expense_revisions RENAME TO receipt_revisions;
-- squawk-ignore prefer-robust-stmts,renaming-table -- goose wraps this migration in a transaction; intentional: product rename receipts -> expenses, deployed with the API that reads the new names
ALTER TABLE IF EXISTS expenses.expenses RENAME TO receipts;
CREATE SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receipts SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receipt_categories SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receipt_payments SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receipt_lines SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.org_field_configs SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.exchange_rates SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.currencies SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.currency_denominations SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.bank_accounts SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receivers SET SCHEMA receipts;
-- squawk-ignore ban-set-schema,prefer-robust-stmts -- intentional: the receipts tables move to the expenses schema (product rename); goose wraps this migration in a transaction
ALTER TABLE IF EXISTS expenses.receipt_revisions SET SCHEMA receipts;
-- squawk-ignore ban-drop-schema -- intentional: the receipts schema is empty once its tables have moved
DROP SCHEMA expenses;

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping receipts schema grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA receipts TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA receipts TO %I', app_role);
  EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA receipts TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA receipts GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', app_role);
  EXECUTE format('ALTER DEFAULT PRIVILEGES IN SCHEMA receipts GRANT USAGE, SELECT ON SEQUENCES TO %I', app_role);
  EXECUTE format('REVOKE ALL ON receipts.receipt_revisions FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON receipts.receipt_revisions TO %I', app_role);
END
$$;
-- +goose StatementEnd
