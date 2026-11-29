-- +goose Up
-- Rewrites stored expenses.* permission keys in identity.role_permissions to
-- their canonical finance.* keys (IAM design §3.1-3.2, #464).
-- identity.role_permissions has FORCE ROW LEVEL SECURITY, so the owner
-- temporarily lifts it for the cross-tenant migration and restores it right
-- after (matching 00050_expenses_rename.sql).
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions NO FORCE ROW LEVEL SECURITY;

-- Drop any legacy row whose mapped canonical key already exists on the same role
-- so the UPDATE below cannot hit the (org_id, role_key, permission) unique key.
DELETE FROM identity.role_permissions old_row
WHERE old_row.permission IN (
  'expenses.read',
  'expenses.write',
  'expenses.export',
  'expenses.payments.record',
  'expenses.categories.manage',
  'expenses.history.read',
  'expenses.history.restore'
)
AND EXISTS (
  SELECT 1 FROM identity.role_permissions new_row
  WHERE new_row.org_id = old_row.org_id
    AND new_row.role_key = old_row.role_key
    AND new_row.permission = CASE old_row.permission
      WHEN 'expenses.read' THEN 'finance.entries.read'
      WHEN 'expenses.write' THEN 'finance.entries.write'
      WHEN 'expenses.export' THEN 'finance.entries.export'
      WHEN 'expenses.payments.record' THEN 'finance.payments.record'
      WHEN 'expenses.categories.manage' THEN 'finance.categories.manage'
      WHEN 'expenses.history.read' THEN 'finance.history.read'
      WHEN 'expenses.history.restore' THEN 'finance.history.restore'
    END
);

UPDATE identity.role_permissions
SET permission = CASE permission
  WHEN 'expenses.read' THEN 'finance.entries.read'
  WHEN 'expenses.write' THEN 'finance.entries.write'
  WHEN 'expenses.export' THEN 'finance.entries.export'
  WHEN 'expenses.payments.record' THEN 'finance.payments.record'
  WHEN 'expenses.categories.manage' THEN 'finance.categories.manage'
  WHEN 'expenses.history.read' THEN 'finance.history.read'
  WHEN 'expenses.history.restore' THEN 'finance.history.restore'
END
WHERE permission IN (
  'expenses.read',
  'expenses.write',
  'expenses.export',
  'expenses.payments.record',
  'expenses.categories.manage',
  'expenses.history.read',
  'expenses.history.restore'
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions FORCE ROW LEVEL SECURITY;

-- +goose Down
SET lock_timeout = '5s';
SET statement_timeout = '60s';

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions NO FORCE ROW LEVEL SECURITY;

DELETE FROM identity.role_permissions new_row
WHERE new_row.permission IN (
  'finance.entries.read',
  'finance.entries.write',
  'finance.entries.export',
  'finance.payments.record',
  'finance.categories.manage',
  'finance.history.read',
  'finance.history.restore'
)
AND EXISTS (
  SELECT 1 FROM identity.role_permissions old_row
  WHERE old_row.org_id = new_row.org_id
    AND old_row.role_key = new_row.role_key
    AND old_row.permission = CASE new_row.permission
      WHEN 'finance.entries.read' THEN 'expenses.read'
      WHEN 'finance.entries.write' THEN 'expenses.write'
      WHEN 'finance.entries.export' THEN 'expenses.export'
      WHEN 'finance.payments.record' THEN 'expenses.payments.record'
      WHEN 'finance.categories.manage' THEN 'expenses.categories.manage'
      WHEN 'finance.history.read' THEN 'expenses.history.read'
      WHEN 'finance.history.restore' THEN 'expenses.history.restore'
    END
);

UPDATE identity.role_permissions
SET permission = CASE permission
  WHEN 'finance.entries.read' THEN 'expenses.read'
  WHEN 'finance.entries.write' THEN 'expenses.write'
  WHEN 'finance.entries.export' THEN 'expenses.export'
  WHEN 'finance.payments.record' THEN 'expenses.payments.record'
  WHEN 'finance.categories.manage' THEN 'expenses.categories.manage'
  WHEN 'finance.history.read' THEN 'expenses.history.read'
  WHEN 'finance.history.restore' THEN 'expenses.history.restore'
END
WHERE permission IN (
  'finance.entries.read',
  'finance.entries.write',
  'finance.entries.export',
  'finance.payments.record',
  'finance.categories.manage',
  'finance.history.read',
  'finance.history.restore'
);

-- squawk-ignore prefer-robust-stmts -- goose wraps this migration in a transaction
ALTER TABLE identity.role_permissions FORCE ROW LEVEL SECURITY;
