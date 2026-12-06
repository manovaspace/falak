---
id: inventory/catalog
module: inventory
personas: [manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory/catalog, /inventory/catalog/[kind]]
permissions: [inventory.catalog.manage]
entitlement: inventory
status: current
---

# Catalog (کاتالوگ)

## Job
I set up what the business stocks and where it is kept: items, locations, categories and reasons. I turn items on and off.

## Entry points
- Module tile «کاتالوگ» (Catalog) on `/inventory`, needs `inventory.catalog.manage`.
- `/inventory/catalog` redirects to `/inventory/catalog/items` (`apps/web/src/app/(ops)/inventory/catalog/page.tsx`).
- `/inventory/catalog/[kind]` for `items`, `locations`, `categories`, `reasons`. Any other kind returns not found (`apps/web/src/app/(ops)/inventory/catalog/[kind]/page.tsx`).
- Add buttons in the page header: «افزودن کالا» (Add item), «افزودن مکان» (Add location), «افزودن دسته‌بندی» (Add category). No add button for reasons.
- Items empty-state hint «از بخش کاتالوگ، اولین کالا را اضافه کنید.» names this page as text only (`apps/web/src/features/inventory/EmptyStates.tsx`).

## Steps
1. Open a kind. Default status filter is active only.
2. Status is a row of the filter sheet, opened from the filter button (`apps/web/src/features/inventory/CatalogPage.tsx`): «فقط فعال‌ها» (Active only, default), «فقط غیرفعال‌ها» (Inactive only), «همه وضعیت‌ها» (All statuses). The choice is in the URL `status` key. A status other than the default shows as one removable chip.
3. Search with placeholder by kind: «جستجو در {n} کالا», «جستجو در {n} مکان», «جستجو در {n} دسته‌بندی», «جستجو در {n} دلیل».
4. Sort: «نام (الف تا ی)» (Name A to Z) or «نام (ی تا الف)» (Name Z to A).
5. Tap a row or open `?id=<id>` to see the detail panel (`apps/web/src/features/inventory/CatalogDetailPanel.tsx`).
6. Add or edit in a dialog (`apps/web/src/features/inventory/CatalogEntryDialog.tsx`):
   - «نام فارسی» (Persian name) is required. There is no English name field; the English value is set equal to the Persian name.
   - Item: needs a category. Fields «واحد» (Unit), «شرایط نگهداری» (Storage condition), «حداقل موجودی» (Minimum stock), logo, «رنگ» (Color).
   - Location: type «دمای محیط» (Ambient), «یخچال» (Fridge) or «فریزر» (Freezer).
   - Reason: «نوع دلیل» (Reason type) and «نیازمند توضیح» (Requires a description).
7. Deactivate an item from its detail. Confirm dialog title «غیرفعال‌سازی مورد» (Deactivate item) with body «آیا از غیرفعال‌سازی این مورد اطمینان دارید؟ از ثبت عملیات‌های جدید مخفی خواهد شد.» (Are you sure you want to deactivate this item? It will be hidden from new movements.).
8. Detail cards per kind:
   - Item: «مشخصات» (Specifications), category, unit, storage condition, «مجموع موجودی» (Total stock, only when balances are visible), stock by location.
   - Location: storage condition, «تعداد اقلام» (Number of items), «کالاهای موجود در این انبار» (Items in this location).
   - Category: «کالاهای این دسته» (Items in this category).
   - Reason: reason type, requires a description, «تعداد استفاده» (Usage count). Read only.

## States
- **Loading:** list and detail show their own loading. Items and locations are server-backed; categories and reasons come from memory.
- **Empty (no entries):** «هنوز موردی ثبت نشده» (No entries yet.) for the kind (`noEntriesYet`).
- **Empty (search or status filter):** «چیزی پیدا نشد. یک کلمه‌ی دیگر را امتحان کنید.» (Nothing found. Try another word.) (`noResults`).
- **Error (load):** «اطلاعات نیومد! یه دفه دیگه امتحان کنین.» (Error loading data.) Retry by reloading the page (inferred: no retry control verified).
- **Error (save or deactivate):** message from the API code. A refused deactivation (for example an item still holding stock) shows the generic conflict copy «این تغییر با اطلاعات فعلی جور نیست؛ داده‌ها را تازه کنین و دوباره امتحان کنین.» (This change does not match the current data. Refresh and try again.). There is no stock-specific copy.
- **Error (invalid input):** «اطلاعات پذیرفته نشد؛ ورودی‌ها را بررسی کنین.» (Input not accepted. Check the fields.)
- **No permission:** user without `inventory.catalog.manage` sees «به این بخش دسترسی ندارید» (You do not have access to this section) at the route.
- **Read-only (reasons):** reasons detail is read only for every user. Reasons have no add button.
- **Read-only (no manage right):** detail panel is read only when the user cannot manage the catalog.
- **Read-only subscription:** writes are refused; the subscription copy from `apps/web/src/shared/errors.ts` shows (suspended or expired).
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).

## Rules
- Deactivating an item is refused by the API when any location still holds non-zero stock for it (`apps/api/internal/modules/inventory/store_items.go`, `SetItemActive`, returns conflict).
- Deactivating a location is refused when it has an active child or non-zero balance (`apps/api/internal/modules/inventory/store_catalog.go`, `DeactivateLocation`).
- Deactivating a category is refused when it has active children or active items (`DeactivateCategory`).
- Inactive items are hidden from new movements. They are still shown in the item list and in history (see the items and history specs).
- Reasons come from web constants, not the API (`apps/web/src/features/inventory/model/mappers.ts`): spoiled, damaged, prep error, other.
- Pagination label reuses the shared expenses copy «صفحه {page} از {of}» (Page {page} of {of}).
- Status is in the filter sheet, with a chip only when it is not the default «فقط فعال‌ها». There is no pill row (manovaspace/falak#411) (D: 2026-11-24).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a manager with `inventory.catalog.manage` at 1440, when they open `/inventory/catalog`, then they land on `/inventory/catalog/items` with the status «فقط فعال‌ها» set and no status chip shown.
- Given an item with stock in a location, when the manager taps deactivate and confirms at 390, then the API refuses and the conflict copy «این تغییر با اطلاعات فعلی جور نیست؛ داده‌ها را تازه کنین و دوباره امتحان کنین.» is shown and the item stays active.
- Given the manager adds an item at 768 with a Persian name and no category, when they save, then the item is not saved and the category field is required (inferred from the dialog rule).
- Given `/inventory/catalog/reasons` at 1440, when the user opens a reason, then the detail is read only and no «افزودن دلیل» button is shown.
- Given `/inventory/catalog/unknown` at 390, when the page opens, then the not-found page is shown.
- Given a staff user without `inventory.catalog.manage`, when they open `/inventory/catalog` at 390, then «به این بخش دسترسی ندارید» is shown.

## Screens
- `/inventory/catalog/items` at 390, 768, 1440
- `/inventory/catalog/items?id=<id>` detail panel at 390, 1440
- `/inventory/catalog/locations` at 768
- `/inventory/catalog/categories` at 390
- `/inventory/catalog/reasons` at 1440
- Add item dialog at 390
- Storybook: `none yet`

## Open questions
- Refused deactivation shows generic conflict copy only. Owner must decide whether to show the stock reason (for example «این کالا هنوز در انبار موجود است»).
- Reasons are web constants with no add path, so the reasons add button is unreachable (inferred). Owner must say whether reasons become editable data.
- Handbook says deactivation rules match code. Confirm the category rule (refused with active children or items) is intended.
- Staff deactivate has no confirm dialog (inferred; staff cannot open the catalog route).
- Pagination uses the expenses copy key `expensesPageOf`. Owner must confirm the shared copy is acceptable or add a catalog key.
