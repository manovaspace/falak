-- +goose Up
-- +goose NO TRANSACTION
-- Step 1 of splitting receipts into its own service (ADR-042 D5): receipts own
-- these tables and no other module reads or writes them. The move is metadata
-- only; rows, sequences, indexes, constraints and triggers move with each
-- table. Every statement is idempotent so re-running the Up section is a no-op.
-- The transaction is explicit because goose's implicit one cannot run with the
-- NO TRANSACTION marker squawk needs to see for the ALTER statements.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
CREATE SCHEMA IF NOT EXISTS receipts;

-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.receipt_categories SET SCHEMA receipts;
-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.currencies SET SCHEMA receipts;
-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.currency_denominations SET SCHEMA receipts;
-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.exchange_rates SET SCHEMA receipts;
-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.receipts SET SCHEMA receipts;
-- squawk-ignore ban-set-schema -- intentional: receipts owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.receipt_payments SET SCHEMA receipts;
COMMIT;

-- +goose Down
-- +goose NO TRANSACTION
-- Move the receipts tables back to public so the previous binary, which reads
-- unqualified names, keeps working after a deployment rollback.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.receipt_categories SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.currencies SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.currency_denominations SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.exchange_rates SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.receipts SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS receipts.receipt_payments SET SCHEMA public;

-- squawk-ignore ban-drop-schema -- rollback: the receipts schema is empty after the tables move back
DROP SCHEMA IF EXISTS receipts;
COMMIT;
