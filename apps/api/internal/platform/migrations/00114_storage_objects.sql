-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA storageobjects;

CREATE TABLE storageobjects.org_accounts (
    org_id uuid PRIMARY KEY,
    backfill_version integer NOT NULL DEFAULT 0 CHECK (backfill_version >= 0),
    backfilled_at timestamptz,
    CHECK ((backfill_version = 0) = (backfilled_at IS NULL))
);

CREATE TABLE storageobjects.objects (
    id uuid PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES storageobjects.org_accounts(org_id),
    object_key text NOT NULL UNIQUE,
    operation_id text NOT NULL CHECK (length(operation_id) BETWEEN 1 AND 200),
    input_fingerprint text NOT NULL CHECK (input_fingerprint ~ '^[0-9a-f]{64}$'),
    source_module text NOT NULL CHECK (length(source_module) BETWEEN 1 AND 80),
    resource_type text NOT NULL CHECK (length(resource_type) BETWEEN 1 AND 80),
    resource_id text NOT NULL CHECK (length(resource_id) BETWEEN 1 AND 200),
    filename text NOT NULL CHECK (length(filename) BETWEEN 1 AND 255),
    media_type text NOT NULL CHECK (length(media_type) BETWEEN 1 AND 100),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    normalizer_version text NOT NULL DEFAULT '' CHECK (length(normalizer_version) <= 80),
    state text NOT NULL CHECK (state IN ('reserved', 'uploading', 'uploaded', 'retained', 'pending_delete', 'quarantined', 'deleted')),
    retained boolean NOT NULL DEFAULT false,
    attempt_token uuid NOT NULL,
    delete_claim uuid,
    delete_after timestamptz NOT NULL DEFAULT now(),
    delete_attempts integer NOT NULL DEFAULT 0 CHECK (delete_attempts >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, operation_id),
    CHECK (NOT retained OR state IN ('retained', 'pending_delete', 'deleted')),
    CHECK (state <> 'retained' OR retained),
    CHECK (delete_claim IS NULL OR state = 'pending_delete')
);

-- squawk-ignore require-concurrent-index-creation -- this migration creates an empty table
CREATE INDEX storageobjects_cleanup_idx ON storageobjects.objects (org_id, delete_after, id)
    WHERE state = 'pending_delete';
-- squawk-ignore require-concurrent-index-creation -- this migration creates an empty table
CREATE INDEX storageobjects_usage_idx ON storageobjects.objects (org_id, state);

ALTER TABLE storageobjects.org_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE storageobjects.org_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON storageobjects.org_accounts
    USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
    WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);

ALTER TABLE storageobjects.objects ENABLE ROW LEVEL SECURITY;
ALTER TABLE storageobjects.objects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON storageobjects.objects
    USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
    WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
    app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
        EXECUTE format('GRANT USAGE ON SCHEMA storageobjects TO %I', app_role);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA storageobjects TO %I', app_role);
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';
DROP TABLE storageobjects.objects;
DROP TABLE storageobjects.org_accounts;
DROP SCHEMA storageobjects;
