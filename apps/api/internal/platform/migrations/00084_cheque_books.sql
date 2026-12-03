-- +goose Up
-- Cheque books and book-issued drafted leaves (Money doc §18.2, §18.4, §18.7;
-- manovaspace/falak#603):
--   * Create expenses.cheque_books with active/finished/cancelled status and
--     forced tenant_isolation RLS.
--   * Link expenses.cheques.cheque_book_id to expenses.cheque_books and allow
--     zero initial amount_minor_units on drafted/registered/cancelled book leaves
--     until payment linkage (slice 3).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on touched tables briefly while adding
-- foreign keys and constraints as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;

CREATE TABLE IF NOT EXISTS expenses.cheque_books (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  money_account_id uuid NOT NULL,
  bank_code text NOT NULL CHECK (char_length(btrim(bank_code)) BETWEEN 1 AND 32),
  series text NOT NULL CHECK (char_length(btrim(series)) BETWEEN 1 AND 64),
  first_serial bigint NOT NULL CHECK (first_serial >= 1),
  leaf_count integer NOT NULL CHECK (leaf_count BETWEEN 1 AND 1000),
  received_on date NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'finished', 'cancelled')),
  status_at timestamptz NOT NULL DEFAULT now(),
  note text CHECK (note IS NULL OR char_length(note) <= 2000),
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_by_subject varchar(128) NOT NULL CHECK (char_length(btrim(created_by_subject)) BETWEEN 1 AND 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT cheque_books_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT cheque_books_org_money_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheque_books_org_account_idx
  ON expenses.cheque_books (org_id, money_account_id, received_on DESC, created_at DESC, id DESC);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS cheque_books_org_bank_series_idx
  ON expenses.cheque_books (org_id, lower(btrim(bank_code)), lower(btrim(series)), first_serial);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques
  DROP CONSTRAINT IF EXISTS cheques_amount_minor_units_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_amount_minor_units_check
    CHECK (
      (cheque_book_id IS NOT NULL AND status IN ('drafted', 'registered', 'cancelled') AND amount_minor_units >= 0)
      OR amount_minor_units > 0
    ) NOT VALID,
  ADD CONSTRAINT cheques_org_cheque_book_fkey
    FOREIGN KEY (org_id, cheque_book_id) REFERENCES expenses.cheque_books (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_amount_minor_units_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_org_cheque_book_fkey;

-- squawk-ignore require-concurrent-index-creation -- goose wraps this migration in a transaction
CREATE INDEX IF NOT EXISTS cheques_org_cheque_book_idx
  ON expenses.cheques (org_id, cheque_book_id)
  WHERE cheque_book_id IS NOT NULL;

-- Restore FORCE ROW LEVEL SECURITY on touched existing tables immediately.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_books ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_books FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.cheque_books;
CREATE POLICY tenant_isolation ON expenses.cheque_books
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping cheque_books grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.cheque_books TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheque_books NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.cheque_books)
    OR EXISTS (SELECT 1 FROM expenses.cheques WHERE cheque_book_id IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back cheque_books: cheque book rows exist';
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
    EXECUTE format('REVOKE ALL ON expenses.cheque_books FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore require-concurrent-index-deletion -- goose wraps this migration in a transaction
DROP INDEX IF EXISTS expenses.cheques_org_cheque_book_idx;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques
  DROP CONSTRAINT IF EXISTS cheques_org_cheque_book_fkey,
  DROP CONSTRAINT IF EXISTS cheques_amount_minor_units_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.cheques
  ADD CONSTRAINT cheques_amount_minor_units_check CHECK (amount_minor_units > 0) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques VALIDATE CONSTRAINT cheques_amount_minor_units_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.cheques FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_isolation ON expenses.cheque_books;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS expenses.cheque_books_org_bank_series_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops index owned by table dropped below
DROP INDEX IF EXISTS expenses.cheque_books_org_account_idx;
-- squawk-ignore ban-drop-table -- rollback drops only table added by this migration
DROP TABLE IF EXISTS expenses.cheque_books;
