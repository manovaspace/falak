---
id: people/employee-party
module: people
personas: [owner, admin]
devices: [phone, tablet, desktop]
routes: [/people/staff/[id]]
permissions: [people.manage, people.payroll.read, finance.entries.read, parties.write]
entitlement: people
status: "approved 2026-12-08"
---

# Employee as a party (پروندهٔ طرف حساب کارمند)

> M6 flow spec and layout draft (#548, milestone #458). Nothing here is owner-approved. The current staff page is specified in [people/staff](staff.md) and stays as it is until this draft is approved. Copy keys use the `employeeParty.*` prefix and are added to `apps/web/src/lib/i18n/copy/people.ts` during implementation. Layout: [m6-layouts/employee-party](../../ui/m6-layouts/employee-party.md). Design and API source: [money model section 10](../../design/2026-11-26-money-domain-model.md#10-parties-and-identity), [People module](../../../apps/api/docs/modules/people.md#employees-as-parties), `apps/api/internal/modules/people/`.

## Job
See one employee as a party: who they are in the directory, how they work (engagement type, site, dates), their account link, what they are owed or paid for the month, their advances, and their logged hours, on one page.

## Entry points
- Staff list row → `/people/staff/[id]` (existing page, [people/staff](staff.md)).
- Link «پروندهٔ طرف حساب» → `/org/parties/[partyId]` (needs `parties.read`; the party id is a gap, see API gaps G1).
- Link «حساب جاری» → `/finance/current-accounts` (needs `finance.entries.read`).

## Steps
1. Open `/people/staff/[id]`. The page reads the People document (`GET /api/v1/people/state`, existing) and the payslips of the current Jalali month (`GET /api/v1/people/payslips?period=YYYY-MM`, matched by `employee_id`).
2. Resolve the party. The People document holds no party id, and no route returns the employee-to-party link (gap G1). Until G1 closes, the party block shows «در انتظار اتصال» and the advance, rate and hours actions stay disabled.
3. Read the party block from `GET /api/v1/parties/{partyId}`: name, active flag, staff role, and the scoped engagement (type, site, `starts_on`, `ends_on`). Engagement type is one of `full_time`, `part_time`, `hourly`, `daily`, `contractor`, `intern`, `partner`.
4. Change the engagement type on the party page, not here. The type lives on the party, and a People save never writes it (People module doc). A viewer without `parties.write` sees a read-only type with a note. Hourly and daily types enable the rate and hours sections.
5. Read the pay block for the period: the existing local pay lines from the People document ([payroll-and-kpi](payroll-and-kpi.md), unchanged), and the server payslip status and net pay from step 1.
6. Read the account block from `GET /api/v1/current-accounts/{partyId}` (needs `finance.entries.read`). It shows the balance the business owes or is owed, and the statement, which includes advances. Advances are recorded in [advances](advances.md).
7. Read the hours of the period from `GET /api/v1/people/work-logs?period=YYYY-MM`, filtered by `engagement_id`. The list shows hours and shifts only. Set or change the rate in the rate sheet described in [work-logs](work-logs.md).

## States
- **Loading:** `Skeleton` cards for the party, pay and account blocks, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty (no party link yet):** the party block shows «این کارمند هنوز به طرف حساب وصل نیست. با ذخیرهٔ دوبارهٔ کارمند، اتصال ساخته می‌شود.» Advance, rate and hours actions are disabled with the same line as hint.
- **Empty (no engagement):** «نوع همکاری ثبت نشده است.» The hours section is hidden and the rate action is not offered.
- **Error:** an inline `Alert` with «اطلاعات کارمند بارگذاری نشد.» and the retry button (`common.retry`). Pay and account blocks load separately, so one failure does not hide the other.
- **Masked:** not applicable on this route. The route needs both `people.manage` and `people.payroll.read`, so a viewer without payroll read is refused (see Refused). The account block is hidden, not masked, for a viewer without `finance.entries.read`.
- **Refused:** a viewer missing either People permission sees «به این بخش دسترسی ندارید» (`peopleStaffDenied`). A `403` with `module_not_enabled` shows the module-off copy.

## Rules
- The route is gated by the People manifest: `people.manage` and `people.payroll.read` for every section (`apps/web/src/modules/people/manifest.ts`). The API gates the state document the same way.
- Salary, payslip and payroll-sourced amounts need `people.payroll.read` (IAM design section 7: «Salary, payslip, payroll-sourced entry amounts and persons» are unmasked by that key). This page shows them only to a viewer who holds it.
- Ids are never shown. The page shows names, engagement types, site names and dates (owner decision 2026-11-24, Q9).
- The link between an employee and a party is by stored id, never by name or phone (People module doc). The page never matches by name.
- Every amount entered on this page is a whole Toman (#1105). The server refuses the rest; each form shows the refusal (see the advance and work-log specs).
- The person's name comes from the party directory when a party is linked; otherwise from the People document.

## Refusals on this page

| Operation | Status | Code | Copy |
| --- | --- | --- | --- |
| Load People document | 403 | `forbidden` | «به این بخش دسترسی ندارید» (`peopleStaffDenied`) |
| Load People document | 403 | `module_not_enabled` | «این بخش برای سازمان شما فعال نیست» |
| Load party | 403 | `forbidden` | «پروندهٔ طرف حساب را نمی‌توانید ببینید.» (proposed) |
| Load party | 404 | `not_found` | «این طرف حساب پیدا نشد.» (proposed) |
| Load account | 403 | `forbidden` | Account block hidden; no copy |

## API gaps
- **G1. No employee-to-party link on any read route.** `people.employee_parties` maps an employee to `party_id` and `engagement_id`, but the People document, `GET /api/v1/people/state` and the payslip list do not return it for a saved employee without a payslip. Advances, work logs and the account block all need the party id. Proposed: add read-only `party_id` and `engagement_id` to each employee in the state response, or add `GET /api/v1/people/employees/{id}/link`. Not built.
- **G2. Payslip rows carry ids, not names.** The payslip list returns `employee_id` (the People id) and `party_id`. Names come from the People document, which needs both People permissions. This is fine on this page and is listed so the payslip list is not reused for a viewer without `people.manage`.
- **G3. No engagement list per party with type filter.** `GET /api/v1/parties/{id}` returns the scoped engagements. The party lookup used by pickers does not return engagement types (see [work-logs](work-logs.md), G-lookup).

## Acceptance
- Given an owner at 1440, when they open `/people/staff/[id]` for an employee linked to a party, then the party name, engagement type, site and dates show, and no id is shown.
- Given an employee saved before the party link existed, when the owner opens the page at 390, then the party block shows the «در انتظار اتصال» hint and the advance, rate and hours actions are disabled.
- Given a manager with `people.manage` but without `people.payroll.read` at 768, when they open the page, then «به این بخش دسترسی ندارید» shows and no pay or account figure is rendered.
- Given a viewer without `finance.entries.read` at 390, when they open the page, then the account block is absent and the rest of the page renders.
- Given an hourly engagement at 768, when the page loads, then the hours section lists this month's logs with hours and shifts only.

## Screens
- `/people/staff/[id]` at 390, 768, 1440 (layout: [m6-layouts/employee-party](../../ui/m6-layouts/employee-party.md))
- Storybook: `none yet`

## Open questions
- Should the party link be shown as «پروندهٔ طرف حساب» in the page header, or as a row in the party block? Recommended default: a row in the party block, with the party name as the link.
- Should a viewer with `people.work_logs.record` (site manager) see this page's hours section? Recommended default: no; they use [work-logs](work-logs.md) at their sites.
- Approve the G1 API change (read-only `party_id` and `engagement_id` on the state response). Recommended default: yes, before any M6 build.
