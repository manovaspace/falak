-- +goose Up
-- Throwaway migration for the CI lint proof. It adds a NOT NULL column without a
-- default to an existing table, which existing rows cannot satisfy.
ALTER TABLE receipts
  ADD COLUMN lint_proof text NOT NULL;

-- +goose Down
ALTER TABLE receipts
  DROP COLUMN lint_proof;
