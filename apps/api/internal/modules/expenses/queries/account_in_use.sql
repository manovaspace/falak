-- Money-account usage checks used before an account is changed or removed.

-- name: MoneyAccountUsedByExpenses :one
SELECT EXISTS(
  SELECT 1
  FROM expenses.expenses
  WHERE org_id = $1 AND (account_id = $2 OR to_money_account_id = $2)
);

-- name: MoneyAccountUsedByPayments :one
SELECT EXISTS(
  SELECT 1
  FROM expenses.payments
  WHERE org_id = $1 AND money_account_id = $2
);

-- name: MoneyAccountUsedByCheques :one
SELECT EXISTS(
  SELECT 1
  FROM expenses.cheques
  WHERE org_id = $1 AND money_account_id = $2
);
