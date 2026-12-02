---
title: Notification bell — M2 layout draft
flow_spec: docs/flows/workspace/notification-bell.md
routes: [/ (AppShell across all authenticated ops pages)]
status: draft, pending owner approval
---

# Notification bell (`AppShell` header & unified sheet)

Layout draft for [docs/flows/workspace/notification-bell.md](../../flows/workspace/notification-bell.md), incorporating all owner answers in [docs/ui/decisions.md](../decisions.md#2026-12-02--m2-owner-answers) (2026-12-02).

## Component tree (existing pieces only)

- `AppShell` (header slot across all authenticated ops routes)
  - `< lg`: `MobileTopBar` end slot → `Button` (`variant="ghost"`, `size="icon-touch"`, `aria-label={t("notifications.bellLabel")}`) containing `Icon` (`name="bell"`) + conditional unread count `Badge` / pill (`bg-destructive text-destructive-foreground`, displaying localized count or `"99+"` when `> 99`)
  - `>= lg`: `ShellHeader` `headerActions` slot → same `Button` + `Icon` (`name="bell"`) + conditional unread count `Badge` (placed between `OrgWorkspaceSwitcher` and user `Avatar` `Popover`)
- `ResponsiveSheet` (unified notifications feed replacing the stock-only trigger on `AlertsSheet`, keeping `AlertsSheet` stock groups below `/me/notifications`; `variant="bottom"` on `390` / `768 px`, `variant="drawer"` side sheet on `1440 px`)
  - Header: `SheetTitle` (`notifications.title`), `actions` slot (`Button` `variant="ghost"` for `notifications.markAllRead` when `unread_count > 0`), `IconButton` close `X`
  - Feedback `Alert`: conditional inline notice (`notifications.allMarkedRead`) or mark-read failure (`notifications.markReadFailed`)
  - Assigned discrepancies / personal notifications section (shown **first**):
    - `RowList` (`variant="inset"`), unread items first:
      - `Row` (`chevron` when `link_ref != null`, `onPress` marks unread item read via `POST /api/v1/me/notifications/:id/read`, closes sheet, and navigates to resolved `link_ref` route)
      - Leading unread dot indicator (when `read_at === null`)
      - `Badge` (`notifications.kind.<kind>`: `discrepancy_opened`, `discrepancy_reassigned`, `discrepancy_overdue`)
      - Localized title (`title_key` + `params`) and `Asia/Tehran` `created_at` (`DataValue` / `formatDateTime`)
    - `InfiniteScrollTrigger` (with `notifications.showMore` fallback and `common.retry` on page-load error)
  - Stock alerts section (shown **below** notifications when `modules.has("inventory")` && `can("inventory.balance.read")`):
    - Heading (`notifications.stockAlertsSection`)
    - `AlertsSheet` groups (`RowList` `variant="inset"` for `outOfStockItems` first, `lowStockItems` second, each with `Row` header opening `/inventory/items?filter=out|low` and item `Row`s showing localized name + `formatNumber(stock)`)

## Layout at 390, 768 and 1440 px

| Width | Bell trigger location | Sheet surface | Feed layout |
| --- | --- | --- | --- |
| `390 px` (phone) | `MobileTopBar` end slot (`size="icon-touch"` 44 px target) | `ResponsiveSheet` (`variant="bottom"`, `max-h-[85dvh]`, scrollable body) | Single-column `RowList` (`min-h-11` rows): `/me/notifications` first (`InfiniteScrollTrigger`), `StockAlertsSection` below; `markAllRead` in header |
| `768 px` (tablet) | `MobileTopBar` end slot (`size="icon-touch"` 44 px target) | `ResponsiveSheet` (`variant="bottom"`, `max-h-[85dvh]`, scrollable body) | Single-column `RowList` with wider title/timestamp row spacing: `/me/notifications` first, `StockAlertsSection` below |
| `1440 px` (desktop) | `ShellHeader` `headerActions` (between `OrgWorkspaceSwitcher` and user `Popover`) | `ResponsiveSheet` (`variant="drawer"`, end-aligned side sheet in RTL/LTR) | Side-drawer `RowList`: header `X` + `markAllRead`, `/me/notifications` first, `StockAlertsSection` below |

## Permission gates (`can(permission)`)

All visibility and actions use declarative `can(permission)` checks and server forced RLS (`recipient_subject = caller`).

| Element | Gate | Behaviour when denied / scoped |
| --- | --- | --- |
| Bell `Button` in `MobileTopBar` / `ShellHeader` | Signed-in member in active org (`null` permission) | **Always shown** to every signed-in member (removes old `balancesVisible` gate on the bell itself) |
| Unread count `Badge` on bell | `unread_count + permitted_stock_alert_count > 0` | `hidden` when `0`, loading, or initial fetch failed; displays localized `"99+"` when `> 99` |
| `/me/notifications` `RowList` | Forced RLS (`recipient_subject = caller`) | Member sees only notifications addressed to them (assigned discrepancies or sites where they hold `discrepancies.resolve`) |
| Row navigation (`link_ref`) | Destination route's own `can(permission)` & `AllowedScopes` | Clicking marks read and navigates; target route handles access if role changed since creation |
| `notifications.markAllRead` `Button` | `unread_count > 0` | `hidden` or disabled when `unread_count === 0` |
| `StockAlertsSection` (`AlertsSheet` groups) | `modules.has("inventory")` && `can("inventory.balance.read")` | `hidden` for `accountant`, `cashier`, `staff`, or when `inventory` module is off |

## Empty, loading and error states

- **Loading:** Bell `Button` renders immediately with no `Badge` while initial counts load (no loading/stale badge flash). Opening the sheet while queries are pending renders `LoadingSpinner` / `Skeleton` rows.
- **Empty:** Zero `/me/notifications` rows and either zero stock alerts or `!can("inventory.balance.read")` renders `EmptyState` (`notifications.emptyTitle`, `notifications.emptyHint`).
- **Error:**
  - Initial badge fetch failure: bell `Button` remains visible without a badge and never blocks shell navigation.
  - Sheet initial load failure: `InlineLoadError` with `common.retry`.
  - Next-page pagination failure: retry action inside `InfiniteScrollTrigger`.
  - Mark-read or mark-all-read failure: inline `Alert` (`notifications.markReadFailed`) inside sheet; item retains its unread indicator.

## Future changes

1. **New notification `kind` (e.g., `day_close_overdue` or `cheque_due_soon`):** Add its `notifications.kind.<kind>` badge variant and `notifications.item.<title_key>` i18n template plus `link_ref` target mapping; `RowList` renders it with zero layout changes.
2. **Additional feed section (e.g., approval requests):** Insert a new permission-gated `RowList` block in the `ResponsiveSheet` body using the same `can(permission)` guard pattern as `StockAlertsSection`.
3. **External delivery preferences (Telegram / email / push beyond M2):** Add a settings link/icon in the `ResponsiveSheet` header linking to `/me` notification preferences without altering the in-app feed structure.
