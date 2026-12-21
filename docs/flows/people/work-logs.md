---
id: people/work-logs
module: people
personas: [owner, admin, site_manager, shift_staff]
devices: [phone, tablet, desktop]
routes: [/people/work-logs, /people/staff/[id]]
permissions: [people.work_logs.record, people.manage, people.payroll.read]
entitlement: people
status: "approved 2026-12-08"
---

# Hourly and daily work logs (ساعت کار و شیفت)

> M6 flow spec and layout draft (#548, milestone #458). Nothing here is owner-approved. Copy keys use the `workLog.*` prefix. Layouts: [m6-layouts/work-logs-list](../../ui/m6-layouts/work-logs-list.md), [m6-layouts/work-log-record](../../ui/m6-layouts/work-log-record.md) and [m6-layouts/engagement-rate-set](../../ui/m6-layouts/engagement-rate-set.md). Design and API source: [People module, work logs](../../../apps/api/docs/modules/people.md#work-logs-hourly-and-daily-pay), [money model section 10.3](../../design/2026-11-26-money-domain-model.md#103-engagement-نوع-همکاری), `apps/api/internal/modules/people/work_log_handler.go`.

## Job
At each site, a site manager records the hours (hourly staff) or shifts (daily staff) that each person worked on each day. The owner sets the hourly or daily rate. The month's logged work becomes pay on the payslips.

## Entry points
- New People section «ساعت کار» → `/people/work-logs`, gated by `people.work_logs.record` only (proposed, see Open questions).
- Floating action «ثبت ساعت» on the list.
- Link «تنظیم نرخ» on the employee page ([employee-party](employee-party.md)), for `people.manage` and `people.payroll.read`.

## Steps
1. Open `/people/work-logs`. The page reads `GET /api/v1/people/work-logs?period=YYYY-MM` (Jalali month, default current). The API returns only the logs of sites the caller may record at, in date order, with hours and shifts only, never money.
2. Read the list grouped by day. Each row shows the person's name, the engagement type (hourly or daily), the site, the minutes as hours and minutes, or the shift count, and the note.
3. Record. «ثبت ساعت» opens the record sheet. Pick the person (a picker of hourly and daily engagements at the site, see G8), the date (Jalali, default today in `Asia/Tehran`), then either hours and minutes (hourly) or shifts (daily). Optional note, up to 500 characters.
4. Submit calls `POST /api/v1/people/work-logs` with `{engagement_id, party_id, site_id, log_date, minutes | shifts, note}`. `201` returns the saved log; the sheet closes and the row appears in the list.
5. Set a rate (owner). From the employee page, «تنظیم نرخ» opens the rate sheet: amount in Toman per hour (hourly) or per shift (daily), and the date it takes effect. `POST /api/v1/people/engagement-rates` with `{engagement_id, effective_from, rate_minor_units}`. A rate is a new row; an old rate is never edited.
6. Logs are append-only in the database. The list has no edit or delete action (see Rules and G9).

## States
- **Loading:** `Skeleton` day groups delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** no log in the month: «هنوز ساعتی برای این ماه ثبت نشده. اولین ثبت را بزنید.» The floating action is shown.
- **Empty (no hourly or daily staff at the site):** «کارمند ساعتی یا روزمزدی در این مرکز نیست.» The record action is disabled with this line.
- **Error:** inline `Alert` with `common.retry`.
- **Masked:** no money is ever returned on this route, so no field is masked. The rate is not shown to a viewer with only `people.work_logs.record`. The rate sheet is not reachable for that viewer.
- **Refused:** a viewer without `people.work_logs.record` at any site sees «به این بخش دسترسی ندارید». A viewer with the permission at some sites sees only those sites' logs.

## Rules
- Permission: `people.work_logs.record` is site-scoped. It is checked for any site on the list route and for the log's own site on the record route. A log at a site the caller does not hold is refused (`403`).
- The rate and the rate history need `people.manage` and `people.payroll.read`. A rate is a pay term.
- Quantities: hourly `minutes` 1 to 1440 per day; daily `shifts` 1 to 10 per day. The form enters hours and minutes and converts to minutes. A log holds exactly one of the two; the form shows one input for the engagement type.
- One log per engagement per day. A second log for the same engagement and day is refused with `409`.
- A log date must fall inside the engagement's dates. The database refuses a date with no rate in effect.
- Rate amounts are whole Toman (#1105). The rate is stored as Rial minor units, a multiple of 10. The form enters Toman and sends `Toman × 10` as a string.
- Pay is computed on the payslip from the logs and the rate in effect on each log's date. The work total adds to gross and net pay ([payslips](payslips.md)).
- Owner decision 2026-12-01 item 2: a picker shows names only; contact and payment details are never shown.
- Logs show `recorded_by` as a subject id. The UI never shows it; the record time is shown instead.

## Refusals

| Operation | Status | Code | Copy |
| --- | --- | --- | --- |
| Record log | 409 | `conflict` (day taken) | «برای این کارمند در این روز ساعت یا شیفت ثبت شده است.» (`workLog.refusedDayTaken`, proposed) |
| Record log | 400 | `invalid_body` (rate, dates or engagement type) | «ثبت انجام نشد. نوع همکاری، نرخ و تاریخ این کارمند را بررسی کنید.» (`workLog.refusedInvalid`, proposed; see G6) |
| Record log | 400 | `invalid_date` | «تاریخ معتبر نیست.» (proposed) |
| Record log | 400 | `invalid_body` (quantity) | «ساعت باید بین ۱ دقیقه و ۲۴ ساعت باشد. شیفت باید بین ۱ و ۱۰ باشد.» (proposed) |
| Record log | 403 | `forbidden` | «در این مرکز ثبت ساعت ندارید.» (`access.reasonScope`, exists in the access draft) |
| Set rate | 400 | `fractional_toman` | «نرخ باید تومان کامل باشد.» (`workLog.refusedFractionalRate`, proposed) |
| Set rate | 409 | `conflict` (date taken) | «برای این تاریخ نرخ ثبت شده است.» (proposed; see G6) |
| Set rate | 400 | `invalid_body` (not hourly or daily) | «این نوع همکاری نرخ ساعتی یا روزمزدی ندارد.» (proposed) |
| Any | 5xx | (none) | «کارش جور نشد. یه دفه دیگه امتحان کنین.» (`actionFailedFallback`, exists) |

## API gaps
- **G6. Refusals share codes.** Database refusals (no rate in effect, date outside the engagement, not an hourly or daily engagement) all arrive as `400 invalid_body` with free text. The rate-date conflict and the day conflict both use `409 conflict`. The UI cannot tell «no rate» from «outside the dates». Proposed: one code per refusal (for example `work_log_no_rate`, `work_log_outside_engagement`, `engagement_rate_date_taken`).
- **G7. No rate history.** `POST /api/v1/people/engagement-rates` is the only route. The rate in effect cannot be read, so the rate sheet cannot show the current rate or history. Proposed: `GET /api/v1/people/engagement-rates?engagement_id=`.
- **G8. No picker of hourly and daily engagements per site.** `GET /api/v1/parties/lookup` filters by party type, role and site, and does not return engagement types. Proposed: an `engagement_type` filter on the lookup, or a People list of hourly and daily engagements at a site.
- **G9. No correction for a wrong log.** Logs are append-only and one per day. A wrong entry cannot be changed, and a corrected entry for the same day is refused. This conflicts with the owner rule that mistakes are fixed by a new record that leaves a trace (decision 2026-11-24, Q10). Proposed: a void route for a log, with a reason, and a way to record the day again.
- **G10. Logs carry `recorded_by` as a subject id.** Proposed: return the recorder's display name, or omit it.

## Acceptance
- Given a site manager with `people.work_logs.record` at site A only, when they open `/people/work-logs` at 390, then only site A logs show and the record sheet offers site A engagements only.
- Given an hourly engagement, when the site manager records 7 hours and 30 minutes on a day at 768, then `POST` sends `minutes: 450` and the row shows «۷ ساعت و ۳۰ دقیقه».
- Given a log already exists for that engagement and day, when the manager submits again, then the day-taken copy shows and the sheet stays open.
- Given an owner at 1440 setting a rate of 350,000.5 Toman, when they submit, then the form refuses the decimal before sending and the sheet shows the whole-Toman copy.
- Given a viewer with `people.work_logs.record` only, when they open a log, then no rate or money figure is rendered.

## Screens
- `/people/work-logs` at 390, 768, 1440 (layout: [m6-layouts/work-logs-list](../../ui/m6-layouts/work-logs-list.md))
- Record sheet at 390, 768, 1440 (layout: [m6-layouts/work-log-record](../../ui/m6-layouts/work-log-record.md))
- Rate sheet at 390, 1440 (layout: [m6-layouts/engagement-rate-set](../../ui/m6-layouts/engagement-rate-set.md))
- Storybook: `none yet`

## Open questions
- Should work logs live at a new route `/people/work-logs` with a People section gated by `people.work_logs.record` alone? Recommended default: yes. This changes the People manifest and the route map in [docs/ui/rules.md](../../ui/rules.md).
- Should a wrong log be voidable (G9)? Recommended default: yes, a void with a reason and a new record for the same day, approved as an API change before build.
- Approve the G6 to G8 API changes. Recommended default: yes, before M6 build.
- Should a daily employee's shifts count per day, or may one day hold two shifts? Recommended default: one log per day, up to 10 shifts in that log (current API limit).
