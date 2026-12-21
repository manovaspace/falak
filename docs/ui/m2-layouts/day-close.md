---
title: Day close — M2 layout draft
flow_spec: docs/flows/sales/day-close.md
routes: [/sales/day-closes]
status: approved 2026-12-08
---

# Day close (`/sales/day-closes`)

Layout draft for [docs/flows/sales/day-close.md](../../flows/sales/day-close.md), incorporating all owner answers in [docs/ui/decisions.md](../decisions.md#2026-12-02--m2-owner-answers) (2026-12-02).

## Component tree (existing pieces only)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu `IconButton`, `dayClose.title`, shell bell `Button` + `Badge`) and `ModuleNavbar` (phone bottom bar when `sales` has `>= 3` pinned sections)
  - `>= lg`: `Breadcrumb` (`sales.title` → `dayClose.title`), `ShellHeader` (`dayClose.title`, module launcher `Button`, `OrgWorkspaceSwitcher`, shell bell `Button` + `Badge`, `Popover` user menu), `ModuleNavbar` (desktop top bar)
  - `SubscriptionNotice` (conditional read-only alert)
- `AppListPage` (`max-w-6xl`, wraps `@manovaspace/ui/experimental` `ListPage`)
  - `addAction`: renders `FloatingActionButton` below `lg` and header `Button` at `lg+` (`dayClose.new`)
  - `search`: sticky `SearchInput` with filtered total in placeholder (`dayClose.searchPlaceholder`)
  - `filters`: `FilterSheet` (`site`, `status`: `open` | `closed`, Jalali `business_date` range via `OptionalWheelDatePicker`) + horizontal removable filter chips row
  - Body (`AdaptiveEntityTable`):
    - `< lg`: `EntityMobileListBody` containing `RowList` (`variant="flush"`) + `Row` cards (1 column at `390 px`, 2-column grid at `768 px`), each showing site, Jalali `business_date`, `ToneBadge` (`open` / `closed`), `PriceValue` (`totalSales`), and `ToneBadge` (`overShort`)
    - `>= lg`: `EntityDataTable` (`TableHeader`, `TableRow`, `TableHead`, `TableCell`) with `<= 5` `Essential` columns (Jalali `business_date`, site, status, `totalSales`, `overShort`) and `Standard` columns (`hidden lg:table-cell`: `closed_at`, `closed_by`)
  - `InfiniteScrollTrigger` (with `dayClose.showMore` fallback)
- `ResponsiveSheet` (`variant="full"`, opens on `Row` / `TableRow` press, `addAction`, or `?open=<id>`; single sheet switching between `detail` form view and `history` revision timeline view via `onBack` and `focusKey`, resetting to `detail` on close)
  - Header: optional `onBack` (`history` → `detail`), `SheetTitle` (`dayClose.sheetTitle`), `actions` (`IconButton` `dayClose.historyAction` toggling revision timeline), `IconButton` close `X`
  - Notices (`Alert`):
    - `dayClose.reopenedBanner` (when reopened: `reopened_at`, `reopened_by`, `reopened_reason`)
    - `dayClose.closedSummaryBanner` (when `closed`: `closed_at` in `Asia/Tehran`, `closed_by`)
    - Inline saved or error `Alert` (includes `dayClose.missingAccountMapping` naming `"not mapped"` + conditional settings `Link`, `dayClose.duplicateDate` link, `dayClose.versionConflict` reload action)
  - `detail` / form view:
    - Context `Card`: `Select` / `EntityPicker` for `site`, `WheelDatePicker` for Jalali `business_date`, conditional read-only `cutoffHint`
    - Sales lines `Card` (`dayClose.salesSection`): per-line `Select` / `EntityPicker` (`channel`, `payment_method`), `AmountInput` (`amount`), `Input` (`order_count`, always visible by default on every row), mapped money account hint (`"not mapped"` + conditional settings `Link`), and `Stat` / `DataValue` subtotals + `dayClose.totalSales`
    - Cash box `Card` (`dayClose.cashBoxSection`): `AmountInput` (`opening_cash`), read-only `DataValue` cash movements (`cash_sales`, `cash_in`, `cash_out`) and `expected_cash`, `AmountInput` (`counted_cash`), `ToneBadge` + `DataValue` (`over_or_short`)
    - Tips and tip box `Card` (`dayClose.tipsSection`): per-method `AmountInput` (`tips_amount`), `EntityPicker` (`person` parties or `dayClose.tipSplitShared`), read-only `DataValue` (`tip_box_opening_cash`, `tip_box_expected_cash`), `AmountInput` (`tip_box_counted_cash`), and `ToneBadge` + `DataValue` (tip-box difference)
    - Closed artifacts `Card` (when `status === "closed"`): `Stat` valuation snapshot (USD and 18k gold), `RowList` of posted entry refs, read-only `difference_note`, and `RowList` of linked discrepancy `Link`s (`cash_over_short` / tip-box mismatch)
  - `history` view: `RowList` (`variant="inset"`) of revisions (`open`, `edited`, `closed`, `reopened`) with `Asia/Tehran` timestamps and actors
  - Footer (`SheetFooter` sticky 1:2): secondary action first (`dayClose.saveAction` or `common.cancel`), primary action last (`dayClose.closeAction` when `open`, `dayClose.reopenAction` when `closed`)
- `AlertDialog` (via `Dialog` / `@manovaspace/ui` `AlertDialog`):
  - Finalize-with-difference warning (when `over_or_short != 0` or tip-box difference `!= 0`): displays difference amount(s), explains adjustment entry + discrepancy creation, requires `Textarea` (`dayClose.differenceNote`), footer cancel first / confirm last
  - Reopen confirmation: requires `Textarea` (`dayClose.reopenReason`), footer cancel first / confirm last

## Layout at 390, 768 and 1440 px

| Width | Shell & header | List body | Sheet & form composition |
| --- | --- | --- | --- |
| `390 px` (phone) | `MobileTopBar` + bottom `ModuleNavbar` (if `>= 3` pinned sections); `addAction` renders as `FloatingActionButton` (`min-h-11` targets) | `AppListPage` sticky `SearchInput` + `FilterSheet` trigger + scrolling active filter chips; `EntityMobileListBody` 1-column `RowList` cards | `ResponsiveSheet` (`variant="full"`, `100dvh`); single-column stacked `Card` sections; each sales line stacks `channel`/`payment_method`, `amount`, `order_count`, and account hint; sticky 1:2 `SheetFooter` |
| `768 px` (tablet) | `MobileTopBar` + bottom `ModuleNavbar`; `addAction` remains `FloatingActionButton` (`< lg`) | `AppListPage` sticky search + filter chips; `EntityMobileListBody` renders a 2-column card grid | `ResponsiveSheet` (`variant="full"`, tall bottom panel `max-h-[min(100dvh,52rem)]`); `site` + `business_date` sit side-by-side; `CashBox` and `TipBox` sit in a 2-column grid above `TipsSplit`; sticky 1:2 `SheetFooter` |
| `1440 px` (desktop) | `Breadcrumb` + `ShellHeader` + sticky `ModuleNavbar`; `addAction` renders as header `Button` (no FAB) | `AppListPage` (`max-w-6xl`); `EntityDataTable` with `<= 5` `Essential` columns + `Standard` columns (`hidden lg:table-cell`) | `ResponsiveSheet` (`variant="full"`, wide bottom panel); compact `SalesLines` table rows (`channel`, `payment_method`, `amount`, `order_count`, mapped account); 2-column `CashBoxCard` + `TipBoxAndTipsCard`; 2-column closed artifacts grid |

## Permission gates (`can(permission)`)

Module gate: requires `sales` entitlement enabled (`modules.has("sales")`). Every element uses `can(permission)` over declarative config (no builder pattern) and server-enforced `AllowedScopes` on `site_id`.

| Element | Gate | Behaviour when denied / scoped |
| --- | --- | --- |
| `/sales` nav & `/sales/day-closes` route | `modules.has("sales")` && `can("sales.day_close.read")` | `hidden` from `ModuleGrid`, `ModuleNavbar`, and attention strip; direct route shows `NotAllowed` / module-off state |
| List rows, detail sheet, history timeline | `can("sales.day_close.read")` within `AllowedScopes` | Other sites' day closes `hidden` for `site_manager` and `cashier`; `accountant` sees all sites `read-only` |
| `dayClose.new` (`addAction`), `dayClose.saveAction` | `can("sales.day_close.write")` | `hidden` for `accountant`; editable fields become `read-only` |
| `Site` selector | `can("sales.day_close.write")` + permitted site count | `hidden` in single-site orgs; `read-only` when 1 permitted site or record already exists; `editable` on new record when `> 1` permitted sites |
| `Business date` picker | `can("sales.day_close.write")` | `editable` only on unsaved new day close; `read-only` once saved or `closed` |
| `Effective cut-off hint` | Organization / site `business_day_cutoff` | `hidden` when default `04:00`; `read-only` when customized |
| `Sales lines` (`channel`, `payment_method`, `amount`, `order_count`), `opening_cash`, `counted_cash`, `tips_amount`, `tip_box_counted_cash` | `can("sales.day_close.write")` (`sales.channels.read` for channel list) | `editable` while `open` for `.write`; `read-only` when `closed` or for `.read`-only (`accountant`) |
| `Tip split` party picker | `can("sales.day_close.write")` && `can("parties.read")` | Names only; sensitive contact/payment fields stay `hidden` / `half-hidden` |
| Mapped money account hint & settings fix `Link` | `can("finance.accounts.read")`; fix link gated by settings permission | Account hint `hidden` without `finance.accounts.read`; card/IBAN `half-hidden` without `parties.sensitive.read`; fix `Link` for `"not mapped"` `hidden` without settings permission |
| `dayClose.closeAction` & finalize diff `AlertDialog` | `can("sales.day_close.finalize")` (default on for `cashier`) | `hidden` when denied or when `status === "closed"` |
| `dayClose.reopenAction` & reopen `AlertDialog` | `can("sales.day_close.reopen")` | `hidden` for `cashier` and `accountant`, and when `status === "open"`; visible on `closed` for `owner`, `admin`, `site_manager`, `developer` |

## Empty, loading and error states

- **Loading:** List shows `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash). Opening `ResponsiveSheet` renders form `Skeleton` blocks until detail, `sales.channels`, payment methods, and site cash/tip box defaults resolve.
- **Empty:** Zero day closes in scope renders `EmptyState` (`dayClose.emptyTitle`, `dayClose.emptyHint`) with `dayClose.new` CTA when `can("sales.day_close.write")`. Active filters/search matching zero rows renders `EmptyState` (`dayClose.noMatch`) with `common.clearFilters`.
- **Error:**
  - List or detail fetch failure: `InlineLoadError` with `common.retry`.
  - Duplicate `(site_id, business_date)` (`409`): inline `Alert` (`dayClose.duplicateDate`) with direct button/link to open the existing day close.
  - Missing account mapping on finalize (`400`): inline `Alert` (`dayClose.missingAccountMapping`) naming the unmapped method/channel as `"not mapped"`, plus settings fix `Link` only when settings permission is held.
  - Non-zero cash or tip-box difference without note: inline validation error (`dayClose.differenceNoteRequired`) inside the finalize `AlertDialog`; submit stays blocked until filled.
  - Stale `expected_version` (`409`): inline `Alert` (`dayClose.versionConflict`) with reload trigger.
  - Edit attempted while `closed` (`409`): inline `Alert` (`dayClose.alreadyClosed`).
  - `forbidden` / `module_not_enabled` / suspended subscription: `SubscriptionNotice` or shell access gate (`errors.moduleNotEnabled`, `errors.forbidden`).

## Future changes

1. **New close check (e.g., itemized-POS vs summary reconciliation or cash-limit check):** Add a server-computed check result + UI `Card` / `Alert` row inside the `ResponsiveSheet` `detail` view and extend the finalize `AlertDialog` pre-flight predicate.
2. **New sales channel or payment method:** Server returns new entries from `sales.channels` or `GET /api/v1/sales/payment-methods`; the `SalesLines` list renders additional rows and account-mapping hints automatically via catalog keys without changing the sheet layout.
3. **New tip-allocation mode or valuation unit:** Extend the tip-split `EntityPicker` option types in `TipsAndTipBoxSection` or add another `Stat` tile to the closed-artifacts valuation grid.
