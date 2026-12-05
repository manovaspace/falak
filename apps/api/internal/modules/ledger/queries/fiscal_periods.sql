-- name: LockFiscalPeriodStatus :one
SELECT status
FROM ledger.fiscal_periods
WHERE org_id = $1 AND jalali_year = $2 AND jalali_month = $3
FOR SHARE;

-- name: GetFiscalPeriod :one
SELECT id, org_id, jalali_year, jalali_month, status, closed_at, closed_by, reopened_at, reopened_by, created_at
FROM ledger.fiscal_periods
WHERE org_id = $1 AND jalali_year = $2 AND jalali_month = $3;

-- name: CloseFiscalPeriod :one
INSERT INTO ledger.fiscal_periods (
  id, org_id, jalali_year, jalali_month, status, closed_at, closed_by
) VALUES (
  $1, $2, $3, $4, 'closed', $5, $6
)
ON CONFLICT (org_id, jalali_year, jalali_month) DO UPDATE
  SET status = 'closed', closed_at = EXCLUDED.closed_at, closed_by = EXCLUDED.closed_by
  WHERE ledger.fiscal_periods.status <> 'closed'
RETURNING id, org_id, jalali_year, jalali_month, status, closed_at, closed_by, reopened_at, reopened_by, created_at;

-- name: ReopenFiscalPeriod :one
UPDATE ledger.fiscal_periods
SET status = 'open', reopened_at = $4, reopened_by = $5
WHERE org_id = $1 AND jalali_year = $2 AND jalali_month = $3 AND status = 'closed'
RETURNING id, org_id, jalali_year, jalali_month, status, closed_at, closed_by, reopened_at, reopened_by, created_at;
