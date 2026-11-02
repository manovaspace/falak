-- +goose Up
-- +goose NO TRANSACTION
-- Step 4 of splitting identity into its own service (ADR-041 D5, ADR-042 D5):
-- identity owns these tables and no other module reads or writes them. The
-- move is metadata only; rows, indexes, constraints and identity columns move
-- with each table. Every statement is idempotent so re-running the Up section
-- is a no-op. The transaction is explicit because goose's implicit one cannot
-- run with the NO TRANSACTION marker squawk needs to see for the ALTER
-- statements.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
CREATE SCHEMA IF NOT EXISTS identity;

-- squawk-ignore ban-set-schema -- intentional: identity owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.fryto_access_subjects SET SCHEMA identity;
-- squawk-ignore ban-set-schema -- intentional: identity owns this table (ADR-042 D5)
ALTER TABLE IF EXISTS public.fryto_user_roles SET SCHEMA identity;
COMMIT;

-- +goose Down
-- +goose NO TRANSACTION
-- Move the identity tables back to public so the previous binary, which reads
-- unqualified names, keeps working after a deployment rollback.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

BEGIN;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS identity.fryto_user_roles SET SCHEMA public;
-- squawk-ignore ban-set-schema -- rollback: the previous binary reads public
ALTER TABLE IF EXISTS identity.fryto_access_subjects SET SCHEMA public;

-- squawk-ignore ban-drop-schema -- rollback: the identity schema is empty after the tables move back
DROP SCHEMA IF EXISTS identity;
COMMIT;
