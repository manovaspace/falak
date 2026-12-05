-- Every query is scoped by org_id. The store takes the organization from the
-- request context; handlers never pass it by hand.

-- name: CountExpenseRevisions :one
SELECT count(*)
FROM expenses.expense_revisions
WHERE org_id=$1 AND expense_id=$2;

-- name: ListExpenseRevisions :many
SELECT revision,parent_revision,restored_from,action,actor_subject,created_at,changes,COALESCE(details::text,'')::text AS details
FROM expenses.expense_revisions
WHERE org_id=sqlc.arg(org_id) AND expense_id=sqlc.arg(expense_id)
ORDER BY revision DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetExpenseRevision :one
SELECT revision,parent_revision,restored_from,action,actor_subject,created_at,changes,COALESCE(details::text,'')::text AS details,snapshot
FROM expenses.expense_revisions
WHERE org_id=$1 AND expense_id=$2 AND revision=$3;

-- name: GetExpenseBaseline :one
SELECT uploader_subject,created_at
FROM expenses.expenses
WHERE org_id=$1 AND id=$2 AND record_status IN ('posted','void');
