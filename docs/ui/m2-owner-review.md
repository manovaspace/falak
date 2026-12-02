---
title: M2 owner review — flow specs and layout drafts
description: Approval checklist and open owner questions for the five M2 screens (#532).
---

# M2 owner review

Summary of the five M2 flow specs and layout drafts (`status: draft`) prepared for owner approval before UI implementation (#532).

## What the owner must approve (one line per screen)

1. **Day close per site and business date** ([`sales/day-close`](../flows/sales/day-close.md)) — Approve the `/sales/day-closes` list + single `full` `Sheet` layout across 390/768/1440 px (sales lines, cash box count, tips split, tip box count, close/reopen lifecycle) and confirm role access (`cashier` close vs draft-only, `accountant` read-only) and module placement.
2. **Discrepancies inbox and detail** ([`discrepancies/inbox-and-detail`](../flows/discrepancies/inbox-and-detail.md)) — Approve the `/discrepancies` cross-module `AppListPage` + `full` `Sheet` detail/resolve/dismiss layout across 390/768/1440 px, default `open` filter, and role defaults.
3. **Needs-attention strip on the home page** ([`workspace/needs-attention-strip`](../flows/workspace/needs-attention-strip.md)) — Approve adding the needs-attention `RowList` strip to `/` (and updating module homes with open discrepancies and stale-reconciliation accounts) plus its placement and day threshold.
4. **Notification bell** ([`workspace/notification-bell`](../flows/workspace/notification-bell.md)) — Approve how `/api/v1/me/notifications` in the shell bell coexists with (or replaces) the existing inventory stock alerts sheet, visibility for non-inventory roles, and desktop sheet vs popover surface.
5. **Reconcile a money account** ([`finance/account-reconcile`](../flows/finance/account-reconcile.md)) — Approve embedding the reconciliation form and insert-only history inside the `/finance/accounts` `full` `Sheet`, the "not reconciled for N days" filter/sort, and role permissions (`accountant`).

## Owner questions across the five specs

### 1. Day close per site and business date (`docs/flows/sales/day-close.md`)

1. Should `cashier` be allowed to finalize (`sales.day_close.close`) a day close, or only save an open day close (`sales.day_close.write`) for the `site_manager` to review and close?
2. Should `accountant` have read-only access (`sales.day_close.read`) to day closes to verify bank, POS, and marketplace settlements?
3. When closing a day where `over_or_short != 0`, should the UI show an extra confirmation warning naming the difference (which will create an adjustment entry and a `cash_over_short` discrepancy), or close directly in one tap?
4. Does `sales` appear as its own top-level module tile (`/sales` -> `/sales/day-closes`, `/sales/channels`) on `/`, or inside `/finance`? (Note: `docs/ui/rules.md` route map and `apps/web/src/lib/modules.ts` do not list `/sales` yet.)
5. If a payment method or marketplace channel lacks a site money-account mapping on close (`400`), should the error alert offer a direct shortcut to configure the mapping, or leave mapping setup in admin settings only?
6. Should `order_count` on each sales line be visible by default on every row or tucked behind an optional toggle so shift staff only fill amounts?
7. When `tip_box_counted_cash != tip_box_expected_cash`, should the UI only display the tip-box difference, or does the owner expect a tip-box mismatch to open a discrepancy as well?
8. Issue #529 defines permission keys `sales.day_close.*`, whereas `docs/design/2026-11-27-iam-design.md` §3.2 listed `sales.close.*`. Confirm `sales.day_close.*` is the canonical key set.

### 2. Discrepancies inbox and detail (`docs/flows/discrepancies/inbox-and-detail.md`)

9. What should the web route path for the discrepancies inbox be (`/discrepancies` at workspace level, or `/finance/discrepancies`)?
10. When opening the inbox without query params, should it default to `status=open` (with `FilterSheet` allowing `resolved`, `dismissed`, `all`) or show `all`?
11. Should `discrepancies.resolve` holders be able to reassign `assignee_subject` or change `due_on` directly from the discrepancy detail sheet? (#528 mentions reassignment notifications, while #527 lists only `resolve` and `dismiss` action routes.)
12. Should `accountant` hold `discrepancies.read` (and/or `discrepancies.resolve` for finance kinds), and should `supervisor` hold `discrepancies.read` for inventory kinds? (#527 specifies defaults only for owner, manager/admin, and site manager.)
13. After resolving or dismissing a discrepancy, should the detail sheet stay open showing the saved final state, or close immediately back to the inbox list?
14. When resolving a discrepancy, is `resolution_note` optional across all resolution kinds or required for specific choices (such as explaining cash over/short or accepting a loss)?

### 3. Needs-attention strip on the home page (`docs/flows/workspace/needs-attention-strip.md`)

15. Should the needs-attention strip appear on the workspace home (`/`) as well as module homes (`/finance`, `/inventory`, `/people`, `/sales`), and should it sit above or below the module tile grid on `/`? (`docs/flows/workspace/home.md` currently notes `/` has no strip yet.)
16. On `/`, should open discrepancies render as a single combined row (`needsAttention.openDiscrepancies`) linking to `/discrepancies?status=open`, or one row per module/site?
17. What threshold of days (`N`) defines an account as "not reconciled for N days" in the needs-attention strip?
18. Should unclosed previous-day day closes appear as a row in the needs-attention strip (requiring a summary count from the sales module for `sales.day_close.read`), or only discrepancies and stale reconciliations in M2?
19. When a summary request fails on the home page, should the strip show a compact inline retry notice (`InlineLoadError`) or stay hidden so the home grid remains uncluttered?

### 4. Notification bell (`docs/flows/workspace/notification-bell.md`)

20. Today the shell bell opens `AlertsSheet` (out-of-stock and low-stock items, gated by `inventory.balance.read`). Should the bell become a unified notifications sheet (showing `/me/notifications` first and stock alerts below when permitted), or should stock alerts live exclusively in the inventory needs-attention strip while the bell serves `/me/notifications`?
21. Should the bell button be shown to every signed-in member (even when `unread_count === 0` and they lack `inventory.balance.read`), or hidden when a member holds neither `discrepancies.resolve` nor `inventory.balance.read`?
22. When a user taps an unread notification with a `link_ref`, should it mark as read immediately and close the sheet before navigating?
23. On desktop (1440 px), should tapping the bell open a side `Sheet` (matching `ResponsiveSheet` used by `AlertsSheet`) or an anchored `Popover`?
24. When `unread_count` exceeds 99, should the bell badge display `99+` (localized) or the full number?

### 5. Reconcile a money account (`docs/flows/finance/account-reconcile.md`)

25. Should `accountant` be granted `finance.accounts.reconcile` (especially for org-level bank accounts and cards), or keep reconciliation restricted to `owner`, `admin`, and `site_manager`? (`apps/api/internal/modules/identity/permissions.go` on `main` grants `accountant` `finance.accounts.read` only.)
26. What preset day threshold(s) (`N` days) should the "not reconciled for N days" filter on `/finance/accounts` offer (for example 3, 7, 14, or 30 days, or a custom input)?
27. When `counted_balance === system_balance` (`difference === 0`), should the `reason` field be hidden, or stay visible as optional? (#531 requires a reason only when `difference !== 0`.)
28. When `difference !== 0`, should saving require a confirmation prompt (explaining that an adjustment entry and a `reconciliation_difference` discrepancy will be created), or submit directly once a reason is typed?
29. Is reconciliation always stamped at the current moment ("now"), or should a user be able to pick a past `reconciled_at` timestamp (e.g., end of a bank statement day)? (#531 says "system balance at that moment".)
30. Should `tip_box` (`is_tip_box = true`) accounts be reconcilable from `/finance/accounts` as well, or only through the Day Close tip-box count?
