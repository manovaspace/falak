---
id: people/payslips
module: people
personas: [owner, admin]
devices: [phone, tablet, desktop]
routes: [/people/payroll]
permissions: [people.manage, people.payroll.read, finance.entries.write, finance.entries.void, finance.payments.record, finance.payments.void]
entitlement: people
status: "approved 2026-12-08"
---

# Payslips (فیش‌های حقوق)

> M6 flow spec and layout draft (#548, milestone #458). Nothing here is owner-approved. The current payroll page ([payroll-and-kpi](payroll-and-kpi.md)) computes pay in the browser from the People document; this draft replaces its month view with server payslips. Copy keys use the `payslips.*` prefix. Layouts: [m6-layouts/payslips-list](../../ui/m6-layouts/payslips-list.md) and [m6-layouts/payslip-detail](../../ui/m6-layouts/payslip-detail.md). Design and API source: [People module](../../../apps/api/docs/modules/people.md#payslips), `apps/api/internal/modules/people/payslip_handler.go`.

## Job
Each Jalali month I generate one payslip per active, linked employee, check it, approve it, pay the net pay from a money account, and reverse a payment when it was wrong.

## Entry points
- Module tile «حقوق» (Payroll) on `/people`, route `/people/payroll` (manifest section `payroll`).
- A payslip row on the employee page ([employee-party](employee-party.md)) links to the same payslip sheet.

## Steps
1. Open `/people/payroll`. The page reads the payslips of the selected period (`GET /api/v1/people/payslips?period=YYYY-MM`). The period is a Jalali month. The default is the current Jalali month in `Asia/Tehran`.
2. Read the list. Each row shows the employee name, the status badge (`draft`, `approved`, `paid`, `void`), and the net pay (`net_minor_units`, shown in Toman).
3. Generate. «ساخت فیش‌های دوره» calls `POST /api/v1/people/payslips/generate` with `{period}`. The response counts (`created`, `refreshed`, `unchanged`, `locked`, `revised`, `inactive`, `unlinked`, `invalid`, `stale_drafts`) show in an inline `Alert`. Generation is safe to repeat: drafts are refreshed, approved and paid payslips are never overwritten.
4. Open a payslip. The detail sheet (`GET /api/v1/people/payslips/{id}`) shows the lines and the finance state. Lines are grouped as base, allowances, work pay, KPI bonus and deductions. A line's label comes from its `kind`, never from its `code` (the work code holds an engagement id).
5. Draft actions: edit the note (`PATCH`, `{version, note}`); approve (`POST .../approve`, `{version}`) after a `ConfirmDialog`; void (`POST .../void`, `{version, reason}`) with a required reason; set the advance settlement (see [advances](advances.md)).
6. Approved actions: pay (`POST .../pay`, `{version, money_account_id, method}`). The cash paid is the net pay less the advance settlement. The sheet shows both numbers before the confirm step. Void (`POST .../void`) stays available with a reason.
7. Paid actions: reverse the payment (`POST .../payment/void`, `{version, reason}`). The payslip returns to `approved` and can be paid again. The reason is required.
8. Void payslips are read only.

## States
- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash); the sheet shows `Skeleton` lines.
- **Empty:** no payslip for the period: «هنوز فیشی برای این ماه نیست. با «ساخت فیش‌های دوره» شروع کنید.» Generate is the only action shown.
- **Empty (no people):** no active linked employee: «کارمندی برای ساخت فیش نیست.» The generation summary names unlinked and inactive counts.
- **Error (load):** inline `Alert` with `common.retry`. Errors on a sheet action keep the sheet open with the refusal copy (see Refusals).
- **Masked:** payslip amounts are hidden from a viewer without `people.payroll.read`; the route is refused for that viewer, so the list never renders partially. See Rules for the response gap (G4).
- **Refused:** a viewer without `people.payroll.read` sees «به این بخش دسترسی ندارید» (`peopleStaffDenied`). A viewer with the read but without `people.manage` sees the list and the sheet read only; action buttons are hidden, not disabled.

## Rules
- Permissions per action: read payslips needs `people.payroll.read`; generate, note edit and void-draft need `people.manage`; approve needs `finance.entries.write`; void a payslip needs `finance.entries.void`; pay needs `finance.payments.record` on the money account's site; reverse payment needs `finance.payments.void` on that site. The People module doc lists only `people.manage` for these routes; the finance gates are in `payslip_handler.go` and `payslip_finance.go`. This draft follows the code.
- Money: every amount is Toman on screen, stored as Rial minor units in the API (`_minor_units` strings). The shown amount is never rounded.
- Whole Toman (#1105): generation refuses a period whose amounts are not whole Toman with `422 fractional_toman` and lists each item. Nothing is written. See Refusals and the note on rate rows in [work-logs](work-logs.md).
- Pay flow: the cash paid is `net_minor_units` minus the stored advance settlement. A payslip with a settlement equal to or above net is refused (`payslip_net_not_payable`).
- `finance.behind = true` means the People document changed after approval. The sheet shows a «تغییر کرده» notice and the amounts do not change until the payslip is redrafted.
- A payslip has an `employee_id`, a `party_id` and an `engagement_id`. Only the employee's name is shown.
- Money-account choice is limited to accounts the caller may pay from on the account's site (owner decision 2026-12-01, item 3). The picker shows names only.
- Revisions are written by the server (`created`, `updated`, `approved`, `paid`, `payment_voided`, `voided`). This draft has no revision list; a history view is a later slice.

## Refusals

| Operation | Status | Code | Copy |
| --- | --- | --- | --- |
| Generate | 422 | `fractional_toman` | «بعضی مبلغ‌ها تومان کامل نیستند. هیچ فیشی ساخته نشد. مبلغ‌های فهرست‌شده را اصلاح و دوباره بسازید.» (`payslips.refusedFractional`, proposed; the API also lists `details.items`) |
| Generate | 409 | `conflict` (work logs) | «ساعت‌های این دوره قابل محاسبه نیستند. نرخ و تاریخ هر کارمند ساعتی یا روزمزد را بررسی کنید.» (`payslips.refusedWorkBlocked`, proposed) |
| Note, approve, void | 409 | `version_conflict` | «فیش بعد از خواندن تغییر کرده است. دوباره بارگذاری کنید.» (`payslips.refusedVersion`, proposed) |
| Note | 409 | `payslip_not_draft` | «فقط فیش پیش‌نویس را می‌توان تغییر داد.» (`payslips.refusedNotDraft`, proposed) |
| Void | 409 | `payslip_not_voidable` | «این فیش در این وضعیت باطل نمی‌شود.» (`payslips.refusedNotVoidable`, proposed) |
| Pay | 409 | `payslip_not_approved` | «فقط فیش تأییدشده پرداخت می‌شود.» (proposed) |
| Pay | 409 | `payslip_net_not_payable` | «خالص پرداختی صفر یا منفی است و پرداخت نمی‌شود.» (proposed) |
| Pay, approve, void | 403 | `period_closed` | «دورهٔ مالی این تاریخ بسته است.» (`entryPeriodClosedError`, exists) |
| Pay | 403 | `amount_limit_exceeded` | «مبلغ از سقف مجاز شما بیشتر است.» (`access.reasonAmountLimit`, exists in the access draft) |
| Pay | 403 | `forbidden` | «این حساب را برای پرداخت از این مرکز ندارید.» (proposed) |
| Pay | 400 | `payment_invalid_method` | «روش پرداخت معتبر نیست.» (proposed) |
| Reverse payment | 409 | `payment_already_voided` | «پرداخت این فیش قبلاً باطل شده است.» (proposed) |
| Reverse payment | 409 | `payslip_not_paid` | «فقط فیش پرداخت‌شده را می‌توان برگرداند.» (proposed) |
| Any | 5xx | (none) | «کارش جور نشد. یه دفه دیگه امتحان کنین.» (`actionFailedFallback`, exists) |

## API gaps
- **G4. Money returned to callers without `people.payroll.read`.** `approve`, `pay`, `void` and `PATCH` return the full payslip detail (amounts and lines) and check only their own write permission. A caller with `people.manage` and the finance key but not the payroll read gets the amounts. Only the void-payment route returns the reduced state (`payslipStateJSON`). Proposed: return the reduced state from all money-action routes when the caller lacks `people.payroll.read`. The UI in this draft does not render amounts for such a caller, but the response still carries them.
- **G5. Advance settlement is not on the payslip read.** `PUT .../advance-settlement` returns `advance_settlement_minor_units`, but `GET /api/v1/people/payslips/{id}` does not. After a reload the sheet cannot show the settlement, so the cash-to-pay figure is wrong. Proposed: add the field to the payslip detail response.
- **G6. Generate result has no per-employee list.** `unlinked` and `inactive` are counts only. Showing names needs the People document; the UI reads it (manage and payroll read, both needed).
- **G7. Fractional rows cannot be fixed in place.** Engagement rate rows are immutable (database trigger). A `422 fractional_toman` that lists an old rate row has no self-service fix. See [work-logs](work-logs.md) and the owner review.

## Acceptance
- Given an owner at 1440 with no payslips for the selected Jalali month, when they tap «ساخت فیش‌های دوره», then the generation summary shows and each active linked employee has a draft row.
- Given a draft payslip at 390, when the owner approves it after the confirm dialog, then the status shows `approved`, the finance state shows the entry id, and no id is visible.
- Given an approved payslip with an advance settlement of 2,000,000 Toman and a net of 9,000,000 Toman, when the owner opens the pay step at 768, then the sheet shows 7,000,000 Toman as the cash to pay.
- Given a paid payslip at 390, when the owner reverses the payment without a reason, then the reason field shows the required message and no request is sent.
- Given a manager without `people.payroll.read` at 1440, when they open `/people/payroll`, then «به این بخش دسترسی ندارید» shows and no amount is rendered.
- Given a period with an old fractional rate, when the owner generates, then the 422 copy lists each item and the list shows no new draft.

## Screens
- `/people/payroll` at 390, 768, 1440 (layout: [m6-layouts/payslips-list](../../ui/m6-layouts/payslips-list.md))
- Payslip detail sheet at 390, 768, 1440 (layout: [m6-layouts/payslip-detail](../../ui/m6-layouts/payslip-detail.md))
- Storybook: `none yet`

## Open questions
- Should `/people/payroll` be replaced by server payslips, with the local pay view removed once this ships? Recommended default: yes; keep the route, replace the content, and keep the local pay view only on the employee page until payslips are live.
- Should generate run per period only, or also per employee? Recommended default: per period only; one employee is regenerated by regenerating the period.
- Approve the G4 and G5 API changes. Recommended default: yes, before M6 build.
