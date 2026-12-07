# Permissions and visibility

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file explains how Falak decides whether a request may proceed, what it returns when it refuses, and what a user is allowed to see. It also holds the full role-by-permission matrix at the end.

Owner answers that shape this area are in `docs/ui/decisions.md` (entries of 2026-12-01: cashier and accountant see party detail, and site writers own their site's accounts). Open questions are in [open-decisions.md](open-decisions.md).

## The checks, in order

A request to a Falak module passes these checks. A failure at any step stops the request.

| Step | Question | Where it is enforced | Refusal |
| --- | --- | --- | --- |
| 1. Token and tenant | Does the access token name an organization? | `apps/api/internal/middleware/tenancy.go:41, 74` | Code `org_required` (the HTTP status comes from the tenancy handler; not re-checked here). |
| 2. Module on | Is the module (`finance`, `sales`, `people`, `assets`, `imports`, `inventory`) enabled for the organization? | `apps/api/internal/modules/entitlements/middleware.go:17-31` (`RequireModule`), mounted in `apps/api/internal/httpapi/routes.go` | 403, code `module_not_enabled`, detail field `module`. |
| 3. Subscription writable | For a write, is the subscription in a state that allows writes? | `RequireWritableSubscription`, `apps/api/internal/modules/entitlements/middleware.go:44` | Refused on writes only. |
| 4. Permission | Does the caller hold the permission, at the organization or at the site named in the request? | `MiddlewareAnyScopedAcrossSites`, `apps/api/internal/modules/identity/identity.go:378` | 403, code `permission_required` or `forbidden`. |
| 5. Record scope | Does the record belong to a site the caller may use, and (for own-only rights) is it the caller's own record? | Handler checks, for example `requireSiteEntryAccess` in `apps/api/internal/modules/expenses/site_scope.go:221-232` | See the rules below. |
| 6. Amount limit | For a money write, is the amount within the caller's limit? | `requireAmountLimit` in `apps/api/internal/modules/expenses/` (payments at `payslip_gate.go:50`) | 403, code `amount_limit_exceeded`. |
| 7. Period lock | Does the date fall in a closed fiscal month? | `isPeriodClosed` in `apps/api/internal/modules/expenses/store_postgres.go:256`; create, edit and void guards in `store_entries.go` and `store_payments.go` | 403, code `period_closed`, mapped at `apps/api/internal/modules/expenses/handler.go:500-501, 938-939`. |
| 8. Masking | Some fields and rows are removed from the response even when the request succeeds. | See "What a user may see" below | No error. The field or row is hidden or masked. |

### Permission check: how "any site" works

`MiddlewareAnyScopedAcrossSites` checks the permission across the organization first. When the request names no site, it accepts a grant at any one site (`apps/api/internal/modules/identity/identity.go:370-378`). The handler then narrows the result to the sites the caller may use (`AllowedSites`, `HasPermissionOn`). So a list request returns the caller's sites only. It does not refuse.

### Permission names and aliases

Permission keys are strings such as `finance.entries.write`. Old names are mapped in `permissionAliases` (`apps/api/internal/modules/identity/permissions.go:286`). A permission can imply another one, and the implication is one level deep (`Implies`, same file). The full list with roles is in the matrix at the end of this file.

## Refusal shapes

Every refusal uses the shared error envelope (`apps/api/internal/platform/apierr/`). These are the shapes a client can rely on.

| Status | Code | When | Source |
| --- | --- | --- | --- |
| 403 | `forbidden` | The caller holds no grant for the permission at the site, and no grant elsewhere. | `ForbiddenError`, `apps/api/internal/modules/identity/structured_403.go:171` |
| 403 | `permission_required` | Same as above, with the missing permission named. | `apps/api/internal/platform/apierr/codes_common.go` |
| 403 | `forbidden` with reason `scope` | The caller holds the permission, but at a different site. The response names the missing permission and says the reason is scope. | `forbiddenErrorWithCode`, `structured_403.go:151-160` |
| 403 | `module_not_enabled` | The module is off for the organization. | `entitlements/middleware.go:31` |
| 403 | `amount_limit_exceeded` | The amount is above the caller's limit. | `apps/api/internal/platform/apierr/codes_identity.go:60` |
| 403 | `period_closed` | The date is in a closed fiscal month. | `apps/api/internal/platform/apierr/codes_common.go`, `expenses/handler.go:501` |
| 404 | `expense_not_found` | The caller may see only their own entries and the target belongs to someone else. The caller is not told the record exists. | `site_scope.go:226-228` |
| 404 | asset not found | An asset scan names a code outside the caller's sites. | `apps/api/internal/modules/assets/handler.go:564-585` |
| 409 | version conflict | A saved record changed since it was read. | Version checks in the write paths |
| 409 | idempotency-key conflict | The same key was used for a different tip payout. | `apps/api/internal/modules/sales/tip_payout_store.go` (`PayTips`, lines 131-241) |
| 409 | cheque transition | A cheque moves to a status its state machine does not allow. | `apps/api/internal/modules/expenses/cheque_machine.go` |

No decision is recorded on whether a site-scope refusal should be 403 or 409 (see [open-decisions.md](open-decisions.md)). The code uses 403 for a site the caller may not use on a write or a single-record read. It uses 404 for a single record outside an own-only scope and for an asset scan outside the site.

## Site scope: a request for another site gets 403

Rule. A user with a grant only at site A who asks for a record, or who writes a record, at site B gets 403. The response has reason `scope` when the user holds the permission somewhere else.

Code path. `requireSiteEntryAccess` (`apps/api/internal/modules/expenses/site_scope.go:221-232`) passes if the caller holds the full permission at the site. It returns 403 through `ForbiddenAnyError` when the caller lacks both the full and own permissions at that site. `forbiddenErrorWithCode` sets reason `scope` when the caller holds the permission elsewhere (`structured_403.go:151-160`).

Lists are different. A list does not refuse for another site. It returns only the sites the caller may use.

## Own-only rights: 404 for another person's record

Rule. A user with an own-only right (for example `finance.entries.write.own`) can work only on entries they made. Asking for another person's entry returns 404, not 403, so the caller cannot tell whether the entry exists.

Code path. `apps/api/internal/modules/expenses/site_scope.go:226-228`. The own-only check passes only when `ownerSubject == identity.Subject(c)`.

Cashier rule. Cashiers hold `finance.entries.read.own` and `finance.entries.write.own` (role table in [personas-and-roles.md](personas-and-roles.md)). Their own entries are limited by the amount limit (see below).

## Amount limits

Rule. A cashier has a default limit of 100,000,000 minor units, which is 10,000,000 Toman. Above that, the write is refused with `amount_limit_exceeded`. No other role gets a default limit. Whether an admin can change a limit is not confirmed in the code reviewed (see [known-gaps.md](known-gaps.md)).

Code path.

- Default value: `apps/api/internal/modules/identity/store.go:14` (`DefaultCashierMaxAmountMinorUnits`).
- Applied to the cashier role only: `apps/api/internal/modules/identity/iam_store.go:752-757` (`defaultMaxAmountForRole` returns nil for every other role).
- Checked on payments: `apps/api/internal/modules/expenses/payslip_gate.go:50` (`requireAmountLimit`).

Permissions that carry an amount limit in the matrix: `finance.entries.write`, `finance.entries.write.own` and `finance.payments.record`. See the matrix column "Amount limit".

## Period lock

Rule. Once a Jalali month is closed, the entries and payments dated in it cannot be created, edited or voided. A correction posts in the open month and points to the original (see [money-domain.md](money-domain.md)).

Code path. The period check runs on create, on edit of the date (both old and new date, `store_entries.go:407-414`) and on void (`store_payments.go:244, 480`). Closing and reopening a month needs `finance.periods.close` and `finance.periods.reopen` (org scope, `apps/api/internal/modules/ledger/periods/handler.go:57-58`).

Closing a month does not block on open discrepancies. It returns them as warnings (`closePeriod`, `apps/api/internal/modules/ledger/periods/handler.go`).

## What a user may see

Falak hides or masks some data for users who hold the right permission at the site but not the sensitive permission. Hiding happens in the response; the write path is not affected.

| Data | Who sees it | Rule | Code path |
| --- | --- | --- | --- |
| Asset cost | Needs `assets.cost.read` | Cost is masked without the permission. | `apps/api/internal/modules/assets/access.go:74-82` (`maskAsset`) |
| Inventory cost | Needs `inventory.cost.read` | Cost is masked without the permission. | `apps/api/internal/modules/inventory/mask.go:35-44` |
| Party sensitive details | Needs `parties.sensitive.read` (org scope) | Sensitive fields are masked without the permission. | `apps/api/internal/modules/parties/mask.go:14` |
| Payroll rows in finance lists | Needs `people.payroll.read` (org scope) | A row sourced from People (`source_module = 'people'`) is hidden only when the list is narrowed (search `q`, a sort by amount, or a party/person/provider/receiver/payee filter). An unnarrowed list shows payroll rows masked. | `payroll_scope.go:24-26` (`payrollRowsHidden`), `payroll_scope.go:142-156` (`listingIsNarrowed`), `expenses/mask.go:12-15`, `expenses/handler.go:653` |
| Payslip detail | Needs `people.payroll.read` | The detail is hidden without the permission. | `apps/api/internal/modules/people/payslip_handler.go:369` |

Rule for payroll rows. The hide rule applies only to narrowed lists. An unnarrowed list shows payroll rows, masked. Whether that matches the owner's intent is not recorded; see [open-decisions.md](open-decisions.md).

Salary inference from balances. Payroll rows (entries People posted, and payments that settle them) are masked or hidden as described above. Balances (`balance_minor_units`) and reconciliation figures are not masked. They count every posted movement, so a reader without `people.payroll.read` can infer a salary payment by watching a balance over time. This is accepted. It is the default decided 2026-12-07 for #642 (option A). The owner may change it later to option B: hide payroll-sourced payments from the balances of readers without payroll read, so their balances then differ from the cash figure.

## Tiers and product roles

Falak has two role systems. Owner answers (`docs/ui/decisions.md`, 2026-11-24, "Q6") say the product roles are separate from the member tiers.

- Member tiers: `owner`, `admin`, `member` (`apps/api/internal/modules/identity/members.go:30-32`). The tier controls who may manage members.
- Product roles: the eight system roles, seeded in every organization by `SyncSystemRoles` (`apps/api/internal/modules/identity/role_sync.go:16-40`). They are defined in `systemRoleDefs` (`apps/api/internal/modules/identity/permissions.go:528`).
- An invitation grants only the member tier, and cannot grant the roles `owner`, `admin` or `developer` (`members.go:541-546`).

## Role-by-permission matrix

The matrix below was generated from `systemRoleDefs` and the permission specs in code (`apps/api/internal/modules/identity/permissions.go`) at `20f2f067`. "Y" means the role holds the permission. "Scope" is the scope type the permission is defined for. "Amount limit" marks permissions where a limit applies. Each role column is one system role. The Dev column is the developer role.

Counts from code: owner holds 73 permissions, admin 71 and developer 75. The developer role is the owner role plus `system.manage` and `movements.read.own`.
| Permission | Scope | Risk | Amount limit | Owner | Admin | Dev | Site mgr | Accountant | Cashier | Supervisor | Staff |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `assets.classes.manage` | org | medium |  | Y | Y | Y |  |  |  |  |  |
| `assets.cost.read` | org/site | medium |  | Y | Y | Y | Y | Y |  |  |  |
| `assets.counts.manage` | org/site | medium |  | Y | Y | Y | Y |  |  |  |  |
| `assets.dispose` | org/site | high |  | Y | Y | Y | Y |  |  |  |  |
| `assets.history.read` | org/site | low |  | Y | Y | Y | Y | Y |  | Y |  |
| `assets.move` | org/site | low |  | Y | Y | Y | Y |  |  | Y |  |
| `assets.read` | org/site | low |  | Y | Y | Y | Y | Y |  | Y |  |
| `assets.write` | org/site | medium |  | Y | Y | Y | Y |  |  |  |  |
| `discrepancies.read` | org/site | low |  | Y | Y | Y | Y | Y |  | Y |  |
| `discrepancies.resolve` | org/site | medium |  | Y | Y | Y | Y |  |  |  |  |
| `finance.accounts.manage` | org/site | medium |  | Y | Y | Y |  |  |  |  |  |
| `finance.accounts.read` | org/site | low |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.accounts.reconcile` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.categories.manage` | org | medium |  | Y | Y | Y |  | Y |  |  |  |
| `finance.categories.read` | org/site | low |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.cheque_books.manage` | org/site | medium |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.cheques.cancel` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.cheques.read` | org/site | low |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.cheques.settle` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.cheques.write` | org/site | medium |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.entries.export` | org/site | medium |  | Y | Y | Y |  | Y |  |  |  |
| `finance.entries.read` | org/site | low |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.entries.read.own` | org/site | low |  |  |  |  |  |  | Y |  |  |
| `finance.entries.void` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.entries.write` | org/site | medium | amount | Y | Y | Y | Y | Y |  |  |  |
| `finance.entries.write.own` | org/site | medium | amount |  |  |  |  |  | Y |  |  |
| `finance.guarantees.manage` | org/site | medium |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.history.read` | org/site | low |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.history.restore` | org/site | high |  | Y | Y | Y |  | Y |  |  |  |
| `finance.payments.record` | org/site | high | amount | Y | Y | Y | Y | Y |  |  |  |
| `finance.payments.void` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.periods.close` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `finance.periods.reopen` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `finance.rates.override` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `finance.transfers.record` | org/site | high |  | Y | Y | Y | Y | Y |  |  |  |
| `iam.assignments.manage` | org/site | critical |  | Y | Y | Y | Y |  |  |  |  |
| `iam.audit.read` | org | low |  | Y | Y | Y |  |  |  |  |  |
| `iam.members.invite` | org/site | high |  | Y | Y | Y | Y |  |  |  |  |
| `iam.members.suspend` | org/site | high |  | Y | Y | Y | Y |  |  |  |  |
| `iam.review.read` | org/site | low |  | Y | Y | Y | Y |  |  |  |  |
| `iam.roles.manage` | org | critical |  | Y | Y | Y |  |  |  |  |  |
| `iam.roles.read` | org/site | low |  | Y | Y | Y | Y |  |  |  |  |
| `imports.read` | org/site | low |  | Y | Y | Y |  |  |  |  |  |
| `imports.review` | org/site | medium |  | Y | Y | Y |  |  |  |  |  |
| `inventory.adjust` | org/site/loc | high |  | Y | Y | Y | Y |  |  | Y |  |
| `inventory.balance.read` | org/site/loc | low |  | Y | Y | Y | Y |  |  | Y |  |
| `inventory.catalog.manage` | org/site/loc | medium |  | Y | Y | Y |  |  |  |  |  |
| `inventory.catalog.read` | org/site/loc | low |  | Y | Y | Y | Y |  |  | Y | Y |
| `inventory.cost.read` | org/site/loc | high |  | Y | Y | Y | Y |  |  |  |  |
| `inventory.receive` | org/site/loc | medium |  | Y | Y | Y | Y |  |  | Y | Y |
| `inventory.write` | org/site/loc | medium |  | Y | Y | Y | Y |  |  | Y | Y |
| `movements.read.all` | org/site/loc | low |  | Y | Y | Y | Y |  |  | Y |  |
| `movements.read.own` | org/site/loc | low |  |  |  | Y |  |  |  |  | Y |
| `parties.merge` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `parties.names.read` | org/site | low |  | Y | Y | Y |  | Y | Y |  |  |
| `parties.payment_details.manage` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `parties.read` | org/site | low |  | Y | Y | Y | Y |  |  |  |  |
| `parties.sensitive.read` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `parties.write` | org/site | medium |  | Y | Y | Y | Y |  |  |  |  |
| `people.manage` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `people.payroll.read` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `people.work_logs.record` | org/site | medium |  | Y | Y | Y | Y |  |  |  |  |
| `reports.read` | org/site | low |  | Y | Y | Y |  | Y |  |  |  |
| `sales.channels.manage` | org | medium |  | Y | Y | Y |  |  |  |  |  |
| `sales.channels.read` | org | low |  | Y | Y | Y |  |  |  |  |  |
| `sales.day_close.finalize` | org/site | high |  | Y | Y | Y | Y |  | Y |  |  |
| `sales.day_close.read` | org/site | low |  | Y | Y | Y | Y | Y | Y |  |  |
| `sales.day_close.reopen` | org/site | high |  | Y | Y | Y | Y |  |  |  |  |
| `sales.day_close.write` | org/site | medium |  | Y | Y | Y | Y |  | Y |  |  |
| `sales.tips.payout` | org/site | high |  | Y | Y | Y |  |  |  |  |  |
| `settings.branding.manage` | org | medium |  | Y | Y | Y |  |  |  |  |  |
| `settings.modules.manage` | org | critical |  | Y |  | Y |  |  |  |  |  |
| `structure.sites.manage` | org | high |  | Y | Y | Y |  |  |  |  |  |
| `structure.sites.read` | org/site | low |  | Y | Y | Y | Y | Y | Y |  |  |
| `system.manage` | org | critical |  |  |  | Y |  |  |  |  |  |
| `users.admins.manage` | org | critical |  | Y |  | Y |  |  |  |  |  |
| `users.staff.manage` | org | high |  | Y | Y | Y |  |  |  |  |  |
