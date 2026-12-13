-- name: CreateWizardDraft :execrows
INSERT INTO expenses.expenses(id,org_id,type,record_status,currency_code,denomination_code,uploader_subject,wizard_state,draft_revision,wizard_creation_hash)
VALUES(sqlc.arg(id),sqlc.arg(org_id),'out','draft','IRR','toman',sqlc.arg(actor),sqlc.arg(wizard_state),1,sqlc.arg(request_hash))
ON CONFLICT DO NOTHING;

-- name: GetWizardDraft :one
SELECT id,record_status,uploader_subject,wizard_state,draft_revision,wizard_creation_hash,wizard_discarded_at
FROM expenses.expenses WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id) AND wizard_state IS NOT NULL;

-- name: LockWizardDraft :one
SELECT id,record_status,uploader_subject,wizard_state,draft_revision,wizard_creation_hash,wizard_discarded_at
FROM expenses.expenses WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id) AND wizard_state IS NOT NULL FOR UPDATE;

-- name: SaveWizardDraft :exec
UPDATE expenses.expenses SET wizard_state=sqlc.arg(wizard_state),draft_revision=draft_revision+1,updated_at=now()
WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id);

-- name: BumpWizardRevision :one
UPDATE expenses.expenses SET draft_revision=draft_revision+1,updated_at=now()
WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id) RETURNING draft_revision;

-- name: GetWizardOperation :one
SELECT actor,request_hash,result_revision,operation_kind FROM expenses.wizard_operations
WHERE org_id=sqlc.arg(org_id) AND draft_id=sqlc.arg(draft_id) AND operation_id=sqlc.arg(operation_id);

-- name: InsertWizardOperation :exec
INSERT INTO expenses.wizard_operations(org_id,draft_id,operation_id,actor,request_hash,result_revision,operation_kind)
VALUES(sqlc.arg(org_id),sqlc.arg(draft_id),sqlc.arg(operation_id),sqlc.arg(actor),sqlc.arg(request_hash),sqlc.arg(result_revision),sqlc.arg(operation_kind));

-- name: ListWizardDraftIDs :many
SELECT id FROM expenses.expenses WHERE org_id=sqlc.arg(org_id) AND uploader_subject=sqlc.arg(actor)
AND record_status='draft' AND wizard_state IS NOT NULL AND wizard_discarded_at IS NULL
AND (sqlc.arg(entry_type)::text='' OR wizard_state->>'entryType'=sqlc.arg(entry_type)::text)
ORDER BY updated_at DESC LIMIT 100;

-- name: GetWizardUpload :one
SELECT wizard_upload_hash,removed_at,object_key FROM expenses.attachments
WHERE org_id=sqlc.arg(org_id) AND owner_type='entry' AND owner_id=sqlc.arg(owner_id) AND id=sqlc.arg(id);

-- name: SetWizardUploadHash :exec
UPDATE expenses.attachments SET wizard_upload_hash=sqlc.arg(request_hash)
WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id);

-- name: PromoteWizardEntry :exec
UPDATE expenses.expenses SET type=sqlc.arg(type),record_status='posted',posted_at=now(),
 title=sqlc.narg(title),category_id=sqlc.narg(category_id),entered_amount=sqlc.arg(entered_amount),amount_minor_units=sqlc.arg(amount_minor_units),
 notes=sqlc.narg(notes),reference_no=sqlc.narg(reference_no),purchase_at=sqlc.arg(purchase_at),period_from=sqlc.narg(period_from),period_to=sqlc.narg(period_to),due_on=sqlc.narg(due_on),
 account_id=sqlc.narg(account_id),to_money_account_id=sqlc.narg(to_money_account_id),provider_id=sqlc.narg(provider_id),counterparty_party_id=sqlc.narg(counterparty_party_id),person_party_id=sqlc.narg(person_party_id),site_id=sqlc.narg(site_id),updated_at=now()
WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id);

-- name: DiscardWizardDraft :exec
UPDATE expenses.expenses SET wizard_discarded_at=now(),updated_at=now() WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id);

-- name: SetWizardState :exec
UPDATE expenses.expenses SET wizard_state=sqlc.arg(wizard_state),updated_at=now() WHERE org_id=sqlc.arg(org_id) AND id=sqlc.arg(id);
