-- +goose Up
-- Drop the global unique constraint on slug (it was always implicitly per-org after org_id was added).
-- Add a composite unique constraint scoped to (org_id, slug).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-constraint -- replacing with org-scoped unique constraint
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_slug_key;
-- squawk-ignore constraint-missing-not-valid, disallowed-unique-constraint, prefer-robust-stmts -- goose wraps migration in transaction; table is small tenant data
ALTER TABLE receipts.receipt_categories ADD CONSTRAINT receipt_categories_org_slug_uniq UNIQUE (org_id, slug);

-- +goose Down
ALTER TABLE receipts.receipt_categories DROP CONSTRAINT IF EXISTS receipt_categories_org_slug_uniq;
-- Restore per-org unique constraint from 00028 so the previous binary still works.
ALTER TABLE receipts.receipt_categories ADD CONSTRAINT receipt_categories_slug_key UNIQUE (org_id, slug);
