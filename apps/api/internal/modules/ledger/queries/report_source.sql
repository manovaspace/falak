-- name: GetLedgerReportSource :one
SELECT report_source
FROM ledger.report_settings
WHERE org_id = $1;

-- name: UpsertLedgerReportSource :one
INSERT INTO ledger.report_settings (org_id, report_source)
VALUES ($1, $2)
ON CONFLICT (org_id) DO UPDATE
SET report_source = EXCLUDED.report_source,
    updated_at = now()
RETURNING report_source;

-- name: ListJournalLinesForReports :many
-- Every posted journal entry of the organization with its lines, in posting order.
-- Reversed and superseded entries are included; the reports pair them.
SELECT
  e.id AS entry_id,
  e.source_type,
  e.source_id,
  e.source_version,
  e.reverses_entry_id,
  e.posted_at,
  l.line_no,
  l.account_code,
  l.side,
  l.amount_minor,
  l.site_id,
  l.party_id,
  l.person_id,
  l.money_account_id
FROM ledger.journal_entries e
JOIN ledger.journal_lines l ON l.org_id = e.org_id AND l.entry_id = e.id
WHERE e.org_id = $1
ORDER BY e.posted_at, e.id, l.line_no;

-- name: LedgerBalancesByAccount :many
SELECT
  l.account_code,
  COALESCE(SUM(CASE WHEN l.side = 'debit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS debit_minor,
  COALESCE(SUM(CASE WHEN l.side = 'credit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS credit_minor
FROM ledger.journal_lines l
JOIN ledger.journal_entries e ON e.org_id = l.org_id AND e.id = l.entry_id
WHERE l.org_id = $1 AND (sqlc.narg('at')::timestamptz IS NULL OR e.posted_at <= sqlc.narg('at')::timestamptz)
GROUP BY l.account_code
ORDER BY l.account_code;

-- name: LedgerBalancesByAccountSite :many
SELECT
  l.account_code,
  l.site_id AS key_id,
  COALESCE(SUM(CASE WHEN l.side = 'debit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS debit_minor,
  COALESCE(SUM(CASE WHEN l.side = 'credit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS credit_minor
FROM ledger.journal_lines l
JOIN ledger.journal_entries e ON e.org_id = l.org_id AND e.id = l.entry_id
WHERE l.org_id = $1 AND (sqlc.narg('at')::timestamptz IS NULL OR e.posted_at <= sqlc.narg('at')::timestamptz)
GROUP BY l.account_code, l.site_id
ORDER BY l.account_code, l.site_id;

-- name: LedgerBalancesByAccountParty :many
SELECT
  l.account_code,
  l.party_id AS key_id,
  COALESCE(SUM(CASE WHEN l.side = 'debit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS debit_minor,
  COALESCE(SUM(CASE WHEN l.side = 'credit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS credit_minor
FROM ledger.journal_lines l
JOIN ledger.journal_entries e ON e.org_id = l.org_id AND e.id = l.entry_id
WHERE l.org_id = $1 AND (sqlc.narg('at')::timestamptz IS NULL OR e.posted_at <= sqlc.narg('at')::timestamptz)
GROUP BY l.account_code, l.party_id
ORDER BY l.account_code, l.party_id;

-- name: LedgerBalancesByMoneyAccount :many
SELECT
  l.account_code,
  l.money_account_id AS key_id,
  COALESCE(SUM(CASE WHEN l.side = 'debit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS debit_minor,
  COALESCE(SUM(CASE WHEN l.side = 'credit' THEN l.amount_minor ELSE 0 END), 0)::bigint AS credit_minor
FROM ledger.journal_lines l
JOIN ledger.journal_entries e ON e.org_id = l.org_id AND e.id = l.entry_id
WHERE l.org_id = $1 AND l.money_account_id IS NOT NULL
  AND (sqlc.narg('at')::timestamptz IS NULL OR e.posted_at <= sqlc.narg('at')::timestamptz)
GROUP BY l.account_code, l.money_account_id
ORDER BY l.money_account_id;
