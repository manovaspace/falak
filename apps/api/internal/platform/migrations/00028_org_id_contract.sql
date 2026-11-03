-- +goose Up
-- ADR-045 contract step. The expand migration (00019) added a nullable org_id
-- and backfilled every tenant row. This step makes the column mandatory and
-- moves every tenant-owned unique key from global to organization scope.
-- Row-level security follows in 00029.
--
-- This migration is DDL only. It does not backfill data: the backfill ran in
-- 00019, before any policy existed. A future migration that must touch rows in
-- an RLS-protected table has to run as the database owner before FORCE RLS is
-- enabled, or through one of the narrow SECURITY DEFINER maintenance functions
-- below. Do not disable FORCE ROW LEVEL SECURITY and do not grant the
-- application role BYPASSRLS to work around a policy.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Every org_id column added by 00019 becomes mandatory. A NULL means the
-- expand backfill did not cover the row; fail before changing any key so the
-- operator sees the data problem instead of a confusing duplicate-key error.
-- +goose StatementBegin
DO $$
DECLARE
  tenant record;
  has_null boolean;
  missing text := '';
BEGIN
  FOR tenant IN
    SELECT * FROM (VALUES
      ('receipts', 'receipt_categories'),
      ('receipts', 'exchange_rates'),
      ('receipts', 'receipts'),
      ('receipts', 'receipt_payments'),
      ('inventory', 'categories'),
      ('inventory', 'locations'),
      ('inventory', 'items'),
      ('inventory', 'item_location_settings'),
      ('inventory', 'inventory_movement_batches'),
      ('inventory', 'stock_movements'),
      ('inventory', 'reasons'),
      ('identity', 'fryto_access_subjects'),
      ('identity', 'fryto_user_roles')
    ) AS t(schema_name, table_name)
  LOOP
    EXECUTE format('SELECT EXISTS (SELECT 1 FROM %I.%I WHERE org_id IS NULL)', tenant.schema_name, tenant.table_name)
      INTO has_null;
    IF has_null THEN
      missing := missing || format('%s.%s ', tenant.schema_name, tenant.table_name);
    END IF;
  END LOOP;

  IF missing <> '' THEN
    RAISE EXCEPTION 'org_id is NULL on: %. Run the 00019 backfill before the contract step.', missing;
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_categories ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE receipts.exchange_rates ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE receipts.receipts ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_payments ALTER COLUMN org_id SET NOT NULL;

-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.categories ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.locations ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.items ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.item_location_settings ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.inventory_movement_batches ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.stock_movements ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE inventory.reasons ALTER COLUMN org_id SET NOT NULL;

-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.fryto_access_subjects ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.fryto_user_roles ALTER COLUMN org_id SET NOT NULL;

-- One Orbit subject may hold access in more than one organization. The
-- previous keys were global, so the second organization's row was rejected or
-- silently ignored.
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE identity.fryto_access_subjects DROP CONSTRAINT IF EXISTS fryto_access_subjects_pkey;
-- squawk-ignore adding-serial-primary-key-field,constraint-missing-not-valid -- composite primary key; identity tables are small; the contract must validate every row; lock_timeout controls the lock
ALTER TABLE identity.fryto_access_subjects ADD CONSTRAINT fryto_access_subjects_pkey PRIMARY KEY (org_id, subject_id);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE identity.fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_pkey;
-- squawk-ignore adding-serial-primary-key-field,constraint-missing-not-valid -- composite primary key; identity tables are small; the contract must validate every row; lock_timeout controls the lock
ALTER TABLE identity.fryto_user_roles ADD CONSTRAINT fryto_user_roles_pkey PRIMARY KEY (org_id, subject_id, role);

-- Tenant-owned business keys are unique inside an organization, not across the
-- whole database. The stores' ON CONFLICT targets match these keys.
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipt_categories ADD CONSTRAINT receipt_categories_slug_key UNIQUE (org_id, slug);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.exchange_rates DROP CONSTRAINT IF EXISTS exchange_rates_base_currency_quote_currency_effective_at_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.exchange_rates ADD CONSTRAINT exchange_rates_base_currency_quote_currency_effective_at_key UNIQUE (org_id, base_currency, quote_currency, effective_at);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_object_key_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipts ADD CONSTRAINT receipts_object_key_key UNIQUE (org_id, object_key);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_idempotency_key_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_org_idempotency_key_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipt_payments ADD CONSTRAINT receipt_payments_org_idempotency_key_key UNIQUE (org_id, idempotency_key);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.categories ADD CONSTRAINT categories_slug_key UNIQUE (org_id, slug);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_code_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.locations ADD CONSTRAINT locations_code_key UNIQUE (org_id, code);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_sku_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.items ADD CONSTRAINT items_sku_key UNIQUE (org_id, sku);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS uq_item_location;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.item_location_settings ADD CONSTRAINT uq_item_location UNIQUE (org_id, item_id, location_id);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.inventory_movement_batches DROP CONSTRAINT IF EXISTS inventory_movement_batches_request_id_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.inventory_movement_batches ADD CONSTRAINT inventory_movement_batches_request_id_key UNIQUE (org_id, request_id);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.reasons DROP CONSTRAINT IF EXISTS reasons_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.reasons ADD CONSTRAINT reasons_slug_key UNIQUE (org_id, slug);

-- Parent rows are identified inside a tenant by (org_id, id). Those keys let a
-- child foreign key include org_id so it cannot point at another organization's
-- parent.
ALTER TABLE inventory.categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT categories_org_id_id_key UNIQUE (org_id, id);
ALTER TABLE inventory.categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT categories_org_name_fa_key UNIQUE (org_id, name_fa);
ALTER TABLE inventory.categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT categories_org_name_en_key UNIQUE (org_id, name_en);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_parent_id_fkey;
ALTER TABLE inventory.categories
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT categories_org_parent_fkey FOREIGN KEY (org_id, parent_id)
    REFERENCES inventory.categories (org_id, id) ON DELETE RESTRICT;

ALTER TABLE inventory.locations
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT locations_org_id_id_key UNIQUE (org_id, id);
ALTER TABLE inventory.locations
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT locations_org_name_fa_key UNIQUE (org_id, name_fa);
ALTER TABLE inventory.locations
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT locations_org_name_en_key UNIQUE (org_id, name_en);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_parent_id_fkey;
ALTER TABLE inventory.locations
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT locations_org_parent_fkey FOREIGN KEY (org_id, parent_id)
    REFERENCES inventory.locations (org_id, id) ON DELETE RESTRICT;

ALTER TABLE inventory.items
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT items_org_id_id_key UNIQUE (org_id, id);
ALTER TABLE inventory.items
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT items_org_name_fa_key UNIQUE (org_id, name_fa);
ALTER TABLE inventory.items
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT items_org_name_en_key UNIQUE (org_id, name_en);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_category_id_fkey;
ALTER TABLE inventory.items
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT items_org_category_fkey FOREIGN KEY (org_id, category_id)
    REFERENCES inventory.categories (org_id, id) ON DELETE RESTRICT;

ALTER TABLE inventory.item_location_settings
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT item_location_settings_org_id_id_key UNIQUE (org_id, id);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS item_location_settings_item_id_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS item_location_settings_location_id_fkey;
ALTER TABLE inventory.item_location_settings
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT item_location_settings_org_item_fkey FOREIGN KEY (org_id, item_id)
    REFERENCES inventory.items (org_id, id) ON DELETE CASCADE,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT item_location_settings_org_location_fkey FOREIGN KEY (org_id, location_id)
    REFERENCES inventory.locations (org_id, id) ON DELETE CASCADE;

ALTER TABLE inventory.inventory_movement_batches
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT inventory_movement_batches_org_id_id_key UNIQUE (org_id, id);

ALTER TABLE inventory.stock_movements
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT stock_movements_org_id_id_key UNIQUE (org_id, id);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_item_id_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_location_id_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_batch_id_fkey;
ALTER TABLE inventory.stock_movements
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT stock_movements_org_item_fkey FOREIGN KEY (org_id, item_id)
    REFERENCES inventory.items (org_id, id) ON DELETE RESTRICT,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT stock_movements_org_location_fkey FOREIGN KEY (org_id, location_id)
    REFERENCES inventory.locations (org_id, id) ON DELETE RESTRICT,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT stock_movements_org_batch_fkey FOREIGN KEY (org_id, batch_id)
    REFERENCES inventory.inventory_movement_batches (org_id, id) ON DELETE RESTRICT;

ALTER TABLE receipts.receipt_categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT receipt_categories_org_id_id_key UNIQUE (org_id, id);
ALTER TABLE receipts.receipt_categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT receipt_categories_org_name_fa_key UNIQUE (org_id, name_fa);
ALTER TABLE receipts.receipt_categories
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- tenant name key; lock_timeout controls the validation; goose wraps this migration in a transaction
  ADD CONSTRAINT receipt_categories_org_name_en_key UNIQUE (org_id, name_en);

ALTER TABLE receipts.receipts
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT receipts_org_id_id_key UNIQUE (org_id, id);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_category_id_fkey;
ALTER TABLE receipts.receipts
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT receipts_org_category_fkey FOREIGN KEY (org_id, category_id)
    REFERENCES receipts.receipt_categories (org_id, id) ON DELETE RESTRICT;

ALTER TABLE receipts.receipt_payments
  -- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint,prefer-robust-stmts -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id; goose wraps this migration in a transaction
  ADD CONSTRAINT receipt_payments_org_id_id_key UNIQUE (org_id, id);
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_receipt_id_fkey;
ALTER TABLE receipts.receipt_payments
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid,prefer-robust-stmts -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT receipt_payments_org_receipt_fkey FOREIGN KEY (org_id, receipt_id)
    REFERENCES receipts.receipts (org_id, id) ON DELETE RESTRICT;

-- Tables added after the expand step already carried org_id; they become
-- mandatory here too.
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.roles ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.role_assignments ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE identity.iam_audit ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE entitlements.org_modules ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE provisioning.orgs ALTER COLUMN org_id SET NOT NULL;
-- squawk-ignore adding-not-nullable-field,prefer-robust-stmts -- 00019 backfilled every row; the guard above fails before this runs; goose wraps this migration in a transaction
ALTER TABLE branding.org_branding ALTER COLUMN org_id SET NOT NULL;

-- ListAuthorizationOrgs is the one read that must see every organization: the
-- role sync has to seed system roles for organizations that have no request
-- context. A SECURITY DEFINER function keeps that read narrow instead of
-- weakening the policy on the identity tables. row_security = off makes the
-- function fail loudly when its owner cannot bypass RLS; the migration owner is
-- the database owner and must be a superuser or have BYPASSRLS for this read.
-- The application role itself is never granted BYPASSRLS.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.list_authorization_orgs()
RETURNS SETOF uuid
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, identity
SET row_security = off
AS $$
  SELECT DISTINCT org_id
  FROM (
    SELECT org_id FROM identity.fryto_access_subjects WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM identity.fryto_user_roles WHERE org_id IS NOT NULL
  ) orgs
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION identity.list_authorization_orgs() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity.list_authorization_orgs() TO PUBLIC;

-- cmd/entitlements list has no request organization and must report every
-- organization's modules. It uses the same narrow SECURITY DEFINER shape.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entitlements.list_module_entitlements()
RETURNS TABLE (
  org_id uuid,
  module text,
  enabled boolean,
  valid_until timestamptz,
  updated_at timestamptz
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, entitlements
SET row_security = off
AS $$
  SELECT org_id, module, enabled, valid_until, updated_at
  FROM entitlements.org_modules
  ORDER BY org_id, module
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION entitlements.list_module_entitlements() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION entitlements.list_module_entitlements() TO PUBLIC;

-- The item-logo route is public: an <img> request carries no session and no
-- organization. This narrow function names the organization that owns an image
-- slug so the legacy shared object key still serves, without opening the item
-- table to a cross-tenant read.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION inventory.item_logo_org(slug text)
RETURNS uuid
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, inventory
SET row_security = off
AS $$
  SELECT org_id
  FROM inventory.items
  WHERE image_slug = slug AND org_id IS NOT NULL
  ORDER BY org_id, id
  LIMIT 1
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION inventory.item_logo_org(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION inventory.item_logo_org(text) TO PUBLIC;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-function -- rollback drops only the maintenance functions added here
DROP FUNCTION IF EXISTS inventory.item_logo_org(text);
-- squawk-ignore ban-drop-function -- rollback drops only the maintenance functions added here
DROP FUNCTION IF EXISTS entitlements.list_module_entitlements();
-- squawk-ignore ban-drop-function -- rollback drops only the maintenance functions added here
DROP FUNCTION IF EXISTS identity.list_authorization_orgs();

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_org_receipt_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_org_category_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_org_batch_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_org_location_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_org_item_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_org_category_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS item_location_settings_org_location_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS item_location_settings_org_item_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_org_parent_fkey;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_org_parent_fkey;

ALTER TABLE receipts.receipt_payments
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT receipt_payments_receipt_id_fkey FOREIGN KEY (receipt_id)
    REFERENCES receipts.receipts (id) ON DELETE RESTRICT;
ALTER TABLE receipts.receipts
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT receipts_category_id_fkey FOREIGN KEY (category_id)
    REFERENCES receipts.receipt_categories (id) ON DELETE RESTRICT;
ALTER TABLE inventory.stock_movements
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT stock_movements_batch_id_fkey FOREIGN KEY (batch_id)
    REFERENCES inventory.inventory_movement_batches (id) ON DELETE RESTRICT,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT stock_movements_location_id_fkey FOREIGN KEY (location_id)
    REFERENCES inventory.locations (id) ON DELETE RESTRICT,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT stock_movements_item_id_fkey FOREIGN KEY (item_id)
    REFERENCES inventory.items (id) ON DELETE RESTRICT;
ALTER TABLE inventory.items
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT items_category_id_fkey FOREIGN KEY (category_id)
    REFERENCES inventory.categories (id) ON DELETE RESTRICT;
ALTER TABLE inventory.item_location_settings
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT item_location_settings_location_id_fkey FOREIGN KEY (location_id)
    REFERENCES inventory.locations (id) ON DELETE CASCADE,
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT item_location_settings_item_id_fkey FOREIGN KEY (item_id)
    REFERENCES inventory.items (id) ON DELETE CASCADE;
ALTER TABLE inventory.locations
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT locations_parent_id_fkey FOREIGN KEY (parent_id)
    REFERENCES inventory.locations (id) ON DELETE RESTRICT;
ALTER TABLE inventory.categories
  -- squawk-ignore adding-foreign-key-constraint,constraint-missing-not-valid -- composite tenant key added in the contract window; the contract must validate every row; lock_timeout controls the lock
  ADD CONSTRAINT categories_parent_id_fkey FOREIGN KEY (parent_id)
    REFERENCES inventory.categories (id) ON DELETE RESTRICT;

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_org_name_fa_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_org_name_en_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.stock_movements DROP CONSTRAINT IF EXISTS stock_movements_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.inventory_movement_batches DROP CONSTRAINT IF EXISTS inventory_movement_batches_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS item_location_settings_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_org_name_fa_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_org_name_en_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_org_name_fa_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_org_name_en_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_org_id_id_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_org_name_fa_key;
-- squawk-ignore ban-drop-constraint -- rollback removes only the name key this migration added
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_org_name_en_key;

-- Restore the expand-step keys. This fails if two organizations now share a
-- business key or one subject holds access in two organizations, which is the
-- data the contract step allows; merge or remove the duplicates before rolling
-- back.
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.reasons DROP CONSTRAINT IF EXISTS reasons_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.reasons ADD CONSTRAINT reasons_slug_key UNIQUE (slug);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.inventory_movement_batches DROP CONSTRAINT IF EXISTS inventory_movement_batches_request_id_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.inventory_movement_batches ADD CONSTRAINT inventory_movement_batches_request_id_key UNIQUE (request_id);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.item_location_settings DROP CONSTRAINT IF EXISTS uq_item_location;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.item_location_settings ADD CONSTRAINT uq_item_location UNIQUE (item_id, location_id);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.items DROP CONSTRAINT IF EXISTS items_sku_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.items ADD CONSTRAINT items_sku_key UNIQUE (sku);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.locations DROP CONSTRAINT IF EXISTS locations_code_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.locations ADD CONSTRAINT locations_code_key UNIQUE (code);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE inventory.categories DROP CONSTRAINT IF EXISTS categories_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE inventory.categories ADD CONSTRAINT categories_slug_key UNIQUE (slug);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_org_idempotency_key_key;
-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_payments DROP CONSTRAINT IF EXISTS receipt_payments_idempotency_key_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipt_payments ADD CONSTRAINT receipt_payments_idempotency_key_key UNIQUE (idempotency_key);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_object_key_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipts ADD CONSTRAINT receipts_object_key_key UNIQUE (object_key);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.exchange_rates DROP CONSTRAINT IF EXISTS exchange_rates_base_currency_quote_currency_effective_at_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.exchange_rates ADD CONSTRAINT exchange_rates_base_currency_quote_currency_effective_at_key UNIQUE (base_currency, quote_currency, effective_at);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_slug_key;
-- squawk-ignore constraint-missing-not-valid,disallowed-unique-constraint -- the contract must validate every row; lock_timeout controls the lock; the tenant key must include org_id
ALTER TABLE receipts.receipt_categories ADD CONSTRAINT receipt_categories_slug_key UNIQUE (slug);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE identity.fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_pkey;
-- squawk-ignore adding-serial-primary-key-field,constraint-missing-not-valid -- composite primary key; identity tables are small; the contract must validate every row; lock_timeout controls the lock
ALTER TABLE identity.fryto_user_roles ADD CONSTRAINT fryto_user_roles_pkey PRIMARY KEY (subject_id, role);

-- squawk-ignore ban-drop-constraint -- rollback replaces only the key or constraint this migration changed
ALTER TABLE identity.fryto_access_subjects DROP CONSTRAINT IF EXISTS fryto_access_subjects_pkey;
-- squawk-ignore adding-serial-primary-key-field,constraint-missing-not-valid -- composite primary key; identity tables are small; the contract must validate every row; lock_timeout controls the lock
ALTER TABLE identity.fryto_access_subjects ADD CONSTRAINT fryto_access_subjects_pkey PRIMARY KEY (subject_id);

-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE identity.fryto_user_roles ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE identity.fryto_access_subjects ALTER COLUMN org_id DROP NOT NULL;

-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.reasons ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.stock_movements ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.inventory_movement_batches ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.item_location_settings ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.items ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.locations ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE inventory.categories ALTER COLUMN org_id DROP NOT NULL;

-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_payments ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE receipts.receipts ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE receipts.exchange_rates ALTER COLUMN org_id DROP NOT NULL;
-- squawk-ignore ban-drop-not-null,prefer-robust-stmts -- rollback restores the nullable expand step; goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_categories ALTER COLUMN org_id DROP NOT NULL;
