---
id: inventory/transfer
module: inventory
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.write, inventory.catalog.read, inventory.balance.read]
entitlement: inventory
status: current
---

# Transfer (انتقال)

## Job
I move items from the place I am at to another location, with a quantity for each item.

## Entry points
- Quick button «انتقال» (Transfer) on `/inventory`, second of four quick operations (`apps/web/src/features/inventory/HomePage.tsx:45-63`).
- URL `/inventory?action=transfer` opens the same wizard (`apps/web/src/app/(ops)/layout.tsx:116-120`, `:335-341`).
- Roles: staff, supervisor, admin, owner, developer (`apps/web/src/lib/operations.ts:35-45`).
- Needs the inventory module enabled (`apps/web/src/lib/operations.ts:56-66`).

## Steps
1. «مبدأ» (Source). Title «مبدأ را انتخاب کنید» (Choose a source). Location cards, 10 per page, search «جستجوی مکان» (Search locations), all server-side. Tapping a card only records it; «ادامه» (Continue) is needed.
2. «کالاها» (Items). Title «کالاها را انتخاب کنید» (Select items), subtitle is the source name. Search «جستجوی کالا», category filter «دسته‌بندی», sort «نام (الف تا ی)» or «بیشترین موجودی». When stock is readable, only active items with stock above zero at the source are listed, and each card shows that stock. Otherwise all active items are listed and no stock shows. «پاک کردن انتخاب» (Clear) and «ادامه» (Continue) as in Receive.
3. «جزئیات» (Details). Title «مقدار و مقصد» (Details). One item per page. One row only: quantity (DecimalInput with unit) and destination (popover, source hidden). There is no split. The header shows «موجودی» (Balance) at the source when known.
4. «بررسی نهایی» (Review). «مبدأ» (Origin (From)) card with the source name, then per item: quantity with unit and destination name.
5. «ثبت» (Record) sends one request: `POST /api/v1/movements/batches`, action `transfer`, one entry per item with `from_location_id`, `to_location_id`, `quantity` (`apps/web/src/lib/movements/batch.ts:24-34`).

## States
- **Loading:** lists show «در حال بارگذاری…» (Loading…) until the first page lands. Details shows it while the selected items' names and source stock are read.
- **Empty (no stock at source, balances readable):** «هیچی ونه دله دنیه» (Nothing's in here yet.) with «در این مکان کالایی برای این عملیات نیست.» and «انتخاب مکان دیگر» (Choose another location), which returns to the source step (`apps/web/src/features/inventory/wizards/movement/ItemsStep.tsx:129-137`).
- **Empty (no stock read, staff):** the list is not filtered, so the generic empty copy shows «هنوز کالایی تعریف نشده» (No items have been set up yet.) when the catalog is empty.
- **Empty (search):** «کالایی با این جستجو پیدا نشد.» Clear the search to recover.
- **Error:** list or name read fails: «بارگذاری فهرست ناموفق بود.» with «تلاش دوباره» (Try again).
- **Insufficient stock:** details shows «موجودی کافی ونه.» (Not enough stock.) in red with role alert, and «ادامه» is disabled. Only when the source stock is known. The server refusal shows the same copy after submit.
- **Offline:** shell banner «اتصال اینترنت قطع است؛ تغییرات ذخیره نمی‌شوند». A failed send shows «دستگاه آفلاین است؛ ...» with «تلاش دوباره».
- **No permission:** generic «کارش جور ونشد. یه دفه دیگه امتحان کنین.» (The action failed. Try again.).
- **Module off:** the module-unavailable screen replaces the page; the wizard does not mount.
- **Subscription read-only:** failed send shows the suspended or expired copy.
- **Storage mismatch:** «این کالا در این مکان قابل نگهداری نیست» with footer «تغییر مقصد» (Change destination), which returns to details.

## Rules
- Button and wizard title share `operationTitles.transfer` = `transfer`: «انتقال» / "Transfer" (`apps/web/src/lib/operations.ts:19-25`).
- Steps are source, items, details, review (`apps/web/src/lib/movements/flow.ts:45-49`).
- A row is valid when its quantity is above zero, the destination is set and is not the source, and the quantity does not exceed the source stock when that stock is known (`apps/web/src/lib/movements/rules.ts:67-101`).
- Stock limit applies in the client only when `inventory.balance.read` and the inventory module are present (`apps/web/src/lib/store.ts:214-216`). Otherwise the server check alone applies.
- Server: `inventory.write` is required on both source and destination (`apps/api/internal/modules/inventory/handler.go:44`, `:415-446`).
- Server: both locations must be active and both must accept the item's storage condition (`apps/api/internal/modules/inventory/movement_batches.go:256-268`). The source is locked with the destination (`apps/api/internal/modules/inventory/movement_batches.go:96`).
- Server: a transfer writes two ledger rows per item, `TRANSFER_OUT` (negative) and `TRANSFER_IN` (positive), in one transaction (`apps/api/internal/modules/inventory/movement_batches.go:220-226`).
- Server: the source balance is read under lock; a shortfall returns `insufficient_stock` (`apps/api/internal/modules/inventory/movement_batches.go:103-117`).
- History: the `TRANSFER_OUT` row carries both ends; `TRANSFER_IN` is folded into it (`apps/web/src/features/inventory/model/mappers.ts`).
- Success: no toast. Dialog swaps to «کالاها جابه‌جا شدن و ثبت شدن!» (Transfer recorded successfully), «انجام شد» (Done), «بازگشت به خانه» (Return home, closes the wizard only).
- Double submit and retry: same as Receive. One in-flight guard; the same draft keeps its request id.
- Close: with nothing selected and no source, the wizard closes at once. Otherwise it asks «از این عملیات خارج می‌شوید؟» (Exit this operation?).
- Balances: stock falls at source and rises at destination; all inventory queries refetch on success (`apps/web/src/features/inventory/api/inventory.ts`).
- Changing the source keeps selected items and their rows. Rows above the new source stock block «ادامه» (`apps/web/src/lib/movements/flow.ts:178-179`).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a phone at 390 px and a signed-in staff user, when they pick a source, select an item, enter a quantity and a different destination, then tap «ثبت», then «کالاها جابه‌جا شدن و ثبت شدن!» shows and no toast appears.
- Given a manager with stock readable, when the quantity is larger than the source stock on details, then «موجودی کافی ونه.» shows and «ادامه» is disabled.
- Given the destination equal to the source, when the user is on details, then «ادامه» stays disabled.
- Given a source with no items in stock, when the items step opens, then «هیچی ونه دله دنیه» shows with «انتخاب مکان دیگر», and tapping it returns to the source step.
- Given a server refusal `insufficient_stock` after submit, when the error shows, then «موجودی کافی ونه.» appears with «تلاش دوباره».
- Given widths 390, 768 and 1440 px, when the source and item steps are open, then the location cards and item rows stay readable and nothing scrolls horizontally.

## Screens
- `/inventory?action=transfer` at 390, 768, 1440
- `/inventory` (quick operation row) at 390, 768, 1440
- Storybook: `none yet`

## Open questions
- Handbook `modules/inventory.md` (Transfer) requires the source balance per item. Code shows it only when `inventory.balance.read` is held. Staff do not hold it (`apps/api/internal/modules/identity/permissions.go:188-194`), so staff see no stock and only the server limit applies. Yet the balance read route also accepts `inventory.write` (`apps/api/internal/modules/inventory/handler.go:38`). Which rule stands for staff?
- Source and destination pickers list inactive locations (no `is_active` filter, `apps/web/src/components/wizards/WizardComponents.tsx:89-97`). The server refuses them with a generic error.
- Storage mismatch footer reads «تغییر مقصد» (Change destination) even when the source is the location at fault. Use a neutral label?
- Staff with an empty catalog see the hint to add items from the catalog (`apps/web/src/features/inventory/wizards/movement/ItemsStep.tsx:139-142`), which they cannot do.
- Changing the source keeps selections and entered quantities without a warning. Intended?
- Errors stay visible after Back until the next submit (`apps/web/src/features/inventory/wizards/MovementWizard.tsx:127-132`).
