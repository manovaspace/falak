-- +goose Up
-- Evolve expenses.accounts into typed money accounts (Money doc §7, §8, §26;
-- ADR-079, ADR-083, manovaspace/falak#492):
--   * Add kind, label, notes, site_id, holder_party_id, currency, bank_code,
--     account_number, iban, card_number, is_tip_box, last_reconciled_at, and
--     last_reconciled_diff_minor.
--   * Preserve existing accounts as kind='bank_card' linked to the holder
--     parties created by 00063_parties.sql without creating duplicate parties.
--   * Enforce kind/site/holder/tip-box invariants with CHECK constraints and
--     one active tip box per site.
--   * Widen expenses.expense_audit for before/after money account audit rows.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Relax NOT NULL on holder_name and bank_name so non-bank/non-holder money
-- accounts (cash_box, pos_terminal, marketplace) do not require them.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts
  ALTER COLUMN holder_name DROP NOT NULL,
  ALTER COLUMN bank_name DROP NOT NULL;

-- Drop old inline NOT-NULL-assuming CHECK constraints on holder_name/bank_name
-- and re-add nullable-safe versions below.
-- +goose StatementBegin
DO $$
DECLARE
  con record;
BEGIN
  FOR con IN
    SELECT c.conname
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = 'expenses'
      AND t.relname = 'accounts'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ~ 'holder_name|bank_name'
  LOOP
    EXECUTE format('ALTER TABLE expenses.accounts DROP CONSTRAINT IF EXISTS %I', con.conname);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore adding-not-nullable-field -- constant defaults on small reference table
ALTER TABLE expenses.accounts
  ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'bank_card',
  ADD COLUMN IF NOT EXISTS label text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS notes text,
  ADD COLUMN IF NOT EXISTS site_id uuid,
  ADD COLUMN IF NOT EXISTS holder_party_id uuid,
  ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'IRR',
  ADD COLUMN IF NOT EXISTS bank_code text,
  ADD COLUMN IF NOT EXISTS account_number text,
  ADD COLUMN IF NOT EXISTS iban text,
  ADD COLUMN IF NOT EXISTS card_number text,
  ADD COLUMN IF NOT EXISTS is_tip_box boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS last_reconciled_at timestamptz,
  ADD COLUMN IF NOT EXISTS last_reconciled_diff_minor bigint;

-- Lift FORCE ROW LEVEL SECURITY temporarily for cross-tenant backfill and
-- foreign-key validation as table owner, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites NO FORCE ROW LEVEL SECURITY;

UPDATE expenses.accounts a
SET
  kind = 'bank_card',
  currency = 'IRR',
  is_tip_box = FALSE,
  label = CASE
    WHEN btrim(a.label) = '' AND a.holder_name IS NOT NULL AND a.bank_name IS NOT NULL
      THEN left(btrim(a.holder_name) || ' — ' || btrim(a.bank_name), 200)
    ELSE a.label
  END,
  card_number = COALESCE(
    a.card_number,
    CASE
      WHEN a.account_ref IS NOT NULL AND char_length(btrim(a.account_ref)) BETWEEN 1 AND 32
        THEN btrim(a.account_ref)
      ELSE NULL
    END
  ),
  holder_party_id = COALESCE(a.holder_party_id, (
    SELECT p.id
    FROM parties.parties p
    WHERE p.org_id = a.org_id
      AND a.holder_name IS NOT NULL
      AND btrim(p.display_name) = btrim(a.holder_name)
    ORDER BY p.created_at, p.id
    LIMIT 1
  ))
WHERE a.holder_party_id IS NULL OR btrim(a.label) = '';

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.accounts
  ADD CONSTRAINT accounts_holder_name_check
    CHECK (holder_name IS NULL OR char_length(btrim(holder_name)) BETWEEN 1 AND 120) NOT VALID,
  ADD CONSTRAINT accounts_bank_name_check
    CHECK (bank_name IS NULL OR char_length(btrim(bank_name)) BETWEEN 1 AND 80) NOT VALID,
  ADD CONSTRAINT accounts_kind_check
    CHECK (kind IN ('cash_box', 'petty_cash', 'bank_account', 'bank_card', 'pos_terminal', 'marketplace', 'personal')) NOT VALID,
  ADD CONSTRAINT accounts_currency_check
    CHECK (currency ~ '^[A-Z]{3}$') NOT VALID,
  ADD CONSTRAINT accounts_tip_box_kind_check
    CHECK (NOT is_tip_box OR kind = 'cash_box') NOT VALID,
  ADD CONSTRAINT accounts_site_required_kinds_check
    CHECK ((kind NOT IN ('cash_box', 'pos_terminal') AND NOT is_tip_box) OR site_id IS NOT NULL) NOT VALID,
  ADD CONSTRAINT accounts_holder_party_required_kinds_check
    CHECK (kind NOT IN ('petty_cash', 'personal') OR holder_party_id IS NOT NULL) NOT VALID,
  ADD CONSTRAINT accounts_label_check
    CHECK (char_length(btrim(label)) BETWEEN 1 AND 200 OR (holder_name IS NOT NULL AND bank_name IS NOT NULL)) NOT VALID,
  ADD CONSTRAINT accounts_notes_check
    CHECK (notes IS NULL OR char_length(notes) <= 1000) NOT VALID,
  ADD CONSTRAINT accounts_bank_code_check
    CHECK (bank_code IS NULL OR char_length(btrim(bank_code)) BETWEEN 1 AND 32) NOT VALID,
  ADD CONSTRAINT accounts_account_number_check
    CHECK (account_number IS NULL OR char_length(btrim(account_number)) BETWEEN 1 AND 64) NOT VALID,
  ADD CONSTRAINT accounts_iban_check
    CHECK (iban IS NULL OR char_length(btrim(iban)) BETWEEN 1 AND 64) NOT VALID,
  ADD CONSTRAINT accounts_card_number_check
    CHECK (card_number IS NULL OR char_length(btrim(card_number)) BETWEEN 1 AND 32) NOT VALID,
  ADD CONSTRAINT accounts_reconciled_pair_check
    CHECK (last_reconciled_diff_minor IS NULL OR last_reconciled_at IS NOT NULL) NOT VALID,
  ADD CONSTRAINT accounts_org_site_fkey
    FOREIGN KEY (org_id, site_id) REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT NOT VALID,
  ADD CONSTRAINT accounts_org_holder_party_fkey
    FOREIGN KEY (org_id, holder_party_id) REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_holder_name_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_bank_name_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_kind_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_currency_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_tip_box_kind_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_site_required_kinds_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_holder_party_required_kinds_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_label_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_notes_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_bank_code_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_account_number_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_iban_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_card_number_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_reconciled_pair_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_org_site_fkey;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_org_holder_party_fkey;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE structure.sites FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-creation -- small tenant reference table updated in transaction
CREATE INDEX IF NOT EXISTS accounts_org_site_idx
  ON expenses.accounts (org_id, site_id)
  WHERE site_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- small tenant reference table updated in transaction
CREATE INDEX IF NOT EXISTS accounts_org_holder_party_idx
  ON expenses.accounts (org_id, holder_party_id)
  WHERE holder_party_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- small tenant reference table updated in transaction
CREATE INDEX IF NOT EXISTS accounts_org_kind_idx
  ON expenses.accounts (org_id, kind, is_active);

-- One active tip box («صندوق انعام») per site; other cash_box rows are unaffected.
-- squawk-ignore require-concurrent-index-creation -- small tenant reference table updated in transaction
CREATE UNIQUE INDEX IF NOT EXISTS accounts_org_site_tip_box_uq
  ON expenses.accounts (org_id, site_id)
  WHERE is_tip_box = TRUE AND is_active = TRUE;

-- Widen expenses.expense_audit for before/after money account audit entries.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit NO FORCE ROW LEVEL SECURITY;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- replaced in same transaction
ALTER TABLE expenses.expense_audit
  DROP CONSTRAINT IF EXISTS expense_audit_action_check,
  DROP CONSTRAINT IF EXISTS expense_audit_target_type_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below in this transaction
ALTER TABLE expenses.expense_audit
  ADD CONSTRAINT expense_audit_action_check
    CHECK (action IN ('draft.deleted', 'category.created', 'category.updated', 'account.created', 'account.updated')) NOT VALID,
  ADD CONSTRAINT expense_audit_target_type_check
    CHECK (target_type IN ('expense_draft', 'expense_category', 'money_account')) NOT VALID;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_action_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_target_type_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM expenses.expense_audit WHERE target_type = 'money_account' OR action IN ('account.created', 'account.updated')) THEN
    RAISE EXCEPTION 'cannot roll back money accounts: money account audit rows exist';
  END IF;
  IF EXISTS (
    SELECT 1
    FROM expenses.accounts
    WHERE kind NOT IN ('bank_card', 'bank_account')
       OR holder_name IS NULL
       OR bank_name IS NULL
  ) THEN
    RAISE EXCEPTION 'cannot roll back money accounts: non-bank accounts exist';
  END IF;
END
$$;
-- +goose StatementEnd

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback restores 00062 audit constraints
ALTER TABLE expenses.expense_audit
  DROP CONSTRAINT IF EXISTS expense_audit_target_type_check,
  DROP CONSTRAINT IF EXISTS expense_audit_action_check;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.expense_audit
  ADD CONSTRAINT expense_audit_action_check CHECK (action IN ('draft.deleted', 'category.created', 'category.updated')) NOT VALID,
  ADD CONSTRAINT expense_audit_target_type_check CHECK (target_type IN ('expense_draft', 'expense_category')) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_action_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit VALIDATE CONSTRAINT expense_audit_target_type_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expense_audit FORCE ROW LEVEL SECURITY;

-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.accounts_org_site_tip_box_uq;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.accounts_org_kind_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.accounts_org_holder_party_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback removes index added above
DROP INDEX IF EXISTS expenses.accounts_org_site_idx;

-- squawk-ignore ban-drop-constraint, prefer-robust-stmts -- rollback drops constraints added above
ALTER TABLE expenses.accounts
  DROP CONSTRAINT IF EXISTS accounts_org_holder_party_fkey,
  DROP CONSTRAINT IF EXISTS accounts_org_site_fkey,
  DROP CONSTRAINT IF EXISTS accounts_reconciled_pair_check,
  DROP CONSTRAINT IF EXISTS accounts_card_number_check,
  DROP CONSTRAINT IF EXISTS accounts_iban_check,
  DROP CONSTRAINT IF EXISTS accounts_account_number_check,
  DROP CONSTRAINT IF EXISTS accounts_bank_code_check,
  DROP CONSTRAINT IF EXISTS accounts_notes_check,
  DROP CONSTRAINT IF EXISTS accounts_label_check,
  DROP CONSTRAINT IF EXISTS accounts_holder_party_required_kinds_check,
  DROP CONSTRAINT IF EXISTS accounts_site_required_kinds_check,
  DROP CONSTRAINT IF EXISTS accounts_tip_box_kind_check,
  DROP CONSTRAINT IF EXISTS accounts_currency_check,
  DROP CONSTRAINT IF EXISTS accounts_kind_check,
  DROP CONSTRAINT IF EXISTS accounts_bank_name_check,
  DROP CONSTRAINT IF EXISTS accounts_holder_name_check;

-- squawk-ignore ban-drop-column, prefer-robust-stmts -- rollback removes columns added above
ALTER TABLE expenses.accounts
  DROP COLUMN IF EXISTS last_reconciled_diff_minor,
  DROP COLUMN IF EXISTS last_reconciled_at,
  DROP COLUMN IF EXISTS is_tip_box,
  DROP COLUMN IF EXISTS card_number,
  DROP COLUMN IF EXISTS iban,
  DROP COLUMN IF EXISTS account_number,
  DROP COLUMN IF EXISTS bank_code,
  DROP COLUMN IF EXISTS currency,
  DROP COLUMN IF EXISTS holder_party_id,
  DROP COLUMN IF EXISTS site_id,
  DROP COLUMN IF EXISTS notes,
  DROP COLUMN IF EXISTS label,
  DROP COLUMN IF EXISTS kind;

-- squawk-ignore prefer-robust-stmts -- rollback restores 00043/00051 non-null constraints
ALTER TABLE expenses.accounts
  ALTER COLUMN holder_name SET NOT NULL,
  ALTER COLUMN bank_name SET NOT NULL;

-- squawk-ignore prefer-robust-stmts -- validated immediately below
ALTER TABLE expenses.accounts
  ADD CONSTRAINT accounts_holder_name_check CHECK (char_length(btrim(holder_name)) BETWEEN 1 AND 120) NOT VALID,
  ADD CONSTRAINT accounts_bank_name_check CHECK (char_length(btrim(bank_name)) BETWEEN 1 AND 80) NOT VALID;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_holder_name_check;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts VALIDATE CONSTRAINT accounts_bank_name_check;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;
