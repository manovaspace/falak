-- +goose Up
-- ADR-052 and ADR-053: optional tenant fields live in a validated extras
-- document, and receipt line items are a relational table owned by receipts.
-- Inventory and receipts each keep their own allowlist; neither module reads
-- the other's tables.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore adding-not-nullable-field -- the default backfills every row in this empty-in-practice table; goose wraps this migration in a transaction
ALTER TABLE inventory.items ADD COLUMN IF NOT EXISTS extras jsonb NOT NULL DEFAULT '{}'::jsonb;

-- squawk-ignore adding-not-nullable-field -- the default backfills every row; goose wraps this migration in a transaction
ALTER TABLE receipts.receipts ADD COLUMN IF NOT EXISTS extras jsonb NOT NULL DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS inventory.org_field_configs (
    org_id uuid PRIMARY KEY,
    fields jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.org_field_configs ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.org_field_configs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON inventory.org_field_configs;
CREATE POLICY tenant_isolation ON inventory.org_field_configs
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

CREATE TABLE IF NOT EXISTS receipts.org_field_configs (
    org_id uuid PRIMARY KEY,
    receipt_lines_enabled boolean NOT NULL DEFAULT false,
    fields jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.org_field_configs ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.org_field_configs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON receipts.org_field_configs;
CREATE POLICY tenant_isolation ON receipts.org_field_configs
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

CREATE TABLE IF NOT EXISTS receipts.receipt_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL,
    receipt_id uuid NOT NULL REFERENCES receipts.receipts(id) ON DELETE CASCADE,
    item_id uuid,
    description text NOT NULL DEFAULT '',
    quantity numeric(14, 4) NOT NULL DEFAULT 1,
    unit_price numeric(14, 4) NOT NULL DEFAULT 0,
    total_price numeric(14, 4) NOT NULL DEFAULT 0,
    extras jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
-- squawk-ignore require-concurrent-index-creation -- the table is new and empty in this migration
CREATE INDEX IF NOT EXISTS receipt_lines_org_receipt_idx ON receipts.receipt_lines (org_id, receipt_id);
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE receipts.receipt_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON receipts.receipt_lines;
CREATE POLICY tenant_isolation ON receipts.receipt_lines
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rollback drops only the tables added by this migration
DROP TABLE IF EXISTS receipts.receipt_lines;
-- squawk-ignore ban-drop-table -- rollback drops only the tables added by this migration
DROP TABLE IF EXISTS receipts.org_field_configs;
-- squawk-ignore ban-drop-table -- rollback drops only the tables added by this migration
DROP TABLE IF EXISTS inventory.org_field_configs;

-- squawk-ignore ban-drop-column -- rollback restores the previous schema shape
ALTER TABLE receipts.receipts DROP COLUMN IF EXISTS extras;
-- squawk-ignore ban-drop-column -- rollback restores the previous schema shape
ALTER TABLE inventory.items DROP COLUMN IF EXISTS extras;
