-- name: ListShortBalanceChequeCandidates :many
-- Reminder input: issued payment cheques delivered with a money account, due on
-- or before the window end. Optional site filter and site restriction use the
-- cheque list rule (cheque site, falling back to the account site). The columns
-- and order match ListChequesForCalendarRange, so rows convert with chequeFromByIDRow.
SELECT
  ch.id,
  ch.direction,
  ch.purpose,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END) AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date,
  ch.due_date,
  ch.sayad_registered_at,
  ch.sayad_confirmed_at,
  ch.status,
  ch.status_at,
  ch.replaces_cheque_id,
  ch.bounce_reason,
  ch.bounced_on,
  ch.non_payment_certificate_attachment_id,
  ch.follow_up_note,
  ch.follow_up_on,
  ch.bank_fee_entry_id,
  ch.discrepancy_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND ch.direction = 'issued'
  AND ch.status = 'delivered'
  AND ch.money_account_id IS NOT NULL
  AND ch.due_date <= sqlc.arg(due_to)::text::date
  AND (NOT sqlc.arg(filter_site)::boolean OR COALESCE(ch.site_id, ma.site_id) = sqlc.arg(site_id)::uuid)
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
  )
ORDER BY ch.due_date ASC, ch.created_at ASC, ch.id ASC;

-- name: ListReceivedDueTodayCheques :many
-- Reminder input: received or confirmed payment cheques due on the Tehran day.
-- Filters and column order match ListShortBalanceChequeCandidates.
SELECT
  ch.id,
  ch.direction,
  ch.purpose,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END) AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date,
  ch.due_date,
  ch.sayad_registered_at,
  ch.sayad_confirmed_at,
  ch.status,
  ch.status_at,
  ch.replaces_cheque_id,
  ch.bounce_reason,
  ch.bounced_on,
  ch.non_payment_certificate_attachment_id,
  ch.follow_up_note,
  ch.follow_up_on,
  ch.bank_fee_entry_id,
  ch.discrepancy_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND ch.direction = 'received'
  AND ch.status IN ('received', 'confirmed')
  AND ch.due_date = sqlc.arg(due_on)::text::date
  AND (NOT sqlc.arg(filter_site)::boolean OR COALESCE(ch.site_id, ma.site_id) = sqlc.arg(site_id)::uuid)
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
  )
ORDER BY ch.due_date ASC, ch.created_at ASC, ch.id ASC;

-- name: ListUnregisteredSayadCheques :many
-- Reminder input: issued payment cheques delivered without a registered Sayad id.
-- Filters and column order match ListShortBalanceChequeCandidates.
SELECT
  ch.id,
  ch.direction,
  ch.purpose,
  ch.sayad_id,
  ch.serial,
  ch.bank_code,
  ch.branch,
  ch.cheque_book_id,
  ch.money_account_id,
  COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END) AS money_account_label,
  COALESCE(ch.site_id, ma.site_id) AS site_id,
  ch.drawer_party_id,
  ch.payee_party_id,
  ch.amount_minor_units,
  ch.currency,
  ch.issue_date,
  ch.due_date,
  ch.sayad_registered_at,
  ch.sayad_confirmed_at,
  ch.status,
  ch.status_at,
  ch.replaces_cheque_id,
  ch.bounce_reason,
  ch.bounced_on,
  ch.non_payment_certificate_attachment_id,
  ch.follow_up_note,
  ch.follow_up_on,
  ch.bank_fee_entry_id,
  ch.discrepancy_id,
  ch.note,
  ch.extras,
  ch.version,
  ch.created_by_subject,
  ch.created_at,
  ch.updated_at
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND ch.direction = 'issued'
  AND ch.status = 'delivered'
  AND (ch.sayad_id IS NULL OR ch.sayad_registered_at IS NULL)
  AND (NOT sqlc.arg(filter_site)::boolean OR COALESCE(ch.site_id, ma.site_id) = sqlc.arg(site_id)::uuid)
  AND (
    NOT sqlc.arg(restrict_sites)::boolean
    OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
  )
ORDER BY ch.due_date ASC, ch.created_at ASC, ch.id ASC;
