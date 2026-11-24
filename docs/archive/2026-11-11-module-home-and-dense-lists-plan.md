> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Plan: Module home grid, bottom/top module bar, dense Items list
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

Status: proposed 2026-11-11. Decisions confirmed by the owner: module home = icon grid + compact quick actions; phone = full-width bottom bar, desktop = top bar; Locations = own section tile + location filter on Items; row redesign covers phone cards and desktop table with shared density rules.

Roles: Opus plans and reviews, Haiku implements one slice at a time, Opus owns git. Visual check at 390 / 768 / 1440 px after every slice.

## Problems found (current code)

| # | Where | Problem |
|---|-------|---------|
| 1 | `components/ModuleNavbar.tsx` | One bar lists every section (`overflow-x-auto`), so Inventory's 5 visible sections scroll sideways on a phone. Sticky top bar + `py-1.5` + `min-h-11` pills. |
| 2 | `modules/inventory/manifest.ts` | `locations` is `hidden: true`; reachable only through the Items/Locations toggle. |
| 3 | `components/InventoryPage.tsx` / `InventoryToolbar` | Items/Locations segmented tab is redundant with routes. `.page !pt-1`, `EntityBrowser space-y-3`, a visually hidden title block, then toolbar rows stack: add button, tabs, search+sort+filter. About 4 control rows before the first item. |
| 4 | `ItemList.tsx` mobile `.entity-card` | Each card is wide, bordered and shadowed, nested inside an outer bordered list container (card in a card). Layout is a 4-column grid with an empty chevron row that wraps under the content, so a card is about 115px tall. Logo is small. Chevron is useless. |
| 5 | Desktop table | `py-3 px-4` cells + `border-b` on every row + header fill + outer border = four separator layers. A trailing chevron column. |
| 6 | `AppShell.tsx` main | `p-4 sm:p-6` + page `pt` + EntityBrowser `space-y` stack, so top spacing compounds. |
| 7 | `/inventory` overview | `HomePage` shows operation cards + today counts + recent activity, not a section map. |

## Target design

### A. Module navigation (3 layers, no scroll anywhere)

1. **Manifest gets `pinned`** (new optional field on `ModuleSection`, `pinned?: number` = slot order, max 5 per module, enforced by a manifests test). Defaults:
   - inventory: overview (Home), items, history, reports (4) + "More" slot only if a pinned section is permission-hidden is not needed; the grid is the "more".
   - finance: overview, receipts.
   - people: overview, staff, payroll, kpi.
   - A module with fewer than 3 visible pinned sections hides the bar (the grid covers it).
2. **`ModuleNavbar` split into one component with two layouts:**
   - `< lg`: fixed to the bottom, **full width, edge to edge** (no floating pill, no margin, no radius, no shadow beyond a 1px top border), `h-14` plus `env(safe-area-inset-bottom)`. Equal-width slots, icon (22px) over a 11px label, active = primary colour + 2px top indicator. Min touch target 44px preserved by slot height.
   - `>= lg`: current top bar, but built from the same pinned list only (no overflow scroll), compact `h-10`.
   - `main` gets bottom padding equal to the bar height on phone so content is never covered.
3. Page-level sub-navigation (Catalog sub-tabs, etc.) is unchanged here.

### B. Module home grid (`/inventory`, `/finance`, `/people`)

- New `ModuleHomeGrid` component driven by the manifest: every visible section (including `locations`, drop its `hidden: true`) as a tile = 48px icon in a soft tinted rounded square, name under it, 3 columns on phone, 4-6 on desktop, 16px gap, no card borders.
- Above the grid (inventory only): the four operations as one compact row of icon buttons (receive / transfer / consume / waste), not four large cards with counts.
- Recent activity and today counts leave the home page; History already shows them.
- Needs a new icon for Locations (reuse `location`) and check `Icon` names for each section.

### C. Items page (`/inventory/items`) — density system

Spacing tokens, used by every list (documented in `docs/FRONTEND_ARCHITECTURE.md`):

- Page top padding 8px (phone) / 16px (desktop); gap between control rows 8px; no hidden-title block.
- **Controls collapse to one row:** search field (flex-1) + filter button + sort button. The Add button becomes a 40px icon button in the top app bar region on phone and a normal button at the end of the control row on desktop. Items/Locations tab removed (Locations is its own tile and page). Status chips live in the filter sheet; the active filter shows as a removable chip under the search only when set.
- **New location filter** (items page): filter sheet gets a Location select; server query adds the location param (check API support first; if absent, a small follow-up slice on the Go API).
- **Phone row (`ItemRow`)**, one flat list with a single outer border and 1px hairline dividers between rows, no per-row card border, no shadow, no chevron:

  ```
  [ 48px logo ]  Name (semibold, 1 line, truncates)          51 لیتر
                 Category · status dot+label (muted 12px)    (bold 16px, unit 11px muted)
  ```
  Row height 64px (down from about 115), logo 48px (up from about 40), side padding 12px, logo-to-text gap 12px. Whole row is the tap target (`role="button"` kept, focus ring inset). Status shown as a coloured dot + short label instead of a bordered pill; low/out use warning/destructive colours so they still stand out.
- **Desktop table:** row height 52px, 40px logo, no trailing chevron column, header with no fill (text-muted 12px, bottom hairline), row dividers hairline only, outer border removed in favour of the page background, sticky header. Columns: Item (logo + name + category under it), Stock (right-aligned, tabular), Status.
- **Locations list** gets the same row anatomy (icon tile + name + sub-line + count).

### D. Separator audit rules (applied everywhere in this slice)

One separator per boundary: list container = 1 border; between rows = hairline only; no card-in-card; no shadows on rows; section spacing multiples of 4/8 only.

## Slices (each: goal, files, acceptance, verify)

Run from `clients/manova/falak`. Verify = `bun --cwd apps/web test <file>`, `bun run typecheck`, `bun run lint`, then browser check at 390/768/1440.

1. **Manifest + tests.** Add `pinned`, un-hide `locations`, pin lists above. Files: `modules/types.ts`, `modules/*/manifest.ts`, `modules/manifests.test.ts`. Accept: test fails if a module has more than 5 pinned or pinned sections duplicate slots.
2. **ModuleNavbar rewrite.** Files: `components/ModuleNavbar.tsx`, `ModuleSectionTabs.tsx`, `AppShell.tsx` (bottom padding), `app/globals.css` if needed, plus `ModuleNavbar` test. Accept: no `overflow-x-auto`; phone bar fixed full-width at bottom; desktop top bar; active state via `aria-current`.
3. **ModuleHomeGrid + overview routes.** Files: new `components/ModuleHomeGrid.tsx`, `app/(ops)/inventory/page.tsx`, finance/people overview pages, `HomePage.tsx` (trim to quick actions), tests, i18n keys for any new labels (fa + en). Accept: every visible section appears once with icon + name; permission-hidden sections absent.
4. **Items page chrome.** Files: `InventoryPage.tsx`, `InventoryToolbar.tsx`, `InventoryListRoute.tsx` (drop tab switch), `lib/inventory-list.ts` (location param parse/serialize + tests). Accept: one control row; no tab; top spacing before first row under 24px on phone.
5. **Row redesign.** Files: `ItemList.tsx`, `LocationList.tsx`, `AdaptiveEntityTable.tsx` usage, `ItemAvatar.tsx` (size prop 40/48), `globals.css` (`.entity-card`, `.item-avatar`, `.inventory-list`), `StockStatusBadge.tsx` (dot variant). Accept: phone row 64px, 48px logo, no chevron, no per-row border/shadow; desktop row 52px; RTL correct (logo at start, numbers at end).
6. **Location filter wiring** (depends on 4; API check first). Files: data hook `lib/data/inventory.ts`, filter sheet, API only if the param is missing.
7. **Density doc + sweep.** Document the spacing tokens in `docs/FRONTEND_ARCHITECTURE.md`; apply the same list container/row rules to History and Catalog lists only if they share the primitives (otherwise list as follow-ups).

Order: 1 → 2 → 3 (can run parallel with 4/5 once 1 lands; disjoint files) → 4 → 5 → 6 → 7.

## Risks / open items

- The `@manovaspace/ui` `EntityBrowser`/`EntityDataTable` primitives may own some of the padding and borders (the current code fights them with `!` overrides and arbitrary child selectors). If they do, the density rules go into the shared kit via the `shared-library-change` skill and a version bump, not product overrides.
- Existing tests assert on current copy and class names (`InventoryPage.test.ts`, `ListComponentsLocale.test.ts`, `shell-landmarks.test.ts`, `touch-targets.test.ts`); they are updated in the slice that changes the markup.
- Bottom bar vs. wizard sheets and the iOS home indicator: sheets must sit above the bar (z-index) and respect the safe area.
- Locations filter needs server support; verified in slice 6 before any UI is built on it.
- Demo/dev only; nothing touches production.
