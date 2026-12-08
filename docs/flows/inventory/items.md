---
id: inventory/items
module: inventory
personas: [manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory/items]
permissions: [inventory.balance.read]
entitlement: inventory
status: current
---

# Items list and item detail (کالاها)

## Job
I find an item, see how much stock it has and where, and check its recent movements.

## Entry points
- Module tile «کالاها» (Items) on `/inventory` (needs `inventory.balance.read`).
- Stock alerts sheet row or header, which opens `/inventory/items?filter=<value>` (`apps/web/src/shell/StockAlertsSection.tsx`, shown in the bell sheet `NotificationsSheet.tsx`).
- Row tap on the list opens the item detail in place. The URL does not change (`apps/web/src/features/inventory/InventoryPage.tsx`).
- Route file: `apps/web/src/app/(ops)/inventory/items/page.tsx` renders `InventoryListRoute` with tab `items`.

## Steps
1. Land on `/inventory/items`. The list is paged; page size is read from the URL `size` key (`apps/web/src/lib/inventory-list.ts`, `PAGE_SIZES`).
2. Search box «جستجوی کالا» (Search items) sends the query to the server.
3. The filter button (aria «فیلترها») opens the filter sheet (`apps/web/src/features/inventory/InventoryToolbar.tsx`), with two rows:
   - Status: «همه» (All, no value), low («کم‌موجود», Low stock), out («ناموجود», Out of stock). Each row shows a count.
   - Location: a row with search, shown only when the org has locations. Choosing one restarts at page 1.
   - The sheet's reset clears status and location, not the search or sort. The apply button shows the match count.
   - Each active filter shows one removable chip under the toolbar. A chip removes its whole filter. The filter button shows the count of active filters.
4. Sort: name ascending or descending. Stock ascending or descending appears only when stock is visible.
5. Table (`ItemList.tsx`, `AdaptiveEntityTable`) with columns item, «مجموع موجودی» (Total stock), «وضعیت» (Status). Phone shows a row with item avatar, category and a status dot.
6. Tap a row. Item detail replaces the list in the same view. It shows the facts «مجموع موجودی» (Total stock), «حداقل موجودی» (Minimum stock, «تعیین نشده» when not set) and status.
7. Detail section «موجودی در هر مکان» (Stock by location), 10 rows per page. The pager hides when 10 or fewer rows exist.
8. Detail section «آخرین گردش‌ها» (Recent activity), last 10 movements of the item.
9. Back returns to the list. Focus returns to the row that was tapped.

## States
- **Loading:** route suspense shows a skeleton with 8 rows (`apps/web/src/features/inventory/InventoryListRoute.tsx`). Detail shows its own loading state while its row is read.
- **Empty (no items):** «هنوز کالایی تعریف نشده» (No items have been set up yet.) with «از بخش کاتالوگ، اولین کالا را اضافه کنید.» (Add your first item from the catalog.)
- **Empty (no match):** «کالایی با این جستجو پیدا نشد.» (No items match that search.) with «عبارت دیگری را امتحان کنید، یا جستجو را پاک کنید.»
- **Empty (page):** «این صفحه خالی است.» (This page is empty.) when a page past the end is requested.
- **Empty (item stock):** «هیچی ونه دله دنیه» (Nothing's in here yet.) in «موجودی در هر مکان» when the item has no stock row.
- **Empty (activity):** «هنوز خبری از گردش نیست.» (It's quiet here. No movements yet.) in «آخرین گردش‌ها».
- **Error:** list read failure shows the shared list error (inferred: same pattern as the other list pages; copy not verified).
- **No permission:** a user without `inventory.balance.read` gets «به این بخش دسترسی ندارید» (You do not have access to this section) at the route. No list and no tile are shown.
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).
- **Read-only subscription:** list and detail stay readable. No write action is offered here.

## Rules
- The list has no active/inactive filter. Inactive items appear with the rest (`apps/web/src/features/inventory/api/inventory.ts`, `apps/api/internal/modules/inventory/store_postgres.go`).
- Status comes from stock: «موجود» (In stock, ok), «کم‌موجود» (Low stock), «ناموجود» (Out of stock). Badge text from `apps/web/src/features/inventory/StockStatusBadge.tsx`.
- Stock columns and stock sort need stock visibility (`inventory.balance.read`). The route already requires it (inferred: the hidden-stock branch is not reachable through this route).
- Filters are in the filter sheet with active chips. There is no pill row (manovaspace/falak#411) (D: 2026-11-24).
- Status URL key is `status`. `filter` is read as a legacy alias for status when `status` is missing or invalid (`apps/web/src/lib/inventory-list.ts`).
- Changing a filter restarts at page 1 (`withInventoryStatus`, location change). Search and sort reset rule not verified (inferred).

## Acceptance
- Given a manager with `inventory.balance.read`, when they open `/inventory/items` at 390, then the list shows item, total stock and status per row, and the status rows in the filter sheet show counts.
- Given the list is open, when the user chooses «ناموجود» in the filter sheet and applies it at 768, then the URL has `status=out`, the page resets to 1, only out-of-stock items remain and one chip «ناموجود» shows.
- Given an alerts sheet row is tapped, when the page opens at 390, then `/inventory/items?filter=...` maps to the matching status filter and chip.
- Given an item with no stock by location, when its detail opens at 1440, then «موجودی در هر مکان» shows «هیچی ونه دله دنیه» and no pager.
- Given an item with 11 or more stock rows, when its detail opens at 768, then «موجودی در هر مکان» shows 10 rows and a pager.
- Given a staff user without `inventory.balance.read`, when they open `/inventory/items` at 390, then «به این بخش دسترسی ندارید» is shown and no list is rendered.
- Given an inactive item exists, when the list is open at 1440, then the item still appears in the list.

## Screens
- `/inventory/items` at 390, 768, 1440
- `/inventory/items` with a detail view open at 390, 1440
- `/inventory/items?filter=out` at 390
- Storybook: `pages-inventory--items`

## Open questions
- Staff and the no-balance-read role: `apps/web/src/features/inventory/InventoryPage.tsx` says roles without balance read browse the catalog. Route rules (`apps/web/src/lib/access.ts`, from the manifest) block `/inventory/items` for them. Owner must say which is intended.
- Inactive items show in the list with no filter. Catalog defaults to active only. Owner must say whether the item list should hide inactive items by default.
- Item detail is an in-page view with no URL. Deep links to one item are not possible. Owner must say whether a URL is needed.
- Location filter menu is hidden when the org has no locations. Confirm the empty case.
- Items with no stock row: badge rule for zero stock not verified in code (inferred: «ناموجود»).
