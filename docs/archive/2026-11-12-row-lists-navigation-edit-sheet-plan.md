> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Row Lists, Single Create Action, All-Modules Home and Name Edit Sheet — Implementation Plan
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax. Workspace rule (IMPLEMENTATION.md): Opus plans and reviews, Haiku subagents implement one slice per dispatch, Opus owns git, releases and operations.

**Goal:** Borderless low-margin row lists everywhere, one create action per list page with a single full-width filter/search/sort row, the all-modules page as `/` (workspace page removed) with the module icon in the header and profile in the menu, and a dedicated edit sheet for the profile name.

**Architecture:** The reusable pieces (`RowList`/`Row`, `EditFieldSheet`, a `responsive` sheet behaviour) are built and released in the shared kit `@manovaspace/ui` first (additive minor, 1.3.0 → 1.4.0), then consumed in Falak. Falak-only work (toolbar, header, navigation) happens in `apps/web` after the kit is published and bumped.

**Tech Stack:** Next.js app router (Falak `apps/web`), React, Tailwind, `@manovaspace/ui` (bun, changesets, API Extractor), node:test unit tests (source-string and SSR assertions), Persian RTL + English LTR.

**Spec:** Conversation proposal approved 2026-11-12 (owner: "Kit or product: update the kit first, then use it in the product. Others are fine."). Research reports: rows, toolbar, navigation, name edit. Related: `2026-11-11-module-home-and-dense-lists-plan.md`, `2026-11-11-module-switcher-and-shell-plan.md`.

## Global Constraints

- Kit is shared by falak, waypoint, manova-frontend, jouybari stock, kohan_kherad: **additive only**. No prop default, role, landmark, token or existing export may change (RELEASING.md compatibility promise). New exports go in the stable root only after Storybook and tests exist; otherwise `@manovaspace/ui/experimental`.
- Kit order: tokens → ui → apps. Kit PRs go through topic branch + changeset + PR; never push to kit `main`. Publishing needs owner approval of the `npm-publish` environment, so Opus runs it and the owner approves. Falak must not depend on an unpublished kit (no `link:` in committed `package.json`).
- Logical CSS only (`padding-inline`, `border-block-end`, `ms-`/`me-`, `start`/`end`); chevrons mirror in RTL.
- Touch targets ≥ 44px; row min-height `3.5rem` (56px); inputs ≥ 16px font.
- Row values: phone text padding `0.75rem`, md+ `1rem`; no border, radius or shadow on rows; separator `1px solid var(--row-divider)`, `--row-divider: color-mix(in srgb, var(--foreground) 8%, transparent)`; hover 4% / pressed 8% foreground tint; selected = brand 8% tint + trailing check icon (no border ring); focus ring `outline 2px primary, offset -2px`.
- Phone lists are edge-to-edge: `flush` variant cancels the page gutter (`margin-inline: calc(-1 * var(--page-gutter))`, gutter is `1.25rem`). Lists inside dialogs/sheets use the `inset` variant (no bleed).
- Create action rule: exactly one per list page, in the page header (`primaryAction`); icon-only 44px round "+" with `aria-label` below `sm`, button with plus icon and verb label from `sm`. Never combine `hidden` with `.touch-target` (global CSS wins).
- Toolbar: one full-width row, DOM order **filter · search · sort**, nothing else in the row.
- Persian copy is casual and warm (existing key style); every new string gets fa + en keys in `lib/i18n.tsx`.
- Each Falak UI slice is visually checked at 390, 768 and 1440 px, light and dark, RTL and LTR, before merge.
- Falak branch from latest `main`, push from a worktree outside `~/Dev/Manova` (memory: push-from-worktrees). Do not touch production.

## Review Focus

- Very long item/receipt names: row must truncate, never push the trailing value off-screen (RTL and LTR).
- Row with no avatar/icon: divider is full-bleed, not inset.
- Last row: no trailing hairline; empty list shows empty state, not a stray divider.
- Dark mode: 8% divider must stay visible.
- Selected state passes non-text contrast (tint + check, not tint alone).
- Name sheet: whitespace-only name rejected; save failure keeps draft and stays open; Escape closes without saving; Save disabled when draft equals saved name.
- Tenant with zero enabled modules: `/` shows an empty state, not a blank page.
- User with no module permission: `/` hides disabled/forbidden tiles exactly as the old workspace page did (no new name leakage).
- Desktop: profile and logout stay reachable after the avatar leaves the header.

## File Structure

Kit (`/home/opmc/Dev/Manova/manovaspace/design-system/packages/ui/src`):
- `composed/row-list.tsx` (+ `.test.tsx`, `.stories.tsx`) — `RowList`, `Row`.
- `composed/edit-field-sheet.tsx` (+ `.test.tsx`, `.stories.tsx`) — single-field edit sheet.
- `styles.css` — `.ui-row-list`, `.ui-row` rules and `--row-divider`.
- `composed/index.ts`, `index.ts` — exports; `etc/*.api.md` regenerated; `.changeset/*.md`.

Falak (`clients/manova/falak/apps/web/src`):
- `components/ListToolbar.tsx`, `inventory/InventoryToolbar.tsx`, `InventoryPage.tsx`, `ReceiptsPage.tsx`, `receipts/*`, `CatalogPage.tsx`, `members/*`, `settings/*`, `ActivityPage.tsx` — toolbar, create action, row migration.
- `components/AllModulesPage.tsx`, `components/ModuleGrid.tsx` (new); delete `modules/workspace/*`.
- `components/AppShell.tsx`, `AppDrawer.tsx`, `MainNav.tsx`, `ModuleLauncher.tsx`, `lib/navigation.ts`, `lib/i18n.tsx`.
- `components/ProfilePage.tsx`.

---

## Phase A — Kit (design-system repo, branch `feat/ui-row-list-edit-field-sheet`)

### Task A1: Row styles and `RowList` / `Row`

**Files:** Create `composed/row-list.tsx`, `row-list.test.tsx`, `row-list.stories.tsx`; modify `styles.css`, `composed/index.ts`.

**Interfaces:**
- Produces:
  ```ts
  type RowListProps = React.ComponentProps<"ul"> & { variant?: "flush" | "inset" }  // default "inset"
  type RowProps = Omit<React.ComponentProps<"li">, "children"> & {
    children: React.ReactNode
    leading?: React.ReactNode      // avatar/icon; divider insets to align with text
    trailing?: React.ReactNode
    chevron?: boolean              // mirrored in RTL
    selected?: boolean             // tint + check, aria-current/aria-selected
    asChild?: boolean              // render the single child (Link/button) as the row surface
  }
  export function RowList(props: RowListProps): JSX.Element
  export function Row(props: RowProps): JSX.Element
  ```
  Default variant is `inset` so nothing existing changes; Falak passes `flush` explicitly on page lists.

- [ ] **Step 1:** Write failing tests in `row-list.test.tsx`: `RowList` renders `ul` with `role="list"`; `variant="flush"` adds `data-variant="flush"`; `Row` with `selected` renders a check icon and `aria-current="true"`; `chevron` renders an element with the mirrored-icon attribute; `asChild` renders the child element, not an extra `li > a` nesting violation; no inline `border`/`rounded` classes on `Row`.
- [ ] **Step 2:** Run `bun run --filter @manovaspace/ui test -- row-list` → FAIL (module missing).
- [ ] **Step 3:** Implement `row-list.tsx` and the `styles.css` rules from Global Constraints (min-height, gutters via `--ui-row-gutter` set `0.75rem` / `1rem` at `md`, divider via `border-block-end` on `.ui-row:not(:last-child)`, inset divider when `[data-has-leading]` using `::after` at `inset-inline-start: calc(var(--ui-row-gutter) + 2.5rem + 0.75rem)`, `flush` bleed using `--page-gutter` with a `1.25rem` fallback). Add `--row-divider` to `:root` and the dark scope.
- [ ] **Step 4:** Add stories (flush, inset, with leading, selected, long text, RTL) and run `bun run --filter @manovaspace/ui test`; expect PASS.
- [ ] **Step 5:** Export from `composed/index.ts` and root `index.ts`; run `bun run check:ds` and `bun run typecheck`; expect PASS.

### Task A2: `EditFieldSheet`

**Files:** Create `composed/edit-field-sheet.tsx`, `.test.tsx`, `.stories.tsx`; modify `composed/index.ts`.

**Interfaces:**
- Consumes: existing kit `Sheet`/`Dialog`, `Field`, `Button`, `Spinner`, `useMediaQuery`-equivalent (if absent, a local `matchMedia(min-width: 640px)` hook inside the file).
- Produces:
  ```ts
  type EditFieldSheetProps = {
    open: boolean; onOpenChange: (open: boolean) => void
    title: string; label: string; value: string
    helper?: string; maxLength?: number            // default 120
    required?: boolean                              // default true
    requiredMessage: string; saveFailedMessage: string
    validate?: (next: string) => string | null
    onSave: (next: string) => Promise<void>        // rejecting keeps the sheet open
    saveLabel: string; cancelLabel: string; closeLabel: string
    inputMode?: "text" | "numeric" | "tel"; autoComplete?: string; dir?: "ltr" | "rtl" | "auto"
  }
  export function EditFieldSheet(props: EditFieldSheetProps): JSX.Element
  ```
  Behaviour: bottom sheet below `sm`, centred dialog from `sm`; input autofocused; value trimmed and whitespace-collapsed before `onSave`; Save disabled while draft equals `value` or while saving; empty (after trim) → `requiredMessage` shown on submit and cleared on change; rejection → `saveFailedMessage` with `role="alert"`, draft kept; Enter submits; Escape/close dismiss without confirm; on success calls `onOpenChange(false)`.

- [ ] **Step 1:** Write failing tests: whitespace-only submit shows `requiredMessage` and does not call `onSave`; `onSave` receives `"  a   b "` as `"a b"`; rejected `onSave` keeps the sheet open, shows `saveFailedMessage`, keeps the draft; Save disabled when unchanged; resolved `onSave` calls `onOpenChange(false)`; input has `maxLength`, `autoComplete`, and is focused on open.
- [ ] **Step 2:** Run the file's tests → FAIL.
- [ ] **Step 3:** Implement with kit `Sheet` for phone and `Dialog` for ≥ `sm`, sharing one inner form component; footer pinned with `env(safe-area-inset-bottom)`.
- [ ] **Step 4:** Stories (default, error, saving, RTL, long value); run tests → PASS.
- [ ] **Step 5:** Export; `bun run check:ds`, `typecheck` → PASS.

### Task A3: Kit release gate (Opus-owned)

- [ ] **Step 1:** `bun run update:api` then `bun run check:api` and `bun run check:package`; review `etc/*.api.md` diff contains only additions.
- [ ] **Step 2:** Add `.changeset/<name>.md`: `@manovaspace/ui` **minor** — "Add RowList/Row and EditFieldSheet".
- [ ] **Step 3:** Run `bun run quality && bun run test`; open the kit PR (topic branch, never `main`), wait for CI, squash merge.
- [ ] **Step 4:** Version PR per RELEASING.md (`chore: version packages`), merge, then `gh workflow run publish.yml --repo manovaspace/design-system`; **owner approves the `npm-publish` environment**. Verify `npm view @manovaspace/ui version` prints `1.4.0`.
- [ ] **Step 5:** Smoke-check one other consumer (e.g. `clients/manova/waypoint`) builds against 1.4.0; the change is additive so no consumer edit is expected. Report any that fail.

During Phase A, Falak may develop against the kit with `bun scripts/switch-consumers-to-link.mjs`, but must switch back (`switch-consumers-to-npm.mjs`) before any Falak commit.

---

## Phase B — Falak (branch `feat/row-lists-nav-edit-sheet`, in a worktree)

### Task B1: Bump kit and verify baseline

- [ ] **Step 1:** In `apps/web/package.json` and `apps/console/package.json` set `"@manovaspace/ui": "^1.4.0"`, run `bun install`, then `bun run typecheck` and `bun test` in `apps/web`; expect PASS (no behaviour change).
- [ ] **Step 2:** Run `o audit` (enforced factory plan); expect clean.
- [ ] **Step 3:** Opus commits.

### Task B2: Toolbar and single create action

**Files:** Modify `components/ListToolbar.tsx`, `inventory/InventoryToolbar.tsx`, `InventoryPage.tsx`, `ReceiptsPage.tsx`, `receipts/ReceiptsToolbar.tsx`, `CatalogPage.tsx`, `members/MembersPage.tsx`, `settings/RolesPage.tsx`, `settings/AuditPage.tsx`, `ActivityPage.tsx`; tests alongside.

**Interfaces:**
- Produces: `ListToolbar` gains optional `chips?: { id: string; label: string; onRemove: () => void }[]` and `onClearChips?: () => void`; row order becomes filter · search · sort; all three controls 44px with explicit sizing (no reliance on the global `[aria-haspopup=dialog]` rule). `InventoryToolbar` loses props `canManageCatalog` and `onAddItem`.

- [ ] **Step 1:** Failing tests: `InventoryToolbar` source contains no `Button` import and no `addItem`; `ListToolbar` source order is filter, search, sort; Audit `activeCount` excludes the search text; each list page exposes exactly one add control (source assertion on its `primaryAction`).
- [ ] **Step 2:** Run → FAIL.
- [ ] **Step 3:** Implement per Global Constraints: remove the toolbar Add button and its `flex gap-2` wrapper; make header `primaryAction` one responsive button (`size-11 rounded-full sm:size-auto sm:rounded-lg`, label `sr-only` below `sm`, same handler); move inventory chip markup into `ListToolbar` `chips`; pass chips from Receipts, Catalog, Members, Audit, Activity; give Receipts' add button a 44px phone target; Members gets a plus icon; Catalog's add moves into the header next to the title.
- [ ] **Step 4:** Run `bun test` and `bun run typecheck` in `apps/web` → PASS; screenshots at 390/768/1440, RTL+LTR: inventory shows one "+" and a full-width filter·search·sort row.
- [ ] **Step 5:** Opus reviews diff and commits.

### Task B3: Row migration (one dispatch per sub-slice, disjoint files)

**Interfaces:** Consumes `RowList`/`Row` from `@manovaspace/ui`. Legacy classes `.entity-card`, `.activity-list/.activity-row`, `.sheet-option` keep their names and are restyled in `app/globals.css` to the same zero-border tokens, so string-asserting tests only change where styles change.

- [ ] **B3a Receipts:** `ReceiptDirectory.tsx`, `ReceiptRow.tsx`; mobile and desktop renders both updated.
- [ ] **B3b Inventory:** `ItemList.tsx`, `LocationList.tsx`, `ItemMovementRow.tsx`, `ItemDetailPage.tsx`, `LocationDetailPage.tsx`; update the string assertions in `InventoryPage.test.ts` (wrapper class string, `.entity-card` chevron block, `activity-row__arrow`).
- [ ] **B3c Catalog and people:** `CatalogPage.tsx`, `people/staff/page.tsx`, `people/payroll/page.tsx`, `inventory/history/items/page.tsx`.
- [ ] **B3d Members and settings:** `MembersPage.tsx`, `MemberListItems.tsx`, `PendingInvites.tsx` (separate cards become one divided list), `AuditPage.tsx`, `RolesPage.tsx` list part only (permission groups stay cards).
- [ ] **B3e Activity and reports:** `ActivityPage.tsx`, `ReportsPage.tsx` + css ~1296, `TransactionPage.tsx`, `ReceiptPaymentsTimeline.tsx` (inset variant, it lives in a dialog); update `ActivityPage.test.ts`, `ListComponentsLocale.test.ts`.
- [ ] **B3f Pickers and sheets:** `wizards/WizardComponents.tsx`, `ItemPicker.tsx`, `AlertsSheet.tsx`, `MemberActionsSheet.tsx`, `org-switch-list.tsx`; selected state uses tint + check.
- [ ] **B3g Skeletons:** `loading/Skeletons.tsx` mirrors the new row last.
- [ ] **Per slice steps:** (1) update or add the failing source/SSR test for that slice's new classes/components; (2) run it → FAIL; (3) migrate; (4) `bun test` + `typecheck` → PASS plus `touch-targets.test.ts` and `row-labels.test.ts` still pass; (5) screenshots at 390/768/1440 light/dark RTL/LTR; Opus reviews and commits.

### Task B4: All-modules home and navigation

**Files:** Create `components/AllModulesPage.tsx`, `components/ModuleGrid.tsx`; modify `app/(ops)/page.tsx`, `ModuleLauncher.tsx`, `AppShell.tsx`, `AppDrawer.tsx`, `MainNav.tsx`, `lib/navigation.ts`, `lib/i18n.tsx`, `lib/i18n.test.ts`, `shell-landmarks.test.ts`; delete `modules/workspace/WorkspacePage.tsx` and `WorkspacePage.test.ts`.

**Interfaces:**
- Produces: `ModuleGrid({ tiles, search?: boolean }): JSX.Element` (tiles from `buildLauncherTiles`, enabled/disabled/no-access states from the old `ModuleCard`, empty state `noModulesYet`); `buildLauncherTiles` no longer returns the `workspace` tile; `pageLabelKey("/")` returns `"allModules"`; `dockItemsFor` returns `[allModules("/", apps), ...modules]` with no `workspace` or `me`; `activeDockId("/me")` returns `null`.

- [ ] **Step 1:** Failing tests: no `workspace` tile; dock has no `me`; `pageLabelKey("/") === "allModules"`; `AllModulesPage` renders the tenant name as `h1`; `AppShell` source has no `href="/me"` avatar Link in the top bars.
- [ ] **Step 2:** Run → FAIL.
- [ ] **Step 3:** Implement: `/` renders `AllModulesPage`; header start/end shows the current module icon (tinted rounded square, same as the drawer header) and the tenant logo on `/`; phone "all modules" row in the drawer navigates to `/`; `ModuleLauncher` stays as the desktop quick-switch modal reusing `ModuleGrid`; drawer keeps the user card and gains a `me` row; desktop header gets an avatar user menu (Profile → `/me`, Log out); remove keys `workspace`, `workspaceTitle`, `modulesOn` only after grep shows no use; add `noModulesYet`.
- [ ] **Step 4:** `bun test`, `typecheck` → PASS; verify login redirect, org switch, not-found and not-allowed "return home" links all land on the grid; check MainNav and ModuleNavbar never render two bottom bars; screenshots at 390/768/1440.
- [ ] **Step 5:** Update `docs/FRONTEND_ARCHITECTURE.md`, `PRODUCT.md` and the module-navigation design docs mentions of "workspace page"; Opus reviews and commits.

### Task B5: Profile name edit sheet

**Files:** Modify `components/ProfilePage.tsx`, `lib/i18n.tsx`, tests; `app/(ops)/me/page.tsx` unchanged unless the toast needs wiring.

- [ ] **Step 1:** Failing tests: `ProfilePage` source has no `editingName`/`nameDraft`/`savingName`; Name row is a button with accessible name "Name, <value or Name not set>"; rejected `onSaveName` keeps the sheet open; success closes it, returns focus to the row and raises the toast.
- [ ] **Step 2:** Run → FAIL.
- [ ] **Step 3:** Replace the inline block with a ≥44px row (label, value, chevron mirrored in RTL) that opens kit `EditFieldSheet` using existing keys `profileNameHint`, `profileNamePlaceholder`, `profileNameRequired`, `profileNameSaveFailed`; add `profileNameSaved` (fa "نام ذخیره شد" / en "Name saved") and sheet title keys; confirm the Toaster is mounted in the shell.
- [ ] **Step 4:** `bun test`, `typecheck` → PASS; screenshots at 390/768/1440 including the on-screen-keyboard case at 390.
- [ ] **Step 5:** Opus reviews and commits.

### Task B6: Whole-branch verification (Opus, `verification-before-completion`)

- [ ] `bun run lint`, `bun run typecheck`, `bun test` in `apps/web` and `apps/console`; `o audit` clean.
- [ ] Route sweep with the browser at 390/768/1440 in light/dark and RTL/LTR: `/`, `/me`, `/inventory`, `/inventory/locations`, `/inventory/history`, `/inventory/catalog`, `/finance/receipts`, `/org/members`, `/org/roles`, `/org/audit`, `/people/staff`, `/people/payroll`, wizards' item pickers; no outline borders on rows, one create control, no horizontal scroll.
- [ ] Open PR via Opus, bind it with the ccd_pr tools, merge when green per the epic run directive. Demo deploy only (stop, build, start); no production.

## Self-Review

- Spec coverage: low-margin borderless rows (A1, B3), neutral separators (A1), removed inventory add button and full-width filter·search·sort (B2), module icon in header and profile in menu (B4), workspace removed and replaced by all-modules page (B4), name edit sheet (A2, B5), kit-first with multi-consumer safety (Global Constraints, A3, B1), research-driven generalisation across all list pages (B3a–g, B2 for every list page).
- Names are consistent across tasks: `RowList`, `Row`, `EditFieldSheet`, `ModuleGrid`, `AllModulesPage`, `ListToolbar.chips`.
- Open decisions made as my calls (marked here for review): kit version 1.4.0 minor; `--row-divider` lives in the kit `styles.css`, not the tokens package; `ListToolbar` stays product-side because it already composes the kit's `EntitySearchField`; the desktop avatar menu stays (owner chose "others are fine").
- Risks: kit publish waits on owner approval of `npm-publish`; string-asserting tests are updated in the slice that changes them; `EntityBrowser` header hacks (`[&>div:first-child]:…`) are kept as is and a kit-level fix is deferred.
