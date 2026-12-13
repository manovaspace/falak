-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '60s';
ALTER TABLE expenses.expenses
 ADD COLUMN wizard_state jsonb,
 ADD COLUMN draft_revision bigint NOT NULL DEFAULT 0,
 ADD COLUMN wizard_creation_hash text,
 ADD COLUMN wizard_discarded_at timestamptz;

CREATE TABLE expenses.wizard_operations (
 org_id uuid NOT NULL,
 draft_id uuid NOT NULL,
 operation_id uuid NOT NULL,
 actor text NOT NULL,
 request_hash text NOT NULL,
 result_revision bigint NOT NULL,
 operation_kind text NOT NULL,
 PRIMARY KEY (org_id, draft_id, operation_id),
 FOREIGN KEY (org_id, draft_id) REFERENCES expenses.expenses(org_id,id) ON DELETE CASCADE
);
ALTER TABLE expenses.wizard_operations ENABLE ROW LEVEL SECURITY;
ALTER TABLE expenses.wizard_operations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON expenses.wizard_operations
 USING (org_id = current_setting('app.org_id')::uuid)
 WITH CHECK (org_id = current_setting('app.org_id')::uuid);
ALTER TABLE expenses.attachments ADD COLUMN wizard_upload_hash text;
-- +goose StatementBegin
DO $$
DECLARE app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname=app_role) THEN
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.wizard_operations TO %I', app_role);
 END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE expenses.wizard_operations;
ALTER TABLE expenses.attachments DROP COLUMN wizard_upload_hash;
ALTER TABLE expenses.expenses DROP COLUMN wizard_state, DROP COLUMN draft_revision, DROP COLUMN wizard_creation_hash, DROP COLUMN wizard_discarded_at;
