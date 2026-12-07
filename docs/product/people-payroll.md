# People and payroll

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file covers the People module: how staff pay is set up, how payslips are made and paid, how work logs turn into pay, and how staff advances are given and settled. It also says who may see pay.

People is a separately subscribed module (entitlement `people`). It is not part of the sales or finance modules, but payslip payments are posted to finance (see [money-domain.md](money-domain.md)).

## Two stores

People data lives in two places. Both exist in the code.

| Store | What it holds | Route | Code |
| --- | --- | --- | --- |
| State document | One versioned JSON document per organization: employees, base pay, allowances, KPI records. | `GET` and `PUT /api/v1/people/state` | `apps/api/internal/modules/people/handler.go:56-63` |
| Payroll tables | Payslips, their lines, advances, work logs and engagements. | `/api/v1/people/payslips`, `/api/v1/people/work-logs` and related | `apps/api/internal/modules/people/handler.go:66-73` and `people/work_log_handler.go:30-33` |

The state document's comment says it holds every employee's pay (`handler.go:56`). Payslips are generated from the state document and the work logs (`BuildPayslipPlanWithWork`, `payslips.go:142-187`). The `AGENTS.md` describes People as a single versioned document. The payroll tables are not mentioned there. See [known-gaps.md](known-gaps.md).

## Who may see what

| Action | Permission | Scope | Source |
| --- | --- | --- | --- |
| Read or change the state document | `people.manage` and `people.payroll.read` (both checked in turn) | Org | `handler.go:56-63` |
| List and read payslips, read pay amounts | `people.payroll.read` | Org | `handler.go:66-68`, `payslip_handler.go:369` |
| Generate, edit, approve, pay, void payslips and void a payslip payment | `people.manage`, plus finance checks (below) | Org | `handler.go:69-73` |
| Record work logs | `people.work_logs.record` | Org or site | `apps/api/internal/modules/identity/permissions.go` (catalog); `people/work_log_handler.go:79-80` (site check) |
| Read or change engagement rates | `people.manage` and `people.payroll.read` | Org | `people/work_log_handler.go:30-33` |
| Record a staff advance | `people.manage`, `people.payroll.read`, `finance.entries.write`, and the amount limit | Org, then site | `people/advance_handler.go:48-118` |

Rule. A user without `people.payroll.read` gets no amounts and no persons from People. Payslip detail is hidden without it (`payslip_handler.go:369`).

Rule. The People permissions do not imply each other (issue #639). Both checks run in turn on the state routes (`handler.go:56-59`).

Rule. Finance rows that People creates are hidden from users without `people.payroll.read`, when the finance list is narrowed. See [permissions-visibility.md](permissions-visibility.md).

## Money units and calendar

- People amounts in the state document are in Toman. Payslip amounts are in Rials, the minor unit of the currency `IRR`. One Toman is 10 Rials (`payslips.go`, `minorUnitsPerToman = 10`; `tomanToMinor`, lines 255-270).
- One Toman amount is capped at 1e15 (`maxTomanAmount`, `payslips.go`).
- **Whole Toman (manovaspace/falak#1105).** Each People amount (base wage, allowance, deduction and KPI category cap) and each engagement rate must be a whole Toman. The rate is in Rial minor units, so it must be a multiple of 10. An amount that is not whole is refused at input with `400 fractional_toman`. Generation never rounds an amount and never drops a line silently: if a fraction is still stored, generation answers `422 fractional_toman`, lists each amount, and writes nothing. Work-log line amounts are rounded to whole Rial (see Work logs), so they are not whole Toman by design. Advance amounts keep their existing refusal, `400 invalid_amount`. The read-only report for existing fractions is in `apps/api/docs/modules/people.md`, section "Finding fractional Toman amounts".
- A payslip period is a Jalali (Solar Hijri) month, written `YYYY-MM`, for example `1405-09` (`periodPattern`, `payslips.go:59`). A work day belongs to the Jalali month of its Tehran civil date (`apps/api/internal/platform/jalali`).

The owner answered question Q8 on 2026-11-24 (issue #416): payroll periods are Jalali months. PR #855 builds it. Existing payroll rows are dev data; the dev database is reset rather than migrated.

## Payslips

### Statuses

| Status | Meaning | Source |
| --- | --- | --- |
| `draft` | Can be edited. Advances can be set on it. | `payslips.go:17-22`; `people/advances.go:91-94` |
| `approved` | Confirmed. In the same database transaction, approval posts the salary entry to finance (`FinanceLedger.PostEntry`). | `payslip_handler.go:218`; `payslip_finance.go:18-30`, `:74` |
| `paid` | Paid in cash or by bank. Set by the pay action. | `payslips.go` (comment at lines 14-16); `payslip_handler.go:274-332` |
| `void` | Cancelled. | `payslips.go:17-22`; void route at `handler.go:73` |

### Lines

Each payslip has lines. Line kinds (`payslips.go:37-43`):

| Kind | Meaning |
| --- | --- |
| `base` | Base pay. |
| `allowance` | An allowance. |
| `kpi_bonus` | A bonus from KPI records. |
| `deduction` | A deduction. |
| `work` | Pay for one engagement's work logs in the period. Each engagement is one line. |

### Generate, approve, pay, void

1. **Generate.** Creates a draft payslip for each employee for the period (`payslips.go:189-250`, `draftFor`). Needs `people.manage`. It is refused with `422 fractional_toman` while a fraction is stored (see Money units and calendar).
2. **Edit.** A draft can be changed. Needs `people.manage`.
3. **Approve.** Needs `people.manage`. The handler also checks `finance.entries.write` on the salary entry (`payslip_handler.go:218`; `payslip_finance.go:74`).
4. **Pay.** Needs `people.manage`. The cash paid is the net pay less the advance settled on the payslip (`payslip_handler.go:302`). If an advance is settled and nothing is left to pay, the request is refused (`ErrPayslipNetNotPayable`, `payslip_handler.go:303-305`). The payment is checked against the money account's site and the amount limit (`PaymentGate.CheckPayslipPayment`, `payslip_handler.go:306`; `payslip_gate.go:27-59`).
5. **Void.** Needs `people.manage` and `finance.entries.void` (`payslip_handler.go:255`; `payslip_finance.go:75`).
6. **Void a payment.** Needs `people.manage`. The finance payment void rules also apply (`payslip_gate.go`, `CheckPayslipPaymentVoid`).

The salary category is found by slug `salary` with nature `staff` (`payslip_finance.go:24-27`).

## Work logs

Some staff are paid by the hour or by the shift, not by a fixed wage. Their work is recorded as work logs.

| Term | Rule | Source |
| --- | --- | --- |
| Engagement types | `hourly` and `daily`. | `people/work_log_pay.go:22-23` |
| Hourly pay | Rate per hour times minutes, divided by 60. | `work_log_pay.go:12-22` |
| Daily pay | Rate per shift times the number of shifts. | `work_log_pay.go:12-22` |
| Rounding | Each log is priced on its own and rounded half up to a whole Rial. Every line on a payslip is a whole amount. | `work_log_pay.go:12-22` |
| Rate on a day | The rate in effect on a day is the one with the latest effective-from date on or before that day. If no rate is in effect, the day has no rate (`rateOn`). | `work_log_pay.go:164-180` |
| Calculation | `CalculateWorkPay` returns what each engagement earned in the period. It is pure: it does not read the database. | `work_log_pay.go:100-163` |
| Engagement type error | Refused when the engagement type is not one of the two above. | `ErrWorkLogEngagementType`, `work_log_pay.go:189` |

Work logs are recorded per site. A user needs `people.work_logs.record` at the site (`work_log_handler.go:79-80`).

## Advances

An advance is money given to a staff member before pay day.

### Giving an advance

Rule. Recording an advance needs `people.manage`, `people.payroll.read`, `finance.entries.write` and passes the amount limit (`apps/api/internal/modules/people/advance_handler.go:48-118`).

Rule. The party must be linked to a People employee. Otherwise the advance is refused (`ErrAdvanceNotStaff`, `people/advance_ledger.go:68-76`).

Rule. The amount must be a positive whole Toman amount (`ErrAdvanceAmountInvalid`).

Rule. The advance is booked in finance under the category `staff_advance`, with nature `financing`. If no such active category exists, the advance is refused (`ErrAdvanceCategoryMissing`, `apps/api/internal/modules/expenses/payslip_advances.go:21-27`).

### Settling an advance against a payslip

Rule. An advance can be set to be settled against a payslip. The settlement is set only while the payslip is a draft (`people/advances.go:84-96`, `ErrPayslipNotDraft`).

Rule. The settlement must be a whole Toman amount, not negative, and strictly below the net pay. An amount equal to or above net pay is refused (`ErrAdvanceSettlementInvalid`, `people/advances.go:87-94`).

Rule. The settlement cannot be more than the party owes on its current account (`ErrAdvanceSettlementExceedsOpen`, `people/advance_ledger.go:74-76`).

Rule. At pay time, the cash paid is the net pay minus the settlement (`payslip_handler.go:302`). The settlement is booked as a non-cash repayment in the advance account and an offset payment (`SettleAdvanceTx`, `apps/api/internal/modules/expenses/payslip_advances.go:153-170`).

## Worked example

Illustration only. The amounts are invented to show the arithmetic. A staff member has a net pay of 20,000,000 Toman (200,000,000 Rial). They took an advance of 3,000,000 Toman that is set to settle on this payslip.

| Step | Amount (Toman) | Amount (Rial) | Rule |
| --- | --- | --- | --- |
| Net pay | 20,000,000 | 200,000,000 | Payslip net. |
| Advance settled | 3,000,000 | 30,000,000 | Must be strictly below net. |
| Cash paid | 17,000,000 | 170,000,000 | Net less settlement (`payslip_handler.go:302`). |

The amount paid in cash is checked against the amount limit and the money account's site (`payslip_gate.go:27-59`).

## Open questions

Listed in [known-gaps.md](known-gaps.md): the two People stores, and the absence of a web page for payslips.
