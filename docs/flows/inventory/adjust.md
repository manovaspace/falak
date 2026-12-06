---
id: inventory/adjust
module: inventory
personas: [manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.adjust, inventory.write, inventory.catalog.read, inventory.balance.read]
entitlement: inventory
status: current
---

# Adjust stock (physical count) (اصلاح موجودی)

## Job
When I count what is on the shelf, I enter the counted quantity, so the system balance matches the real stock.

## Entry points
- Action strip «اصلاح موجودی» (Adjust stock) with hint «هماهنگ با شمارش واقعی» (Match a physical count) on `/inventory`, below the quick operations (`apps/web/src/features/inventory/HomePage.tsx:65-80`). The strip label and the wizard title share the key `adjust`.
- URL `/inventory?action=adjust` opens the wizard (`apps/web/src/app/(ops)/layout.tsx:116-120`, `:317-324`).
- Roles: not staff. Supervisor, admin, owner, developer (`apps/web/src/lib/operations.ts:35-45`). The strip is hidden for `staff` (`apps/web/src/features/inventory/HomePage.tsx:65`), and `?action=adjust` is ignored for staff (`operationFromParam`).
- Needs the inventory module enabled (`apps/web/src/lib/operations.ts:56-66`).

## Steps
1. «مکان» (Location). Title «مکان را انتخاب کنید» (Choose a location). Server-searched location cards, 10 per page. «ادامه» (Continue) needed.
2. «کالا» (Item). Title «کالا را انتخاب کنید» (Choose an item), subtitle is the location name. Lists every item, with stock at that location when readable. Default sort «موجودی‌دارها اول» (In stock first); «نام (الف تا ی)» (Name A to Z) also offered. When readable, stock filter «همه کالاها» / «موجود» / «ناموجود» appears. Progress line «{counted} از {total} کالا شمارش شده» with a bar. Tap one item, then «ادامه».
3. «موجودی شمارش‌شده» (Counted balance). Shows «موجودی سیستم» (System balance) at the location, then a DecimalInput for the counted quantity with the item unit, then «اختلاف» (Difference).
4. Difference shows «0 (منطبق (بدون مغایرت))» when equal, «کسری» (Shortage) in red when below, «مازاد» (Surplus) with a plus sign when above.
5. «ثبت» (Record) sends one request: `POST /api/v1/movements/batches`, action `adjust`, one entry: `item_id`, `location_id`, `physical_count` (`apps/web/src/features/inventory/api/inventory.ts`). The entry carries the count, not a delta.

## States
- **Loading:** item list shows «در حال بارگذاری…» (Loading…) while the page reads. System balance shows «—» until read.
- **Empty (no matches):** «چیزی پیدا نشد. یک کلمه‌ی دیگر را امتحان کنید.» (Nothing found. Try a different word.). This is the item picker default; the adjust wizard does not pass its own empty state.
- **Error (list):** «بارگذاری فهرست ناموفق بود.» with «تلاش دوباره» (Try again).
- **Balance unknown:** when the system balance read fails, «موجودی سیستم» shows «—» and «اختلاف» shows «—». «ثبت» stays enabled (see Rules).
- **Offline:** shell banner «اتصال اینترنت قطع است؛ تغییرات ذخیره نمی‌شوند». A failed send shows the offline copy with «تلاش دوباره».
- **No permission:** generic «کارش جور ونشد. یه دفه دیگه امتحان کنین.» (The action failed. Try again.). Server requires `inventory.adjust`.
- **Staff:** no strip and no wizard. No message is shown.
- **Module off:** module-unavailable screen; the wizard does not mount.
- **Subscription read-only:** failed send shows the suspended or expired copy.
- **Storage mismatch:** «این کالا در این مکان قابل نگهداری نیست» with «بازگشت» (Back), not «تغییر مقصد».

## Rules
- Wizard title equals the opening button label: strip and wizard both use the key `adjust`, «اصلاح موجودی» / "Adjust stock" (`apps/web/src/lib/operations.ts:19-25`).
- Steps are location, item, count (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:47`, `:214-304`). Location comes before item; the handbook says the reverse (see Open questions).
- The item list uses the location as stock-only: every item is listed, with its stock at that location (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:95-101`).
- The item list does not filter inactive items (no `activeOnly`, `apps/web/src/features/inventory/wizards/AdjustWizard.tsx:95-108`). Handbook requires active items only.
- The expected balance is read when the count step opens. A missing balance row counts as zero (`apps/web/src/features/inventory/api/lookups.ts`).
- Only non-negative numbers can be submitted; blank and negative counts keep «ثبت» disabled (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:75-78`, `:182-189`).
- No reason field and no note. The count is the only input.
- Server: `inventory.adjust` on the location, plus `inventory.write` on the batch (`apps/api/internal/modules/inventory/handler.go:44`, `:1061`). Without it the server returns a forbidden error (`apps/api/internal/modules/inventory/movement_batches.go:142-144`).
- Server: exactly one entry per adjust batch (`apps/api/internal/modules/inventory/movement_batches.go:135-137`).
- Server: the delta is `physical_count` minus the balance read inside the transaction. One `ADJUSTMENT` row is written with that delta (`apps/api/internal/modules/inventory/movement_batches.go:235-250`). A zero delta still writes a row with quantity 0 (no zero filter in `normalizeMovementRows` or `recordMovementBatch`).
- Server: the location must be active and accept the item's storage condition, same as other movements (`apps/api/internal/modules/inventory/movement_batches.go:198-204`, `:256-268`).
- History: `ADJUSTMENT` rows show as adjust; the sign sets whether the line is an incoming or outgoing adjust (`apps/web/src/features/inventory/model/mappers.ts`).
- Success: no toast. Dialog shows «موجودی درست شد؛ حساب‌ها جور شد!» (Inventory adjusted successfully) and «انجام شد» (Done). Two buttons: «شمارش کالای بعدی در این مکان» (Audit another item in this location) returns to the item step with the same location and a cleared count; «بازگشت به خانه» (Return home) closes the wizard.
- Counted marks «شمارش‌شده» (Counted) and the progress total are kept in wizard state, per location. They are not stored on the server and are lost when the wizard closes.
- Double submit: one in-flight guard (`apps/web/src/components/wizards/WizardComponents.tsx:357`). The count key is reused for a retry of the same number and cleared after success. Changing the count mints a new id (`apps/web/src/lib/movements/request-key.ts`).
- Close: the wizard closes at once with no confirmation, even with a count typed (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:199`). Compare Receive, which asks.
- Balances: the server sets the balance to the counted value at commit. All inventory queries refetch on success (`apps/web/src/features/inventory/api/inventory.ts`).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a supervisor on a phone at 390 px, when they open «اصلاح موجودی», pick a location, pick an item and type a count below the system balance, then «اختلاف» shows «کسری» in red, and «ثبت» is enabled.
- Given a count equal to the system balance, when the difference shows, then it reads «0 (منطبق (بدون مغایرت))».
- Given a staff user, when the page `/inventory` loads, then no «اصلاح موجودی» strip appears and `?action=adjust` opens no wizard.
- Given a negative count, when typed, then «ثبت» stays disabled.
- Given a successful count, when the user taps «شمارش کالای بعدی در این مکان», then the item step opens with the same location, and the counted item shows «شمارش‌شده».
- Given widths 390, 768 and 1440 px, when the count step is open, then the expected, counted and difference rows stay on one column without horizontal scroll.

## Screens
- `/inventory?action=adjust` at 390, 768, 1440
- `/inventory` (strip below the quick row) at 390, 768, 1440
- Storybook: `none yet`

## Open questions
- Handbook `modules/inventory.md` (Adjust) says select an item before its location. Code asks for the location first (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:47`).
- Handbook asks for valid active locations per item with each balance, zero included. Code lists all locations (`apps/web/src/components/wizards/WizardComponents.tsx:89-97`, inactive included) and shows the stock per item at one location.
- Item list includes inactive items (no `activeOnly`, `apps/web/src/features/inventory/wizards/AdjustWizard.tsx:95-108`). Handbook says active only.
- Close during a count discards it with no confirmation. Add the same «از این عملیات خارج می‌شوید؟» prompt as movements?
- Submit is allowed while «موجودی سیستم» shows «—» (balance unknown). The server still applies the count against its own balance. Allow or block?
- A zero difference still writes an `ADJUSTMENT` row with quantity 0 (`apps/api/internal/modules/inventory/movement_batches.go:248`). Keep, or skip the write?
- Counted marks are session-only. A reload or close forgets them, so the progress count restarts. Owner decides whether this needs server state.
- Back from count to item keeps any storage error shown. Only a new submit clears it (`apps/web/src/features/inventory/wizards/AdjustWizard.tsx:204`).
- Supervisor is mapped to the «manager» persona here (inferred). Confirm the persona name.
