-- +goose Up
-- A receipt can name the bank account that paid it (payer_account_id) and the
-- receiver it was paid to (receiver_id). Both references are organization
-- scoped: the composite foreign keys include org_id, so a receipt cannot point
-- at another organization's row even if the handler check is bypassed. Both
-- columns stay NULL for receipts that name neither.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS payer_account_id uuid NULL;
ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS receiver_id uuid NULL;

-- The foreign keys are added NOT VALID so the ADD takes no full-table validation
-- scan under the lock; VALIDATE then checks the rows separately. Every row is
-- NULL in both columns when this runs, so validation finds nothing to reject.
--
-- VALIDATE runs its check query as the table owner. FORCE ROW LEVEL SECURITY
-- applies the tenant policy to the owner too, and the policy casts app.org_id,
-- which a migration does not set: on a database that already holds receipts
-- the check fails with "invalid input syntax for type uuid". The three tables
-- therefore drop FORCE for the validation and take it back before the
-- migration commits. goose runs the file in one transaction, so no other
-- session ever sees the tables without FORCE.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.bank_accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receivers NO FORCE ROW LEVEL SECURITY;

-- ON DELETE RESTRICT keeps a referenced bank account or receiver from being
-- deleted while a receipt still points at it.
ALTER TABLE receipts.receipts
  -- squawk-ignore adding-foreign-key-constraint, prefer-robust-stmts -- the constraint is added NOT VALID and validated below; lock_timeout bounds the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT receipts_org_payer_account_fkey FOREIGN KEY (org_id, payer_account_id)
    REFERENCES receipts.bank_accounts (org_id, id) ON DELETE RESTRICT NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipts VALIDATE CONSTRAINT receipts_org_payer_account_fkey;

ALTER TABLE receipts.receipts
  -- squawk-ignore adding-foreign-key-constraint, prefer-robust-stmts -- the constraint is added NOT VALID and validated below; lock_timeout bounds the lock; goose wraps this migration in a transaction
  ADD CONSTRAINT receipts_org_receiver_fkey FOREIGN KEY (org_id, receiver_id)
    REFERENCES receipts.receivers (org_id, id) ON DELETE RESTRICT NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipts VALIDATE CONSTRAINT receipts_org_receiver_fkey;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.bank_accounts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receivers FORCE ROW LEVEL SECURITY;

-- Partial indexes: only the receipts that name a payer or receiver are indexed,
-- which keeps them small and serves the reverse lookups (receipts per account
-- or per receiver) and the RESTRICT checks on delete.
-- squawk-ignore require-concurrent-index-creation -- goose wraps this migration in a transaction; the columns were added above and are NULL on every row, so the partial index starts empty
CREATE INDEX IF NOT EXISTS receipts_payer_account_id_idx
  ON receipts.receipts (org_id, payer_account_id) WHERE payer_account_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- goose wraps this migration in a transaction; the columns were added above and are NULL on every row, so the partial index starts empty
CREATE INDEX IF NOT EXISTS receipts_receiver_id_idx
  ON receipts.receipts (org_id, receiver_id) WHERE receiver_id IS NOT NULL;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore require-concurrent-index-deletion -- rollback runs in a transaction; the index is partial and small
DROP INDEX IF EXISTS receipts.receipts_receiver_id_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback runs in a transaction; the index is partial and small
DROP INDEX IF EXISTS receipts.receipts_payer_account_id_idx;
-- squawk-ignore ban-drop-constraint -- rollback removes the reference the migration added
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_org_receiver_fkey;
-- squawk-ignore ban-drop-constraint -- rollback removes the reference the migration added
ALTER TABLE receipts.receipts DROP CONSTRAINT IF EXISTS receipts_org_payer_account_fkey;
-- squawk-ignore ban-drop-column -- rolling back the migration removes the reference columns it added
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS receiver_id;
-- squawk-ignore ban-drop-column -- rolling back the migration removes the reference columns it added
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS payer_account_id;
