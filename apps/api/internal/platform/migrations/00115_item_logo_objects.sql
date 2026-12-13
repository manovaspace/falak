-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE SCHEMA itemlogos;

CREATE TABLE itemlogos.objects (
    org_id uuid NOT NULL,
    slug text NOT NULL CHECK (length(slug) BETWEEN 1 AND 60 AND slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    object_key text,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, slug)
);

ALTER TABLE itemlogos.objects ENABLE ROW LEVEL SECURITY;
ALTER TABLE itemlogos.objects FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON itemlogos.objects
    USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
    WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);

-- +goose StatementBegin
DO $$
DECLARE
    app_role text := coalesce(nullif(current_setting('falak.app_role', true), ''), 'falak');
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = app_role) THEN
        EXECUTE format('GRANT USAGE ON SCHEMA itemlogos TO %I', app_role);
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON itemlogos.objects TO %I', app_role);
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';
DROP TABLE itemlogos.objects;
DROP SCHEMA itemlogos;
