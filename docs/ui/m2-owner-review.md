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

Owner answers recorded 2026-12-02; approval of layouts still pending.

All 30 answered 2026-12-02; see docs/ui/decisions.md entry '2026-12-02 · M2 owner answers'.
