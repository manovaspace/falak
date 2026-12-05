-- Reconciliation adjustment entries written inside the reconcile transaction.

-- name: InsertReconciliationAdjustmentExpense :exec
INSERT INTO expenses.expenses (
  id, org_id, type, adjustment_direction, record_status, posted_at,
  title, notes, currency_code, denomination_code, entered_amount, amount_minor_units,
  purchase_at, account_id, site_id, source_module, source_type, source_id, source_version,
  uploader_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), 'adjustment', sqlc.arg(adjustment_direction), 'posted', now(),
  sqlc.arg(title), sqlc.arg(notes), sqlc.arg(currency_code), 'toman', sqlc.arg(entered_amount), sqlc.arg(amount_minor_units),
  sqlc.arg(purchase_at), sqlc.arg(account_id), sqlc.arg(site_id), 'finance', 'reconciliation', sqlc.arg(source_id), 1,
  sqlc.arg(uploader_subject)
);
