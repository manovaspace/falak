-- +goose Up
-- Stock balances. Reading a balance used to sum the whole ledger
-- (inventory.stock_movements) on every request. This migration adds
-- inventory.stock_balances, one row per organization, item and location, and
-- keeps it exact with an AFTER trigger on the ledger: each movement is applied
-- in the same transaction that writes it. The ledger stays the source of truth.
-- stock_balance_drift() compares the two and returns nothing when they agree.
--
-- A balance row exists for every pair that has at least one movement, even when
-- its quantity nets to 0. A pair with no movements left has no row.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Tenant table with composite keys to the item and the location, as in 00028.
-- ON DELETE RESTRICT: a referenced item or location cannot be deleted while it
-- still has a balance.
CREATE TABLE IF NOT EXISTS inventory.stock_balances (
  org_id uuid NOT NULL,
  item_id uuid NOT NULL,
  location_id uuid NOT NULL,
  quantity numeric(18,3) NOT NULL DEFAULT 0,
  last_movement_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, item_id, location_id),
  CONSTRAINT stock_balances_org_item_fkey FOREIGN KEY (org_id, item_id)
    REFERENCES inventory.items (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT stock_balances_org_location_fkey FOREIGN KEY (org_id, location_id)
    REFERENCES inventory.locations (org_id, id) ON DELETE RESTRICT
);

COMMENT ON TABLE inventory.stock_balances IS 'Stock balance per organization, item and location. One row exists for every pair that has at least one movement, even when its quantity nets to 0. Maintained only by the stock_movements trigger.';

-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction; the table is created in this migration and empty
CREATE INDEX IF NOT EXISTS stock_balances_org_location_idx
  ON inventory.stock_balances (org_id, location_id);

-- Same policy shape as 00029: FORCE applies it to the table owner too.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_balances ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_balances FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON inventory.stock_balances;
CREATE POLICY tenant_isolation ON inventory.stock_balances
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- The trigger function runs as the owner (SECURITY DEFINER), so every ledger
-- write updates the balance whatever the writing role is. It adds the new row
-- and removes the old one. An UPDATE is a removal of OLD followed by an
-- addition of NEW, so a changed quantity, item, location or organization stays
-- exact. The ledger row is already in its final state when an AFTER trigger
-- runs, so the MAX(created_at) read for the removed pair sees the edit.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION inventory.apply_stock_movement_to_balance()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, inventory
AS $$
DECLARE
  last_remaining timestamptz;
BEGIN
  IF TG_OP IN ('UPDATE', 'DELETE') THEN
    SELECT MAX(created_at) INTO last_remaining
    FROM inventory.stock_movements
    WHERE org_id = OLD.org_id AND item_id = OLD.item_id AND location_id = OLD.location_id;

    IF last_remaining IS NULL THEN
      DELETE FROM inventory.stock_balances
      WHERE org_id = OLD.org_id AND item_id = OLD.item_id AND location_id = OLD.location_id;
    ELSE
      UPDATE inventory.stock_balances
      SET quantity = quantity - OLD.quantity,
          last_movement_at = last_remaining,
          updated_at = now()
      WHERE org_id = OLD.org_id AND item_id = OLD.item_id AND location_id = OLD.location_id;
      IF NOT FOUND THEN
        RAISE EXCEPTION 'stock balance missing for org %, item %, location %', OLD.org_id, OLD.item_id, OLD.location_id;
      END IF;
    END IF;
  END IF;

  IF TG_OP IN ('INSERT', 'UPDATE') THEN
    INSERT INTO inventory.stock_balances (org_id, item_id, location_id, quantity, last_movement_at, updated_at)
    VALUES (NEW.org_id, NEW.item_id, NEW.location_id, NEW.quantity, NEW.created_at, now())
    ON CONFLICT (org_id, item_id, location_id) DO UPDATE
    SET quantity = inventory.stock_balances.quantity + EXCLUDED.quantity,
        last_movement_at = GREATEST(inventory.stock_balances.last_movement_at, EXCLUDED.last_movement_at),
        updated_at = now();
  END IF;

  RETURN NULL;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION inventory.apply_stock_movement_to_balance() FROM PUBLIC;

-- TRUNCATE skips row triggers, so a statement trigger clears the balances with
-- the ledger. The balances are then rebuilt only by new movements.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION inventory.clear_stock_balances_on_truncate()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, inventory
AS $$
BEGIN
  TRUNCATE inventory.stock_balances;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION inventory.clear_stock_balances_on_truncate() FROM PUBLIC;

-- Drift check. SECURITY INVOKER on purpose: row-level security then scopes both
-- sides to the caller's organization at runtime. A pair present on only one side
-- is always drift; otherwise the quantities (a missing side counts as 0) and the
-- last movement time must match.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION inventory.stock_balance_drift()
RETURNS TABLE (
  org_id uuid,
  item_id uuid,
  location_id uuid,
  ledger_quantity numeric,
  balance_quantity numeric
)
LANGUAGE sql
STABLE
SECURITY INVOKER
AS $$
  WITH ledger AS (
    SELECT m.org_id, m.item_id, m.location_id,
           SUM(m.quantity) AS quantity,
           MAX(m.created_at) AS last_movement_at
    FROM inventory.stock_movements m
    GROUP BY m.org_id, m.item_id, m.location_id
  )
  SELECT COALESCE(l.org_id, b.org_id),
         COALESCE(l.item_id, b.item_id),
         COALESCE(l.location_id, b.location_id),
         COALESCE(l.quantity, 0),
         COALESCE(b.quantity, 0)
  FROM ledger l
  FULL OUTER JOIN inventory.stock_balances b
    ON b.org_id = l.org_id AND b.item_id = l.item_id AND b.location_id = l.location_id
  WHERE l.org_id IS NULL
     OR b.org_id IS NULL
     OR COALESCE(l.quantity, 0) <> COALESCE(b.quantity, 0)
     OR l.last_movement_at IS DISTINCT FROM b.last_movement_at
$$;
-- +goose StatementEnd
COMMENT ON FUNCTION inventory.stock_balance_drift() IS 'Empty means every balance matches the ledger.';
GRANT EXECUTE ON FUNCTION inventory.stock_balance_drift() TO PUBLIC;

-- Backfill from the ledger. FORCE row-level security hides rows from the owner
-- when app.org_id is unset, and a migration does not set it. The owner therefore
-- drops FORCE on both tables for the backfill, and takes it back before the
-- migration commits. The same reasoning as 00044 applies. The trigger is
-- created after this insert, so the backfill is not applied twice.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_movements NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_balances NO FORCE ROW LEVEL SECURITY;

INSERT INTO inventory.stock_balances (org_id, item_id, location_id, quantity, last_movement_at)
SELECT org_id, item_id, location_id, SUM(quantity), MAX(created_at)
FROM inventory.stock_movements
GROUP BY org_id, item_id, location_id;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_movements FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE inventory.stock_balances FORCE ROW LEVEL SECURITY;

CREATE TRIGGER stock_movements_apply_balance
  AFTER INSERT OR UPDATE OR DELETE ON inventory.stock_movements
  FOR EACH ROW EXECUTE FUNCTION inventory.apply_stock_movement_to_balance();

CREATE TRIGGER stock_movements_clear_balances
  AFTER TRUNCATE ON inventory.stock_movements
  FOR EACH STATEMENT EXECUTE FUNCTION inventory.clear_stock_balances_on_truncate();

-- The runtime role reads the balances and never writes them. 00037's default
-- privileges give every new table in the schema DML rights, so the write rights
-- are revoked explicitly. The block is a no-op when the role does not exist, as
-- in 00037.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping stock balance grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT ON inventory.stock_balances TO %I', app_role);
  EXECUTE format('REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON inventory.stock_balances FROM %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Drops only what the Up section adds. The ledger rows are untouched.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP TRIGGER IF EXISTS stock_movements_clear_balances ON inventory.stock_movements;
DROP TRIGGER IF EXISTS stock_movements_apply_balance ON inventory.stock_movements;
-- squawk-ignore ban-drop-function -- rollback drops only functions added by this migration
DROP FUNCTION IF EXISTS inventory.stock_balance_drift();
-- squawk-ignore ban-drop-function -- rollback drops only functions added by this migration
DROP FUNCTION IF EXISTS inventory.clear_stock_balances_on_truncate();
-- squawk-ignore ban-drop-function -- rollback drops only functions added by this migration
DROP FUNCTION IF EXISTS inventory.apply_stock_movement_to_balance();
-- squawk-ignore ban-drop-table -- rollback drops only the balance table added by this migration
DROP TABLE IF EXISTS inventory.stock_balances;
