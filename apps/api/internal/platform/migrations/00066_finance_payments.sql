-- +goose Up
-- Multi-bill payments and counterparty allocations (Money doc §6, §17.1, §26;
-- ADR-079, ADR-083, manovaspace/falak#494):
--   * Add composite unique key (org_id, id) on parties.party_payment_details.
--   * Create expenses.payments (append-only + void-once) and
--     expenses.payment_allocations (strictly append-only: no UPDATE, no DELETE).
--   * Backfill expenses.expense_payments into expenses.payments (preserving IDs)
--     plus one full-amount allocation each, keeping expense_payments frozen.
--   * Enforce forced tenant_isolation RLS and grants matching 00065.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- 1. Ensure parties.party_payment_details has a composite (org_id, id) unique
--    key so expenses.payments can reference it cleanly within an org.
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'parties' AND t.relname = 'party_payment_details' AND c.conname = 'party_payment_details_org_id_id_key'
  ) THEN
    ALTER TABLE parties.party_payment_details ADD CONSTRAINT party_payment_details_org_id_id_key UNIQUE (org_id, id);
  END IF;
END
$$;
-- +goose StatementEnd

-- 2. Create expenses.payments and expenses.payment_allocations.
CREATE TABLE IF NOT EXISTS expenses.payments (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  direction text NOT NULL CHECK (direction IN ('in', 'out')),
  money_account_id uuid,
  entered_amount numeric(24,8) NOT NULL CHECK (entered_amount > 0),
  amount_minor_units numeric(30,0) NOT NULL CHECK (amount_minor_units > 0),
  paid_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL DEFAULT now(),
  method varchar(32) NOT NULL CHECK (method IN (
    'cash', 'card_on_pos', 'card_to_card', 'bank_transfer',
    'cheque', 'online_gateway', 'marketplace', 'wallet', 'other'
  )),
  counterparty_party_id uuid,
  payment_detail_id uuid,
  site_id uuid,
  reference varchar(120),
  note text,
  recorded_by_subject varchar(128) NOT NULL,
  idempotency_key varchar(64),
  request_hash text,
  voided_at timestamptz,
  voided_by_subject varchar(128),
  void_reason varchar(200),
  CONSTRAINT payments_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT payments_org_idempotency_key_key UNIQUE (org_id, idempotency_key),
  CONSTRAINT payments_toman_rial_check CHECK (amount_minor_units = entered_amount * 10),
  CONSTRAINT payments_payment_detail_requires_counterparty_check CHECK (
    payment_detail_id IS NULL OR counterparty_party_id IS NOT NULL
  ),
  CONSTRAINT payments_void_fields_check CHECK (
    (voided_at IS NULL) = (voided_by_subject IS NULL)
    AND (voided_at IS NULL) = (void_reason IS NULL)
    AND (voided_at IS NULL OR char_length(btrim(void_reason)) >= 3)
  ),
  CONSTRAINT payments_org_money_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payments_org_counterparty_party_fkey FOREIGN KEY (org_id, counterparty_party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payments_org_payment_detail_fkey FOREIGN KEY (org_id, payment_detail_id)
    REFERENCES parties.party_payment_details (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payments_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS expenses.payment_allocations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  entry_id uuid NOT NULL,
  amount_minor_units numeric(30,0) NOT NULL CHECK (amount_minor_units > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  recorded_by_subject varchar(128) NOT NULL,
  CONSTRAINT payment_allocations_payment_entry_uq UNIQUE (payment_id, entry_id),
  CONSTRAINT payment_allocations_org_payment_fkey FOREIGN KEY (org_id, payment_id)
    REFERENCES expenses.payments (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT payment_allocations_org_entry_fkey FOREIGN KEY (org_id, entry_id)
    REFERENCES expenses.expenses (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payments_org_counterparty_idx
  ON expenses.payments (org_id, counterparty_party_id, paid_at DESC, id DESC)
  WHERE counterparty_party_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payments_org_account_idx
  ON expenses.payments (org_id, money_account_id, paid_at DESC, id DESC)
  WHERE money_account_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payments_org_paid_at_idx
  ON expenses.payments (org_id, paid_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payments_org_site_idx
  ON expenses.payments (org_id, site_id)
  WHERE site_id IS NOT NULL;
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payments_org_active_account_idx
  ON expenses.payments (org_id, money_account_id)
  WHERE voided_at IS NULL AND money_account_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payment_allocations_org_entry_idx
  ON expenses.payment_allocations (org_id, entry_id);
-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS payment_allocations_org_payment_idx
  ON expenses.payment_allocations (org_id, payment_id);

-- 3. Append-only triggers.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.payments_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'payments is append-only: payment % cannot be deleted', OLD.id;
  END IF;
  IF OLD.voided_at IS NOT NULL THEN
    RAISE EXCEPTION 'payments is append-only: voided payment % cannot be changed', OLD.id;
  END IF;
  IF NEW.voided_at IS NULL THEN
    RAISE EXCEPTION 'payments is append-only: payment % may only be updated to void it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.direction IS DISTINCT FROM OLD.direction
    OR NEW.money_account_id IS DISTINCT FROM OLD.money_account_id
    OR NEW.entered_amount IS DISTINCT FROM OLD.entered_amount
    OR NEW.amount_minor_units IS DISTINCT FROM OLD.amount_minor_units
    OR NEW.paid_at IS DISTINCT FROM OLD.paid_at
    OR NEW.recorded_at IS DISTINCT FROM OLD.recorded_at
    OR NEW.method IS DISTINCT FROM OLD.method
    OR NEW.counterparty_party_id IS DISTINCT FROM OLD.counterparty_party_id
    OR NEW.payment_detail_id IS DISTINCT FROM OLD.payment_detail_id
    OR NEW.site_id IS DISTINCT FROM OLD.site_id
    OR NEW.reference IS DISTINCT FROM OLD.reference
    OR NEW.note IS DISTINCT FROM OLD.note
    OR NEW.recorded_by_subject IS DISTINCT FROM OLD.recorded_by_subject
    OR NEW.idempotency_key IS DISTINCT FROM OLD.idempotency_key
    OR NEW.request_hash IS DISTINCT FROM OLD.request_hash
  THEN
    RAISE EXCEPTION 'payments is append-only: recorded fields of payment % cannot change', OLD.id;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payments_append_only ON expenses.payments;
CREATE TRIGGER payments_append_only
  BEFORE UPDATE OR DELETE ON expenses.payments
  FOR EACH ROW EXECUTE FUNCTION expenses.payments_append_only();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.payment_allocations_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'payment_allocations is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS payment_allocations_append_only ON expenses.payment_allocations;
CREATE TRIGGER payment_allocations_append_only
  BEFORE UPDATE OR DELETE ON expenses.payment_allocations
  FOR EACH ROW EXECUTE FUNCTION expenses.payment_allocations_append_only();

-- 4. Lift FORCE ROW LEVEL SECURITY around cross-tenant backfill (and FK checks)
--    as table owner, then restore immediately below before enabling RLS on the
--    new tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_payment_details NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;

INSERT INTO expenses.payments (
  id, org_id, direction, money_account_id, entered_amount, amount_minor_units,
  paid_at, recorded_at, method, counterparty_party_id, payment_detail_id, site_id,
  reference, note, recorded_by_subject, idempotency_key, request_hash,
  voided_at, voided_by_subject, void_reason
)
SELECT
  ep.id,
  ep.org_id,
  'out',
  e.account_id,
  ep.entered_amount,
  ep.amount_minor_units,
  ep.paid_at,
  ep.recorded_at,
  CASE ep.method
    WHEN 'cash' THEN 'cash'
    WHEN 'card' THEN 'card_to_card'
    WHEN 'transfer' THEN 'bank_transfer'
    WHEN 'cheque' THEN 'cheque'
    ELSE 'other'
  END,
  e.counterparty_party_id,
  NULL,
  ep.site_id,
  ep.reference,
  ep.note,
  ep.recorded_by_subject,
  ep.idempotency_key,
  ep.request_hash,
  ep.voided_at,
  ep.voided_by_subject,
  ep.void_reason
FROM expenses.expense_payments ep
JOIN expenses.expenses e ON e.org_id = ep.org_id AND e.id = ep.expense_id
ON CONFLICT (id) DO NOTHING;

INSERT INTO expenses.payment_allocations (
  id, org_id, payment_id, entry_id, amount_minor_units, created_at, recorded_by_subject
)
SELECT
  gen_random_uuid(),
  ep.org_id,
  ep.id,
  ep.expense_id,
  ep.amount_minor_units,
  ep.recorded_at,
  ep.recorded_by_subject
FROM expenses.expense_payments ep
ON CONFLICT (payment_id, entry_id) DO NOTHING;

-- Restore FORCE ROW LEVEL SECURITY on all touched existing tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_payment_details FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments FORCE ROW LEVEL SECURITY;

-- Freeze expenses.expense_payments until legacy alias cleanup.
COMMENT ON TABLE expenses.expense_payments IS
  'Frozen since migration 00066; replaced by expenses.payments and expenses.payment_allocations. Dropped later with alias cleanup.';

-- 5. Enable and force RLS and grant runtime privileges matching 00065.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.payments;
CREATE POLICY tenant_isolation ON expenses.payments
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payment_allocations ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payment_allocations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.payment_allocations;
CREATE POLICY tenant_isolation ON expenses.payment_allocations
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping payments grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.payments TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.payment_allocations TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payment_allocations NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.payments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM expenses.payments p
    WHERE NOT EXISTS (
      SELECT 1
      FROM expenses.expense_payments ep
      WHERE ep.org_id = p.org_id AND ep.id = p.id
    )
    OR EXISTS (
      SELECT 1
      FROM expenses.expense_payments ep
      WHERE ep.org_id = p.org_id AND ep.id = p.id
        AND (
          p.voided_at IS DISTINCT FROM ep.voided_at
          OR p.voided_by_subject IS DISTINCT FROM ep.voided_by_subject
          OR p.void_reason IS DISTINCT FROM ep.void_reason
        )
    )
  ) THEN
    RAISE EXCEPTION 'cannot roll back payments: payments changed since migration';
  END IF;
  IF EXISTS (
    SELECT 1
    FROM expenses.payment_allocations pa
    WHERE NOT EXISTS (
      SELECT 1
      FROM expenses.expense_payments ep
      WHERE ep.org_id = pa.org_id
        AND ep.id = pa.payment_id
        AND ep.expense_id = pa.entry_id
        AND ep.amount_minor_units = pa.amount_minor_units
    )
  ) THEN
    RAISE EXCEPTION 'cannot roll back payments: payments changed since migration';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_payments FORCE ROW LEVEL SECURITY;

COMMENT ON TABLE expenses.expense_payments IS NULL;

DROP POLICY IF EXISTS tenant_isolation ON expenses.payment_allocations;
DROP TRIGGER IF EXISTS payment_allocations_append_only ON expenses.payment_allocations;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS expenses.payment_allocations_append_only();
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.payment_allocations;

DROP POLICY IF EXISTS tenant_isolation ON expenses.payments;
DROP TRIGGER IF EXISTS payments_append_only ON expenses.payments;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS expenses.payments_append_only();
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.payments;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback removes unique key added above
ALTER TABLE parties.party_payment_details
  DROP CONSTRAINT IF EXISTS party_payment_details_org_id_id_key;
