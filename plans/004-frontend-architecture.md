# Plan 004: A clean, solid frontend (web and console)

## Status

- **Priority**: P1
- **Effort**: XL (eight waves, about 30 slices)
- **Risk**: MED. Most waves are refactors that must not change what users see. Every slice is gated by `ui:gallery`.
- **Depends on**: kit work in `manovaspace/design-system` (wave 5) and an owner visual audit (wave 0).
- **Category**: architecture
- **Tracking**: epic [#876](https://github.com/manovaspace/falak/issues/876); wave issues #877–#883; kit work #884
- **Planned at**: commit `abb20c75`, 2026-12-05

## Why this matters

The UI rules (`docs/ui/rules.md`, `docs/ui/decisions.md`) are good, and the gates pass. They pass because the debt is allowlisted, not because the code is clean. The owner sees visual defects in the live UI. They come from the same root causes: three styling systems fight each other, product code restyles kit components 909 times, and large files mix data, state, copy and layout. New features copy the patterns they find, so the debt grows with every module (money M2–M9 is next).

## Current state (measured at `abb20c75`)

All numbers are from `apps/web/src` unless stated. Tests: 1,744 pass across 203 files. `bun run check:ui` passes.

### Styling

| Finding | Evidence |
|---|---|
| Three styling systems overlap: kit components and tokens, Tailwind utilities, and hand-written BEM classes | `app/globals.css` is 2,380 lines with 172 global classes (`.app-shell`, `.topbar`, `.action-card--*`, `.period-picker__*`, …) |
| About a third of the global classes are dead | 57 of 172 classes have no reference in any source file (`period-picker*`, `topbar*`, `dialog__*`, `sheet__*`, `user-detail*`, `transaction-line*`, …) |
| Product code restyles kit components | 909 `kit-look-override` violations allowlisted in `scripts/check-ui.allow.mjs` (falak#438). Top files: `loading/Skeletons.tsx` 71, `ActivityPage.tsx` 68, `app/privacy/page.tsx` 55, `settings/RolesPage.tsx` 49, `settings/AuditPage.tsx` 42, `inventory/ItemList.tsx` 39 |
| Raw HTML elements where a kit component should be | 19 `raw-element` allowances, most waiting on design-system#136 (interactive table row) |
| Global resets fight the kit | `@layer base` sets `svg { width: 1.35rem; height: 1.35rem }`, `button { border: 0 }` and a custom focus ring on every `button`, `input`, `select` (`globals.css` ~140–195) |
| Specificity hacks | `:root:root { --input }` and `.dark.dark { … }` exist only to win against the token stylesheet's load order |
| Product aliases duplicate the kit's semantic tokens | `--ink`, `--paper`, `--surface`, `--line`, `--brand` re-name `--foreground`, `--background`, `--card`, `--border`, `--primary` |
| Duplicate and raw values | `@theme inline` declares `--color-status-success`, `--color-success-ink`, `--color-status-warning` twice; `.dark` hard-codes `--faint: #8a9096`, `--line-strong: #3a3a3a`, `--danger-ink: #fca5a5`; 35 hex values in `globals.css` |
| Arbitrary values in class names | `[--page-gutter:0px]`, `[--ui-row-gutter:0.5rem]`, `[&>button:not(:only-child):last-child]`, `[75vh]`, … |

### Separation of concerns

| Finding | Evidence |
|---|---|
| No feature boundaries | `components/` has 109 top-level files (pages, sheets, primitives, wizards mixed); `lib/` has 142 files flat, from `format.ts` to `expense-lightbox.ts`; `modules/` holds only navigation manifests |
| Dependencies point the wrong way | `lib/operations.ts` imports `IconName` from `components/Icon`; `lib/data/money-accounts.ts` imports from `components/finance/party-list-url` |
| The data layer mixes transport, cache and React | 7 `lib/data/*.ts` files import React or `@manovaspace/ui`; 10 components call `useQuery` directly (`CatalogDetailPanel`, `CategoryDetailContent`, `SignInMethods`, …) |
| Query keys are ad hoc | Some modules have factories (`inventoryKeys`, `EXPENSE_CATEGORIES_QUERY_KEY`), others use string literals (`["finance-accounts"]`, `["expenses"]`), so invalidation is guesswork |
| The API client is hand-written beside a generated one | `packages/core/src/api/client.ts` is 1,588 lines over `generated/types.gen.ts`; the generated `sdk.gen.ts` is unused because its global client once sent requests without a token (plans/README.md, 2026-11-14) |
| Forms are hand-rolled | `react-hook-form`, `@hookform/resolvers` and `zod` are dependencies with **zero** `useForm` calls. Forms are `useState` piles: `ExpenseWizard.tsx` 17, `RecordFinancePaymentSheet.tsx` 14, `InvitePage.tsx` 14, `PartyDetailSheet.tsx` 12 |
| Monolith files | `lib/i18n.tsx` 3,402 lines; `wizards/ExpenseWizard.tsx` 1,668; `lib/data/expenses.ts` 1,151; `auth/InvitePage.tsx` 1,076; `parties/PartyDetailSheet.tsx` 1,038; `lib/data/expense-categories.ts` 957 |
| Wrappers re-implement kit behaviour | `components/Sheet.tsx` keeps its own focus trap (`FOCUSABLE_SELECTOR`); `components/ui.tsx` re-exports `TextField`, `IconButton`, `PageTitle`, `ToneBadge` with product looks |
| Fat route files | `app/(ops)/people/staff/[id]/page.tsx` 476 lines, `people/staff/page.tsx` 400, `people/kpi/page.tsx` 182; most other routes are 5–30 lines |
| Everything is a client component | 28 of 37 `page.tsx` files and `app/(ops)/layout.tsx` start with `"use client"` |
| Copy leaks | `components/OpenWorkspaceForm.tsx:28,54` hard-codes Persian, exempted in `lib/no-hardcoded-persian.test.ts:38` |

### Tests and docs

| Finding | Evidence |
|---|---|
| Tests read source text instead of running code | 92 of 203 test files call `readFileSync` and assert on strings (for example `components/row-labels.test.ts` checks that a file does not contain ``aria-label={` ``). 9 files render a component. Renaming a variable breaks them; a real regression with different spelling passes them |
| Architecture doc is stale | `docs/FRONTEND_ARCHITECTURE.md` says the web app "is being redesigned", names `lib/data/receipts.ts` (deleted), and prescribes `text-[11px]`, `min-h-[64px]`, `h-[52px]`, which `check:ui` now forbids |

### Console (`apps/console`)

Smaller (8,564 lines) and cleaner, but it repeats the web app's patterns: its own `lib/i18n.tsx` (573 lines), its own `tokens.generated.ts`, and 500+ line detail views (`UserDetail.tsx` 576, `TenantDetailView.tsx` 530).

## Target

1. **One styling path.** Tokens (`@manovaspace/tokens`) → kit components (`@manovaspace/ui`) → Tailwind **layout** utilities in product code. No product BEM classes, no look overrides, no specificity hacks. `globals.css` under 150 lines: imports, `@source`, product-only tokens, and nothing else.
2. **Feature folders with one-way dependencies.**

   ```text
   apps/web/src/
   ├── app/                     # routes only: params, metadata, render one feature screen (≤ 40 lines)
   ├── features/
   │   ├── inventory/
   │   │   ├── api/             # query keys, fetchers (no React), hooks (useQuery/useMutation)
   │   │   ├── model/           # pure types, mappers, rules, URL state; unit-tested
   │   │   ├── components/      # screens, sheets, rows; one exported component per file
   │   │   ├── copy/            # fa.ts, en.ts for this feature
   │   │   └── index.ts         # the only import surface for other features and app/
   │   ├── finance/ people/ org/ auth/ me/
   ├── shell/                   # AppShell, navigation, module registry
   └── shared/
       ├── ui/                  # thin product compositions of kit components (no looks)
       ├── api/                 # client instance, error mapping, query client
       ├── i18n/ format/ dates/ hooks/
   ```

   Allowed imports: `app → features, shell, shared`; `features/X → shared, features/Y/index.ts`; `shell → shared, features/*/index.ts`; `shared → nothing product`. `model/` never imports React.
3. **Data access in one place.** Components never import `@tanstack/react-query` or the API client. Each feature exports hooks from `api/`, built on one key factory per feature, and returns view models from `model/` mappers.
4. **Forms on `react-hook-form` + `zod`.** One schema per form, shared field components from the kit, server errors mapped to fields through one helper.
5. **Small units.** Components ≤ 300 lines, hooks ≤ 150, one exported component per file. Wizards are a reducer or state machine plus one component per step.
6. **Behaviour tests.** Structural rules live in lint (`check:ui`, Biome rules); behaviour is tested by rendering. Source-text tests are gone.
7. **Docs match code.** `FRONTEND_ARCHITECTURE.md` describes the target and is updated in the same PR as any structural change.

### Metrics (tracked in this file after each wave)

| Metric | Now | Target |
|---|---|---|
| `kit-look-override` allowances | 909 → 178 | 0 (only kit-gap entries with an open design-system issue) |
| `raw-element` allowances | 19 → 9 | ≤ 5, each with a kit issue |
| `globals.css` lines / global classes | 2,380 / 172 → 447 / 11 | < 150 / 0 |
| Files over 400 lines (non-test, non-generated) | 20+ → 0 | 0 (i18n catalogs exempt) |
| Components calling `useQuery` directly | 10 → 0 | 0 |
| `useForm` forms | 0 → 17 | every form with more than two fields |
| Source-reading test files | 92 → 30 | 0 |
| `lib → components` imports | 2 → 0 | 0, enforced by `check:arch` |

## Waves

Progress (updated per merge):

| Slice | Status | PR |
|---|---|---|
| 0.2 boundary check (`check:arch`) | DONE; three rules, 17 grandfathered imports | #890 |
| 0.4 `lib` no longer imports `components` | DONE | #886 |
| 1.1 dead global CSS (65 rules) | DONE; gallery identical | #888 |
| 1.2 form-control resets | DONE; the `svg` default size is kept on purpose (Icon.tsx relies on it) | #889 |
| 0.1 visual audit with the owner | OPEN, needs owner | — |
| 0.3 size budget | DONE; `check:size` with 400-line budget, 31 files grandfathered at their current length (shrink-only), tests and `i18n.tsx` exempt | #892 |
| 0.5 rewrite `FRONTEND_ARCHITECTURE.md` | DONE; current layout, target layout, enforced rules, styling path and open exceptions; `AGENTS.md` names `AppListPage.tsx` | #893 |
| 1.3 retire `:root:root` and `.dark.dark` in `globals.css`; `@layer tokens` | DONE: `@manovaspace/tokens` bumped to `^2.2.0` (`@layer tokens`, `--brand-dark`, `--brand-soft`, `--line-strong`, `--faint`, `--danger-ink`, 3:1 `--input`); `:root:root` / `.dark.dark` removed from `globals.css` (`lib/branding/palette.ts` still uses them until `OrbitTokensHead` is layered) | #1247 |
| 1.4 product aliases (`--ink`, `--paper`, `--surface`, `--surface-soft`, `--line`, `--brand`) | DONE: uses name the kit token directly; values unchanged. Correction: the earlier note that renaming `--paper` changes a gallery shot was wrong. The brand-settings 390 px fa shot takes one of two values between builds of unchanged `main`, so it is not caused by the rename. `--brand-dark`, `--brand-soft`, `--line-strong`, `--faint`, `--danger-ink` and the hex values still wait for the token source (wave 5) | #898 |
| 2.1 classify the look overrides | DONE: 909 overrides in 12 categories; `scripts/classify-look-overrides.mjs` and `docs/ui/kit-look-overrides.md` (one fix per category) | #896 |
| 2.3 first file: skeleton class | DONE: `falak-skeleton` removed from 43 kit `Skeleton` usages (the sweep already applies by `data-slot`); 909 → 866 overrides; gallery identical | #897 |
| 3.1 `shared/` with seven modules | DONE: `format`, `format-date`, `numerals`, `errors`, `kit-locale`, `api`, `query-client` and their tests moved; every importer rewritten, no shims; `check:arch` rule `shared-no-components`; gallery 81 of 81 identical | #899 |
| 3.2a `org` screens | DONE (screens only; `lib/data` split still open): 16 files moved to `features/org/{members,settings,branding}` with tests and check-arch/size/ui allowlists renamed; every importer rewritten, no shims; gallery 81 of 81 identical to a rebuilt main | #901 |
| 3.2b `me` screens | DONE (screens only): `AccountActions`, `SignInMethods`, `ProfilePage` moved to `features/me/`; TanStack Query calls moved into feature hooks (`sign-in-methods-query.ts`, `org/members/location-options.ts`); `components-no-query-client` now also covers feature `.tsx` files (8 grandfathered); gallery 81 of 81 identical | #903 |
| 3.2c `people` screens and thin routes | DONE (screens only): `components/people/*` and the five People route bodies moved to `features/people/` (`PeopleHomePage`, `StaffPage`, `EmployeePage`, `PayrollPage`, `KpiPage`); route files are thin; gallery 81 of 81 identical | #904 |
| 3.2d feature boundaries | DONE: `check:arch` rules `lower-layers-no-features` (`lib/`, `shared/`, `modules/` never import `features/`) and `feature-public-api` (`components/` and other features enter a feature only through `features/<name>/index.ts`; routes may render screens directly); `saved-notice` moved to `shared/`; `features/org/index.ts` exports the invite dialog for parties; 0 exceptions | #905 |
| 3.2e `inventory` screens | DONE (screens only): `components/inventory/*` and the inventory home, catalog, history, transaction and reports screens (32 files with tests) moved to `features/inventory/`; `ItemAvatar` and `wizards/` stay shared with finance; gallery 81 of 81 identical | #906 |
| 3.2f `finance` screens | DONE (screens only): `components/{expenses,parties,finance}`, the expense page, payment sheets and the expense wizard (93 files with tests) moved to `features/finance/{expenses,parties}` and `features/finance/`; the ops layout imports `ExpenseWizard` directly, so shared `components/wizards/index.ts` no longer re-exports a feature; gallery 81 of 81 identical | #907 |
| 3.2g inventory wizards | DONE: `AdjustWizard`, `MovementWizard`, `ItemPicker` and the movement steps moved to `features/inventory/wizards/`; `components/wizards/` keeps only the shared pieces (`WizardComponents`, `StepContent`, `EntityPicker`); gallery 81 of 81 identical | #908 |
| 3.2h store hook | DONE: `useStore()` left `lib/store.ts` and became `useInventoryStore()` in `features/inventory/use-inventory-store.ts`; it no longer carries expense writes (the ops layout calls `useExpenseActions()`), so `lib/store.ts` holds only domain types and imports no data hooks | #909 |
| 3.2i query key roots | DONE: `shared/query-keys.ts` names one root per data area; every key factory builds on it and the nine string-literal invalidations (`["expenses"]`, `["money-accounts"]`, …) use the roots; `shared/query-keys.test.ts` fails on a literal key. The per-feature data layout (`api/keys.ts`, `api/<area>.ts`, `model/<area>.ts`) is written in `docs/FRONTEND_ARCHITECTURE.md` section 3 | #910 |
| 3.2j `org` data | DONE: `lib/data/{accounts,branding,iam,members,modules,plan}.ts` split into `features/org/api/{keys,accounts,branding,iam,members,members.fetchers,modules,plan}.ts` and `features/org/model/{accounts,branding,iam,modules,plan}.ts`; `MODULES_QUERY_KEY` and `PLAN_STATUS_QUERY_KEY` became `moduleKeys` and `planKeys`; finance, people and `AppShell` use org data through `features/org/index.ts`; new `check:arch` rule `feature-model-pure`; the `/api/v1/` path guard moved to `shared/api-paths.test.ts` and now scans feature `api/` and `model/` | #911 |
| 3.2k `inventory` data | DONE: `lib/data/{inventory,inventory-detail,inventory-lookups,activity,activity-lookups,ledger,reports,wizard-queries,alerts}.ts` and the inventory half of `mappers.ts` split into `features/inventory/api/{keys,inventory,detail,lookups,lookups.fetchers,activity,activity-lookups,ledger,reports,wizard-queries,alerts}.ts` and `features/inventory/model/{inventory,detail,lookups,activity,activity-lookups,reports,alerts,mappers}.ts`; the finance half of the mappers is `lib/data/expense-mappers.ts` until the finance data moves; `features/inventory/index.ts` serves `AppShell`, `AlertsSheet`, `WizardComponents` and org; `data-no-react-or-kit` down to 1 file; two files left the size allowlist | #912 |
| 3.2l `finance` data | DONE: the last eleven `lib/data` modules split into `features/finance/api/{keys,expenses,entries,attachments,categories,money-accounts,finance-accounts,providers,parties,payments,current-accounts,finance-periods,tips}.ts` and `features/finance/model/{expense-list,entry-input,categories,standard-categories,restaurant-template,money-accounts,finance-accounts,providers,mappers}.ts`; every file is under 400 lines, so `expenses.ts` (1,151), `expense-categories.ts` (957) and `money-accounts.ts` (410) left the size allowlist; `EXPENSE_CATEGORIES_QUERY_KEY` and `tipBalancesQueryKey` became `expenseCategoryKeys` and `tipKeys`; `lib/data/` is gone and its `data-no-react-or-kit` rule retired in favour of `feature-model-pure`; `AGENTS.md` names the new expense data paths | #913 |
| 3.2m feature query hooks | DONE: the last 8 screens that used TanStack Query directly now go through feature hooks: `useLinkedItemsPage` (inventory) and `useCategoryExpensesPage` (finance), with `inventoryKeys.linkedItems` and `expenseKeys.byCategory` in the key factories, and six hover prefetches through `shared/use-prefetch.ts`; `components-no-query-client` has 0 exceptions; `features/me/sign-in-methods-query.ts` became `features/me/api/{keys,sign-in-methods}.ts` | #914 |
| 3.2n `shell/` | DONE: the app frame moved from `components/` to `shell/`: `AppShell`, `AppDrawer`, `AlertsSheet`, `AllModulesPage`, `ModuleGrid`, `ModuleLauncher`, `ModuleNavbar`, `SubscriptionNotice`, `ModuleUnavailable`, `NotTenantMember`, `PendingAccess`, `access-blocked`, `org-picker`, `org-switch-list`, `org-workspace-switcher`, with their tests; UI that features also use (`ModuleHomeGrid`, `AttentionStrip`, `NotAllowed`, `GateScreen`, `TenantLogo`, `shell-org`) stays in `components/`; new `check:arch` rule `shell-only-from-app`, and `feature-public-api` now covers `shell/`. Also raises four size allowances that #911 and #913 overran by 2–4 import lines; `check:size` had been red on main since #911 | #915 |
| 0.2b `check:ui` on push | DONE: `scripts/prepush.sh` runs `bun run check:ui` before typecheck and tests, so `check:arch` and `check:size` gate every push (0.2 asked for the pre-push wiring; its absence let #911 turn `check:size` red unnoticed) | #916 |
| 3.3 errors in one place | DONE: `errorCopyKey(error, { codes, status, fallback })` in `shared/errors.ts` resolves area codes, then the shared refusals (`subscription_suspended`, `subscription_expired`, `plan_limit_reached`, `module_not_in_plan`), then status, then fallback; `apiErrorMessageKey` and eleven area mappers (iam, account roles, branding ×2, categories, money accounts, password, Google link and disconnect, leave) are tables over it, so every area now names the shared refusals instead of a generic failure; `isNotFound`/`isForbidden` replace the inline status checks in five detail sheets and `MembersPage`; a test keeps `OpsApiError` out of every screen. `memberErrorKey` keeps its own resolver because its copy depends on the action and the connection | #917 |
| 3.4 API client | DONE, option A: `OpsApiClient` already called the generated hey-api SDK on its own client instance over `authenticatedRequest`, so the transport was generated and in lockstep with `openapi.yaml`. The four blob downloads that still built URLs by hand now call their generated operations with `parseAs: "blob"`; a source guard in `client.test.ts` fails when a generated call omits `client: this.sdkClient` (that would fall back to the unauthenticated global client, the cause of the 2026-11-14 401 bug), and `this.request` is called only by the fetch adapter. The class stays as the one place that turns error envelopes into `OpsApiError` and as the seam tests mock. New `check:arch` rules `no-generated-global-client` (tests included) and `api-client-from-shared`, both at 0 exceptions | #920, #921 |
| 4.2 monolith splits | DONE: `RolesPage` (#926), `InvitePage` (#928), `ExpenseWizard` into hooks and step components (#930), the inventory screens (#932), the finance sheets (#935), the org, me and people screens (#940), the remaining expense views and `ActivityFilters` (#942), `auth-client`, `LoginPage`, members and expense edit (#944). After #957 the `check:size` allowlist is empty | #926–#944, #957 |
| 1.5a dead classes | DONE: unreferenced `globals.css` classes deleted; `scripts/css-usage.mjs --check` runs in `check:ui` and fails on a new unreferenced class; `UNUSED_ALLOW` names the 8 classes that a test still pins; build output is not counted as a reference (#938) | #934, #938 |
| 1.5b tone and icon tiles | DONE: `components/ToneIcon.tsx` on `@theme` tokens (`--color-tone-*`, `--size-tone-icon`, `--radius-tone-icon`) replaces the action-card tone and icon tile classes; the `operations.ts` tone is a literal union | #953 |
| 4.1a form layer | DONE: `shared/forms` (`useZodForm`, `applyServerErrors`), `components/forms` fields, first form `PasswordSheet` | #946 |
| 4.1b finance forms | DONE: party, category and money-account forms; new `FormControlField`, `FormSelect`, `FormPicker`, `FormSegmentedControl`, `FormCheckbox` in `components/forms/form-controls.tsx` | #957 |
| 4.1c org forms | DONE: `RoleEditor` and `BrandSettingsPage` on `useZodForm`, `applyServerErrors`, `FormKitField` (`#955`) | #960 |
| 4.1c catalog/people/finance forms | DONE: `CatalogEntryDialog` (`#963`), `StaffAddSheet` & `EmployeeProfileSection` (`#965`), `FinanceAccountForm` & `ProviderForm` (`#967`), `FinanceTipsPage` (`#969`), `ExpenseEditView` (`#971`) | #964, #966, #968, #970, #972 |
| 4.3 copy catalog | DONE: `lib/i18n.tsx` became `lib/i18n/{index.tsx,messages.ts,copy/<area>.ts}` (15 areas, one typed `MessageKey`, fa/en parity test); `OpenWorkspaceForm` copy moved into the catalog and its Persian exemption removed; catalogs are exempt from `check:size` | #952 |
| 4.4 server/client boundary | DONE: every `page.tsx` and `layout.tsx` is a server component; `(ops)/layout.tsx` renders `shell/OpsFrame.tsx`; `check:arch` rule `route-use-client`. Per-route `metadata` titles are not added, because the shell sets localized titles at run time | #948 |
| 6.1 render tests | DONE: `@testing-library/react` with happy-dom through the `bunfig.toml` preload; `test/render.tsx` exports `renderWithProviders` | #949 |
| 6.2a shell render tests | DONE: five source-reading tests in `shell/` replaced with render tests (`renderWithProviders`, `renderWithRouter`); `#956` | #961 |
| 2.3b privacy page | DONE: removes the 55 overrides on `/privacy` (866 → 811) | #958 |
| 1.5c remaining global CSS families | DONE: chart, wizard, catalog detail/form, inventory/profile, and shared (`app-content`, `sheet-*`, `chip-*`, `badge*`, `field-hint`, dead `.brand`/`.dialog`/`.row-action`) classes retired (`globals.css` 1,265 → 443 lines, 78 → 11 classes, `UNUSED_ALLOW` empty) | #1250–#1253, #1256 |
| 2.4 `@manovaspace/ui@^1.24.0`, gutter props, experimental tiles/pickers & Wave 2.3 burn-down | DONE: bumped `@manovaspace/ui` to `^1.24.0`, retired `[--page-gutter:0px]` & `[--ui-row-gutter:0.5rem]` via `RowList` `bleed`/`gutter`, adopted `FilePickerTrigger`/`PickerTrigger`/`SelectablePill`/`SelectableImageTile`/`ActionTile` (`raw-element` 18 → 9), and burned down `kit-look-override` 307 → 180 across 56 files via `size="touch"` / `size="icon-touch"` / `size="sm"` / `ToneBadge` / `iconProps` / `Row` defaults | #1258–#1262, #1264–#1268 |

Every slice is one issue, one branch, one PR (ADR-049, ADR-065), under about 400 changed lines where possible. Refactor slices must produce **zero** `ui:gallery` differences at 390, 768 and 1440; visual-fix slices attach before/after gallery shots.

### Wave 0: Baseline and guardrails (blocks everything else)

0.1 **Visual audit with the owner.** Run `bun run ui:gallery -- --storybook` on `main`, review every screen at 390/768/1440 with the owner, and record each defect (screen, width, what is wrong) in `docs/ui/visual-audit-2026-12.md`. Each defect gets an issue that names the wave that will fix it. This turns "some bad things" into a list we can close.

0.2 **Boundary lint.** Add a `check:arch` step (a small script in `scripts/`, or Biome `noRestrictedImports` per folder) that fails on: `lib`/`shared` importing `components`/`features`; `model/` or fetchers importing React; components importing `@tanstack/react-query` or `@falak/core` API client; one feature importing another's internals. Start with an allowlist of today's violations (shrink-only, same mechanism as `check-ui.allow.mjs`). Wire it into `bun run check:ui` and the pre-push hook.

0.3 **Size budget.** Add a `max-lines` check (400 for `.tsx`/`.ts`, catalogs and generated files exempt) with a shrink-only allowlist.

0.4 **Fix the two inverted imports now**: move `IconName` to `shared/ui/icon-names.ts` and `PartyStatusFilter` to the finance model.

0.5 **Rewrite `docs/FRONTEND_ARCHITECTURE.md`** to describe the target layout, the import rules and the styling path, and mark what is not migrated yet. Remove the arbitrary-value examples. Every later slice that moves a path named in `AGENTS.md` (non-negotiables 3, 6, 7 name `components/Icon.tsx`, `lib/i18n.tsx`, `components/page/ListPage.tsx`; the finance boundary names `lib/data/expenses.ts`) or in `docs/ui/rules.md` updates those files in the same PR.

### Wave 1: Styling foundation (low risk, high visual payoff)

1.1 **Delete dead CSS.** Remove the 57 unreferenced classes. Verify each with a source search for both the literal and template forms (`action-card--${tone}` is used dynamically, so check prefixes too) before deleting.

1.2 **Remove the fighting resets.** Delete the global `svg` size, `button` border/cursor and custom focus ring from `@layer base`; the kit sets these per component. Fix any icon that relied on the 1.35rem default by passing the kit `Icon` size. Gallery diff must show only intended changes.

1.3 **Retire specificity hacks.** Move the 3:1 `--input` contrast (WCAG 1.4.11) into `public/brand.tokens.json` / the token generator so `tokens.css` emits it, or, if every product needs it, into `@manovaspace/tokens` (see wave 5). Then delete `:root:root` and `.dark.dark`. Put product CSS in an explicit `@layer` order instead of relying on import order.

1.4 **One name per token.** Replace `--ink`, `--paper`, `--surface`, `--surface-soft`, `--line`, `--brand` with the kit names across code (codemod), delete the aliases, delete the duplicate `@theme inline` lines, and move `--faint`, `--line-strong`, `--danger-ink` into the token source with light and dark values. Target: zero hex in `globals.css`.

1.5 **Migrate the live BEM classes** (`activity-row`, `action-card--*` tones, `sheet-option`, `item-avatar--*`, `page`, `page-title`, `app-content`, …) to kit components or Tailwind layout utilities, one component family per slice. The tone palettes (`action-card--blue|coral|gold|green|slate`) become one `tone` prop on a shared `ToneIcon` built from kit status/category tokens.

### Wave 2: Kit look overrides (falak#438 burn-down)

2.1 **Classify the 909 overrides.** A script groups them by class (`min-h-11`, `size-11`, `text-destructive`, `font-semibold`, `cursor-pointer`, padding, radius, …). Expect most to collapse into fewer than 15 patterns.

2.2 **Per pattern, choose one fix**: delete it (the kit default is right), use an existing kit prop or variant, or open a design-system issue for the missing capability (wave 5) and keep a single allowance per file until it ships.

2.3 **Burn down by file, worst first**: `loading/Skeletons.tsx` (replace with kit `Skeleton` primitives), `ActivityPage.tsx`, `app/privacy/page.tsx` (use the kit prose/typography component), `RolesPage.tsx`, `AuditPage.tsx`, `ItemList.tsx`, `CatalogEntryDialog.tsx`, `LocationList.tsx`, `AppShell.tsx`, `InvitePage.tsx`, `ListToolbar.tsx`. Each PR lowers the allowlist counts; the shrink-only rule keeps them from coming back.

2.4 **Kill arbitrary-value hacks** (`[--page-gutter:0px]`, `[--ui-row-gutter:…]`, `[&>button…]`) by adding the matching kit props (`RowList inset={false}`, `ButtonGroup`, …).

2.5 **Thin the wrappers.** `components/ui.tsx` and `components/Sheet.tsx` keep only product composition (copy, analytics, defaults). Focus trapping, sizes and looks come from the kit; delete `FOCUSABLE_SELECTOR` once the kit `Sheet` traps focus (wave 5).

### Wave 3: Feature folders and data layer

3.1 **Create the skeleton** (`features/`, `shell/`, `shared/`) and path aliases (`@/features/*`, `@/shared/*`) in `tsconfig.json`. Move `shared` candidates first (`format`, `format-date`, `numerals`, `errors`, `query-client`, `api`, `kit-locale`), with re-export shims at the old paths that the boundary lint flags as deprecated.

3.2 **One feature per slice**, smallest first: `org` → `me` → `people` → `inventory` → `finance` (expenses, categories, accounts, providers, payments, parties). For each:
- Move its `lib/data/*`, `lib/<feature>-*.ts`, and `components/<feature>/*` into `features/<feature>/{api,model,components}`.
- Split each `lib/data` file into `api/keys.ts` (key factory), `api/fetchers.ts` (no React), `api/hooks.ts` (`useXxx`, `useXxxMutation` with invalidation through the key factory) and `model/mappers.ts`.
- Move the direct `useQuery` calls out of components into the feature's hooks.
- Make routes thin: `people/staff/[id]/page.tsx` (476 lines), `people/staff/page.tsx` (400), `people/kpi/page.tsx` (182), `people/payroll/page.tsx` (155) become ≤ 40-line routes that render a feature screen.
- Delete the shims for that feature at the end of the slice.

3.3 **Errors in one place.** One `shared/api/errors.ts` maps `OpsApiError` codes (`module_not_enabled`, `plan_limit_reached`, `forbidden`, …) to `InlineLoadError`/`SubscriptionNotice` props and to form field errors, replacing per-screen switches.

3.4 **API client decision (owner/tech lead).** Option A, recommended: configure the generated hey-api client as an instance with the auth interceptor (`createClient({ fetch: authenticatedRequest })`), generate the SDK bound to that instance, and shrink `packages/core/src/api/client.ts` to the few calls that need custom handling. This removes about 1,500 hand-written lines and keeps the API and web in lockstep with `openapi.yaml`. Option B: keep the hand-written client and add a contract test that every `OpsApiClient` method matches an operation in `openapi.yaml`. The 2026-11-14 401 bug came from the global client, not from generation itself, so option A is safe if the global client is never imported (add it to the boundary lint).

### Wave 4: Components, forms and copy

4.1 **Adopt `react-hook-form` + `zod`.** Add `shared/forms/` with a `useZodForm` helper and kit-bound field components (`FormTextField`, `FormAmountField`, `FormDateField`, `FormPicker`) and one `applyServerErrors(form, error)` helper. Migrate forms smallest first to prove the pattern (`MoneyAccountForm`, `PartyForm`), then `RecordFinancePaymentSheet`, `InvitePage`, and finally the wizards. Where schemas mirror API input, derive them from `@falak/core` generated types so drift fails the type check.

4.2 **Break up the monoliths** (one slice each, no behaviour change):
- `ExpenseWizard.tsx` (1,668): a `useReducer` state machine in `model/expense-wizard.ts` (unit-tested without React), one component per step, the shared wizard frame from `wizards/WizardComponents`.
- `InvitePage.tsx` (1,076), `PartyDetailSheet.tsx` (1,038), `ActivityPage.tsx` (734), `RolesPage.tsx` (728), `RecordFinancePaymentSheet.tsx` (682), `CatalogPage.tsx` (666), `ExpenseDetailView.tsx` (634), `CatalogEntryDialog.tsx` (542): split into container (data hooks), presentational pieces, and pure helpers in `model/`.
- `lib/data/expenses.ts` (1,151) and `expense-categories.ts` (957) split along keys/fetchers/hooks/mappers in wave 3.

4.3 **Split the copy catalog.** `lib/i18n.tsx` becomes `shared/i18n/` (provider, `useI18n`, interpolation, numerals) plus per-feature `copy/fa.ts` and `copy/en.ts`. Keep the single typed `MessageKey` by merging catalogs at build time, and keep the fa/en parity test. Move the two hard-coded strings in `OpenWorkspaceForm.tsx` into the catalog and remove its exemption from `no-hardcoded-persian.test.ts`.

4.4 **Server/client boundary.** Keep the authenticated screens client-rendered (auth is a browser token), but make every `page.tsx` a server component that exports `metadata` and renders one client feature screen. Only `(ops)/layout.tsx`'s session guard and the screens stay `"use client"`. This gives per-route titles and smaller route chunks without changing data flow.

### Wave 5: Shared Manova work (`manovaspace/design-system`, handbook)

Each item is a design-system issue and PR, released through Changesets (`manovaspace-release` skill), then consumed by Falak.

5.1 Interactive table row (design-system#136), which removes most `raw-element` allowances.
5.2 Touch-target size on `Button`/`IconButton` (`size="touch"`, 44 px), which replaces the `min-h-11` / `size-11` overrides.
5.3 `Skeleton` primitives (`Skeleton.Text`, `.Avatar`, `.Row`) used by `Skeletons.tsx`.
5.4 Focus trap and return-focus inside kit `Sheet`, so `components/Sheet.tsx` drops its own.
5.5 `RowList inset` / gutter prop and `ButtonGroup`, replacing the arbitrary CSS-variable classes.
5.6 Form field adapters for `react-hook-form` (`Controller`-based) in the kit, so every Manova product shares them.
5.7 3:1 form-control border contrast (`--input`) in `@manovaspace/tokens`, if the design-system owner agrees it is a kit default.
5.8 Handbook: add the import-direction rules and the "tokens → kit → layout utilities" styling path to `handbook/docs/orbit/guides/ui-rules.md`, so other products start clean.

Waves 1–4 do not wait for wave 5: each gap keeps a single allowance with the issue link until the kit release lands.

### Wave 6: Tests that test behaviour

6.1 Add `@testing-library/react` with `happy-dom` to `bun test` (preload in `bunfig.toml`), plus a `renderWithProviders` helper (i18n, query client, kit locale).
6.2 For each of the 92 source-reading test files, move the rule to where it belongs: a structural rule (no `aria-label` template, no table on the expense list, no toasts, no raw palette) becomes a `check:ui`/Biome/GritQL rule; a behaviour rule becomes a render test (rows expose their visible text as the accessible name, the sheet resets to detail on close, …). Delete the source test in the same PR that adds the replacement.
6.3 Storybook: a story per shared component and per screen state (loading, empty, error, blocked); `ui:gallery` stays the visual regression gate.
6.4 Keep the pure unit tests in `model/` as they are; they are the healthy part of the suite.

### Wave 7: Console

Apply waves 1, 3 and 4 to `apps/console` at its smaller scale. Move the i18n mechanism and the token generation into a shared workspace package (`packages/web-shared` or `@manovaspace/ts` if it is product-agnostic), so web and console stop carrying copies of `i18n.tsx` provider code and `tokens.generated.ts`. Split `UserDetail.tsx` and `TenantDetailView.tsx`.

## Handoff: remaining slices (2026-12-06)

This section is the work queue for the next agent. Do the slices in this order. Each slice is one issue, one branch, one PR (ADR-049, ADR-065). The issue body is the full brief. Write the issue before you start a slice that has no issue. Keep at most three issues labelled `in-progress`.

### Open now

(none — #958, #955, and #956 are merged.)

### Next, in order

4. **4.1c forms (done):** `CatalogEntryDialog`, `StaffPage`/`EmployeeProfileSection`, `ExpensePartyForms`, `FinanceTipsPage`, `ExpenseEditView`, invite forms, login form, `ExpenseWizard`, `MovementWizard`, and `AdjustWizard` are done (#964, #966, #968, #970, #972, #984, #985, #986, #994, #995). Wave 4 (#881) is complete.
5. **6.2 source-reading tests (done except documented CSS/arch/lib guards):** 30 test files still call `readFileSync` (documented CSS/arch/lib checks; `shell/`, `components/`, `features/*`, and `app/` converted in #983, #996, #997, #1006, #1008, #1015, #1019, #1026).
6. **2.3 look-override burn-down (top 25 non-wrapper files + `Dialog.tsx`, `Sheet.tsx`, `ListToolbar.tsx`, `ProfilePage.tsx` done):** `ActivityPage.tsx` 66 → 2, `Skeletons.tsx` 49 → 2, `AuditPage.tsx` 42 → 1, `RolesPage.tsx` 47 → 4, `ItemList.tsx` 39 → 5, `LocationList.tsx` 30 → 4, `AppShell.tsx` 30 → 8, `ListToolbar.tsx` 28 → 13 → 12 (#1115), `CatalogItemFields.tsx` 26 → 2, `Dialog.tsx` 21 → 12, `ExpensePaymentsTimeline.tsx` 19 → 3, `Sheet.tsx` 17 → 4 (#1114), `MemberListItems.tsx` 15 → 2, `ExpenseEditView.tsx` 14 → 0, `AccountAccessSheet.tsx` 14 → 7, `AccountActions.tsx` 13 → 4, `AppDrawer.tsx` 13 → 3, `ExpenseHistoryView.tsx` 12 → 0, `DetailsStep.tsx` 12 → 0, `ExpenseRevisionView.tsx` 11 → 1, `PendingInvites.tsx` 11 → 7, `ExpenseRowsSkeleton.tsx` 9 → 1, `InvitePage.tsx` 9 → 3, `list-results.tsx` 9 → 1, `WizardComponents.tsx` 8 → 1, `ExpenseLightbox.tsx` 8 → 4, `ProfilePage.tsx` 7 → 4 (#1116) (#981, #993, #1004, #1005, #1007, #1016, #1017, #1018, #1027, #1029, #1030, #1038, #1041, #1042, #1050, #1052, #1053, #1061, #1062, #1063, #1075, #1076, #1087, #1088, #1098, #1114, #1115, #1116). `@manovaspace/ui` bumped to `^1.21.0` (#1085); `InlineLoadError` retry fixed (#1096); `PasswordField`/`ServerUnavailable` touch targets fixed (#1099, gallery `smallTargets` 24 → 16). Run `node scripts/classify-look-overrides.mjs` for the remaining 311 allowances across 91 files (top remaining: `Dialog.tsx` 12, `ListToolbar.tsx` 12, then 8 and below).
7. **1.5 live CSS families (done):** `report-card` (#1028), `section-block` / `section-heading` (#1037), `management-list` / `management-row` (#1051), `review-*` / `split-card` (#1060), `swatch` / `swatch-row` (#1072), `item-avatar--*` (#1086), `touch-target*` (#1097), and `page`, `page-back`, `page-title` (#1113) are all retired.
8. **2.4 arbitrary values & 2.5 thin wrappers:** `@manovaspace/ui` is bumped to `^1.24.0`, `[--page-gutter:0px]` and `[--ui-row-gutter:0.5rem]` are retired (#1258), experimental tiles/pills/pickers adopted (`raw-element` 18 → 9, #1259), and `kit-look-override` burned down 307 → 178 across 58 files (#1260–#1262, #1264–#1268, plus `.falak-skeleton` retired via `data-slot="skeleton"`, `ExpenseWizardPickersSheets` `[&>button]:flex-1` moved to `PartyFormFooter`, `CatalogTableRows` `TableCell` overrides moved to inner wrappers, and `LoginPage` redundant overrides removed). Remaining: `LanguageSettings` `[&>button...]`, `components/Sheet.tsx` migration to kit `ResponsiveSheet` (currently blocked on `ResponsiveSheet` lacking `onBack`, `actions`, `tabIndex={-1}` heading, `stickySubheader`, and `lockHeight`), `components/ui.tsx`, and remaining `kit-look-override` entries (`node scripts/classify-look-overrides.mjs`). Tracked in #1257.
9. **6.3 stories (done, Wave 6 #882 closed):** a story per screen state (loading, empty, error, blocked) across Inventory (#1040), Finance (#1065), Org & People (#1077), Workspace (#1090), and Auth (#1111).
10. **Wave 7 console (done, #883 closed):** `UserDetail.tsx` and `TenantDetailView.tsx` split (#1049); shared i18n provider and token generation extracted into `@falak/web-shared` (#1078).
11. When a wave is complete, comment on its wave issue (#877–#883) and close it. Update the progress table above and the plan 004 row in `plans/README.md` after each merge.

### Blocked on the owner

- **0.1 visual audit:** needs the owner to review the gallery.
- **1.3 specificity hacks** and the token work in wave 5: need a design-system release. A design-system release needs the owner's npm 2FA. Do not publish.

### How to deliver a slice

1. Create a worktree from `origin/main` on a topic branch (`refactor/<name>`, `test/<name>`, `docs/<name>`). Run `bun install --frozen-lockfile` in it.
2. Implement the slice. Keep every file at 400 lines or fewer.
3. Run all gates from the repository root and check the exit codes: `bun run lint`, `bun run check:ui`, `bun run typecheck`, `bun run test`, `bun run build`. After `bun run build`, run `git checkout apps/console`, because the build rewrites `apps/console/src/app/tokens.css`.
4. For a refactor slice, compare the Storybook gallery with `main`: run `bun run build-storybook`, then `bun run ui:gallery -- --storybook --no-fail`, then compare the sha256 of the shots in the newest `.ui-gallery/*/shots/` folder with a run on `main`. The `brand-settings` and `roles` fa 390 px shots are flaky: they take one of two values between builds of the same commit. Any other difference is a regression. Delete `apps/storybook/storybook-static` after the run.
5. Commit with a Conventional Commit message. Never commit on `main` and never use `--no-verify`. The pre-push hook runs the secret scan, lint, typecheck, tests and selfcheck.
6. Push the branch. Create the PR with `o pr create`. The PR body ends with `Closes #<issue>`.
7. Run `gitleaks detect --source . --log-opts="origin/main..HEAD" --redact`. Then merge with `o pr merge <n> --method squash --override "local gates green; secret scan runs only on release branches (ADR-076), gitleaks clean on range"`.
8. Comment on the issue with what changed and the gate results.

### Conflicts that repeat

- `scripts/check-ui.allow.mjs` and `scripts/check-size.mjs` change in many slices. When both sides only removed allowlist lines, keep only the lines that both sides kept.
- Tests that read `lib/i18n.tsx` no longer work: the catalog is `lib/i18n/messages.ts` and `lib/i18n/copy/<area>.ts`. Check keys against the `messages` object, not against source text.

## Order and parallelism

```text
Wave 0 ──► Wave 1 ──► Wave 2 ─────────────┐
   │                                       ├─► Wave 6 ─► Wave 7
   └──────► Wave 3 ──► Wave 4 ─────────────┘
Wave 5 runs alongside from the start (design-system repo).
```

- Waves 1–2 (styling) and 3–4 (structure) touch different concerns but the same files. Run them in parallel only per feature: never two open PRs on the same feature folder.
- Up to three slices in flight (ADR-049 `in-progress` limit).
- New money milestones (M2 UI onward) are built in the target structure from the first PR, even before their module is migrated.

## Verification for every slice

```bash
bun run test
```

```bash
bun run typecheck
```

```bash
bun run check:ui
```

```bash
bun run ui:gallery -- --storybook
```

- Allowlist counts and the metrics table only go down.
- Refactor slices: zero gallery differences at 390, 768 and 1440 px.
- Visual-fix slices: before/after shots in the PR, and the matching `visual-audit` issue closed.

## Out of scope

- Backend changes, except the OpenAPI client generation in 3.4.
- New product behaviour or layout. Anything that changes what users see goes through `docs/ui/decisions.md` and owner approval first.
- Replacing Next.js, TanStack Query, Tailwind or the kit.

## Open decisions for the owner

1. Approve the target folder layout and import rules (wave 0.2 and 3).
2. API client: generated SDK instance (A, recommended) or hand-written client with a contract test (B).
3. The screens and widths that look wrong to you today, for the wave 0.1 audit.
4. Whether `--input` contrast and touch-target sizing become kit defaults for every Manova product (wave 5.2, 5.7).
