-- +goose Up
-- People employees as parties (manovaspace/falak#542).
-- Every employee in people.org_state gets one staff party, one full_time
-- engagement and one people.employee_parties link. Employees that already have
-- a link (00063 or a later save) are skipped, so re-running this changes nothing.
-- An account subject joins an existing party with that subject; it is never
-- inferred from a phone or email match. A subject already linked to another
-- employee's party is left off the new party and reported as a NOTICE.
-- A new party with a subject stays active even when the employee is inactive: the
-- party may be a member, so only the staff engagement follows the active flag.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- Lift FORCE ROW LEVEL SECURITY on people.org_state for the cross-tenant read
-- below. Each organization's writes then run with app.org_id set to it.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state NO FORCE ROW LEVEL SECURITY;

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
    ORDER BY o.org_id
  LOOP
    PERFORM set_config('app.org_id', org_row.org_id::text, true);

    FOR emp IN SELECT value FROM jsonb_array_elements(org_row.state->'employees')
    LOOP
      v_emp_id := left(btrim(COALESCE(emp->>'id', '')), 64);
      IF v_emp_id = '' THEN
        CONTINUE;
      END IF;
      IF EXISTS (
        SELECT 1 FROM people.employee_parties m
        WHERE m.org_id = org_row.org_id AND m.employee_id = v_emp_id
      ) THEN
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
        IF v_party_id IS NOT NULL AND EXISTS (
          SELECT 1 FROM people.employee_parties m
          WHERE m.org_id = org_row.org_id AND m.party_id = v_party_id
        ) THEN
          RAISE NOTICE 'people employee % subject is linked to another employee party; party created without subject', v_emp_id;
          v_party_id := NULL;
          v_subject := NULL;
        END IF;
      END IF;

      IF v_party_id IS NULL THEN
        v_party_id := gen_random_uuid();
        INSERT INTO parties.parties (
          id, org_id, kind, display_name, user_subject, is_active, version, created_at, updated_at
        ) VALUES (
          v_party_id, org_row.org_id, 'person', left(v_name, 120), v_subject, (v_active OR v_subject IS NOT NULL), 1, org_row.updated_at, org_row.updated_at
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
      VALUES (org_row.org_id, v_emp_id, v_party_id, v_engagement_id)
      ON CONFLICT (org_id, employee_id) DO NOTHING;
    END LOOP;

    PERFORM set_config('app.org_id', '', true);
  END LOOP;
END
$$;
-- +goose StatementEnd

-- Restore FORCE ROW LEVEL SECURITY on the source table.
-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE people.org_state FORCE ROW LEVEL SECURITY;

-- +goose Down
-- Data-only backfill: nothing is removed. The parties it created stay in the
-- directory, and the previous build never reads people.employee_parties.
SELECT 1;
