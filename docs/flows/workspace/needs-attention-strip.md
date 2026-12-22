---
id: workspace/needs-attention-strip
module: workspace
personas: [owner, admin, site_manager, accountant, cashier, supervisor, staff, developer]
devices: [phone, tablet, desktop]
routes: [/, /finance, /inventory, /people, /sales]
permissions: [discrepancies.read, finance.entries.read, finance.accounts.read, finance.accounts.reconcile, inventory.balance.read, users.staff.manage, iam.assignments.manage, sales.day_close.read]
entitlement: none
status: "approved 2026-12-08"
---

# Needs-attention strip on the home page

> M2 flow spec and layout, approved 2026-12-08 (owner answers of 2026-12-02, #532). Copy uses catalog keys only (`needsAttention.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Surface urgent, actionable counts — open discrepancies (`GET /api/v1/discrepancies/summary`, shown as one combined row on `/`, with site split in the `/discrepancies` list), money accounts not reconciled after 7 days (threshold is the `not_reconciled_days` query param, default 7), unclosed previous-day day closes (`sales.day_close.read`), plus existing unpaid transactions, low/out-of-stock items, and pending invitations — as one compact strip **above the module tiles** on the home page (`/`) and module homes, with **one row per kind**. Any row whose count is zero or whose permission/module is missing stays hidden; when no rows qualify, the entire strip is hidden (`AttentionStrip`).

Strip row visibility and navigation use one `can(permission)` check over declarative config (no builder pattern).

Users by role (from `AGENTS.md`, `apps/web/src/lib/attention.ts`, #527 / #531, and owner answers 2026-12-02):

- **Developer:** Sees all enabled-module attention rows org-wide.
- **Owner:** Sees all enabled-module attention rows org-wide (open discrepancies, accounts not reconciled after 7 days, unclosed previous-day day closes, unpaid transactions, low/out-of-stock items, pending invitations).
- **Admin:** Same org-wide visibility as Owner.
- **Site manager:** Sees site-scoped counts for assigned sites only (discrepancies via `discrepancies.read`, accounts not reconciled after 7 days via `finance.accounts.read` / `.reconcile`, unclosed previous-day day closes via `sales.day_close.read`, unpaid transactions via `finance.entries.read`, stock alerts via `inventory.balance.read`, site invites if granted).
- **Accountant:** Sees finance rows (`unpaidTransactions`, accounts not reconciled after 7 days via `finance.accounts.read` / `.reconcile`), open discrepancies (`discrepancies.read`), and unclosed previous-day day closes (`sales.day_close.read`).
- **Cashier:** Sees unclosed previous-day day closes for their assigned site (`sales.day_close.read`); sees no discrepancies or account reconciliation rows.
- **Supervisor:** Sees inventory stock alert rows (`outOfStockItems`, `lowStockItems` via `inventory.balance.read`) and open discrepancies (`discrepancies.read`).
- **Staff:** Sees no attention rows (`hidden` strip) unless granted a relevant read permission.

## Entry points

- Workspace home `/` (`AllModulesPage`) after sign-in or org switch.
- Module home pages: `/finance`, `/inventory`, `/people`, and `/sales` (when `sales` is enabled).

## Steps

1. **Load home page:** On mount of `/` (or a module home), the client requests only the summary endpoints permitted by `can(permission)` and enabled modules:
   - `GET /api/v1/discrepancies/summary` when `can('discrepancies.read')` (open count across permitted sites, rendered as one combined row on `/`).
   - Money account reconciliation summary / list filter when `finance` is enabled and `can('finance.accounts.read')` (accounts not reconciled after `7` days; threshold is the `not_reconciled_days` query param, default 7).
   - Sales unclosed previous-day day closes summary when `sales` is enabled and `can('sales.day_close.read')`.
   - Existing module summaries when permitted (`useUnpaidTransactionCount`, `useStockAlerts`, `usePendingInvites`).
2. **Filter and render rows above tiles:**
   - Each attention kind with `count > 0` renders as one tappable `Row` inside `RowList` (`variant="inset"`) **above** `ModuleGrid`, showing `needsAttention.row.<key>`, localized count `Badge` (Persian digits on `fa`), and trailing chevron.
   - Open discrepancies render as one combined row (`needsAttention.openDiscrepancies`) rather than splitting by site in the strip; per-site breakdown lives inside `/discrepancies`.
   - Rows with `count === 0` or missing permission/entitlement are omitted. If zero rows remain and no summary errored, the strip renders nothing (no empty card).
3. **Navigate to resolve:**
   - Tapping the open-discrepancies row opens `/discrepancies?status=open` (with `&module=<module>` on module homes).
   - Tapping the stale-reconciliation accounts row opens `/finance/accounts?staleDays=7`.
   - Tapping the unclosed previous-day day closes row opens `/sales/day-closes?status=open`.
   - Existing rows keep their routes (`/finance/transactions?status=unpaid`, `/inventory/items?filter=out|low`, `/org/members`).
4. **Return to home:** Resolving a discrepancy, finalizing a previous-day day close, or reconciling an account invalidates the summary queries so the strip count decrements or disappears on return.

## States

- **Loading:** Strip stays hidden (reserving no empty box) or shows a subtle compact skeleton row above tiles while permitted summary requests are in flight; never flashes an empty state before counts arrive.
- **Empty (all counts 0 or no permitted entries):** Strip renders `null` — completely absent from the DOM so home tiles keep full focus.
- **Error:** If a summary request fails, the strip shows a compact inline `"couldn't load, retry"` notice (`InlineLoadError` with `common.retry`) while the rest of the page — including `ModuleGrid` below and any other loaded rows — renders normally without blocking.
- **Ready:** Renders `needsAttention.title` heading and `RowList` above the module tiles containing one row per kind with `count > 0`, ordered by urgency (discrepancies and overdue items first).
- **Saved:** Not applicable (read-only navigation strip; updates reactively after actions on linked pages).
- **Module off / Read-only subscription:** Rows belonging to a disabled module are omitted (`hidden`); read-only subscription keeps navigation links active so users can inspect open items.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`. All elements in the strip are navigation summaries (none are editable).

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Strip container | `needsAttention.title` | Conditional | At least one visible row has `count > 0` or a summary load error | `read-only` above tiles when `rows.length > 0` or error; `hidden` when `rows.length === 0` |
| Open discrepancies row (combined) | `needsAttention.openDiscrepancies` | Optional (when > 0) | `can('discrepancies.read')` scoped to `AllowedScopes` | One combined `read-only` link to `/discrepancies?status=open` when `count > 0` (site split inside `/discrepancies`); `hidden` otherwise |
| Stale money account reconciliation row (7+ days) | `needsAttention.unreconciledAccounts` | Optional (when > 0) | `finance` enabled + `can('finance.accounts.read')` (or `.reconcile`) within site scope | `read-only` link to `/finance/accounts?staleDays=7` when permitted and `count > 0`; `hidden` otherwise |
| Unclosed previous-day day closes row | `needsAttention.unclosedDayCloses` | Optional (when > 0) | `sales` enabled + `can('sales.day_close.read')` within site scope | `read-only` link to `/sales/day-closes?status=open` when permitted and `count > 0`; `hidden` otherwise |
| Unpaid transactions row (existing) | `needsAttention.unpaidTransactions` | Optional (when > 0) | `finance` enabled + `can('finance.entries.read')` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Out-of-stock / low-stock rows (existing) | `needsAttention.outOfStock`, `.lowStock` | Optional (when > 0) | `inventory` enabled + `can('inventory.balance.read')` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Pending invitations row (existing) | `needsAttention.pendingInvites` | Optional (when > 0) | `can('users.staff.manage')` / `can('iam.assignments.manage')` | `read-only` link when permitted and `count > 0`; `hidden` otherwise |
| Summary load error notice | `needsAttention.loadError` | Conditional (on fetch failure) | Matches failed summary's permission | `read-only` inline `"couldn't load, retry"` notice (`InlineLoadError` + `common.retry`); page continues rendering |
| Row count badge | `needsAttention.countBadge` | Required per visible row | Same permission & site scope as its row | `read-only` (Persian digits on `fa`); never exposes unpermitted sites' counts |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, tenantTitle or module title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── AttentionStrip (full-width inset RowList ABOVE tiles; hidden if 0 rows and no error)
    │   ├── StripHeading (needsAttention.title)
    │   ├── AttentionRow* (one row per kind: label, count Badge, chevron)
    │   └── InlineLoadError (conditional "couldn't load, retry" on summary failure)
    └── ModuleGrid (tile grid; 2-3 columns on phone)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, tenantTitle or module title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── AttentionStrip (inset RowList ABOVE tiles; hidden if 0 rows and no error)
    │   ├── StripHeading (needsAttention.title)
    │   ├── AttentionRow* (one row per kind: label, count Badge, chevron)
    │   └── InlineLoadError (conditional "couldn't load, retry" on summary failure)
    └── ModuleGrid (tile grid; 4 columns on tablet)
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader (pageTitle, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── ModuleNavbar (on module homes; absent on /)
├── SubscriptionNotice (if read-only/suspended)
└── ModuleHome (max-w-7xl)
    ├── ActiveModulesCountLine (on / only)
    ├── AttentionStrip (constrained inset RowList ABOVE tiles; hidden if 0 rows and no error)
    │   ├── StripHeading (needsAttention.title)
    │   ├── AttentionRow* (one row per kind: label, count Badge, chevron)
    │   └── InlineLoadError (conditional "couldn't load, retry" on summary failure)
    └── ModuleGrid (tile grid; 5-6 columns on desktop)
```

## Money and time rules

- **Strip placement & composition (Decisions 15, 16):** Placed above the module tiles on `/` and module homes with one row per kind, hidden when count is zero. Open discrepancies render as one combined row; site-level filtering happens inside `/discrepancies`.
- **Discrepancies visibility & non-blocking rule (Money §15; #527):** Open discrepancies appear in the needs-attention strip via `GET /api/v1/discrepancies/summary` (open counts per module and site) and link to `/discrepancies?status=open`; they never block module tiles or operations.
- **Account reconciliation visibility (Money §7; #531; Decision 17):** Accounts not reconciled after **7 days** (threshold is the `not_reconciled_days` query param, default 7) are surfaced in the strip and link to `/finance/accounts?staleDays=7` without locking accounts.
- **Unclosed previous-day day closes (Decision 18):** Previous business days (evaluated against `Asia/Tehran` and the site's `business_day_cutoff`) whose day close remains `open` or unfinalized are surfaced for `can('sales.day_close.read')` holders.
- **Site scope & declarative `can(permission)` gating (Money §23; #527, #531; Decision 23):** Counts come from server-scoped queries (`AllowedScopes`); rows are gated via one `can(permission)` check over declarative config (no builder pattern) and hidden when entitlement or permission is missing.
- **Business-day age calculation (Money §21; #525, #531):** "Not reconciled after 7 days", unclosed previous-day day closes, and overdue discrepancy calculations evaluate elapsed days against `Asia/Tehran` time.

## Open questions

None open — questions 15–19 answered on 2026-12-02; see [docs/ui/decisions.md](../../ui/decisions.md#2026-12-02--m2-owner-answers).
