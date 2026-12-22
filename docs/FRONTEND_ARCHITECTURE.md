# Falak web: architecture

Status: rewritten on 2026-12-06 for [plan 004](../plans/004-frontend-architecture.md), wave 0.5.
Sections 2 and 5 describe the code as it is. Section 3 is the target. Section 6 says what is not
migrated yet. Enforced rules are listed in section 4 with the script that checks them.

Owner of the UI rules: [`docs/ui/rules.md`](ui/rules.md). Owner of product decisions:
[`docs/ui/decisions.md`](ui/decisions.md). If this file and the code disagree, fix one of them in
the same pull request.

---

## 1. Principles

1. **Kit first.** Components come from `@manovaspace/ui`. Icons come only through
   `components/Icon.tsx`. A missing kit capability is fixed in the design system, then adopted.
2. **Tokens only.** Colours, sizes and fonts come from semantic tokens. No hex, no raw palette
   classes (`bg-blue-500`), no arbitrary Tailwind values (`w-[22px]`, `text-[11px]`).
   The only exception is a width or height computed at runtime, set with inline `style`.
3. **Logic is separate from presentation.** `lib/` holds pure logic and typed data access.
   `components/` holds what the screen shows. Import direction is in section 4.
4. **The server decides.** The browser never decides authorization. Inventory, transactions,
   identity and People are read and written through the authenticated API.

---

## 2. Current layout

```text
apps/web/src/
├── app/                      Next.js App Router: routes, layouts, providers, globals.css,
│                             tokens.css (generated), proxy.ts (tenant host lookup)
├── shell/                    The app frame: AppShell, navigation, module launcher, org switcher and picker,
│                             alerts, and the access screens (pending, not a member, module unavailable)
├── components/               Shared UI used by more than one feature (see below)
├── features/                 Feature folders: `org/` (overview, members, settings, branding, access review, data), `me/` (account page), `people/` (staff, payroll, KPI, work-logs), `inventory/` (home, items, locations, catalog, history, reports), `finance/` (transactions, parties, accounts, providers, payments, cheques, reports, imports, tips), `assets/`, `sales/`, `discrepancies/`; each keeps its server data in `api/` and `model/`
├── shared/                   Cross-feature code: format, format-date, numerals, errors, api client, query client, query keys, prefetch, kit locale, saved notice, forms
├── lib/                      Logic: store types, i18n, list state, tenant, branding
│   ├── list/                 List state and the ListResults error panel
│   ├── branding/             Tenant palette, logo and document helpers
│   └── tenant/               Host to tenant mapping (never authorizes)
├── modules/                  Module manifests (inventory, finance, people, org) and registry
└── public/                   brand.tokens.json (source of the token files)
```

### Routes

Route groups separate the sign-in pages from the signed-in shell. `app/(ops)/layout.tsx` renders the client frame in `shell/OpsFrame.tsx`.

Route files are server components. Only `app/error.tsx` and `app/global-error.tsx` are client components, because Next.js requires it. A route awaits its `params` and passes the ids to one client screen in `features/` or `shell/`. A route that renders a screen which reads search params keeps a `Suspense` boundary above that screen.

| Path | Route file |
| --- | --- |
| `/login`, `/invite` | `app/(auth)/login`, `app/(auth)/invite` |
| `/` | `app/(ops)/page.tsx` (all modules) |
| `/me` | `app/(ops)/me` |
| `/finance` and children | `app/(ops)/finance`: `accounts`, `categories`, `categories/[id]`, `cheques`, `cheques/books`, `cheques/calendar`, `cheques/guarantees`, `current-accounts`, `transactions`, `imports`, `payments`, `periods`, `providers`, `reports`, `tips` |
| `/inventory` and children | `app/(ops)/inventory`: `items`, `locations`, `catalog/[kind]`, `history`, `history/[id]`, `reports` |
| `/people` and children | `app/(ops)/people`: `kpi`, `payroll`, `staff`, `staff/[id]`, `work-logs` |
| `/org` and children | `app/(ops)/org`: overview at `/org`, plus `access-review`, `audit`, `brand`, `data`, `mcp`, `members`, `parties`, `plan`, `roles` |
| `/sales`, `/discrepancies` | `app/(ops)/sales`, `app/(ops)/discrepancies` |
| `/privacy`, `/tenant-not-found`, `/tenant-unavailable`, `/falak-home` | `app/...` |

Old paths (`/activity`, `/catalog`, `/reports`, `/team`, `/expenses`, `/finance/expenses`, `/settings`, `/profile`,
`/people/:id`) exist only as redirects in `next.config.ts`. `lib/legacy-routes.test.ts` checks them.

### Components

Folders under `components/`: `auth`, `loading`, `page` (`AppListPage`), `wizards` (the shared wizard
pieces: `WizardComponents`, `StepContent`, `EntityPicker`). Every feature screen lives in `features/`.

Top-level files are UI that more than one feature or the shell uses: `Sheet`, `Dialog`, `Icon`,
`ItemAvatar`, `PriceValue`, `ModuleHomeGrid`, `AttentionStrip`, `NotAllowed`, `GateScreen`,
`TenantLogo`, `shell-org` (the active organization context), and the sign-in screens (`LoginPage`,
`auth/`). The app frame lives in `shell/`; only `app/` routes import it.

### Data flow

```text
route page ─▶ component ─▶ hook in features/<name>/api ─▶ opsApi (shared/api.ts, OpsApiClient from @falak/core) ─▶ Go API
                                   │
   features/inventory/use-inventory-store.ts builds the inventory read model
   (useInventoryStore); lib/store.ts holds only the shared domain types
```

- Reads are TanStack Query queries. Every key starts with a root from `shared/query-keys.ts`
  (`queryRoots`); each data area builds its key factory on its root. A write that must refresh
  another feature's data invalidates that feature's root, never a deeper key.
- Writes post to the API and invalidate the matching query keys when they succeed.
  There is no optimistic local copy and no fallback in the browser. A submit is never queued offline.
- A balance the user may not see is *unknown*, not zero. The UI hides the figure and the server's
  stock check decides.
- Error copy is chosen in one place. Each area describes its failures as a table (its machine codes,
  copy by HTTP status, a fallback) and calls `errorCopyKey` in `shared/errors.ts`. The area's codes win,
  then the refusals every screen names the same way (subscription suspended or expired, plan limit,
  module not in plan), then the status, then the fallback. The English server message is never shown.
  Screens test a status only through `isNotFound` and `isForbidden`.
- A failed read shows the `ListResults` error panel (`role="alert"`). A failed submit shows the
  wizard's error action with Retry.
- People is one versioned API document per organization (`GET/PUT /api/v1/people/state`), read through `@falak/people`.

### Tenant host

`proxy.ts` maps the `Host` header to a tenant before a page renders. The host only selects and brands
the tenant. The API still scopes every request by the `org` claim of the access token.

---

## 3. Target layout (wave 3.2 done: every feature screen and its data moved, `shell/` created)

```text
apps/web/src/
├── app/           routes only: thin pages that render one feature screen
├── shell/         AppShell, navigation, module launcher, org switcher, boot and error screens
├── features/      one folder per feature; each owns its components, hooks and data mapping
│   ├── org/
│   ├── me/
│   ├── people/
│   ├── inventory/
│   └── finance/   transactions, categories, accounts, providers, payments, parties
├── shared/        cross-feature code: format, numerals, errors, query client, api, locale, forms
└── lib/           pure logic with no React import (unchanged in role)
```

Each feature keeps its server data in two folders:

```text
features/<name>/
├── api/
│   ├── keys.ts        key factories for the feature, built on queryRoots
│   ├── <area>.ts      hooks (useQuery, useMutation) for one data area, invalidating through keys.ts
│   └── <area>.fetchers.ts   request and response shaping with no React, when an area needs it
└── model/
    └── <area>.ts      pure types, mappers and rules; unit-tested without React
```

The plan's single `fetchers.ts` and `hooks.ts` per feature become one file per data area,
because finance alone has more than 2,000 lines of data code and every file stays under the
400-line budget. Another feature uses these hooks only through `features/<name>/index.ts`.

Imports stay relative, the repo convention. The `@/*` alias in `tsconfig.json` already maps to `src/*`,
so no alias is added. Modules move without re-export shims: every importer moves in the same pull request.

Features move one at a time, smallest first: `org`, `me`, `people`, `inventory`, `finance`.
Each move is its own pull request with zero `ui:gallery` differences at 390, 768 and 1440 px,
unless the change is a visual fix with before and after shots.

---

## 4. Rules and where they are enforced

| Rule | Enforced by | Status |
| --- | --- | --- |
| `lib/` does not import `components/` | `check:arch` (`lib-no-components`) | Enforced. 0 exceptions |
| Components (`components/**` and feature `.tsx` files) do not import `@tanstack/react-query`; a feature reads server state through a hook in a `.ts` file of that feature | `check:arch` (`components-no-query-client`) | Enforced. 0 exceptions. A row that warms its detail on hover calls `usePrefetch()` (`shared/use-prefetch.ts`) with the feature's query options |
| Files stay at or under 400 lines (tests, `lib/i18n.tsx` and `lib/tokens.generated.ts` exempt) | `check:size` | Enforced. 31 files grandfathered at their current length |
| No hex colours, raw palette classes, arbitrary font sizes or arbitrary pixel values | `check:ui` | Enforced. Look overrides are allowlisted (wave 2) |
| Inline `style` only for computed widths | `check:ui` (`inline-style`) | Enforced |
| Raw `button`, `input`, `select`, `table`, `textarea` elements | `check:ui` (`raw-element`) | Enforced with issue links |
| `shared/` does not import `components/` or `modules/` | `check:arch` (`shared-no-components`) | Enforced. 0 exceptions |
| Every query key starts with a root from `shared/query-keys.ts`; no key is a string literal | `shared/query-keys.test.ts` | Enforced. 0 exceptions |
| A feature's `model/` files, `api/*.fetchers.ts` and `api/keys.ts` do not import React, TanStack Query or the kit | `check:arch` (`feature-model-pure`) | Enforced. 0 exceptions |
| Screens (`.tsx` in `features/`, `shell/`, `components/`) never read `OpsApiError`; error copy comes from `errorCopyKey` and the status helpers in `shared/errors.ts` | `shared/errors.test.ts` | Enforced. 0 exceptions |
| Only `app/` routes and the shell import `shell/` | `check:arch` (`shell-only-from-app`) | Enforced. 0 exceptions |
| `app/**/page.tsx` and `app/**/layout.tsx` do not start with `"use client"` | `check:arch` (`route-use-client`) | Enforced. 0 exceptions |
| `lib/`, `shared/` and `modules/` do not import `features/` | `check:arch` (`lower-layers-no-features`) | Enforced. 0 exceptions |
| `components/`, `shell/` and other features import a feature only through `features/<name>/index.ts`; `app/` routes may render a feature screen directly | `check:arch` (`feature-public-api`) | Enforced. 0 exceptions |
| No web file imports the generated global client (`@falak/core/api/generated/client`, including `client.gen` and `client/...`), tests included. Type-only imports from `@falak/core/api/generated` stay allowed | `check:arch` (`no-generated-global-client`) | Enforced. 0 exceptions |
| Non-test files outside `shared/` do not import the core API client (`@falak/core/api/client`); they use `opsApi` from `shared/api.ts` and feature hooks. Error helpers (`apiErrorCode`, `OpsApiError`) and domain helpers from the `@falak/core` root stay allowed. Tests may build a client over a fake request | `check:arch` (`api-client-from-shared`) | Enforced. 0 exceptions |
| Finance screens (`features/finance/`) decide through the capability manifest (`useCan()` or `can(...)`), never `usePermissions()`, `permissions.has(...)`, `permissions.includes(...)` or `hasPermission(...)`. The server still enforces every call (IAM design section 8) | `features/finance/permission-strings.test.ts` | Enforced. 0 exceptions |

All allowlists are shrink-only. A file may keep its exact current count. More than that fails.
Fewer than that fails as stale until the entry is lowered or removed, so each pull request that
fixes a file also shrinks its allowlist entry.

Run the checks with `bun run check:ui` (which runs `check:arch` and `check:size`). The pre-push hook runs it on every push that changes TypeScript (`scripts/prepush.sh`). Script tests run with `bun run test:scripts`.

---

## 5. Styling path

1. **Source.** `apps/web/public/brand.tokens.json` is the source. `bun run tokens` (in
   `apps/web`) writes `src/app/tokens.css` and `src/lib/tokens.generated.ts`. Do not edit those by hand.
2. **Kit.** `app/globals.css` imports `@manovaspace/ui/styles.css` first, then `tokens.css`, then
   `tailwindcss`. The kit supplies the component looks.
3. **Theme mapping.** `@theme` and `@theme inline` in `globals.css` name the semantic colours
   used by Tailwind classes (`bg-primary`, `text-muted-foreground`, `border-border`).
4. **Base layer.** `@layer base` holds only element policy: box sizing, the page background,
   the pointer on buttons, the focus outline, and the disabled state. Tailwind preflight already sets
   form-control font, colour and border, so the app does not repeat them.
5. **Components.** Use semantic classes and kit components. Layout uses Tailwind utilities that
   map to the scale; a size that has no class goes to the design system as a request, not to an
   arbitrary value.

Known exceptions that are still in the code:

| Exception | Retired by |
| --- | --- |
| `:root:root` and `.dark.dark` specificity hacks, and the 3:1 `--input` contrast set in `globals.css` | wave 1.3 |
| Aliases `--ink`, `--paper`, `--surface`, `--surface-soft`, `--line`, `--brand`; hex values in `globals.css` | wave 1.4 |
| Live BEM classes (`activity-row`, `sheet-option`, `item-avatar--*`, `page`, `page-title`, `app-content`) | wave 1.5 |
| 909 kit look overrides in 76 files (`check-ui.allow.mjs`) | wave 2 |
| Arbitrary values allowed in `biome.json` (`--page-gutter:0px`, `--ui-row-gutter`, `max-h-[70vh]` and similar) | wave 2.4 |

### Wave 1.5: live global classes

Wave 1.5 starts from the unreferenced-class sweep (issue #929). `node scripts/css-usage.mjs`
counts each class in `apps/web/src/app/globals.css` against the product source (string and
template literals, with dynamic prefixes), `apps/storybook`, `packages` and the built UI kit.
`--unused` lists the classes with no reference, `--json` gives the full table, and
`--check` runs inside `bun run check:ui`. After the sweep, 111 classes are live in 76 families.
Migrate one family per slice, from the table below, and remove its rules as the kit or Tailwind
takes over.

The 8 classes below have no reference in the source, but a test reads their text in
`globals.css`, so they stay. The allowance is in `UNUSED_ALLOW` in `scripts/css-usage.mjs`.
Each one goes when its test assertion moves to the kit or to the family migration:

| Class | Asserted by |
| --- | --- |
| `action-card` | `reduced-motion.test.ts` (`.action-card:hover`) |
| `action-card__arrow`, `activity-row__arrow` | `ListComponentsLocale.test.ts` (RTL mirror) |
| `action-grid`, `activity-row`, `entity-card` | `ListComponentsLocale.test.ts` (rule text); `entity-card` also `InventoryPage.test.ts` |
| `dialog-backdrop` | `reduced-motion.test.ts` (motion block) |
| `toolbar` | `ui.test.ts` (`.toolbar .search-field` rule) |

Live families. Reference counts include matches from dynamic class prefixes.

| Family | Classes | Refs | Product folders (apps/web/src) | Other sources |
| --- | ---: | ---: | --- | --- |
| `page` | 1 | 234 | app/(ops)/inventory/catalog, app/(ops)/inventory/history/[id], app/(ops)/me +18 | kit, packages/core, packages/versioning, storybook |
| `dark` | 1 | 148 | app, features/org/branding, lib +1 | kit, storybook |
| `field` | 2 | 44 | features/finance/transactions, features/inventory, lib | kit, packages/core |
| `brand` | 1 | 25 | app, components/auth, components/loading +4 | kit, packages/core, storybook |
| `dialog` | 1 | 24 | components, shell | kit, packages/versioning, storybook |
| `touch-target` | 1 | 24 | features/finance/transactions, features/inventory, features/me +3 | - |
| `ui-row` | 1 | 19 | - | kit |
| `badge` | 5 | 16 | components, features/inventory | kit, packages/core |
| `chart-tone` | 5 | 15 | features/inventory | - |
| `item-avatar` | 7 | 14 | components, features/inventory | - |
| `catalog-detail` | 5 | 10 | features/finance/transactions, features/inventory | - |
| `section-block` | 1 | 9 | features/finance/transactions, features/inventory | - |
| `avatar` | 1 | 8 | features/me | kit |
| `page-back` | 1 | 8 | features/finance/transactions, features/inventory, features/people | - |
| `activity-row` | 1 | 2 | features/inventory | - |
| `section-heading` | 1 | 7 | features/inventory | - |
| `field-hint` | 1 | 6 | features/inventory | kit |
| `detail-cards` | 1 | 5 | features/finance/transactions, features/inventory | - |
| `touch-target-field` | 1 | 5 | components, features/finance, features/finance/parties | - |
| `adjust-strip` | 4 | 4 | features/inventory | - |
| `balance-value` | 1 | 4 | components/wizards, features/inventory | - |
| `detail-summary` | 2 | 4 | features/inventory | - |
| `draft-card` | 4 | 4 | features/inventory/wizards/movement | - |
| `management-row` | 1 | 4 | features/inventory | - |
| `report-card` | 2 | 4 | features/inventory | - |
| `allocation-label` | 1 | 3 | features/inventory/wizards/movement | - |
| `detail-grid` | 1 | 3 | features/inventory | - |
| `list-dot` | 1 | 3 | features/inventory | - |
| `row-action` | 1 | 3 | lib | kit |
| `search-field` | 1 | 3 | components/wizards, features/inventory | - |
| `sheet-option` | 1 | 1 | components | - |
| `swatch` | 1 | 3 | features/inventory, lib, modules/org | - |
| `ui-row-list` | 1 | 3 | - | kit |
| `activity-list` | 1 | 2 | features/inventory | - |
| `allocation-row` | 1 | 2 | features/inventory/wizards/movement | - |
| `chart-dot` | 1 | 2 | features/inventory | - |
| `chip-enter` | 1 | 2 | components | - |
| `dialog-open` | 1 | 2 | features/inventory | - |
| `location-row` | 1 | 2 | features/inventory | - |
| `management-list` | 1 | 2 | features/inventory | - |
| `profile-card` | 2 | 2 | features/me | - |
| `allocation-head` | 1 | 1 | features/inventory/wizards/movement | - |
| `app-content` | 1 | 1 | shell | - |
| `catalog-form` | 1 | 1 | features/inventory | - |
| `chart-column` | 1 | 1 | features/inventory | - |
| `chart-hint` | 1 | 1 | features/inventory | - |
| `chart-labels` | 1 | 1 | features/inventory | - |
| `chart-legend` | 1 | 1 | features/inventory | - |
| `chart-plot` | 1 | 1 | features/inventory | - |
| `chart-segment` | 1 | 1 | features/inventory | - |
| `chart-stack` | 1 | 1 | features/inventory | - |
| `check-row` | 1 | 1 | features/inventory | - |
| `chip-leave` | 1 | 1 | components | - |
| `count-panel` | 1 | 1 | features/inventory/wizards | - |
| `difference-row` | 1 | 1 | features/inventory/wizards | - |
| `draft-group` | 1 | 1 | features/inventory/wizards/movement | - |
| `draft-list` | 1 | 1 | features/inventory/wizards/movement | - |
| `falak-skeleton` | 1 | 1 | features/inventory/model | - |
| `list-page-frame` | 1 | 1 | components/page | - |
| `location-grid` | 1 | 1 | components/wizards | - |
| `page-title` | 1 | 1 | components | - |
| `review-card` | 1 | 1 | features/inventory/wizards/movement | - |
| `review-context` | 1 | 1 | components/wizards | - |
| `review-line` | 1 | 1 | features/inventory/wizards/movement | - |
| `review-list` | 1 | 1 | features/inventory/wizards/movement | - |
| `scrollbar-none` | 1 | 1 | components | - |
| `sheet-list` | 1 | 1 | components | - |
| `split-card` | 1 | 1 | features/inventory/wizards/movement | - |
| `success-mark` | 1 | 1 | components/wizards | - |
| `swatch-row` | 1 | 1 | features/inventory | - |
| `touch-target-group` | 1 | 1 | features/inventory | - |
| `touch-target-text` | 1 | 1 | features/people | - |
| `transaction-line` | 1 | 1 | features/inventory | - |
| `transaction-lines` | 1 | 1 | features/inventory | - |
| `transform-view-box` | 1 | 1 | components/auth | - |

---

## 6. Not migrated yet

- Wave 3.4 decides the API client (generated SDK bound to the authenticated instance, or the hand-written client with a contract test).
- Forms: `features/me/PasswordSheet.tsx` uses the shared form layer (section 10). The other forms
  still use local state. Move each one onto that layer.
- Wave 4 split the two largest product files: `TransactionWizard.tsx` (1,662 lines) is now a 360-line
  entry point with step components and `use-transaction-wizard-*` hooks, and `InvitePage.tsx` (1,076)
  is a 251-line page over `components/auth/invite/`.
- Copy: strings live in `lib/i18n.tsx` (`fa` and `en`). Wave 4 splits that catalog by area.
- Behaviour tests replace the source-text tests in wave 6.
- Console app (`apps/console`) is wave 7.

---

## 7. Loading states

Pieces live in `components/loading/`: `LoadingSpinner`, `BootScreen`, `Skeletons`,
`ServerUnavailable`.

- Keep the shell mounted while data loads. Fill the content area with a skeleton, not a blank page.
- A skeleton matches the final layout's heights and widths.
- A refresh that keeps the previous rows shows a small spinner next to the count after 300 ms, not a skeleton.
- Route `loading.tsx` files cover route transitions only. Data loading belongs to the page.
- Wave 2.3 replaces `Skeletons.tsx` with the kit `Skeleton` once it exists in the design system (wave 5).

---

## 8. Navigation

- Each module manifest (`modules/*/manifest.ts`) lists sections. A section may set `pinned` (slots 1 to 5,
  at most five per module). `modules/manifests.test.ts` checks this.
- Phone (below the large breakpoint): a fixed bottom bar (`ModuleNavbar`), with an equal-width slot per pinned section.
- Desktop: a compact bar under the shell header, with the same sections as links.
- The bar is hidden when fewer than three sections are pinned; `ModuleHomeGrid` is the navigation then.
- Active item: `aria-current="page"`.

---

## 9. Layout rules

- Pages use `max-w-7xl`; lists use `max-w-6xl`. Lists render through `components/page/AppListPage.tsx`,
  cards below the large breakpoint and a table from it.
- Verify every screen at 390 and 768 px before 1440 px, in RTL, with 44 px touch targets.

Full UI rules and the definition of done for UI changes: [`docs/ui/rules.md`](ui/rules.md).

---

## 10. Form pattern

Forms use `react-hook-form` with a `zod` schema. The code lives in two folders.

- `shared/forms/` holds the logic: `useZodForm` and `applyServerErrors`. It has no UI. Import from
  `shared/forms`.
- `components/forms/` holds the kit-bound fields: `FormTextField`, `FormPasswordField`,
  `FormRootError` and `useFormRootMessage`. Import from `components/forms`. The fields use the kit
  `FormField` and `FormItem`. `FormPasswordField` renders `components/auth/PasswordField`.

**Schemas** live in the feature `model/` folder, for example `features/me/model/password-form.ts`.
A schema is a plain `.ts` file. It does not import React or the kit. Test it with unit tests.

**Messages** are `MessageKey` values from `lib/i18n.tsx`. A schema never holds display text. The
field components translate the key with `t()` when they render. Text that is not a key is shown as
it is.

**Submit** goes through `useZodForm(schema, options)`, which returns `{ form, submit }`. Validation
runs on submit. After a failed submit, the first invalid field receives focus through
`form.setFocus`. Then the optional `onInvalid` callback runs. Use it to set the form-level message.

**Form-level messages** come from the `root` error. `FormRootError` renders it. Set
`showError={false}` on the field components when the form shows one message for all fields.

**Server errors** go through `applyServerErrors(form, error, options)`. It sets `root` from
`errorCopyKey` in `shared/errors.ts`. It sets a field error only for a detail key that the caller
maps. The English text from the API is never shown. The API does not send field-level details
today, so no field maps yet.

New forms use this layer. Do not keep form values or form errors in `useState`.
