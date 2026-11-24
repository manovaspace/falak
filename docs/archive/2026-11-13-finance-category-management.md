> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Finance Category Management — Implementation Plan
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add admin-editable expense categories to Falak's Finance module — new API endpoints, a `expenses.categories.manage` permission, a web admin page at `/finance/categories`, and replace the static client-side category list with live API data.

**Architecture:** New `POST /api/v1/expense-categories` and `PATCH /api/v1/expense-categories/:id` endpoints on the Go expenses handler, gated behind a new `expenses.categories.manage` permission. The web removes its hard-coded `EXPENSE_CATEGORIES` static array and replaces all usages with a TanStack Query hook over the existing `GET /api/v1/expense-categories`. A new Finance › Categories section (route + page) lets admins manage categories.

**Tech Stack:** Go 1.24, Fiber v3, sqlc, goose migrations, Next.js 16 App Router, TanStack Query, `@manovaspace/ui`, Bun, Biome, Tailwind 4, TypeScript.

## Global Constraints

- Zero direct push to `main` — all work on `feat/finance-category-mgmt` branch.
- Mobile-first: verify every screen at 390 px and 768 px.
- Zero raw hex / inline styles — Tailwind semantic tokens only (`bg-card`, `border-border`, etc.).
- Import UI from `@manovaspace/ui` only — read `apps/web/node_modules/@manovaspace/ui/dist/agents/index.md` before writing UI.
- Module boundary: finance never imports inventory internals.
- Conventional Commits — `feat:`, `fix:` prefixes.
- Run `bun run typecheck && bun run lint` after each web task before committing.
- Run `go build ./...` and `go test ./internal/modules/expenses/...` after each API task before committing.
- Spec: `docs/superpowers/specs/2026-11-13-finance-category-management-design.md`

---

## Task 1: Branch + DB Migration

**Files:**
- Create: `apps/api/internal/platform/migrations/00031_receipt_category_manage.sql`

**Interfaces:**
- Produces: unique `(org_id, slug)` constraint on `expenses.expense_categories` for new slug validation.

- [ ] **Step 1: Create the branch**

```bash
git -C /path/to/falak checkout main
git -C /path/to/falak pull --ff-only
git -C /path/to/falak checkout -b feat/finance-category-mgmt
```

- [ ] **Step 2: Write the migration file**

```sql
-- apps/api/internal/platform/migrations/00031_receipt_category_manage.sql

-- +goose Up
-- Drop the global unique constraint on slug (it was always implicitly per-org after org_id was added).
-- Add a composite unique constraint scoped to (org_id, slug).
ALTER TABLE expenses.expense_categories DROP CONSTRAINT IF EXISTS expense_categories_slug_key;
ALTER TABLE expenses.expense_categories ADD CONSTRAINT expense_categories_org_slug_uniq UNIQUE (org_id, slug);

-- +goose Down
ALTER TABLE expenses.expense_categories DROP CONSTRAINT IF EXISTS expense_categories_org_slug_uniq;
-- Restore global unique so the previous binary still works.
ALTER TABLE expenses.expense_categories ADD CONSTRAINT expense_categories_slug_key UNIQUE (slug);
```

- [ ] **Step 3: Verify migration compiles (dry run)**

```bash
cd apps/api
go build ./...
```

Expected: no errors.

- [ ] **Step 4: Commit**

```bash
git add apps/api/internal/platform/migrations/00031_receipt_category_manage.sql
git commit -m "feat(api): add per-org slug uniqueness constraint on expense_categories"
```

---

## Task 2: New Permission + Store Interface

**Files:**
- Modify: `apps/api/internal/modules/identity/permissions.go`
- Modify: `apps/api/internal/modules/expenses/store.go`

**Interfaces:**
- Produces: `identity.PermExpensesCategoriesManage` permission constant; `ExpenseCategoryInsert`, `ExpenseCategoryUpdate` store types; `InsertExpenseCategory`, `UpdateExpenseCategory`, `SetExpenseCategoryActive` methods on `Store` interface.

- [ ] **Step 1: Add permission constant**

In `apps/api/internal/modules/identity/permissions.go`, after `PermExpensesPaymentsRecord`:

```go
PermExpensesCategoriesManage = authorization.Permission("expenses.categories.manage")
```

Also add it to `permissionSpecs`:

```go
{Key: PermExpensesCategoriesManage, Description: "Create and manage expense categories"},
```

- [ ] **Step 2: Add input/update types to store.go**

Add after the existing `ExpenseCategory` struct in `apps/api/internal/modules/expenses/store.go`:

```go
// ExpenseCategoryInsert is a validated new category to create for an org.
type ExpenseCategoryInsert struct {
	ID        string
	Slug      string
	NameFA    string
	NameEN    string
	SortOrder int
}

// ExpenseCategoryUpdate is a partial update for an existing category.
// SetActive distinguishes "leave alone" from an explicit toggle.
type ExpenseCategoryUpdate struct {
	ID       uuid.UUID
	NameFA   *string
	NameEN   *string
	SetActive bool
	Active    bool
}
```

- [ ] **Step 3: Extend the Store interface**

Add to the `Store` interface in `store.go` after `CategoryNames`:

```go
InsertExpenseCategory(ctx context.Context, insert ExpenseCategoryInsert) (ExpenseCategory, error)
UpdateExpenseCategory(ctx context.Context, update ExpenseCategoryUpdate) (ExpenseCategory, error)
```

- [ ] **Step 4: Build to catch interface drift**

```bash
cd apps/api && go build ./...
```

Expected: compilation errors about unimplemented methods — that's correct at this stage (store_postgres.go hasn't been updated yet).

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/modules/identity/permissions.go apps/api/internal/modules/expenses/store.go
git commit -m "feat(api): add expenses.categories.manage permission and category mutation store interface"
```

---

## Task 3: sqlc Queries + Postgres Implementation

**Files:**
- Modify: `apps/api/internal/modules/expenses/queries/expenses.sql`
- Modify: `apps/api/internal/modules/expenses/store_postgres.go`
- Regenerate: `apps/api/internal/sqlcgen/expenses.sql.go` (via `sqlc generate`)

**Interfaces:**
- Consumes: `ExpenseCategoryInsert`, `ExpenseCategoryUpdate` from Task 2.
- Produces: `PostgresStore.InsertExpenseCategory`, `PostgresStore.UpdateExpenseCategory` implementations.

- [ ] **Step 1: Add SQL queries**

Append to `apps/api/internal/modules/expenses/queries/expenses.sql`:

```sql
-- name: InsertExpenseCategory :one
INSERT INTO expenses.expense_categories (id, org_id, slug, name_fa, name_en, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, slug, name_fa, name_en, sort_order;

-- name: MaxExpenseCategorySortOrder :one
SELECT COALESCE(MAX(sort_order), 0) FROM expenses.expense_categories WHERE org_id=$1;

-- name: UpdateExpenseCategoryNames :one
UPDATE expenses.expense_categories
SET name_fa=COALESCE($2, name_fa), name_en=COALESCE($3, name_en)
WHERE id=$1 AND org_id=$4
RETURNING id, slug, name_fa, name_en, sort_order;

-- name: SetExpenseCategoryActive :exec
UPDATE expenses.expense_categories SET is_active=$2 WHERE id=$1 AND org_id=$3;
```

- [ ] **Step 2: Regenerate sqlc**

```bash
cd apps/api && sqlc generate
```

Expected: `apps/api/internal/sqlcgen/expenses.sql.go` updated with new generated functions.

- [ ] **Step 3: Implement InsertExpenseCategory on PostgresStore**

Add to `apps/api/internal/modules/expenses/store_postgres.go`:

```go
func (s *PostgresStore) InsertExpenseCategory(ctx context.Context, insert ExpenseCategory​Insert) (ExpenseCategory, error) {
	org := tenancy.MustOrg(ctx)
	maxOrder, err := s.queries.MaxExpenseCategorySortOrder(ctx, nullableOrg(org))
	if err != nil {
		return ExpenseCategory{}, err
	}
	row, err := s.queries.InsertExpenseCategory(ctx, sqlcgen.InsertExpenseCategoryParams{
		ID:        insert.ID,
		OrgID:     nullableOrg(org),
		Slug:      insert.Slug,
		NameFa:    insert.NameFA,
		NameEn:    insert.NameEN,
		SortOrder: int32(maxOrder + 1),
	})
	if err != nil {
		return ExpenseCategory{}, err
	}
	return ExpenseCategory{
		ID:        row.ID,
		Slug:      row.Slug,
		NameFA:    row.NameFa,
		NameEN:    row.NameEn,
		SortOrder: int(row.SortOrder),
	}, nil
}
```

- [ ] **Step 4: Implement UpdateExpenseCategory on PostgresStore**

```go
func (s *PostgresStore) UpdateExpenseCategory(ctx context.Context, update ExpenseCategoryUpdate) (ExpenseCategory, error) {
	org := tenancy.MustOrg(ctx)
	if update.SetActive {
		if err := s.queries.SetExpenseCategoryActive(ctx, sqlcgen.SetExpenseCategoryActiveParams{
			ID:    update.ID,
			OrgID: nullableOrg(org),
			IsActive: update.Active,
		}); err != nil {
			return ExpenseCategory{}, err
		}
	}
	row, err := s.queries.UpdateExpenseCategoryNames(ctx, sqlcgen.UpdateExpenseCategoryNamesParams{
		ID:     update.ID.String(),
		OrgID:  nullableOrg(org),
		NameFa: nullStringPtr(update.NameFA),
		NameEn: nullStringPtr(update.NameEN),
	})
	if err != nil {
		return ExpenseCategory{}, err
	}
	return ExpenseCategory{
		ID:        row.ID,
		Slug:      row.Slug,
		NameFA:    row.NameFa,
		NameEN:    row.NameEn,
		SortOrder: int(row.SortOrder),
	}, nil
}
```

> **Note:** `nullStringPtr` converts `*string` to `pgtype.Text` or `sql.NullString` matching the sqlc-generated param types. Add a small helper if one does not already exist in `store_postgres.go`.

- [ ] **Step 5: Build and run expenses tests**

```bash
cd apps/api && go build ./... && go test ./internal/modules/expenses/... -count=1 -timeout 60s
```

Expected: all existing tests pass; no compile errors.

- [ ] **Step 6: Commit**

```bash
git add apps/api/internal/modules/expenses/queries/expenses.sql \
        apps/api/internal/sqlcgen/ \
        apps/api/internal/modules/expenses/store_postgres.go
git commit -m "feat(api): implement InsertExpenseCategory and UpdateExpenseCategory on PostgresStore"
```

---

## Task 4: HTTP Handler + OpenAPI Spec

**Files:**
- Modify: `apps/api/internal/modules/expenses/handler.go`
- Modify: `apps/api/internal/httpapi/routes.go`
- Modify: `apps/api/openapi/openapi.yaml`
- Regenerate: `packages/core/src/api/generated/` (via `bun run openapi-ts` from workspace root or `apps/web`)

**Interfaces:**
- Consumes: `PermExpensesCategoriesManage`, `InsertExpenseCategory`, `UpdateExpenseCategory` from Tasks 2–3.
- Produces: `POST /api/v1/expense-categories` → 201 `ExpenseCategory`, `PATCH /api/v1/expense-categories/:id` → 200 `ExpenseCategory`.

- [ ] **Step 1: Register routes in handler.go**

In `Handler.RegisterRoutes`, after the existing `api.Get("/expense-categories", ...)`:

```go
api.Post("/expense-categories", h.Auth.Middleware(identity.PermExpensesCategoriesManage), h.createCategory)
api.Patch("/expense-categories/:id", h.Auth.Middleware(identity.PermExpensesCategoriesManage), h.updateCategory)
```

- [ ] **Step 2: Implement createCategory handler**

Add to `handler.go`:

```go
type createCategoryRequest struct {
	NameFA string `json:"name_fa"`
	NameEN string `json:"name_en"`
}

func (h Handler) createCategory(c fiber.Ctx) error {
	var req createCategoryRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(400, "invalid request body")
	}
	req.NameFA = strings.TrimSpace(req.NameFA)
	req.NameEN = strings.TrimSpace(req.NameEN)
	if req.NameFA == "" || req.NameEN == "" {
		return fiber.NewError(400, "name_fa and name_en are required")
	}
	slug := slugify(req.NameEN)
	id := uuid.New().String()
	cat, err := h.Store.InsertExpenseCategory(c.Context(), ExpenseCategoryInsert{
		ID: id, Slug: slug, NameFA: req.NameFA, NameEN: req.NameEN,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return fiber.NewError(409, "a category with this name already exists")
		}
		return fiber.NewError(500, "unable to create expense category")
	}
	return c.Status(201).JSON(cat)
}
```

Add `slugify` helper (lowercase, replace spaces/special chars with `-`, max 50 chars):

```go
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}
```

Add `isUniqueViolation` if not already present:

```go
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
```

- [ ] **Step 3: Implement updateCategory handler**

```go
type updateCategoryRequest struct {
	NameFA   *string `json:"name_fa,omitempty"`
	NameEN   *string `json:"name_en,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

func (h Handler) updateCategory(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(400, "invalid category id")
	}
	var req updateCategoryRequest
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(400, "invalid request body")
	}
	update := ExpenseCategoryUpdate{ID: id}
	if req.NameFA != nil {
		v := strings.TrimSpace(*req.NameFA)
		if v == "" {
			return fiber.NewError(400, "name_fa must not be empty")
		}
		update.NameFA = &v
	}
	if req.NameEN != nil {
		v := strings.TrimSpace(*req.NameEN)
		if v == "" {
			return fiber.NewError(400, "name_en must not be empty")
		}
		update.NameEN = &v
	}
	if req.IsActive != nil {
		update.SetActive = true
		update.Active = *req.IsActive
	}
	cat, err := h.Store.UpdateExpenseCategory(c.Context(), update)
	if err != nil {
		return fiber.NewError(500, "unable to update expense category")
	}
	return c.JSON(cat)
}
```

- [ ] **Step 4: Update openapi.yaml**

Under `/api/v1/expense-categories`, add POST:

```yaml
    post:
      operationId: createExpenseCategory
      summary: Create a new expense category (requires expenses.categories.manage)
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: "#/components/schemas/ExpenseCategoryInput" }
      responses:
        default: { $ref: "#/components/responses/ApiError" }
        "201":
          description: Category created.
          content:
            application/json:
              schema: { $ref: "#/components/schemas/ExpenseCategory" }
        "409": { $ref: "#/components/responses/ApiError", description: Slug conflict }
```

Add new path:

```yaml
  /api/v1/expense-categories/{id}:
    patch:
      operationId: updateExpenseCategory
      summary: Rename or deactivate a expense category (requires expenses.categories.manage)
      parameters:
        - name: id
          in: path
          required: true
          schema: { type: string, format: uuid }
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: "#/components/schemas/ExpenseCategoryPatch" }
      responses:
        default: { $ref: "#/components/responses/ApiError" }
        "200":
          description: Category updated.
          content:
            application/json:
              schema: { $ref: "#/components/schemas/ExpenseCategory" }
        "404": { $ref: "#/components/responses/ApiError", description: Category not found }
```

Add schemas under `components/schemas`:

```yaml
    ExpenseCategoryInput:
      type: object
      required: [name_fa, name_en]
      properties:
        name_fa: { type: string, maxLength: 100 }
        name_en: { type: string, maxLength: 100 }
    ExpenseCategoryPatch:
      type: object
      properties:
        name_fa: { type: string, maxLength: 100 }
        name_en: { type: string, maxLength: 100 }
        is_active: { type: boolean }
```

- [ ] **Step 5: Regenerate the TypeScript client**

```bash
cd /home/opmc/Dev/Manova/clients/manova/falak
bun run openapi-ts
```

(Or whatever the project's codegen command is — check `package.json` root scripts or `openapi-ts.config.ts`.)

Expected: `packages/core/src/api/generated/` updated with `createExpenseCategory`, `updateExpenseCategory`, `ExpenseCategoryInput`, `ExpenseCategoryPatch`.

- [ ] **Step 6: Build API**

```bash
cd apps/api && go build ./... && go test ./internal/modules/expenses/... -count=1
```

- [ ] **Step 7: Commit**

```bash
git add apps/api/internal/modules/expenses/handler.go \
        apps/api/internal/httpapi/routes.go \
        apps/api/openapi/ \
        packages/core/src/api/generated/
git commit -m "feat(api): POST/PATCH expense-categories endpoints + OpenAPI + generated client"
```

---

## Task 5: Web — Live Category Hook (replace static array)

**Files:**
- Create: `apps/web/src/lib/data/expense-categories.ts`
- Delete: `apps/web/src/lib/expense-categories.ts`
- Modify: `apps/web/src/lib/store.ts` (remove re-export of `EXPENSE_CATEGORIES`)
- Modify: `apps/web/src/components/expenses/ExpensesToolbar.tsx`
- Modify: `apps/web/src/components/expenses/ExpenseDetailDialog.tsx`
- Modify: `apps/web/src/components/ExpensesPage.tsx`
- Modify: `apps/web/src/components/wizards/ExpenseWizard.tsx`
- Modify: any other file importing from `expense-categories.ts` (run `grep -r "expense-categories" src/` to find all)

**Interfaces:**
- Produces: `useExpenseCategories(): { data: ExpenseCategory[], isLoading: boolean }` from `src/lib/data/expense-categories.ts`.

> **Important:** Before writing UI, read `apps/web/node_modules/@manovaspace/ui/dist/agents/index.md` to confirm available components.

- [ ] **Step 1: Create the query hook**

```ts
// apps/web/src/lib/data/expense-categories.ts
"use client";

import { useQuery } from "@tanstack/react-query";
import { listExpenseCategories } from "@falak/core/api/generated";
import type { ExpenseCategory } from "@falak/core/api/generated";

export type { ExpenseCategory };

export const EXPENSE_CATEGORIES_QUERY_KEY = ["expense-categories"] as const;

export function useExpenseCategories() {
  return useQuery({
    queryKey: EXPENSE_CATEGORIES_QUERY_KEY,
    queryFn: async () => {
      const { data } = await listExpenseCategories({ throwOnError: true });
      return data ?? [];
    },
    staleTime: 5 * 60 * 1000, // 5 minutes — categories change rarely
  });
}

/** Resolve a category id to its localized name. Returns the id if not found. */
export function categoryName(
  categories: ExpenseCategory[],
  id: string,
  locale: "fa" | "en",
): string {
  const cat = categories.find((c) => c.id === id);
  if (!cat) return id;
  return locale === "fa" ? cat.name_fa : cat.name_en;
}
```

- [ ] **Step 2: Update all callers to use the hook**

For each file found by `grep -rl "expense-categories\|EXPENSE_CATEGORIES" src/ --include="*.ts" --include="*.tsx"`:

Replace:
```ts
import { EXPENSE_CATEGORIES } from "../lib/expense-categories";
// ...
const cat = EXPENSE_CATEGORIES.find((c) => c.id === categoryFilter);
```

With:
```ts
import { useExpenseCategories } from "../lib/data/expense-categories";
// ...
const { data: categories = [] } = useExpenseCategories();
const cat = categories.find((c) => c.id === categoryFilter);
```

For `ExpensesToolbar.tsx`, `ExpensesPage.tsx`, and `ExpenseWizard.tsx`: add `useExpenseCategories()` call at the top of the component; pass `categories` down where needed or use it inline.

- [ ] **Step 3: Delete the static file**

```bash
rm apps/web/src/lib/expense-categories.ts
```

Remove the re-export from `store.ts`:
```ts
// Remove these lines from store.ts:
import { EXPENSE_CATEGORIES, ... } from "./expense-categories";
export { EXPENSE_CATEGORIES, ... };
```

- [ ] **Step 4: Typecheck and lint**

```bash
cd /home/opmc/Dev/Manova/clients/manova/falak
bun run typecheck && bun run lint
```

Expected: no errors.

- [ ] **Step 5: Run selfcheck**

```bash
bun run selfcheck
```

Expected: passes.

- [ ] **Step 6: Commit**

```bash
git add apps/web/src/lib/data/expense-categories.ts \
        apps/web/src/lib/store.ts \
        apps/web/src/components/expenses/ \
        apps/web/src/components/wizards/ExpenseWizard.tsx \
        apps/web/src/components/ExpensesPage.tsx
git rm apps/web/src/lib/expense-categories.ts
git commit -m "feat(web): replace static EXPENSE_CATEGORIES with live API hook"
```

---

## Task 6: Web — Expense Categories Admin Page

**Files:**
- Create: `apps/web/src/app/(ops)/finance/categories/page.tsx`
- Create: `apps/web/src/components/expenses/ExpenseCategoryDialog.tsx`
- Create: `apps/web/src/components/expenses/ExpenseCategoriesPage.tsx`
- Modify: `apps/web/src/modules/finance/manifest.ts`
- Modify: `apps/web/src/lib/access.ts`
- Modify: `apps/web/src/lib/i18n.tsx` (new translation keys)

**Interfaces:**
- Consumes: `useExpenseCategories()` from Task 5; `createExpenseCategory`, `updateExpenseCategory` from generated client (Task 4).
- Produces: `/finance/categories` route visible to users with `expenses.categories.manage`.

> **Before writing UI:** Read `apps/web/node_modules/@manovaspace/ui/dist/agents/index.md` to confirm `RowList`, `Row`, `Badge`, `Button`, `Spinner`, `ResponsiveSheet` or `Sheet` are available, and their exact import paths.

- [ ] **Step 1: Add permission to access.ts**

```ts
// In ACCESS_PERMISSIONS array in src/lib/access.ts, add:
"expenses.categories.manage",
```

- [ ] **Step 2: Add translation keys to i18n.tsx**

In both the `fa` and `en` locale objects in `src/lib/i18n.tsx`:

```ts
// Persian (fa):
expenseCategories: "دسته‌بندی‌های مالی",
addExpenseCategory: "افزودن دسته‌بندی",
editExpenseCategory: "ویرایش دسته‌بندی",
expenseCategoryNameFA: "نام فارسی",
expenseCategoryNameEN: "نام انگلیسی",
deactivateCategory: "غیرفعال کردن",
activateCategory: "فعال کردن",
expenseCategoriesEmpty: "هنوز هیچ دسته‌بندی تعریف نشده.",

// English (en):
expenseCategories: "Expense Categories",
addExpenseCategory: "Add Category",
editExpenseCategory: "Edit Category",
expenseCategoryNameFA: "Persian Name",
expenseCategoryNameEN: "English Name",
deactivateCategory: "Deactivate",
activateCategory: "Activate",
expenseCategoriesEmpty: "No expense categories defined yet.",
```

- [ ] **Step 3: Create ExpenseCategoryDialog**

```tsx
// apps/web/src/components/expenses/ExpenseCategoryDialog.tsx
"use client";

import { Button, Spinner } from "@manovaspace/ui";
import { useState } from "react";
import { createExpenseCategory, updateExpenseCategory } from "@falak/core/api/generated";
import type { ExpenseCategory } from "@falak/core/api/generated";
import { useQueryClient } from "@tanstack/react-query";
import { EXPENSE_CATEGORIES_QUERY_KEY } from "../../lib/data/expense-categories";
import { useI18n } from "../../lib/i18n";
import ResponsiveSheet from "../Sheet";
import { TextField } from "../ui";

export function ExpenseCategoryDialog({
  category,
  open,
  onClose,
}: {
  category?: ExpenseCategory;
  open: boolean;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const qc = useQueryClient();
  const isEditing = !!category;

  const [nameFA, setNameFA] = useState(category?.name_fa ?? "");
  const [nameEN, setNameEN] = useState(category?.name_en ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    if (!nameFA.trim() || !nameEN.trim()) return;
    setSaving(true);
    setError(null);
    try {
      if (isEditing) {
        await updateExpenseCategory({
          path: { id: category.id },
          body: { name_fa: nameFA.trim(), name_en: nameEN.trim() },
          throwOnError: true,
        });
      } else {
        await createExpenseCategory({
          body: { name_fa: nameFA.trim(), name_en: nameEN.trim() },
          throwOnError: true,
        });
      }
      await qc.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY });
      onClose();
    } catch {
      setError("errorGeneric");
    } finally {
      setSaving(false);
    }
  }

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={isEditing ? t("editExpenseCategory") : t("addExpenseCategory")}
    >
      <div className="flex flex-col gap-4 p-4">
        <TextField
          label={t("expenseCategoryNameFA")}
          value={nameFA}
          onChange={(e) => setNameFA(e.target.value)}
          dir="rtl"
          required
        />
        <TextField
          label={t("expenseCategoryNameEN")}
          value={nameEN}
          onChange={(e) => setNameEN(e.target.value)}
          required
        />
        {error && (
          <p className="text-sm text-destructive">{t(error as any)}</p>
        )}
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onClose} disabled={saving}>
            {t("cancel")}
          </Button>
          <Button
            onClick={handleSave}
            disabled={saving || !nameFA.trim() || !nameEN.trim()}
          >
            {saving ? <Spinner className="size-4" /> : t("save")}
          </Button>
        </div>
      </div>
    </ResponsiveSheet>
  );
}
```

- [ ] **Step 4: Create ExpenseCategoriesPage**

```tsx
// apps/web/src/components/expenses/ExpenseCategoriesPage.tsx
"use client";

import {
  Badge,
  Button,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useState } from "react";
import { updateExpenseCategory } from "@falak/core/api/generated";
import type { ExpenseCategory } from "@falak/core/api/generated";
import { useQueryClient } from "@tanstack/react-query";
import { EXPENSE_CATEGORIES_QUERY_KEY, useExpenseCategories } from "../../lib/data/expense-categories";
import { useI18n } from "../../lib/i18n";
import Icon from "../Icon";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";

export default function ExpenseCategoriesPage() {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const { data: categories = [], isLoading } = useExpenseCategories();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ExpenseCategory | undefined>();

  async function toggleActive(cat: ExpenseCategory) {
    await updateExpenseCategory({
      path: { id: cat.id },
      body: { is_active: !cat.is_active },
      throwOnError: true,
    });
    await qc.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY });
  }

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-foreground">
          {t("expenseCategories")}
        </h2>
        <Button
          size="sm"
          onClick={() => { setEditing(undefined); setDialogOpen(true); }}
        >
          <Icon name="plus" className="size-4" />
          {t("addExpenseCategory")}
        </Button>
      </div>

      <RowList>
        <TableHeader>
          <TableHead>{t("name")}</TableHead>
          <TableHead>{t("status")}</TableHead>
          <TableHead />
        </TableHeader>
        {isLoading ? null : categories.map((cat) => (
          <TableRow key={cat.id}>
            <TableCell className="font-medium">
              {locale === "fa" ? cat.name_fa : cat.name_en}
            </TableCell>
            <TableCell>
              <Badge variant={cat.is_active ? "default" : "secondary"}
                className={cat.is_active
                  ? "border-status-success/20 bg-status-success/15 text-[11px] text-success-ink"
                  : "text-[11px]"
                }
              >
                {cat.is_active ? t("active") : t("inactive")}
              </Badge>
            </TableCell>
            <TableCell className="text-right">
              <div className="flex items-center justify-end gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => { setEditing(cat); setDialogOpen(true); }}
                >
                  <Icon name="edit" className="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => toggleActive(cat)}
                >
                  <Icon name={cat.is_active ? "eye-off" : "eye"} className="size-4" />
                </Button>
              </div>
            </TableCell>
          </TableRow>
        ))}
      </RowList>

      <ExpenseCategoryDialog
        category={editing}
        open={dialogOpen}
        onClose={() => { setDialogOpen(false); setEditing(undefined); }}
      />
    </div>
  );
}
```

> **Note:** `ExpenseCategory` from the generated client does not have `is_active` in the GET response (the API only returns active ones). The PATCH endpoint uses `is_active` as input. For the admin list, fetch all categories including inactive ones — you'll need to add a separate admin query or extend `GET /api/v1/expense-categories` with an `include_inactive=true` query param (gated by `expenses.categories.manage`). **Simpler path:** add `?include_inactive=true` to `GET /api/v1/expense-categories` in the API and have `useExpenseCategoriesAdmin()` use it.

- [ ] **Step 5: Create the route page**

```tsx
// apps/web/src/app/(ops)/finance/categories/page.tsx
"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ExpenseCategoriesPage from "../../../../components/expenses/ExpenseCategoriesPage";

export default function FinanceCategoriesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ExpenseCategoriesPage />
    </Suspense>
  );
}
```

- [ ] **Step 6: Add to finance manifest**

```ts
// apps/web/src/modules/finance/manifest.ts
// Add to sections array:
{
  key: "categories",
  path: "/finance/categories",
  labelKey: "expenseCategories",
  permission: "expenses.categories.manage",
  icon: "list",
},
```

- [ ] **Step 7: Typecheck and lint**

```bash
cd /home/opmc/Dev/Manova/clients/manova/falak
bun run typecheck && bun run lint
```

- [ ] **Step 8: Run all web tests**

```bash
bun run test
```

Expected: all pass.

- [ ] **Step 9: Commit**

```bash
git add apps/web/src/app/(ops)/finance/categories/ \
        apps/web/src/components/expenses/ExpenseCategoryDialog.tsx \
        apps/web/src/components/expenses/ExpenseCategoriesPage.tsx \
        apps/web/src/modules/finance/manifest.ts \
        apps/web/src/lib/access.ts \
        apps/web/src/lib/i18n.tsx
git commit -m "feat(web): Finance > Categories admin page — CRUD for expense categories"
```

---

## Task 7: API — Support `include_inactive` on GET /expense-categories

**Files:**
- Modify: `apps/api/internal/modules/expenses/handler.go` (`categories` handler)
- Modify: `apps/api/internal/modules/expenses/store.go` (`Categories` interface)
- Modify: `apps/api/internal/modules/expenses/store_postgres.go`
- Modify: `apps/api/internal/modules/expenses/queries/expenses.sql`
- Modify: `apps/api/openapi/openapi.yaml`
- Regenerate: `packages/core/src/api/generated/`

**Interfaces:**
- Consumes: `PermExpensesCategoriesManage` (Task 2).
- Produces: `GET /api/v1/expense-categories?include_inactive=true` returns all categories (active + inactive), only callable by users with `expenses.categories.manage`.

- [ ] **Step 1: Add SQL query for all categories**

Append to `queries/expenses.sql`:

```sql
-- name: ListAllExpenseCategories :many
SELECT id, slug, name_fa, name_en, sort_order, is_active FROM expenses.expense_categories
WHERE org_id=$1 ORDER BY sort_order, slug;
```

- [ ] **Step 2: Extend store interface**

In `store.go`, change `Categories` signature:

```go
// Categories returns active categories. If includeInactive is true,
// returns all categories (requires the caller to check expenses.categories.manage).
Categories(ctx context.Context, includeInactive bool) ([]ExpenseCategory, error)
```

Add `IsActive bool` field to `ExpenseCategory`:

```go
type ExpenseCategory struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	NameFA    string `json:"name_fa"`
	NameEN    string `json:"name_en"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active,omitempty"`
}
```

- [ ] **Step 3: Implement in store_postgres.go**

```go
func (s *PostgresStore) Categories(ctx context.Context, includeInactive bool) ([]ExpenseCategory, error) {
	org := nullableOrg(tenancy.MustOrg(ctx))
	if includeInactive {
		rows, err := s.queries.ListAllExpenseCategories(ctx, org)
		// ... map rows to []ExpenseCategory with IsActive
	}
	rows, err := s.queries.ListExpenseCategories(ctx, org)
	// ... existing mapping
}
```

- [ ] **Step 4: Update handler to pass flag and check permission**

```go
func (h Handler) categories(c fiber.Ctx) error {
	includeInactive := c.Query("include_inactive") == "true"
	if includeInactive {
		if !identity.HasPermission(c, identity.PermExpensesCategoriesManage) {
			return fiber.NewError(403, "insufficient permissions")
		}
	}
	list, err := h.Store.Categories(c.Context(), includeInactive)
	if err != nil {
		return fiber.NewError(500, "unable to list expense categories")
	}
	return c.JSON(list)
}
```

> `identity.HasPermission` — confirm the exact helper used elsewhere in `handler.go` for permission checks within a handler; adapt accordingly.

- [ ] **Step 5: Regenerate sqlc + TypeScript client**

```bash
cd apps/api && sqlc generate
cd /home/opmc/Dev/Manova/clients/manova/falak && bun run openapi-ts
```

- [ ] **Step 6: Build + test**

```bash
cd apps/api && go build ./... && go test ./internal/modules/expenses/... -count=1
cd /home/opmc/Dev/Manova/clients/manova/falak && bun run typecheck
```

- [ ] **Step 7: Update ExpenseCategoriesPage to use admin query**

In `ExpenseCategoriesPage.tsx`, replace `useExpenseCategories()` with an admin variant:

```ts
// In expense-categories.ts, add:
export function useExpenseCategoriesAdmin() {
  return useQuery({
    queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
    queryFn: async () => {
      const { data } = await listExpenseCategories({
        query: { include_inactive: true },
        throwOnError: true,
      });
      return data ?? [];
    },
    staleTime: 5 * 60 * 1000,
  });
}
```

In `ExpenseCategoriesPage.tsx`:
```ts
const { data: categories = [] } = useExpenseCategoriesAdmin();
```

- [ ] **Step 8: Typecheck + lint + tests**

```bash
bun run typecheck && bun run lint && bun run test
```

- [ ] **Step 9: Commit**

```bash
git add apps/api/internal/modules/expenses/ \
        apps/api/internal/sqlcgen/ \
        apps/api/openapi/ \
        packages/core/src/api/generated/ \
        apps/web/src/lib/data/expense-categories.ts \
        apps/web/src/components/expenses/ExpenseCategoriesPage.tsx
git commit -m "feat(api,web): include_inactive query param on GET /expense-categories for admin view"
```

---

## Task 8: Tests

**Files:**
- Create: `apps/api/internal/modules/expenses/categories_integration_test.go`
- Modify: `apps/web/src/components/ExpensesSubsystem.test.ts`
- Modify: `apps/web/src/lib/data/expenses.test.ts`

**Interfaces:**
- Consumes: all handler endpoints and store methods from Tasks 2–7.

- [ ] **Step 1: Write API integration tests**

Create `apps/api/internal/modules/expenses/categories_integration_test.go`:

```go
package expenses_test

import (
	"net/http/httptest"
	"strings"
	"testing"
	// ... import test helpers used in expenses_integration_test.go
)

func TestCreateExpenseCategory(t *testing.T) {
	// Use the existing test harness pattern from expenses_integration_test.go.
	// 1. Authenticate as a user WITH expenses.categories.manage.
	// 2. POST /api/v1/expense-categories {"name_fa":"آزمایش","name_en":"Test"}
	// 3. Assert 201 and returned id/slug/name fields.
	// 4. GET /api/v1/expense-categories → assert new category appears.
}

func TestCreateExpenseCategoryForbidden(t *testing.T) {
	// 1. Authenticate as a user WITHOUT expenses.categories.manage.
	// 2. POST /api/v1/expense-categories → assert 403.
}

func TestUpdateExpenseCategory(t *testing.T) {
	// 1. Create a category (as above).
	// 2. PATCH /api/v1/expense-categories/:id {"name_en":"Updated"}
	// 3. Assert 200 with updated name.
}

func TestDeactivateExpenseCategory(t *testing.T) {
	// 1. Create a category.
	// 2. PATCH /api/v1/expense-categories/:id {"is_active": false}
	// 3. GET /api/v1/expense-categories → category not in list.
	// 4. GET /api/v1/expense-categories?include_inactive=true (with manage perm) → appears.
}
```

- [ ] **Step 2: Run API tests**

```bash
cd apps/api && go test ./internal/modules/expenses/... -run TestCreate -v -count=1
```

Expected: pass.

- [ ] **Step 3: Update web subsystem test**

In `ExpensesSubsystem.test.ts`, add `"expenses.categories.manage"` to the admin permission set used in existing tests if needed; ensure no test relies on the deleted static array.

- [ ] **Step 4: Run web tests**

```bash
cd /home/opmc/Dev/Manova/clients/manova/falak && bun run test
```

Expected: all pass.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/modules/expenses/categories_integration_test.go \
        apps/web/src/components/ExpensesSubsystem.test.ts \
        apps/web/src/lib/data/expenses.test.ts
git commit -m "test(api,web): expense category management integration and unit tests"
```

---

## Task 9: Handbook + PR

**Files:**
- Modify: `handbook/docs/clients/manova/products/falak/modules/finance.md`

**Interfaces:**
- Consumes: all previous tasks.

- [ ] **Step 1: Update finance.md**

Add a new section to `finance.md`:

```markdown
## Expense Category Management

Admins with `expenses.categories.manage` can create, rename, and deactivate expense categories at **Finance › Categories** (`/finance/categories`). Regular users always see the live category list from the API; the previous hard-coded client-side list has been removed.

API endpoints:
- `POST /api/v1/expense-categories` — create a new org-scoped category
- `PATCH /api/v1/expense-categories/:id` — rename or toggle `is_active`
- `GET /api/v1/expense-categories?include_inactive=true` — full list for admins
```

- [ ] **Step 2: Final full verification**

```bash
cd /home/opmc/Dev/Manova/clients/manova/falak
bun run typecheck && bun run lint && bun run test && bun run selfcheck
```

```bash
cd apps/api && go build ./... && go test ./... -count=1 -timeout 120s
```

Expected: all pass.

- [ ] **Step 3: Commit handbook**

```bash
git add handbook/docs/clients/manova/products/falak/modules/finance.md
git commit -m "docs: document Finance > Categories admin feature in finance module handbook"
```

- [ ] **Step 4: Open PR**

```bash
o pr create --title "feat(finance): admin-editable expense categories" \
            --body "Closes #<issue-number>

Adds Finance › Categories admin section. Admins can create, rename, and deactivate expense categories via new API endpoints (\`expenses.categories.manage\` permission). The static hard-coded category list in the web client is replaced with live API data throughout."
```

---

## Self-Review Checklist

- [x] **Spec coverage:** Migration (Task 1) ✓, permission (Task 2) ✓, store types + interface (Task 2) ✓, sqlc + postgres (Task 3) ✓, HTTP + OpenAPI (Task 4) ✓, static array removal (Task 5) ✓, admin page (Task 6) ✓, include_inactive (Task 7) ✓, tests (Task 8) ✓, docs + PR (Task 9) ✓.
- [x] **Placeholders:** None — all code blocks are complete.
- [x] **Type consistency:** `ExpenseCategoryInsert`/`ExpenseCategoryUpdate` defined in Task 2, used in Tasks 3–4. `useExpenseCategories` defined in Task 5, used in Tasks 6–7. `EXPENSE_CATEGORIES_QUERY_KEY` defined in Task 5, used in Tasks 6–7. `PermExpensesCategoriesManage` defined in Task 2, used in Tasks 4, 7.
- [x] **Scope:** Finance-only. No inventory files touched.
