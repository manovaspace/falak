---
id: inventory/waste
module: inventory
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.write, inventory.catalog.read, inventory.balance.read]
entitlement: inventory
status: current
---

# Waste (Record waste) (ثبت ضایعات)

## Job
When food or goods are thrown away, I record how much and why, so the loss is counted and stock goes down.

## Entry points
- Quick button «ثبت ضایعات» (Record waste) on `/inventory`, fourth of four quick operations (`apps/web/src/features/inventory/HomePage.tsx:45-63`). Label and wizard title share `wasteAction`.
- URL `/inventory?action=waste` opens the same wizard (`apps/web/src/app/(ops)/layout.tsx:116-120`, `:335-341`).
- Roles: staff, supervisor, admin, owner, developer (`apps/web/src/lib/operations.ts:35-45`).
- Needs the inventory module enabled (`apps/web/src/lib/operations.ts:56-66`).

## Steps
1. «مبدأ» (Source). Title «مبدأ را انتخاب کنید» (Choose a source). Server-searched location cards, 10 per page. «ادامه» (Continue) needed.
2. «کالاها» (Items). Title «کالاها را انتخاب کنید» (Select items), subtitle is the source name. Same list rules as Transfer: active items; with stock readable, only items with stock above zero at the source.
3. «جزئیات» (Details). Title «مقدار و دلیل» (Quantity & reason). One item per page. One row: quantity (DecimalInput with unit) and «دلیل» (Reason) from a searchable select «انتخاب دلیل» (Choose a reason), search «جستجوی دلیل» (Search reasons).
4. If the reason is «سایر» (Other), a text field «توضیح کوتاه» (Short description) appears and must be filled.
5. «بررسی نهایی» (Review). «مبدأ» (Source) card, then per item: quantity with unit and the reason name.
6. «ثبت» (Record) sends one request: `POST /api/v1/movements/batches`, action `waste`, one entry per item with `location_id` (the source), `quantity`, `reason_code` and `notes` (the description) (`apps/web/src/lib/movements/batch.ts:35-46`).

Reasons offered (fixed in client, `apps/web/src/features/inventory/model/mappers.ts`):
- «فاسد شده» (Spoiled) = `spoiled`
- «آسیب دیده» (Damaged) = `damaged`
- «خطای آماده‌سازی» (Prep error) = `prep_error`
- «سایر» (Other) = `other`, requires the description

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
- Steps are source, items, details, review (`apps/web/src/lib/movements/flow.ts:45-49`). No destination.
- A row is valid when its quantity is above zero, a reason is chosen, and, when the reason is «سایر», the description is not blank (`apps/web/src/lib/movements/rules.ts:94-98`).
- Each selected item has exactly one row. There is no split for waste (`apps/web/src/lib/movements/rules.ts:21-38`).
- Reason is a fixed client list, not read from `GET /reasons`. The server accepts only active waste reasons and returns an error for any other code (`apps/api/internal/modules/inventory/movement_batches.go:55-75`, `:145-149`).
- Server: `inventory.write` on the source location (`apps/api/internal/modules/inventory/handler.go:44`, `:415-446`).
- Server: one `WASTE` ledger row per item with negative quantity, reason code and notes (`apps/api/internal/modules/inventory/movement_batches.go:227-230`).
- Server: shortfall returns `insufficient_stock`; the location is locked during the balance read (`apps/api/internal/modules/inventory/movement_batches.go:103-117`).
- Reason and description are stored per row, so each item carries its own reason (`apps/web/src/lib/movements/batch.ts:35-46`).
- History: one waste transaction per batch, with the reason on the line (`apps/web/src/features/inventory/model/mappers.ts`, `apps/web/src/features/inventory/model/mappers.ts`).
- Success: no toast. Dialog shows «ضایعات ثبت شد؛ حیف شد!» (Waste recorded successfully), «انجام شد» (Done), «بازگشت به خانه» (Return home, closes the wizard only).
- Double submit and retry: same as Receive. One in-flight guard and a stable request id for the same draft.
- Close: with nothing selected and no source, closes at once. Otherwise asks «از این عملیات خارج می‌شوید؟» (Exit this operation?).
- Balances: stock falls at the source. All inventory queries refetch on success (`apps/web/src/features/inventory/api/inventory.ts`).
- Reasons are shown only for the waste type (`apps/web/src/features/inventory/wizards/movement/DetailsStep.tsx`, filter on `reason.type === type`).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given a phone at 390 px and a signed-in staff user, when they pick a source, select an item, enter a quantity, choose «فاسد شده» and tap «ثبت», then «ضایعات ثبت شد؛ حیف شد!» shows and no toast appears.
- Given a row without a reason, when the user is on details, then «ادامه» is disabled.
- Given the reason «سایر» with a blank «توضیح کوتاه», when at details, then «ادامه» is disabled, and filling it enables it.
- Given a quantity above the source stock with stock readable, when on details, then «موجودی کافی ونه.» shows and «ادامه» is disabled.
- Given widths 390, 768 and 1440 px, when the reason select is open, then its search and options fit the width and nothing scrolls horizontally.

## Screens
- `/inventory?action=waste` at 390, 768, 1440
- `/inventory` (quick operation row) at 390, 768, 1440
- Storybook: `none yet`

## Open questions
- Reason list is hard-coded in `apps/web/src/features/inventory/model/mappers.ts`, while the server validates against its reasons table. The wizard never reads `GET /reasons`. Keep the fixed list, or read it from the server?
- Details heading «مقدار و دلیل» and the reason copy follow the code. Handbook (`modules/inventory.md`, Waste) matches: one reason per item.
- Source pickers list inactive locations (`apps/web/src/components/wizards/WizardComponents.tsx:89-97`). The server refuses them with a generic error.
- Staff without stock read rely on the server refusal for overdraw. See Transfer open questions.
