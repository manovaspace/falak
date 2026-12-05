-- Plan-limit usage counters (meter: expenses_per_month, storage_bytes).

-- name: CountPostedExpensesThisMonthUTC :one
SELECT COUNT(*)
FROM expenses.expenses
WHERE org_id = $1
  AND record_status = 'posted'
  AND COALESCE(posted_at, created_at) >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC';

-- name: SumAttachmentBytes :one
SELECT COALESCE(SUM(size_bytes), 0)::bigint
FROM expenses.attachments
WHERE org_id = $1;
