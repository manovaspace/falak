-- Static cheque lifecycle writes used by store_cheques.go: create, status
-- transition, bounce side effects, follow-up and the bank fee entry. Every
-- query is scoped by org_id. Reads, FOR UPDATE locks and dynamic lists stay
-- in store_cheques.go.

-- name: InsertChequeRecord :exec
INSERT INTO expenses.cheques (
  id, org_id, direction, purpose, sayad_id, serial, bank_code, branch,
  cheque_book_id, money_account_id, drawer_party_id, payee_party_id,
  amount_minor_units, currency, issue_date, due_date,
  status, status_at, replaces_cheque_id, note, extras, created_by_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(direction), sqlc.arg(purpose), sqlc.narg(sayad_id), sqlc.arg(serial), sqlc.arg(bank_code), sqlc.narg(branch),
  sqlc.narg(cheque_book_id), sqlc.narg(money_account_id), sqlc.narg(drawer_party_id), sqlc.narg(payee_party_id),
  sqlc.arg(amount_minor_units), sqlc.arg(currency), sqlc.arg(issue_date)::text::date, sqlc.arg(due_date)::text::date,
  sqlc.arg(status), sqlc.arg(status_at), sqlc.narg(replaces_cheque_id), sqlc.narg(note), sqlc.arg(extras)::text::jsonb, sqlc.arg(created_by_subject)
);

-- name: InsertChequeEvent :exec
INSERT INTO expenses.cheque_events (
  org_id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
  party_id, money_account_id, amount_minor_units, note
) VALUES (
  sqlc.arg(org_id), sqlc.arg(cheque_id), sqlc.arg(kind), sqlc.arg(occurred_at), sqlc.arg(actor_subject), sqlc.narg(from_status), sqlc.arg(to_status),
  sqlc.narg(party_id), sqlc.narg(money_account_id), sqlc.narg(amount_minor_units), sqlc.narg(note)
);

-- name: UpdateChequeStatus :exec
UPDATE expenses.cheques
SET status = sqlc.arg(status), status_at = sqlc.arg(status_at), version = version + 1, updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: UpdateChequeTransitionFields :exec
UPDATE expenses.cheques
SET status = sqlc.arg(status),
    status_at = sqlc.arg(status_at),
    sayad_id = sqlc.narg(sayad_id),
    sayad_registered_at = sqlc.narg(sayad_registered_at),
    sayad_confirmed_at = sqlc.narg(sayad_confirmed_at),
    money_account_id = sqlc.narg(money_account_id),
    version = version + 1,
    updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: SetChequeBounceFields :exec
UPDATE expenses.cheques
SET bounce_reason = sqlc.narg(bounce_reason),
    bounced_on = sqlc.arg(bounced_on)::text::date,
    non_payment_certificate_attachment_id = COALESCE(sqlc.narg(certificate_attachment_id), non_payment_certificate_attachment_id),
    follow_up_note = COALESCE(sqlc.narg(follow_up_note), follow_up_note),
    follow_up_on = COALESCE(sqlc.narg(follow_up_on)::text::date, follow_up_on),
    bank_fee_entry_id = COALESCE(sqlc.narg(bank_fee_entry_id), bank_fee_entry_id),
    discrepancy_id = COALESCE(sqlc.narg(discrepancy_id), discrepancy_id)
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: SetChequeFollowUp :exec
UPDATE expenses.cheques
SET follow_up_note = sqlc.narg(follow_up_note),
    follow_up_on = sqlc.narg(follow_up_on)::text::date,
    non_payment_certificate_attachment_id = sqlc.narg(certificate_attachment_id),
    version = version + 1,
    updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: UpdateChequeDraft :exec
UPDATE expenses.cheques
SET amount_minor_units = sqlc.arg(amount_minor_units),
    issue_date = sqlc.arg(issue_date)::text::date,
    due_date = sqlc.arg(due_date)::text::date,
    payee_party_id = sqlc.narg(payee_party_id),
    sayad_id = sqlc.narg(sayad_id),
    branch = sqlc.narg(branch),
    note = sqlc.narg(note),
    version = version + 1,
    updated_at = now()
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: VoidChequeLinkedPayment :exec
UPDATE expenses.payments
SET voided_at = now(), voided_by_subject = sqlc.arg(voided_by_subject), void_reason = sqlc.arg(void_reason)
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id) AND voided_at IS NULL;

-- name: InsertChequeBankFeeEntry :exec
INSERT INTO expenses.expenses (
  id, org_id, type, record_status, posted_at,
  title, notes, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, account_id, site_id, source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), 'out', 'posted', now(),
  sqlc.arg(title), sqlc.narg(notes), sqlc.arg(category_id), 'IRR', 'toman', sqlc.arg(entered_amount), sqlc.arg(amount_minor_units),
  sqlc.arg(purchase_at), sqlc.narg(account_id), sqlc.narg(site_id), 'finance', 'cheque', sqlc.arg(source_id), sqlc.arg(source_version),
  sqlc.arg(uploader_subject)
);
