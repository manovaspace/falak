-- +goose Up
-- Tips payout from the tip box (manovaspace/falak#547, money design section 8 and owner
-- answer 27). A tip balance is derived, never stored: the tips of closed day closes
-- (sales.day_close_tips) minus the payouts recorded here. A payout is append-only.
--   * pool 'person': one person's own tips, paid in full (cash) or in part as food.
--   * pool 'shared': the site's shared tips, split at payout among the recipients.
-- A payout header carries the total and how it was split; each line is one recipient's
-- amount. The header key (org_id, idempotency_key) makes a retried request a no-op.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- new empty table created in transaction
CREATE TABLE IF NOT EXISTS sales.tip_payouts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  site_id uuid NOT NULL,
  pool text NOT NULL CHECK (pool IN ('shared', 'person')),
  person_party_id uuid,
  kind text NOT NULL CHECK (kind IN ('cash', 'food')),
  split_mode text NOT NULL CHECK (split_mode IN ('direct', 'equal', 'hours')),
  period text CHECK (period IS NULL OR period ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  total_minor bigint NOT NULL CHECK (total_minor > 0),
  idempotency_key text NOT NULL CHECK (char_length(idempotency_key) BETWEEN 1 AND 64),
  actor_subject text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT tip_payouts_person_pool_check CHECK ((pool = 'person') = (person_party_id IS NOT NULL)),
  CONSTRAINT tip_payouts_pool_split_check CHECK (
    (pool = 'person' AND split_mode = 'direct')
    OR (pool = 'shared' AND split_mode IN ('equal', 'hours'))
  ),
  CONSTRAINT tip_payouts_food_check CHECK (kind = 'cash' OR (pool = 'person' AND split_mode = 'direct')),
  CONSTRAINT tip_payouts_hours_period_check CHECK ((split_mode = 'hours') = (period IS NOT NULL)),
  CONSTRAINT tip_payouts_org_idempotency_key UNIQUE (org_id, idempotency_key),
  CONSTRAINT tip_payouts_org_id_id_key UNIQUE (org_id, id)
);

CREATE INDEX IF NOT EXISTS tip_payouts_org_site_idx
  ON sales.tip_payouts (org_id, site_id, created_at);

-- squawk-ignore prefer-robust-stmts -- new empty table created in transaction
CREATE TABLE IF NOT EXISTS sales.tip_payout_lines (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  payout_id uuid NOT NULL,
  recipient_party_id uuid NOT NULL,
  minutes bigint CHECK (minutes IS NULL OR minutes >= 0),
  amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
  position integer NOT NULL DEFAULT 0 CHECK (position >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT tip_payout_lines_unique UNIQUE (org_id, payout_id, recipient_party_id),
  CONSTRAINT tip_payout_lines_payout_fkey FOREIGN KEY (org_id, payout_id)
    REFERENCES sales.tip_payouts (org_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS tip_payout_lines_org_recipient_idx
  ON sales.tip_payout_lines (org_id, recipient_party_id);

-- Enable + force RLS and the tenant_isolation policy on both tables (as sales.day_close_tips).
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.tip_payouts ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.tip_payouts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.tip_payouts;
CREATE POLICY tenant_isolation ON sales.tip_payouts
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.tip_payout_lines ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE sales.tip_payout_lines FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sales.tip_payout_lines;
CREATE POLICY tenant_isolation ON sales.tip_payout_lines
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- Runtime role grants. Payouts are append-only: no UPDATE and no DELETE for the app role.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping tip payout grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT ON sales.tip_payouts TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT ON sales.tip_payout_lines TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON sales.tip_payout_lines FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON sales.tip_payouts FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON sales.tip_payout_lines;
DROP TABLE IF EXISTS sales.tip_payout_lines;
DROP POLICY IF EXISTS tenant_isolation ON sales.tip_payouts;
DROP TABLE IF EXISTS sales.tip_payouts;
