-- +goose Up
-- Idempotency for receipt writes. A payment stores the hash of its request so a
-- replayed key can be told apart from a different body under the same key. A
-- receipt stores the optional creation key of its create request and the hash
-- of that request, and a unique index makes one key create at most one receipt
-- per organization. Existing rows stay NULL: they have no key, and a payment
-- with no request hash keeps the replay behaviour it always had.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE receipts.receipt_payments ADD COLUMN IF NOT EXISTS request_hash text;

ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS creation_key text, ADD COLUMN IF NOT EXISTS creation_hash text;

-- squawk-ignore require-concurrent-index-creation -- goose wraps this migration in a transaction; the columns were added above and are NULL on every row, so the partial index starts empty
CREATE UNIQUE INDEX IF NOT EXISTS receipts_creation_key_uq ON receipts.receipts (org_id, creation_key) WHERE creation_key IS NOT NULL;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore require-concurrent-index-deletion -- rollback runs in a transaction; the index is partial and only holds rows that carry a creation key
DROP INDEX IF EXISTS receipts.receipts_creation_key_uq;
-- squawk-ignore ban-drop-column -- rolling back the migration removes the creation key columns it added
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS creation_hash, DROP COLUMN IF EXISTS creation_key;
-- squawk-ignore ban-drop-column -- rolling back the migration removes the request hash column it added
ALTER TABLE receipts.receipt_payments DROP COLUMN IF EXISTS request_hash;
