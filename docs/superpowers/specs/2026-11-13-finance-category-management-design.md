# Finance Category Management — Design Spec
> Status (2026-11-14): implemented. Kept for history; the current web spec is docs/design/web-redesign.md.

**Date:** 2026-11-13  
**Scope:** Falak › Finance module  
**Status:** Approved for implementation

---

## Problem

Receipt categories (`receipt_categories`) are seeded at migration time and hard-coded in the web client (`src/lib/receipt-categories.ts`). There is no way for an organization admin to add, rename, or deactivate a category without a database migration. The API already stores categories per `org_id` and already has an `is_active` column; it just has no mutation endpoints, and the web reads a static array instead of calling `GET /api/v1/receipt-categories`.

## Goal

Give admins a dedicated **Finance › Categories** section where they can view, add, rename, and deactivate receipt categories — mirroring the inventory `Catalog` admin pattern — while ensuring regular users always see the live category list from the API.

---

## Boundaries

- Finance owns this feature entirely. Inventory is not touched.
- No structural DB schema changes: `receipt_categories` already has `id`, `slug`, `name_fa`, `name_en`, `sort_order`, `is_active`, `org_id`, `created_at`.
- The static `RECEIPT_CATEGORIES` array is replaced with an API-fetched list throughout the web. The static array is deleted.
- Categories are org-scoped (`org_id`). Every new category the admin creates belongs to the caller's org.
- A category cannot be hard-deleted; deactivation (`is_active = false`) is the only removal path (matches inventory pattern).
- Receipts that already reference a deactivated category keep their category name (denormalized `category_name_fa/en` already stored on the receipt row).
- New permission: `receipts.categories.manage` — guards writes (create, update name, deactivate). `receipts.read` guards the list read (unchanged).

---

## Architecture

### API (Go — `apps/api`)

Three new endpoints on `receipts.Handler`, gated appropriately:

| Method | Path | Permission | Description |
|--------|------|-----------|-------------|
| `GET` | `/api/v1/receipt-categories` | `receipts.read` | **unchanged** — list active categories |
| `POST` | `/api/v1/receipt-categories` | `receipts.categories.manage` | Create a new org category |
| `PATCH` | `/api/v1/receipt-categories/:id` | `receipts.categories.manage` | Rename or deactivate |

New `Store` methods added to the interface and `PostgresStore`:
- `InsertReceiptCategory(ctx, insert ReceiptCategoryInsert) (ReceiptCategory, error)`
- `UpdateReceiptCategory(ctx, update ReceiptCategoryUpdate) (ReceiptCategory, error)`
- `SetReceiptCategoryActive(ctx, id uuid.UUID, active bool) error`

New sqlc queries in `receipts.sql`:
- `InsertReceiptCategory`
- `UpdateReceiptCategory`
- `SetReceiptCategoryActive`

New permission constant in `identity/permissions.go`:
- `PermReceiptsCategoriesManage = authorization.Permission("receipts.categories.manage")`

### Web (Next.js — `apps/web`)

**Delete** `src/lib/receipt-categories.ts`. Replace all usages with live API data.

New TanStack Query hook `useReceiptCategories()` in `src/lib/data/receipt-categories.ts` — fetches and caches `GET /api/v1/receipt-categories`. The existing `receiptCategoryOf` and `receiptCategoryId` helpers move here and reference the fetched list.

New route: `/finance/categories` → `src/app/(ops)/finance/categories/page.tsx`  
New section in `finance/manifest.ts`:
```ts
{
  key: "categories",
  path: "/finance/categories",
  labelKey: "receiptCategories",
  permission: "receipts.categories.manage",
  icon: "list",
}
```

New page component `ReceiptCategoriesPage` (mirrors `CatalogPage`):
- `RowList` of categories, name in `locale`, active/inactive badge.
- **Add category** button (guarded by `receipts.categories.manage`).
- Inline deactivate/reactivate toggle per row.
- `ReceiptCategoryDialog` sheet for create/rename (name_fa + name_en).

`ACCESS_PERMISSIONS` in `src/lib/access.ts` gains `"receipts.categories.manage"`.

**Static array purge:** every file that imports from `src/lib/receipt-categories.ts` or `src/lib/store.ts`'s re-export of `RECEIPT_CATEGORIES` is updated to use the new query hook or the fetched data passed as props.

---

## Data Flow

```
Admin opens /finance/categories
  → ReceiptCategoriesPage mounts
  → useReceiptCategories() → GET /api/v1/receipt-categories → cached
  → list renders
  → "Add" sheet → POST /api/v1/receipt-categories → invalidate query
  → row toggle → PATCH /api/v1/receipt-categories/:id { is_active } → invalidate query

Receipt wizard / toolbar filter
  → useReceiptCategories() → same cache → no static array
```

---

## UI/UX

- Section is **only visible in navigation** to users with `receipts.categories.manage`.
- Regular users who open the receipt wizard always fetch categories from the API; no visual change for them.
- The `ReceiptCategoryDialog` accepts **both** Persian and English names (required fields), matching the bilingual model already in place.
- Sort order for new categories: `MAX(sort_order) + 1` per org, server-side.
- Slug for new categories: slugified from the English name (server-side, no duplicate slug constraint across orgs — slug uniqueness is scoped to `(org_id, slug)` via a migration-added unique constraint).
- Deactivating a category with linked receipts is **allowed** (receipts keep their denormalized name). The UI shows the count of linked active receipts as an informational warning, not a blocker.

---

## Migration

One new migration (`00031_receipt_category_manage.sql`):
1. Add `UNIQUE (org_id, slug)` constraint to `receipts.receipt_categories` (replaces the global `UNIQUE slug` from `00003`).
2. No data change needed — existing rows all have `org_id` set.

---

## OpenAPI changes

Three schema additions:
- `ReceiptCategoryInput` — `{ name_fa: string, name_en: string }`
- `ReceiptCategoryPatch` — `{ name_fa?: string, name_en?: string, is_active?: boolean }`
- Two new paths under `/api/v1/receipt-categories` (POST, PATCH `/:id`)

---

## Permissions impact

New permission `receipts.categories.manage` must be added to the default Admin role seed / role management. The permission description: `"Create and manage receipt categories"`.

---

## Out of scope

- Sort-order reordering via drag-and-drop (can be a follow-up).
- Category merging (reassign receipts from one category to another).
- Per-category stats/reporting.
- Mobile-only design divergence: same `RowList` pattern works at 390 px.
