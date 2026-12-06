---
id: inventory/reports
module: inventory
personas: [owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory/reports]
permissions: [reports.read]
entitlement: inventory
status: current
---

# Reports (گزارش‌ها)

## Job
I see how many stock movements happened in each period, by type, and compare it with the period before.

## Entry points
- Module tile «گزارش‌ها» (Reports) on `/inventory`. Needs `reports.read` (`apps/web/src/modules/inventory/manifest.ts`, section `reports`, pinned 4).
- Route `/inventory/reports` renders `ReportsPage` (`apps/web/src/app/(ops)/inventory/reports/page.tsx`).

## Steps
1. Land on `/inventory/reports`. The default mode is «هفتگی» (Weekly). The period is the one that contains now (`apps/web/src/features/inventory/ReportsPage.tsx`).
2. Mode switch, a segmented control: «روزانه» (Daily), «هفتگی» (Weekly), «ماهانه» (Monthly). Switching keeps the same anchor date and selects the period of the new mode that contains it.
3. Period bar shows the period title. Day: full date. Week: first and last day, short form. Month: month and year. In `fa`, months use the Persian calendar (`apps/web/src/lib/period.ts`).
4. «دوره‌ی قبل» (Previous period) moves back one period. «دوره‌ی بعد» (Next period) moves forward. It is disabled when the selected period ends at or after now.
5. Four cards, in this order: «ورود کالا» (Stock in), «انتقال» (Transfer), «ضایعات» (Waste), «مصرف» (Consume). Each shows the period total as a number.
6. Chart «نمودار گردش‌ها» (Movement chart), hint «تعداد گردش‌ها به تفکیک نوع در این دوره» (Number of movements by type in this period). Day mode: 8 columns of 3 hours. Week mode: one column per day. Month mode: one column per day, with a label every 5th day.
7. Data: `useMovementSummary` (`apps/web/src/features/inventory/api/reports.ts`) calls `opsApi.getMovementSummary`, which sends `GET /api/v1/movements/summary` with `from`, `to`, `interval` (`3h` in day mode, `day` otherwise) and `timezone` (the viewer's zone; `Asia/Tehran` if unknown).

## States
- **Loading:** `ReportsSkeleton` (`apps/web/src/components/loading/Skeletons.tsx`) until the first response. When the period changes, the previous numbers stay on screen until the new ones land (`placeholderData` in `reports.ts`).
- **Empty (no movements in the period):** the four cards show 0. The chart card keeps its title and shows «در این بازه هیچ گردشی نبود. بازه‌ی دیگری را امتحان کنید.» (No movements in this range. Try another one.). No chart is drawn. Next step: pick another period.
- **Error:** an alert above the mode bar shows «گزارش نیومد! یه دفه دیگه امتحان کنین.» (Couldn't load the report.) with «تلاش دوباره» (Try again). Retry refetches the same period.
- **No permission:** «به این بخش دسترسی ندارید» (You do not have access to this section) from `NotAllowed` (`apps/web/src/components/NotAllowed.tsx`). The Reports tile is not shown to that user (inferred: tiles filter by manifest permission in `apps/web/src/components/ModuleHomeGrid.tsx`).
- **Module off:** the module-unavailable screen with «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organization) replaces the page (`apps/web/src/components/ModuleUnavailable.tsx`).

## Rules
- Counts only. The page shows no quantities.
- `adjust` is left out of the cards and the chart (`countActions` in `apps/web/src/lib/period.ts`, `countsByColumn` in `apps/web/src/features/inventory/model/reports.ts`). The API still returns it.
- A period includes its start and excludes its end (`apps/web/src/lib/period.ts`).
- Weeks start on Saturday in `fa` and on Monday in `en` (`weekStartDay` in `period.ts`).
- Columns are cut in the viewer's time zone (`viewerTimezone` in `reports.ts`).
- API range limits: 366 days for `day` interval, 31 days for `3h` (`apps/api/internal/modules/inventory/handler.go`). The UI sends `3h` only for one-day ranges, so it stays under the limit. The UI shows no limit message (inferred).
- The page needs `reports.read`. The data endpoint needs `movements.read.own` or `movements.read.all` (`handler.go`). See Open questions.

## Acceptance
- Given an owner with `reports.read`, when they open `/inventory/reports` at 1440, then «هفتگی» is the pressed mode and the chart shows seven day columns.
- Given no movements in the selected period, when the page opens at 390, then «در این بازه هیچ گردشی نبود. بازه‌ی دیگری را امتحان کنید.» shows and all four cards show 0.
- Given the current period is selected, when the page is open at 768, then «دوره‌ی بعد» is disabled and taps on it do nothing.
- Given the summary request fails, when the page opens at 390, then the alert «گزارش نیومد! یه دفه دیگه امتحان کنین.» shows, and «تلاش دوباره» sends the request again and removes the alert when it succeeds.
- Given weekly mode, when the user taps «ماهانه» at 768, then «ماهانه» is pressed, the title shows the month and year, and the chart has one column per day.
- Given a staff user without `reports.read`, when they open `/inventory/reports` at 390, then «به این بخش دسترسی ندارید» shows and no cards or chart render.

## Screens
- `/inventory/reports` at 390, 768, 1440
- `/inventory/reports` with an empty period at 390
- `/inventory/reports` with the summary request failing at 390
- Storybook: `none yet`

## Open questions
- Which permission guards the report? The page needs `reports.read` (manifest). The data endpoint needs `movements.read.own` or `movements.read.all`. Staff hold `movements.read.own` (`apps/api/internal/modules/identity/permissions.go`), so they can call the API but cannot open the page.
- `adjust` is excluded from the cards and the chart, but the API counts it. Confirm the exclusion.
- Supervisor has no `reports.read`. Should supervisors see reports?
- No export (inferred: `ReportsPage.tsx` has no export control). Is export wanted?
