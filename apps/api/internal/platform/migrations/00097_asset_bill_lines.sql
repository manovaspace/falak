-- +goose Up
-- Draft assets from bill lines, repair and improvement links, and the disposal
-- proposal (manovaspace/falak#624, design 2026-11-27-assets-module.md sections 5,
-- 6 and 8, money model section 19). Every table is tenant-owned and forced under
-- RLS (app.org_id) and granted like 00089/00092. Cross-module references are plain
-- uuids: no foreign key crosses a module boundary.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Finance side: a bill line may register new assets, or name an existing asset
-- that it repairs (nature operating) or improves (nature assets). Both are set on
-- the line; the server derives register_as_asset from the category nature when the
-- request does not say.
ALTER TABLE expenses.expense_lines
  ADD COLUMN IF NOT EXISTS register_as_asset boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS asset_split text NOT NULL DEFAULT 'per_unit',
  ADD COLUMN IF NOT EXISTS asset_id uuid;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_lines DROP CONSTRAINT IF EXISTS expense_lines_asset_line_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small tenant table validated in transaction
ALTER TABLE expenses.expense_lines
  ADD CONSTRAINT expense_lines_asset_line_check CHECK (
    asset_split IN ('per_unit', 'group')
    AND NOT (register_as_asset AND asset_id IS NOT NULL)
  );

-- A disposal draft is created once per asset (the replay guard of the disposal
-- consumer). The source fields already exist on expenses.expenses (00065).
-- squawk-ignore require-concurrent-index-creation -- small tenant table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS expenses_asset_disposal_draft_key
  ON expenses.expenses (org_id, source_id)
  WHERE source_type = 'asset_disposal';

-- Assets side inbox for finance.asset_line.* events (ADR-082).
CREATE TABLE IF NOT EXISTS assets.processed_events (
  envelope_id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  subject text NOT NULL CHECK (char_length(subject) BETWEEN 1 AND 200),
  processed_at timestamptz NOT NULL DEFAULT now()
);

-- Void tombstones: one row per voided bill line, so a posted event that reaches
-- assets after the void creates nothing for it. Rows are never deleted.
CREATE TABLE IF NOT EXISTS assets.voided_bill_lines (
  org_id uuid NOT NULL,
  line_id uuid NOT NULL,
  expense_id uuid NOT NULL,
  voided_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (org_id, line_id)
);

-- Draft assets («دارایی ثبت‌نشده») created from a bill line. One row per unit for
-- a per-unit split, one row for a group. The id is a deterministic UUIDv5 of the
-- bill line and unit index, so a re-emitted event cannot create a second draft.
CREATE TABLE IF NOT EXISTS assets.asset_drafts (
  id uuid PRIMARY KEY,
  org_id uuid NOT NULL,
  source_expense_id uuid NOT NULL,
  source_line_id uuid NOT NULL,
  unit_index integer NOT NULL CHECK (unit_index >= 1),
  site_id uuid NOT NULL,
  description text NOT NULL CHECK (char_length(btrim(description)) BETWEEN 1 AND 200),
  quantity integer NOT NULL DEFAULT 1 CHECK (quantity >= 1),
  split text NOT NULL CHECK (split IN ('per_unit', 'group')),
  cost_minor_units bigint CHECK (cost_minor_units IS NULL OR cost_minor_units >= 0),
  currency_code text NOT NULL CHECK (char_length(btrim(currency_code)) BETWEEN 1 AND 16),
  acquired_on date NOT NULL,
  seller_party_id uuid,
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'completed', 'dismissed', 'unlinked')),
  asset_id uuid,
  completed_by varchar(128),
  decided_at timestamptz,
  version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT asset_drafts_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT asset_drafts_org_line_unit_key UNIQUE (org_id, source_line_id, unit_index),
  CONSTRAINT asset_drafts_org_site_fkey FOREIGN KEY (org_id, site_id)
    REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_drafts_org_seller_fkey FOREIGN KEY (org_id, seller_party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_drafts_org_asset_fkey FOREIGN KEY (org_id, asset_id)
    REFERENCES assets.assets (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT asset_drafts_completed_check CHECK ((status = 'completed') = (asset_id IS NOT NULL))
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS asset_drafts_org_site_status_idx
  ON assets.asset_drafts (org_id, site_id, status);

-- Links from an asset to finance lines: where it was bought (acquired_from), a
-- repair (repairs) or an improvement that adds to its cost (improves). The amount
-- is the line's share in minor units; the module never posts money, it only keeps
-- the reference and the amount. Voiding the bill sets unlinked_at.
CREATE TABLE IF NOT EXISTS assets.links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  relation text NOT NULL CHECK (relation IN ('acquired_from', 'repairs', 'improves')),
  remote_module text NOT NULL CHECK (remote_module IN ('finance')),
  remote_type text NOT NULL CHECK (remote_type IN ('expense_line')),
  remote_expense_id uuid NOT NULL,
  remote_line_id uuid NOT NULL,
  amount_minor_units bigint CHECK (amount_minor_units IS NULL OR amount_minor_units >= 0),
  currency_code text CHECK (currency_code IS NULL OR char_length(btrim(currency_code)) BETWEEN 1 AND 16),
  occurred_on date NOT NULL,
  party_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  unlinked_at timestamptz,
  unlinked_reason text CHECK (unlinked_reason IS NULL OR char_length(unlinked_reason) <= 200),
  CONSTRAINT links_org_id_id_key UNIQUE (org_id, id),
  CONSTRAINT links_org_asset_fkey FOREIGN KEY (org_id, asset_id)
    REFERENCES assets.assets (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT links_org_party_fkey FOREIGN KEY (org_id, party_id)
    REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
  CONSTRAINT links_unlinked_state_check CHECK ((unlinked_at IS NULL) = (unlinked_reason IS NULL))
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE UNIQUE INDEX IF NOT EXISTS links_active_key
  ON assets.links (org_id, relation, asset_id, remote_line_id)
  WHERE unlinked_at IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS links_org_line_idx
  ON assets.links (org_id, remote_expense_id, remote_line_id);

-- Deleted asset-sale drafts (manovaspace/falak#624). Deleting a disposal draft removes
-- its row, and with it the unique disposal key. The tombstone keeps a replayed
-- assets.asset.disposed for the same asset from creating the draft again.
CREATE TABLE IF NOT EXISTS expenses.asset_disposal_tombstones (
  org_id uuid NOT NULL,
  source_id uuid NOT NULL,
  deleted_at timestamptz NOT NULL DEFAULT now(),
  deleted_by varchar(128) NOT NULL,
  PRIMARY KEY (org_id, source_id)
);

-- Server-assigned asset codes (AST-0001). One counter per organization, advanced
-- in the completing transaction; the client never supplies the code of a draft.
CREATE TABLE IF NOT EXISTS assets.code_counters (
  org_id uuid PRIMARY KEY,
  next_value bigint NOT NULL DEFAULT 1 CHECK (next_value >= 1),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- The improvement total of an asset: the sum of its active improves links. The
-- cost is the acquisition cost plus this total, recomputed from the links so a
-- replay, a correction or a void never double counts.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.assets
  ADD COLUMN IF NOT EXISTS improvement_minor_units bigint NOT NULL DEFAULT 0;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- small table validated in transaction
ALTER TABLE assets.assets
  ADD CONSTRAINT assets_improvement_nonnegative CHECK (improvement_minor_units >= 0);

-- History kinds for bill-driven changes, and the columns that name their source.
-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced by wider check in same transaction
ALTER TABLE assets.asset_events DROP CONSTRAINT IF EXISTS asset_events_kind_check;
-- squawk-ignore constraint-missing-not-valid, prefer-robust-stmts -- history is appended, no rewrite of old rows
ALTER TABLE assets.asset_events
  ADD CONSTRAINT asset_events_kind_check CHECK (kind IN (
    'acquired', 'edited', 'moved', 'assigned', 'status_changed', 'disposed',
    'repaired', 'improved', 'serviced', 'unlinked', 'drafted', 'completed'
  ));
ALTER TABLE assets.asset_events
  ADD COLUMN IF NOT EXISTS amount_minor_units bigint CHECK (amount_minor_units IS NULL OR amount_minor_units >= 0),
  ADD COLUMN IF NOT EXISTS party_id uuid,
  ADD COLUMN IF NOT EXISTS source_module text CHECK (source_module IS NULL OR char_length(source_module) <= 64),
  ADD COLUMN IF NOT EXISTS source_type text CHECK (source_type IS NULL OR char_length(source_type) <= 64),
  ADD COLUMN IF NOT EXISTS source_id uuid;

-- Row-level security: every table is tenant-owned and forced.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.processed_events ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.processed_events FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.processed_events;
CREATE POLICY tenant_isolation ON assets.processed_events
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.voided_bill_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.voided_bill_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.voided_bill_lines;
CREATE POLICY tenant_isolation ON assets.voided_bill_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_drafts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.asset_drafts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.asset_drafts;
CREATE POLICY tenant_isolation ON assets.asset_drafts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.links ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.links FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.links;
CREATE POLICY tenant_isolation ON assets.links
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.asset_disposal_tombstones ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.asset_disposal_tombstones FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.asset_disposal_tombstones;
CREATE POLICY tenant_isolation ON expenses.asset_disposal_tombstones
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.code_counters ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE assets.code_counters FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assets.code_counters;
CREATE POLICY tenant_isolation ON assets.code_counters
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants, same shape as 00089. Links and drafts are read and written;
-- the processed and tombstone tables are insert-and-read only.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.asset_drafts TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.links TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON assets.code_counters TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON assets.processed_events TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON assets.voided_bill_lines TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON expenses.asset_disposal_tombstones TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Same guard shape as 00089: lift FORCE on the tables this migration reads as the
-- owner, refuse when bill-driven rows exist, then restore FORCE where it was set.
-- +goose StatementBegin
DO $$
DECLARE
  rel regclass;
  forced_tables regclass[] := ARRAY[]::regclass[];
  was_forced boolean;
BEGIN
  FOR rel IN
    SELECT unnest(ARRAY[
      'assets.assets'::regclass,
      'assets.asset_events'::regclass,
      'assets.asset_drafts'::regclass,
      'assets.links'::regclass,
      'expenses.expenses'::regclass,
      'expenses.expense_lines'::regclass
    ])
  LOOP
    SELECT relforcerowsecurity INTO was_forced FROM pg_class WHERE oid = rel;
    IF was_forced THEN
      forced_tables := forced_tables || rel;
      EXECUTE format('ALTER TABLE %s NO FORCE ROW LEVEL SECURITY', rel);
    END IF;
  END LOOP;

  IF EXISTS (SELECT 1 FROM assets.asset_drafts) OR EXISTS (SELECT 1 FROM assets.links) THEN
    RAISE EXCEPTION 'cannot roll back asset bill lines: asset drafts or links exist';
  END IF;
  IF EXISTS (SELECT 1 FROM assets.asset_events WHERE kind IN ('repaired', 'improved', 'serviced', 'unlinked', 'drafted', 'completed')) THEN
    RAISE EXCEPTION 'cannot roll back asset bill lines: asset events of the new kinds exist';
  END IF;
  IF EXISTS (SELECT 1 FROM assets.assets WHERE improvement_minor_units <> 0) THEN
    RAISE EXCEPTION 'cannot roll back asset bill lines: assets carry improvements';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.expense_lines WHERE register_as_asset OR asset_id IS NOT NULL) THEN
    RAISE EXCEPTION 'cannot roll back asset bill lines: bill lines reference assets';
  END IF;
  IF EXISTS (SELECT 1 FROM expenses.expenses WHERE source_type = 'asset_disposal') THEN
    RAISE EXCEPTION 'cannot roll back asset bill lines: asset disposal drafts exist';
  END IF;

  FOREACH rel IN ARRAY forced_tables LOOP
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', rel);
  END LOOP;
END
$$;
-- +goose StatementEnd

DROP TABLE IF EXISTS assets.code_counters;
DROP TABLE IF EXISTS assets.links;
DROP TABLE IF EXISTS assets.asset_drafts;
DROP TABLE IF EXISTS assets.voided_bill_lines;
DROP TABLE IF EXISTS assets.processed_events;
DROP TABLE IF EXISTS expenses.asset_disposal_tombstones;

ALTER TABLE assets.asset_events
  DROP COLUMN IF EXISTS source_id,
  DROP COLUMN IF EXISTS source_type,
  DROP COLUMN IF EXISTS source_module,
  DROP COLUMN IF EXISTS party_id,
  DROP COLUMN IF EXISTS amount_minor_units;
ALTER TABLE assets.asset_events DROP CONSTRAINT IF EXISTS asset_events_kind_check;
ALTER TABLE assets.asset_events ADD CONSTRAINT asset_events_kind_check CHECK (kind IN (
  'acquired', 'edited', 'moved', 'assigned', 'status_changed', 'disposed'
));

ALTER TABLE assets.assets DROP CONSTRAINT IF EXISTS assets_improvement_nonnegative;
ALTER TABLE assets.assets DROP COLUMN IF EXISTS improvement_minor_units;

DROP INDEX IF EXISTS expenses.expenses_asset_disposal_draft_key;
ALTER TABLE expenses.expense_lines DROP CONSTRAINT IF EXISTS expense_lines_asset_line_check;
ALTER TABLE expenses.expense_lines
  DROP COLUMN IF EXISTS asset_id,
  DROP COLUMN IF EXISTS asset_split,
  DROP COLUMN IF EXISTS register_as_asset;
