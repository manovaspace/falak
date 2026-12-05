-- +goose Up
-- Ledger journal (ADR-088, milestone #460 slice 2, manovaspace/falak#834): schema
-- ledger, journal entries and journal lines. One journal entry is the balanced
-- posting of one money record; its lines are written by the ledger store in the
-- same transaction as the record. The unique (org, source type, source id, source
-- version) key makes a second posting of the same record a no-op. A reversal is a
-- new entry that points at the original through reverses_entry_id; the original
-- is never edited. The balance of an entry is checked in Go (the pure posting
-- package), not in the database. RLS on both tables, as in the imports module.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS ledger;

CREATE TABLE IF NOT EXISTS ledger.journal_entries (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  source_type text NOT NULL CHECK (source_type ~ '^[a-z][a-z0-9_]{0,63}$'),
  source_id uuid NOT NULL,
  source_version integer NOT NULL CHECK (source_version >= 1),
  reverses_entry_id uuid,
  posted_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT journal_entries_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT journal_entries_source_key UNIQUE (org_id, source_type, source_id, source_version),
  CONSTRAINT journal_entries_reverses_not_self CHECK (reverses_entry_id IS NULL OR reverses_entry_id <> id),
  CONSTRAINT journal_entries_org_reverses_fkey FOREIGN KEY (org_id, reverses_entry_id)
    REFERENCES ledger.journal_entries (org_id, id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS ledger.journal_lines (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  entry_id uuid NOT NULL,
  line_no integer NOT NULL CHECK (line_no >= 1),
  account_code text NOT NULL CHECK (account_code ~ '^[0-9]{4}$'),
  side text NOT NULL CHECK (side IN ('debit', 'credit')),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  site_id uuid,
  party_id uuid,
  person_id uuid,
  money_account_id uuid,
  CONSTRAINT journal_lines_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT journal_lines_entry_line_key UNIQUE (org_id, entry_id, line_no),
  CONSTRAINT journal_lines_org_entry_fkey FOREIGN KEY (org_id, entry_id)
    REFERENCES ledger.journal_entries (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT journal_lines_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT journal_lines_org_party_fkey FOREIGN KEY (org_id, party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT journal_lines_org_person_fkey FOREIGN KEY (org_id, person_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT journal_lines_org_money_account_fkey FOREIGN KEY (org_id, money_account_id)
    REFERENCES expenses.accounts (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS journal_lines_org_account_idx
  ON ledger.journal_lines (org_id, account_code);

-- Row-level security: both tables are tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.journal_entries ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.journal_entries FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON ledger.journal_entries;
CREATE POLICY tenant_isolation ON ledger.journal_entries
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.journal_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE ledger.journal_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON ledger.journal_lines;
CREATE POLICY tenant_isolation ON ledger.journal_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants (the app role reads and writes both tables).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA ledger TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ledger.journal_entries TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ledger.journal_lines TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The guard reads cross-tenant rows as the owner with no app.org_id, so it lifts
-- FORCE row-level security on the tables it reads and restores it afterwards only
-- on the tables that had it before (same shape as 00099).
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'ledger.journal_entries'::regclass,
      'ledger.journal_lines'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM ledger.journal_lines) OR EXISTS (SELECT 1 FROM ledger.journal_entries) THEN
    RAISE EXCEPTION 'cannot roll back ledger journal: journal rows exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA ledger FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA ledger FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS ledger.journal_lines;
DROP TABLE IF EXISTS ledger.journal_entries;
-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS ledger;
