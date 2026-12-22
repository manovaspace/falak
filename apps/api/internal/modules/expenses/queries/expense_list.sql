-- Expense list and count used by store_postgres.go. Every filter is an optional
-- parameter: a NULL narg or a false flag leaves the rows unchanged. The search
-- predicate and rank, the derived status, the payroll exclusion and the site
-- scope match the rules the list handler applied before these queries existed.
-- Keep the WHERE clauses of the two queries identical.

-- name: CountExpenseList :one
WITH RECURSIVE cat_tree(id) AS (
  SELECT cat.id FROM expenses.expense_categories cat
  WHERE cat.org_id = sqlc.arg(org_id)::uuid AND cat.id = sqlc.narg(category_id)::uuid
  UNION ALL
  SELECT cat.id FROM expenses.expense_categories cat
  JOIN cat_tree ct ON cat.parent_id = ct.id
  WHERE cat.org_id = sqlc.arg(org_id)::uuid
)
SELECT count(*)
FROM expenses.expenses r
JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id = pa.org_id AND p.id = pa.payment_id
  WHERE pa.org_id = r.org_id AND pa.entry_id = r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR EXISTS (
        SELECT 1 FROM expenses.cheques ch
        WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
          AND (
            (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
            OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
          )
      )
    )
) pay_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(pay_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) pay
WHERE r.org_id = sqlc.arg(org_id)::uuid
  AND r.record_status = 'posted'
  AND r.type = 'out'
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
    OR search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
    OR (search_norm(r.title) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.title), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.notes) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.notes), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND ((search_norm(att_q.original_filename) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.original_filename), search_norm(sqlc.narg(search)::text)) > 0.3) OR (search_norm(att_q.caption) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.caption), search_norm(sqlc.narg(search)::text)) > 0.3)))
  ))
  AND (sqlc.narg(status)::text IS NULL OR CASE
    WHEN sqlc.narg(status)::text = 'overdue' THEN (r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    ELSE (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = sqlc.narg(status)::text
  END)
  AND (sqlc.narg(category_id)::uuid IS NULL OR r.category_id IN (SELECT id FROM cat_tree))
  AND (sqlc.narg(account_id)::uuid IS NULL OR r.account_id = sqlc.narg(account_id)::uuid)
  AND (sqlc.narg(provider_id)::uuid IS NULL OR COALESCE(r.counterparty_party_id, r.provider_id) = sqlc.narg(provider_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR r.site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(purchase_from)::timestamptz IS NULL OR r.purchase_at >= sqlc.narg(purchase_from)::timestamptz)
  AND (sqlc.narg(purchase_to)::timestamptz IS NULL OR r.purchase_at < sqlc.narg(purchase_to)::timestamptz)
  AND (NOT sqlc.arg(hide_payroll)::boolean OR NOT (
    lower(btrim(COALESCE(r.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (jsonb_exists(COALESCE(r.extras, '{}'::jsonb), 'payroll_run_id') AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  ))
  AND (NOT sqlc.arg(restrict_sites)::boolean
    OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[])
    OR (sqlc.arg(own_active)::boolean AND r.uploader_subject = sqlc.arg(own_subject)::text
        AND (sqlc.arg(own_all_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[]))));

-- name: ListExpenseList :many
WITH RECURSIVE cat_tree(id) AS (
  SELECT cat.id FROM expenses.expense_categories cat
  WHERE cat.org_id = sqlc.arg(org_id)::uuid AND cat.id = sqlc.narg(category_id)::uuid
  UNION ALL
  SELECT cat.id FROM expenses.expense_categories cat
  JOIN cat_tree ct ON cat.parent_id = ct.id
  WHERE cat.org_id = sqlc.arg(org_id)::uuid
)
SELECT r.id, r.title, r.category_id, c.name_fa, c.name_en, r.currency_code, r.denomination_code,
  COALESCE(r.entered_amount::text, '')::text AS entered_amount,
  COALESCE(r.amount_minor_units::text, '')::text AS amount_minor_units,
  COALESCE(r.quantity::text, '')::text AS quantity, r.quantity_unit, r.notes, r.purchase_at, r.uploader_subject,
  first_att.original_filename AS first_filename, first_att.media_type AS first_media_type,
  first_att.size_bytes AS first_size_bytes,
  r.created_at, COALESCE(r.due_on::text, '')::text AS due_on,
  COALESCE(pay.paid, 0)::text AS paid_minor_units, r.extras,
  r.account_id,
  COALESCE((CASE WHEN NULLIF(btrim(pa.holder_name), '') IS NOT NULL AND NULLIF(btrim(pa.bank_name), '') IS NOT NULL THEN pa.holder_name || ' — ' || pa.bank_name ELSE NULLIF(btrim(pa.label), '') END)::text, '')::text AS account_name,
  r.provider_id, rc.name AS provider_name, r.version, r.record_status,
  r.site_id, r.voided_at, r.voided_by_subject, r.void_reason,
  att.attachment_count, att.has_receipt::boolean AS has_receipt,
  COALESCE(r.source_module, '') AS source_module,
  r.payable_reduction_minor_units::text AS payable_reduction_minor_units
FROM expenses.expenses r
JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.providers rc ON rc.org_id = r.org_id AND rc.id = COALESCE(r.counterparty_party_id, r.provider_id)
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa2.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations pa2
  JOIN expenses.payments p ON p.org_id = pa2.org_id AND p.id = pa2.payment_id
  WHERE pa2.org_id = r.org_id AND pa2.entry_id = r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR EXISTS (
        SELECT 1 FROM expenses.cheques ch
        WHERE ch.org_id = p.org_id AND ch.id = p.cheque_id
          AND (
            (p.direction = 'out' AND ((ch.direction = 'issued' AND ch.status IN ('delivered', 'cleared')) OR (ch.direction = 'received' AND ch.status = 'transferred')))
            OR (p.direction = 'in' AND ch.direction = 'received' AND ch.status IN ('received', 'confirmed', 'deposited', 'cleared', 'transferred'))
          )
      )
    )
) pay_raw ON TRUE
CROSS JOIN LATERAL (
  SELECT (COALESCE(pay_raw.paid, 0) + COALESCE((
    SELECT SUM(ca.amount_minor_units)
    FROM expenses.credit_allocations ca
    WHERE ca.org_id = r.org_id AND (ca.target_entry_id = r.id OR ca.credit_entry_id = r.id)
  ), 0)) AS paid
) pay
LEFT JOIN LATERAL (
  SELECT COUNT(*)::int AS attachment_count, COALESCE(BOOL_OR(a.kind = 'receipt'), false) AS has_receipt
  FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN expenses.attachments first_att ON first_att.org_id = r.org_id AND first_att.id = (
  SELECT a.id
  FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
)
WHERE r.org_id = sqlc.arg(org_id)::uuid
  AND r.record_status = 'posted'
  AND r.type = 'out'
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
    OR search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
    OR (search_norm(r.title) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.title), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.notes) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.notes), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND ((search_norm(att_q.original_filename) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.original_filename), search_norm(sqlc.narg(search)::text)) > 0.3) OR (search_norm(att_q.caption) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.caption), search_norm(sqlc.narg(search)::text)) > 0.3)))
  ))
  AND (sqlc.narg(status)::text IS NULL OR CASE
    WHEN sqlc.narg(status)::text = 'overdue' THEN (r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    ELSE (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = sqlc.narg(status)::text
  END)
  AND (sqlc.narg(category_id)::uuid IS NULL OR r.category_id IN (SELECT id FROM cat_tree))
  AND (sqlc.narg(account_id)::uuid IS NULL OR r.account_id = sqlc.narg(account_id)::uuid)
  AND (sqlc.narg(provider_id)::uuid IS NULL OR COALESCE(r.counterparty_party_id, r.provider_id) = sqlc.narg(provider_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR r.site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(purchase_from)::timestamptz IS NULL OR r.purchase_at >= sqlc.narg(purchase_from)::timestamptz)
  AND (sqlc.narg(purchase_to)::timestamptz IS NULL OR r.purchase_at < sqlc.narg(purchase_to)::timestamptz)
  AND (NOT sqlc.arg(hide_payroll)::boolean OR NOT (
    lower(btrim(COALESCE(r.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (jsonb_exists(COALESCE(r.extras, '{}'::jsonb), 'payroll_run_id') AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  ))
  AND (NOT sqlc.arg(restrict_sites)::boolean
    OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[])
    OR (sqlc.arg(own_active)::boolean AND r.uploader_subject = sqlc.arg(own_subject)::text
        AND (sqlc.arg(own_all_sites)::boolean OR r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_sites_csv)::text, ''), ',')::uuid[]))))
-- The sort key picks one ORDER BY column per sort; every other column is NULL
-- for that sort and so never decides the order. The search rank leads the
-- order only for the time sorts, exactly as the ranked flag did before.
ORDER BY
  CASE WHEN sqlc.narg(search)::text IS NOT NULL AND sqlc.arg(sort_key)::text IN ('newest', 'oldest')
    THEN CASE WHEN search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%' OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%')) THEN 0
      WHEN search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%')) THEN 1
      ELSE 2 END
    ELSE 0 END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'newest' THEN r.purchase_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'oldest' THEN r.purchase_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'newest' THEN r.created_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'oldest' THEN r.created_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_desc' THEN r.amount_minor_units END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_asc' THEN r.amount_minor_units END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'remaining_desc' THEN (r.amount_minor_units - r.payable_reduction_minor_units - pay.paid) END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_asc' THEN r.due_on END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort_key)::text IN ('newest', 'amount_desc', 'remaining_desc') THEN r.id END DESC,
  CASE WHEN sqlc.arg(sort_key)::text IN ('oldest', 'amount_asc', 'due_asc') THEN r.id END ASC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;
