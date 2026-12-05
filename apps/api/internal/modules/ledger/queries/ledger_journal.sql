-- name: FindJournalEntryBySource :one
SELECT id
FROM ledger.journal_entries
WHERE org_id = $1 AND source_type = $2 AND source_id = $3 AND source_version = $4;

-- name: InsertJournalEntry :one
INSERT INTO ledger.journal_entries (
  id, org_id, source_type, source_id, source_version, reverses_entry_id, posted_at,
  corrects_source_id
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (org_id, source_type, source_id, source_version) DO NOTHING
RETURNING id;

-- name: InsertJournalLine :exec
INSERT INTO ledger.journal_lines (
  id, org_id, entry_id, line_no, account_code, side, amount_minor,
  site_id, party_id, person_id, money_account_id
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
);
