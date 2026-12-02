---
title: M2 build slices — API, permission and schema mapping
epic: "#454"
milestone: M2
specs:
  - docs/flows/finance/account-reconcile.md
  - docs/flows/sales/day-close.md
  - docs/flows/discrepancies/inbox-and-detail.md
  - docs/flows/workspace/needs-attention-strip.md
  - docs/flows/workspace/notification-bell.md
layouts:
  - docs/ui/m2-layouts/account-reconcile.md
  - docs/ui/m2-layouts/day-close.md
  - docs/ui/m2-layouts/discrepancies-inbox-and-detail.md
  - docs/ui/m2-layouts/needs-attention-strip.md
  - docs/ui/m2-layouts/notification-bell.md
---

# M2 build slices (`apps/api` audit & GitHub tracking)

Audit of all five M2 screens against `main` (post `#556`, `#563`, `#565`) across `apps/api` routes, `sqlc` queries, Goose migrations, and the IAM permission catalog/role templates (`apps/api/internal/modules/identity/permissions.go`).

## Summary of M2 issues (Milestone `M2`, Epic `#454`)

### Backend / IAM gap slices

| Issue | Group | Scope |
| --- | --- | --- |
| `#567` | IAM permission key & role templates | Rename `sales.day_close.close` to `sales.day_close.finalize`; update `cashier`, `accountant`, `supervisor`, and `site_manager` system role templates |
| `#568` | Finance reconciliation API gaps | Reject `is_tip_box = true` on reconcile and omit `"reconcile"` from `allowed_actions`; enforce current server time (remove `reconciled_at` override); Tehran-day `not_reconciled_days` + lightweight stale count; expose self-closed discrepancy status on reconciliation rows |
| `#569` | Sales day close API gaps | `difference_note` column + required check on non-zero cash/tip-box diff; tip-box discrepancy opening on `tip_box_over_short != 0`; live cash/tip-box preview on open `GET /day-closes/:id`; `allowed_actions`, `posted_entry_ids`, and closed `valuations`; `search` filter; `sales.day_close.read` on `/payment-methods` & `/channels`; `GET /api/v1/sales/day-closes/summary` for unclosed previous days |
| `#570` | Discrepancies inbox & history API gaps | Default oldest-first sort (`detected_at ASC`) + `sort`, `search`, and `due` presets; `discrepancies.discrepancy_history` table + `GET /discrepancies/:id/history`; `due_on` editing with history; fixed `resolution_kind` validation (`corrected`, `explained`, `written_off`) + required note for `written_off`; `allowed_actions` |

### UI build slices (one per M2 screen)

| Issue | Screen | Spec & Layout | Blocked by |
| --- | --- | --- | --- |
| `#571` | Money account reconciliation (`/finance/accounts`) | `docs/flows/finance/account-reconcile.md`, `docs/ui/m2-layouts/account-reconcile.md` | `#532`, `#567`, `#568` |
| `#572` | Sales day close (`/sales`, `/sales/day-closes`) | `docs/flows/sales/day-close.md`, `docs/ui/m2-layouts/day-close.md` | `#532`, `#567`, `#569` |
| `#573` | Discrepancies inbox & detail (`/discrepancies`) | `docs/flows/discrepancies/inbox-and-detail.md`, `docs/ui/m2-layouts/discrepancies-inbox-and-detail.md` | `#532`, `#567`, `#570` |
| `#574` | Workspace needs-attention strip (`/`, module homes) | `docs/flows/workspace/needs-attention-strip.md`, `docs/ui/m2-layouts/needs-attention-strip.md` | `#532`, `#567`, `#568`, `#569` |
| `#575` | Unified shell notification bell (`AppShell`) | `docs/flows/workspace/notification-bell.md`, `docs/ui/m2-layouts/notification-bell.md` | `#532` |

---

## Screen 1: Reconcile a money account (`/finance/accounts`)

- **Spec:** `docs/flows/finance/account-reconcile.md`
- **Layout:** `docs/ui/m2-layouts/account-reconcile.md`
- **Entitlement:** `finance`
- **UI slice:** `#571`

| Category | Item | Status | `apps/api` evidence & gap details | Issue |
| --- | --- | --- | --- | --- |
| Route | `GET /api/v1/money-accounts` | `partial` | Mounted (`expenses/handler.go:197`) with `not_reconciled_days`, `sort=oldest_reconciled`, `is_tip_box`, `site_id`, `kind`, `search`, and `SiteScope`. **Gaps:** `allowed_actions` includes `"reconcile"` for `is_tip_box = true` (`allowed_actions.go:632`); `not_reconciled_days` SQL (`expenses.sql:154-156`) uses `now() - make_interval(days => ...)` rather than `Asia/Tehran` calendar days | `#568`, `#571` |
| Route | `GET /api/v1/money-accounts/:id` | `partial` | Mounted (`expenses/handler.go:199`); returns derived `balance_minor_units`, `last_reconciled_at`, `last_reconciled_diff_minor`, and masked card/IBAN. **Gap:** `allowed_actions` includes `"reconcile"` on `tip_box` accounts | `#568`, `#571` |
| Route | `GET /api/v1/money-accounts/:id/reconciliations` (and `/api/v1/finance/money-accounts/:id/reconciliations`) | `partial` | Mounted (`expenses/handler.go:202,204`) with `ListReconciliationsByAccount` (`expenses.sql:396`). **Gap:** `Reconciliation` row (`expenses/store.go:611`) returns `discrepancy_id` only, omitting discrepancy status/resolution kind needed for `reconcile.discrepancyResolvedBadge` | `#568`, `#571` |
| Route | `POST /api/v1/finance/money-accounts/:id/reconciliations` (and `/api/v1/money-accounts/:id/reconciliations`) | `partial` | Mounted (`expenses/handler.go:201,203`); posts adjustment entry and opens `reconciliation_difference` discrepancy (`store_reconciliations.go`). **Gaps:** does not reject `is_tip_box = true` (Decision 30); accepts optional `reconciled_at` in body (`reconciliations.go:18,35-41`) instead of current server time only (Decision 29) | `#568`, `#571` |
| Permission | `finance.accounts.read` | `exists` | `PermFinanceAccountsRead` (`expenses/permissions.go:150`); granted to `developer`, `owner`, `admin`, `site_manager`, `accountant` | `#571` |
| Permission | `finance.accounts.reconcile` | `partial` | `PermFinanceAccountsReconcile` (`expenses/permissions.go:171`) granted to `developer`, `owner`, `admin`, `site_manager`; **missing from `RoleAccountant`** (`identity/permissions.go:578-600`, Decision 25) | `#567`, `#571` |
| Permission | `parties.sensitive.read` | `exists` | `PermPartiesSensitiveRead` (`identity/permissions.go:218`); unmasks card/IBAN in `money_accounts.go:115` | `#571` |
| Permission | `discrepancies.read` | `partial` | `PermDiscrepanciesRead` (`discrepancies/permissions.go:10`); **missing from `RoleAccountant`** (`identity/permissions.go:578-600`, Decision 12) | `#567`, `#571` |
| Table / sqlc | `expenses.accounts` (`last_reconciled_at`, `last_reconciled_diff_minor`, `is_tip_box`) | `exists` | `00064_money_accounts.sql`, `expenses.sql` (`ListMoneyAccounts`, `GetMoneyAccount`, `GetMoneyAccountForUpdate`, `UpdateMoneyAccountReconciled`) | `#568`, `#571` |
| Table / sqlc | `expenses.reconciliations` | `exists` | `00075_reconciliations.sql` (insert-only trigger + forced RLS); `expenses.sql` (`InsertReconciliation`, `CountReconciliationsByAccount`, `ListReconciliationsByAccount`, `ListCandidateReconciliationsForSelfClose`) | `#568`, `#571` |
| Table / sqlc | `expenses.expenses` (`adjustment_direction`) | `exists` | `00065_finance_entries.sql`, `00075_reconciliations.sql` | `#571` |
| Table / sqlc | `discrepancies.discrepancies` & `discrepancy_refs` | `exists` | `00072_discrepancies.sql`; self-closing wired in `store_reconciliations.go:307` and `app/run.go:304` | `#571` |

---

## Screen 2: Day close per site and business date (`/sales/day-closes`)

- **Spec:** `docs/flows/sales/day-close.md`
- **Layout:** `docs/ui/m2-layouts/day-close.md`
- **Entitlement:** `sales`
- **UI slice:** `#572`

| Category | Item | Status | `apps/api` evidence & gap details | Issue |
| --- | --- | --- | --- | --- |
| Route | `GET /api/v1/sales/day-closes` | `partial` | Mounted (`sales/handler.go:49`) with `site_id`, `from`, `to`, `status`, pagination, `SiteScope`. **Gap:** missing `search` query param (site name / note) | `#569`, `#572` |
| Route | `GET /api/v1/sales/day-closes/:id` | `partial` | Mounted (`sales/handler.go:57`). **Gaps:** does not compute/return live `SiteCashBoxesSummary` (`cash_in_minor`, `cash_out_minor`, `cash_sales_minor`, `expected_cash_minor`, `tip_box_opening_minor`, `tip_box_expected_minor`) on open day closes; `DayClose` omits `allowed_actions`, `difference_note`, `valuations`, `posted_entry_ids`, and `tip_box_discrepancy_id` | `#569`, `#572` |
| Route | `POST /api/v1/sales/day-closes` & `PATCH /api/v1/sales/day-closes/:id` | `exists` | Mounted (`sales/handler.go:53,61`) with `expected_version` optimistic concurrency (`409` on conflict) | `#572` |
| Route | `POST /api/v1/sales/day-closes/:id/close` | `partial` | Mounted (`sales/handler.go:65`). **Gaps:** gated by `sales.day_close.close` instead of `sales.day_close.finalize` (Decisions 1, 8); does not accept/require `difference_note` on non-zero difference (Decision 3); does not open discrepancy for `tip_box_over_short != 0` (`day_close_postgres.go:622`, Decision 7); omits `valuations` and `posted_entry_ids` on response | `#567`, `#569`, `#572` |
| Route | `POST /api/v1/sales/day-closes/:id/reopen` | `exists` | Mounted (`sales/handler.go:69`); requires `reason`, appends revision, reverses Finance entries, calls `CloseBySource` | `#572` |
| Route | `GET /api/v1/sales/day-closes/:id/revisions` | `exists` | Mounted (`sales/handler.go:73`); returns `DayCloseRevision` list | `#572` |
| Route | `GET /api/v1/sales/payment-methods` & `GET /api/v1/sales/channels` | `partial` | Mounted (`sales/handler.go:34,35`); **gap:** gated solely by `PermSalesChannelsRead` (`sales.channels.read`), blocking `cashier`/`accountant` who need them on Day Close unless `sales.day_close.read` is also accepted or `sales.channels.read` granted | `#567`, `#569`, `#572` |
| Route | `GET /api/v1/sales/sites/:siteId/payment-method-accounts` | `exists` | Mounted (`sales/handler.go:40`); accepts `sales.day_close.read` or `sales.channels.read` | `#572` |
| Route | `GET /api/v1/structure/settings` & `GET /api/v1/structure/sites` | `exists` | Mounted (`structure/handler.go:24,28`); returns `business_day_cutoff` | `#572` |
| Permission | `sales.day_close.read` | `partial` | `PermSalesDayCloseRead` (`sales/permissions.go:31`); **missing from `RoleCashier`** (`identity/permissions.go:602-609`, Decision 1) | `#567`, `#572` |
| Permission | `sales.day_close.write` | `partial` | `PermSalesDayCloseWrite` (`sales/permissions.go:41`); **missing from `RoleCashier`**, **wrongly granted to `RoleAccountant`** (`identity/permissions.go:578-609`, Decisions 1, 2) | `#567`, `#572` |
| Permission | `sales.day_close.finalize` | `missing` | Catalog defines `sales.day_close.close` (`PermSalesDayCloseClose`) instead of `sales.day_close.finalize` (Decisions 1, 8); **missing from `RoleCashier`**, **wrongly granted to `RoleAccountant`** | `#567`, `#572` |
| Permission | `sales.day_close.reopen` | `partial` | `PermSalesDayCloseReopen` (`sales/permissions.go:63`); **missing from `RoleSiteManager`**, **wrongly granted to `RoleAccountant`** (`identity/permissions.go:543-600`, Decision 2 & layout) | `#567`, `#572` |
| Permission | `sales.channels.read`, `finance.accounts.read`, `parties.read` | `partial` | All keys exist; `sales.channels.read` missing from `RoleCashier` / `RoleAccountant` (see `/payment-methods` & `/channels` route note above) | `#567`, `#572` |
| Table / sqlc | `sales.day_closes` | `partial` | `00074_day_closes.sql`, `00076_day_close_cash.sql`, `queries/day_closes.sql`. **Gaps:** missing `difference_note` column (Decision 3) and `tip_box_discrepancy_id` (or multi-discrepancy linkage, Decision 7) | `#569`, `#572` |
| Table / sqlc | `sales.day_close_lines`, `sales.day_close_tips`, `sales.day_close_revisions`, `sales.payment_method_accounts`, `sales.channels` | `exists` | `00069_sales_channels.sql`, `00074_day_closes.sql`, `00076_day_close_cash.sql`; `queries/channels.sql`, `queries/day_closes.sql` | `#572` |
| Table / sqlc | `structure.org_settings`, `structure.sites` (`business_day_cutoff`) | `exists` | `00070_business_day_cutoff.sql`; `structure/queries/sites.sql` | `#572` |

---

## Screen 3: Discrepancies inbox and detail (`/discrepancies`)

- **Spec:** `docs/flows/discrepancies/inbox-and-detail.md`
- **Layout:** `docs/ui/m2-layouts/discrepancies-inbox-and-detail.md`
- **Entitlement:** `none` (workspace level)
- **UI slice:** `#573`

| Category | Item | Status | `apps/api` evidence & gap details | Issue |
| --- | --- | --- | --- | --- |
| Route | `GET /api/v1/discrepancies` | `partial` | Mounted (`discrepancies/handler.go:34`) with `status`, `kind`, `site_id`, `module`, `assignee`, `due`, `due_before`, `overdue`. **Gaps:** `store_postgres.go:712` hardcodes `ORDER BY d.detected_at DESC, d.id DESC` instead of oldest first (`detected_at ASC`, Decision 10); missing `search` param; `due` accepts only `YYYY-MM-DD` (missing `due_today` / `upcoming` presets); missing `allowed_actions` | `#570`, `#573` |
| Route | `GET /api/v1/discrepancies/:id` | `partial` | Mounted (`discrepancies/handler.go:36`); hydrates `source_refs`, `resulting_refs`, `ref_summaries` via `Describer.DescribeMany`. **Gaps:** missing `allowed_actions` and `history` | `#570`, `#573` |
| Route | `POST /api/v1/discrepancies/:id/resolve` | `partial` | Mounted (`discrepancies/handler.go:37`). **Gaps:** `store_postgres.go:274-280` does not restrict `resolution_kind` to `corrected`/`explained`/`written_off` or require `resolution_note` for `written_off` (Decision 14); does not log history | `#570`, `#573` |
| Route | `POST /api/v1/discrepancies/:id/dismiss` | `partial` | Mounted (`discrepancies/handler.go:38`); requires `reason` and sets `status = 'dismissed'`. **Gap:** does not log history | `#570`, `#573` |
| Route | `POST /api/v1/discrepancies/:id/reassign` (and `due_on` update) | `partial` | Mounted (`discrepancies/handler.go:39`). **Gaps:** `ReassignInput` (`discrepancies/types.go:179`) has no `due_on` field (no endpoint to update `due_on`, Decision 11); neither assignee nor due-date change logs history | `#570`, `#573` |
| Route | `GET /api/v1/discrepancies/:id/history` | `missing` | No history route or embedded history array exists in `discrepancies` | `#570`, `#573` |
| Route | `GET /api/v1/members` (assignee picker) | `exists` | Mounted (`identity/members.go:20`, `authenticator.Middleware("")`) | `#573` |
| Permission | `discrepancies.read` | `partial` | `PermDiscrepanciesRead` (`discrepancies/permissions.go:10`) granted to `developer`, `owner`, `admin`, `site_manager`; **missing from `RoleAccountant` and `RoleSupervisor`** (`identity/permissions.go:578-620`, Decision 12) | `#567`, `#573` |
| Permission | `discrepancies.resolve` | `exists` | `PermDiscrepanciesResolve` (`discrepancies/permissions.go:20`); granted to `developer`, `owner`, `admin`, `site_manager` | `#573` |
| Permission | `parties.sensitive.read`, `inventory.cost.read`, `people.payroll.read` | `exists` | Evaluated by module `Describer`s behind `ref_summaries` (`Accessible`) | `#573` |
| Table / sqlc | `discrepancies.discrepancies`, `discrepancies.discrepancy_refs`, `discrepancies.tolerances` | `exists` | `00072_discrepancies.sql`; `queries/discrepancies.sql` | `#573` |
| Table / sqlc | `discrepancies.discrepancy_history` (or revisions) | `missing` | No migration or sqlc queries exist for discrepancy change history (open, reassign, due-date change, resolve/dismiss; Decision 11) | `#570`, `#573` |

---

## Screen 4: Needs-attention strip (`/`, `/finance`, `/inventory`, `/people`, `/sales`)

- **Spec:** `docs/flows/workspace/needs-attention-strip.md`
- **Layout:** `docs/ui/m2-layouts/needs-attention-strip.md`
- **Entitlement:** `none` (per-row module gates)
- **UI slice:** `#574`

| Category | Item | Status | `apps/api` evidence & gap details | Issue |
| --- | --- | --- | --- | --- |
| Route | `GET /api/v1/discrepancies/summary` | `exists` | Mounted (`discrepancies/handler.go:35`); returns `total_open`, `overdue_count`, `by_module`, `by_site` within `AllowedSites` | `#574` |
| Route | Stale money accounts summary (`7+` days) | `partial` | `GET /api/v1/money-accounts?not_reconciled_days=7&is_tip_box=false` exists (`expenses/handler.go:197`), but computes full account balances instead of a lightweight count and uses `now() - interval` instead of `Asia/Tehran` calendar days | `#568`, `#574` |
| Route | Unclosed previous-day day closes summary (`GET /api/v1/sales/day-closes/summary`) | `missing` | No summary endpoint exists to count previous-day unclosed/unfinalized day closes per site cutoff in `Asia/Tehran` (Decision 18); `GET /api/v1/sales/day-closes?status=open` returns existing open rows only | `#569`, `#574` |
| Route | `GET /api/v1/expenses?status=unpaid&page=1&page_size=1` | `exists` | Mounted (`expenses/handler.go:157`); used by `useUnpaidExpenseCount` (`apps/web/src/lib/data/expenses.ts:405`) | `#574` |
| Route | `GET /api/v1/dashboard-summary` | `exists` | Mounted (`inventory/handler.go:72`); powers stock alerts (`useStockAlerts`) | `#574` |
| Route | `GET /api/v1/members/invites` | `exists` | Mounted (`identity/members.go:21`) | `#574` |
| Permission | `discrepancies.read`, `finance.accounts.reconcile`, `sales.day_close.read` | `partial` | Keys exist; missing from `accountant`/`supervisor`/`cashier` templates per above | `#567`, `#574` |
| Permission | `finance.accounts.read`, `finance.entries.read`, `inventory.balance.read`, `users.staff.manage`, `iam.assignments.manage` | `exists` | Declared in `permissions.go` | `#574` |
| Table / sqlc | `discrepancies.discrepancies`, `expenses.accounts`, `sales.day_closes`, `expenses.expenses`, inventory balances | `exists` | `00072`, `00064`, `00074`, `00065`, `00047` | `#574` |

---

## Screen 5: Notification bell (`AppShell` across all authenticated ops pages)

- **Spec:** `docs/flows/workspace/notification-bell.md`
- **Layout:** `docs/ui/m2-layouts/notification-bell.md`
- **Entitlement:** `none` (bell shown to all signed-in members; stock section gated by `inventory`)
- **UI slice:** `#575`

| Category | Item | Status | `apps/api` evidence & gap details | Issue |
| --- | --- | --- | --- | --- |
| Route | `GET /api/v1/me/notifications` | `exists` | Mounted (`notifications/handler.go:28`); ordered `(read_at IS NULL) DESC, created_at DESC, id DESC`, returns `items`, `unread_count`, `total`, `page`, `page_size`. Note: API JSON field is `link` (`notifications/types.go:28`) and reassign emits kind `discrepancy_assigned` (`discrepancies/store_postgres.go:506`) while spec writes `link_ref` / `discrepancy_reassigned` | `#575` |
| Route | `GET /api/v1/me/notifications/unread-count` | `exists` | Mounted (`notifications/handler.go:29`) | `#575` |
| Route | `POST /api/v1/me/notifications/:id/read` | `exists` | Mounted (`notifications/handler.go:31`) | `#575` |
| Route | `POST /api/v1/me/notifications/read-all` | `exists` | Mounted (`notifications/handler.go:30`) | `#575` |
| Route | `GET /api/v1/dashboard-summary` (stock alerts section) | `exists` | Mounted (`inventory/handler.go:72`) | `#575` |
| Permission | Authenticated member (`null`), `discrepancies.resolve`, `inventory.balance.read` | `exists` | `notifications/handler.go:25` uses `h.Auth.Middleware("")`; `discrepancies.resolve` & `inventory.balance.read` exist | `#575` |
| Table / sqlc | `notifications.notifications` | `exists` | `00073_notifications.sql` (forced RLS, `dedup_key` unique index); `notifications/queries/notifications.sql` (`InsertNotificationIdempotent`, `ListNotifications`, `CountNotifications`, `CountUnreadNotifications`, `MarkNotificationRead`, `MarkAllNotificationsRead`); `AgeingRunner` wired in `app/run.go:341` | `#575` |
