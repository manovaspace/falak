---
id: inventory/history
module: inventory
personas: [shift staff, supervisor, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory/history, /inventory/history/[id], /inventory/history/items]
permissions: [movements.read.own, movements.read.all]
entitlement: inventory
status: current
---

# Inventory history (تاریخچه)

## Job
I look back at what was received, moved, used, wasted or adjusted, and open one movement to see its lines.

## Entry points
- Module tile «تاریخچه» (History) on `/inventory` (no permission key on the tile; `apps/web/src/modules/inventory/manifest.ts`).
- Route `/inventory/history` renders the activity ledger (`apps/web/src/components/ActivityPage.tsx`).
- Row tap opens `/inventory/history/[id]` (`apps/web/src/app/(ops)/inventory/history/[id]/page.tsx`).
- The «کالا» (Item) link row in the filter sheet opens `/inventory/history/items`, the item picker (`apps/web/src/app/(ops)/inventory/history/items/page.tsx`).

## Steps
1. Land on `/inventory/history`. Default range is today in business time, `Asia/Tehran` (`apps/web/src/lib/date-presets.ts`).
2. Search placeholder «جستجو در {n} گردش» (Search {n} movements) sends the query to the server.
3. Sort: «جدیدترین» (Newest first) or «قدیمی‌ترین» (Oldest first).
4. Filters open in a sheet from the toolbar. The sheet shows an active count and a result count (`apps/web/src/components/ActivityFilters.tsx`):
   - Date: «همه زمان‌ها» (All time), «دیروز» (Yesterday), «۷ روز اخیر» (Last 7 days), «۳۰ روز اخیر» (Last 30 days), «بازه دلخواه» (Custom range) with «از تاریخ» (From) and «تا تاریخ» (To).
   - Type (multi): receive, transfer, consume, waste, adjust.
   - Reason: shown only when types are empty or include waste. Options «فاسد شده» (Spoiled), «آسیب دیده» (Damaged), «خطای آماده‌سازی» (Prep error), «سایر» (Other). Web constants, not API (`apps/web/src/lib/data/mappers.ts`).
   - Category «همه دسته‌ها» (All categories).
   - Items: a link row to the item picker.
   - Location (single, paged 20, searchable) «همه مکان‌ها» (All locations).
   - Operator «همه کاربران» (All users). Hidden for staff.
5. Filters are written to the URL as `type`, `cat`, `items`, `user`, `loc`, `reason`, `range`, `from`, `to` (`apps/web/src/lib/activity-filter-url.ts`). `range=all` means all time.
6. Load more appends rows (list mode `load-more`, storage key `activity.ledger`).
7. Tap a row. `/inventory/history/[id]` shows the movement: title by type, date, «ثبت‌کننده» (Performed by), «تعداد کالا» (Item count), flag «نیازمند بررسی» (Needs review) when set, and lines with «مبدأ» (From), «مقصد» (To), «دلیل» (Reason), «توضیحات» (Notes).
8. Item picker `/inventory/history/items`: back button, search, «انتخاب همه» (Select all), «پاک کردن انتخاب» (Clear selection), checkbox rows (20 per page, name ascending), «نمایش بیشتر» (Show more) with remaining count. Sticky button «انجام شد» (Done) with the selected count returns to `/inventory/history` with the `items` param. Shell title «کالا» (Item).

## States
- **Loading:** route loading file per page. List appends on load more.
- **Empty (today, no filters):** «امروز هنوز آرامه؛ هیچ گردشی ثبت نشده.» (A quiet day so far. Nothing recorded today.) Next step: «نمایش همه زمان‌ها» (Show all time) chip.
- **Empty (filters):** «با این فیلترها چیزی پیدا نشد. یکی از فیلترها را بردارید.» (Nothing matches these filters. Remove one filter.) with «پاک کردن همه فیلترها» (Clear all filters) and «نمایش همه زمان‌ها».
- **Error (list):** «تاریخچه نیومد! یه دفه دیگه امتحان کنین.» (Couldn't load the history. Try again.)
- **Error (movement not visible):** «این گردش پیدا ونشد.» (This movement was not found.) on `/inventory/history/[id]`. Staff who did not perform the movement get this copy.
- **No permission:** user without `movements.read.own` or `movements.read.all` cannot read the ledger.
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).
- **Read-only subscription:** history stays readable. No write action here.

## Rules
- Staff see only their own movements. Staff user filter is fixed to self; the operator field is hidden (`ActivityFilters.tsx`).
- Supervisor default operator filter is self (`ActivityPage.tsx`).
- Movement detail reads up to 100 ledger rows by `transaction_id` (`apps/web/src/app/(ops)/inventory/history/[id]/page.tsx`).
- Chip for the date range is removable. Removing the default today chip gives «نمایش همه زمان‌ها».
- Business date boundaries use `Asia/Tehran` (`apps/web/src/lib/date-presets.ts`).
- The item picker lists items without an active filter, so inactive items appear (`apps/web/src/app/(ops)/inventory/history/items/page.tsx`).

## Acceptance
- Given a manager on `/inventory/history` at 390 with no filters, when the page opens, then rows from today appear and the date chip reads «امروز».
- Given the date chip is removed at 768, when the list reloads, then the URL has `range=all` and rows from all time appear.
- Given a staff user, when they open `/inventory/history` at 390, then the operator field is not in the filter sheet and only their own rows appear.
- Given a filter matches nothing at 1440, when the list is empty, then «با این فیلترها چیزی پیدا نشد. یکی از فیلترها را بردارید.» is shown with «پاک کردن همه فیلترها».
- Given the item picker at 390, when the user picks two items and taps «انجام شد (2)», then the app returns to `/inventory/history` with the `items` param set to those two items.
- Given a staff user opens a movement they did not perform, when `/inventory/history/[id]` loads at 768, then «این گردش پیدا ونشد.» is shown.

## Screens
- `/inventory/history` at 390, 768, 1440
- `/inventory/history` with the filter sheet open at 390
- `/inventory/history/[id]` at 390, 1440
- `/inventory/history/items` at 390, 768

## Open questions
- U4 asks the item picker to be a full-screen sheet. Code has a full page (`apps/web/src/app/(ops)/inventory/history/items/page.tsx`). Review status says «still a page, not a sheet» (`docs/archive/2026-11-14-ux-and-state-review.md`, line 51 and 74). Owner must decide. Also `docs/ui/decisions.md` open question 2.
- The handbook says lists cap at 50 values per filter. No such cap found in code. Owner must confirm or drop the rule.
- Reason options are web constants. A new reason needs a code change. Owner must say whether reasons move to the catalog.
- Reason filter hides when types include receive, transfer, consume or adjust only. Confirm this is the intended rule.
- Operator filter default for supervisor is self. Owner must confirm that a supervisor should not see all users by default.
