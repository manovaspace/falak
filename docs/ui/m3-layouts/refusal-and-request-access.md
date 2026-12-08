---
title: Refusal sentence and request access — M3 layout draft
flow_spec: docs/flows/workspace/refusal-and-request-access.md
routes: [/org/members]
status: approved 2026-12-08
---

# Refusal sentence & request access (cross-cutting + section on `/org/members`)

Layout draft for [docs/flows/workspace/refusal-and-request-access.md](../../flows/workspace/refusal-and-request-access.md). Uses `Alert`, `EmptyState` / `NotAllowed`, `Dialog` / `ResponsiveSheet`, `Textarea`, `AppListPage`, and `AdaptiveEntityTable`.

## Component tree (existing pieces)

### Part A — Structured 403 refusal + request-access dialog (anywhere in the app)

- `Alert` (inline, `variant="destructive"` or `"warning"`) or `NotAllowed` gate screen:
  - Localized sentence mapped from `reason` (`forbidden`, `scope`, `module_not_enabled`, `amount_limit_exceeded`, `period_closed`)
  - Secondary line from `fixable_by` (localized role names, e.g. «مالک سازمان یا مدیر می‌تواند این دسترسی را بدهد.»)
  - Action `Button` «درخواست دسترسی» (shown when `missing_permission` is present and `reason` is `forbidden` or `scope`)
- `Dialog` (from `md`) / `ResponsiveSheet` (below `md`):
  - Title: «درخواست دسترسی»
  - Read-only `Field` showing requested permission title and optional scope
  - `Textarea` for optional `note` (max 500 chars)
  - Footer: `Button` «انصراف» (secondary), `Button` «ارسال درخواست» (primary)

### Part B — Incoming access requests queue (section on `/org/members`, decision 2026-12-08 M3 Q11)

- `AppShell` + `AppListPage` (`max-w-6xl`)
  - `AdaptiveEntityTable`:
    - `< lg`: `RowList` (`variant="flush"`) of `Row` cards: requester, permission, scope, note, `status` `ToneBadge` (`pending`), `created_at`
    - `>= lg`: `EntityDataTable` with Essential columns (requester, permission, scope, status) and Standard (`hidden lg:table-cell`: note, `created_at`, link to `/org/members`)

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
Part A (Refusal Alert / NotAllowed):
├── Alert / EmptyState: «این دسترسی را در این مرکز ندارید.»
├── Caption: «مالک سازمان یا مدیر می‌تواند این دسترسی را بدهد.»
└── Button (full-width, 44px): [درخواست دسترسی]
    └── Opens Sheet: permission · scope · Textarea(note) · [انصراف | ارسال درخواست]

Part B (section on /org/members):
AppShell
├── MobileTopBar (menu · «درخواست‌های دسترسی» · bell)
└── RowList (1 column)
    ├── Row: علی رضایی ········ [در انتظار]
    │        ثبت خرید · شعبه مرکزی · ۱۴۰۵/۰۹/۱۵
    └── Row: …
```

### 768 px (tablet)

```text
Part A: Inline Alert with [درخواست دسترسی] button; opens Dialog.
Part B: RowList (2-column card grid).
```

### 1440 px (desktop)

```text
Part A: Inline Alert / NotAllowed centered card with [درخواست دسترسی]; opens Dialog.
Part B:
AppShell
├── Breadcrumb (سازمان › درخواست‌های دسترسی)
├── ShellHeader · ModuleNavbar
└── AppListPage (max-w-6xl)
    └── EntityDataTable
        ├── Essential: درخواست‌کننده · دسترسی · محدوده · وضعیت
        └── Standard: یادداشت · تاریخ · [مدیریت در اعضا]
```

## Permission gates (`can(permission)` / manifest)

| Element | Gate | Denied / scoped behaviour |
| --- | --- | --- |
| `POST /api/v1/me/access-requests` | Any active org member | Available on any eligible `403` |
| `/org/access-requests` queue | `iam.assignments.manage` | Hidden; route shows `NotAllowed` |

## Empty, loading and error states

- **Request dialog:** submit disabled while pending; inline `Alert` on error or success («درخواست شما ارسال شد»).
- **Queue loading / empty / error:** `Skeleton` rows, `EmptyState` (`access.emptyQueue`), `InlineLoadError` with `common.retry`.

## Copy (proposed)

| Key | fa | en |
| --- | --- | --- |
| `access.reasonForbidden` | شما دسترسی لازم برای این کار را ندارید. | You do not have permission for this action. |
| `access.reasonScope` | این دسترسی را در این مرکز ندارید. | You do not have this permission at this site. |
| `access.reasonAmountLimit` | مبلغ از سقف مجاز شما بیشتر است. | Amount exceeds your allowed limit. |
| `access.fixableBy` | {roles} می‌تواند این دسترسی را بدهد. | {roles} can grant this access. |
| `access.requestAction` | درخواست دسترسی | Request access |
| `access.requestSent` | درخواست شما برای مدیران ارسال شد. | Your request was sent to managers. |
| `access.queueTitle` | درخواست‌های دسترسی | Access requests |
| `access.emptyQueue` | درخواست دسترسی بازی وجود ندارد. | No pending access requests. |

## Open questions

See [docs/flows/workspace/refusal-and-request-access.md](../../flows/workspace/refusal-and-request-access.md#open-questions).
