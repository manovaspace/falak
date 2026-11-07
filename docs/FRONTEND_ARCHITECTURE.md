# Falak: Frontend Architecture & Route Map

Describes the current web implementation, which is being redesigned.

This document outlines the architecture, routing structure, state management, and backend integration patterns of `@falak/web`.

---

## 1. Route Topology (Next.js 16 App Router)

The application utilizes Next.js App Router route groups to decouple public authentication from the authenticated operational shell:

```text
apps/web/src/app/
├── layout.tsx                     # Global RootLayout (Vazirmatn next/font self-hosting; default dir="rtl", the stored locale switches to en/ltr before paint)
├── (auth)/
│   └── login/
│       └── page.tsx               # Dedicated /login route (LoginPage, Orbit sign-in)
└── (ops)/
    ├── layout.tsx                 # Persistent AppShell (NavRail, ShellHeader, AppVersionToast, session guard, wizards)
    ├── page.tsx                   # / -> Dashboard / Action Grid (Home); wizards open via ?action=
    ├── inventory/
    │   ├── page.tsx               # /inventory -> Item & location balance browser (EntityBrowser)
    │   └── loading.tsx            # Skeleton table fallback
    ├── activity/
    │   ├── page.tsx               # /activity -> Audit ledger & movement history; filters stored in the URL
    │   ├── [id]/page.tsx          # /activity/:id -> Single movement detail (TransactionPage)
    │   ├── items/page.tsx         # /activity/items -> Multi-select item picker with search
    │   └── loading.tsx            # Skeleton list fallback
    ├── catalog/
    │   ├── page.tsx               # /catalog -> Redirect to /catalog/items
    │   └── [kind]/page.tsx        # /catalog/:kind -> Item, location, category and waste-reason admin (CatalogPage)
    ├── reports/
    │   └── page.tsx               # /reports -> Period analytics & ActivityChart breakdown
    ├── team/
    │   └── page.tsx               # /team -> Operator directory, roles, and status
    ├── people/
    │   ├── layout.tsx             # PeopleProvider for the payroll screens
    │   ├── page.tsx               # /people -> Employee directory, pay period and net pay (API-backed)
    │   ├── [id]/page.tsx          # /people/:id -> Employee profile, pay breakdown and KPI scores
    │   └── config/page.tsx        # /people/config -> KPI rubric and bonus configuration
    ├── receipts/
    │   └── page.tsx               # /receipts -> Receipt list, filters and payment ledger (admin only)
    ├── settings/
    │   └── page.tsx               # /settings -> Language switch (fa/en beta) and staff role assignment
    └── profile/
        └── page.tsx               # /profile -> Account details: display name, phone, role, status, and logout
```

---

## 2. Component Deconstruction

All views and wizards are modularly separated under `apps/web/src/components/`:

| Component / Path | Responsibility |
| :--- | :--- |
| `components/HomePage.tsx` | Dashboard action grid (`receive`, `transfer`, `consume`, `waste`, `adjust`) and recent activity preview. |
| `components/ActivityPage.tsx` | Comprehensive audit ledger with date filtering, user filtering, category chips, pagination, a full-screen filters sheet, and a link to the item picker page. |
| `components/InventoryPage.tsx` | Tabbed balance browser (`items` vs `locations`) with search and threshold warning badges. Roles without `inventory.balance.read` get the item catalog only — no quantities, status badges, stock filters, locations tab or alert count — and read a location's balances inside the movement wizard instead. |
| `components/CatalogPage.tsx` | Catalog admin for items, locations, categories and the fixed waste reasons. Editing requires `inventory.catalog.manage`, which is admin-level; the waste reasons are read-only. |
| `components/ReportsPage.tsx` | Period analytics with dynamic transaction bar chart (`ActivityChart`). |
| `components/TeamPage.tsx` | Read-only operator roster with a profile panel (role, phone, status, recent changes). Role assignment happens in Settings, where the API is authoritative. |
| `components/SettingsPage.tsx` | Language switch (`fa` / `en` beta) and, for roles with `users.staff.manage`, staff role assignment (`AccountsSection`). |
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
  A failed request shows an alert (`role="alert"`) instead of a toast: lists use the `ListResults` error panel in [`src/lib/list/list-results.tsx`](../apps/web/src/lib/list/list-results.tsx), and callers pass `InlineLoadError` into its `errorState` when they want the inline Retry button; submits show the wizard's error action with Retry. A submit is never queued offline, so nothing is replayed later. People reads and writes the API document (`GET/PUT /api/v1/people/state`) through `@falak/people`; a browser copy saved by an older build is imported once and then cleared.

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
- Skeletons use the `fryto-skeleton` class (sweep, static under `prefers-reduced-motion`) and must match the final layout's heights and widths.
- Refreshes that keep previous rows (filter or sort changes) show a small spinner next to the result count after 300 ms, not a skeleton.
- Route `loading.tsx` covers route transitions only; data loading is handled in the page.
