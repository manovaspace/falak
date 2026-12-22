---
title: Reconcile a money account — M2 layout draft
flow_spec: docs/flows/finance/account-reconcile.md
routes: [/finance/accounts]
status: approved 2026-12-08
---

# Reconcile a money account (`/finance/accounts`)

Layout draft for [docs/flows/finance/account-reconcile.md](../../flows/finance/account-reconcile.md), incorporating all owner answers in [docs/ui/decisions.md](../decisions.md#2026-12-02--m2-owner-answers) (2026-12-02).

## Component tree (existing pieces only)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu `IconButton`, `accounts.title`, shell bell `Button` + `Badge`) and `ModuleNavbar` (phone bottom bar for `finance`)
  - `>= lg`: `Breadcrumb` (`finance.title` → `accounts.title`), `ShellHeader` (`accounts.title`, module launcher `Button`, `OrgWorkspaceSwitcher`, shell bell `Button` + `Badge`, `Popover` user menu), `ModuleNavbar` (desktop top bar)
  - `SubscriptionNotice` (conditional read-only alert)
- `AppListPage` (`max-w-6xl`, wraps `@manovaspace/ui/experimental` `ListPage`, extending `FinanceAccountsPage`)
  - `addAction`: add money account (`FloatingActionButton` below `lg`, header `Button` at `lg+`)
  - `search`: sticky `SearchInput` with filtered total in placeholder
  - `filters`: `FilterSheet` (`status`, `kind`, `site` for multi-site org-scoped users, and `staleDays` preset thresholds **`3`**, **`7`**, **`14`**, **`30`** days) + horizontal removable active filter chips row
  - `sort`: sort sheet (includes "oldest reconciliation first")
  - Body (`AdaptiveEntityTable`):
    - `< lg`: `EntityMobileListBody` containing `RowList` (`variant="flush"`) + `Row` cards (1 column at `390 px`, 2-column grid at `768 px`) showing account name/holder, `Badge` (`kind`), `half-hidden` last-4 card/IBAN, `PriceValue` (`balance_minor_units`), `last_reconciled_at` (`Asia/Tehran` or `reconcile.neverReconciled`), and `ToneBadge` (`last_reconciliation_difference` when non-zero)
    - `>= lg`: `EntityDataTable` (`TableHeader`, `TableRow`, `TableHead`, `TableCell`) with `<= 5` `Essential` columns (account name + `kind`, site, derived `balance_minor_units`, `last_reconciled_at`, `last_reconciliation_difference`) and `Standard` columns (`hidden lg:table-cell`: `status`, card/IBAN last-4)
  - `InfiniteScrollTrigger` (with `showMore` fallback)
- `ResponsiveSheet` (`variant="full"`, extending `FinanceAccountDetailSheet`; single sheet switching in-sheet via `onBack` and `focusKey` between `detail` view, `edit` view, and `reconcile` view, resetting to `detail` on close)
  - Header: `onBack` (when in `reconcile` or `edit`), `SheetTitle` (`accounts.detailTitle` or `reconcile.sheetTitle`), `actions` (`IconButton` edit pen on `detail`), `IconButton` close `X`
  - Notices (`Alert`): saved banner (`reconcile.savedClean` or `reconcile.savedWithDiff` + conditional `Link` to opened `reconciliation_difference` discrepancy), read-only `tip_box` Day Close notice (when `is_tip_box === true`), or submit/load error
  - `detail` view:
    - Facts & balance `Card`s (`PartySummaryCards` + `PartyFact` grid): name, `kind`, site, card/IBAN (`half-hidden` last-4 or full `DataValue` with `parties.sensitive.read`), derived `systemBalance` (`PriceValue`), `last_reconciled_at`, `last_reconciliation_difference`
    - `Link` to `/finance/transactions?account=<id>` and `PartyStatusToggle` (existing account controls)
    - Reconciliation history `RowList` (`variant="inset"`, `reconcile.historySection`): insert-only rows showing `reconciled_at` (`Asia/Tehran`), `reconciled_by`, `counted_balance`, `system_balance`, `difference` (`ToneBadge`), `reason`, `reconcile.discrepancyResolvedBadge` (when self-closed via `CloseBySource`), and conditional discrepancy `Link`
  - `reconcile` view (non-tip-box accounts only):
    - Read-only `Stat` card: `reconcile.systemBalance` (`PriceValue`)
    - `Field` + `AmountInput`: `counted_balance` (whole toman)
    - Live difference `Stat` / `ToneBadge` (`reconcile.diffClean`, `reconcile.diffSurplus`, `reconcile.diffShortage`)
    - Conditional `Field` + `Textarea` (`reconcile.reason`): **`hidden` when `difference === 0`**, **visible and required when `difference !== 0`**
    - Note: no date/time picker (`reconciled_at` is always stamped at current server time)
  - Footer (`SheetFooter` sticky 1:2):
    - On `detail` (when non-tip-box and `can("finance.accounts.reconcile")`): secondary `Button` (`common.cancel`) first, primary `Button` (`reconcile.startAction`) last (`hidden` on `tip_box` accounts)
    - On `reconcile`: secondary `Button` (`common.cancel` → back to `detail`) first, primary `Button` (`reconcile.submitAction`) last
- `AlertDialog` (when submitting `difference !== 0`): displays exact difference amount, states that a system `adjustment` entry and a `reconciliation_difference` discrepancy will be created; footer cancel first, confirm last

## Layout at 390, 768 and 1440 px

| Width | Shell & header | List body | Sheet composition |
| --- | --- | --- | --- |
| `390 px` (phone) | `MobileTopBar` + bottom `ModuleNavbar`; `addAction` renders as `FloatingActionButton` | `AppListPage` sticky `SearchInput` · `FilterSheet` (`3`/`7`/`14`/`30` day presets) · `SortSheet` + active chips; 1-column `EntityMobileListBody` `RowList` | `ResponsiveSheet` (`variant="full"`, `100dvh`); stacked `AccountHeaderCard` → `ReconcileForm` or `ReconciliationHistoryList`; sticky 1:2 `SheetFooter` |
| `768 px` (tablet) | `MobileTopBar` + bottom `ModuleNavbar`; `addAction` remains `FloatingActionButton` (`< lg`) | `AppListPage` sticky controls + active chips; 2-column `EntityMobileListBody` card grid | `ResponsiveSheet` (`variant="full"`, `max-h-[min(100dvh,52rem)]`); 2-column `AccountFactsCard` + `BalanceAndLastReconcileCard`; stacked `ReconcileForm` and `ReconciliationHistoryList` |
| `1440 px` (desktop) | `Breadcrumb` + `ShellHeader` + sticky `ModuleNavbar`; `addAction` in page header (no FAB) | `AppListPage` (`max-w-6xl`); `EntityDataTable` with `<= 5` `Essential` columns + `Standard` columns (`hidden lg:table-cell`) | `ResponsiveSheet` (`variant="full"`, wide bottom panel); 2-column `AccountOverviewGrid`, 2-column `ReconcileFormGrid` (`systemBalance` + live diff beside `countedBalance` + conditional `reason`), `ReconciliationHistoryList`, `SheetFooter` |

## Permission gates (`can(permission)`)

Module gate: requires `finance` entitlement enabled (`modules.has("finance")`). All controls use `can(permission)` over declarative config (no builder pattern) and server `AllowedScopes` on `site_id`.

| Element | Gate | Behaviour when denied / scoped |
| --- | --- | --- |
| `/finance/accounts` list & detail | `modules.has("finance")` && `can("finance.accounts.read")` within `AllowedScopes` | `hidden` for `cashier`, `supervisor`, `staff`; `site_manager` sees only assigned-site accounts (org-level `site_id = NULL` `hidden`) |
| Card number / IBAN | `can("parties.sensitive.read")` | `half-hidden` (last 4 digits only) without permission; `read-only` full value with permission |
| `reconcile.startAction` & `reconcile` view (`counted_balance`, `difference`, `reason`, `reconcile.submitAction`) | `can("finance.accounts.reconcile")` within account's site scope AND `!account.is_tip_box` | `hidden` when lacking permission (`.read`-only) OR when `is_tip_box === true` (`tip_box` shows read-only Day Close note instead) |
| `reconcile.reason` `Textarea` | `can("finance.accounts.reconcile")` && `difference !== 0` | `hidden` whenever `difference === 0`; `editable` and required when `difference !== 0` |
| Discrepancy `Link` in saved banner & history rows | `can("discrepancies.read")` | `hidden` (or plain non-navigable label) without `discrepancies.read` |
| Edit pen & `PartyStatusToggle` | `can("finance.entries.write")` | Existing account edit/status controls stay `hidden` without permission |

## Empty, loading and error states

- **Loading:** Account list shows `PartyRowsSkeleton` (`SKELETON_DELAY_MS`, `useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash). Opening `ResponsiveSheet` renders `PartyFactsSkeleton` and list `Skeleton`s for reconciliation history while `GET /api/v1/money-accounts/:id` and history resolve.
- **Empty:**
  - Zero accounts in scope: `EmptyState` (`accounts.emptyTitle`, `accounts.emptyHint`). Filtered no-match: `EmptyState` + `common.clearFilters`.
  - Never-reconciled account: `last_reconciled_at` shows `reconcile.neverReconciled`; history section shows `EmptyState` / message (`reconcile.historyEmpty`).
- **Error:**
  - List, detail, or reconciliation history fetch failure: `InlineLoadError` with `common.retry`.
  - `difference !== 0` with empty `reason`: inline `Field` error (`reconcile.reasonRequired`); submit blocked.
  - Submit error (`403 forbidden`, `subscription_suspended`, `tip_box` rejected, network error, or concurrent balance shift conflict): inline `Alert` inside sheet; user's `counted_balance` and `reason` inputs remain intact.

## Future changes

1. **New `staleDays` preset threshold (e.g., `60` days or tenant-configured default):** Add the preset value to the `staleDays` `FilterSheet` field options and chip formatter in `FinanceAccountsPage`.
2. **New money account `kind` (e.g., e-wallet or clearing account):** Add its `kind` badge label key and filter option; list rows, `FilterSheet`, and the `reconcile` eligibility flag (`!is_tip_box`) pick it up directly.
3. **New reconciliation check or tolerance threshold (e.g., auto-warning above a percentage or denomination counter helper):** Mount a helper inside the `reconcile` `Card` above `AmountInput` or extend the `AlertDialog` warning predicate without changing the sheet/footer flow.
