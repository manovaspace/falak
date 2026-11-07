-- +goose Up
-- Product rename to Falak. Table, constraint, index and function names drop
-- the product prefix; the schema already names the namespace. Renames keep the
-- rows, privileges, row-level security policies and index expressions (an
-- index refers to the function by OID), so no grant or index is rebuilt.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The renames run in a stopped-demo cutover (DEPLOYMENT.md), so no old binary
-- reads the old names; goose wraps the file in one transaction.
-- squawk-ignore renaming-table,prefer-robust-stmts -- intentional: product rename during a coordinated cutover
ALTER TABLE identity.fryto_access_subjects RENAME TO access_subjects;
-- squawk-ignore renaming-table,prefer-robust-stmts -- intentional: product rename during a coordinated cutover
ALTER TABLE identity.fryto_user_roles RENAME TO user_roles;
-- squawk-ignore renaming-object,prefer-robust-stmts -- intentional: product rename during a coordinated cutover
ALTER FUNCTION public.fryto_norm(text) RENAME TO search_norm;

-- Constraints and indexes keep the old prefix until renamed here. A primary
-- key renames its index with it. PostgreSQL 18 names implicit NOT NULL
-- constraints; older versions have none, so each name is checked first.
-- +goose StatementBegin
DO $$
DECLARE
  item record;
  kind text;
BEGIN
  FOR item IN
    SELECT * FROM (VALUES
      ('access_subjects', 'fryto_access_subjects_pkey', 'access_subjects_pkey'),
      ('access_subjects', 'fryto_access_subjects_display_name_check', 'access_subjects_display_name_check'),
      ('access_subjects', 'fryto_access_subjects_first_seen_at_not_null', 'access_subjects_first_seen_at_not_null'),
      ('access_subjects', 'fryto_access_subjects_last_seen_at_not_null', 'access_subjects_last_seen_at_not_null'),
      ('access_subjects', 'fryto_access_subjects_subject_id_not_null', 'access_subjects_subject_id_not_null'),
      ('access_subjects', 'fryto_access_subjects_org_id_not_null', 'access_subjects_org_id_not_null'),
      ('user_roles', 'fryto_user_roles_pkey', 'user_roles_pkey'),
      ('user_roles', 'fryto_user_roles_role_check', 'user_roles_role_check'),
      ('user_roles', 'fryto_user_roles_role_idx', 'user_roles_role_idx'),
      ('user_roles', 'fryto_user_roles_assigned_at_not_null', 'user_roles_assigned_at_not_null'),
      ('user_roles', 'fryto_user_roles_assigned_by_not_null', 'user_roles_assigned_by_not_null'),
      ('user_roles', 'fryto_user_roles_role_not_null', 'user_roles_role_not_null'),
      ('user_roles', 'fryto_user_roles_subject_id_not_null', 'user_roles_subject_id_not_null'),
      ('user_roles', 'fryto_user_roles_org_id_not_null', 'user_roles_org_id_not_null')
    ) AS v(table_name, old_name, new_name)
  LOOP
    SELECT c.contype::text INTO kind
    FROM pg_constraint c
    WHERE c.conrelid = format('identity.%I', item.table_name)::regclass
      AND c.conname = item.old_name;
    IF FOUND AND kind = 'n' THEN
      -- A NOT NULL constraint is renamed on a best-effort basis: its name is
      -- cosmetic, and a server that refuses the rename keeps the old name.
      BEGIN
        EXECUTE format('ALTER TABLE identity.%I RENAME CONSTRAINT %I TO %I', item.table_name, item.old_name, item.new_name);
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'kept NOT NULL constraint name %: %', item.old_name, SQLERRM;
      END;
    ELSIF FOUND THEN
      EXECUTE format('ALTER TABLE identity.%I RENAME CONSTRAINT %I TO %I', item.table_name, item.old_name, item.new_name);
    ELSIF EXISTS (
      SELECT 1
      FROM pg_class i
      JOIN pg_namespace n ON n.oid = i.relnamespace
      WHERE n.nspname = 'identity' AND i.relname = item.old_name AND i.relkind = 'i'
    ) THEN
      EXECUTE format('ALTER INDEX identity.%I RENAME TO %I', item.old_name, item.new_name);
    END IF;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- The functions name the new tables, so they are replaced after the renames.
-- Bodies are the latest definitions from 00028 and 00031, changed only in names.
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

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- The renames are reversed first so the restored function bodies below, which
-- are checked when they are created, find the old table names.
-- +goose StatementBegin
DO $$
DECLARE
  item record;
  kind text;
BEGIN
  FOR item IN
    SELECT * FROM (VALUES
      ('access_subjects', 'access_subjects_pkey', 'fryto_access_subjects_pkey'),
      ('access_subjects', 'access_subjects_display_name_check', 'fryto_access_subjects_display_name_check'),
      ('access_subjects', 'access_subjects_first_seen_at_not_null', 'fryto_access_subjects_first_seen_at_not_null'),
      ('access_subjects', 'access_subjects_last_seen_at_not_null', 'fryto_access_subjects_last_seen_at_not_null'),
      ('access_subjects', 'access_subjects_subject_id_not_null', 'fryto_access_subjects_subject_id_not_null'),
      ('access_subjects', 'access_subjects_org_id_not_null', 'fryto_access_subjects_org_id_not_null'),
      ('user_roles', 'user_roles_pkey', 'fryto_user_roles_pkey'),
      ('user_roles', 'user_roles_role_check', 'fryto_user_roles_role_check'),
      ('user_roles', 'user_roles_role_idx', 'fryto_user_roles_role_idx'),
      ('user_roles', 'user_roles_assigned_at_not_null', 'fryto_user_roles_assigned_at_not_null'),
      ('user_roles', 'user_roles_assigned_by_not_null', 'fryto_user_roles_assigned_by_not_null'),
      ('user_roles', 'user_roles_role_not_null', 'fryto_user_roles_role_not_null'),
      ('user_roles', 'user_roles_subject_id_not_null', 'fryto_user_roles_subject_id_not_null'),
      ('user_roles', 'user_roles_org_id_not_null', 'fryto_user_roles_org_id_not_null')
    ) AS v(table_name, old_name, new_name)
  LOOP
    SELECT c.contype::text INTO kind
    FROM pg_constraint c
    WHERE c.conrelid = format('identity.%I', item.table_name)::regclass
      AND c.conname = item.old_name;
    IF FOUND AND kind = 'n' THEN
      -- A NOT NULL constraint is renamed on a best-effort basis: its name is
      -- cosmetic, and a server that refuses the rename keeps the old name.
      BEGIN
        EXECUTE format('ALTER TABLE identity.%I RENAME CONSTRAINT %I TO %I', item.table_name, item.old_name, item.new_name);
      EXCEPTION WHEN OTHERS THEN
        RAISE NOTICE 'kept NOT NULL constraint name %: %', item.old_name, SQLERRM;
      END;
    ELSIF FOUND THEN
      EXECUTE format('ALTER TABLE identity.%I RENAME CONSTRAINT %I TO %I', item.table_name, item.old_name, item.new_name);
    ELSIF EXISTS (
      SELECT 1
      FROM pg_class i
      JOIN pg_namespace n ON n.oid = i.relnamespace
      WHERE n.nspname = 'identity' AND i.relname = item.old_name AND i.relkind = 'i'
    ) THEN
      EXECUTE format('ALTER INDEX identity.%I RENAME TO %I', item.old_name, item.new_name);
    END IF;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- squawk-ignore renaming-table,prefer-robust-stmts -- rollback of the product rename
ALTER TABLE identity.access_subjects RENAME TO fryto_access_subjects;
-- squawk-ignore renaming-table,prefer-robust-stmts -- rollback of the product rename
ALTER TABLE identity.user_roles RENAME TO fryto_user_roles;
-- squawk-ignore renaming-object,prefer-robust-stmts -- rollback of the product rename
ALTER FUNCTION public.search_norm(text) RENAME TO fryto_norm;

-- The bodies below are the definitions from 00028 and 00031, restored as they
-- were before this migration.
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
    SELECT org_id FROM identity.fryto_access_subjects WHERE org_id IS NOT NULL
    UNION
    SELECT org_id FROM identity.fryto_user_roles WHERE org_id IS NOT NULL
  ) orgs
  ORDER BY org_id
$$;
-- +goose StatementEnd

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
      SELECT org_id FROM identity.fryto_access_subjects
      UNION
      SELECT org_id FROM identity.fryto_user_roles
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
      FROM identity.fryto_user_roles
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
        FROM identity.fryto_user_roles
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
    -- creator because Fryto stores no separate creator subject.
    IF owner_subject IS NULL THEN
      SELECT subject_id INTO owner_subject
      FROM identity.fryto_access_subjects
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

    INSERT INTO identity.fryto_user_roles (subject_id, role, assigned_by, org_id)
    VALUES (owner_subject, 'owner', 'migration', current_org)
    ON CONFLICT (org_id, subject_id, role) DO NOTHING;
  END LOOP;
END
$$;
-- +goose StatementEnd
