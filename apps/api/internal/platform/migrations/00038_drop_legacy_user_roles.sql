-- +goose Up
-- ADR-045 contract step for 00021. 00021 copied every legacy identity.user_roles
-- row into identity.role_assignments, the scoped table the authorizer reads.
-- Since falak#168 no Go code reads or writes identity.user_roles; only the two
-- SECURITY DEFINER functions below still name it. This step moves
-- identity.list_authorization_orgs() to role_assignments, retires
-- identity.backfill_owner_roles() (00031 ran it once, nothing calls it now), and
-- drops the table. Down restores the 00037 state: the table, its rows for the
-- system roles, row-level security and the two functions.
--
-- Both functions are owned by postgres on an existing database. The migration
-- must therefore be applied by postgres (the migrate binary over the local
-- socket, as 00036 was) before a deploy runs migrate as the owner role.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The organizations are found through the scoped table only. An organization
-- whose owner or admin was granted through role_assignments is still listed.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.list_authorization_orgs()
RETURNS SETOF uuid
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, identity
SET row_security = off
AS $$
  SELECT DISTINCT org_id
  FROM (
    SELECT org_id FROM identity.access_subjects WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM identity.role_assignments WHERE org_id IS NOT NULL
  ) orgs
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION identity.list_authorization_orgs() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity.list_authorization_orgs() TO PUBLIC;

-- The one-time owner backfill is retired. Its Down section restores it.
-- squawk-ignore ban-drop-function -- rollback restores the function from 00038's Down; nothing calls it
DROP FUNCTION IF EXISTS identity.backfill_owner_roles();

-- squawk-ignore ban-drop-table -- contract step: no code reads or writes this table since falak#168; role_assignments is canonical
DROP TABLE IF EXISTS identity.user_roles;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The table is recreated with its 00037 shape. Its primary key and role check
-- keep the names 00036 gave them. The varchar lengths are the 00037 definitions,
-- and squawk-ignore applies to the line that follows it, so each varchar column
-- carries its own ignore: the table is new and empty.
CREATE TABLE IF NOT EXISTS identity.user_roles (
  -- squawk-ignore prefer-text-field -- rollback restores the exact 00037 column type
  subject_id varchar(128) NOT NULL,
  -- squawk-ignore prefer-text-field -- rollback restores the exact 00037 column type
  role varchar(32) NOT NULL,
  -- squawk-ignore prefer-text-field -- rollback restores the exact 00037 column type
  assigned_by varchar(128) NOT NULL,
  assigned_at timestamptz NOT NULL DEFAULT now(),
  org_id uuid NOT NULL,
  CONSTRAINT user_roles_role_check CHECK (role IN ('developer', 'owner', 'admin', 'supervisor', 'staff')),
  CONSTRAINT user_roles_pkey PRIMARY KEY (org_id, subject_id, role)
);
-- squawk-ignore require-concurrent-index-creation -- rollback recreates the table 00038 dropped; it is empty when the index is created
CREATE INDEX IF NOT EXISTS user_roles_role_idx ON identity.user_roles (role);

-- The rows are restored before row-level security is forced, so the insert does
-- not depend on app.org_id. The legacy table held one row per subject and system
-- role at any scope (the binaries before falak#168 wrote and read it that way),
-- so the scope is not filtered; custom roles never had a legacy row.
-- assigned_at is the earliest time the scoped table recorded for the group.
INSERT INTO identity.user_roles (subject_id, role, assigned_by, assigned_at, org_id)
SELECT subject, role_key, 'migration-00038-down', min(created_at), org_id
FROM identity.role_assignments
WHERE role_key IN ('developer', 'owner', 'admin', 'supervisor', 'staff')
GROUP BY org_id, subject, role_key
ON CONFLICT (org_id, subject_id, role) DO NOTHING;

-- Row-level security exactly as 00029 set it up.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.user_roles ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.user_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON identity.user_roles
  USING (org_id = current_setting('app.org_id')::uuid)
  WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- The table takes the owner of identity.role_assignments, as the other identity
-- tables do. The runtime role gets the same grant 00037 gives every table in the
-- schema. The role is absent in integration tests, so that grant is skipped there.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
  scoped_owner text;
BEGIN
  SELECT tableowner INTO scoped_owner
  FROM pg_tables
  WHERE schemaname = 'identity' AND tablename = 'role_assignments';

  IF scoped_owner IS NOT NULL AND scoped_owner <> current_user THEN
    EXECUTE format('ALTER TABLE identity.user_roles OWNER TO %I', scoped_owner);
  END IF;

  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.user_roles TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- The two functions return to their 00036 bodies. Both name identity.user_roles,
-- so they are created after the table. The backfill is restored but not run.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.list_authorization_orgs()
RETURNS SETOF uuid
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, identity
SET row_security = off
AS $$
  SELECT DISTINCT org_id
  FROM (
    SELECT org_id FROM identity.access_subjects WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM identity.user_roles WHERE org_id IS NOT NULL
  ) orgs
  ORDER BY org_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION identity.list_authorization_orgs() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity.list_authorization_orgs() TO PUBLIC;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION identity.backfill_owner_roles()
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, identity
SET row_security = off
AS $$
DECLARE
  current_org uuid;
  owner_subject text;
BEGIN
  FOR current_org IN
    SELECT DISTINCT org_id
    FROM (
      SELECT org_id FROM identity.access_subjects
      UNION
      SELECT org_id FROM identity.user_roles
      UNION
      SELECT org_id FROM identity.role_assignments
    ) organizations
    ORDER BY org_id
  LOOP
    -- Keep an existing owner. The scoped table is canonical; the legacy table
    -- covers a database restored from a previous binary.
    SELECT subject INTO owner_subject
    FROM identity.role_assignments
    WHERE org_id = current_org
      AND role_key = 'owner'
      AND scope_type = ''
      AND scope_id = ''
    ORDER BY created_at, subject
    LIMIT 1;

    IF owner_subject IS NULL THEN
      SELECT subject_id INTO owner_subject
      FROM identity.user_roles
      WHERE org_id = current_org AND role = 'owner'
      ORDER BY assigned_at, subject_id
      LIMIT 1;
    END IF;

    -- Rule 1: the earliest-created admin. The legacy table keeps the real
    -- assignment time for system roles; the union covers a row that only the
    -- scoped table has.
    IF owner_subject IS NULL THEN
      SELECT admins.subject_id INTO owner_subject
      FROM (
        SELECT subject_id, assigned_at AS created_at
        FROM identity.user_roles
        WHERE org_id = current_org AND role = 'admin'
        UNION ALL
        SELECT subject, created_at
        FROM identity.role_assignments
        WHERE org_id = current_org
          AND role_key = 'admin'
          AND scope_type = ''
          AND scope_id = ''
      ) admins
      ORDER BY admins.created_at, admins.subject_id
      LIMIT 1;
    END IF;

    -- Rule 2: the earliest known subject, standing in for the organization's
    -- creator because Falak stores no separate creator subject.
    IF owner_subject IS NULL THEN
      SELECT subject_id INTO owner_subject
      FROM identity.access_subjects
      WHERE org_id = current_org
      ORDER BY first_seen_at, subject_id
      LIMIT 1;
    END IF;

    -- Rule 3: no candidate; leave the organization unmanaged.
    IF owner_subject IS NULL THEN
      CONTINUE;
    END IF;

    INSERT INTO identity.role_assignments (org_id, subject, role_key)
    VALUES (current_org, owner_subject, 'owner')
    ON CONFLICT (org_id, subject, role_key, scope_type, scope_id) DO NOTHING;

    INSERT INTO identity.user_roles (subject_id, role, assigned_by, org_id)
    VALUES (owner_subject, 'owner', 'migration', current_org)
    ON CONFLICT (org_id, subject_id, role) DO NOTHING;
  END LOOP;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION identity.backfill_owner_roles() FROM PUBLIC;
