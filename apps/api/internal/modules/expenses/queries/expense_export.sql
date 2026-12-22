-- Filtered expense CSV export, read in keyset batches by store_postgres.go. The
-- rows are the posted, outgoing expenses in the caller's organization, filtered by
-- the same list parameters as the expense list. Every optional filter is NULL- or
-- flag-gated, so one static query covers every combination. The site scope is a
-- CSV array and is restrictive only when restrict_sites is true. The search
-- pattern and the ledger status are passed already escaped and validated by the
-- HTTP layer. The batch is ordered by purchase_at DESC, id DESC and resumes after
-- the cursor (after_purchase_at, after_id), so no row repeats or is skipped.

-- name: ListExpensesForExport :many
WITH RECURSIVE cat_tree(id) AS (
  SELECT cat.id FROM expenses.expense_categories cat
  WHERE cat.org_id = sqlc.arg(org_id)::uuid AND cat.id = sqlc.narg(category_id)::uuid
  UNION ALL
  SELECT cat.id FROM expenses.expense_categories cat
  JOIN cat_tree ct ON cat.parent_id = ct.id
  WHERE cat.org_id = sqlc.arg(org_id)::uuid
)
SELECT r.id,COALESCE(r.title,'') AS title,c.name_en,r.currency_code,r.denomination_code,
  r.entered_amount::text AS entered_amount,r.amount_minor_units::text AS amount_minor_units,
  COALESCE(r.quantity::text,'')::text AS quantity,COALESCE(r.quantity_unit,'') AS quantity_unit,
  COALESCE(r.notes,'') AS notes,r.purchase_at,r.uploader_subject,
  COALESCE((
    SELECT a.original_filename FROM expenses.attachments a
    WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL
    ORDER BY a.position ASC, a.created_at ASC, a.id ASC LIMIT 1
  ),'')::text AS filename,
  COALESCE(r.due_on::text,'')::text AS due_on,
  COALESCE(pay.paid,0)::text AS paid_minor_units,
  COALESCE(r.source_module,'') AS source_module,
  r.extras,
  r.payable_reduction_minor_units::text AS payable_reduction_minor_units
FROM expenses.expenses r
JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(pa.amount_minor_units),0) AS paid
  FROM expenses.payment_allocations pa
  JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
  WHERE pa.org_id=r.org_id AND pa.entry_id=r.id AND p.voided_at IS NULL
    AND (
      p.cheque_id IS NULL
      OR EXISTS (
        SELECT 1 FROM expenses.cheques ch
        WHERE ch.org_id=p.org_id AND ch.id=p.cheque_id
          AND (
            (p.direction='out' AND ((ch.direction='issued' AND ch.status IN ('delivered','cleared')) OR (ch.direction='received' AND ch.status='transferred')))
            OR (p.direction='in' AND ch.direction='received' AND ch.status IN ('received','confirmed','deposited','cleared','transferred'))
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
WHERE r.org_id = sqlc.arg(org_id)
  AND r.record_status = 'posted'
  AND r.type = 'out'
  AND (sqlc.narg(search)::text IS NULL OR (
    search_norm(r.title) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id=r.org_id AND att_q.owner_type='entry' AND att_q.owner_id=r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE search_norm(sqlc.narg(search)::text) || '%'))
    OR search_norm(r.title) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR search_norm(r.notes) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id=r.org_id AND att_q.owner_type='entry' AND att_q.owner_id=r.id AND att_q.removed_at IS NULL AND (search_norm(att_q.original_filename) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%' OR search_norm(att_q.caption) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%'))
    OR (search_norm(r.title) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.title), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR (search_norm(r.notes) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(r.notes), search_norm(sqlc.narg(search)::text)) > 0.3)
    OR EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id=r.org_id AND att_q.owner_type='entry' AND att_q.owner_id=r.id AND att_q.removed_at IS NULL AND (
      (search_norm(att_q.original_filename) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.original_filename), search_norm(sqlc.narg(search)::text)) > 0.3)
      OR (search_norm(att_q.caption) % search_norm(sqlc.narg(search)::text) AND similarity(search_norm(att_q.caption), search_norm(sqlc.narg(search)::text)) > 0.3)))
  ))
  AND (sqlc.narg(ledger_status)::text IS NULL OR (CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = sqlc.narg(ledger_status)::text)
  AND (NOT sqlc.arg(overdue)::boolean OR (r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units)))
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
    OR (COALESCE(r.extras, '{}'::jsonb) ? 'payroll_run_id' AND r.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
  ))
  AND (NOT sqlc.arg(restrict_sites)::boolean OR (
    r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[])
    OR (
      sqlc.narg(owner_subject)::text IS NOT NULL
      AND CASE
        WHEN sqlc.arg(own_all_sites)::boolean THEN r.uploader_subject = sqlc.narg(owner_subject)::text
        ELSE r.site_id = ANY(string_to_array(NULLIF(sqlc.arg(own_site_ids_csv)::text, ''), ',')::uuid[]) AND r.uploader_subject = sqlc.narg(owner_subject)::text
      END
    )
  ))
  AND (sqlc.narg(after_purchase_at)::timestamptz IS NULL OR (r.purchase_at, r.id) < (sqlc.narg(after_purchase_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY r.purchase_at DESC, r.id DESC
LIMIT sqlc.arg(batch_size)::bigint;
