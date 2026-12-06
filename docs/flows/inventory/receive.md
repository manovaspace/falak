---
id: inventory/receive
module: inventory
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.receive, inventory.catalog.read]
entitlement: inventory
status: current
---

# Receive (Stock in) (ورود کالا)

## Job
When goods arrive, I record each item and how much goes to which location, in one go.

## Entry points
- Quick button «ورود کالا» (Stock in) on `/inventory`, first of four quick operations (`apps/web/src/features/inventory/HomePage.tsx:45-63`).
- URL `/inventory?action=receive`. The ops layout reads `action` on every ops page and mounts the wizard (`apps/web/src/app/(ops)/layout.tsx:116-120`, `:335-341`).
- Roles: every role that passes `operationsForRole`: staff, supervisor, admin, owner, developer (`apps/web/src/lib/operations.ts:35-45`).
- Needs the inventory module enabled; otherwise `?action=` is ignored (`apps/web/src/lib/operations.ts:56-66`).

## Steps
1. «کالاها» (Items). Title «کالاها را انتخاب کنید» (Select items). Search «جستجوی کالا» goes to the server. Category filter «دسته‌بندی» (Category). Sort is name only. Only active items are listed. Tap an item to select it; several allowed; nothing auto-advances. «پاک کردن انتخاب» (Clear) appears once something is selected. «ادامه» (Continue) needs at least one item.
2. «جزئیات» (Details). One item per page, header shows «n / m» and the item name. Title «مقدار و مقصد» (Details). Each row: quantity (DecimalInput with the item unit) and destination (popover «جستجوی مکان» (Search locations), server search). A destination already used by this item is hidden.
3. «تقسیم بین چند مکان» (Split between locations) adds a row for the next open location (first 20 locations by name). It shows only while such a location exists. «×» removes a row when there is more than one.
4. «ادامه» (Continue) moves to the next item page, labelled «کالای بعدی» (Next item) when more items follow. On the last page it moves to review.
5. «بررسی نهایی» (Review). One card per item. Each row shows quantity with unit and destination name. No totals.
6. «ثبت» (Record) sends one request: `POST /api/v1/movements/batches`, action `receive`, one entry per row (`item_id`, `location_id`, `quantity`). Built in `apps/web/src/lib/movements/batch.ts:14-23`.

## States
- **Loading:** item list shows «در حال بارگذاری…» (Loading…) until the first page lands. Details shows the same while the selected item's read is pending.
- **Empty (no items):** «هنوز کالایی تعریف نشده» (No items have been set up yet.) with hint «از بخش کاتالوگ، اولین کالا را اضافه کنید.» (`apps/web/src/features/inventory/wizards/movement/ItemsStep.tsx:139-142`). Staff cannot add items; see Open questions.
- **Empty (search):** «کالایی با این جستجو پیدا نشد.» with «عبارت دیگری را امتحان کنید، یا جستجو را پاک کنید.» Clear the search to recover.
- **Error:** item list or item name read fails: «بارگذاری فهرست ناموفق بود.» with «تلاش دوباره» (Try again).
- **Offline:** the app shell shows «اتصال اینترنت قطع است؛ تغییرات ذخیره نمی‌شوند». The wizard does not block submit. A failed send shows «دستگاه آفلاین است؛ تغییرات ذخیره نشدند. اتصال اینترنت را وصل کنید و دوباره تلاش کنید.» with «تلاش دوباره».
- **No permission:** a refused write shows the generic «کارش جور ونشد. یه دفه دیگه امتحان کنین.» (The action failed. Try again.). No permission-specific copy exists.
- **Module off:** the ops layout shows the module-unavailable screen instead of the page; the wizard never mounts (`apps/web/src/app/(ops)/layout.tsx:258-274`).
- **Subscription read-only:** a failed send shows «اشتراک معلق است؛ ثبت و ویرایش ممکن نیست.» or «اشتراک تمام شده است؛ ثبت و ویرایش ممکن نیست.» The API refuses writes for suspended or expired subscriptions (`apps/api/internal/httpapi/routes.go:238-242`).
- **Storage mismatch:** a failed send shows «این کالا در این مکان قابل نگهداری نیست». The footer's back button becomes «تغییر مقصد» (Change destination) and returns to details.

## Rules
- Quick button and wizard title are the same key, `operationTitles.receive` = `receiveAction`: «ورود کالا» / "Stock in". Same for transfer (`transfer`: «انتقال»), consume (`consumeAction`: «ثبت مصرف»), waste (`wasteAction`: «ثبت ضایعات»), adjust (`adjust`: «اصلاح موجودی»). Source: `apps/web/src/lib/operations.ts:19-25`, `apps/web/src/lib/i18n.tsx:265`.
- Steps are items, details, review. No source step (`apps/web/src/lib/movements/flow.ts:45-49`).
- A row is valid when its quantity is above zero and it has a destination different from every other row of the same item (`apps/web/src/lib/movements/rules.ts:76-101`).
- Each row is one entry. Split rows of one item share the item id and differ by location. The whole batch commits in one database transaction (`apps/api/internal/modules/inventory/store_movements.go:195-249`), so a failed row writes nothing.
- Quantities are stored with 3 decimal places (`apps/api/internal/platform/quantity/quantity.go:13`).
- Server permission: `inventory.receive` on every destination location; the supplier picker needs it too. `inventory.write` alone does not receive (`apps/api/internal/modules/inventory/handler.go:38-46`, `movementBatchAuthorization`).
- Close: with no item selected the wizard closes at once. With items selected it asks «از این عملیات خارج می‌شوید؟» (Exit this operation?) with «اطلاعات واردشده ذخیره نمی‌شود.» and «خروج از عملیات» (`apps/web/src/features/inventory/wizards/MovementWizard.tsx:134-143`).
- Success: no toast. The dialog shows the success view: «کالاها رسیدن و سر جاشون نشستن!» (Items received successfully), «انجام شد» (Done), and «بازگشت به خانه» (Return home). Return home only closes the wizard; the user stays on the page.
- Double submit: `useSubmitState` blocks a second call while one is in flight (`apps/web/src/components/wizards/WizardComponents.tsx:357`). The primary button gets the pending flag; kit rendering not read (inferred).
- Retry: the same draft keeps its request id (`apps/web/src/lib/movements/request-key.ts`). The server replays a known id only when hash and operator match; otherwise `request_id_reused` (`apps/api/internal/modules/inventory/store_movements.go:218-223`, `:259`). Changing any row mints a new id.
- History: each row writes one `INBOUND` ledger row. A trigger raises `inventory.stock_balances` (`apps/api/internal/platform/migrations/00047_stock_balances.sql:54`). History groups the batch into one receive (`apps/web/src/features/inventory/model/mappers.ts`). Shows on `/inventory/history` (inferred).
- Balances: every inventory query is invalidated on success, so item stock and balances refetch (`apps/web/src/features/inventory/api/inventory.ts`).
- The draft lives in component state. A reload loses it (`apps/web/src/features/inventory/wizards/MovementWizard.tsx:74`).
- Cost fields are out of scope (handbook, `modules/inventory.md`).
- No undo (D: 2026-11-24). A stock mistake is fixed by a new record that leaves a trace; the success step may link to the right correction flow.
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a phone at 390 px and a signed-in staff user, when they tap «ورود کالا» on `/inventory`, pick two items, enter a quantity and destination for each and tap «ثبت», then «کالاها رسیدن و سر جاشون نشستن!» and «بازگشت به خانه» show, and no toast appears.
- Given a row with blank or zero quantity, when the user is on details, then «ادامه» is disabled, and at review «ثبت» stays disabled.
- Given one item with the same destination in two rows, when the user is on details, then «ادامه» is disabled.
- Given the network drops during «ثبت», when the send fails, then the dialog shows the network or offline copy with «تلاش دوباره», and the retry sends the same request id.
- Given a double tap on «ثبت», when the first send is in flight, then only one batch request is sent.
- Given widths 390, 768 and 1440 px, when the wizard is open at each width, then nothing scrolls horizontally and every control has a 44 px target.

## Screens
- `/inventory?action=receive` at 390, 768, 1440
- `/inventory` (quick operation row) at 390, 768, 1440
- Storybook: `flows-inventory-receive--receive-stock`, `pages-inventory--home`

## Open questions
- Handbook `modules/inventory.md` (Receive, steps 2 and 4) requires a total per item that the rows must sum to. Code has no total field; rows are independent. Which rule stands?
- Handbook (Receive, step 3) asks for an item navigator with icons and revisit. Code has «n / m» plus back and next only. Build the navigator?
- Handbook (Receive, step 5) asks for totals at review. Code shows none.
- Location pickers list inactive locations: no `is_active` filter (`apps/web/src/components/wizards/WizardComponents.tsx:89-97`). The server refuses them with a generic error. Filter them out?
- Empty-state hint «از بخش کاتالوگ، اولین کالا را اضافه کنید.» is shown to staff, who hold `inventory.catalog.read` only (`apps/api/internal/modules/identity/permissions.go:188-194`). Change the copy for staff?
- Errors stay visible after Back and after edits until the next submit. Only a storage mismatch clears them (`apps/web/src/features/inventory/wizards/MovementWizard.tsx:127-132`). Intended?
- Quick row order: handbook lists Receive, Transfer, Waste, Consume; code shows Receive, Transfer, Consume, Waste (`apps/web/src/features/inventory/HomePage.tsx:21-26`).
