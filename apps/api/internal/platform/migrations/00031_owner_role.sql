-- +goose Up
-- Ownership lives in Fryto. The owner system role is admin plus
-- users.admins.manage (grant/revoke the admin role); role definitions and their
-- permissions stay in code and are synced by identity.SyncSystemRoles after the
-- migrations. This migration only makes the role assignable in the legacy table
-- and backfills one owner per existing organization.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Owner is a system role, so the legacy table must accept it as well: the
-- previous binary and the legacy Evaluator still read identity.fryto_user_roles.
-- squawk-ignore ban-drop-constraint -- this migration replaces the fixed role set with one that includes owner
ALTER TABLE identity.fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_role_check;
-- squawk-ignore constraint-missing-not-valid -- the table is small and the contract must validate every existing role
ALTER TABLE identity.fryto_user_roles ADD CONSTRAINT fryto_user_roles_role_check
  CHECK (role IN ('developer', 'owner', 'admin', 'supervisor', 'staff'));

-- Backfill rule (owner-approved 2026-11-03):
--   1. the earliest-created user holding admin in the organization becomes
--      owner;
--   2. otherwise the organization's creator becomes owner;
--   3. otherwise no owner row is created and the organization stays unmanaged.
--
-- Fryto does not copy the Orbit organization creator, so the earliest access
-- subject (first sign-in) is the deterministic creator fallback. An existing
-- owner is kept and mirrored into the other table, so re-running the function
-- never creates a second owner.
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
REVOKE ALL ON FUNCTION identity.backfill_owner_roles() FROM PUBLIC;

SELECT identity.backfill_owner_roles();

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-function -- rollback removes only the maintenance function added here
DROP FUNCTION IF EXISTS identity.backfill_owner_roles();

-- Owner rows written by the backfill stay in place, so the old constraint is
-- restored as NOT VALID. New inserts are still checked, an existing owner row
-- does not block the rollback, and the previous binary ignores the role.
-- squawk-ignore ban-drop-constraint -- rollback restores the fixed role set this migration replaced
ALTER TABLE identity.fryto_user_roles DROP CONSTRAINT IF EXISTS fryto_user_roles_role_check;
ALTER TABLE identity.fryto_user_roles ADD CONSTRAINT fryto_user_roles_role_check
  CHECK (role IN ('developer', 'admin', 'supervisor', 'staff')) NOT VALID;
