---
id: inventory/consume
module: inventory
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.write, inventory.catalog.read, inventory.balance.read]
entitlement: inventory
status: current
---

# Consume (Record usage) (ثبت مصرف)

## Job
When the kitchen or floor uses items from a location, I record how much was used, so stock goes down.

## Entry points
- Quick button «ثبت مصرف» (Record usage) on `/inventory`, third of four quick operations (`apps/web/src/features/inventory/HomePage.tsx:45-63`). Label and wizard title share `consumeAction`.
- URL `/inventory?action=consume` opens the same wizard (`apps/web/src/app/(ops)/layout.tsx:116-120`, `:335-341`).
- Roles: staff, supervisor, admin, owner, developer (`apps/web/src/lib/operations.ts:35-45`).
- Needs the inventory module enabled (`apps/web/src/lib/operations.ts:56-66`).

## Steps
1. «مبدأ» (Source). Title «مبدأ را انتخاب کنید» (Choose a source). Server-searched location cards, 10 per page. «ادامه» (Continue) needed.
2. «کالاها» (Items). Title «کالاها را انتخاب کنید» (Select items), subtitle is the source name. Same list rules as Transfer: active items; with stock readable, only items with stock above zero at the source, with stock shown on each card.
3. «جزئیات» (Details). Title «مقدار و مقصد» (Details). One item per page. One row: quantity only (DecimalInput with unit). No destination, no reason. Stock shown in the header when known; over-stock shows «موجودی کافی ونه.» (Not enough stock.) and disables «ادامه».
4. «بررسی نهایی» (Review). «مبدأ» (Source) card with the source name, then per item: quantity with unit. No destination or reason is shown.
5. «ثبت» (Record) sends one request: `POST /api/v1/movements/batches`, action `consume`, one entry per item with `location_id` (the source) and `quantity` (`apps/web/src/lib/movements/batch.ts:47-56`).

## States
- **Loading:** lists and details show «در حال بارگذاری…» (Loading…) while reads are pending.
- **Empty (no stock at source, balances readable):** «هیچی ونه دله دنیه» (Nothing's in here yet.) with «در این مکان کالایی برای این عملیات نیست.» and «انتخاب مکان دیگر» (Choose another location).
- **Empty (no stock read, staff):** «هنوز کالایی تعریف نشده» (No items have been set up yet.) when the catalog is empty.
- **Empty (search):** «کالایی با این جستجو پیدا نشد.» Clear the search to recover.
- **Error:** list or name read fails: «بارگذاری فهرست ناموفق بود.» with «تلاش دوباره» (Try again).
- **Insufficient stock:** «موجودی کافی ونه.» with «ادامه» disabled, when source stock is known. The server refusal shows the same copy.
- **Offline:** shell banner «اتصال اینترنت قطع است؛ تغییرات ذخیره نمی‌شوند». A failed send shows the offline copy with «تلاش دوباره».
- **No permission:** generic «کارش جور ونشد. یه دفه دیگه امتحان کنین.» (The action failed. Try again.).
- **Module off:** module-unavailable screen; the wizard does not mount.
- **Subscription read-only:** failed send shows the suspended or expired copy.
- **Storage mismatch:** «این کالا در این مکان قابل نگهداری نیست» with footer «تغییر مقصد» (Change destination), which returns to details.

## Rules
- Wizard title equals the opening button label: both use the same i18n key (see Receive).
- Steps are source, items, details, review. No destination and no reason (`apps/web/src/lib/movements/rules.ts:39-44`).
- A row is valid when its quantity is above zero and, with stock known, does not exceed the source stock (`apps/web/src/lib/movements/rules.ts:76-101`).
- Server: `inventory.write` on the source location (`apps/api/internal/modules/inventory/handler.go:44`, `:415-446`).
- Server: one `CONSUME` ledger row per item with negative quantity (`apps/api/internal/modules/inventory/movement_batches.go:231-234`).
- Server: the location is locked, the balance read in the same transaction, and a shortfall returns `insufficient_stock` (`apps/api/internal/modules/inventory/movement_batches.go:103-117`, `apps/api/internal/modules/inventory/store_movements.go:366` lock).
- Server: the location must be active and accept the item's storage condition (`apps/api/internal/modules/inventory/movement_batches.go:256-268`).
- History: one consume transaction per batch (`apps/web/src/features/inventory/model/mappers.ts`, `MOVEMENT_ACTIONS` maps `CONSUME` to `consume`).
- Success: no toast. Dialog shows «مصرف ثبت شد؛ دستت درد نکونه!» (Consumption recorded successfully), «انجام شد» (Done), «بازگشت به خانه» (Return home, closes the wizard only).
- Double submit and retry: same as Receive. One in-flight guard and a stable request id for the same draft.
- Close: with nothing selected and no source, closes at once. Otherwise asks «از این عملیات خارج می‌شوید؟» (Exit this operation?).
- Balances: stock falls at the source. All inventory queries refetch on success (`apps/web/src/features/inventory/api/inventory.ts`).
- Batch note: consume and transfer batches never send row notes. Only waste sends notes (`apps/web/src/lib/movements/batch.ts`).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a phone at 390 px and a signed-in staff user, when they pick a source, select an item, enter a quantity and tap «ثبت», then «مصرف ثبت شد؛ دستت درد نکونه!» shows and no toast appears.
- Given a manager with stock readable and a quantity above the source stock, when on details, then «موجودی کافی ونه.» shows and «ادامه» is disabled.
- Given a quantity of blank or zero, when at review, then «ثبت» is disabled.
- Given the details step for consume, when it opens, then no destination field and no reason field appear.
- Given two rapid taps on «ثبت», when the first send is in flight, then only one batch request is sent.
- Given widths 390, 768 and 1440 px, when the details step is open, then the quantity input and buttons have 44 px targets and nothing scrolls horizontally.

## Screens
- `/inventory?action=consume` at 390, 768, 1440
- `/inventory` (quick operation row) at 390, 768, 1440
- Storybook: `none yet`

## Open questions
- Details heading reads «مقدار و مقصد» (Details) for consume, though consume has no destination. The details title uses `setDetails` for every movement without a reason (`apps/web/src/features/inventory/wizards/movement/DetailsStep.tsx:102`). Use a quantity-only heading?
- Source pickers list inactive locations (`apps/web/src/components/wizards/WizardComponents.tsx:89-97`). The server refuses them with a generic error.
- Staff without stock read see no stock and rely on the server refusal. Handbook (`modules/inventory.md`, Consume) requires available stock per item. See Transfer open questions.
- Consume is the handbook's usage record (`modules/inventory.md`). Code matches: `CONSUME` ledger type.
