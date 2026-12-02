---
id: finance/account-reconcile
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/accounts]
permissions: [finance.accounts.read, finance.accounts.reconcile, parties.sensitive.read, discrepancies.read]
entitlement: finance
status: draft
---

# Reconcile a money account

> Proposed M2 flow spec and layout draft for owner review (#532). Copy uses catalog keys only (`reconcile.*`, `accounts.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Let a permitted user enter a money account's real counted balance (cash in the box, balance in the bank app), see the exact difference against Falak's derived system balance, and record an insert-only reconciliation (`expenses.reconciliations`). If the difference is zero, a clean reconciliation is saved; if non-zero, a required reason is recorded, a system `adjustment` entry aligns the account balance to the counted balance, and a `reconciliation_difference` discrepancy opens (self-closing automatically if missing entries dated before the reconciliation are recorded later).

Users by role (from `AGENTS.md`, `apps/api/internal/modules/identity/permissions.go`, and `gh issue view 531`):

- **Developer:** Full org-wide access (`finance.accounts.read`, `finance.accounts.reconcile`).
- **Owner:** Full org-wide read and reconciliation across all site-level and org-level money accounts.
- **Admin:** Full org-wide read and reconciliation across all site-level and org-level money accounts.
- **Site manager:** Site-scoped `finance.accounts.read` and `finance.accounts.reconcile` (`AllowedScopes`). Can view and reconcile only money accounts belonging to their assigned sites (`cash_box`, `tip_box`, `pos_terminal`, site-scoped `petty_cash`); org-wide accounts (`site_id IS NULL`) are hidden.
- **Accountant:** Holds `finance.accounts.read` (`read-only` view of accounts, balances, and reconciliation history). Does not hold `finance.accounts.reconcile` in `permissions.go` on `main` (owner question: grant `finance.accounts.reconcile` to Accountant or keep read-only?).
- **Cashier, Supervisor, Staff:** Hidden (no `finance.accounts.*` permissions).

## Entry points

- `/finance/accounts` -> tap an account row -> account detail `full` `Sheet` -> tap `reconcile.startAction`.
- Needs-attention strip on `/` or `/finance` (`needsAttention.unreconciledAccounts`) -> `/finance/accounts?staleDays=<N>` (filtered/sorted by "not reconciled for N days").
- Discrepancy detail sheet for a `reconciliation_difference` discrepancy -> source ref link to the money account.

## Steps

1. **Browse accounts (`/finance/accounts`):**
   - `AppListPage` + `AdaptiveEntityTable` lists active/inactive money accounts within permitted site scopes (`GET /api/v1/money-accounts`), showing account name/holder, kind badge (`cash_box`, `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`, `marketplace`, `personal`), site (if multi-site), derived `balance_minor_units`, `last_reconciled_at` (relative/Tehran), and `last_reconciliation_difference` badge when non-zero.
   - Users can filter via `FilterSheet` by `status`, `kind`, `site` (if multi-site org-scoped), and "not reconciled for N days" (`staleDays`), and sort by "oldest reconciliation first".
2. **Open account detail (`full` `Sheet`):**
   - Tap an account row (`GET /api/v1/money-accounts/:id`).
   - Detail sheet shows current derived `balance_minor_units`, last reconciliation summary (`last_reconciled_at`, `last_reconciliation_difference`), masked or full card/IBAN (`parties.sensitive.read`), and recent reconciliation history list (`reconcile.historySection`).
3. **Start reconciliation:**
   - User with `finance.accounts.reconcile` on that account's scope taps `reconcile.startAction` in the detail sheet footer/header. The sheet transitions in-place to the Reconcile view (`reconcile.sheetTitle`).
   - Top summary displays `reconcile.systemBalance` (`balance_minor_units` at that moment, `read-only`).
4. **Enter counted balance and reason:**
   - User enters `counted_balance` (whole toman, `AmountInput`).
   - Live readout immediately calculates `difference = counted_balance - system_balance` (`reconcile.diffClean`, `reconcile.diffSurplus`, or `reconcile.diffShortage`).
   - When `difference !== 0`, `reconcile.reason` becomes required (inline hint `reconcile.reasonRequired`).
5. **Save reconciliation (`POST /api/v1/finance/money-accounts/:id/reconciliations`):**
   - Tap `reconcile.submitAction` (footer: `common.cancel` first, `reconcile.submitAction` last).
   - Server records the insert-only reconciliation row. If `difference !== 0`, server posts one system `adjustment` entry so the account balance equals `counted_balance` and opens one `reconciliation_difference` discrepancy.
   - Sheet switches back to the account detail view showing inline saved banner (`reconcile.savedClean` or `reconcile.savedWithDiff` + link to the opened discrepancy when `discrepancies.read` is held), refreshed `balance_minor_units`, and the new row at the top of reconciliation history.

## States

- **Loading:** Account list and detail sheet show skeletons; reconciliation history section inside detail shows list skeleton.
- **Empty:**
  - Accounts list empty -> `EmptyState` (`accounts.emptyTitle`).
  - Account has never been reconciled -> `last_reconciled_at` shows `reconcile.neverReconciled`, and history section shows `reconcile.historyEmpty`.
- **Error:**
  - Load failure on accounts, detail, or reconciliation history: `InlineLoadError` with `common.retry`.
  - Missing `reason` when `difference !== 0`: inline field validation error `reconcile.reasonRequired`; submit stays disabled or refuses submit.
  - Submit error (network, `403 forbidden`, `subscription_suspended`): inline error inside sheet; typed `counted_balance` and `reason` are preserved.
  - Concurrent balance change warning (if system balance shifted between opening and submit): server computes difference against `system_balance` at that moment or returns conflict if guarded; UI refreshes detail.
- **Ready:** Account detail displays current `balance_minor_units` and `reconcile.startAction` when `"reconcile"` is permitted; form enables submit once `counted_balance` is entered (and `reason` is non-empty whenever `difference !== 0`).
- **Saved (Clean):** `difference === 0`. Inline banner `reconcile.savedClean` appears in detail sheet; no adjustment entry and no discrepancy are created; `last_reconciled_at` updates and `last_reconciliation_difference` becomes `0`.
- **Saved (With difference):** `difference !== 0`. Inline banner `reconcile.savedWithDiff` appears with the adjustment amount and a link to the `reconciliation_difference` discrepancy (when `discrepancies.read` is held); `balance_minor_units` now equals `counted_balance`.
- **Auto-resolved discrepancy state:** In the account's reconciliation history, rows whose linked `reconciliation_difference` discrepancy was later self-closed (`CloseBySource` after recording missing backdated entries) show a `reconcile.discrepancyResolvedBadge` next to the difference.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Account name, kind, site, currency | `accounts.name`, `.kind`, `.site`, `.currency` | System/account | `finance.accounts.read` scoped to `AllowedScopes` (org-level `site_id = NULL` accounts `hidden` to site-scoped users) | `read-only` in detail and reconcile views |
| Card number / IBAN | `accounts.cardOrIban` | Optional on account | `parties.sensitive.read` unmasks (#531 / expenses.md) | `half-hidden` (last 4 characters only) without `parties.sensitive.read`; `read-only` (full value) with `parties.sensitive.read` |
| System balance (`balance_minor_units`) | `reconcile.systemBalance` | Derived | `finance.accounts.read` within site scope | `read-only` |
| Last reconciled at / last difference | `reconcile.lastReconciledAt`, `.lastDiff` | Derived | `finance.accounts.read` within site scope | `read-only` (`reconcile.neverReconciled` when null) |
| Counted balance | `reconcile.countedBalance` | Required | `finance.accounts.reconcile` within account's site scope | `hidden` without `finance.accounts.reconcile`; `editable` inside reconcile form for permitted users |
| Difference (`counted - system`) | `reconcile.difference` | Derived | `finance.accounts.reconcile` within account's site scope | `hidden` without `finance.accounts.reconcile`; `read-only` live calculation inside reconcile form |
| Reason | `reconcile.reason` | Required when `difference != 0`; optional/unused when `0` | `finance.accounts.reconcile` within account's site scope | `hidden` without `finance.accounts.reconcile` (and pending owner question when `difference === 0`); `editable` inside reconcile form |
| Reconciliation history rows (`reconciled_at`, `reconciled_by`, `counted_balance`, `system_balance`, `difference`, `reason`, `resulting_entry_id`, `discrepancy_id`) | `reconcile.historyRow` | System-set (insert-only) | `finance.accounts.read` within site scope; discrepancy link gated by `discrepancies.read` | `read-only`; discrepancy link `hidden` (or non-interactive) without `discrepancies.read` |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, accounts.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button · SortSheet button)
│   ├── ActiveFilterChipsRow (status, kind, site, staleDays)
│   ├── AccountCardList (AdaptiveEntityTable mobile cards: name/holder, kind, half-hidden last-4, balance, last_reconciled_at + last_diff badge)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (opens on row tap; switches in-sheet to ReconcileFormView)
    ├── SheetHeader (close X, reconcile.sheetTitle or accounts.detailTitle)
    ├── InlineAlert (saved notice or error)
    ├── AccountHeaderCard (name, kind, site, half-hidden/full card or IBAN, current systemBalance)
    ├── ReconcileFormSection (when reconciling: systemBalance read-only, countedBalance input, live difference readout, reason textarea)
    ├── ReconciliationHistoryList (when viewing detail: insert-only rows with Tehran timestamp, actor, difference, reason, discrepancy link)
    └── StickySheetFooter (secondary: common.cancel | primary: reconcile.startAction or reconcile.submitAction)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, accounts.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput · FilterSheet · SortSheet)
│   ├── ActiveFilterChipsRow
│   ├── AccountCardList (2-column adaptive card grid with balance and last reconciliation summary)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (in-sheet detail <-> reconcile navigation)
    ├── SheetHeader (close X, title)
    ├── InlineAlert
    ├── TwoColumnSummaryRow
    │   ├── AccountFactsCard (name, kind, site, card/IBAN)
    │   └── BalanceAndLastReconcileCard (derived systemBalance, last_reconciled_at, last_diff)
    ├── ReconcileFormSection (systemBalance, countedBalance, live difference, reason)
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
│   ├── ActiveFilterChipsRow
│   ├── AccountDataTable (AdaptiveEntityTable, <= 5 Essential columns: account name + kind, site, derived balance, last_reconciled_at, last_reconciliation_difference; Standard: status, card/IBAN last-4)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── AccountDetailFullSheet (in-sheet detail <-> reconcile navigation)
    ├── SheetHeader (close X, title)
    ├── InlineAlert
    ├── AccountOverviewGrid (facts card + balance & reconciliation status card)
    ├── ReconcileFormGrid (systemBalance + live difference summary alongside countedBalance + reason form)
    ├── ReconciliationHistoryList
    └── SheetFooter (secondary first | primary last)
```

## Money and time rules

- **Derived balances & uncleared cheques (Money §7, §18.3; #531):** Account balances are never stored; they derive from `opening + in + incoming_transfer + adjustment - out - outgoing_transfer - active_payments`, excluding drafts, voids, and uncleared cheques.
- **Insert-only reconciliation & adjustment entry (Money §7, §13; #531):** `expenses.reconciliations` is insert-only. Saving a non-zero difference posts one system `adjustment` entry sourced from the reconciliation so the account balance matches `counted_balance` immediately.
- **Self-closing `reconciliation_difference` discrepancy (Money §15; #531):** A non-zero difference opens a `reconciliation_difference` discrepancy. Recording missing entries dated before the reconciliation automatically closes the discrepancy through the discrepancies port (`CloseBySource`).
- **Site scope & masking (Money §23; IAM §6, §7; #531):** `finance.accounts.reconcile` is site-scoped (cash boxes, tip boxes, and POS terminals follow their `site_id`; org-level accounts require org-scoped permission). Card numbers and IBANs are `half-hidden` (last 4 digits) without `parties.sensitive.read`.
- **Timestamps in `Asia/Tehran` (Money §21):** `reconciled_at` and `last_reconciled_at` are `timestamptz` shown in `Asia/Tehran` with Persian digits on `fa`; "not reconciled for N days" evaluates against Tehran calendar days.

## Owner questions

1. **Owner question:** Should `accountant` be granted `finance.accounts.reconcile` (especially for org-level bank accounts and cards), or keep reconciliation restricted to `owner`, `admin`, and `site_manager`? (`apps/api/internal/modules/identity/permissions.go` on `main` grants `accountant` `finance.accounts.read` only.)
2. **Owner question:** What preset day threshold(s) (`N` days) should the "not reconciled for N days" filter on `/finance/accounts` offer (for example 3, 7, 14, or 30 days, or a custom input)?
3. **Owner question:** When `counted_balance === system_balance` (`difference === 0`), should the `reason` field be hidden, or stay visible as optional? (#531 requires a reason only when `difference !== 0`.)
4. **Owner question:** When `difference !== 0`, should saving require a confirmation prompt (explaining that an adjustment entry and a `reconciliation_difference` discrepancy will be created), or submit directly once a reason is typed?
5. **Owner question:** Is reconciliation always stamped at the current moment ("now"), or should a user be able to pick a past `reconciled_at` timestamp (e.g., end of a bank statement day)? (#531 says "system balance at that moment".)
6. **Owner question:** Should `tip_box` (`is_tip_box = true`) accounts be reconcilable from `/finance/accounts` as well, or only through the Day Close tip-box count?
