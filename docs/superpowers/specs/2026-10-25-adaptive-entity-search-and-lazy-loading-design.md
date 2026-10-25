# Adaptive Entity Search and Lazy Loading Pattern

**Date:** 2026-10-25  
**Scope:** `clients/fryto/ops/apps/web`  
**Status:** Approved Architecture Draft  

---

## 1. Context & Motivation

In Fryto Ops (`clients/fryto/ops/apps/web`), several key entity collections are selected or browsed throughout the application:
- **Items:** Inventory items/ingredients (can scale from 20 to 500+).
- **Locations:** Storage locations (typically 2–5 in standard outlets; up to dozens in distribution hubs).
- **Categories:** Item groupings (typically 4–10).
- **Reasons:** Variance, waste, and consumption reasons (typically 3–15).

### Problem Statement
1. **Unnecessary Input Friction on Small Collections:**
   Components like `LocationSelector` unconditionally render an auto-focused `<SearchField>` even when an outlet only has 2 or 3 locations. On mobile viewports, this pops up the virtual keyboard, steals screen space, and forces extra taps for a selection that should be an immediate 1-tap card click.
2. **Missing Search on Growing Dropdown Fields:**
   Variance and waste reasons currently use static `@manovaspace/ui` `<Select>` dropdowns. If the number of reasons grows, scanning a raw dropdown without search is tedious.
3. **Missing Pagination in Catalog & Inventory Tables:**
   `CatalogPage` and `InventoryPage` render entire lists in memory without pagination controls, unlike `ActivityPage` which uses `<EntityPagination>` from `@manovaspace/ui`.

---

## 2. Core Concepts & Requirements

1. **Adaptive Search Threshold (`threshold = 6`)**:
   - If `totalCount <= 6`: Hide the search bar entirely. Present clean, touch-friendly cards or simple select options immediately.
   - If `totalCount > 6`: Display the search input.
2. **Hybrid Pagination / Progressive Loading**:
   - **Modal Pickers & Wizards (`LocationSelector`, Items in `AdjustWizard`/`MovementWizard`):** Progressive chunking (`chunkSize = 12`) with a lightweight `"Show more (+N items)"` button. Avoids jarring full-page transitions inside modal flows.
   - **Directory Tables (`CatalogPage`, `InventoryPage`):** Discrete pagination (`pageSize = 15`) with `<EntityPagination>` footer when `totalPages > 1`.
3. **Searchable Combobox / Popover for Reasons (`SearchableSelect`)**:
   - Outlets with `<= 6` reasons see standard dropdown options.
   - Outlets with `> 6` reasons get a popover with an inline search filter.

---

## 3. Architecture & Technical Design

### 3.1 Headless Hook: `useAdaptiveList<T>`

Located at `apps/web/src/lib/useAdaptiveList.ts`.

```ts
export interface UseAdaptiveListOptions<T> {
  /** Filter predicate executed against in-memory items when query is non-empty. */
  filter: (item: T, query: string) => boolean;
  /**
   * Total items threshold before search bar is shown.
   * If totalCount <= threshold, shouldShowSearch is false.
   * @default 6
   */
  threshold?: number;
  /**
   * Number of items per chunk in progressive loading (for modal pickers/wizards).
   * @default 12
   */
  chunkSize?: number;
  /**
   * Number of items per page in discrete pagination (for table views).
   * @default 15
   */
  pageSize?: number;
  /** Optional initial search query. */
  initialQuery?: string;
}

export interface UseAdaptiveListResult<T> {
  // Query state
  query: string;
  setQuery: (q: string) => void;
  clearQuery: () => void;
  shouldShowSearch: boolean;

  // Progressive loading (Modal Pickers / Cards)
  visibleItems: T[];
  hasMore: boolean;
  loadMore: () => void;
  remainingCount: number;

  // Discrete pagination (Tables)
  page: number;
  totalPages: number;
  setPage: (page: number) => void;
  paginatedItems: T[];

  // Metrics
  totalCount: number;
  totalMatching: number;
}
```

#### Hook Invariants:
- `shouldShowSearch` is derived strictly from raw `items.length > threshold`.
- Changing `query` automatically resets `page` to `1` and resets visible chunks count to `1`.
- When filtering, `visibleItems` slices `filteredItems.slice(0, chunkCount * chunkSize)`.
- When `items` changes from external state updates, calculations adapt idempotently.

---

### 3.2 Modal & Wizard Pickers

#### A. Location Selector (`apps/web/src/components/wizards/WizardComponents.tsx`)
```tsx
export function LocationSelector({ store, value, onChange }: LocationSelectorProps) {
  const { locale, t } = useI18n();
  const { query, setQuery, shouldShowSearch, visibleItems, hasMore, loadMore, remainingCount } =
    useAdaptiveList(store.locations, {
      filter: (entry, q) => localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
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
          <button key={location.id} onClick={() => onChange(location.id)} ...>
            ...
          </button>
        ))}
      </div>
      {hasMore && (
        <Button variant="ghost" size="sm" onClick={loadMore} className="w-full mt-2 text-xs">
          {t("showMore")} (+{remainingCount})
        </Button>
      )}
    </>
  );
}
```

#### B. Item Selection (`AdjustWizard.tsx` & `MovementWizard.tsx`)
- Applies `useAdaptiveList` on `availableItems`.
- When catalog contains hundreds of items, only initial 12 are mounted in DOM.
- Operator can scroll or click `"Show more"` to expand next 12, or type in `<SearchField>` to narrow immediately.

#### C. Reasons Dropdown: `SearchableSelect` (`apps/web/src/components/SearchableSelect.tsx`)
- Replaces static `<Select>` for:
  - Variance reason in `AdjustWizard.tsx`
  - Line reason in `MovementWizard.tsx`
- Implementation details:
  - If `options.length <= 6`: renders standard `@manovaspace/ui` `<Select>`.
  - If `options.length > 6`: renders `@manovaspace/ui` `<Popover>` with sticky mini-search input and keyboard navigation.

---

### 3.3 Management & Directory Tables

#### A. `CatalogPage.tsx`
- Tab entity counts vary:
  - `items`: Typically > 20 → search is visible.
  - `locations` / `categories`: Typically <= 6 → search field in `<EntityFilterBar>` is hidden.
  - `reasons`: Dynamically evaluated based on active reason count.
- Table body renders `paginatedItems` (`pageSize: 15`).
- Footer renders `<EntityPagination>` from `@manovaspace/ui` when `totalPages > 1`.

#### B. `InventoryPage.tsx`
- Items tab uses `paginatedItems` with `<EntityPagination>`.
- Locations tab hides search when `store.locations.length <= 6`.

---

## 4. Karpathy Guidelines Alignment

1. **Think Before Coding:** Explicit trade-offs evaluated; hybrid model selected (progressive loading for modals, discrete pagination for tables).
2. **Simplicity First:** Single 60-line headless hook (`useAdaptiveList`) with zero UI coupling. No complex multi-layer abstractions or heavy virtual-scroll libraries.
3. **Surgical Changes:** Uses existing `@manovaspace/ui` primitives (`EntityPagination`, `SearchField`, `Popover`). No breaking schema changes to `Store`.
4. **Goal-Driven Execution:** Verifiable test scenarios for threshold boundary conditions, chunk increments, and query resets.

---

## 5. Verification & Testing

1. **Unit Tests (`useAdaptiveList.test.ts`)**:
   - `threshold`: verifies `shouldShowSearch` is `false` at `<= 6` and `true` at `> 6`.
   - `chunkSize`: verifies initial slice is 12 and `loadMore()` appends 12 until `hasMore: false`.
   - `filter`: verifies case-insensitive Persian and Latin text matching.
   - `reset`: verifies search query updates reset `page` to `1` and chunk counter to `1`.
2. **Component Tests (`SearchableSelect.test.tsx`)**:
   - Dropdown fallback on `<= 6` options.
   - Searchable popover on `> 6` options with real-time filtering.
3. **Regression Tests**:
   - `AdjustWizard.test.ts`
   - `MovementWizard.test.ts`
   - `ReceiptsSubsystem.test.ts`
   - Full typecheck (`bun run check` / `tsc`).
