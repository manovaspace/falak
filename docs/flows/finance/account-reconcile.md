---
id: finance/account-reconcile
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/accounts]
permissions: [finance.accounts.read, finance.accounts.reconcile, parties.sensitive.read, discrepancies.read]
entitlement: finance
status: "draft, owner answers recorded"
---

# Reconcile a money account

> M2 flow spec and layout draft with owner answers recorded (2026-12-02, #532). Copy uses catalog keys only (`reconcile.*`, `accounts.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Let a permitted user enter a non-tip-box money account's real counted balance (cash in the box, balance in the bank app), see the exact difference against Falak's derived system balance, and record an insert-only reconciliation (`expenses.reconciliations`) stamped at the current time. If the difference is zero, `reason` stays hidden and a clean reconciliation is saved; if non-zero, `reason` is required, a confirmation dialog displays the difference amount, a system `adjustment` entry aligns the account balance to the counted balance, and a `reconciliation_difference` discrepancy opens (self-closing automatically if missing entries dated before the reconciliation are recorded later). Tip-box accounts (`is_tip_box = true`) are reconciled only through Day Close (`docs/flows/sales/day-close.md`), never from `/finance/accounts`.

Navigation and actions are gated via one `can(permission)` check over declarative config (no builder pattern).

Users by role (from `AGENTS.md`, `apps/api/internal/modules/identity/permissions.go`, `gh issue view 531`, and owner answers 2026-12-02):

- **Developer:** Full org-wide access (`finance.accounts.read`, `finance.accounts.reconcile`).
- **Owner:** Full org-wide read and reconciliation across all permitted non-tip-box site-level and org-level money accounts.
- **Admin:** Full org-wide read and reconciliation across all permitted non-tip-box site-level and org-level money accounts.
- **Site manager:** Site-scoped `finance.accounts.read` and `finance.accounts.reconcile` (`AllowedScopes`). Can view and reconcile only non-tip-box money accounts belonging to their assigned sites (`cash_box`, `pos_terminal`, site-scoped `petty_cash`); `tip_box` accounts are reconciled only via Day Close; org-wide accounts (`site_id IS NULL`) are hidden.
- **Accountant:** Holds `finance.accounts.read` AND `finance.accounts.reconcile` across permitted non-tip-box org-level and site-level accounts.
- **Cashier, Supervisor, Staff:** Hidden (no `finance.accounts.*` permissions).

## Entry points

- `/finance/accounts` -> tap a non-tip-box account row -> account detail `full` `Sheet` -> tap `reconcile.startAction`.
- Needs-attention strip on `/` or `/finance` (`needsAttention.unreconciledAccounts`) -> `/finance/accounts?staleDays=7` (filtered/sorted by "not reconciled for 7 days").
- Discrepancy detail sheet for a `reconciliation_difference` discrepancy -> source ref link to the money account.

## Steps

1. **Browse accounts (`/finance/accounts`):**
   - `AppListPage` + `AdaptiveEntityTable` lists active/inactive money accounts within permitted site scopes (`GET /api/v1/money-accounts`), showing account name/holder, kind badge (`cash_box`, `tip_box`, `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`, `marketplace`, `personal`), site (if multi-site), derived `balance_minor_units`, `last_reconciled_at` (relative/Tehran), and `last_reconciliation_difference` badge when non-zero.
   - Users can filter via `FilterSheet` by `status`, `kind`, `site` (if multi-site org-scoped), and "not reconciled for N days" (`staleDays`) using preset thresholds **3, 7, 14, and 30 days**, and sort by "oldest reconciliation first".
2. **Open account detail (`full` `Sheet`):**
   - Tap an account row (`GET /api/v1/money-accounts/:id`).
   - Detail sheet shows current derived `balance_minor_units`, last reconciliation summary (`last_reconciled_at`, `last_reconciliation_difference`), masked or full card/IBAN (`parties.sensitive.read`), and recent reconciliation history list (`reconcile.historySection`).
   - For `tip_box` accounts (`is_tip_box = true`), `reconcile.startAction` is hidden and a read-only note indicates tip-box accounts are reconciled exclusively through Day Close.
3. **Start reconciliation:**
   - User with `can('finance.accounts.reconcile')` on a non-tip-box account taps `reconcile.startAction` in the detail sheet footer/header. The sheet transitions in-place to the Reconcile view (`reconcile.sheetTitle`).
   - Top summary displays `reconcile.systemBalance` (`balance_minor_units` at that moment, `read-only`).
4. **Enter counted balance and conditional reason:**
   - User enters `counted_balance` (whole toman, `AmountInput`).
   - Live readout immediately calculates `difference = counted_balance - system_balance` (`reconcile.diffClean`, `reconcile.diffSurplus`, or `reconcile.diffShortage`).
   - When `difference === 0`, `reconcile.reason` is **hidden**.
   - When `difference !== 0`, `reconcile.reason` appears and is **required** (inline hint `reconcile.reasonRequired`).
5. **Confirm and save reconciliation (`POST /api/v1/finance/money-accounts/:id/reconciliations`):**
   - Tap `reconcile.submitAction` (footer: `common.cancel` first, `reconcile.submitAction` last).
   - When `difference !== 0`, a confirmation dialog (`AlertDialog` — cancel first, confirm last) displays the exact difference amount and explains that an adjustment entry and a `reconciliation_difference` discrepancy will be created. When `difference === 0`, submits directly.
   - Server stamps `reconciled_at` at the current time ("now" — no user-picked past timestamp) and records the insert-only reconciliation row. If `difference !== 0`, server posts one system `adjustment` entry so the account balance equals `counted_balance` and opens one `reconciliation_difference` discrepancy.
   - Sheet switches back to the account detail view showing inline saved banner (`reconcile.savedClean` or `reconcile.savedWithDiff` + link to the opened discrepancy when `can('discrepancies.read')`), refreshed `balance_minor_units`, and the new row at the top of reconciliation history.

## States

- **Loading:** Account list and detail sheet show skeletons; reconciliation history section inside detail shows list skeleton.
- **Empty:**
  - Accounts list empty -> `EmptyState` (`accounts.emptyTitle`).
  - Account has never been reconciled -> `last_reconciled_at` shows `reconcile.neverReconciled`, and history section shows `reconcile.historyEmpty`.
- **Error:**
  - Load failure on accounts, detail, or reconciliation history: `InlineLoadError` with `common.retry`.
  - Missing `reason` when `difference !== 0`: inline field validation error `reconcile.reasonRequired`; submit stays disabled or refuses submit.
  - Submit error (network, `403 forbidden`, `subscription_suspended`, or `tip_box` rejected): inline error inside sheet; typed `counted_balance` and `reason` are preserved.
  - Concurrent balance change warning (if system balance shifted between opening and submit): server computes difference against `system_balance` at that moment or returns conflict if guarded; UI refreshes detail.
- **Ready:** Account detail displays current `balance_minor_units` and `reconcile.startAction` when `can('finance.accounts.reconcile')` and `!account.is_tip_box`; form keeps `reason` hidden while `difference === 0`, requires `reason` when `difference !== 0`, and prompts confirmation with the difference amount when `difference !== 0`.
- **Saved (Clean):** `difference === 0`. Inline banner `reconcile.savedClean` appears in detail sheet; no adjustment entry and no discrepancy are created; `last_reconciled_at` updates to current time and `last_reconciliation_difference` becomes `0`.
- **Saved (With difference):** `difference !== 0`. Inline banner `reconcile.savedWithDiff` appears with the adjustment amount and a link to the `reconciliation_difference` discrepancy (when `can('discrepancies.read')`); `balance_minor_units` now equals `counted_balance`.
- **Auto-resolved discrepancy state:** In the account's reconciliation history, rows whose linked `reconciliation_difference` discrepancy was later self-closed (`CloseBySource` after recording missing backdated entries) show a `reconcile.discrepancyResolvedBadge` next to the difference.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Account name, kind, site, currency | `accounts.name`, `.kind`, `.site`, `.currency` | System/account | `finance.accounts.read` scoped to `AllowedScopes` (org-level `site_id = NULL` accounts `hidden` to site-scoped users) | `read-only` in detail and reconcile views (`tip_box` accounts show read-only Day Close reconciliation note; `reconcile.startAction` `hidden`) |
| Card number / IBAN | `accounts.cardOrIban` | Optional on account | `parties.sensitive.read` unmasks (#531 / expenses.md) | `half-hidden` (last 4 characters only) without `parties.sensitive.read`; `read-only` (full value) with `parties.sensitive.read` |
| System balance (`balance_minor_units`) | `reconcile.systemBalance` | Derived | `finance.accounts.read` within site scope | `read-only` |
| Last reconciled at / last difference | `reconcile.lastReconciledAt`, `.lastDiff` | Derived | `finance.accounts.read` within site scope | `read-only` (`reconcile.neverReconciled` when null) |
| Counted balance | `reconcile.countedBalance` | Required | `finance.accounts.reconcile` within account's site scope (non-tip-box only) | `hidden` without `finance.accounts.reconcile` or on `tip_box` accounts; `editable` inside reconcile form for permitted users |
| Difference (`counted - system`) | `reconcile.difference` | Derived | `finance.accounts.reconcile` within account's site scope (non-tip-box only) | `hidden` without `finance.accounts.reconcile` or on `tip_box` accounts; `read-only` live calculation inside reconcile form |
| Reason | `reconcile.reason` | Required when `difference !== 0` | `finance.accounts.reconcile` within account's site scope (non-tip-box only) | `hidden` when `difference === 0`, without `finance.accounts.reconcile`, or on `tip_box` accounts; `editable` (required) inside reconcile form when `difference !== 0` |
| Reconciled at | `reconcile.reconciledAt` | System-set ("now") | Server stamps current time on submit | Not editable in form (current time only); `read-only` in history |
| Reconciliation history rows (`reconciled_at`, `reconciled_by`, `counted_balance`, `system_balance`, `difference`, `reason`, `resulting_entry_id`, `discrepancy_id`) | `reconcile.historyRow` | System-set (insert-only) | `finance.accounts.read` within site scope; discrepancy link gated by `discrepancies.read` | `read-only`; discrepancy link `hidden` (or non-interactive) without `discrepancies.read` |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, accounts.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button · SortSheet button)
│   ├── ActiveFilterChipsRow (status, kind, site, staleDays presets: 3, 7, 14, 30)
│   ├── AccountCardList (AdaptiveEntityTable mobile cards: name/holder, kind, half-hidden last-4, balance, last_reconciled_at + last_diff badge)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (opens on row tap; switches in-sheet to ReconcileFormView for non-tip-box accounts)
    ├── SheetHeader (close X, reconcile.sheetTitle or accounts.detailTitle)
    ├── InlineAlert (saved notice, tip_box Day Close hint, or error)
    ├── AccountHeaderCard (name, kind, site, half-hidden/full card or IBAN, current systemBalance)
    ├── ReconcileFormSection (when reconciling: systemBalance read-only, countedBalance input, live difference readout, conditional reason when difference != 0)
    ├── ReconcileDiffConfirmDialog (when difference != 0: displays difference amount; cancel first, confirm last)
    ├── ReconciliationHistoryList (when viewing detail: insert-only rows with Tehran timestamp, actor, difference, reason, discrepancy link)
    └── StickySheetFooter (secondary: common.cancel | primary: reconcile.startAction [hidden on tip_box] or reconcile.submitAction)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, accounts.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput · FilterSheet · SortSheet)
│   ├── ActiveFilterChipsRow (presets: 3, 7, 14, 30 days)
│   ├── AccountCardList (2-column adaptive card grid with balance and last reconciliation summary)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (in-sheet detail <-> reconcile navigation for non-tip-box accounts)
    ├── SheetHeader (close X, title)
    ├── InlineAlert
    ├── TwoColumnSummaryRow
    │   ├── AccountFactsCard (name, kind, site, card/IBAN)
    │   └── BalanceAndLastReconcileCard (derived systemBalance, last_reconciled_at, last_diff)
    ├── ReconcileFormSection (systemBalance, countedBalance, live difference, conditional reason when difference != 0)
    ├── ReconcileDiffConfirmDialog (when difference != 0: displays difference amount; cancel first, confirm last)
    ├── ReconciliationHistoryList
    └── StickySheetFooter (secondary first | primary last)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (finance.title -> accounts.title)
├── ShellHeader (accounts.title, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── ModuleNavbar (finance sections)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── PageHeaderActions (add account button)
│   ├── StickySearchToolbar (SearchInput · FilterSheet · SortSheet)
│   ├── ActiveFilterChipsRow (presets: 3, 7, 14, 30 days)
│   ├── AccountDataTable (AdaptiveEntityTable, <= 5 Essential columns: account name + kind, site, derived balance, last_reconciled_at, last_reconciliation_difference; Standard: status, card/IBAN last-4)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (in-sheet detail <-> reconcile navigation for non-tip-box accounts)
    ├── SheetHeader (close X, title)
    ├── InlineAlert
    ├── AccountOverviewGrid (facts card + balance & reconciliation status card)
    ├── ReconcileFormGrid (systemBalance + live difference summary alongside countedBalance + conditional reason when difference != 0)
    ├── ReconcileDiffConfirmDialog (when difference != 0: displays difference amount; cancel first, confirm last)
    ├── ReconciliationHistoryList
    └── SheetFooter (secondary first | primary last)
```

## Money and time rules

- **Derived balances & uncleared cheques (Money §7, §18.3; #531):** Account balances are never stored; they derive from `opening + in + incoming_transfer + adjustment - out - outgoing_transfer - active_payments`, excluding drafts, voids, and uncleared cheques.
- **Insert-only reconciliation, confirmation & adjustment entry (Money §7, §13; #531; Decisions 27, 28):** `expenses.reconciliations` is insert-only. When `difference === 0`, the reason field is hidden and submission needs no confirmation dialog. When `difference !== 0`, `reason` is required, submission requires a confirmation dialog naming the difference amount, and saving posts one system `adjustment` entry sourced from the reconciliation so the account balance matches `counted_balance` immediately.
- **Self-closing `reconciliation_difference` discrepancy (Money §15; #531):** A non-zero difference opens a `reconciliation_difference` discrepancy. Recording missing entries dated before the reconciliation automatically closes the discrepancy through the discrepancies port (`CloseBySource`).
- **Tip-box exclusion (Decision 30):** Tip-box accounts (`is_tip_box = true`) are reconciled only through Day Close (`docs/flows/sales/day-close.md`), never from `/finance/accounts`.
- **Permissions, site scope & masking (Money §23; IAM §6, §7; #531; Decisions 23, 25):** `accountant` holds `finance.accounts.reconcile` alongside `owner`, `admin`, and `site_manager` (site-scoped for site managers). Actions use one `can(permission)` check over declarative config (no builder pattern). Card numbers and IBANs are `half-hidden` (last 4 digits) without `parties.sensitive.read`.
- **Timestamps in `Asia/Tehran` & current-time stamp (Money §21; Decisions 26, 29):** `reconciled_at` always stamps the current time ("now") at submission (no custom past timestamp). `reconciled_at` and `last_reconciled_at` are `timestamptz` shown in `Asia/Tehran` with Persian digits on `fa`; "not reconciled for N days" evaluates against Tehran calendar days with filter presets `3`, `7`, `14`, and `30` days.

## Open questions

None open — questions 25–30 answered on 2026-12-02; see [docs/ui/decisions.md](../../ui/decisions.md#2026-12-02--m2-owner-answers).
