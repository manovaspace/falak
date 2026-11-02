-- +goose Up
-- +goose NO TRANSACTION
-- Step 4 of splitting inventory into its own service (ADR-041 D5, ADR-042 D5):
-- inventory owns these tables and no other module reads or writes them. Item
-- logos are files in object storage, so they need no table of their own; the
-- item row's image_slug stays with inventory. The move is metadata only; rows,
-- indexes, constraints and identity columns move with each table. Every
-- statement is idempotent so re-running the Up section is a no-op. The
-- transaction is explicit because goose's implicit one cannot run with the
-- NO TRANSACTION marker squawk needs to see for the ALTER statements.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
CREATE SCHEMA IF NOT EXISTS inventory;

-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.categories SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.locations SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.items SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.item_location_settings SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.inventory_movement_batches SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.stock_movements SET SCHEMA inventory;
-- squawk-ignore ban-set-schema -- intentional: inventory owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.reasons SET SCHEMA inventory;
COMMIT;

-- +goose Down
-- +goose NO TRANSACTION
-- Move the inventory tables back to public so the previous binary, which reads
-- unqualified names, keeps working after a deployment rollback.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.reasons SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.stock_movements SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.inventory_movement_batches SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.item_location_settings SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.items SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.locations SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS inventory.categories SET SCHEMA public;

-- squawk-ignore ban-drop-schema -- rollback: the inventory schema is empty after the tables move back
DROP SCHEMA IF EXISTS inventory;
COMMIT;
