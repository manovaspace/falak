---
id: workspace/notification-bell
module: workspace
personas: [owner, admin, site_manager, accountant, cashier, supervisor, staff, developer]
devices: [phone, tablet, desktop]
routes: [/]
permissions: [discrepancies.resolve, inventory.balance.read]
entitlement: none
status: "draft, owner answers recorded"
---

# Notification bell

> M2 flow spec and layout draft with owner answers recorded (2026-12-02, #532). Copy uses catalog keys only (`notifications.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Give every signed-in member an in-app bell in the shell header that opens a unified notifications feed combining assigned discrepancies (`/api/v1/me/notifications` from #528, shown **first**) and inventory stock alerts (`AlertsSheet` out-of-stock and low-stock items, shown **below** when `inventory` is enabled and `can('inventory.balance.read')`). Items inside the sheet are filtered by permission on read; the bell button itself is shown to every signed-in member.

Navigation and actions are gated via one `can(permission)` check over declarative config (no builder pattern).

Users by role (from `AGENTS.md`, `gh issue view 528`, and owner answers 2026-12-02):

- **Developer, Owner, Admin:** See the bell; read their own discrepancy notifications (`GET /api/v1/me/notifications`) across all sites plus inventory stock alerts below when `inventory` is enabled.
- **Site manager:** Sees the bell; receives discrepancy notifications for assigned sites (where they hold `discrepancies.resolve` or are `assignee_subject`) plus permitted site stock alerts below.
- **Supervisor:** Sees the bell; reads their own `/me/notifications` (e.g. if assigned a discrepancy) plus stock alerts below via `inventory.balance.read`.
- **Accountant, Cashier, Staff:** See the bell; read only their own personal notifications (`recipient_subject = caller`, forced RLS — e.g. if assigned a discrepancy directly or granted `discrepancies.resolve` at a site); stock alerts section stays hidden unless `can('inventory.balance.read')`.

## Entry points

- Bell icon button in `MobileTopBar` (390 px, 768 px) and `ShellHeader` (1440 px) across all authenticated ops pages (visible to all signed-in members).

## Steps

1. **Display badge in shell:** On authenticated app shell mount (and on focus/navigation refresh), fetch `GET /api/v1/me/notifications` (first page + `unread_count`) and permitted stock alerts (`can('inventory.balance.read')`). When total badge count `> 0`, show a destructive badge on the bell button; when the count exceeds `99`, display `"99+"` (localized digits on `fa`).
2. **Open unified notification sheet:** Tap the bell button (`notifications.bellLabel`). `ResponsiveSheet` opens (`notifications.title`), showing:
   - **Assigned discrepancies / personal notifications first** (`GET /api/v1/me/notifications`, unread first, paged via `InfiniteScrollTrigger` with `notifications.showMore` fallback).
   - **Stock alerts below** (`notifications.stockAlertsSection`) when `inventory` is enabled and `can('inventory.balance.read')`.
3. **Inspect notification row:** Each notification row displays unread indicator dot (when `read_at === null`), title rendered from `title_key` + `params`, `created_at` formatted in `Asia/Tehran`, and a chevron when `link_ref` is present.
4. **Open and mark one read:** Tap a notification row:
   - If `read_at === null`, immediately call `POST /api/v1/me/notifications/:id/read` and decrement `unread_count`.
   - Close the sheet and navigate to the route resolved from `link_ref` (e.g. `/discrepancies?open=<id>`).
5. **Mark all read:** When `unread_count > 0`, tap `notifications.markAllRead` in the sheet header/top bar. Calls `POST /api/v1/me/notifications/read-all`, marks all visible rows read, sets `unread_count` to `0`, and shows inline confirmation `notifications.allMarkedRead`.

## States

- **Loading:**
  - Bell button is shown immediately, with no badge while initial `unread_count` is loading (matches existing `AppShell` rule: never flash stale or loading badge).
  - Opening the sheet while loading displays row skeletons / spinner (`LoadingSpinner`).
- **Empty:** User has zero notifications (and either lacks `inventory.balance.read` or has zero stock alerts) -> `EmptyState` inside sheet with `notifications.emptyTitle` and `notifications.emptyHint`.
- **Error:**
  - Initial unread count fetch failure: bell stays visible with no badge (does not block shell navigation).
  - Sheet list load failure: `InlineLoadError` with `common.retry`.
  - Next-page load failure: retry control on `InfiniteScrollTrigger`.
  - Mark-read / mark-all-read failure: inline error `notifications.markReadFailed` inside the sheet; notification stays unread.
- **Ready:** Unified feed renders `/me/notifications` (assigned discrepancies first, unread before read) followed by `notifications.stockAlertsSection` when permitted; `notifications.markAllRead` is enabled while `unread_count > 0` and hidden/disabled when `unread_count === 0`.
- **Saved (Read / All read):** Individual row loses its unread indicator immediately after `POST .../read`; `markAllRead` displays inline notice `notifications.allMarkedRead` and updates the header bell badge.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`. Notifications are strictly per-recipient (`recipient_subject`, forced RLS); only `read_at` changes via explicit read actions.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Bell trigger & unread badge | `notifications.bellLabel` | System-derived | Shown to every authenticated member in active org | `read-only` trigger always visible; badge `hidden` when `0` or loading/error, shows localized `"99+"` when `> 99` |
| Notification title (`title_key` + `params`) | `notifications.item.<title_key>` | System-set | `recipient_subject === caller` (site & role resolved at creation time) | `read-only` (shown first in unified feed) |
| Kind badge (`discrepancy_opened`, `discrepancy_reassigned`, `discrepancy_overdue`) | `notifications.kind.<kind>` | System-set | `recipient_subject === caller` | `read-only` |
| Created at (`Asia/Tehran`) | `notifications.createdAt` | System-set | `recipient_subject === caller` | `read-only` |
| Read state (`read_at`) | `notifications.unreadDot` / `notifications.markAllRead` | System-set / user action | Authenticated member owns the notification | `editable` via row tap (`POST .../read`) or `markAllRead` (`POST .../read-all`); `read-only` once `read_at != null` |
| Target link (`link_ref`) | `notifications.openTarget` | Optional | `recipient_subject === caller`; destination route enforces its own module & site gates | `read-only` navigation target; `hidden` if `link_ref` is null |
| Stock alerts section | `notifications.stockAlertsSection` | Conditional | `inventory` enabled + `can('inventory.balance.read')` | `read-only` below `/me/notifications` items when permitted and `count > 0`; `hidden` without `inventory.balance.read` or when `inventory` disabled |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar
│   ├── Start (menu trigger, module/tenant mark)
│   ├── Title (pageTitle)
│   └── End (BellButton shown to all; Badge shows count or "99+" when > 99)
└── NotificationsSheet (ResponsiveSheet bottom/full)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert (mark-read error or allMarkedRead confirmation)
    ├── NotificationRowList (assigned discrepancies first: RowList with unread dot, kind/title, createdAt in Tehran, chevron)
    ├── InfiniteScrollTrigger / ShowMoreButton
    └── StockAlertsSection (below notifications when inventory enabled and can('inventory.balance.read'))
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
│   ├── Start (menu trigger, module/tenant mark)
│   ├── Title (pageTitle)
│   └── End (BellButton shown to all; Badge shows count or "99+" when > 99)
└── NotificationsSheet (ResponsiveSheet)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert
    ├── NotificationRowList (assigned discrepancies first: RowList with unread dot, kind/title, createdAt, chevron)
    ├── InfiniteScrollTrigger / ShowMoreButton
    └── StockAlertsSection (below notifications when inventory enabled and can('inventory.balance.read'))
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader
│   ├── Start (pageTitle, tenant label)
│   └── HeaderActions (allModules launcher, OrgWorkspaceSwitcher, BellButton shown to all with count or "99+", UserMenu)
└── NotificationsSheet (ResponsiveSheet side sheet)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert
    ├── NotificationRowList (assigned discrepancies first: RowList with unread dot, kind/title, createdAt, chevron)
    ├── InfiniteScrollTrigger / ShowMoreButton
    └── StockAlertsSection (below notifications when inventory enabled and can('inventory.balance.read'))
```

## Money and time rules

- **Unified feed & visibility (Decisions 20, 21, 22, 24):** The bell is shown to every signed-in member and opens a unified feed with assigned discrepancies (`/me/notifications`) first and inventory stock alerts below when permitted; items are filtered by permission on read; tapping an unread item marks it read and navigates to `link_ref`; badge counts over 99 display `"99+"`.
- **Declarative `can(permission)` gating (Decision 23):** Navigation entries and action controls use one `can(permission)` check over declarative config (no builder pattern).
- **Discrepancy notification triggers (Money §15; #528):** Notifications fire in-app on discrepancy open, on reassignment, and once per discrepancy per day when ageing past `due_on`. Recipients are members holding `discrepancies.resolve` at the discrepancy's site or the `assignee_subject`.
- **Subject and tenancy isolation (Money §23; #528):** Forced RLS ensures a member reads and marks read only their own rows (`GET /api/v1/me/notifications`); members of other sites never receive another site's discrepancy notification.
- **No external channels in M2 (#528):** Telegram, SMS, email, and push remain out of scope in M2.
- **Timestamps in `Asia/Tehran` (Money §21):** `created_at` and `read_at` are `timestamptz` rendered in `Asia/Tehran` with Persian digits on `fa`.

## Open questions

None open — questions 20–24 answered on 2026-12-02; see [docs/ui/decisions.md](../../ui/decisions.md#2026-12-02--m2-owner-answers).
