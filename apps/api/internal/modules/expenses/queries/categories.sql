-- Expense category in-use checks, lookups and subtree maintenance.

-- name: ExpenseCategoryInUse :one
SELECT EXISTS(SELECT 1 FROM expenses.expenses e WHERE e.org_id=sqlc.arg(org_id)::uuid AND e.category_id=sqlc.arg(category_id)::uuid)
    OR EXISTS(SELECT 1 FROM expenses.expense_lines l WHERE l.org_id=sqlc.arg(org_id)::uuid AND l.category_id=sqlc.arg(category_id)::uuid);

-- name: ListExpenseCategoryIDsInUse :many
SELECT c.id
FROM expenses.expense_categories c
WHERE c.org_id = $1
  AND (
    EXISTS(SELECT 1 FROM expenses.expenses e WHERE e.org_id = $1 AND e.category_id = c.id)
    OR EXISTS(SELECT 1 FROM expenses.expense_lines l WHERE l.org_id = $1 AND l.category_id = c.id)
  );

-- name: ExpenseCategoryDescendantIDs :many
WITH RECURSIVE tree(id) AS (
    SELECT c.id FROM expenses.expense_categories c WHERE c.org_id=sqlc.arg(org_id)::uuid AND c.parent_id=sqlc.arg(category_id)::uuid
    UNION ALL
    SELECT c.id FROM expenses.expense_categories c JOIN tree t ON c.parent_id=t.id WHERE c.org_id=sqlc.arg(org_id)::uuid
)
SELECT id FROM tree;

-- name: ExpenseCategorySubtreeMaxRel :one
WITH RECURSIVE tree(id, rel) AS (
    SELECT c.id, 0::smallint FROM expenses.expense_categories c WHERE c.org_id=sqlc.arg(org_id)::uuid AND c.id=sqlc.arg(category_id)::uuid
    UNION ALL
    SELECT c.id, (t.rel + 1)::smallint FROM expenses.expense_categories c JOIN tree t ON c.parent_id=t.id WHERE c.org_id=sqlc.arg(org_id)::uuid
)
SELECT COALESCE(MAX(rel), 0)::smallint FROM tree;

-- name: ShiftExpenseCategoryDescendantDepths :exec
WITH RECURSIVE descendants(id) AS (
    SELECT c.id FROM expenses.expense_categories c WHERE c.org_id=sqlc.arg(org_id)::uuid AND c.parent_id=sqlc.arg(category_id)::uuid
    UNION ALL
    SELECT c.id FROM expenses.expense_categories c JOIN descendants d ON c.parent_id=d.id WHERE c.org_id=sqlc.arg(org_id)::uuid
)
UPDATE expenses.expense_categories u
SET depth = u.depth + CAST(sqlc.arg(depth_delta) AS smallint)
WHERE u.org_id=sqlc.arg(org_id)::uuid AND u.id IN (SELECT id FROM descendants);
