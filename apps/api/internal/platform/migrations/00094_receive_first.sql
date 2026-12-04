-- +goose Up
-- Receive first (manovaspace/falak#621, ADR-082, money design section 11).
-- A receive may name a supplier party and carry an "invoice later" flag. Inventory
-- emits inventory.receive.recorded for it; finance projects it into the unbilled
-- receipts list and links receipts to bill lines. Every table is tenant-owned and
-- forced under RLS (app.org_id). No row is backfilled.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Inventory: the receive batch keeps its supplier (a parties id, no foreign key
-- across the module boundary) and the invoice-later flag. Existing batches are
-- all false, so the check passes without a scan that blocks writers.
ALTER TABLE inventory.inventory_movement_batches
  ADD COLUMN IF NOT EXISTS supplier_party_id uuid,
  ADD COLUMN IF NOT EXISTS invoice_later boolean NOT NULL DEFAULT false;

ALTER TABLE inventory.inventory_movement_batches
  DROP CONSTRAINT IF EXISTS inventory_movement_batches_invoice_later_check;
ALTER TABLE inventory.inventory_movement_batches
  ADD CONSTRAINT inventory_movement_batches_invoice_later_check
  CHECK (NOT invoice_later OR action = 'receive');

-- Finance: one unbilled receipt per receive batch. The projection is keyed by the
-- batch, so a replayed or re-emitted event writes the same row again.
CREATE TABLE IF NOT EXISTS expenses.unbilled_receipts (
  org_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  site_id uuid NOT NULL,
  supplier_party_id uuid,
  received_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, batch_id)
);

-- The lines of a receipt, in the order inventory recorded them. line_index is
-- assigned by the projection from the event order, never taken from a client.
CREATE TABLE IF NOT EXISTS expenses.unbilled_receipt_lines (
  org_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  line_index integer NOT NULL CHECK (line_index >= 0),
  item_id uuid NOT NULL,
  location_id uuid NOT NULL,
  quantity numeric(20,3) NOT NULL CHECK (quantity > 0),
  PRIMARY KEY (org_id, batch_id, line_index),
  CONSTRAINT unbilled_receipt_lines_receipt_fkey FOREIGN KEY (org_id, batch_id)
    REFERENCES expenses.unbilled_receipts (org_id, batch_id) ON DELETE RESTRICT
);

-- Void tombstones. A void that reaches finance before the receive record leaves a
-- row here, and the late record then writes nothing (ADR-082 reordering rule).
CREATE TABLE IF NOT EXISTS expenses.voided_receipts (
  org_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  voided_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, batch_id)
);

-- A bill line linked to a receipt. Links are edited in place (unlink), never
-- deleted. At most one active link per line and receipt. line_id has no foreign key
-- to expense_lines: replacing a bill's lines deletes and re-inserts them, and a
-- released link keeps its history (finding 2). The application refuses the
-- replacement while any link is active, and the expense foreign key keeps the
-- link in the bill's organization.
CREATE TABLE IF NOT EXISTS expenses.receipt_links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  expense_id uuid NOT NULL,
  line_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  created_by text NOT NULL CHECK (char_length(created_by) BETWEEN 1 AND 200),
  created_at timestamptz NOT NULL DEFAULT now(),
  unlinked_at timestamptz,
  unlinked_reason text CHECK (unlinked_reason IS NULL OR char_length(unlinked_reason) <= 200),
  CONSTRAINT receipt_links_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT receipt_links_org_expense_fkey FOREIGN KEY (org_id, expense_id)
    REFERENCES expenses.expenses (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT receipt_links_org_batch_fkey FOREIGN KEY (org_id, batch_id)
    REFERENCES expenses.unbilled_receipts (org_id, batch_id) ON DELETE RESTRICT,
  CONSTRAINT receipt_links_state_check CHECK ((unlinked_at IS NULL) = (unlinked_reason IS NULL))
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS receipt_links_active_key
  ON expenses.receipt_links (org_id, line_id, batch_id)
  WHERE unlinked_at IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS receipt_links_active_batch_idx
  ON expenses.receipt_links (org_id, batch_id)
  WHERE unlinked_at IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS receipt_links_org_expense_idx
  ON expenses.receipt_links (org_id, expense_id);

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.unbilled_receipts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.unbilled_receipts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.unbilled_receipts;
CREATE POLICY tenant_isolation ON expenses.unbilled_receipts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.unbilled_receipt_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.unbilled_receipt_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.unbilled_receipt_lines;
CREATE POLICY tenant_isolation ON expenses.unbilled_receipt_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.voided_receipts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.voided_receipts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.voided_receipts;
CREATE POLICY tenant_isolation ON expenses.voided_receipts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.receipt_links ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.receipt_links FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.receipt_links;
CREATE POLICY tenant_isolation ON expenses.receipt_links
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants. Receipts and their lines are insert-only projections; links
-- and tombstones are never deleted by the application.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT ON expenses.unbilled_receipts TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON expenses.unbilled_receipt_lines TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON expenses.voided_receipts TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE ON expenses.receipt_links TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Run Down only before any receive-first record or link exists: it drops them.
DROP TABLE IF EXISTS expenses.receipt_links;
DROP TABLE IF EXISTS expenses.voided_receipts;
DROP TABLE IF EXISTS expenses.unbilled_receipt_lines;
DROP TABLE IF EXISTS expenses.unbilled_receipts;

ALTER TABLE inventory.inventory_movement_batches
  DROP CONSTRAINT IF EXISTS inventory_movement_batches_invoice_later_check;
ALTER TABLE inventory.inventory_movement_batches
  DROP COLUMN IF EXISTS invoice_later,
  DROP COLUMN IF EXISTS supplier_party_id;
