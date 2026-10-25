# Adaptive Entity Search and Lazy Loading Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement an adaptive search threshold (`threshold: 6`) and hybrid lazy-loading pattern (progressive chunking for modal pickers, discrete pagination for management tables) across Fryto Ops.

**Architecture:** A single headless hook (`useAdaptiveList<T>`) encapsulates in-memory filtering, search threshold evaluation, progressive chunk slicing (`loadMore`), and discrete page slicing (`setPage`). Modal pickers in wizards use progressive chunking with a `"Show more"` trigger; dropdown-like reason pickers use a dual-mode `SearchableSelect` (simple select when `<= 6`, searchable popover when `> 6`); directory views (`CatalogPage` and `InventoryPage`) use discrete pagination with `@manovaspace/ui`'s `EntityPagination`.

**Tech Stack:** React 19, TypeScript 6, Bun test runner, Next.js 16, `@manovaspace/ui`, `@fryto/ops-core`.

## Global Constraints

- Runtime: Bun / Next.js Webpack in `clients/fryto/ops/apps/web`.
- No new external runtime dependencies; use existing `@manovaspace/ui` and `@fryto/ops-core` packages.
- Strict conventional commits on topic branch `feat/operational-flows-ux-improvements`.
- All tests must pass via `bun test --cwd clients/fryto/ops/apps/web`.
- Zero TypeScript diagnostics via `bun --cwd clients/fryto/ops/apps/web tsc --noEmit`.
- Strict English communication and code comments (no Persian in chat, commit messages, or source code comments).

---

### Task 1: Headless Hook `useAdaptiveList<T>`

**Files:**
- Create: `clients/fryto/ops/apps/web/src/lib/useAdaptiveList.ts`
- Test: `clients/fryto/ops/apps/web/src/lib/useAdaptiveList.test.ts`

**Interfaces:**
- Produces:
  ```ts
  export interface UseAdaptiveListOptions<T> {
    filter: (item: T, query: string) => boolean;
    threshold?: number;   // default 6
    chunkSize?: number;   // default 12
    pageSize?: number;    // default 15
    initialQuery?: string;
  }
  export interface UseAdaptiveListResult<T> {
    query: string;
    setQuery: (q: string) => void;
    clearQuery: () => void;
    shouldShowSearch: boolean;
    visibleItems: T[];
    hasMore: boolean;
    loadMore: () => void;
    remainingCount: number;
    page: number;
    totalPages: number;
    setPage: (page: number) => void;
    paginatedItems: T[];
    totalCount: number;
    totalMatching: number;
  }
  export function useAdaptiveList<T>(items: T[], options: UseAdaptiveListOptions<T>): UseAdaptiveListResult<T>;
  ```

- [ ] **Step 1: Write failing unit test for `useAdaptiveList`**

Create `clients/fryto/ops/apps/web/src/lib/useAdaptiveList.test.ts`:
```ts
import { describe, expect, it } from "bun:test";
import { renderHook, act } from "@testing-library/react";
import { useAdaptiveList } from "./useAdaptiveList";

describe("useAdaptiveList", () => {
  const dummyItems = Array.from({ length: 20 }, (_, i) => ({
    id: `item-${i + 1}`,
    name: `Item ${i + 1}`,
  }));

  it("omits search when total count is at or below threshold", () => {
    const smallList = dummyItems.slice(0, 5);
    const { result } = renderHook(() =>
      useAdaptiveList(smallList, {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        threshold: 6,
      })
    );
    expect(result.current.shouldShowSearch).toBe(false);
    expect(result.current.totalCount).toBe(5);
  });

  it("shows search when total count exceeds threshold", () => {
    const { result } = renderHook(() =>
      useAdaptiveList(dummyItems, {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        threshold: 6,
      })
    );
    expect(result.current.shouldShowSearch).toBe(true);
    expect(result.current.totalCount).toBe(20);
  });

  it("slices initial progressive chunk and loads more correctly", () => {
    const { result } = renderHook(() =>
      useAdaptiveList(dummyItems, {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        chunkSize: 8,
      })
    );
    expect(result.current.visibleItems.length).toBe(8);
    expect(result.current.hasMore).toBe(true);
    expect(result.current.remainingCount).toBe(12);

    act(() => {
      result.current.loadMore();
    });
    expect(result.current.visibleItems.length).toBe(16);
    expect(result.current.hasMore).toBe(true);
    expect(result.current.remainingCount).toBe(4);

    act(() => {
      result.current.loadMore();
    });
    expect(result.current.visibleItems.length).toBe(20);
    expect(result.current.hasMore).toBe(false);
    expect(result.current.remainingCount).toBe(0);
  });

  it("paginates discretely and handles page navigation", () => {
    const { result } = renderHook(() =>
      useAdaptiveList(dummyItems, {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        pageSize: 6,
      })
    );
    expect(result.current.totalPages).toBe(4);
    expect(result.current.page).toBe(1);
    expect(result.current.paginatedItems.length).toBe(6);
    expect(result.current.paginatedItems[0].id).toBe("item-1");

    act(() => {
      result.current.setPage(2);
    });
    expect(result.current.page).toBe(2);
    expect(result.current.paginatedItems[0].id).toBe("item-7");
  });

  it("resets page and progressive chunks when query updates", () => {
    const { result } = renderHook(() =>
      useAdaptiveList(dummyItems, {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        pageSize: 5,
        chunkSize: 5,
      })
    );

    act(() => {
      result.current.setPage(3);
      result.current.loadMore();
    });
    expect(result.current.page).toBe(3);

    act(() => {
      result.current.setQuery("Item 1");
    });
    expect(result.current.page).toBe(1);
    expect(result.current.visibleItems.length).toBeLessThanOrEqual(5);
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bun test --cwd clients/fryto/ops/apps/web src/lib/useAdaptiveList.test.ts`  
Expected: FAIL with module `./useAdaptiveList` not found.

- [ ] **Step 3: Implement `useAdaptiveList`**

Create `clients/fryto/ops/apps/web/src/lib/useAdaptiveList.ts`:
```ts
import { useCallback, useMemo, useState } from "react";

export interface UseAdaptiveListOptions<T> {
  filter: (item: T, query: string) => boolean;
  threshold?: number;
  chunkSize?: number;
  pageSize?: number;
  initialQuery?: string;
}

export interface UseAdaptiveListResult<T> {
  query: string;
  setQuery: (q: string) => void;
  clearQuery: () => void;
  shouldShowSearch: boolean;
  visibleItems: T[];
  hasMore: boolean;
  loadMore: () => void;
  remainingCount: number;
  page: number;
  totalPages: number;
  setPage: (page: number) => void;
  paginatedItems: T[];
  totalCount: number;
  totalMatching: number;
}

export function useAdaptiveList<T>(
  items: T[],
  options: UseAdaptiveListOptions<T>,
): UseAdaptiveListResult<T> {
  const {
    filter,
    threshold = 6,
    chunkSize = 12,
    pageSize = 15,
    initialQuery = "",
  } = options;

  const [query, setQueryState] = useState(initialQuery);
  const [chunkMultiplier, setChunkMultiplier] = useState(1);
  const [page, setPageState] = useState(1);

  const totalCount = items.length;
  const shouldShowSearch = totalCount > threshold;

  const filteredItems = useMemo(() => {
    const trimmed = query.trim();
    if (!trimmed) return items;
    return items.filter((item) => filter(item, trimmed));
  }, [items, query, filter]);

  const totalMatching = filteredItems.length;

  const setQuery = useCallback((newQuery: string) => {
    setQueryState(newQuery);
    setChunkMultiplier(1);
    setPageState(1);
  }, []);

  const clearQuery = useCallback(() => {
    setQueryState("");
    setChunkMultiplier(1);
    setPageState(1);
  }, []);

  // Progressive chunking
  const maxVisibleCount = chunkMultiplier * chunkSize;
  const visibleItems = useMemo(
    () => filteredItems.slice(0, maxVisibleCount),
    [filteredItems, maxVisibleCount],
  );
  const hasMore = visibleItems.length < totalMatching;
  const remainingCount = Math.max(0, totalMatching - visibleItems.length);

  const loadMore = useCallback(() => {
    setChunkMultiplier((prev) => prev + 1);
  }, []);

  // Discrete pagination
  const totalPages = Math.max(1, Math.ceil(totalMatching / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);

  const paginatedItems = useMemo(() => {
    const start = (safePage - 1) * pageSize;
    return filteredItems.slice(start, start + pageSize);
  }, [filteredItems, safePage, pageSize]);

  const setPage = useCallback(
    (newPage: number) => {
      setPageState(Math.min(Math.max(1, newPage), totalPages));
    },
    [totalPages],
  );

  return {
    query,
    setQuery,
    clearQuery,
    shouldShowSearch,
    visibleItems,
    hasMore,
    loadMore,
    remainingCount,
    page: safePage,
    totalPages,
    setPage,
    paginatedItems,
    totalCount,
    totalMatching,
  };
}
```

- [ ] **Step 4: Run unit tests to verify they pass**

Run: `bun test --cwd clients/fryto/ops/apps/web src/lib/useAdaptiveList.test.ts`  
Expected: PASS (all 5 tests).

- [ ] **Step 5: Commit Task 1**

```bash
git -C clients/fryto/ops add apps/web/src/lib/useAdaptiveList.ts apps/web/src/lib/useAdaptiveList.test.ts
git -C clients/fryto/ops commit -m "feat(ops): add useAdaptiveList hook for dynamic threshold and progressive pagination"
```

---

### Task 2: Adaptive Search & Progressive Loading in Location & Item Selectors

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/WizardComponents.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/AdjustWizard.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/MovementWizard.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/AdjustWizard.test.ts`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/MovementWizard.test.ts`

**Interfaces:**
- Consumes: `useAdaptiveList` from `../lib/useAdaptiveList`
- Produces: Updated `LocationSelector` and Item picker sections supporting adaptive search visibility and `"Show more"` progressive loading.

- [ ] **Step 1: Update `LocationSelector` in `WizardComponents.tsx`**

In `clients/fryto/ops/apps/web/src/components/wizards/WizardComponents.tsx`:
Replace lines 136–171:
```tsx
export function LocationSelector({
  store,
  value,
  onChange,
}: {
  store: Store;
  value: string;
  onChange: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const {
    query,
    setQuery,
    shouldShowSearch,
    visibleItems,
    hasMore,
    loadMore,
    remainingCount,
  } = useAdaptiveList(store.locations, {
    filter: (entry, q) =>
      localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
    threshold: 6,
    chunkSize: 12,
  });

  return (
    <>
      {shouldShowSearch && (
        <SearchField
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t("searchLocations")}
          autoFocus
        />
      )}
      <div className="location-grid">
        {visibleItems.map((location) => (
          <button
            type="button"
            key={location.id}
            className={
              value === location.id
                ? "location-card is-selected"
                : "location-card"
            }
            onClick={() => onChange(location.id)}
          >
            <span>
              <Icon name="location" />
            </span>
            <strong>{localized(location, locale)}</strong>
            {value === location.id && <Icon name="check" />}
          </button>
        ))}
      </div>
      {hasMore && (
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={loadMore}
          className="w-full mt-2 text-xs"
        >
          {t("showMore")} (+{remainingCount})
        </Button>
      )}
    </>
  );
}
```

- [ ] **Step 2: Update item selection in `AdjustWizard.tsx`**

In `clients/fryto/ops/apps/web/src/components/wizards/AdjustWizard.tsx`:
Use `useAdaptiveList` on `store.items`:
```tsx
  const {
    query: itemQuery,
    setQuery: setItemQuery,
    shouldShowSearch: shouldShowItemSearch,
    visibleItems: filteredItems,
    hasMore: hasMoreItems,
    loadMore: loadMoreItems,
    remainingCount: remainingItemsCount,
  } = useAdaptiveList(store.items, {
    filter: (entry, q) =>
      localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
    threshold: 6,
    chunkSize: 12,
  });
```
Render `<SearchField>` conditionally when `shouldShowItemSearch` is true. Render `"Show more"` button when `hasMoreItems` is true.

- [ ] **Step 3: Update item selection in `MovementWizard.tsx`**

In `clients/fryto/ops/apps/web/src/components/wizards/MovementWizard.tsx`:
Filter `availableItems` through `useAdaptiveList` with `chunkSize: 12` and `threshold: 6`. Render `<SearchField>` when `shouldShowSearch` is true and `"Show more"` when `hasMore` is true.

- [ ] **Step 4: Update test assertions in `AdjustWizard.test.ts` & `MovementWizard.test.ts`**

Update existing static text assertions so tests verify conditional search rendering and `useAdaptiveList` imports.

- [ ] **Step 5: Run tests and verify**

Run: `bun test --cwd clients/fryto/ops/apps/web src/components/wizards/AdjustWizard.test.ts src/components/wizards/MovementWizard.test.ts`  
Expected: PASS.

- [ ] **Step 6: Commit Task 2**

```bash
git -C clients/fryto/ops add apps/web/src/components/wizards/
git -C clients/fryto/ops commit -m "feat(ops): integrate adaptive search and progressive chunks into wizard selectors"
```

---

### Task 3: Dual-Mode `SearchableSelect` for Variance & Waste Reasons

**Files:**
- Create: `clients/fryto/ops/apps/web/src/components/SearchableSelect.tsx`
- Test: `clients/fryto/ops/apps/web/src/components/SearchableSelect.test.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/AdjustWizard.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/wizards/MovementWizard.tsx`

**Interfaces:**
- Produces:
  ```ts
  export interface SearchableSelectOption {
    id: string;
    label: string;
  }
  export interface SearchableSelectProps {
    value?: string;
    onValueChange: (value: string) => void;
    options: SearchableSelectOption[];
    placeholder: string;
    searchPlaceholder?: string;
    threshold?: number;
    className?: string;
  }
  export function SearchableSelect(props: SearchableSelectProps): React.JSX.Element;
  ```

- [ ] **Step 1: Write failing test for `SearchableSelect`**

Create `clients/fryto/ops/apps/web/src/components/SearchableSelect.test.tsx`:
```tsx
import { describe, expect, it } from "bun:test";
import { render, screen, fireEvent } from "@testing-library/react";
import { SearchableSelect } from "./SearchableSelect";

describe("SearchableSelect", () => {
  const shortOptions = [
    { id: "r1", label: "Reason 1" },
    { id: "r2", label: "Reason 2" },
  ];
  const longOptions = Array.from({ length: 10 }, (_, i) => ({
    id: `r${i + 1}`,
    label: `Reason ${i + 1}`,
  }));

  it("renders standard select when count is <= threshold", () => {
    const { container } = render(
      <SearchableSelect
        options={shortOptions}
        placeholder="Choose reason"
        onValueChange={() => {}}
      />
    );
    expect(container.querySelector("[role='combobox']")).toBeDefined();
    expect(container.querySelector("input[type='text']")).toBeNull();
  });

  it("renders searchable trigger and filter input when count > threshold", () => {
    const { container } = render(
      <SearchableSelect
        options={longOptions}
        placeholder="Choose reason"
        searchPlaceholder="Search reasons..."
        onValueChange={() => {}}
      />
    );
    // Clicking trigger opens popover containing search input
    const trigger = screen.getByText("Choose reason");
    fireEvent.click(trigger);
    const searchInput = screen.getByPlaceholderText("Search reasons...");
    expect(searchInput).toBeDefined();
  });
});
```

- [ ] **Step 2: Implement `SearchableSelect`**

Create `clients/fryto/ops/apps/web/src/components/SearchableSelect.tsx` using `@manovaspace/ui`'s `Select` when `options.length <= threshold` and `Popover` + mini search input when `options.length > threshold`.

- [ ] **Step 3: Wire `SearchableSelect` into `AdjustWizard` & `MovementWizard`**

Replace static `<Select>` reason pickers with `<SearchableSelect>`.

- [ ] **Step 4: Run tests to verify**

Run: `bun test --cwd clients/fryto/ops/apps/web src/components/SearchableSelect.test.tsx`  
Expected: PASS.

- [ ] **Step 5: Commit Task 3**

```bash
git -C clients/fryto/ops add apps/web/src/components/SearchableSelect.tsx apps/web/src/components/SearchableSelect.test.tsx apps/web/src/components/wizards/
git -C clients/fryto/ops commit -m "feat(ops): add SearchableSelect component with adaptive search popover"
```

---

### Task 4: Discrete Pagination & Adaptive Search in `CatalogPage` & `InventoryPage`

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/components/CatalogPage.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/InventoryPage.tsx`
- Create: `clients/fryto/ops/apps/web/src/components/CatalogPage.test.ts`
- Create: `clients/fryto/ops/apps/web/src/components/InventoryPage.test.ts`

- [ ] **Step 1: Write test for `CatalogPage` adaptive search & pagination**

Create `clients/fryto/ops/apps/web/src/components/CatalogPage.test.ts` verifying:
- Search field is omitted when switching to a tab whose entity count is `<= 6`.
- Search field is shown when switching to `items` (> 6).
- EntityPagination renders when `totalPages > 1`.

- [ ] **Step 2: Update `CatalogPage.tsx`**

In `clients/fryto/ops/apps/web/src/components/CatalogPage.tsx`:
- Compute `activeEntities = store[catalog]`.
- Bind `useAdaptiveList` to `activeEntities` with `pageSize: 15` and `threshold: 6`.
- Render `<EntitySearchField>` inside `<EntityFilterBar>` only if `shouldShowSearch` is true.
- Render table rows from `paginatedItems`.
- Add `footer` to `<EntityBrowser>`:
  ```tsx
  footer={
    totalPages > 1 ? (
      <div className="pt-2">
        <EntityPagination
          page={page}
          totalPages={totalPages}
          prevLabel={locale === "fa" ? "قبلی" : "Previous"}
          nextLabel={locale === "fa" ? "بعدی" : "Next"}
          pageOf={({ page: p, total: tot }) =>
            locale === "fa"
              ? `صفحه ${p} از ${tot}`
              : `Page ${p} of ${tot}`
          }
          onPageChange={setPage}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
        />
      </div>
    ) : undefined
  }
  ```

- [ ] **Step 3: Update `InventoryPage.tsx`**

In `clients/fryto/ops/apps/web/src/components/InventoryPage.tsx`:
- Paginate the items list with `pageSize: 15`.
- Render `<EntityPagination>` when `totalPages > 1`.
- Conditionally render search field for locations when `store.locations.length > 6`.

- [ ] **Step 4: Run tests to verify**

Run: `bun test --cwd clients/fryto/ops/apps/web src/components/CatalogPage.test.ts src/components/InventoryPage.test.ts`  
Expected: PASS.

- [ ] **Step 5: Commit Task 4**

```bash
git -C clients/fryto/ops add apps/web/src/components/CatalogPage.tsx apps/web/src/components/InventoryPage.tsx apps/web/src/components/*.test.ts
git -C clients/fryto/ops commit -m "feat(ops): add adaptive search filter and discrete pagination to Catalog and Inventory pages"
```

---

### Task 5: End-to-End Typecheck and Regression Gate

**Files:**
- Entire `clients/fryto/ops/apps/web` codebase

- [ ] **Step 1: Run full test suite**

Run: `bun test --cwd clients/fryto/ops/apps/web`  
Expected: All 94+ tests PASS with 0 failures.

- [ ] **Step 2: Run full typecheck**

Run: `bun --cwd clients/fryto/ops/apps/web tsc --noEmit`  
Expected: Exit code 0, 0 type errors.

- [ ] **Step 3: Run Biome lint**

Run: `bun --cwd clients/fryto/ops/apps/web run lint`  
Expected: Exit code 0, no lint errors.

- [ ] **Step 4: Final commit / push preflight**

```bash
git -C clients/fryto/ops status
```
Verify working tree is clean.
