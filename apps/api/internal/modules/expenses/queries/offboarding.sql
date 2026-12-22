-- Member offboarding: petty-cash handover and open draft handover.

-- name: ListActivePettyCashByHolder :many
SELECT id, label, currency, site_id
FROM expenses.accounts
WHERE org_id = $1
  AND (kind = $2 OR is_petty_cash = true)
  AND is_active = true
  AND holder_party_id = $3
ORDER BY label, id;

-- name: GetAccountForOffboardingHandover :one
SELECT label, kind, is_petty_cash, currency, is_active, holder_party_id, site_id
FROM expenses.accounts
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: UpdateAccountHolderParty :exec
UPDATE expenses.accounts
SET holder_party_id = $3, updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: ListOpenOutDraftsByUploader :many
SELECT id, title, site_id, COALESCE(entered_amount::text, '')::text AS entered_amount, updated_at
FROM expenses.expenses
WHERE org_id = $1
  AND record_status = 'draft'
  AND type = 'out'
  AND uploader_subject = $2
ORDER BY updated_at DESC, id;

-- name: GetDraftForOffboardingHandover :one
SELECT record_status, type, uploader_subject
FROM expenses.expenses
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: UpdateDraftUploaderSubject :exec
UPDATE expenses.expenses
SET uploader_subject = $3, updated_at = now()
WHERE org_id = $1 AND id = $2;
