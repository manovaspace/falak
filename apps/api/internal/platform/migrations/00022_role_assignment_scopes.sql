-- +goose Up
-- +goose NO TRANSACTION
-- Location-scoped role assignments are read by subject and scope on every
-- authorized request. CREATE INDEX CONCURRENTLY cannot run inside a
-- transaction, so goose's implicit transaction is disabled.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE INDEX CONCURRENTLY IF NOT EXISTS role_assignments_subject_scope_idx
  ON identity.role_assignments (org_id, subject, scope_type, scope_id);

-- +goose Down
-- +goose NO TRANSACTION
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP INDEX CONCURRENTLY IF EXISTS identity.role_assignments_subject_scope_idx;
