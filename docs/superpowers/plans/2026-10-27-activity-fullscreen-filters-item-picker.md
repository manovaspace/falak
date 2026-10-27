# Activity Full-Screen Filters and Item Picker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the mobile filters sheet on `/activity` full screen and replace the single-item dropdown with a dedicated multi-select item picker page, with all activity filters stored in the URL.

**Architecture:** `EntityFilterBar` in `@manovaspace/ui` gains an opt-in `fullScreen` prop (released first). In Fryto, `ActivityFilter.itemId` becomes `itemIds: string[]`, the filter state moves from `useState` to query params through a pure `activity-filter-url` module, and a new `/activity/items` route edits a local draft selection that Done writes back to the URL.

**Tech Stack:** Next.js 16 App Router, React 19, `@manovaspace/ui`, Tailwind 4, TypeScript, Bun (`node:test` in Fryto, Vitest in the design system), Biome.

**Spec:** `clients/fryto/ops/docs/superpowers/specs/2026-10-27-activity-fullscreen-filters-item-picker-design.md`

## Global Constraints

- Zero raw inline styles or hex codes; Tailwind semantic tokens only (`bg-card`, `border-border`, `text-foreground`).
- Import UI from `@manovaspace/ui` (or the existing `components/ui.tsx` re-exports); never `lucide-react` or other icon packages.
- All numerals on `fa` pages render Persian through `localizeDigits` / `DataValue`.
- Desktop must not be constrained to `max-w-lg`; the picker uses the standard `(ops)` shell.
- Only `/activity` opts in to `fullScreen`; Inventory, Receipts and Catalog sheets are unchanged.
- URL params: `type`, `cat`, `items` (comma-separated ids), `user`, `from`, `to`; defaults are omitted.
- Picker: search always shown, `chunkSize = 12`, Done commits via `router.replace`, Back discards the draft.
- Tier 1 delivery (ADR-026): topic branches, PRs via `o pr`, Conventional Commits, no direct push to `main`. Use `git -C <dir>`, never `cd`.
- Quality gates in Fryto: `bun run typecheck`, `bun run lint`, `bun run build`, `bun test`.

## Review Focus

1. Stale or unknown item ids in `items=` (item deleted, link shared across outlets): ignored, no crash, no phantom chip.
2. Malformed `items` values (`a,a`, `,a,`, empty string): deduplicated, empty segments dropped.
3. `to` without `from`, or `to` earlier than `from` in the URL: repaired to a valid range instead of an empty result.
4. Persian/Arabic character variants in picker search (`ي`/`ی`, `ك`/`ک`) and mixed case: still match.
5. Select all while a search is active must keep selections that the search hides; Clear empties everything.

## File Structure

| File | Responsibility |
| --- | --- |
| `manovaspace/design-system/packages/ui/src/composed/entity-browser/entity-filter-bar.tsx` | `fullScreen` prop |
| `manovaspace/design-system/.changeset/<name>.md` | Minor bump for `@manovaspace/ui` |
| `apps/web/src/lib/store.ts` | `ActivityFilter.itemIds`, `filterTransactions` |
| `apps/web/src/lib/activity-filter-url.ts` (new) | Parse and serialize activity query, drop unknown ids |
| `apps/web/src/lib/item-picker.ts` (new) | Pure selection and search helpers for the picker |
| `apps/web/src/app/(ops)/activity/page.tsx` | URL-backed filter state |
| `apps/web/src/app/(ops)/activity/items/page.tsx`, `loading.tsx` (new) | Picker route |
| `apps/web/src/components/ActivityPage.tsx` | Item control row, chip, `fullScreen` |
| `apps/web/src/components/OperationsFilterMenu.tsx` | Adapt to `itemIds` |
| `apps/web/src/lib/i18n.ts` | New keys |

Paths under `apps/web` are relative to `clients/fryto/ops`.

---

### Task 1: `EntityFilterBar` `fullScreen` prop (design system)

**Files:**
- Modify: `manovaspace/design-system/packages/ui/src/composed/entity-browser/entity-filter-bar.tsx` (props at ~L95-110, `SheetContent` at ~L190)
- Test: `manovaspace/design-system/packages/ui/src/composed/entity-browser/entity-browser.test.tsx`
- Create: `manovaspace/design-system/.changeset/entity-filter-bar-full-screen.md`

**Interfaces:**
- Produces: `EntityFilterBarProps.fullScreen?: boolean` (default `false`).

- [ ] **Step 1:** Create branch `feat/entity-filter-bar-full-screen` in `manovaspace/design-system` from `main` (`git -C manovaspace/design-system switch -c feat/entity-filter-bar-full-screen`).
- [ ] **Step 2: Write failing tests** in the existing `describe("EntityFilterBar")` block. Render a mobile-viewport bar (follow how existing tests get the sheet trigger; jsdom is below `sm`), open the sheet by clicking the `filtersLabel` trigger, then:
  - `"keeps the capped bottom sheet by default"`: the `role="dialog"` element's `className` contains `max-h-[min(85dvh,640px)]` and `rounded-t-xl`.
  - `"fills the viewport when fullScreen"`: with `fullScreen`, the dialog's `className` contains `h-dvh` and `rounded-none` and does not contain `max-h-[min(85dvh,640px)]`; the `showResultsLabel` button is still present and closes the sheet.
- [ ] **Step 3: Run to verify failure:** `bun --cwd=manovaspace/design-system/packages/ui run test -- entity-browser`. Expected: the two new tests fail (default test may pass).
- [ ] **Step 4: Implement** `fullScreen?: boolean` in `EntityFilterBarProps` with the doc comment "Mobile filters sheet fills the viewport instead of a capped bottom sheet." In `SheetContent`, branch the class string with `cn`: default classes unchanged; when `fullScreen`, `flex h-dvh max-h-none w-full flex-col gap-0 rounded-none border-0 p-0`, and on `SheetFooter` add `pb-[max(1rem,env(safe-area-inset-bottom))]`. Keep `side="bottom"`.
- [ ] **Step 5: Run to verify pass:** same command. Expected: all `entity-browser` tests PASS. Also run `bun --cwd=manovaspace/design-system/packages/ui run typecheck` (exit 0) and `bun --cwd=manovaspace/design-system run lint` (exit 0).
- [ ] **Step 6:** Write the changeset: package `@manovaspace/ui` minor, summary "Add `fullScreen` option to `EntityFilterBar` mobile filters sheet". Add a docs note if `EntityFilterBar` is documented under `manovaspace/design-system/docs` (grep first; skip if absent).
- [ ] **Step 7: Commit** `feat(ui): add fullScreen option to EntityFilterBar`, then open the PR with `o pr create`.

### Task 2: `itemIds` filter model

**Files:**
- Modify: `apps/web/src/lib/store.ts:612-650`, `apps/web/src/components/ActivityPage.tsx`, `apps/web/src/components/OperationsFilterMenu.tsx`
- Test: `apps/web/src/lib/history-page.test.ts`

**Interfaces:**
- Produces: `ActivityFilter = { type; itemIds: string[]; userId: string; categoryId?: string }`, `defaultActivityFilter.itemIds = []`.

- [ ] **Step 1:** Work on the existing Fryto branch `feat/activity-fullscreen-filters` (confirm with `git -C clients/fryto/ops branch --show-current`).
- [ ] **Step 2: Write failing tests** in `history-page.test.ts` (update the existing `itemId: ALL_FILTER_VALUE` literal to `itemIds: []` as part of this):
  - `"empty itemIds matches every transaction"`.
  - `"itemIds matches transactions with any selected item"`: `itemIds: ["item-1","item-2"]` returns tx-1..tx-5 per the fixture lines; `itemIds: ["item-2"]` returns only tx-2 and tx-4.
  - `"itemIds combines with type and user"`: `itemIds: ["item-1"], type: "receive"` returns only receive transactions on item-1.
- [ ] **Step 3: Run to verify failure:** `bun --cwd=clients/fryto/ops test apps/web/src/lib/history-page.test.ts`. Expected: FAIL (type or assertion errors).
- [ ] **Step 4: Implement** the model change in `store.ts` and `filterTransactions` (`itemIds.length === 0 || lines.some(line => itemIds.includes(line.itemId))`). In `ActivityPage.tsx` keep the single `SearchableSelect` for now: value `filter.itemIds[0] ?? ALL_FILTER_VALUE`, change handler `itemIds: val === ALL_FILTER_VALUE ? [] : [val]`, chip and active check use `itemIds.length`. Adapt `OperationsFilterMenu.tsx` the same way (single-select mapped to a one-element list).
- [ ] **Step 5: Run to verify pass:** the test command above PASS, then `bun run typecheck` and `bun run lint` in `clients/fryto/ops` exit 0.
- [ ] **Step 6: Commit** `refactor(web): make activity item filter a list of ids`.

### Task 3: Activity filter URL module

**Files:**
- Create: `apps/web/src/lib/activity-filter-url.ts`
- Test: `apps/web/src/lib/activity-filter-url.test.ts`

**Interfaces:**
- Consumes: `ActivityFilter`, `defaultActivityFilter`, `ALL_FILTER_VALUE` from `./store`; `DateRange` from `./date-filter`.
- Produces:
  - `type ActivityQuery = { filter: ActivityFilter; dateRange: DateRange }`
  - `parseActivityQuery(params: URLSearchParams): ActivityQuery`
  - `serializeActivityQuery(query: ActivityQuery): string` (no leading `?`; `""` when everything is default)
  - `dropUnknownItemIds(ids: string[], items: { id: string }[]): string[]`

- [ ] **Step 1: Write failing tests** (`node:test`):
  - round trip: a query with every field set serializes then parses to an equal query.
  - defaults serialize to `""`.
  - `"deduplicates and drops empty item segments"`: `items=a,a,,b,` parses to `["a","b"]`.
  - `"ignores malformed dates"`: `from=abc` yields `from: ""`.
  - `"repairs to without from and inverted ranges"`: `to=2026-10-20` alone yields `{from:"", to: undefined}`; `from=2026-10-22&to=2026-10-20` yields `to` equal to `from`.
  - `"dropUnknownItemIds keeps only ids present in items, preserving order"`.
  - ids containing commas are percent-encoded on serialize and survive the round trip.
- [ ] **Step 2: Run to verify failure:** `bun --cwd=clients/fryto/ops test apps/web/src/lib/activity-filter-url.test.ts`. Expected: FAIL (module missing).
- [ ] **Step 3: Implement** the four exports. Dates must match `^\d{4}-\d{2}-\d{2}$`. Encode each item id with `encodeURIComponent` before joining with `,` and decode on parse.
- [ ] **Step 4: Run to verify pass:** same command PASS; `bun run typecheck` exit 0.
- [ ] **Step 5: Commit** `feat(web): add activity filter URL serialization`.

### Task 4: URL-backed filter state on `/activity`

**Files:**
- Modify: `apps/web/src/app/(ops)/activity/page.tsx`

**Interfaces:**
- Consumes: `parseActivityQuery`, `serializeActivityQuery`, `dropUnknownItemIds` (Task 3).
- Produces: `ActivityRoute` passes `filter`, `onFilterChange`, `dateRange`, `onDateRangeChange` to `ActivityPage` as before, plus a new required prop `itemsPickerHref: string` on `ActivityPageProps` (`/activity/items` plus `?` and the current serialized query, or no `?` when empty). `ActivityPage` does not use it until Task 6.

- [ ] **Step 1:** Read the query with `useSearchParams()`; derive `filter` and `dateRange` from `parseActivityQuery`, applying `dropUnknownItemIds(filter.itemIds, store.items)`. Replace the two `useState` hooks. Both `onFilterChange` and `onDateRangeChange` call `router.replace(`/activity${qs ? `?${qs}` : ""}`, { scroll: false })` with the merged serialized query. Wrap the client component that calls `useSearchParams` in `<Suspense fallback={null}>` as Next 16 requires.
- [ ] **Step 2: Verify:** `bun run typecheck`, `bun run lint`, `bun run build` in `clients/fryto/ops` exit 0.
- [ ] **Step 3: Manual check** on the dev server (port 16001, `/activity` on `fryto-ops.demo.manova.space` serves the checkout): pick a type and a date, reload, and confirm both persist and the URL carries `type` and `from`.
- [ ] **Step 4: Commit** `feat(web): store activity filters in the URL`.

### Task 5: Item picker helpers, i18n and route

**Files:**
- Create: `apps/web/src/lib/item-picker.ts`, `apps/web/src/lib/item-picker.test.ts`, `apps/web/src/app/(ops)/activity/items/page.tsx`, `apps/web/src/app/(ops)/activity/items/loading.tsx`
- Modify: `apps/web/src/lib/i18n.ts` (both `en` and `fa` dictionaries)

**Interfaces:**
- Produces in `item-picker.ts`:
  - `normalizeSearchText(value: string): string` (lowercase, trim, map Arabic `ي`→`ی` and `ك`→`ک`, collapse whitespace)
  - `matchesItemQuery(item: { name: Record<Locale, string> }, query: string, locale: Locale): boolean`
  - `toggleSelection(selected: string[], id: string): string[]`
  - `addAllMatching(selected: string[], matchingIds: string[]): string[]` (union, keeps order, no duplicates)
- New i18n keys (en and fa): `noItemsFound`, `selectAll`, `clearSelection`, `itemsSelected`. Reused: `allItems`, `done`, `filterByItem`.

- [ ] **Step 1: Write failing tests** for `item-picker.ts`:
  - `matchesItemQuery` is case-insensitive in `en` and matches a Persian name typed with Arabic `ي` and `ك`.
  - `toggleSelection` adds an absent id and removes a present one without mutating its input.
  - `addAllMatching(["x"], ["a","b"])` returns `["x","a","b"]` (keeps selections hidden by search); passing an already selected id does not duplicate it.
- [ ] **Step 2: Run to verify failure:** `bun --cwd=clients/fryto/ops test apps/web/src/lib/item-picker.test.ts`. Expected: FAIL.
- [ ] **Step 3: Implement** `item-picker.ts`, then add the i18n keys.
- [ ] **Step 4: Run to verify pass:** same command PASS.
- [ ] **Step 5: Implement the route** `activity/items/page.tsx` as a client component wrapped in `Suspense`:
  - Initial draft from `parseActivityQuery(useSearchParams()).filter.itemIds` passed through `dropUnknownItemIds`; the list is `store.items`, limited to `cat` when set.
  - Layout: header with back `Button` (`router.back()`) and title `t("filterByItem")`; the app's `SearchField` from `components/ui.tsx` always shown; `selectAll` and `clearSelection` buttons (`addAllMatching` over all search-matching ids, and `[]`); `Checkbox` rows (name, category sublabel, min height 44px, `role="group"` labelled by the title); `useAdaptiveList` with `chunkSize: 12` and a "Show more (+N items)" button; `noItemsFound` message; polite live region announcing the selected count.
  - Sticky footer **Done** showing `t("done")` and the localized count in parentheses: calls `router.replace` to `/activity` with the incoming query where `items` is replaced by the draft (via `serializeActivityQuery`).
  - Use the standard `(ops)` page container (no `max-w-lg`).
  - `loading.tsx`: skeleton in the style of `activity/loading.tsx`.
- [ ] **Step 6: Verify:** `bun run typecheck`, `bun run lint`, `bun run build` exit 0.
- [ ] **Step 7: Commit** `feat(web): add multi-select item picker page`.

### Task 6: Item control row, chip and sheet integration in `ActivityPage`

**Files:**
- Modify: `apps/web/src/components/ActivityPage.tsx` (items control at ~L495-540, chips at ~L375-390), `apps/web/src/lib/i18n.ts` only if a key is missing

**Interfaces:**
- Consumes: `itemsPickerHref` (Task 4), `filter.itemIds`.

- [ ] **Step 1:** Replace the item `SearchableSelect` (and its Task 2 single-select mapping) with a link-styled `Button` (`asChild` with `next/link`) pointing at `itemsPickerHref`, labelled `t("items")` with a value line: `t("allItems")` when empty, otherwise `itemsSelected` with the localized count (names for one selection).
- [ ] **Step 2:** Item chip: one selected item shows `` `${t("filterByItem")}: ${name}` ``; several show `` `${t("filterByItem")}: ${localizeDigits(String(n))}` ``; `onRemove` calls `handleFilterPatch({ itemIds: [] })`. `hasActiveFilters` uses `itemIds.length > 0`.
- [ ] **Step 3:** Remove the now-unused `SearchableSelect` import from `ActivityPage.tsx` (keep the component file; other pages may use it).
- [ ] **Step 4: Verify:** `bun run typecheck`, `bun run lint`, `bun run build`, and `bun --cwd=clients/fryto/ops test` all exit 0.
- [ ] **Step 5: Manual check** in the browser at mobile and desktop width, `en` and `fa`: open the sheet, tap Items, search, select several, Done; chip and table reflect the selection; Back from the picker leaves the filter unchanged; remove the chip clears the filter; Persian digits on `fa`.
- [ ] **Step 6: Commit** `feat(web): pick activity items on a dedicated page`.

### Task 7: Enable `fullScreen`, release bump and docs

**Files:**
- Modify: `apps/web/package.json` (`@manovaspace/ui`), `bun.lock`, `apps/web/src/components/ActivityPage.tsx`, `docs/FRONTEND_ARCHITECTURE.md`, `AGENTS.md`

**Blocked on:** Task 1 PR merged and the `@manovaspace/ui` release published.

- [ ] **Step 1:** Release the design-system PR following `manovaspace/design-system/RELEASING.md` (`chore: version packages` PR, publish). Record the published version.
- [ ] **Step 2:** Bump `@manovaspace/ui` in `apps/web/package.json` to that version, run `bun install`, confirm the lockfile resolves the registry package and not a link (`bun scripts/switch-consumers-to-npm.mjs` in the design-system repo if a link was used during development).
- [ ] **Step 3:** Pass `fullScreen` to `EntityFilterBar` in `ActivityPage.tsx` only.
- [ ] **Step 4: Docs:** in `docs/FRONTEND_ARCHITECTURE.md` add `activity/items/page.tsx` to the route tree and note URL-backed activity filters and the picker in the component table; in `AGENTS.md` add one line that History filters live in the URL and items use the dedicated picker page. Set the spec status to `Implemented`.
- [ ] **Step 5: Verify:** `bun run typecheck`, `bun run lint`, `bun run build`, `bun --cwd=clients/fryto/ops test` exit 0; manual check at mobile width that the sheet is full screen with the footer clear of the home indicator, and that Inventory and Receipts sheets are unchanged.
- [ ] **Step 6: Commit** `feat(web): full-screen filters sheet on activity`, then `o pr create` with title `feat(web): full-screen activity filters and item picker page`.
