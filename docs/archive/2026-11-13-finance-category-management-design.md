> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Finance Category Management — Design Spec
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

**Date:** 2026-11-13  
**Scope:** Falak › Finance module  
**Status:** Approved for implementation

---

## Problem

Expense categories (`expense_categories`) are seeded at migration time and hard-coded in the web client (`src/lib/expense-categories.ts`). There is no way for an organization admin to add, rename, or deactivate a category without a database migration. The API already stores categories per `org_id` and already has an `is_active` column; it just has no mutation endpoints, and the web reads a static array instead of calling `GET /api/v1/expense-categories`.

## Goal

Give admins a dedicated **Finance › Categories** section where they can view, add, rename, and deactivate expense categories — mirroring the inventory `Catalog` admin pattern — while ensuring regular users always see the live category list from the API.

---

## Boundaries

- Finance owns this feature entirely. Inventory is not touched.
- No structural DB schema changes: `expense_categories` already has `id`, `slug`, `name_fa`, `name_en`, `sort_order`, `is_active`, `org_id`, `created_at`.
- The static `EXPENSE_CATEGORIES` array is replaced with an API-fetched list throughout the web. The static array is deleted.
- Categories are org-scoped (`org_id`). Every new category the admin creates belongs to the caller's org.
- A category cannot be hard-deleted; deactivation (`is_active = false`) is the only removal path (matches inventory pattern).
- Expenses that already reference a deactivated category keep their category name (denormalized `category_name_fa/en` already stored on the expense row).
- New permission: `expenses.categories.manage` — guards writes (create, update name, deactivate). `expenses.read` guards the list read (unchanged).

---

## Architecture

### API (Go — `apps/api`)

Three new endpoints on `expenses.Handler`, gated appropriately:

| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| `GET` | `/api/v1/expense-categories` | `expenses.read` | **unchanged** — list active categories |
| `POST` | `/api/v1/expense-categories` | `expenses.categories.manage` | Create a new org category |
| `PATCH` | `/api/v1/expense-categories/:id` | `expenses.categories.manage` | Rename or deactivate |

New `Store` methods added to the interface and `PostgresStore`:
- `InsertExpenseCategory(ctx, insert ExpenseCategoryInsert) (ExpenseCategory, error)`
- `UpdateExpenseCategory(ctx, update ExpenseCategoryUpdate) (ExpenseCategory, error)`
- `SetExpenseCategoryActive(ctx, id uuid.UUID, active bool) error`

New sqlc queries in `expenses.sql`:
- `InsertExpenseCategory`
- `UpdateExpenseCategory`
- `SetExpenseCategoryActive`

New permission constant in `identity/permissions.go`:
- `PermExpensesCategoriesManage = authorization.Permission("expenses.categories.manage")`

### Web (Next.js — `apps/web`)

**Delete** `src/lib/expense-categories.ts`. Replace all usages with live API data.

New TanStack Query hook `useExpenseCategories()` in `src/lib/data/expense-categories.ts` — fetches and caches `GET /api/v1/expense-categories`. The existing `expenseCategoryOf` and `expenseCategoryId` helpers move here and reference the fetched list.

New route: `/finance/categories` → `src/app/(ops)/finance/categories/page.tsx`  
New section in `finance/manifest.ts`:
```ts
{
  key: "categories",
  path: "/finance/categories",
  labelKey: "expenseCategories",
  permission: "expenses.categories.manage",
  icon: "list",
}
```

New page component `ExpenseCategoriesPage` (mirrors `CatalogPage`):
- `RowList` of categories, name in `locale`, active/inactive badge.
- **Add category** button (guarded by `expenses.categories.manage`).
- Inline deactivate/reactivate toggle per row.
- `ExpenseCategoryDialog` sheet for create/rename (name_fa + name_en).

`ACCESS_PERMISSIONS` in `src/lib/access.ts` gains `"expenses.categories.manage"`.

**Static array purge:** every file that imports from `src/lib/expense-categories.ts` or `src/lib/store.ts`'s re-export of `EXPENSE_CATEGORIES` is updated to use the new query hook or the fetched data passed as props.

---

## Data Flow

```
Admin opens /finance/categories
  → ExpenseCategoriesPage mounts
  → useExpenseCategories() → GET /api/v1/expense-categories → cached
  → list renders
  → "Add" sheet → POST /api/v1/expense-categories → invalidate query
  → row toggle → PATCH /api/v1/expense-categories/:id { is_active } → invalidate query

Expense wizard / toolbar filter
  → useExpenseCategories() → same cache → no static array
```

---

## UI/UX

- Section is **only visible in navigation** to users with `expenses.categories.manage`.
- Regular users who open the expense wizard always fetch categories from the API; no visual change for them.
- The `ExpenseCategoryDialog` accepts **both** Persian and English names (required fields), matching the bilingual model already in place.
- Sort order for new categories: `MAX(sort_order) + 1` per org, server-side.
- Slug for new categories: slugified from the English name (server-side, no duplicate slug constraint across orgs — slug uniqueness is scoped to `(org_id, slug)` via a migration-added unique constraint).
- Deactivating a category with linked expenses is **allowed** (expenses keep their denormalized name). The UI shows the count of linked active expenses as an informational warning, not a blocker.

---

## Migration

One new migration (`00031_receipt_category_manage.sql`):
1. Add `UNIQUE (org_id, slug)` constraint to `expenses.expense_categories` (replaces the global `UNIQUE slug` from `00003`).
2. No data change needed — existing rows all have `org_id` set.

---

## OpenAPI changes

Three schema additions:
- `ExpenseCategoryInput` — `{ name_fa: string, name_en: string }`
- `ExpenseCategoryPatch` — `{ name_fa?: string, name_en?: string, is_active?: boolean }`
- Two new paths under `/api/v1/expense-categories` (POST, PATCH `/:id`)

---

## Permissions impact

New permission `expenses.categories.manage` must be added to the default Admin role seed / role management. The permission description: `"Create and manage expense categories"`.

---

## Out of scope

- Sort-order reordering via drag-and-drop (can be a follow-up).
- Category merging (reassign expenses from one category to another).
- Per-category stats/reporting.
- Mobile-only design divergence: same `RowList` pattern works at 390 px.
