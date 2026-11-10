-- name: ListPlans :many
SELECT key, name_fa, name_en, CAST(COALESCE(array_to_string(modules, ','), '') AS text) AS modules_csv, limit_seats, limit_active_items,
       limit_receipts_per_month, limit_storage_bytes, active, created_at, updated_at
FROM entitlements.plans
ORDER BY key;

-- name: GetPlan :one
SELECT key, name_fa, name_en, CAST(COALESCE(array_to_string(modules, ','), '') AS text) AS modules_csv, limit_seats, limit_active_items,
       limit_receipts_per_month, limit_storage_bytes, active, created_at, updated_at
FROM entitlements.plans
WHERE key = $1;

-- name: UpsertPlan :one
INSERT INTO entitlements.plans (
  key, name_fa, name_en, modules, limit_seats, limit_active_items,
  limit_receipts_per_month, limit_storage_bytes, active, updated_at
)
VALUES ($1, $2, $3, string_to_array(sqlc.arg(modules_csv)::text, ','), $4, $5, $6, $7, $8, now())
ON CONFLICT (key) DO UPDATE
SET name_fa = EXCLUDED.name_fa,
    name_en = EXCLUDED.name_en,
    modules = EXCLUDED.modules,
    limit_seats = EXCLUDED.limit_seats,
    limit_active_items = EXCLUDED.limit_active_items,
    limit_receipts_per_month = EXCLUDED.limit_receipts_per_month,
    limit_storage_bytes = EXCLUDED.limit_storage_bytes,
    active = EXCLUDED.active,
    updated_at = now()
RETURNING key, name_fa, name_en, CAST(COALESCE(array_to_string(modules, ','), '') AS text) AS modules_csv, limit_seats, limit_active_items,
          limit_receipts_per_month, limit_storage_bytes, active, created_at, updated_at;

-- name: GetOrgSubscription :one
SELECT org_id, plan_key, status, started_at, ends_at, changed_by, reason, updated_at
FROM entitlements.org_subscriptions
WHERE org_id = $1;

-- name: UpsertOrgSubscription :one
INSERT INTO entitlements.org_subscriptions (
  org_id, plan_key, status, ends_at, changed_by, reason, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (org_id) DO UPDATE
SET plan_key = EXCLUDED.plan_key,
    status = EXCLUDED.status,
    ends_at = EXCLUDED.ends_at,
    changed_by = EXCLUDED.changed_by,
    reason = EXCLUDED.reason,
    updated_at = now()
RETURNING org_id, plan_key, status, started_at, ends_at, changed_by, reason, updated_at;

-- name: GetOrgSubscriptionForShare :one
-- Locks the subscription row for the rest of the transaction. Enable takes it
-- so a concurrent plan change cannot land between its plan check and its write.
SELECT org_id, plan_key, status, started_at, ends_at, changed_by, reason, updated_at
FROM entitlements.org_subscriptions
WHERE org_id = $1
FOR SHARE;

-- name: GetOrgSubscriptionForUpdate :one
-- Locks the subscription row for the rest of the transaction. A write checked
-- against a plan limit takes it before it counts, so the checked writes of one
-- organization run one at a time and each counts the rows the earlier ones
-- committed (planlimits.Limits.AdmitTx).
SELECT org_id, plan_key, status, started_at, ends_at, changed_by, reason, updated_at
FROM entitlements.org_subscriptions
WHERE org_id = $1
FOR UPDATE;

-- name: ListEnabledOrgModules :many
SELECT module
FROM entitlements.org_modules
WHERE org_id = $1 AND enabled = TRUE
ORDER BY module;

-- name: InsertOrgSubscriptionIfAbsent :exec
-- Provisioning gives a new organization its default plan. An existing row is
-- never overwritten, so a replayed event keeps the plan an operator chose.
INSERT INTO entitlements.org_subscriptions (org_id, plan_key, status, changed_by, reason)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (org_id) DO NOTHING;
