---
id: finance/transactions-list
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/transactions]
permissions: [finance.entries.read, finance.entries.read.own]
entitlement: finance
status: current
---

# Transactions list (خریدها)

## Job
Find one purchase by search, filter or sort, and open it.

## Entry points
- «خریدها» tile on `/finance`, or the finance navigation item.
- `/finance/transactions?account=<id>` from the account sheet («دیدن خریدهای این حساب»).
- `/finance/transactions?provider=<id>` from the provider sheet («دیدن خریدهای این تامین‌کننده»).
- `/finance/transactions?transaction=<id>` from a row on a category page or a shared link. It opens the detail sheet and keeps `transaction=<id>` in the URL while the sheet is open.
- No in-app link sets `category=<slug>`. The category filter is reached from the filter sheet or a typed URL.

## Steps
1. The page loads the first 20 rows, newest first. Every row uses one uniform-height layout (`min-h-11`, `py-1.5`): the entry-type marker (`out`, `in`, `transfer`, `opening`, `adjustment`, `reversal`) sits in `Row`'s `leading` slot (`data-has-leading`, avoiding the 12 px outer block padding from the kit and `globals.css`), with full-width row separators (`inset-inline-start: 0`, and flush `RowList`s inside `.list-page-frame` bleeding across `--list-page-gutter`). Line 1 shows the title (single-line truncated by CSS) and category (or minimal type label for transfers and system entries; full transfer account routes live in the detail sheet). Line 2 shows the purchase date (omitting the current year by default) and paperclip attachment count (when > 0) at the start and the signed total in «تومان» at the end (`−` in `text-destructive` for `out` and outgoing `adjustment`, `+` in `text-success-ink` for `in` and incoming `adjustment`, no sign for `transfer`, `opening`, `reversal`, with the sign directly to the left of the digits in both RTL and LTR). Line 3 (`min-h-5.5` on every row so all items keep the same height) shows «مانده» (remaining) when partly paid (omitted when unpaid) next to the status pill with icon (`paid`, `partial`, `unpaid`, `overdue`, or `void`; transfers and system entries show no payment pill, and voided entries show only «باطل‌شده» with struck-through title, category, and total).
2. Type in the search box («جستجو در خریدها...»). After 250 ms without typing, the trimmed text goes to the server as `q`.
3. Tap the filter button (aria «فیلترها») to open the full-screen filter sheet. It has six single-choice fields: «نوع ثبت» (type: `out`, `in`, `transfer`), «وضعیت» (status), «وضعیت رسید» (receipt status: has receipt / no receipt), «دسته‌بندی هزینه» (category), «حساب» (account), «تامین‌کننده» (provider). Each has an «همه ...» option. The provider field also has a search box («جستجوی تامین‌کننده») and pages of 20 with «قبلی» and «بعدی» and «صفحه x از y». The apply button shows the match count.
4. Each active filter shows one chip under the toolbar. Removing a chip clears only that filter. The filter button shows the count of active filters.
5. Tap the sort button (aria «مرتب‌سازی») to open a bottom sheet with six options: «جدیدترین», «قدیمی‌ترین», «بیشترین مبلغ», «کمترین مبلغ», «بیشترین مانده», «نزدیک‌ترین سررسید».
6. Scroll to the end. The next 20 rows load and append (the trigger fires on view: inferred from the `InfiniteScrollTrigger` name, kit source not in this worktree). «بیشتر» (More) is the fallback button.
7. Tap a row to open its detail sheet (see `finance/transaction-edit-and-history`). Hovering or pressing a row warms its detail first.
8. Tap «ثبت خرید جدید» (New Transaction) in the page header, or the floating button below `lg`, to open the wizard (see `finance/transaction-create`).

## States
- **Loading:** the first load shows a row skeleton for a minimum time, then rows or an empty state. A new filter or sort keeps the previous rows until the new result arrives. The search placeholder reads «جستجو در خریدها...» until the total is known.
- **Loading more:** rows stay on screen. The trigger shows a spinner.
- **Empty (none):** no transaction exists. «هنوز خریدی ثبت نشده.» with the hint «با کلیک روی «ثبت خرید جدید» اولین خرید شعبه را ثبت کنید.». No button.
- **No match:** a search or filter returns nothing. «خریدی پیدا نشد.» with «پاک کردن همه فیلترها» (clears the search and all four filters; sort stays).
- **Page empty:** the total is above zero but this page has no rows. «این صفحه خالی است؛ شاید خریدهایش حذف شده‌اند.» with «تلاش دوباره» (Try again).
- **Error:** the first load failed. «خریدها نیومدن! یه دفه دیگه امتحان کنین.» with retry. A failed next page shows retry on the trigger.
- **No permission:** no `finance.entries.read` or `finance.entries.read.own`. The shell shows «به این بخش دسترسی ندارید».
- **Module off:** no `finance` entitlement. The shell shows «این بخش برای سازمان شما فعال نیست».

## Rules
- The server gets `q`, `type`, `status`, `has_receipt`, `category_id`, `account_id`, `provider_id`, `sort`, `page` and `page_size=20`. Blank search and «all» values are left out (`transactionListParams` in `apps/web/src/features/finance/model/transaction-list.ts`).
- A category slug is sent only after the category list resolves. No unfiltered rows flash in between.
- An unknown category slug, or an account or provider id that does not resolve, is reset to «all» once its list loads. Account and provider lists include inactive rows, so a deactivated party still works as a filter.
- URL keys: `q`, `type` (`out`, `in`, `transfer`), `status` (`unpaid`, `partial`, `paid`, `overdue`), `has_receipt` (`true`, `false`), `category` (slug), `account` (id), `provider` (id), `sort` (left out when `newest`), `transaction` (open detail sheet id). Search/filter/sort updates use `replaceState` (`use-transactions-query.ts`); opening/closing the detail sheet pushes and pops a history entry via `useSheetUrlParam` so browser Back/Forward works on mobile and desktop.
- `page` and `size` are never in the URL. Old links with them are ignored.
- Opening a transaction detail sheet pushes `transaction=<id>` to browser history while keeping active list filters; switching directly to another transaction replaces that entry; closing a sheet opened in-app calls `history.back()` so the stack stays clean (closing a cold deep link uses `replaceState` so the user stays on the list). Opening `/finance/transactions?transaction=<id>` keeps the parameter in the URL while the sheet is open, so users can reload and share the link.
- The filter sheet reset and the chip clear control both reset the six filters, not the search.
- System entries (`opening`, `adjustment`, `reversal`) are listed alongside user entries with their own marker, title (falling back to category or type label), signed amount for `adjustment` (`adjustment_direction`), no payment status pill, and never an overdue state.
- A row shows «سررسید گذشته» (Overdue) when money is still owed and the due day is before today in the Tehran business day. Due today is not overdue (`apps/api/internal/modules/expenses/amounts.go`).
- Accepted exception to the words-never-ids rule (D: 2026-11-24): `account` and `provider` stay ids, because parties are user-created. `status`, `sort` and `category` use words.
- Transaction rows have no nested interactive controls: the whole row is one button and nothing sits inside it (review U14, axe) (manovaspace/falak#418) (D: 2026-11-24).
- Rows have no chevron arrow. The whole row is the single press target, with `min-h-11` and `py-1.5` on the inner content (D: 2026-12-15).
- The provider field lists active providers and the selected one, 20 per page. Its search matches the provider name with the same normalisation as the server (`lib/search-text.ts`). The search and paging run on the provider list the page already holds, so they make no request (`features/finance/transactions/transaction-provider-filter.ts`). A new search goes back to page 1. A failed provider list shows the list error with retry in the field (D: 2026-11-24).
- **S4 — Posted-only by default and under status filters:** Unfiltered lists and payment-status filters (`status=unpaid|partial|paid|overdue`) return posted entries only (`DefaultPosted=true`). Voided entries are returned only when the caller explicitly requests `status=void` (and `status=posted` returns posted entries explicitly).

## Acceptance
- Given 45 transactions, when the owner opens `/finance/transactions` at 390, then 20 rows show and the search placeholder reads «جستجو در ۴۵ خرید».
- Given the first page is shown at 390, when the owner scrolls to the end, then the next 20 rows append and no row appears twice.
- Given the owner types «روغن» at 768, when 250 ms pass, then `q=روغن` appears in the URL with no new history entry, and only matching rows show.
- Given status «بخشی پرداخت‌شده» and category «روغن» are set at 1440, then the filter button badge reads «۲», two chips show, and removing the status chip removes only `status` from the URL.
- Given the URL has `category=<unknown-slug>` at 390, when the categories load, then the category filter reads «همه دسته‌ها» and `category` leaves the URL.
- Given no rows match at 390, when the owner taps «پاک کردن همه فیلترها», then the search and all four filters clear and the sort stays.
- Given the sort is «بیشترین مبلغ» at 768, when the owner picks «جدیدترین», then the URL has no `sort` key.
- Given the width is 390, then the floating «ثبت خرید جدید» button shows. At 1440 it is hidden.
- Given 45 providers, when the owner opens the «تامین‌کننده» field at 390, then 20 provider rows show and the pager reads «صفحه ۱ از ۳». When the owner taps «بعدی», then rows 21 to 40 show.
- Given the owner types «بستهبندي» in the provider search at 768, then only «بسته‌بندی نوین» shows, and the pager is gone when one page is left.

## Screens
- `/finance/transactions` at 390, 768, 1440 (default; with filter chips; no match; none; error)
- Storybook: `pages-finance--transactions`, `pages-finance--transactions-fryto`, `pages-finance--transactions-empty`, `components-applistpage--ready`, `components-transactionrow--all-scenarios`, `components-transactionrow--unpaid`, `components-transactionrow--out-partial`, `components-transactionrow--out-overdue`, `components-transactionrow--partial-overdue`, `components-transactionrow--paid`, `components-transactionrow--income`, `components-transactionrow--transfer-shared-head`, `components-transactionrow--transfer-different-heads`, `components-transactionrow--opening-balance`, `components-transactionrow--adjustment-in`, `components-transactionrow--adjustment-out`, `components-transactionrow--reversal`, `components-transactionrow--voided`, `components-transactionrow--long-title`, `components-transactionrow--with-attachments`

## Open questions
- The header «ثبت خرید جدید» button and the floating button show without a `finance.entries.write` / `finance.entries.write.own` check (`apps/web/src/features/finance/transactions/TransactionsPage.tsx`). The accounts and providers pages hide their add controls without it. Gate this one too?
- No in-app link sets the category filter. Add one from the category page, or keep it URL-only?
- The API has a CSV export (`finance.entries.export`). This page has no export control. Where should export live?
