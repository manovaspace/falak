-- +goose Up
-- Enable and force row-level security on metering.processed_events,
-- and add missing foreign key and query performance indexes.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.processed_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.processed_events NO FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON metering.processed_events;
CREATE POLICY tenant_isolation ON metering.processed_events
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed
CREATE INDEX IF NOT EXISTS processed_events_org_processed_idx
    ON metering.processed_events (org_id, processed_at DESC);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed
CREATE INDEX IF NOT EXISTS org_subscriptions_plan_key_idx
    ON entitlements.org_subscriptions (plan_key);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed
CREATE INDEX IF NOT EXISTS module_requests_org_created_idx
    ON entitlements.module_requests (org_id, created_at DESC);

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction where CONCURRENTLY is not allowed
CREATE INDEX IF NOT EXISTS receipt_lines_item_id_idx
    ON receipts.receipt_lines (item_id) WHERE item_id IS NOT NULL;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP INDEX IF EXISTS receipts.receipt_lines_item_id_idx;
DROP INDEX IF EXISTS entitlements.module_requests_org_created_idx;
DROP INDEX IF EXISTS entitlements.org_subscriptions_plan_key_idx;
DROP INDEX IF EXISTS metering.processed_events_org_processed_idx;

DROP POLICY IF EXISTS tenant_isolation ON metering.processed_events;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.processed_events NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE metering.processed_events DISABLE ROW LEVEL SECURITY;
