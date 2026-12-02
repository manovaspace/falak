---
id: workspace/needs-attention-strip
module: workspace
personas: [owner, admin, site_manager, accountant, cashier, supervisor, staff, developer]
devices: [phone, tablet, desktop]
routes: [/, /finance, /inventory, /people, /sales]
permissions: [discrepancies.read, finance.entries.read, finance.accounts.read, finance.accounts.reconcile, inventory.balance.read, users.staff.manage, iam.assignments.manage, sales.day_close.read]
entitlement: none
status: draft
---

# Needs-attention strip on the home page

> Proposed M2 flow spec and layout draft for owner review (#532). Copy uses catalog keys only (`needsAttention.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Surface urgent, actionable counts (open discrepancies from `GET /api/v1/discrepancies/summary`, money accounts not reconciled for N days from #531, plus existing unpaid expenses, low/out-of-stock items, and pending invitations) as one compact strip on the home page (`/`) and module homes so users spot issues immediately without blocking work. Any row whose count is zero or whose permission/module is missing stays hidden; when no rows qualify, the entire strip is hidden (`AttentionStrip`).

Users by role (from `AGENTS.md`, `apps/web/src/lib/attention.ts`, and #527 / #531):

- **Developer:** Sees all enabled-module attention rows org-wide.
- **Owner:** Sees all enabled-module attention rows org-wide (open discrepancies, stale-reconciliation accounts, unpaid expenses, low/out-of-stock items, pending invitations, and open day closes if enabled).
- **Admin:** Same org-wide visibility as Owner.
- **Site manager:** Sees site-scoped counts for assigned sites only (discrepancies via `discrepancies.read`, stale-reconciliation accounts via `finance.accounts.read` / `.reconcile`, unpaid expenses via `finance.entries.read`, stock alerts via `inventory.balance.read`, site invites if granted).
- **Accountant:** Sees finance rows (`unpaidExpenses`, and stale-reconciliation accounts via `finance.accounts.read`; discrepancy row if granted `discrepancies.read`).
- **Cashier:** Sees no discrepancies or account reconciliation rows; sees no strip unless granted `finance.entries.read` (since `Cashier` holds `.own` only) or `sales.day_close.read` (pending owner confirmation).
- **Supervisor:** Sees inventory stock alert rows (`outOfStockItems`, `lowStockItems` via `inventory.balance.read`); sees discrepancy row only if granted `discrepancies.read`.
- **Staff:** Sees no attention rows (`hidden` strip) unless granted a relevant read permission.

## Entry points

- Workspace home `/` (`AllModulesPage`) after sign-in or org switch.
- Module home pages: `/finance`, `/inventory`, `/people`, and `/sales` (when `sales` is enabled).

## Steps

1. **Load home page:** On mount of `/` (or a module home), the client requests only the summary endpoints permitted by the user's capability manifest and enabled modules:
   - `GET /api/v1/discrepancies/summary` when `discrepancies.read` is held (open counts per module and permitted site).
   - Money account reconciliation summary / list filter when `finance` is enabled and `finance.accounts.read` is held (accounts not reconciled for N days).
   - Existing module summaries when permitted (`useUnpaidExpenseCount`, `useStockAlerts`, `usePendingInvites`).
2. **Filter and render rows:**
   - Each attention entry with `count > 0` renders as one tappable `Row` inside `RowList` (`variant="inset"`), showing `needsAttention.row.<key>`, localized count `Badge` (Persian digits on `fa`), and trailing chevron.
   - Rows with `count === 0` or missing permission/entitlement are omitted. If zero rows remain, the strip renders nothing (no empty card).
3. **Navigate to resolve:**
   - Tapping an open-discrepancies row opens `/discrepancies?status=open` (with `&module=<module>` on module homes, or `&site=<id>` if scoped).
   - Tapping a stale-reconciliation accounts row opens `/finance/accounts?staleDays=<N>` (sorted/filtered by "not reconciled for N days").
   - Existing rows keep their routes (`/finance/expenses?status=unpaid`, `/inventory/items?filter=out|low`, `/org/members`).
4. **Return to home:** Resolving a discrepancy or reconciling an account invalidates the summary queries so the strip count decrements or disappears on return.

## States

- **Loading:** Strip stays hidden (reserving no empty box) or shows a subtle compact skeleton row while permitted summary requests are in flight; never flashes an empty state before counts arrive.
- **Empty (all counts 0 or no permitted entries):** Strip renders `null` — completely absent from the DOM so home tiles keep full focus.
- **Error:** If a summary request fails, either that row is omitted silently or an inline compact retry row (`needsAttention.loadError` + `common.retry`) appears inside the strip (pending owner decision; never blocks the module tiles below/above).
- **Ready:** Renders `needsAttention.title` heading and `RowList` containing only rows with `count > 0`, ordered by urgency (discrepancies and overdue items first).
- **Saved:** Not applicable (read-only navigation strip; updates reactively after actions on linked pages).
- **Module off / Read-only subscription:** Rows belonging to a disabled module are omitted (`hidden`); read-only subscription keeps navigation links active so users can inspect open items.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`. All elements in the strip are navigation summaries (none are editable).

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Strip container | `needsAttention.title` | Conditional | At least one visible row has `count > 0` | `read-only` when `rows.length > 0`; `hidden` when `rows.length === 0` |
| Open discrepancies row (cross-module or per-module) | `needsAttention.openDiscrepancies` | Optional (when > 0) | `discrepancies.read` scoped to `AllowedScopes` (site-filtered counts) | `read-only` link when `discrepancies.read` held and `count > 0`; `hidden` if lacking permission or `count === 0` |
| Stale money account reconciliation row | `needsAttention.unreconciledAccounts` | Optional (when > 0) | `finance` enabled + `finance.accounts.read` (or `.reconcile`) within site scope | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Unpaid expenses row (existing) | `needsAttention.unpaidExpenses` | Optional (when > 0) | `finance` enabled + `finance.entries.read` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Out-of-stock / low-stock rows (existing) | `needsAttention.outOfStock`, `.lowStock` | Optional (when > 0) | `inventory` enabled + `inventory.balance.read` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Pending invitations row (existing) | `needsAttention.pendingInvites` | Optional (when > 0) | `users.staff.manage` / `iam.assignments.manage` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Row count badge | `needsAttention.countBadge` | Required per visible row | Same permission & site scope as its row | `read-only` (Persian digits on `fa`); never exposes unpermitted sites' counts |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, tenantTitle or module title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── ModuleGrid (tile grid; 2-3 columns on phone)
    └── AttentionStrip (full-width inset RowList under tiles; hidden if 0 rows)
        ├── StripHeading (needsAttention.title)
        └── AttentionRow* (label, count Badge, chevron)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, tenantTitle or module title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── ModuleGrid (tile grid; 4 columns on tablet)
    └── AttentionStrip (inset RowList under tiles; hidden if 0 rows)
        ├── StripHeading (needsAttention.title)
        └── AttentionRow* (label, count Badge, chevron)
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader (pageTitle, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── ModuleNavbar (on module homes; absent on /)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── ModuleGrid (tile grid; 5-6 columns on desktop)
    └── AttentionStrip (constrained inset RowList under tiles; hidden if 0 rows)
        ├── StripHeading (needsAttention.title)
        └── AttentionRow* (label, count Badge, chevron)
```

## Money and time rules

- **Discrepancies visibility & non-blocking rule (Money §15; #527):** Open discrepancies appear in the module's needs-attention strip via `GET /api/v1/discrepancies/summary` (open counts per module and site) and link to the cross-module inbox; they never block module tiles or operations.
- **Account reconciliation visibility (Money §7; #531):** Accounts not reconciled for N days are surfaced on the finance home so owners and site managers see missing logging early without locking accounts.
- **Site scope & entitlement gating (Money §23; #527, #531):** Counts come from server-scoped queries (`AllowedScopes`) and rows are hidden when the caller lacks the module entitlement or read permission (`docs/ui/decisions.md` 2026-11-24 Q3).
- **Business-day age calculation (Money §21; #525, #531):** "Not reconciled for N days" and overdue discrepancy calculations evaluate elapsed days against `Asia/Tehran` time.

## Owner questions

1. **Owner question:** Should the needs-attention strip appear on the workspace home (`/`) as well as module homes (`/finance`, `/inventory`, `/people`, `/sales`), and should it sit above or below the module tile grid on `/`? (`docs/flows/workspace/home.md` currently notes `/` has no strip yet.)
2. **Owner question:** On `/`, should open discrepancies render as a single combined row (`needsAttention.openDiscrepancies`) linking to `/discrepancies?status=open`, or one row per module/site?
3. **Owner question:** What threshold of days (`N`) defines an account as "not reconciled for N days" in the needs-attention strip?
4. **Owner question:** Should unclosed previous-day day closes appear as a row in the needs-attention strip (requiring a summary count from the sales module for `sales.day_close.read`), or only discrepancies and stale reconciliations in M2?
5. **Owner question:** When a summary request fails on the home page, should the strip show a compact inline retry notice (`InlineLoadError`) or stay hidden so the home grid remains uncluttered?
