-- +goose Up
-- Google sign-in hand-off state. POST /auth/google/start stores the SHA-256 hash
-- of the gateway state with the tenant slug and purpose; the callback and the
-- finish step read it, and the finish step deletes it (single use). The table
-- holds no tenant column and no row-level security: the rows are keyed by the
-- state hash, and the raw state, the invitation token, the authorization code
-- and the tokens are never stored here.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.sso_states (
  state_hash text PRIMARY KEY CHECK (char_length(state_hash) = 64),
  slug text NOT NULL CHECK (char_length(slug) BETWEEN 1 AND 64),
  purpose text NOT NULL CHECK (purpose IN ('sign_in', 'invite', 'link')),
  return_to text NOT NULL CHECK (char_length(return_to) BETWEEN 1 AND 1024),
  org_id uuid NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);

-- Supports the opportunistic delete of expired rows on insert.
-- squawk-ignore require-concurrent-index-creation -- goose runs migrations in a transaction; the table is created in this migration and empty
CREATE INDEX IF NOT EXISTS sso_states_expires_at_idx
  ON identity.sso_states (expires_at);

-- Default privileges from 00030 and 00037 cover only roles that existed when
-- they ran. Grant the runtime role explicitly, as 00052 does.
-- +goose StatementBegin
DO $$
DECLARE
  app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
    RAISE NOTICE 'role % does not exist; skipping sso_states grants', app_role;
    RETURN;
  END IF;

  EXECUTE format('GRANT USAGE ON SCHEMA identity TO %I', app_role);
  EXECUTE format('GRANT SELECT, INSERT, DELETE ON identity.sso_states TO %I', app_role);
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore ban-drop-table -- rolling back the migration discards only the short-lived sign-in states it added
DROP TABLE IF EXISTS identity.sso_states;
