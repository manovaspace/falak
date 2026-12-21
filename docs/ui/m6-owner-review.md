---
title: M6 owner review — flow specs and layout drafts
description: Approval checklist and open owner questions for the M6 People and tips screens (#548).
---

# M6 owner review

Five flow specs and eight layouts for the employee-party page, payslips, hourly work logs, advances and tips payout (#548, milestone #458).

**Status:** approved on 2026-12-08. The owner accepted the recommended default for questions 1 to 22 and approved all eight layouts. See [decisions.md](decisions.md#2026-12-08--m6-layouts-approved-and-defaults-taken). One build slice per screen is not started.

## What the owner must approve (one line per screen)

1. **Employee as a party** ([`people/employee-party`](../flows/people/employee-party.md), layout [`m6-layouts/employee-party`](m6-layouts/employee-party.md)): Approve `/people/staff/[id]` with the party block, engagement type, account block (owed balance, `finance.entries.read`), pay block, rate and hours, across 390/768/1440 px. Blocked by G1 (no employee-to-party link).
2. **Payslips** ([`people/payslips`](../flows/people/payslips.md), layouts [`m6-layouts/payslips-list`](m6-layouts/payslips-list.md) and [`m6-layouts/payslip-detail`](m6-layouts/payslip-detail.md)): Approve `/people/payroll` as the server payslip list (generate, approve, pay, reverse payment) and the one full sheet for one payslip, across 390/768/1440 px. Blocked by G4 and G5.
3. **Hourly and daily work logs** ([`people/work-logs`](../flows/people/work-logs.md), layouts [`m6-layouts/work-logs-list`](m6-layouts/work-logs-list.md), [`m6-layouts/work-log-record`](m6-layouts/work-log-record.md) and [`m6-layouts/engagement-rate-set`](m6-layouts/engagement-rate-set.md)): Approve `/people/work-logs` (hours and shifts only, site scoped) and the record and rate sheets, across 390/768/1440 px. Blocked by G6 to G10.
4. **Advances** ([`people/advances`](../flows/people/advances.md), layout [`m6-layouts/advance-record`](m6-layouts/advance-record.md); settlement in the payslip sheet): Approve the advance sheet on the employee page and the settlement step, across 390/768/1440 px. Blocked by G11 to G13.
5. **Tips payout** ([`finance/tips-payout`](../flows/finance/tips-payout.md), layout [`m6-layouts/tips-payout`](m6-layouts/tips-payout.md)): Re-homed on 2026-12-21 (#1447) into a single multi-view sheet on `/sales/day-closes` gated on `sales.tips.payout`. `G15` is resolved in API; `G14` and `G16` remain follow-ups.

## Open questions, each with the recommended default

| # | Area | Question | Recommended default |
| --- | --- | --- | --- |
| 1 | Payslips | Replace the local pay view on `/people/payroll` with server payslips for the Jalali month? | Yes. Keep the route, replace the content. The local view stays on the employee page until payslips ship. |
| 2 | Work logs | Give work logs their own route `/people/work-logs`, gated by `people.work_logs.record` alone, so site managers can reach it without `people.manage`? This changes the People manifest and the route map in [`rules.md`](rules.md). | Yes. |
| 3 | Work logs | Allow a wrong log to be voided with a reason, and recorded again for the same day (G9)? Logs are append-only today, and a second log for the day is refused. | Yes, as an API change, approved before build. Without it a wrong entry cannot be fixed. |
| 4 | Work logs | Add a rate read route (G7) so the owner sees the rate in effect and the history? | Yes. Until then the rate sheet does not show the current rate. |
| 5 | Work logs | Add an engagement-type filter to the party lookup, so the record sheet lists only hourly and daily staff at a site (G8)? | Yes. |
| 6 | Work logs | Show a day as one log with up to 10 shifts, or allow several logs for one day? | One log per engagement per day, as the API does now. |
| 7 | Employee | Expose the employee-to-party link on the People state response (`party_id`, `engagement_id`, read-only) (G1)? Without it, advances, logs and the account block cannot open. | Yes, read-only fields on the existing state response; no new route. |
| 8 | Employee | Should a site manager with `people.work_logs.record` see an employee's hours on the employee page? | No. They use the work logs screen at their sites. |
| 9 | Payslips | Money returned to a caller without `people.payroll.read` on approve, pay, void and patch (G4). The UI hides it, but the response carries it. | Yes, return the reduced state from those routes, as the void-payment route already does. |
| 10 | Payslips | Add `advance_settlement_minor_units` to the payslip detail, so the cash to pay is right after a reload (G5). | Yes. |
| 11 | Payslips | Owner approval gates: the API checks `finance.entries.write` to approve, `finance.entries.void` to void, and the finance payment keys to pay and reverse. `people.md` lists only `people.manage`. Confirm the code is the rule and fix the doc. | Yes, the code is the rule. |
| 12 | Refusals | One code per rule. Advances and settlements currently return `invalid_amount` for a non-whole Toman, while People and rates return `fractional_toman` (G12). Several refusals share `conflict` or `invalid_body` (G6). | Use `fractional_toman` for advances and settlements, and give each refusal its own code. |
| 13 | Rates | An old fractional rate row is immutable, so a generation answers `422 fractional_toman` for a period with no self-service fix (G7 in payslips). How is it corrected? | An owner-approved correction procedure in the operations docs, written before the period is generated. No UI. |
| 14 | Tips | The payout API has no whole-Toman rule. A split share or a food value can be a fraction of a Toman (G15). Apply #1105 to tips? | Yes. Refuse `fractional_toman`, and split in whole Toman units. |
| 15 | Tips | v1 scope: cash to one person and the shared pool (equal and hours) now; food in kind (decision 2026-12-01, item 5) later? | Cash and shared in v1; food deferred to a later slice. |
| 16 | Tips | Partial cash payout to one person (decision 2026-12-05 asks for an amount input). The API pays the whole balance only. | Whole balance only. A partial amount needs an API change. |
| 17 | Tips | Show paid amounts per person (decision 2026-12-05 asks for a paid column)? There is no payout history route (G16). | No in v1. Show the owed balance only. |
| 18 | Tips | Replace the plain table of the minimal page with the list shape (decision 2026-11-24, Q1)? | Yes. |
| 19 | Masking | The salary and balance rule: the masking doc says balances stay visible to readers without `people.payroll.read` (option A, «decided 2026-12-07 for #642»). That decision is not in [`decisions.md`](decisions.md). Confirm it and record it. | Option A, and record it in `decisions.md` on approval. |
| 20 | Permissions | The IAM design lists `people.payroll.write`, `people.payroll.approve`, `people.kpi.write` and `people.read`. The code has `people.manage`, `people.payroll.read` and `people.work_logs.record` only. | Keep the code keys. Update the IAM design to match. |
| 21 | Advances | Record advances only from the employee page (not from the payslip)? | Yes, from the employee page only. |
| 22 | Advances | A viewer without `finance.entries.read` still records an advance, with the owed figure hidden (the server still enforces the limits)? | Yes. |

## API gaps (not blocked by the owner, but needed before build)

| Gap | What is missing | Screens blocked |
| --- | --- | --- |
| G1 | Employee-to-party link on any read route | Employee page, advances, work logs, account block |
| G4 | Money in responses of approve, pay, void and patch for callers without payroll read | Payslips (masking) |
| G5 | Advance settlement not on the payslip read | Payslip sheet, pay step |
| G6 | Refusal codes shared (`invalid_body`, `conflict`) | Work logs, rates, advances, settlement |
| G7 | No rate read route | Rate sheet, employee page |
| G8 | No engagement-type filter in the party lookup | Work logs record |
| G9 | No correction for a log | Work logs |
| G10 | `recorded_by` is a subject id | Work logs list |
| G11 | Owed figure needs `finance.entries.read` on another route | Advance sheet |
| G12 | `invalid_amount` for advances, `conflict` for the settlement cap | Advance sheet, settlement |
| G13 | No advance list | Not needed for M6 |
| G14 | No dry run for tips splits | Tips shared sheet |
| G15 | Whole-Toman rule on tips (resolved in API; #1447) | Resolved |
| G16 | No payout history route | Tips paid column |
| G17 | `/finance/tips` uses a plain table (superseded by `/sales/day-closes` Tips sheet; #1447) | Superseded |

Also: `fractional_toman` has no copy key in `apps/web/src/lib/shared/errors.ts` (API_ERROR_COPY). A 422 falls to the generic fallback today. Add the key with the build slice.

## Kit gaps (kit first, decision 2026-11-15)

- **Jalali month picker.** The kit index has no month picker for the pay period. Drafts use a `Select` of the last 24 Jalali months. A kit component is needed; it is not invented here.
- **Product wrappers in the M3 drafts.** The M3 drafts use `AppShell`, `AppListPage`, `AdaptiveEntityTable`, `ResponsiveSheet`, `NotAllowed`, `InlineLoadError` and `ToneBadge`. None is in the kit index. The M6 drafts use only kit names (`ListPage`, `RowList`, `EntityDataTable`, `Sheet`, `ConfirmDialog`, `AmountInput`, `Stat`, `DataValue`, `Badge`, `EmptyState`, `Alert`). Owner to confirm whether the product wrappers stay mandatory (`rules.md` requires `AppListPage`) or move to the kit.

## Notes for the reviewer

- The People module doc ([`apps/api/docs/modules/people.md`](../../apps/api/docs/modules/people.md)) lists `people.manage` as the only gate on approve, void and pay. The code adds finance gates (decision 11). The flow specs follow the code.
- Existing People specs ([`people/payroll-and-kpi`](../flows/people/payroll-and-kpi.md), [`people/staff`](../flows/people/staff.md)) stay `status: current` and unchanged. They describe the local pay view that still exists. M6 cross-links them.
- The tips spec is new. The minimal `/finance/tips` page from 2026-12-05 is the starting point and is not yet specified elsewhere.
- Nothing has been built. Gallery and Storybook screens are `none yet`.
- Existing M1 to M4 docs are untouched.
- The issue asks for `docs/ui/` only. The flow specs sit in `docs/flows/` as M3 did, because the flow index is the place to find them.
