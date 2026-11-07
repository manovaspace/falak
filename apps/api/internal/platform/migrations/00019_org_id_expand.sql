-- +goose Up
-- Expand step for ADR-045 D4: every tenant-owned row learns which organization
-- owns it. org_id stays nullable so the previous binary keeps working; a later
-- contract migration makes it NOT NULL and adds org_id to unique keys.
--
-- Existing rows belong to the organization passed by cmd/migrate as the
-- migration-time setting falak.default_org_id. The tenant/global split is
-- documented in docs/migrations.md under "Tenancy"; global reference tables
-- (receipts.currencies and receipts.currency_denominations) do not get org_id.
--
-- The UPDATE ... WHERE org_id IS NULL makes the Up section idempotent.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE receipts.receipt_categories ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE receipts.exchange_rates ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE receipts.receipt_payments ADD COLUMN IF NOT EXISTS org_id uuid;

ALTER TABLE inventory.categories ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.locations ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.items ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.item_location_settings ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.inventory_movement_batches ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.stock_movements ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE inventory.reasons ADD COLUMN IF NOT EXISTS org_id uuid;

ALTER TABLE identity.fryto_access_subjects ADD COLUMN IF NOT EXISTS org_id uuid;
ALTER TABLE identity.fryto_user_roles ADD COLUMN IF NOT EXISTS org_id uuid;

UPDATE receipts.receipt_categories SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE receipts.exchange_rates SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE receipts.receipts SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE receipts.receipt_payments SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;

UPDATE inventory.categories SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.locations SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.items SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.item_location_settings SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.inventory_movement_batches SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.stock_movements SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE inventory.reasons SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;

UPDATE identity.fryto_access_subjects SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;
UPDATE identity.fryto_user_roles SET org_id = current_setting('falak.default_org_id')::uuid WHERE org_id IS NULL;

-- +goose Down
ALTER TABLE identity.fryto_user_roles DROP COLUMN IF EXISTS org_id;
ALTER TABLE identity.fryto_access_subjects DROP COLUMN IF EXISTS org_id;

ALTER TABLE inventory.reasons DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.stock_movements DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.inventory_movement_batches DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.item_location_settings DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.items DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.locations DROP COLUMN IF EXISTS org_id;
ALTER TABLE inventory.categories DROP COLUMN IF EXISTS org_id;

ALTER TABLE receipts.receipt_payments DROP COLUMN IF EXISTS org_id;
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS org_id;
ALTER TABLE receipts.exchange_rates DROP COLUMN IF EXISTS org_id;
ALTER TABLE receipts.receipt_categories DROP COLUMN IF EXISTS org_id;
