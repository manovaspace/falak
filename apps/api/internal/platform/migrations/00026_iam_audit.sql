-- +goose Up
-- ADR-045 D9: every access change is audited with its actor, organization,
-- before and after value. The table is append-only; the application role in
-- this repository is the database owner, so append-only is enforced by the
-- trigger below rather than by a table privilege grant. A deployment that
-- separates the application role should grant it INSERT and SELECT only.
SET lock_timeout = '5s';
SET statement_timeout = '60s';

CREATE TABLE IF NOT EXISTS identity.iam_audit (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id uuid NOT NULL,
  actor_subject text NOT NULL,
  action text NOT NULL,
  target_type text NOT NULL,
  target_id text NOT NULL,
  before jsonb,
  after jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Newest-first listing for one organization, with the id as the keyset
-- tie-breaker. The action, actor and target indexes serve the filters without
-- scanning an organization's whole history.
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS iam_audit_org_created_idx
  ON identity.iam_audit (org_id, created_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS iam_audit_org_action_created_idx
  ON identity.iam_audit (org_id, action, created_at DESC, id DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS iam_audit_org_actor_created_idx
  ON identity.iam_audit (org_id, actor_subject, created_at DESC);
-- squawk-ignore require-concurrent-index-creation -- index on the table this migration creates (empty)
CREATE INDEX IF NOT EXISTS iam_audit_org_target_created_idx
  ON identity.iam_audit (org_id, target_id, created_at DESC);

-- Recorded access changes are append-only. The previous receipt-payment
-- ledger uses the same trigger shape.
-- +goose StatementBegin
CREATE FUNCTION identity.iam_audit_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'identity.iam_audit is append-only: % is not allowed', TG_OP;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER iam_audit_append_only
  BEFORE UPDATE OR DELETE ON identity.iam_audit
  FOR EACH ROW EXECUTE FUNCTION identity.iam_audit_append_only();

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

DROP TRIGGER iam_audit_append_only ON identity.iam_audit;
DROP FUNCTION identity.iam_audit_append_only();
-- squawk-ignore ban-drop-table -- rollback drops only the table added by this migration
DROP TABLE IF EXISTS identity.iam_audit;
