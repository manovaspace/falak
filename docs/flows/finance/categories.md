---
id: finance/categories
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/categories, /finance/categories/[id]]
permissions: [finance.categories.manage, finance.entries.read]
entitlement: finance
status: current
---

# Transaction categories (دسته‌بندی‌های مالی)

## Job
Keep the transaction categories that the transaction wizard and the transaction filters offer, each with a Persian and an English name.

## Entry points
- «دسته‌بندی‌های مالی» tile on `/finance` (needs `finance.categories.manage`), or the finance navigation item.
- A row on `/finance/categories` opens `ExpenseCategoryDetailSheet` via `?open=<id>` (`/finance/categories/<id>` also exists as a full page pending `#1441` URL routing RFC).
- The back button on a category page returns to `/finance/categories`.

## Steps
1. `/finance/categories` lists all categories, active and inactive. Each row shows the name in the current language (with its parent path below when nested), its nature badge, and an «فعال» or «غیرفعال» badge aligned to the end edge of the row (left in RTL). The other-language name is not shown in the list row.
2. Search («جستجو در {n} دسته‌بندی»). It matches Persian or English names, client-side. The URL does not change.
3. Filter (sheet «فیلترها»): «وضعیت» (status) with «همه وضعیت‌ها», «فعال» or «غیرفعال», and «ماهیت» (nature). Chips show the choices. The filter is client-side and not in the URL.
4. Tap «افزودن دسته‌بندی» (Add category) in the header, or the floating button below `lg`. A sheet opens with «نام فارسی», «نام انگلیسی», optional parent category, `nature`, optional `standard_category_code`, and the 6 `field_toggles`. Tap «ذخیره» (Save).
5. Tap a row. `/finance/categories/<id>` shows the name, the badge and the other name in the header. The first section «ویرایش دسته‌بندی» (Edit category) has both name fields and «تنظیم فیلدهای ثبت» (Field toggles) for the 6 core fields («طرف حساب», «شخص», «مرکز», «ردیف اقلام», «پیوست و تصویر», «بازه زمانی»), each set to «اجباری» (`required`), «اختیاری» (`optional`), or «مخفی» (`hidden`).
6. Edit a name or any field toggle, then tap «ذخیره» (Save). «ذخیره شد» (Saved) shows under the form.
7. Tap «غیرفعال‌سازی» (Deactivate) or «فعال‌سازی» (Activate). Deactivating asks first. Activating does not.
8. Section «خریدهای این دسته» (Transactions in this category), with the count in the heading. It shows 20 rows per page with numbered pages. Only with `finance.entries.read`. Tapping a row opens `/finance/transactions?transaction=<id>`.

## States
- **List loading:** a row skeleton, held for a minimum time.
- **List empty:** «هنوز موردی ثبت نشده» (Nothing has been added yet.).
- **No match:** «چیزی پیدا نشد. یک کلمه‌ی دیگر را امتحان کنید.» with «پاک کردن همه فیلترها».
- **Detail loading:** «در حال بارگذاری…» (Loading…).
- **Detail error:** «اطلاعات نیومد! یه دفه دیگه امتحان کنین.» with retry.
- **Detail not found:** the id is not in the list: «این مورد پیدا ونشد؛ شاید پاک شده.»
- **Name conflict:** «دسته‌بندی با این نام از قبل وجود دارد.» (A category with this name already exists.). The sheet or form stays open.
- **Save or toggle failed:** «خطایی رخ داد؛ دوباره تلاش کنید.»
- **Transactions section:** loading text, error with retry, or «هنوز چیزی اینجا نیست.» when the category has none.
- **No permission:** the route needs `finance.categories.manage`. The shell shows «به این بخش دسترسی ندارید». Without `finance.entries.read` the detail still shows the edit form and hides the transactions section.
- **Module off:** the shell shows «این بخش برای سازمان شما فعال نیست».

## Rules
- Both names are required on create and on edit. Values are trimmed. Save is enabled only when a field changed and both names are filled (`apps/web/src/features/finance/transactions/TransactionCategoryDetailPage.tsx`).
- Every category carries one closed `nature` (`sales`, `cost_of_sales`, `staff`, `operating`, `other_income`, `tax`, `assets`, `owner`, `financing`, `held_for_others`), an optional parent (up to 3 levels; child inherits parent's nature unless overridden at creation), and 6 core-field toggles (`counterparty`, `person`, `site`, `item_lines`, `attachment`, `period`, each `required | optional | hidden`). Once any entry uses a category, its `nature` is locked (`409 expense_category_nature_locked`). The `slug` is not shown. Transaction filters use the slug in the URL.
- Create is a POST; edit and activate are a PATCH of `is_active` or the names (`apps/web/src/features/finance/api/categories.ts`).
- A name conflict comes back as `expense_category_exists`.
- Inactive categories leave the wizard and filter pickers. A category already chosen in a filter stays in its picker.
- Creating a category happens only on the list page. The detail page edits.
- Save and toggle refresh both the active list and the full admin list.

## Acceptance
- Given 12 categories with 2 inactive at 390, when the owner selects «غیرفعال» in the filter sheet, then 2 rows show and a chip «غیرفعال» appears.
- Given a search «روغن» at 768, then only categories with a matching Persian or English name show and the URL is unchanged.
- Given the owner adds «بسته‌بندی» with an English name «Packaging» at 1440 and taps «ذخیره», then the new row appears in the list.
- Given a name that already exists at 390, when the owner saves, then «دسته‌بندی با این نام از قبل وجود دارد.» shows and the sheet stays open.
- Given a category detail at 390, when the owner changes the Persian name, then «ذخیره» enables; after saving, «ذخیره شد» shows.
- Given an active category at 390, when the owner taps «غیرفعال‌سازی» and confirms, then the badge reads «غیرفعال» and «فعال‌سازی» shows on the button.
- Given an account without `finance.entries.read` at 390, when it opens a category, then the edit form shows and «خریدهای این دسته» does not.
- Given a category with 25 transactions at 768, then the section shows 20 rows and a pager. Tapping a row opens `/finance/transactions?transaction=<id>` with the detail sheet.

## Screens
- `/finance/categories` at 390, 768, 1440 (list; filter sheet; add sheet)
- `/finance/categories/<id>` at 390, 768, 1440 (active; inactive; no `finance.entries.read`)
- Storybook: `pages-finance--categories`

## Resolved notes (D: 2026-12-20, #1449)
- Deactivate confirm copy is category-specific (`deactivateCategoryBody` in `apps/web/src/lib/i18n/copy/finance-categories.ts` and `CategoryArchiveSection` in `CategoryDetailContent.tsx`).
- Renaming a category preserves its `slug` (`UpdateExpenseCategory` in `apps/api/internal/modules/expenses/queries/expenses.sql`), so filter URLs remain stable.
- Category order stays `ORDER BY sort_order, slug`; category detail route alignment awaits `#1441` (URL routing RFC).
- Category transactions standardize on infinite scroll to match the expenses list.

## Open questions
- The deactivate confirm on the category page uses generic copy: «غیرفعال‌سازی مورد» (Deactivate entry) and «...از ثبت عملیات‌های جدید مخفی خواهد شد.». Write category-specific copy?
- The category page lists transactions 20 per page with numbered pages. The transactions list scrolls. One pattern or two?
- Renaming a category: does its `slug` change? The slug is in transaction URLs. The server was not read.
- Category order in the list is the server's order (inferred). Sort by name?
