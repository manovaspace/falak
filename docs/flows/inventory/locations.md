---
id: inventory/locations
module: inventory
personas: [manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory/locations]
permissions: [inventory.balance.read]
entitlement: inventory
status: current
---

# Locations list and location detail (مکان‌ها)

## Job
I see each storage place, how many items it holds, and which items are in one place.

## Entry points
- Module tile «مکان‌ها» (Locations) on `/inventory`, needs `inventory.balance.read`.
- Route `/inventory/locations` renders `InventoryListRoute` with tab `locations` (`apps/web/src/app/(ops)/inventory/locations/page.tsx`).
- Row tap on the list opens the location detail in place. The URL does not change (`apps/web/src/features/inventory/InventoryPage.tsx`).
- Location picker and the stock-by-location views on other pages are not part of this spec.

## Steps
1. Land on `/inventory/locations`. The list uses paged mode with storage key `inventory.locations` (`apps/web/src/features/inventory/LocationList.tsx`).
2. Search «جستجوی مکان» (Search locations) sends the query to the server. The toolbar on this tab has search and sort only; it has no filter button (`apps/web/src/features/inventory/InventoryToolbar.tsx`).
3. Sort options: «نام (الف تا ی)» (Name A to Z), «نام (ی تا الف)» (Name Z to A), «کمترین تعداد کالا» (Fewest items), «بیشترین تعداد کالا» (Most items).
4. Table columns: location and item count (`itemCount`, label «تعداد کالا», Item count). Phone shows one row per location with the same two values.
5. Tap a row. Location detail replaces the list in the same view. Title is the location name; subtitle shows the item count.
6. Location detail lists items in that location with `in_stock=true`. Search placeholder is «جستجوی کالا» (Search items). Search only; no sort or filter pills on this view (`apps/web/src/features/inventory/LocationDetailPage.tsx`).
7. Back returns to the list. Focus returns to the row that was tapped.

## States
- **Loading:** route suspense shows a skeleton with 8 rows (`apps/web/src/features/inventory/InventoryListRoute.tsx`). Detail shows its own loading state.
- **Empty (no locations):** «هنوز مکانی تعریف نشده» (No locations have been set up yet.). No hint on this list.
- **Empty (search):** «مکانی با این اسم پیدا نشد.» (No locations match that search.)
- **Empty (page):** «این صفحه خالی است.» (This page is empty.)
- **Empty (location has no stock):** title «هیچی ونه دله دنیه» (Nothing's in here yet.), hint «با ثبت یک ورود یا انتقال، کالاها اینجا نشان داده می‌شوند.» (Items will show here after you record a stock-in or a transfer.) (`apps/web/src/lib/i18n.tsx`, keys `noStockInLocation`, `noStockInLocationHint`).
- **Empty (location search):** «کالایی با این جستجو پیدا نشد.» (No items match that search.) with «عبارت دیگری را امتحان کنید، یا جستجو را پاک کنید.»
- **Error:** list or detail read failure. Shared list error copy (inferred; not checked in this spec).
- **No permission:** a user without `inventory.balance.read` gets «به این بخش دسترسی ندارید» (You do not have access to this section). Route rules block the page.
- **Stock hidden:** «موجودی برای این نقش نمایش داده نمی‌شود.» (Stock is not shown for this role.) with hint «برای دیدن موجودی یک مکان، یک عملیات را از همان مکان شروع کنید.» (To see a location's stock, start an operation from that location.) Code exists in `LocationDetailPage.tsx`. Not reachable through this route (inferred).
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).

## Rules
- Item count column is shown only when stock is visible. The API returns `item_count` only when stock is visible (`apps/api/internal/modules/inventory/handler.go`, `GetLocations`).
- Location detail lists items with stock in that location only. Zero-stock items are not listed here (`LocationDetailPage.tsx`, `in_stock=true`).
- Sort options for locations are name and item count only. The URL keys are `location_sort`, values `name_asc`, `name_desc`, `items_asc`, `items_desc` (`apps/web/src/lib/inventory-list.ts`).
- Item-count sort is not hidden by stock visibility in code (inferred: the route already requires `inventory.balance.read`).
- Locations with active children or non-zero balance cannot be deactivated from the catalog (`apps/api/internal/modules/inventory/store_catalog.go`). This page does not deactivate.
- Location detail has no add or edit action (inferred; not seen in `LocationDetailPage.tsx`).
- The list has no filter, so it shows no filter button or chip. Any filter added later uses the filter sheet with active chips, never a pill row (manovaspace/falak#411) (D: 2026-11-24).

## Acceptance
- Given a manager with `inventory.balance.read` and three locations, when they open `/inventory/locations` at 390, then each row shows the location name and its item count.
- Given the list is open, when the user picks «بیشترین تعداد کالا» at 768, then the URL has `location_sort=items_desc` and rows are ordered by item count, highest first.
- Given a location with no stock, when its detail opens at 1440, then the title «هیچی ونه دله دنیه» and the hint «با ثبت یک ورود یا انتقال، کالاها اینجا نشان داده می‌شوند.» are shown.
- Given the search «انبار» matches no location, when the user searches at 390, then «مکانی با این اسم پیدا نشد.» is shown and the search can be cleared.
- Given a staff user without `inventory.balance.read`, when they open `/inventory/locations` at 390, then «به این بخش دسترسی ندارید» is shown and no list is rendered.
- Given a location detail is open, when the user taps back at 768, then the list returns and the tapped row has focus.

## Screens
- `/inventory/locations` at 390, 768, 1440
- `/inventory/locations` with a location detail open at 390, 1440
- `/inventory/locations` with no locations defined at 390 (empty state)
- Storybook: `pages-inventory--locations`

## Open questions
- Staff and the no-balance-read role: `InventoryPage.tsx` comment says roles without balance read browse the catalog. Route rules block `/inventory/locations` for them. Owner must confirm.
- Location detail is an in-page view with no URL. Owner must say whether a deep link to one location is needed.
- The stock-hidden branch in `LocationDetailPage.tsx` is unreachable through the route. Remove it or keep it for a future role. Owner decides.
- The empty-location copy «هیچی ونه دله دنیه» is in Mazandarani dialect. It is the copy in code (`apps/web/src/lib/i18n.tsx`). Owner must confirm it stays for Falak.
- No add or edit location action on this page (inferred from the component set; locations are added from the catalog). Confirm this is intended.
