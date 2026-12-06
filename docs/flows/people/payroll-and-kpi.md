---
id: people/payroll-and-kpi
module: people
personas: [owner, admin]
devices: [desktop, tablet, phone]
routes: [/people, /people/payroll, /people/kpi]
permissions: [people.manage, people.payroll.read]
entitlement: people
status: current
---

# Payroll and KPI (حقوق، ارزیابی)

## Job
Each month I score every employee against the job categories, and see what each person is paid for that month.

## Entry points
- `/people` home: module grid from the `people` manifest (`apps/web/src/features/people/PeopleHomePage.tsx`). Tiles «نمای کلی» (Overview, hidden), «کارکنان» (Staff), «حقوق» (Payroll), «ارزیابی» (KPI).
- Tile «حقوق» (Payroll) opens `/people/payroll`.
- Tile «ارزیابی» (KPI) opens `/people/kpi`.
- Linked account on an employee record shows pay and access together (see the staff spec).

## Steps
1. Open `/people/kpi`. Pick the month (picker inferred; not read in code). The period is stored as `YYYY-MM` in UTC (`apps/web/src/features/people/people-provider.tsx`).
2. For each employee, score each metric in each category. Allowed values: 0, 0.5 or 1 (`packages/people/src/domain/payroll.ts`, `normalizeScore`).
3. The score saves to the people document through the provider (`setScore`, `evaluationFor`).
4. Open `/people/payroll` for the same month. Each employee shows base wage, allowances, KPI bonus, deductions and net pay (`calculatePay`).
5. Read warnings. A negative net pay is kept and flagged `negative_net_pay`.

## States
- **Loading:** the provider loads the people document before the month renders (inferred: loading copy not checked).
- **Empty (no employees):** «کارمندی نیست.» (No employees yet.) on the payroll and KPI pages.
- **Empty (no score):** metrics with no score for the month show as unscored (inferred: display not read).
- **Inactive employee:** pay is zero and status is inactive (`payroll.ts`). Row display inferred.
- **Negative net pay:** the negative amount is kept and flagged `negative_net_pay` (`payroll.ts`). Save is not blocked (inferred).
- **Input error:** an evaluation that does not match the category shape raises `PayrollInputError` (`packages/people/src/domain/payroll.ts`). Page copy for this error not verified (inferred).
- **Load or save error:** `PeopleSyncNotice` alert (`apps/web/src/features/people/PeopleSyncNotice.tsx`).
- **Save conflict:** 409 reloads the document and shows the conflict alert.
- **No permission:** user without `people.manage` sees «فقط مدیر.» (Managers only.) on `/people`, and «به این بخش دسترسی ندارید» (You do not have access to this section) on the sub-routes.
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).
- **Read-only subscription:** scores and staff cannot be saved; the subscription copy shows.

## Rules
- Net pay = base wage + allowance total + KPI bonus total − deduction total (`packages/people/src/domain/payroll.ts`). Deductions are every deduction on the employee record.
- Default categories and maximum bonuses (`packages/people/src/domain/defaults.ts`): attendance 2,000,000 (six metrics), quality 3,000,000 (eight), responsibility 2,000,000 (five), teamwork 1,000,000 (five), profitability 1,000,000 (one metric, station results), learning 500,000 (one metric, learning progress).
- Amounts are in toman (`baseWageToman`).
- Inactive employees get zero for every pay line.
- Job level does not affect pay (`payroll.ts` ignores level).
- Numbers and dates use `fa-IR` in Persian and `en-US` in English (`localeTag` in the provider).
- Target: the payroll period is a Jalali month, not `YYYY-MM` UTC. The domain design is scheduled now (manovaspace/falak#416) (D: 2026-11-24).

## Acceptance
- Given an owner at 1440, when they open `/people/kpi` for a month, then each active employee shows scores for every category metric, with allowed values 0, 0.5 or 1 only.
- Given an employee with a score set to 0.5 at 768, when the owner opens `/people/payroll` for the same month, then the KPI bonus line reflects that score.
- Given an inactive employee at 390, when `/people/payroll` loads, then their pay lines are zero and status shows inactive.
- Given a deduction makes net pay negative at 1440, when the payroll row renders, then the negative amount is shown and flagged, and the save still succeeds.
- Given a manager without `people.manage` at 390, when they open `/people/payroll`, then «به این بخش دسترسی ندارید» is shown.
- Given the month is changed to the next month at 768, when the page reloads, then the scores shown are for that `YYYY-MM` month only.

## Screens
- `/people` at 390, 768, 1440
- `/people/payroll` at 390, 768, 1440
- `/people/kpi` at 390, 1440
- `/people/payroll` with a negative net pay row at 390
- Storybook: `pages-organdpeople--people-staff`

## Open questions
- Handbook says net pay subtracts insurance only. Code subtracts all deductions. Owner must confirm which rule is correct.
- Handbook says learning gives no earned bonus at first. Code gives learning a 500,000 maximum with one metric. Owner must confirm.
- Handbook says caps per role and level. Code has no caps (inferred from `defaults.ts` and `calculatePay`).
- Handbook says pay is for payroll manager and owner. Code gates by `people.manage`. Owner must decide.
- Unscored metric display (blank or zero) is not verified in code (inferred). Owner must say which.
- Persian labels for the payroll and KPI rows were not fully read. Confirm copy before the ui gallery is built.
