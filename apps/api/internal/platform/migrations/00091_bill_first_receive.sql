-- +goose Up
-- Bill-first purchase (manovaspace/falak#620, ADR-082, money design section 11).
-- Adds the consumer inboxes and the link tables the cross-module receive flow
-- writes, and the finance-side receive allocations of a bill line. Every table
-- is tenant-owned and forced under RLS (app.org_id). No row is backfilled.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Consumer inboxes. A consumer inserts the envelope id in the same transaction
-- as its effect; a second insert of the same envelope affects no row.
CREATE TABLE IF NOT EXISTS inventory.processed_events (
  envelope_id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  subject text NOT NULL CHECK (char_length(subject) BETWEEN 1 AND 200),
  processed_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS expenses.processed_events (
  envelope_id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  subject text NOT NULL CHECK (char_length(subject) BETWEEN 1 AND 200),
  processed_at timestamptz NOT NULL DEFAULT now()
);

-- Void tombstones. The void consumer writes one row per voided bill line, so a
-- posted event that reaches inventory after the void records nothing for it
-- (manovaspace/falak#620 finding 1). Rows are never deleted.
CREATE TABLE IF NOT EXISTS inventory.voided_purchase_lines (
  org_id uuid NOT NULL,
  line_id uuid NOT NULL,
  expense_id uuid NOT NULL,
  voided_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, line_id)
);

-- Inventory's side of the purchase link: one receive batch matches one bill line.
-- The remote id is a plain uuid; finance owns the line and no foreign key crosses
-- the module boundary.
CREATE TABLE IF NOT EXISTS inventory.links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  local_type text NOT NULL CHECK (local_type IN ('receive_batch')),
  local_id uuid NOT NULL,
  remote_module text NOT NULL CHECK (remote_module IN ('finance')),
  remote_type text NOT NULL CHECK (remote_type IN ('expense_line')),
  remote_id uuid NOT NULL,
  remote_version integer NOT NULL DEFAULT 1 CHECK (remote_version >= 0),
  relation text NOT NULL CHECK (relation IN ('matches')),
  created_at timestamptz NOT NULL DEFAULT now(),
  unlinked_at timestamptz,
  unlinked_reason text CHECK (unlinked_reason IS NULL OR char_length(unlinked_reason) <= 200),
  CONSTRAINT links_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT links_org_batch_fkey FOREIGN KEY (org_id, local_id)
    REFERENCES inventory.inventory_movement_batches (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT links_unlinked_state_check CHECK ((unlinked_at IS NULL) = (unlinked_reason IS NULL))
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS links_active_key
  ON inventory.links (org_id, local_type, local_id, remote_module, remote_type, remote_id)
  WHERE unlinked_at IS NULL;

-- Finance's side of the purchase: one allocation per receive allocation on a bill
-- line. The allocation row is the link to the receive batch and carries the
-- received quantity. status moves pending -> recorded or pending -> failed; a
-- correction for the line updates the same row.
CREATE TABLE IF NOT EXISTS expenses.receive_allocations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  expense_id uuid NOT NULL,
  line_id uuid NOT NULL,
  allocation_index integer NOT NULL CHECK (allocation_index >= 0),
  item_id uuid NOT NULL,
  location_id uuid NOT NULL,
  quantity numeric(20,3) NOT NULL CHECK (quantity > 0),
  request_id uuid NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'recorded', 'failed')),
  error_code text CHECK (error_code IS NULL OR char_length(error_code) <= 80),
  inventory_batch_id uuid,
  received_quantity numeric(20,3) CHECK (received_quantity IS NULL OR received_quantity > 0),
  unlinked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT receive_allocations_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT receive_allocations_org_line_index_key UNIQUE (org_id, line_id, allocation_index),
  CONSTRAINT receive_allocations_org_request_key UNIQUE (org_id, request_id),
  CONSTRAINT receive_allocations_org_expense_fkey FOREIGN KEY (org_id, expense_id)
    REFERENCES expenses.expenses (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT receive_allocations_org_line_fkey FOREIGN KEY (org_id, line_id)
    REFERENCES expenses.expense_lines (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT receive_allocations_state_check CHECK (
    (status = 'recorded') = (inventory_batch_id IS NOT NULL AND received_quantity IS NOT NULL)
    AND (status = 'failed') = (error_code IS NOT NULL)
  )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS receive_allocations_org_expense_idx
  ON expenses.receive_allocations (org_id, expense_id);

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.processed_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.processed_events FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON inventory.processed_events;
CREATE POLICY tenant_isolation ON inventory.processed_events
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.processed_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.processed_events FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.processed_events;
CREATE POLICY tenant_isolation ON expenses.processed_events
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.voided_purchase_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.voided_purchase_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON inventory.voided_purchase_lines;
CREATE POLICY tenant_isolation ON inventory.voided_purchase_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.links ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.links FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON inventory.links;
CREATE POLICY tenant_isolation ON inventory.links
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.receive_allocations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.receive_allocations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.receive_allocations;
CREATE POLICY tenant_isolation ON expenses.receive_allocations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants. Inboxes are insert-only, links and allocations are edited
-- in place (unlink, status) and never deleted by the application.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT ON inventory.processed_events TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON inventory.voided_purchase_lines TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE ON inventory.links TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON expenses.processed_events TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.receive_allocations TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Nothing depends on these tables outside this slice. Down drops them, so run
-- it only before any purchase has been posted with receive allocations.
DROP TABLE IF EXISTS expenses.receive_allocations;
DROP TABLE IF EXISTS expenses.processed_events;
DROP TABLE IF EXISTS inventory.links;
DROP TABLE IF EXISTS inventory.voided_purchase_lines;
DROP TABLE IF EXISTS inventory.processed_events;
