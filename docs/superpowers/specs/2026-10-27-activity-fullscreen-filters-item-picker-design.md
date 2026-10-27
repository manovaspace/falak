# Activity Full-Screen Filters and Item Picker Page

**Status:** Pending review  
**Date:** 2026-10-27  
**Scope:** `clients/fryto/ops/apps/web` (History / `/activity`) and `manovaspace/design-system/packages/ui` (`EntityFilterBar`)

## Background and Intent

On `/activity` (History) the filters are an `EntityFilterBar` from `@manovaspace/ui`. On mobile the bar collapses into a bottom sheet capped at `min(85dvh, 640px)`. On desktop the same controls render inline. The item filter is a `SearchableSelect` popover that selects exactly one item.

Two usability problems drive this change:

1. **Cramped sheet.** The filters sheet leaves a visible strip of the page behind it and limits the room for controls.
2. **Single-item, popover-based item filter.** Staff often need the history of several items at once. A popover inside a sheet is a poor surface for a list that can reach 500+ items.

**Goals**

- The mobile filters sheet on `/activity` is full screen.
- Items are picked on a dedicated page with a search bar and multi-select.

**Non-goals**

- Inventory, Receipts and Catalog filter sheets are unchanged (opt-in only).
- Operation type, category and operator filters stay single-select dropdowns.
- No API or backend change. Filtering stays client-side over `store.transactions`.
- `OperationsFilterMenu.tsx` is not used on `/activity`. It is only adapted so it compiles against the new model.

## Decisions (agreed with product owner)

| Question | Decision |
| --- | --- |
| Where is full screen implemented? | Opt-in `fullScreen` prop on `EntityFilterBar` in `@manovaspace/ui`, released, then enabled only on `/activity`. |
| Which filters become multi-select? | Items only. |
| Picker behavior | Same dedicated page on desktop and mobile, with a Done button. |

## Design

### 1. `EntityFilterBar` `fullScreen` prop (`manovaspace/design-system`)

File: `packages/ui/src/composed/entity-browser/entity-filter-bar.tsx`

- Add `fullScreen?: boolean` (default `false`) to `EntityFilterBarProps`, documented: "Mobile filters sheet fills the viewport instead of a capped bottom sheet."
- When `true`, `SheetContent` uses the full-viewport layout: `h-dvh max-h-none w-full rounded-none border-0`, with header, scrolling body and footer unchanged. The footer adds bottom safe-area padding (`pb-[max(1rem,env(safe-area-inset-bottom))]`). Use design-token classes only.
- When `false` or omitted, the markup is byte-for-byte unchanged (`side="bottom"`, `max-h-[min(85dvh,640px)]`, `rounded-t-xl border-t`).
- The prop only affects the mobile sheet. The desktop inline layout is unchanged.
- Tests in `entity-browser.test.tsx`: default keeps the capped classes, `fullScreen` applies the full-viewport classes, and the sheet still opens, closes and exposes the `showResultsLabel` button.
- Add a changeset for `@manovaspace/ui` (minor) and note the prop in the package docs if `EntityFilterBar` is documented there.
- Release follows `manovaspace/design-system/RELEASING.md` (`chore: version packages` PR, publish from `main`). Fryto then bumps `@manovaspace/ui` (currently `^0.4.0`) to the published version.

During development, Fryto can use `bun scripts/switch-consumers-to-link.mjs`. The link must be switched back to npm before the Fryto PR is merged.

### 2. Filter state lives in the URL (Fryto)

Today `activity/page.tsx` holds `filter` and `dateRange` in `useState`. Navigating to a picker route unmounts the page and would reset them, so state moves to query params.

New module `apps/web/src/lib/activity-filter-url.ts` (pure, unit-tested):

```ts
export type ActivityQuery = { filter: ActivityFilter; dateRange: DateRange };
export function parseActivityQuery(params: URLSearchParams): ActivityQuery;
export function serializeActivityQuery(q: ActivityQuery): string; // "" when all defaults
```

| Param | Meaning | Default (omitted) |
| --- | --- | --- |
| `type` | Operation type | all |
| `cat` | Category id | all |
| `items` | Comma-separated item ids | none |
| `user` | Operator id | all |
| `from` | `YYYY-MM-DD` | empty (today) |
| `to` | `YYYY-MM-DD` | none |

Rules:

- Unknown or malformed values fall back to the default. Ids are not validated against the store at parse time. Unknown item ids are dropped when filtering.
- `activity/page.tsx` reads `useSearchParams()` and writes with `router.replace` so filter changes do not stack history entries.
- `ActivityPage` keeps its current props (`filter`, `onFilterChange`, `dateRange`, `onDateRangeChange`). Only the route container changes how they are stored.
- The existing staff and supervisor operator rules in `ActivityPage` are unchanged.
- Page number remains local state and resets on filter change as today.

### 3. Filter model: `itemId` becomes `itemIds`

In `apps/web/src/lib/store.ts`:

```ts
export type ActivityFilter = {
  type: ActionType | typeof ALL_FILTER_VALUE;
  itemIds: string[]; // empty = all items
  userId: string;
  categoryId?: string;
};
export const defaultActivityFilter: ActivityFilter = {
  type: ALL_FILTER_VALUE,
  itemIds: [],
  userId: ALL_FILTER_VALUE,
  categoryId: ALL_FILTER_VALUE,
};
```

- `filterTransactions`: when `itemIds` is non-empty, a transaction matches if any of its lines has an `itemId` in the set. Category filtering is unchanged and still applies independently.
- Changing the category does not clear `itemIds`. A selection that no longer matches the category simply yields no results and remains visible as a chip, so the user can see why and remove it.
- `ActivityPage` replaces its `itemId` references: the active-filter check, the chip and the `handleFilterPatch({ itemIds })` calls.
- Item chip label: one selected item shows `filterByItem: <name>`. Several show `filterByItem: N` using `localizeDigits` so Persian numerals render on `fa`. Removing the chip clears `itemIds`.
- `OperationsFilterMenu.tsx` is adapted to `itemIds` (single-select behavior mapped to a one-element list) so it compiles and keeps its existing UX.

### 4. Item picker route

Route: `apps/web/src/app/(ops)/activity/items/page.tsx` (client component), with `loading.tsx` matching the existing route convention.

Entry. In the filters sheet and in the desktop inline bar, the item control becomes a row/button labelled `items`, showing "All items" or "N selected" (Persian digits on `fa`). It links to `/activity/items?<current activity query>` so the picker can return with all other filters intact. It replaces the `SearchableSelect`.

Picker UI (all from `@manovaspace/ui`; no raw primitives or third-party icons):

- Header with back button and title `filterByItem`.
- `SearchField` (always shown, regardless of the adaptive-search threshold, since the picker exists for long lists). Matching uses `item.name[locale]` lowercased and substring-based, like the existing `useAdaptiveList` filters. It resets the visible window on change.
- Optional category scoping: if `cat` is set in the query, the list is limited to that category's items and the header shows the category name. This keeps behavior equal to today's filtered `SearchableSelect`.
- List of `Checkbox` rows (name, category as sublabel). Rows are at least 44px high for touch.
- "Select all" and "Clear" actions apply to the currently visible (search-filtered) rows. "Clear" empties the draft entirely.
- Progressive loading with `useAdaptiveList` (`chunkSize = 12`, "Show more (+N items)") per the Adaptive Entity Search spec (2026-10-25). The search bar is forced on for this page.
- Sticky footer: **Done** with the selected count, for example "Done (3)".
- Empty search result: show the `noItemsFound` message.

Behavior:

- The draft selection is local state initialized from the `items` param.
- **Done** calls `router.replace('/activity?<query with items=draft>')`.
- **Back** (header button or browser back) discards the draft with no write.
- After Done the user lands on `/activity` with the sheet closed, and the selection appears as a filter chip.
- Desktop and mobile use the same page. The page uses the standard `(ops)` shell layout with a content width suitable for desktop (not constrained to a narrow mobile column, per the Adaptive Shell rule).

### 5. i18n

Reused existing keys: `allItems`, `done`, `filterByItem`. New keys in `apps/web/src/lib/i18n.ts` (both `en` and `fa`): `noItemsFound`, `selectAll`, `clearSelection`, `itemsSelected` (the "N selected" label). The Done button renders `t("done")` followed by the count in parentheses. All numerals go through `localizeDigits` or `DataValue`.

### 6. Accessibility

- Checkbox rows are labelled with the item name. The list is a `role="group"` labelled by the page title.
- The selected count and the empty state are announced through a polite live region.
- Visible focus order: back, search, select all, clear, list, Done.
- Full-screen sheet keeps the dialog semantics of `Sheet` (focus trap, Escape closes).

## Testing

- `lib/history-page.test.ts`: multi-item matching, empty list means all items, item filter combined with category, type and user.
- `lib/activity-filter-url.test.ts`: round trip, defaults omitted, malformed input falls back, comma-separated ids with encoding.
- `entity-browser.test.tsx` (design system): `fullScreen` classes and default regression.
- Quality gates in Fryto: `bun run typecheck`, `bun run lint`, `bun run build`, `bun test`.
- Manual browser check at mobile width (full-screen sheet, picker flow, back behavior, Done with 0, 1 and many items) and desktop width, on `en` and `fa` (RTL, Persian digits).

## Documentation updates

- `clients/fryto/ops/docs/FRONTEND_ARCHITECTURE.md`: add `activity/items/page.tsx` to the route tree, note URL-backed activity filters, and update the component table.
- `clients/fryto/ops/AGENTS.md`: add a one-line note that History filters live in the URL and items use the dedicated picker page.
- `docs/superpowers/plans/2026-10-27-activity-fullscreen-filters-item-picker.md`: the implementation plan for this spec.
- Design-system: changeset plus a docs note for `EntityFilterBar` `fullScreen` if documented.

## Delivery

Tier 1 policy (ADR-026): topic branches and PRs through `o pr`, Conventional Commits, no direct push to `main`.

1. **Design-system PR** (`feat(ui): add fullScreen option to EntityFilterBar`) with the changeset, then the `chore: version packages` release PR and publish.
2. **Fryto PR** (`feat(web): full-screen activity filters and item picker page`), merged only after the `@manovaspace/ui` bump points at the published version.

## Risks and Open Points

- **Release dependency.** Full screen reaches Fryto only after the new `@manovaspace/ui` version is published. Until then Fryto can develop against the linked local package.
- **URL length.** `items` as comma-separated ids is fine for tens of items. If selections reach hundreds, ids may exceed practical URL limits. Mitigation if it occurs: cap or move the selection into session storage. Not built now (YAGNI).
- **Sheet closes on navigation.** After picking items the user returns to the page with the sheet closed. If product feedback asks for the sheet to reopen, add a `filters=1` param. Not built now.
