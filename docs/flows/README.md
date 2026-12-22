---
title: Falak flow specs
description: One spec per user flow; what the web app does today.
---

A flow spec describes one user flow: the job, the entry points, the steps, the states, the rules and the acceptance tests, as the web app does today. Before UI work on a flow, read its spec, `docs/ui/rules.md` and `docs/ui/decisions.md`. Change the spec in the same pull request as the code.

## Add a spec

Copy `docs/flows/_template.md` to `docs/flows/<module>/<flow>.md`. Set `id` to `<module>/<flow>` and list the exact `routes` and `permissions`. Mark anything not read in code as "(inferred)". Put owner questions under `## Open questions` and mirror the important ones in `docs/ui/decisions.md`. Status `current` means the spec matches the code on the date of its last edit.

## Index

### Auth

| Flow | Spec | Routes |
| --- | --- | --- |
| Sign-in (ورود) | [auth/sign-in](auth/sign-in.md) | `/login`, `/` |
| Accept invitation (پذیرفتن دعوت‌نامه) | [auth/invite-accept](auth/invite-accept.md) | `/invite` |
| Connect AI assistant (اتصال دستیار هوش مصنوعی) | [auth/oauth-authorize](auth/oauth-authorize.md) | `/oauth/authorize` |

### Workspace

| Flow | Spec | Routes |
| --- | --- | --- |
| Workspace home (خانه فضای کاری) | [workspace/home](workspace/home.md) | `/`, `/inventory`, `/falak-home` |
| Active site selector (مرکز فعال) | [workspace/active-site-selector](workspace/active-site-selector.md) | `/` (app shell) |
| Needs-attention strip (draft) | [workspace/needs-attention-strip](workspace/needs-attention-strip.md) | `/`, `/finance`, `/inventory`, `/people`, `/sales` |
| Notification bell (draft) | [workspace/notification-bell](workspace/notification-bell.md) | `/` (app shell) |
| Refusal sentence and request access (draft) | [workspace/refusal-and-request-access](workspace/refusal-and-request-access.md) | `/org/members` (section) |

### Inventory

| Flow | Spec | Routes |
| --- | --- | --- |
| Inventory home (انبار) | [inventory/home](inventory/home.md) | `/inventory` |
| Items list and item detail (کالاها) | [inventory/items](inventory/items.md) | `/inventory/items` |
| Locations list and location detail (مکان‌ها) | [inventory/locations](inventory/locations.md) | `/inventory/locations` |
| Inventory history (تاریخچه) | [inventory/history](inventory/history.md) | `/inventory/history`, `/inventory/history/[id]` |
| Catalog (کاتالوگ) | [inventory/catalog](inventory/catalog.md) | `/inventory/catalog`, `/inventory/catalog/[kind]` |
| Reports (گزارش‌ها) | [inventory/reports](inventory/reports.md) | `/inventory/reports` |
| Receive (Stock in) (ورود کالا) | [inventory/receive](inventory/receive.md) | `/inventory` |
| Transfer (انتقال) | [inventory/transfer](inventory/transfer.md) | `/inventory` |
| Consume (Record usage) (ثبت مصرف) | [inventory/consume](inventory/consume.md) | `/inventory` |
| Waste (Record waste) (ثبت ضایعات) | [inventory/waste](inventory/waste.md) | `/inventory` |
| Adjust stock (physical count) (اصلاح موجودی) | [inventory/adjust](inventory/adjust.md) | `/inventory` |

### Finance

| Flow | Spec | Routes |
| --- | --- | --- |
| Finance home (مالی) | [finance/home](finance/home.md) | `/finance` |
| Transactions list (خریدها) | [finance/transactions-list](finance/transactions-list.md) | `/finance/transactions` |
| Create transaction (ثبت خرید) | [finance/transaction-create](finance/transaction-create.md) | `/finance/transactions` |
| Transaction detail, edit, history and restore (جزئیات، ویرایش، تاریخچه) | [finance/transaction-edit-and-history](finance/transaction-edit-and-history.md) | `/finance/transactions` |
| Record and void payment (ثبت و ابطال پرداخت) | [finance/transaction-pay](finance/transaction-pay.md) | `/finance/transactions` |
| Transaction categories (دسته‌بندی‌های مالی) | [finance/categories](finance/categories.md) | `/finance/categories`, `/finance/categories/[id]` |
| Accounts and providers (حساب‌ها و تامین‌کننده‌ها) | [finance/accounts-and-providers](finance/accounts-and-providers.md) | `/finance/accounts`, `/finance/providers` |
| Reconcile a money account (draft) | [finance/account-reconcile](finance/account-reconcile.md) | `/finance/accounts` |
| Cheque register and create received cheque (چک‌ها, draft) | [finance/cheques-register](finance/cheques-register.md) | `/finance/cheques` |
| Cheque books (دسته چک, draft) | [finance/cheque-books](finance/cheque-books.md) | `/finance/cheques/books` |
| Pay by cheque and cheque transitions (پرداخت با چک, draft) | [finance/cheque-payments-and-transitions](finance/cheque-payments-and-transitions.md) | `/finance/cheques`, `/finance/transactions` |
| Guarantee cheques (چک‌های ضمانت, draft) | [finance/guarantees](finance/guarantees.md) | `/finance/cheques/guarantees` |
| Cheque calendar and reminders (سررسید چک, draft) | [finance/cheque-calendar-and-reminders](finance/cheque-calendar-and-reminders.md) | `/finance/cheques/calendar`, `/finance` |
| Profit and loss report (سود و زیان, draft) | [finance/reports-profit-and-loss](finance/reports-profit-and-loss.md) | `/finance/reports` |
| Cash per account report (نقدینگی حساب‌ها, draft) | [finance/reports-cash](finance/reports-cash.md) | `/finance/reports` |
| Totals report (جمع‌بندی, draft) | [finance/reports-totals](finance/reports-totals.md) | `/finance/reports` |
| Tips payout (پرداخت انعام, draft) | [finance/tips-payout](finance/tips-payout.md) | `/finance/tips` |

### Sales

| Flow | Spec | Routes |
| --- | --- | --- |
| Day close per site and business date (draft) | [sales/day-close](sales/day-close.md) | `/sales/day-closes` |

### Discrepancies

| Flow | Spec | Routes |
| --- | --- | --- |
| Discrepancies inbox and detail (draft) | [discrepancies/inbox-and-detail](discrepancies/inbox-and-detail.md) | `/discrepancies` |

### People

| Flow | Spec | Routes |
| --- | --- | --- |
| Staff (کارکنان) | [people/staff](people/staff.md) | `/people/staff`, `/people/staff/[id]` |
| Payroll and KPI (حقوق، ارزیابی) | [people/payroll-and-kpi](people/payroll-and-kpi.md) | `/people`, `/people/payroll`, `/people/kpi` |
| Employee as a party (پروندهٔ طرف حساب, draft) | [people/employee-party](people/employee-party.md) | `/people/staff/[id]` |
| Payslips (فیش‌های حقوق, draft) | [people/payslips](people/payslips.md) | `/people/payroll` |
| Hourly and daily work logs (ساعت کار و شیفت, draft) | [people/work-logs](people/work-logs.md) | `/people/work-logs`, `/people/staff/[id]` |
| Staff advances (پیش‌پرداخت کارمند, draft) | [people/advances](people/advances.md) | `/people/staff/[id]`, `/people/payroll` |

### Org

| Flow | Spec | Routes |
| --- | --- | --- |
| Members and invitations (اعضا و دعوت) | [org/members-and-invite](org/members-and-invite.md) | `/org/members`, `/invite` |
| MCP governance (دستیارهای هوش مصنوعی) | [org/mcp](org/mcp.md) | `/org/mcp` |
| Roles and access (نقش‌ها و دسترسی) | [org/roles](org/roles.md) | `/org/roles`, `/org/members` |
| Plan and usage (طرح و مصرف) | [org/plan-and-usage](org/plan-and-usage.md) | `/org/plan` |
| Brand (برند) | [org/brand](org/brand.md) | `/org/brand` |
| Access history (رویدادهای دسترسی) | [org/access-history](org/access-history.md) | `/org/audit` |
| Access review (بررسی دسترسی‌ها, draft) | [org/access-review](org/access-review.md) | `/org/access-review` |
| Offboarding checklist (تحویل مسئولیت‌ها, draft) | [org/offboarding](org/offboarding.md) | `/org/members` |

### Me

| Flow | Spec | Routes |
| --- | --- | --- |
| My profile (پروفایل من) | [me/profile](me/profile.md) | `/me` |

## Open questions across flows

Each spec ends with its own `## Open questions`. Owner decisions that affect more than one flow are listed in [`docs/ui/decisions.md`](../ui/decisions.md#open-questions-for-the-owner).
