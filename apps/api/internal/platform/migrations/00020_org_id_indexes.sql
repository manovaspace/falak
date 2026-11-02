-- +goose Up
-- +goose NO TRANSACTION
-- org_id indexes for the large ledgers. CREATE INDEX CONCURRENTLY cannot run
-- inside a transaction, so goose's implicit transaction is disabled.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE INDEX CONCURRENTLY IF NOT EXISTS stock_movements_org_id_idx
  ON inventory.stock_movements (org_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS receipts_org_id_idx
  ON receipts.receipts (org_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS receipt_payments_org_id_idx
  ON receipts.receipt_payments (org_id);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS receipts.receipt_payments_org_id_idx;
DROP INDEX CONCURRENTLY IF EXISTS receipts.receipts_org_id_idx;
DROP INDEX CONCURRENTLY IF EXISTS inventory.stock_movements_org_id_idx;
