-- +goose Up
-- Core parties directory (ADR-081, ADR-083, manovaspace/falak#491):
--   * parties.parties, parties.party_roles, parties.party_payment_details (immutable),
--     parties.engagements, and parties.party_revisions (append-only).
--   * identity.invite_parties for explicit invitation -> party linking.
--   * people.employee_parties mapping legacy People document employees to parties.
--   * Backfill existing expenses.providers (same id, role supplier), distinct
--     expenses.accounts holders (one party per distinct holder per org), and
--     People document employees (party + staff role + engagement).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA IF NOT EXISTS parties;

CREATE TABLE IF NOT EXISTS parties.parties (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    kind varchar(20) NOT NULL CHECK (kind IN ('person', 'organization')),
    display_name varchar(120) NOT NULL CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 120),
    first_name varchar(80),
    last_name varchar(80),
    national_code varchar(32),
    legal_name varchar(160),
    national_id varchar(32),
    economic_code varchar(32),
    mobile varchar(32) CHECK (mobile IS NULL OR mobile ~ '^[+0-9 -]{1,32}$'),
    email varchar(320),
    description varchar(500),
    user_subject varchar(128) CHECK (user_subject IS NULL OR char_length(btrim(user_subject)) BETWEEN 1 AND 128),
    is_active boolean NOT NULL DEFAULT TRUE,
    version integer NOT NULL DEFAULT 1 CHECK (version >= 1),
    extras jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(extras) = 'object'),
    created_by_subject varchar(128) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT parties_org_id_id_key UNIQUE (org_id, id)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE UNIQUE INDEX IF NOT EXISTS parties_org_user_subject_uq
    ON parties.parties (org_id, user_subject)
    WHERE user_subject IS NOT NULL;

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS parties_org_active_name_idx
    ON parties.parties (org_id, is_active, display_name, id);

CREATE TABLE IF NOT EXISTS parties.party_roles (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    party_id uuid NOT NULL,
    role varchar(30) NOT NULL CHECK (role IN ('staff', 'supplier', 'customer', 'landlord', 'owner', 'courier', 'authority')),
    since date,
    until date,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_roles_dates_check CHECK (until IS NULL OR since IS NULL OR until >= since),
    CONSTRAINT party_roles_org_party_fkey FOREIGN KEY (org_id, party_id)
        REFERENCES parties.parties (org_id, id) ON DELETE CASCADE,
    CONSTRAINT party_roles_org_party_role_key UNIQUE (org_id, party_id, role)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS party_roles_org_role_idx
    ON parties.party_roles (org_id, role, party_id);

CREATE TABLE IF NOT EXISTS parties.party_payment_details (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    party_id uuid NOT NULL,
    kind varchar(20) NOT NULL CHECK (kind IN ('card', 'iban', 'account')),
    value varchar(64) NOT NULL CHECK (char_length(btrim(value)) BETWEEN 1 AND 64),
    bank_code varchar(32),
    holder_name varchar(120),
    is_default boolean NOT NULL DEFAULT FALSE,
    is_active boolean NOT NULL DEFAULT TRUE,
    deactivated_at timestamptz,
    deactivated_by_subject varchar(128),
    created_by_subject varchar(128) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT party_payment_details_org_party_fkey FOREIGN KEY (org_id, party_id)
        REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT party_payment_details_active_check CHECK (
        (is_active = TRUE AND deactivated_at IS NULL AND deactivated_by_subject IS NULL)
        OR (is_active = FALSE AND deactivated_at IS NOT NULL)
    )
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS party_payment_details_org_party_active_idx
    ON parties.party_payment_details (org_id, party_id, is_active, is_default, created_at);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION parties.party_payment_details_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'parties.party_payment_details is immutable: row % cannot be deleted', OLD.id;
  END IF;
  IF OLD.is_active = FALSE THEN
    RAISE EXCEPTION 'parties.party_payment_details is immutable: deactivated row % cannot be changed', OLD.id;
  END IF;
  IF NEW.is_active = TRUE THEN
    RAISE EXCEPTION 'parties.party_payment_details is immutable: row % may only be updated to deactivate it', OLD.id;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.org_id IS DISTINCT FROM OLD.org_id
    OR NEW.party_id IS DISTINCT FROM OLD.party_id
    OR NEW.kind IS DISTINCT FROM OLD.kind
    OR NEW.value IS DISTINCT FROM OLD.value
    OR NEW.bank_code IS DISTINCT FROM OLD.bank_code
    OR NEW.holder_name IS DISTINCT FROM OLD.holder_name
    OR NEW.created_by_subject IS DISTINCT FROM OLD.created_by_subject
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'parties.party_payment_details is immutable: fields of row % cannot change', OLD.id;
  END IF;
  NEW.is_default := FALSE;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS party_payment_details_immutable ON parties.party_payment_details;
CREATE TRIGGER party_payment_details_immutable
    BEFORE UPDATE OR DELETE ON parties.party_payment_details
    FOR EACH ROW EXECUTE FUNCTION parties.party_payment_details_immutable();

CREATE TABLE IF NOT EXISTS parties.engagements (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    party_id uuid NOT NULL,
    site_id uuid,
    type varchar(30) NOT NULL CHECK (type IN ('full_time', 'part_time', 'hourly', 'daily', 'contractor', 'intern', 'partner')),
    label varchar(120),
    position varchar(120),
    starts_on date,
    ends_on date,
    insured boolean NOT NULL DEFAULT FALSE,
    insurance_number varchar(64),
    is_active boolean NOT NULL DEFAULT TRUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT engagements_dates_check CHECK (ends_on IS NULL OR starts_on IS NULL OR ends_on >= starts_on),
    CONSTRAINT engagements_org_party_fkey FOREIGN KEY (org_id, party_id)
        REFERENCES parties.parties (org_id, id) ON DELETE CASCADE,
    CONSTRAINT engagements_org_site_fkey FOREIGN KEY (org_id, site_id)
        REFERENCES structure.sites (org_id, id) ON DELETE RESTRICT
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS engagements_org_party_idx
    ON parties.engagements (org_id, party_id, is_active);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS engagements_org_site_idx
    ON parties.engagements (org_id, site_id)
    WHERE site_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS parties.party_revisions (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    party_id uuid NOT NULL,
    revision integer NOT NULL CHECK (revision >= 1),
    parent_revision integer,
    restored_from integer,
    action varchar(32) NOT NULL CHECK (action IN ('created', 'updated', 'restored')),
    actor_subject varchar(128) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    snapshot jsonb NOT NULL,
    changes jsonb NOT NULL DEFAULT '[]'::jsonb,
    details jsonb,
    CONSTRAINT party_revisions_org_party_fkey FOREIGN KEY (org_id, party_id)
        REFERENCES parties.parties (org_id, id) ON DELETE RESTRICT,
    CONSTRAINT party_revisions_org_party_rev_key UNIQUE (org_id, party_id, revision)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS party_revisions_org_party_idx
    ON parties.party_revisions (org_id, party_id, revision DESC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION parties.party_revisions_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'parties.party_revisions is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS party_revisions_append_only ON parties.party_revisions;
CREATE TRIGGER party_revisions_append_only
    BEFORE UPDATE OR DELETE ON parties.party_revisions
    FOR EACH ROW EXECUTE FUNCTION parties.party_revisions_append_only();

CREATE TABLE IF NOT EXISTS identity.invite_parties (
    org_id uuid NOT NULL,
    invite_id text NOT NULL CHECK (char_length(invite_id) BETWEEN 1 AND 128),
    party_id uuid NOT NULL,
    created_by text NOT NULL CHECK (char_length(created_by) BETWEEN 1 AND 128),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, invite_id)
);

-- squawk-ignore require-concurrent-index-creation -- new empty table inside migration transaction
CREATE INDEX IF NOT EXISTS invite_parties_org_party_idx
    ON identity.invite_parties (org_id, party_id);

CREATE TABLE IF NOT EXISTS people.employee_parties (
    org_id uuid NOT NULL,
    employee_id varchar(64) NOT NULL,
    party_id uuid NOT NULL,
    engagement_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, employee_id),
    CONSTRAINT employee_parties_org_party_uq UNIQUE (org_id, party_id)
);

-- Lift FORCE ROW LEVEL SECURITY temporarily on source tables for the
-- cross-tenant backfill while the new parties tables still have RLS disabled.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.providers NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts NO FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state NO FORCE ROW LEVEL SECURITY;

-- 1. Fold expenses.providers into parties.parties with the SAME id and role 'supplier'.
INSERT INTO parties.parties (
    id, org_id, kind, display_name, mobile, description, is_active, version, created_at, updated_at
)
SELECT
    p.id,
    p.org_id,
    'organization',
    p.name,
    NULLIF(btrim(p.phone), ''),
    NULLIF(btrim(p.description), ''),
    p.is_active,
    1,
    p.created_at,
    p.updated_at
FROM expenses.providers p
ON CONFLICT (id) DO NOTHING;

INSERT INTO parties.party_roles (id, org_id, party_id, role, created_at)
SELECT gen_random_uuid(), p.org_id, p.id, 'supplier', p.created_at
FROM expenses.providers p
ON CONFLICT (org_id, party_id, role) DO NOTHING;

-- 2. Fold distinct expenses.accounts holders into parties.parties (one party per
--    distinct holder per org, never one per account row).
-- +goose StatementBegin
DO $$
DECLARE
  rec record;
  v_party_id uuid;
  v_subject text;
BEGIN
  FOR rec IN
    SELECT
      a.org_id,
      btrim(a.holder_name) AS holder_name,
      MIN(NULLIF(btrim(a.holder_subject), '')) AS holder_subject,
      bool_or(a.is_active) AS is_active,
      MIN(a.created_at) AS created_at,
      MAX(a.updated_at) AS updated_at
    FROM expenses.accounts a
    WHERE char_length(btrim(a.holder_name)) > 0
    GROUP BY a.org_id, btrim(a.holder_name)
    ORDER BY a.org_id, btrim(a.holder_name)
  LOOP
    v_subject := NULL;
    IF rec.holder_subject IS NOT NULL THEN
      IF NOT EXISTS (
        SELECT 1 FROM parties.parties p
        WHERE p.org_id = rec.org_id AND p.user_subject = rec.holder_subject
      ) THEN
        v_subject := rec.holder_subject;
      END IF;
    END IF;

    v_party_id := gen_random_uuid();
    INSERT INTO parties.parties (
      id, org_id, kind, display_name, user_subject, is_active, version, created_at, updated_at
    ) VALUES (
      v_party_id, rec.org_id, 'person', rec.holder_name, v_subject, rec.is_active, 1, rec.created_at, rec.updated_at
    );
  END LOOP;
END
$$;
-- +goose StatementEnd

-- 3. Fold People document employees into parties + staff role + engagement,
--    leaving people.org_state untouched and recording employee_id -> party_id.
-- +goose StatementBegin
DO $$
DECLARE
  org_row record;
  emp jsonb;
  v_emp_id text;
  v_name text;
  v_position text;
  v_subject text;
  v_active boolean;
  v_party_id uuid;
  v_engagement_id uuid;
BEGIN
  FOR org_row IN
    SELECT o.org_id, o.state, o.updated_at
    FROM people.org_state o
    WHERE jsonb_typeof(o.state->'employees') = 'array'
  LOOP
    FOR emp IN SELECT value FROM jsonb_array_elements(org_row.state->'employees')
    LOOP
      v_emp_id := btrim(COALESCE(emp->>'id', ''));
      IF v_emp_id = '' THEN
        CONTINUE;
      END IF;
      v_name := COALESCE(
        NULLIF(btrim(emp->>'nameFa'), ''),
        NULLIF(btrim(emp->>'name'), ''),
        v_emp_id
      );
      v_position := COALESCE(
        NULLIF(btrim(emp->>'positionFa'), ''),
        NULLIF(btrim(emp->>'position'), '')
      );
      v_subject := NULLIF(btrim(COALESCE(emp->>'subject', '')), '');
      v_active := COALESCE((emp->>'active')::boolean, TRUE);

      v_party_id := NULL;
      IF v_subject IS NOT NULL THEN
        SELECT p.id INTO v_party_id
        FROM parties.parties p
        WHERE p.org_id = org_row.org_id AND p.user_subject = v_subject
        LIMIT 1;
      END IF;

      IF v_party_id IS NULL THEN
        v_party_id := gen_random_uuid();
        INSERT INTO parties.parties (
          id, org_id, kind, display_name, user_subject, is_active, version, created_at, updated_at
        ) VALUES (
          v_party_id, org_row.org_id, 'person', left(v_name, 120), v_subject, v_active, 1, org_row.updated_at, org_row.updated_at
        );
      END IF;

      INSERT INTO parties.party_roles (id, org_id, party_id, role, created_at)
      VALUES (gen_random_uuid(), org_row.org_id, v_party_id, 'staff', org_row.updated_at)
      ON CONFLICT (org_id, party_id, role) DO NOTHING;

      v_engagement_id := gen_random_uuid();
      INSERT INTO parties.engagements (
        id, org_id, party_id, site_id, type, position, is_active, created_at, updated_at
      ) VALUES (
        v_engagement_id, org_row.org_id, v_party_id, NULL, 'full_time', left(v_position, 120), v_active, org_row.updated_at, org_row.updated_at
      );

      INSERT INTO people.employee_parties (org_id, employee_id, party_id, engagement_id)
      VALUES (org_row.org_id, left(v_emp_id, 64), v_party_id, v_engagement_id)
      ON CONFLICT (org_id, employee_id) DO NOTHING;
    END LOOP;
  END LOOP;
END
$$;
-- +goose StatementEnd

-- Restore FORCE ROW LEVEL SECURITY on source tables.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.accounts FORCE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE expenses.providers FORCE ROW LEVEL SECURITY;

-- Runtime role grants: party_revisions is SELECT, INSERT only (append-only).
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('GRANT USAGE ON SCHEMA parties TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON parties.parties, parties.party_roles, parties.party_payment_details, parties.engagements TO %I', app_role);
    EXECUTE format('REVOKE ALL ON parties.party_revisions FROM %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT ON parties.party_revisions TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON identity.invite_parties TO %I', app_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON people.employee_parties TO %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

-- Enable and force tenant isolation on all new tables after backfills complete.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.parties FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON parties.parties;
CREATE POLICY tenant_isolation ON parties.parties
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_roles ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_roles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON parties.party_roles;
CREATE POLICY tenant_isolation ON parties.party_roles
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_payment_details ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_payment_details FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON parties.party_payment_details;
CREATE POLICY tenant_isolation ON parties.party_payment_details
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.engagements ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.engagements FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON parties.engagements;
CREATE POLICY tenant_isolation ON parties.engagements
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_revisions ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE parties.party_revisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON parties.party_revisions;
CREATE POLICY tenant_isolation ON parties.party_revisions
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_parties ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.invite_parties FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON identity.invite_parties;
CREATE POLICY tenant_isolation ON identity.invite_parties
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.employee_parties ENABLE ROW LEVEL SECURITY;
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.employee_parties FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON people.employee_parties;
CREATE POLICY tenant_isolation ON people.employee_parties
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    EXECUTE format('REVOKE ALL ON people.employee_parties FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON identity.invite_parties FROM %I', app_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA parties FROM %I', app_role);
    EXECUTE format('REVOKE USAGE ON SCHEMA parties FROM %I', app_role);
  END IF;
END
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS tenant_isolation ON people.employee_parties;
-- squawk-ignore ban-drop-table -- rollback drops only the mapping table added by this migration
DROP TABLE IF EXISTS people.employee_parties;

DROP POLICY IF EXISTS tenant_isolation ON identity.invite_parties;
-- squawk-ignore ban-drop-table -- rollback drops only the invite link table added by this migration
DROP TABLE IF EXISTS identity.invite_parties;

DROP TRIGGER IF EXISTS party_revisions_append_only ON parties.party_revisions;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS parties.party_revisions_append_only();
DROP POLICY IF EXISTS tenant_isolation ON parties.party_revisions;
-- squawk-ignore ban-drop-table -- rollback drops only the revision table added by this migration
DROP TABLE IF EXISTS parties.party_revisions;

DROP POLICY IF EXISTS tenant_isolation ON parties.engagements;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS parties.engagements;

DROP TRIGGER IF EXISTS party_payment_details_immutable ON parties.party_payment_details;
-- squawk-ignore ban-drop-function -- rollback drops trigger function added above
DROP FUNCTION IF EXISTS parties.party_payment_details_immutable();
DROP POLICY IF EXISTS tenant_isolation ON parties.party_payment_details;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS parties.party_payment_details;

DROP POLICY IF EXISTS tenant_isolation ON parties.party_roles;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS parties.party_roles;

DROP POLICY IF EXISTS tenant_isolation ON parties.parties;
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS parties.parties;

-- squawk-ignore ban-drop-schema -- rollback drops only the schema added by this migration
DROP SCHEMA IF EXISTS parties;
