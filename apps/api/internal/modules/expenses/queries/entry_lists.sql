-- Entry list and count behind GET /entries (store_entries.go). Every optional
-- filter is a nullable parameter (NULL matches every row) or a boolean flag that
-- switches its clause on or off. The site scope is passed as CSV arrays and
-- applies only when restrict_sites is true; the own-records scope applies only
-- when own_subject is set. The derived payment status and the search rank are
-- CASE expressions, so one statement serves every filter combination.

-- name: CountEntryList :one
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
LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.accounts pta ON pta.org_id = r.org_id AND pta.id = r.to_money_account_id
LEFT JOIN expenses.providers rc ON rc.org_id = r.org_id AND rc.id = r.provider_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(alloc.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations alloc
  JOIN expenses.payments p ON p.org_id = alloc.org_id AND p.id = alloc.payment_id
  WHERE alloc.org_id = r.org_id AND alloc.entry_id = r.id AND p.voided_at IS NULL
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
  AND r.record_status IN ('posted', 'void')
  AND (NOT sqlc.arg(exclude_payroll)::boolean OR NOT (
    lower(btrim(COALESCE(r.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (jsonb_exists(COALESCE(r.extras, '{}'::jsonb), 'payroll_run_id') AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  ))
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.reference_no) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
    OR search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.reference_no) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
    OR (search_norm(r.title) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.title), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.notes) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.notes), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.reference_no) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.reference_no), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND ((search_norm(att_q.original_filename) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.original_filename), search_norm(sqlc.narg(search)::text)) > 0.3)
        OR (search_norm(att_q.caption) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.caption), search_norm(sqlc.narg(search)::text)) > 0.3)))
  ))
  AND (sqlc.narg(has_receipt)::boolean IS NULL OR EXISTS (
    SELECT 1 FROM expenses.attachments a WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL AND a.kind = 'receipt'
  ) = sqlc.narg(has_receipt)::boolean)
  AND (sqlc.narg(entry_type)::text IS NULL OR r.type = sqlc.narg(entry_type)::text)
  AND (sqlc.narg(nature)::text IS NULL OR c.nature = sqlc.narg(nature)::text)
  AND (sqlc.narg(payment_status)::text IS NULL OR (
    ('overdue' = ANY(string_to_array(sqlc.narg(payment_status)::text, ',')) AND r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    OR (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = ANY(string_to_array(sqlc.narg(payment_status)::text, ','))
  ))
  AND (sqlc.narg(derived_status)::text IS NULL OR CASE WHEN sqlc.narg(derived_status)::text = 'overdue'
    THEN (r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    ELSE (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = sqlc.narg(derived_status)::text
  END)
  AND (NOT sqlc.arg(default_posted)::boolean OR r.record_status = 'posted')
  AND (sqlc.narg(record_status)::text IS NULL OR r.record_status = sqlc.narg(record_status)::text)
  AND (sqlc.narg(category_id)::uuid IS NULL OR r.category_id IN (SELECT id FROM cat_tree))
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR r.account_id = sqlc.narg(money_account_id)::uuid
    OR r.to_money_account_id = sqlc.narg(money_account_id)::uuid
    OR EXISTS (
      SELECT 1 FROM expenses.payment_allocations alloc_acc
      JOIN expenses.payments pay_acc ON pay_acc.org_id = alloc_acc.org_id AND pay_acc.id = alloc_acc.payment_id
      WHERE alloc_acc.org_id = r.org_id AND alloc_acc.entry_id = r.id AND pay_acc.voided_at IS NULL AND pay_acc.money_account_id = sqlc.narg(money_account_id)::uuid
    ))
  AND (sqlc.narg(counterparty_party_id)::uuid IS NULL OR r.counterparty_party_id = sqlc.narg(counterparty_party_id)::uuid)
  AND (sqlc.narg(provider_id)::uuid IS NULL OR COALESCE(r.counterparty_party_id, r.provider_id) = sqlc.narg(provider_id)::uuid)
  AND (sqlc.narg(person_party_id)::uuid IS NULL OR r.person_party_id = sqlc.narg(person_party_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR r.site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(source_module)::text IS NULL OR r.source_module = sqlc.narg(source_module)::text)
  AND (NOT sqlc.arg(filter_party_role)::boolean OR COALESCE(r.counterparty_party_id, r.person_party_id) = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(party_role_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
  AND (sqlc.narg(purchased_from)::timestamptz IS NULL OR r.purchase_at >= sqlc.narg(purchased_from)::timestamptz)
  AND (sqlc.narg(purchased_before)::timestamptz IS NULL OR r.purchase_at < sqlc.narg(purchased_before)::timestamptz)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR (
    (r.type <> 'transfer' AND r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
    OR (r.type = 'transfer' AND pa.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
      AND pta.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
    OR (sqlc.narg(own_subject)::text IS NOT NULL AND sqlc.arg(own_all_sites)::boolean AND r.uploader_subject = sqlc.narg(own_subject)::text)
    OR (sqlc.narg(own_subject)::text IS NOT NULL AND NOT sqlc.arg(own_all_sites)::boolean AND (
      (r.type <> 'transfer' AND r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])) AND r.uploader_subject = sqlc.narg(own_subject)::text)
      OR (r.type = 'transfer' AND pa.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
        AND pta.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
        AND r.uploader_subject = sqlc.narg(own_subject)::text)
    ))
  ));

-- name: ListEntryList :many
-- The select list mirrors GetEntry (entries_helpers.sql): raw columns, with the
-- account labels, uuids and dates formatted in Go (entryFromListRow).
WITH RECURSIVE cat_tree(id) AS (
  SELECT cat.id FROM expenses.expense_categories cat
  WHERE cat.org_id = sqlc.arg(org_id)::uuid AND cat.id = sqlc.narg(category_id)::uuid
  UNION ALL
  SELECT cat.id FROM expenses.expense_categories cat
  JOIN cat_tree ct ON cat.parent_id = ct.id
  WHERE cat.org_id = sqlc.arg(org_id)::uuid
)
SELECT r.id, r.type, r.adjustment_direction, r.title,
  r.category_id, c.name_fa, c.name_en, c.nature,
  r.currency_code, r.denomination_code, r.entered_amount, r.amount_minor_units,
  r.quantity, r.quantity_unit, r.notes, r.reference_no, r.purchase_at, r.period_from, r.period_to,
  r.due_on, COALESCE(pay.paid, 0)::text AS amount_paid_minor_units, r.extras,
  r.account_id, pa.label AS account_label, pa.holder_name AS account_holder_name, pa.bank_name AS account_bank_name,
  r.to_money_account_id, pta.label AS to_account_label, pta.holder_name AS to_account_holder_name, pta.bank_name AS to_account_bank_name,
  r.provider_id, rc.name AS provider_name, r.counterparty_party_id, r.person_party_id,
  r.version, r.record_status, r.site_id, r.source_module, r.source_type, r.source_id, r.source_version,
  r.uploader_subject, first_att.original_filename AS first_filename, first_att.media_type AS first_media_type,
  first_att.size_bytes AS first_size_bytes, r.created_at,
  r.voided_at, r.voided_by_subject, r.void_reason, pa.site_id AS from_account_site_id, pta.site_id AS to_account_site_id,
  att.attachment_count,
  EXISTS (SELECT 1 FROM expenses.attachments ra WHERE ra.org_id = r.org_id AND ra.owner_type = 'entry' AND ra.owner_id = r.id AND ra.removed_at IS NULL AND ra.kind = 'receipt') AS has_receipt,
  r.payable_reduction_minor_units
FROM expenses.expenses r
LEFT JOIN expenses.expense_categories c ON c.org_id = r.org_id AND c.id = r.category_id
LEFT JOIN expenses.accounts pa ON pa.org_id = r.org_id AND pa.id = r.account_id
LEFT JOIN expenses.accounts pta ON pta.org_id = r.org_id AND pta.id = r.to_money_account_id
LEFT JOIN expenses.providers rc ON rc.org_id = r.org_id AND rc.id = r.provider_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(alloc.amount_minor_units), 0) AS paid
  FROM expenses.payment_allocations alloc
  JOIN expenses.payments p ON p.org_id = alloc.org_id AND p.id = alloc.payment_id
  WHERE alloc.org_id = r.org_id AND alloc.entry_id = r.id AND p.voided_at IS NULL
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
  SELECT COUNT(*)::int AS attachment_count
  FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
) att ON TRUE
LEFT JOIN expenses.attachments first_att ON first_att.org_id = r.org_id AND first_att.id = (
  SELECT a.id FROM expenses.attachments a
  WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL
  ORDER BY a.position ASC, a.created_at ASC, a.id ASC
  LIMIT 1
)
WHERE r.org_id = sqlc.arg(org_id)::uuid
  AND r.record_status IN ('posted', 'void')
  AND (NOT sqlc.arg(exclude_payroll)::boolean OR NOT (
    lower(btrim(COALESCE(r.source_module, ''))) = 'people'
    OR (COALESCE(jsonb_typeof(COALESCE(r.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(r.extras->>'source_module', ''))) = 'people')
    OR COALESCE(COALESCE(r.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
    OR (jsonb_exists(COALESCE(r.extras, '{}'::jsonb), 'payroll_run_id') AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  ))
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.reference_no) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
    OR search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.reference_no) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
    OR (search_norm(r.title) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.title), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.notes) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.notes), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.reference_no) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.reference_no), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
      AND ((search_norm(att_q.original_filename) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.original_filename), search_norm(sqlc.narg(search)::text)) > 0.3)
        OR (search_norm(att_q.caption) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.caption), search_norm(sqlc.narg(search)::text)) > 0.3)))
  ))
  AND (sqlc.narg(has_receipt)::boolean IS NULL OR EXISTS (
    SELECT 1 FROM expenses.attachments a WHERE a.org_id = r.org_id AND a.owner_type = 'entry' AND a.owner_id = r.id AND a.removed_at IS NULL AND a.kind = 'receipt'
  ) = sqlc.narg(has_receipt)::boolean)
  AND (sqlc.narg(entry_type)::text IS NULL OR r.type = sqlc.narg(entry_type)::text)
  AND (sqlc.narg(nature)::text IS NULL OR c.nature = sqlc.narg(nature)::text)
  AND (sqlc.narg(payment_status)::text IS NULL OR (
    ('overdue' = ANY(string_to_array(sqlc.narg(payment_status)::text, ',')) AND r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    OR (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = ANY(string_to_array(sqlc.narg(payment_status)::text, ','))
  ))
  AND (sqlc.narg(derived_status)::text IS NULL OR CASE WHEN sqlc.narg(derived_status)::text = 'overdue'
    THEN (r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))
    ELSE (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = sqlc.narg(derived_status)::text
  END)
  AND (NOT sqlc.arg(default_posted)::boolean OR r.record_status = 'posted')
  AND (sqlc.narg(record_status)::text IS NULL OR r.record_status = sqlc.narg(record_status)::text)
  AND (sqlc.narg(category_id)::uuid IS NULL OR r.category_id IN (SELECT id FROM cat_tree))
  AND (sqlc.narg(money_account_id)::uuid IS NULL OR r.account_id = sqlc.narg(money_account_id)::uuid
    OR r.to_money_account_id = sqlc.narg(money_account_id)::uuid
    OR EXISTS (
      SELECT 1 FROM expenses.payment_allocations alloc_acc
      JOIN expenses.payments pay_acc ON pay_acc.org_id = alloc_acc.org_id AND pay_acc.id = alloc_acc.payment_id
      WHERE alloc_acc.org_id = r.org_id AND alloc_acc.entry_id = r.id AND pay_acc.voided_at IS NULL AND pay_acc.money_account_id = sqlc.narg(money_account_id)::uuid
    ))
  AND (sqlc.narg(counterparty_party_id)::uuid IS NULL OR r.counterparty_party_id = sqlc.narg(counterparty_party_id)::uuid)
  AND (sqlc.narg(provider_id)::uuid IS NULL OR COALESCE(r.counterparty_party_id, r.provider_id) = sqlc.narg(provider_id)::uuid)
  AND (sqlc.narg(person_party_id)::uuid IS NULL OR r.person_party_id = sqlc.narg(person_party_id)::uuid)
  AND (sqlc.narg(site_id)::uuid IS NULL OR r.site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(source_module)::text IS NULL OR r.source_module = sqlc.narg(source_module)::text)
  AND (NOT sqlc.arg(filter_party_role)::boolean OR COALESCE(r.counterparty_party_id, r.person_party_id) = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(party_role_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
  AND (sqlc.narg(purchased_from)::timestamptz IS NULL OR r.purchase_at >= sqlc.narg(purchased_from)::timestamptz)
  AND (sqlc.narg(purchased_before)::timestamptz IS NULL OR r.purchase_at < sqlc.narg(purchased_before)::timestamptz)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR (
    (r.type <> 'transfer' AND r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
    OR (r.type = 'transfer' AND pa.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
      AND pta.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])))
    OR (sqlc.narg(own_subject)::text IS NOT NULL AND sqlc.arg(own_all_sites)::boolean AND r.uploader_subject = sqlc.narg(own_subject)::text)
    OR (sqlc.narg(own_subject)::text IS NOT NULL AND NOT sqlc.arg(own_all_sites)::boolean AND (
      (r.type <> 'transfer' AND r.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[])) AND r.uploader_subject = sqlc.narg(own_subject)::text)
      OR (r.type = 'transfer' AND pa.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
        AND pta.site_id = ANY(COALESCE(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[], '{}'::uuid[]))
        AND r.uploader_subject = sqlc.narg(own_subject)::text)
    ))
  ))
ORDER BY
  CASE WHEN sqlc.arg(ranked)::boolean THEN
    CASE WHEN search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
      OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
      OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
        AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
      THEN 0
      WHEN search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
      OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
      OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id = r.org_id AND att_q.owner_type = 'entry' AND att_q.owner_id = r.id AND att_q.removed_at IS NULL
        AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
      THEN 1
      ELSE 2
    END
  ELSE 0 END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'newest' THEN r.purchase_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'newest' THEN r.created_at END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'oldest' THEN r.purchase_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'oldest' THEN r.created_at END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_desc' THEN r.amount_minor_units END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'amount_asc' THEN r.amount_minor_units END ASC,
  CASE WHEN sqlc.arg(sort_key)::text = 'remaining_desc' THEN (r.amount_minor_units - r.payable_reduction_minor_units - pay.paid) END DESC,
  CASE WHEN sqlc.arg(sort_key)::text = 'due_asc' THEN r.due_on END ASC NULLS LAST,
  CASE WHEN sqlc.arg(sort_key)::text IN ('newest', 'amount_desc', 'remaining_desc') THEN r.id END DESC,
  CASE WHEN sqlc.arg(sort_key)::text IN ('oldest', 'amount_asc', 'due_asc') THEN r.id END ASC
LIMIT sqlc.arg(page_size)::bigint OFFSET sqlc.arg(page_offset)::bigint;
