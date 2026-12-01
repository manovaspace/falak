-- +goose Up
-- Multi-file captioned attachments and no-receipt labelling (Money doc §0 #26,
-- §5, §26; ADR-083; manovaspace/falak#495):
--   * Create expenses.attachments with owner_type/owner_id (ready for cheques)
--     and entry_id cascading deletes from expenses.expenses drafts.
--   * Backfill existing single-file columns on expenses.expenses into
--     expenses.attachments and NULL out the legacy four columns.
--   * Enforce forced tenant_isolation RLS and grants matching 00065/00066.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS expenses.attachments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  owner_type text NOT NULL CHECK (owner_type IN ('entry')),
  owner_id uuid NOT NULL,
  entry_id uuid GENERATED ALWAYS AS (CASE WHEN owner_type = 'entry' THEN owner_id END) STORED,
  kind text NOT NULL DEFAULT 'receipt' CHECK (kind IN ('receipt', 'other')),
  caption varchar(500),
  object_key varchar(128) NOT NULL,
  original_filename varchar(255) NOT NULL,
  media_type varchar(100) NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes > 0),
  sha256 char(64) CHECK (sha256 IS NULL OR sha256 ~ '^[0-9a-f]{64}$'),
  position integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by_subject varchar(128) NOT NULL,
  removed_at timestamptz,
  removed_by_subject varchar(128),
  CONSTRAINT attachments_org_object_key_key UNIQUE (org_id, object_key),
  CONSTRAINT attachments_removed_fields_check CHECK ((removed_at IS NULL) = (removed_by_subject IS NULL)),
  CONSTRAINT attachments_org_entry_fkey FOREIGN KEY (org_id, entry_id)
    REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE
);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS attachments_org_owner_active_idx
  ON expenses.attachments (org_id, owner_type, owner_id)
  WHERE removed_at IS NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS attachments_org_entry_idx
  ON expenses.attachments (org_id, entry_id)
  WHERE entry_id IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS attachments_filename_trgm_idx
  ON expenses.attachments USING gin (search_norm(original_filename) gin_trgm_ops);

-- squawk-ignore require-concurrent-index-creation -- new empty table created in transaction
CREATE INDEX IF NOT EXISTS attachments_caption_trgm_idx
  ON expenses.attachments USING gin (search_norm(caption) gin_trgm_ops);

-- Lift FORCE ROW LEVEL SECURITY on expenses.expenses around cross-tenant
-- backfill and FK checks, then restore immediately below.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

INSERT INTO expenses.attachments (
  id, org_id, owner_type, owner_id,
  kind, caption, object_key, original_filename, media_type, size_bytes,
  sha256, position, created_at, created_by_subject
)
SELECT
  gen_random_uuid(),
  e.org_id,
  'entry',
  e.id,
  'receipt',
  NULL,
  e.object_key,
  e.original_filename,
  e.media_type,
  e.file_size,
  NULL,
  0,
  e.created_at,
  e.uploader_subject
FROM expenses.expenses e
WHERE e.object_key IS NOT NULL
ON CONFLICT (org_id, object_key) DO NOTHING;

UPDATE expenses.expenses
SET original_filename = NULL,
    media_type = NULL,
    file_size = NULL,
    object_key = NULL
WHERE object_key IS NOT NULL;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

COMMENT ON COLUMN expenses.expenses.original_filename IS 'moved to expenses.attachments in 00067; dropped with alias cleanup';
COMMENT ON COLUMN expenses.expenses.media_type IS 'moved to expenses.attachments in 00067; dropped with alias cleanup';
COMMENT ON COLUMN expenses.expenses.file_size IS 'moved to expenses.attachments in 00067; dropped with alias cleanup';
COMMENT ON COLUMN expenses.expenses.object_key IS 'moved to expenses.attachments in 00067; dropped with alias cleanup';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON expenses.attachments;
CREATE POLICY tenant_isolation ON expenses.attachments
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping attachments grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.attachments TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.attachments NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses NO FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM expenses.attachments
    GROUP BY org_id, owner_type, owner_id
    HAVING COUNT(*) > 1
  ) OR EXISTS (
    SELECT 1
    FROM expenses.attachments
    WHERE owner_type <> 'entry'
       OR caption IS NOT NULL
       OR sha256 IS NOT NULL
       OR kind <> 'receipt'
       OR removed_at IS NOT NULL
  ) THEN
    RAISE EXCEPTION 'cannot roll back attachments: attachments changed since migration';
  END IF;
END
$$;
-- +goose StatementEnd

UPDATE expenses.expenses e
SET original_filename = a.original_filename,
    media_type = a.media_type,
    file_size = a.size_bytes,
    object_key = a.object_key
FROM expenses.attachments a
WHERE a.org_id = e.org_id
  AND a.owner_type = 'entry'
  AND a.owner_id = e.id;

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.expenses FORCE ROW LEVEL SECURITY;

COMMENT ON COLUMN expenses.expenses.original_filename IS NULL;
COMMENT ON COLUMN expenses.expenses.media_type IS NULL;
COMMENT ON COLUMN expenses.expenses.file_size IS NULL;
COMMENT ON COLUMN expenses.expenses.object_key IS NULL;

DROP POLICY IF EXISTS tenant_isolation ON expenses.attachments;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.attachments_caption_trgm_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.attachments_filename_trgm_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.attachments_org_entry_idx;
-- squawk-ignore require-concurrent-index-deletion -- rollback drops indexes owned by table dropped below
DROP INDEX IF EXISTS expenses.attachments_org_owner_active_idx;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS expenses.attachments;
