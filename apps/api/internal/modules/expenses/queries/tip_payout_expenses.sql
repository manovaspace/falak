-- name: InsertExpenseTipPayoutEntry :exec
-- Tip payouts (manovaspace/falak#547). The type and the source are parameters, so one query
-- writes the out entry for each recipient and the in sale of a food payout.
INSERT INTO expenses.expenses (
  id, org_id, type, record_status, posted_at, title, category_id,
  currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, account_id, person_party_id, site_id,
  source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  $1, $2, $3, 'posted', now(), $4, $5,
  'IRR', 'toman', $6, $7,
  $8, $9, $10, $11,
  'sales', 'tip_payout', $12, 1,
  $13
);

-- name: InsertExpenseTipPayoutPayment :exec
INSERT INTO expenses.payments (
  id, org_id, direction, money_account_id, site_id,
  entered_amount, amount_minor_units, paid_at, method,
  reference, note, recorded_by_subject, request_hash
) VALUES (
  $1, $2, $3, $4, $5,
  $6, $7, $8, $9,
  NULL, $10, $11, $12
);
