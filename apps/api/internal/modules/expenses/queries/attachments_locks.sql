-- Attachment owner locks and first-draft attachment replace.

-- name: LockChequeStatusForUpdate :one
SELECT status
FROM expenses.cheques
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: LockPaymentForAttachment :one
SELECT paid_at, voided_at, site_id
FROM expenses.payments
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: LockExpenseRecordStatusForUpdate :one
SELECT record_status
FROM expenses.expenses
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: DeleteFirstDraftAttachment :one
WITH first_att AS (
  SELECT a.id
  FROM expenses.attachments a
  WHERE a.org_id = $1
    AND a.owner_type = 'entry'
    AND a.owner_id = $2
    AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
)
DELETE FROM expenses.attachments a
USING first_att f
WHERE a.id = f.id
RETURNING a.object_key, a.size_bytes;
