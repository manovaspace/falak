-- +goose Up
-- Backfill deprecated expenses.expenses.provider_id from counterparty_party_id
-- wherever provider_id IS NULL and a matching expenses.providers row exists (#1442).
-- NOTE: Prepared in repo only; execute against live DB only after explicit owner confirmation.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.providers NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.expenses e
SET provider_id = e.counterparty_party_id
WHERE e.provider_id IS NULL
  AND e.counterparty_party_id IS NOT NULL
  AND EXISTS (
    SELECT 1
    FROM expenses.providers p
    WHERE p.org_id = e.org_id
      AND p.id = e.counterparty_party_id
  );

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.providers FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

-- +goose Down
-- Data backfill cannot distinguish rows populated by this migration from rows
-- originally written with provider_id set, so down is a safe no-op.
SELECT 1;
