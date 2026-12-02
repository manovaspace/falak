---
id: workspace/notification-bell
module: workspace
personas: [owner, admin, site_manager, accountant, cashier, supervisor, staff, developer]
devices: [phone, tablet, desktop]
routes: [/]
permissions: [discrepancies.resolve, inventory.balance.read]
entitlement: none
status: draft
---

# Notification bell

> Proposed M2 flow spec and layout draft for owner review (#532). Copy uses catalog keys only (`notifications.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Give every signed-in member an in-app bell in the shell header that alerts them when a discrepancy is assigned to their role at a site, assigned directly to them, or ages past its `due_on` date (`notifications.notifications` from #528), with unread count badge, mark-as-read, mark-all-read, and direct navigation via `link_ref`.

Users by role (from `AGENTS.md` and `gh issue view 528`):

- **Developer, Owner, Admin:** Receive discrepancy notifications across all sites (as holders of `discrepancies.resolve` org-wide) and read their own notification feed (`GET /api/v1/me/notifications`).
- **Site manager:** Receives discrepancy notifications only for discrepancies at their assigned sites (where they hold `discrepancies.resolve` or are `assignee_subject`).
- **Accountant, Cashier, Supervisor, Staff:** Read only their own personal notifications (`recipient_subject = caller`, forced RLS); in M2 they receive notifications only if assigned a discrepancy directly or granted `discrepancies.resolve` at a site. (Also see owner question on coexisting with `inventory.balance.read` stock alerts.)

## Entry points

- Bell icon button in `MobileTopBar` (390 px, 768 px) and `ShellHeader` (1440 px) across all authenticated ops pages.

## Steps

1. **Display badge in shell:** On authenticated app shell mount (and on focus/navigation refresh), fetch `GET /api/v1/me/notifications` (first page + `unread_count`). When `unread_count > 0`, show a destructive badge with localized count on the bell button.
2. **Open notification sheet:** Tap the bell button (`notifications.bellLabel`). `ResponsiveSheet` opens (`notifications.title`), listing notifications unread first, paged (`InfiniteScrollTrigger` with `notifications.showMore` fallback).
3. **Inspect notification row:** Each row displays unread indicator dot (when `read_at === null`), title rendered from `title_key` + `params`, `created_at` formatted in `Asia/Tehran`, and a chevron when `link_ref` is present.
4. **Open and mark one read:** Tap a notification row:
   - If `read_at === null`, call `POST /api/v1/me/notifications/:id/read` and decrement `unread_count`.
   - Close the sheet and navigate to the route resolved from `link_ref` (e.g. `/discrepancies?open=<id>`).
5. **Mark all read:** When `unread_count > 0`, tap `notifications.markAllRead` in the sheet header/top bar. Calls `POST /api/v1/me/notifications/read-all`, marks all visible rows read, sets `unread_count` to `0`, and shows inline confirmation `notifications.allMarkedRead`.

## States

- **Loading:**
  - Bell button shows no badge while initial `unread_count` is loading (matches existing `AppShell` rule: never flash stale or loading badge).
  - Opening the sheet while loading displays row skeletons / spinner (`LoadingSpinner`).
- **Empty:** User has zero notifications -> `EmptyState` inside sheet with `notifications.emptyTitle` and `notifications.emptyHint`.
- **Error:**
  - Initial unread count fetch failure: bell shows no badge (does not block shell navigation).
  - Sheet list load failure: `InlineLoadError` with `common.retry`.
  - Next-page load failure: retry control on `InfiniteScrollTrigger`.
  - Mark-read / mark-all-read failure: inline error `notifications.markReadFailed` inside the sheet; notification stays unread.
- **Ready:** List shows unread notifications first, followed by read notifications; `notifications.markAllRead` is enabled while `unread_count > 0` and hidden/disabled when `unread_count === 0`.
- **Saved (Read / All read):** Individual row loses its unread indicator immediately after `POST .../read`; `markAllRead` displays inline notice `notifications.allMarkedRead` and removes the header bell badge.
- **Stock alerts coexistence (pending owner decision):** If unified with `AlertsSheet`, an optional `notifications.stockAlertsSection` sits below or in a secondary tab when `inventory.balance.read` is held and `inventory` is enabled.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`. Notifications are strictly per-recipient (`recipient_subject`, forced RLS); only `read_at` changes via explicit read actions.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Bell trigger & unread badge | `notifications.bellLabel` | System-derived | Authenticated member in active org (see Owner question 2 on visibility when count is 0) | `read-only` indicator (`unread_count` badge `hidden` when `0` or loading/error) |
| Notification title (`title_key` + `params`) | `notifications.item.<title_key>` | System-set | `recipient_subject === caller` (site & role resolved at creation time) | `read-only` |
| Kind badge (`discrepancy_opened`, `discrepancy_reassigned`, `discrepancy_overdue`) | `notifications.kind.<kind>` | System-set | `recipient_subject === caller` | `read-only` |
| Created at (`Asia/Tehran`) | `notifications.createdAt` | System-set | `recipient_subject === caller` | `read-only` |
| Read state (`read_at`) | `notifications.unreadDot` / `notifications.markAllRead` | System-set / user action | Authenticated member owns the notification | `editable` via row tap (`POST .../read`) or `markAllRead` (`POST .../read-all`); `read-only` once `read_at != null` |
| Target link (`link_ref`) | `notifications.openTarget` | Optional | `recipient_subject === caller`; destination route enforces its own module & site gates | `read-only` navigation target; `hidden` if `link_ref` is null |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar
│   ├── Start (menu trigger, module/tenant mark)
│   ├── Title (pageTitle)
│   └── End (BellButton with unread_count Badge)
└── NotificationsSheet (ResponsiveSheet bottom/full)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert (mark-read error or allMarkedRead confirmation)
    ├── NotificationRowList (RowList: unread dot, kind/title, createdAt in Tehran, chevron)
    ├── StockAlertsSection (conditional, pending owner decision)
    └── InfiniteScrollTrigger / ShowMoreButton
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar
│   ├── Start (menu trigger, module/tenant mark)
│   ├── Title (pageTitle)
│   └── End (BellButton with unread_count Badge)
└── NotificationsSheet (ResponsiveSheet)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert
    ├── NotificationRowList (RowList: unread dot, kind/title, createdAt, chevron)
    ├── StockAlertsSection (conditional, pending owner decision)
    └── InfiniteScrollTrigger / ShowMoreButton
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader
│   ├── Start (pageTitle, tenant label)
│   └── HeaderActions (allModules launcher, OrgWorkspaceSwitcher, BellButton with unread_count Badge, UserMenu)
└── NotificationsSheet (ResponsiveSheet side sheet; or Popover if owner chooses)
    ├── SheetHeader (close X, notifications.title, notifications.markAllRead action)
    ├── InlineAlert
    ├── NotificationRowList (RowList: unread dot, kind/title, createdAt, chevron)
    ├── StockAlertsSection (conditional, pending owner decision)
    └── InfiniteScrollTrigger / ShowMoreButton
```

## Money and time rules

- **Discrepancy notification triggers (Money §15; #528):** Notifications fire in-app on discrepancy open, on reassignment, and once per discrepancy per day when ageing past `due_on`. Recipients are members holding `discrepancies.resolve` at the discrepancy's site or the `assignee_subject`.
- **Subject and tenancy isolation (Money §23; #528):** Forced RLS ensures a member reads and marks read only their own rows (`GET /api/v1/me/notifications`); members of other sites never receive another site's discrepancy notification.
- **No external channels in M2 (#528):** Telegram, SMS, email, and push remain out of scope in M2.
- **Timestamps in `Asia/Tehran` (Money §21):** `created_at` and `read_at` are `timestamptz` rendered in `Asia/Tehran` with Persian digits on `fa`.

## Owner questions

1. **Owner question:** Today the shell bell opens `AlertsSheet` (out-of-stock and low-stock items, gated by `inventory.balance.read`). Should the bell become a unified notifications sheet (showing `/me/notifications` first and stock alerts below when permitted), or should stock alerts live exclusively in the inventory needs-attention strip while the bell serves `/me/notifications`?
2. **Owner question:** Should the bell button be shown to every signed-in member (even when `unread_count === 0` and they lack `inventory.balance.read`), or hidden when a member holds neither `discrepancies.resolve` nor `inventory.balance.read`?
3. **Owner question:** When a user taps an unread notification with a `link_ref`, should it mark as read immediately and close the sheet before navigating?
4. **Owner question:** On desktop (1440 px), should tapping the bell open a side `Sheet` (matching `ResponsiveSheet` used by `AlertsSheet`) or an anchored `Popover`?
5. **Owner question:** When `unread_count` exceeds 99, should the bell badge display `99+` (localized) or the full number?
