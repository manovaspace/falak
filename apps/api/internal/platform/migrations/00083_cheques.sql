-- +goose Up
-- Cheque register and append-only cheque events for issued and received payment
-- cheques (Money doc §18.1–18.4, §18.7; manovaspace/falak#602):
--   * Create expenses.cheques with Sayad validation, date checks, and org-scoped
--     unique index on non-null sayad_id.
--   * Create append-only expenses.cheque_events with trigger enforcement and
--     SELECT/INSERT-only runtime grants.
--   * Enforce forced tenant_isolation RLS on both tables.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on referenced tables briefly while creating
-- foreign keys as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties NO FORCE ROW LEVEL SECURITY;

CREATE TABLE IF NOT EXISTS expenses.cheques (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  direction text NOT NULL CHECK (direction IN ('issued', 'received')),
  purpose text NOT NULL DEFAULT 'payment' CHECK (purpose IN ('payment', 'guarantee')),
  sayad_id text CHECK (sayad_id IS NULL OR sayad_id ~ '^[0-9]{16}$'),
  serial text NOT NULL CHECK (char_length(btrim(serial)) BETWEEN 1 AND 64),
  bank_code text NOT NULL CHECK (char_length(btrim(bank_code)) BETWEEN 1 AND 32),
  branch text CHECK (branch IS NULL OR char_length(btrim(branch)) BETWEEN 1 AND 120),
  cheque_book_id uuid,
  money_account_id uuid,
  drawer_party_id uuid,
  payee_party_id uuid,
  amount_minor_units bigint NOT NULL CHECK (amount_minor_units > 0),
  currency text NOT NULL DEFAULT 'IRR' CHECK (currency ~ '^[A-Z]{3}$'),
  issue_date date NOT NULL,
  due_date date NOT NULL,
  sayad_registered_at timestamptz,
  sayad_confirmed_at timestamptz,
  status text NOT NULL CHECK (status IN (
    'drafted', 'registered', 'delivered',
    'received', 'confirmed', 'deposited',
    'cleared', 'bounced', 'transferred', 'cancelled', 'returned'
  )),
  status_at timestamptz NOT NULL,
  replaces_cheque_id uuid,
  note text CHECK (note IS NULL OR char_length(note) <= 2000),
  extras jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(extras) = 'object'),
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_by_subject varchar(128) NOT NULL CHECK (char_length(btrim(created_by_subject)) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT cheques_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT cheques_due_after_issue_check CHECK (due_date >= issue_date),
  CONSTRAINT cheques_direction_status_check CHECK (
    (direction = 'issued' AND status IN ('drafted', 'registered', 'delivered', 'cleared', 'bounced', 'cancelled', 'returned'))
    OR (direction = 'received' AND status IN ('received', 'confirmed', 'deposited', 'cleared', 'bounced', 'transferred', 'returned'))
  ),
  CONSTRAINT cheques_registered_sayad_check CHECK (status <> 'registered' OR sayad_id IS NOT NULL),
  CONSTRAINT cheques_sayad_registered_at_check CHECK (sayad_registered_at IS NULL OR sayad_id IS NOT NULL),
  CONSTRAINT cheques_org_money_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT cheques_org_drawer_party_fkey FOREIGN KEY (org_id, drawer_party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT cheques_org_payee_party_fkey FOREIGN KEY (org_id, payee_party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT cheques_org_replaces_fkey FOREIGN KEY (org_id, replaces_cheque_id)
    REFERENCES expenses.cheques (org_id, id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS expenses.cheque_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  seq bigint GENERATED ALWAYS AS IDENTITY,
  org_id uuid NOT NULL,
  cheque_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN (
    'created', 'register', 'deliver', 'confirm', 'deposit',
    'clear', 'bounce', 'transfer', 'cancel', 'return', 'reverse_bounce'
  )),
  occurred_at timestamptz NOT NULL,
  actor_subject varchar(128) NOT NULL CHECK (char_length(btrim(actor_subject)) BETWEEN 1 AND 128),
  from_status text,
  to_status text NOT NULL,
  party_id uuid,
  money_account_id uuid,
  amount_minor_units bigint CHECK (amount_minor_units IS NULL OR amount_minor_units > 0),
  note text CHECK (note IS NULL OR char_length(note) <= 2000),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT cheque_events_org_cheque_fkey FOREIGN KEY (org_id, cheque_id)
    REFERENCES expenses.cheques (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT cheque_events_org_party_fkey FOREIGN KEY (org_id, party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT cheque_events_org_money_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT
);

-- Restore FORCE ROW LEVEL SECURITY on touched existing tables immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS cheques_org_sayad_id_uq
  ON expenses.cheques (org_id, sayad_id)
  WHERE sayad_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheques_org_due_date_idx
  ON expenses.cheques (org_id, due_date ASC, id ASC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheques_org_direction_status_idx
  ON expenses.cheques (org_id, direction, status, due_date ASC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheques_org_money_account_idx
  ON expenses.cheques (org_id, money_account_id)
  WHERE money_account_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheque_events_org_cheque_idx
  ON expenses.cheque_events (org_id, cheque_id, occurred_at ASC, seq ASC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expenses.cheque_events_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'expenses.cheque_events is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS cheque_events_append_only ON expenses.cheque_events;
CREATE TRIGGER cheque_events_append_only
  BEFORE UPDATE OR DELETE ON expenses.cheque_events
  FOR EACH ROW EXECUTE FUNCTION expenses.cheque_events_append_only();

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.cheques;
CREATE POLICY tenant_isolation ON expenses.cheques
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.cheque_events;
CREATE POLICY tenant_isolation ON expenses.cheque_events
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping cheques grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.cheques TO %I', app_role);
  EXECUTE format('REVOKE ALL ON expenses.cheque_events FROM %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON expenses.cheque_events TO %I', app_role);
  EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA expenses TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_events NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.cheques) OR EXISTS (SELECT 1 FROM expenses.cheque_events) THEN
    RAISE EXCEPTION 'cannot roll back cheques: cheque rows exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON expenses.cheque_events FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON expenses.cheques FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS cheque_events_append_only ON expenses.cheque_events;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS expenses.cheque_events_append_only();

DROP POLICY IF EXISTS tenant_isolation ON expenses.cheque_events;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS expenses.cheque_events_org_cheque_idx;
-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS expenses.cheque_events;

DROP POLICY IF EXISTS tenant_isolation ON expenses.cheques;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.cheques_org_money_account_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.cheques_org_direction_status_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.cheques_org_due_date_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.cheques_org_sayad_id_uq;
-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS expenses.cheques;
