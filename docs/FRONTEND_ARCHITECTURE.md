# Falak: Frontend Architecture & Route Map

Describes the current web implementation, which is being redesigned.

This document outlines the architecture, routing structure, state management, and backend integration patterns of `@falak/web`.

---

## 1. Route Topology (Next.js 16 App Router)

The application utilizes Next.js App Router route groups to decouple public authentication from the authenticated operational shell:

```text
apps/web/src/app/
├── layout.tsx                     # Global RootLayout (Vazirmatn next/font self-hosting; default dir="rtl", the stored locale switches to en/ltr before paint)
├── tenant-not-found/page.tsx      # TenantNotFoundPage
├── tenant-unavailable/page.tsx    # TenantUnavailablePage
├── (auth)/
│   └── login/page.tsx             # /login -> LoginRoutePage (LoginPage, Orbit sign-in)
└── (ops)/
    ├── layout.tsx                 # Persistent AppShell (NavRail, ShellHeader, AppVersionToast, session guard, wizards)
    ├── page.tsx                   # / -> AllModulesPage
    ├── me/page.tsx                # /me -> MeRoute (ProfilePage, LanguageSettings, WorkspaceSwitcher)
    ├── finance/
    │   ├── page.tsx               # /finance -> ModuleHomeGrid
    │   ├── categories/page.tsx    # /finance/categories -> ExpenseCategoriesPage
    │   └── expenses/page.tsx      # /finance/expenses -> ExpensesPage
    ├── inventory/
    │   ├── page.tsx               # /inventory -> HomePage (module overview)
    │   ├── items/page.tsx         # /inventory/items -> InventoryListRoute (tab items)
    │   ├── locations/page.tsx     # /inventory/locations -> InventoryListRoute (tab locations)
    │   ├── catalog/
    │   │   ├── page.tsx           # /inventory/catalog -> redirects to /inventory/catalog/items
    │   │   └── [kind]/page.tsx    # /inventory/catalog/:kind -> CatalogPage
    │   ├── history/
    │   │   ├── page.tsx           # /inventory/history -> ActivityPage (filters stored in the URL)
    │   │   ├── items/page.tsx     # /inventory/history/items -> ActivityItemsPage (item picker)
    │   │   └── [id]/page.tsx      # /inventory/history/:id -> TransactionPage
    │   └── reports/page.tsx       # /inventory/reports -> ReportsPage
    ├── people/
    │   ├── page.tsx               # /people -> ModuleHomeGrid
    │   ├── kpi/page.tsx           # /people/kpi -> PeopleConfigPage
    │   ├── payroll/page.tsx       # /people/payroll -> PeoplePayrollPage
    │   └── staff/
    │       ├── page.tsx           # /people/staff -> PeoplePage
    │       └── [id]/page.tsx      # /people/staff/:id -> EmployeePage
    └── org/
        ├── audit/page.tsx         # /org/audit -> AuditPage
        ├── brand/page.tsx         # /org/brand -> BrandSettingsPage
        ├── members/page.tsx       # /org/members -> MembersPage
        ├── plan/page.tsx          # /org/plan -> OrgPlanRoute (placeholder naming the current plan)
        └── roles/page.tsx         # /org/roles -> RolesPage
```

The old paths (`/activity`, `/catalog`, `/reports`, `/team`, `/expenses`, `/settings`, `/profile`, `/people/:id`) exist only as redirects, defined in `apps/web/next.config.ts` (`redirects()`) and tested by `apps/web/src/lib/legacy-routes.test.ts`.

---

## 2. Component Deconstruction

All views and wizards are modularly separated under `apps/web/src/components/`:

| Component / Path | Responsibility |
| :--- | :--- |
| `components/HomePage.tsx` | Operations dashboard with compact action row (`receive`, `transfer`, `consume`, `waste`) and `ModuleHomeGrid` section map. |
| `components/ModuleNavbar.tsx` | Responsive module navigation bar: fixed full-width bottom bar (`h-14`) on phone, compact sticky top bar (`h-10`) on desktop. |
| `components/ModuleHomeGrid.tsx` | Module overview section map grid displaying 48px icon tiles in tinted rounded squares. |
| `components/ActivityPage.tsx` | Comprehensive audit ledger with date filtering, user filtering, category chips, pagination, a full-screen filters sheet, and a link to the item picker page. |
| `components/InventoryPage.tsx` | Route-driven balance browser (`items` vs `locations`) with dense single control row, removable filter chips, location filtering, and threshold warning badges. Roles without `inventory.balance.read` get the item catalog only — no quantities, status badges, stock filters, or alert count — and read a location's balances inside the movement wizard instead. |
| `components/CatalogPage.tsx` | Catalog admin for items, locations, categories and the fixed waste reasons. Editing requires `inventory.catalog.manage`, which is admin-level; the waste reasons are read-only. |
| `components/ReportsPage.tsx` | Period analytics with dynamic transaction bar chart (`ActivityChart`). |
| `components/ProfilePage.tsx` | Account details (display name, phone, role, status) and logout. |
| `components/TransactionPage.tsx` | Deep-inspect view for a single transaction receipt with multi-line movement breakdown. |
| `components/wizards/` | Guided step-by-step transaction dialogs: `MovementWizard`, `AdjustWizard`, `ReceiptWizard`, sharing `WizardComponents`, `StepContent` and `ItemPicker` (movement steps live in `wizards/movement/`). |

The app is mobile- and tablet-first: every screen is designed and verified at 390 px and 768 px before 1440 px. See [`PRODUCT-CONSTRAINTS.md`](./PRODUCT-CONSTRAINTS.md) for the rules and the pre-done checklist.

---

## 3. Font & Asset Optimization

- **Self-Hosted Web Fonts:** Configured in `src/app/layout.tsx` via `next/font/google`:
  ```tsx
  import { Vazirmatn } from "next/font/google";
  const vazirmatn = Vazirmatn({
    subsets: ["arabic", "latin"],
    display: "swap",
    variable: "--font-vazirmatn",
  });
  ```
- **Zero CLS & No Render-Blocking `<link>`:** Fonts are preloaded and hosted on the same origin, eliminating external network roundtrips to Google Fonts.
- **One family for text and numerals:** Vazirmatn is the only webfont the app loads, so every typography token (`--font-sans`, `--font-prose`, `--font-latin`, `--font-arabic`, `--font-data`, `--font-numeric`) resolves to `var(--font-vazirmatn)` through `public/theme.json`. `--font-mono` is reserved for machine-readable ASCII and resolves to the operating system's monospace stack. Never name a family the app does not load: an unloaded family silently falls back to the system UI font, which renders digits and Persian text in a different typeface from their labels. `body` takes its family from `var(--font-sans)`; number formatters (`<DataValue>`, `MsisdnInput`, `DecimalInput`, `PriceInput`) all read `--font-data`, so amounts, phone numbers, dates and version strings stay in the same family as the surrounding copy. `apps/web/src/app/theme.test.ts` guards the token mapping.
- **Route-Level Code Splitting:** Heavy modules (`ActivityChart`, `DatePicker`, action wizards) are loaded dynamically or bounded within their respective route chunks.

---

## 4. Backend & Core Domain Integration

`@falak/web` links directly to the `@falak/core` workspace package:

- **Domain Model Authority:** Balance key derivations use canonical domain helpers (`balanceKey`, `parseBalanceKey`) from `@falak/core`.
- **API Client Bridge:** [`src/lib/api.ts`](../apps/web/src/lib/api.ts) instantiates `OpsApiClient` with the authenticated adapter:
  ```tsx
  import { OpsApiClient } from "@falak/core";
  export const opsApi = new OpsApiClient(authenticatedRequest);
  ```
- **State, writes and failure:**
  [`src/lib/store.ts`](../apps/web/src/lib/store.ts) builds the one read model the screens consume. `useStore()` merges API inventory (items, categories, locations, balances and operators, loaded through TanStack Query in [`src/lib/data/inventory.ts`](../apps/web/src/lib/data/inventory.ts)) with the API-backed People document.
  Inventory is API-only and never persisted in the browser: every write (`recordTransaction`, `setActualBalance`, the catalog save/toggle calls, and the receipt and payment calls in [`src/lib/data/receipts.ts`](../apps/web/src/lib/data/receipts.ts)) posts to the Go API and invalidates the matching query keys on success. There is no optimistic local copy and no local fallback.
  A failed request shows an alert (`role="alert"`) instead of a toast: lists use the `ListResults` error panel in [`src/lib/list/list-results.tsx`](../apps/web/src/lib/list/list-results.tsx), and callers pass `InlineLoadError` into its `errorState` when they want the inline Retry button; submits show the wizard's error action with Retry. A submit is never queued offline, so nothing is replayed later. People reads and writes the API document (`GET/PUT /api/v1/people/state`) through `@falak/people`; a browser copy saved by an older build is not read.

- **Balances are a permission, not a default:** `useInventoryData` loads the whole balance table only for roles with `inventory.balance.read`. `useSourceBalances` loads one location for roles that may record movements, and the movement wizard merges it into a flow-local store (`MovementWizard`). A missing balance is *unknown*, never zero: screens hide the figure and the wizard skips client-side stock limits, leaving the server's stock check authoritative.

---

## 5. Loading States

Shared pieces live in `apps/web/src/components/loading/`:

| Piece | Use |
| :--- | :--- |
| `LoadingSpinner` | The one spinner: solid arc over a track. `size` `sm`/`md`/`lg`, `tone` `brand`/`inverse` (on brand fills). Has a screen-reader label. |
| `Button` `loading` prop | Local button: swaps the icon for a spinner, sets `aria-busy`, holds the button disabled. |
| `BootScreen` | Full-screen state while the session is restored. Never a blank page. |
| `ListPageSkeleton`, `ItemPickerSkeleton` | Page placeholders that mirror the real header, toolbar and rows. Used by route `loading.tsx`, Suspense fallbacks and the inventory bootstrap. |
| `TableRowsSkeleton`, `MobileRowsSkeleton`, `MetricSkeleton` | In-page placeholders rendered inside `EntityDataTable` so the loading rows match the real columns. |

Rules:

- Keep the shell (`AppShell`) mounted while data loads; fill the content area with a skeleton instead of replacing the whole screen with text.
- Skeletons use the `falak-skeleton` class (sweep, static under `prefers-reduced-motion`) and must match the final layout's heights and widths.
- Refreshes that keep previous rows (filter or sort changes) show a small spinner next to the result count after 300 ms, not a skeleton.
- Route `loading.tsx` covers route transitions only; data loading is handled in the page.

---

## 6. Module Navigation Architecture

Module navigation operates across three distinct viewport-adaptive layers without horizontal overflow scrolling:

### Manifest `pinned` Slots
- Each module manifest (`modules/*/manifest.ts`) defines sections.
- Sections support an optional `pinned` property (`pinned?: number`, slots 1..5) with a maximum of 5 pinned sections per module, strictly validated by `manifests.test.ts`.
- Bar visibility rule: If the number of visible pinned sections is fewer than 3, the module navigation bar is hidden (the `ModuleHomeGrid` covers navigation).

### Phone Navigation (`< lg`)
- Full-width, edge-to-edge bottom bar (`ModuleNavbar`) fixed to the bottom of the viewport (`fixed inset-x-0 bottom-0 z-30`).
- Sizing and safe area: `h-14` plus `env(safe-area-inset-bottom)`. Content containers in `AppShell` use matching bottom padding (`pb-20 lg:pb-0`) to prevent occlusion.
- Layout: Equal-width grid slots (`grid grid-flow-col auto-cols-fr`), 22px icon (`size-[22px]`) positioned directly over an 11px label (`text-[11px]`).
- Active state: Primary text color and a 2px top active indicator pill (`h-0.5 rounded-full bg-primary`), with `aria-current="page"`.
- Touch target: Minimum 44px touch target preserved by full slot height.

### Desktop Navigation (`>= lg`)
- Compact top bar (`h-10`) sticky under the shell header (`sticky top-0 z-10 hidden lg:block`).
- Renders pinned sections only as compact inline navigation links without horizontal overflow scrolling (`overflow-x-auto` eliminated).
- Active state indicated via `aria-current="page"`.

### Module Home (`ModuleHomeGrid`)
- Overview routes (`/inventory`, `/finance`, `/people`) display a section map rendered by `ModuleHomeGrid`.
- Tile anatomy: 48px icon tiles (`size-14 sm:size-16` container with `size-7 sm:size-8` icon) enclosed in soft tinted rounded squares (`bg-primary/10 rounded-2xl text-primary`), with the section name underneath.
- Responsive grid: 3 columns on phone (`grid-cols-3`), 4 columns on tablet (`sm:grid-cols-4`), and 5-6 columns on desktop (`lg:grid-cols-5 xl:grid-cols-6`), with 16px gap (`gap-4`).
- Separator hygiene: Zero card borders or outer shadows around tiles.
- Inventory overview includes a compact top action row for operations (`receive`, `transfer`, `consume`, `waste`) as icon buttons, replacing previous multi-card summary layouts.

---

## 7. Dense List System & Spacing Tokens

The dense list system establishes consistent spacing tokens, minimal separator usage, and standardized row anatomy across entity listings.

### Spacing Tokens
- **Container padding:** Page top padding is 8px (`pt-2` / `!pt-2`) on phone and 16px (`sm:pt-4` / `sm:!pt-4`) on desktop. Top spacing compounds from outer containers are eliminated.
- **Section and control gaps:** 8px (`gap-2` / `space-y-2`) between controls, filters, and list containers. All section spacings adhere strictly to multiples of 4px/8px.
- **Single control row:** Controls collapse into a single horizontal row (`flex items-center gap-2`):
  - Search input with `flex-1` expands to fill available space.
  - Sort button and filter sheet button follow search. The filter sheet is the kit `FilterSheet` of rows (navigation rows that open sub-pages, toggle rows).
  - Add button placement: On desktop, rendered as a standard labeled button (`Button size="sm"`) at the end of the control row; on phone, rendered as a 40px icon button in the header region to preserve control row width.
- **Removable filter chips:** Active filters (e.g. status filter, location filter) render as removable chips under the search row only when active (`list.status !== "all" || list.location`), with 1-click dismiss (`Icon name="close"`). Active chips do not occupy space when filters are at default values.

### Separator Audit Rules
To eliminate visual clutter and card-in-card stacking:
- **One separator per boundary:** The list container has exactly one outer border (`border border-border rounded-xl`).
- **Hairline dividers between rows:** Adjacent rows are separated only by a 1px hairline divider (`divide-y divide-border` on mobile container; `border-b border-border` on table rows).
- **No card-in-card:** Individual row card borders and row shadows are eliminated. Rows use subtle hover fills (`hover:bg-muted/50`) without elevation changes.

### Row Anatomy
List rows adapt between mobile touch cards and desktop table rows while sharing semantic hierarchy:

#### Phone Row (`min-h-[64px]`)
- Container: Full width button (`role="button"`), minimum height ~64px (`min-h-[64px]`), 12px horizontal padding (`px-3`), 8px vertical padding (`py-2`).
- Leading visual: 48px avatar/icon tile (`ItemAvatar size={48}`), followed by a 12px gap (`gap-3`) to text.
- Title and metadata: Semibold 14px name (`font-semibold text-sm truncate`), 12px muted sub-line (`text-xs text-muted-foreground`) pairing category with an inline status indicator.
- Status indicator: Coloured dot status badge (`StockStatusBadge variant="dot"` with status dot + label) replacing heavy pill badges.
- Trailing value: Bold 16px tabular amount (`text-base font-bold tabular-nums`) and 11px muted unit (`text-[11px] text-muted-foreground`) at inline end.
- Chevrons: Trailing chevron icons are eliminated; the entire row serves as an accessible tap target with inset focus outlines (`focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2`).

#### Desktop Row (`h-[52px]`)
- Container: Table row with fixed 52px height (`h-[52px]`), hairline bottom border (`border-b border-border`), and hover highlight (`hover:bg-muted/50`).
- Table header: Text-muted 12px (`text-xs font-medium text-muted-foreground`), height 40px (`h-10`), bottom hairline only, with no background fill (`hover:bg-transparent`).
- Leading visual & Column 1 (Item): 40px avatar/icon tile (`ItemAvatar size={40}`), item name (`font-semibold text-sm`), with category displayed directly under the name in 12px muted text (`text-xs text-muted-foreground`).
- Column 2 (Stock): Right-aligned tabular stock balance (`text-end text-xs font-semibold tabular-nums`) with unit.
- Column 3 (Status): Inline `StockStatusBadge`.
- Trailing columns: No trailing chevron column.

---

## 8. Follow-Up Density Sweeps

The dense list system introduced in Task 5 currently covers the inventory Items list (`ItemList.tsx`) and Locations list (`LocationList.tsx`). Two major lists in `@falak/web` use dedicated markup primitives and are tracked as follow-up density sweeps:

1. **History (`ActivityPage.tsx`):**
   - Currently uses a custom ledger table with a sunken table header (`bg-surface-sunken/40`), 5 desktop columns (date, filter type, summary, movement, operator), and custom mobile cards.
   - Follow-up work will align `ActivityPage` with the hairline separator rules, single outer border, and density tokens.

2. **Catalog (`CatalogPage.tsx`):**
   - Currently uses tabbed entity navigation across kinds (`items`, `locations`, `categories`, `reasons`), `EntityPagination`, and distinct status pill badges.
   - Follow-up work will adopt the 52px desktop table row, 64px phone row, and dot badge variants.
