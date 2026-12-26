-- Filtered payment-cheque list and count used by store_cheques.go. Optional
-- filters are NULL-gated so one static query covers every combination. Every
-- query is scoped by org_id. The site scope is passed as a CSV array and is
-- restrictive only when restrict_sites is true; an empty CSV then matches no
-- cheque. Statuses are passed as a CSV array when set; matching counterparty
-- party IDs (resolved through PartyReader) are passed as a CSV array for search.

-- name: CountPaymentCheques :one
SELECT count(*)
FROM expenses.cheques ch
LEFT JOIN expenses.accounts ma ON ma.org_id = ch.org_id AND ma.id = ch.money_account_id
WHERE ch.org_id = sqlc.arg(org_id)
  AND ch.purpose = 'payment'
  AND (sqlc.narg(direction)::text IS NULL OR ch.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(statuses_csv)::text IS NULL OR ch.status = ANY(string_to_array(sqlc.narg(statuses_csv)::text, ',')))
  AND (NOT sqlc.arg(exclude_blank)::boolean OR NOT (ch.status = 'drafted' AND ch.amount_minor_units = 0 AND ch.payee_party_id IS NULL))
  AND (sqlc.narg(cheque_book_id)::uuid IS NULL OR ch.cheque_book_id = sqlc.narg(cheque_book_id)::uuid)
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR ch.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR COALESCE(ch.site_id, ma.site_id) = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(due_from)::text IS NULL OR ch.due_date >= sqlc.narg(due_from)::text::date)
  AND (sqlc.narg(due_to)::text IS NULL OR ch.due_date <= sqlc.narg(due_to)::text::date)
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(ch.serial) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.sayad_id, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(ch.bank_code) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.branch, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.note, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.bounce_reason, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.follow_up_note, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.label, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.holder_name, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.bank_name, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR ch.drawer_party_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(matching_party_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
    OR ch.payee_party_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(matching_party_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
  ))
  AND (NOT sqlc.arg(restrict_sites)::boolean OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]));

-- name: ListPaymentCheques :many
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
  AND (sqlc.narg(direction)::text IS NULL OR ch.direction = sqlc.narg(direction)::text)
  AND (sqlc.narg(statuses_csv)::text IS NULL OR ch.status = ANY(string_to_array(sqlc.narg(statuses_csv)::text, ',')))
  AND (NOT sqlc.arg(exclude_blank)::boolean OR NOT (ch.status = 'drafted' AND ch.amount_minor_units = 0 AND ch.payee_party_id IS NULL))
  AND (sqlc.narg(cheque_book_id)::uuid IS NULL OR ch.cheque_book_id = sqlc.narg(cheque_book_id)::uuid)
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR ch.money_account_id = sqlc.narg(money_account_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR COALESCE(ch.site_id, ma.site_id) = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(due_from)::text IS NULL OR ch.due_date >= sqlc.narg(due_from)::text::date)
  AND (sqlc.narg(due_to)::text IS NULL OR ch.due_date <= sqlc.narg(due_to)::text::date)
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(ch.serial) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.sayad_id, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(ch.bank_code) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.branch, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.note, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.bounce_reason, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ch.follow_up_note, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.label, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.holder_name, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(COALESCE(ma.bank_name, '')) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR ch.drawer_party_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(matching_party_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
    OR ch.payee_party_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(matching_party_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
  ))
  AND (NOT sqlc.arg(restrict_sites)::boolean OR COALESCE(ch.site_id, ma.site_id) = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
ORDER BY
  CASE WHEN sqlc.arg(ranked)::boolean THEN
    CASE WHEN search_norm(ch.serial) LIKE search_norm(sqlc.narg(search)::text) || '%'
      OR search_norm(COALESCE(ch.sayad_id, '')) LIKE search_norm(sqlc.narg(search)::text) || '%'
      THEN 0
      ELSE 1
    END
  ELSE 0 END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_asc' THEN ch.due_date END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_asc' THEN ch.created_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_desc' THEN ch.due_date END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_desc' THEN ch.created_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_desc' THEN ch.amount_minor_units END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_asc' THEN ch.amount_minor_units END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'newest' THEN ch.created_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'oldest' THEN ch.created_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text IN ('due_desc', 'amount_desc', 'newest') THEN ch.id END DESC,
  CASE WHEN sqlc.arg(sort_key)::text IN ('due_asc', 'amount_asc', 'oldest') THEN ch.id END ASC
LIMIT sqlc.arg(page_size)::bigint OFFSET sqlc.arg(page_offset)::bigint;
