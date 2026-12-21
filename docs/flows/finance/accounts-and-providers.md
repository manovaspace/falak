---
id: finance/accounts-and-providers
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/accounts, /finance/providers]
permissions: [finance.accounts.read, finance.accounts.manage, finance.entries.read, finance.entries.write, parties.read, parties.write, parties.sensitive.read]
entitlement: finance
status: current
---

# Accounts and providers (حساب‌ها و تامین‌کننده‌ها)

## Job
Keep the bank accounts and the providers that expenses name, so I can pick them on a purchase and see what I owe each one.

## Entry points
- «حساب‌ها» (Accounts) and «تامین‌کننده‌ها» (Providers) tiles on `/finance`, or the finance navigation items.
- «افزودن حساب» (Add account) and «افزودن تامین‌کننده» (Add provider) inside the expense wizard and the expense edit pickers.
- The expenses filter and the detail sheets link back to `/finance/expenses?account=<id>` or `?provider=<id>`.

## Steps
1. Accounts list (`/finance/accounts`). Each row shows the holder name («نام صاحب حساب»), an «غیرفعال» badge when inactive, the bank name, and «ختم به» (ending in) with the last 4 digits.
2. Search (placeholder «جستجو در {n} حساب»). The search is sent to the server after 250 ms.
3. Status filter (sheet «فیلترها»): «همه وضعیت‌ها», «فعال» or «غیرفعال». One chip shows the choice. The filter is client-side.
4. Tap a row. A full-screen detail sheet opens with two summary cards: «جمع خریدها» (total spent, with «{n} خرید» as its note) and «پرداخت‌نشده» (unpaid remainder, with «{n} خرید باز» as its note when any are open). Then the facts: «صاحب حساب», «بانک», «شماره حساب یا کارت» (full number when the caller holds `parties.sensitive.read`; otherwise masked to the last 4 digits), «وضعیت».
5. The detail shows «دیدن خریدهای این حساب» when expenses name it. Otherwise it shows «هنوز خریدی با این حساب ثبت نشده.». The link opens the expenses list filtered by the account.
6. Edit (pen «ویرایش», `finance.accounts.manage` / `parties.write`): the same form. Holder and bank are required for bank accounts; the number is optional. «ذخیره» (Save) shows «تغییرات ذخیره شد.».
7. Deactivate or activate (`finance.accounts.manage` / `parties.write`): «غیرفعال کردن حساب» (Deactivate account) asks first with «غیرفعال بشه؟». «فعال کردن حساب» (Activate account) does not ask.
8. Add: «افزودن حساب» or «حساب جدید» (New account) opens the same form. On success the new account's detail opens.
9. Providers (`/finance/providers`) list and edit with the same sheet pattern. Fields: «نام تامین‌کننده» (name, required), «توضیح (اختیاری)» (description), «شماره تماس (اختیاری)» (phone). The detail shows the phone as a `tel:` link and «دیدن تراکنش‌های این تامین‌کننده» when transactions exist.
10. Provider status (`finance.entries.write`): the bottom `PartyStatusToggle` is removed from `ProviderDetailSheet`. When writable, the «وضعیت» fact renders as an interactive card button (`ToneBadge` + trailing directional chevron) that opens `ProviderStatusSheet` with «فعال» / «غیرفعال» radio option cards, contextual consequence/reactivation alert, open-balance reassurance when unpaid transactions exist, and a footer commit button disabled until selection changes (destructive on deactivate, primary on activate). Reactivation conflicts (`409 provider_name_taken`) stay inside the sheet with localized copy. When read-only, «وضعیت» renders as a static fact with no button or chevron. Accounts keep `PartyStatusToggle`.

## States
- **Loading:** a row skeleton.
- **Empty:** no accounts: «هنوز حسابی ثبت نشده. اولین حساب رو اضافه کن تا موقع ثبت خرید انتخابش کنی.» With «افزودن حساب» when the account can write. Providers: «هنوز تامین‌کننده‌ای ثبت نشده. ...» (same pattern, inferred).
- **No match:** «حسابی با این مشخصات پیدا نشد.» (providers: «تامین‌کننده‌ای با این مشخصات پیدا نشد.») with «پاک کردن همه فیلترها».
- **List error:** «فهرست بارگذاری نشد؛ یه دفه دیگه امتحان کنین.» with retry.
- **Detail loading:** the facts wait for the detail. The edit pen shows at once.
- **Detail error:** «فهرست بارگذاری نشد...» inline with retry. The summary cards show «خلاصه خریدها بارگذاری نشد.» with retry.
- **Detail gone (404):** the sheet closes, because the row was removed.
- **Save error:** «ذخیره نشد؛ یه دفه دیگه امتحان کنین.» inside the form.
- **Toggle error:** the same save-failed copy in the sheet.
- **No permission (read only):** no add button, no floating button, no pen and no activate or deactivate button. The list and the detail still show.
- **Module off:** the shell shows «این بخش برای سازمان شما فعال نیست».

## Rules
- Lists always request inactive rows. The status filter is applied on the client. The search goes to the server.
- URL keys: `q` (search), `status` (`active` or `inactive`; omitted for all), `open` (id of the open detail). Each change replaces the URL (`party-list-url.ts`, `use-party-list-state.ts`).
- Deactivated accounts and providers leave the pickers for new expenses. Earlier expenses keep them, and the expenses filter still resolves them.
- Money accounts carry a closed `kind` (`cash_box`, `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`, `marketplace`, `personal`), `site_id` (required for `cash_box`, `is_tip_box`, `pos_terminal`), and `holder_party_id` (required for `petty_cash`, `personal`); balances are derived, never stored. Card numbers and IBANs are masked to the last 4 digits unless the caller holds `parties.sensitive.read`; accountants and cashiers picking a party never see contact or payment details (D: 2026-12-01).
- Provider name is required. Description and phone are optional.
- Summary cards sum the expenses that name the account or provider: count, total, unpaid remainder and the number of open expenses.
- Edit sends the changed fields only (`apps/web/src/features/finance/party-patch.ts`).
- Accepted exception to the words-never-ids rule (D: 2026-11-24): `account` and `provider` stay ids, because parties are user-created. `status`, `sort` and `category` use words.

## Acceptance
- Given 3 accounts with 1 inactive at 390, when the owner selects «غیرفعال» in the filter sheet, then only the inactive row shows, a chip «غیرفعال» appears, and the URL has `status=inactive`.
- Given the owner types «ملت» at 768, when 250 ms pass, then `q=ملت` appears in the URL with no new history entry and the list refreshes from the server.
- Given an account with 3 expenses at 1440, when the owner opens its detail, then the total card's note reads «۳ خرید» and «دیدن خریدهای این حساب» opens `/finance/expenses?account=<id>` with the account chip showing «نام صاحب حساب · بانک».
- Given the owner deactivates a provider at 390, when the owner taps «وضعیت» and switches to «غیرفعال» in `ProviderStatusSheet`, then the consequence warning shows (with open-balance reassurance when unpaid transactions exist) and the footer button turns destructive. Confirming updates `is_active: false`, closes `ProviderStatusSheet`, keeps `ProviderDetailSheet` open with the updated status and saved notice, and invalidates provider, expense, and party lookup caches.
- Given an account without `finance.accounts.manage` (or without `finance.entries.write` for providers) at 390, then no add button, no floating button, no pen and no activate or deactivate action show (provider «وضعیت» renders as a static fact).
- Given the holder name is empty at 390 in the create sheet, then «ذخیره» is disabled.
- Given a provider with a phone number at 768, then the phone in the detail is a `tel:` link.

## Screens
- `/finance/accounts` at 390, 768, 1440 (list; filter sheet; detail sheet; create sheet)
- `/finance/providers` at 390, 768, 1440 (list; detail sheet with phone; create sheet)
- Storybook: `pages-finance--accounts`

## Open questions
- Add, edit and activate controls here need `finance.accounts.manage` / `parties.write`. The expenses list add button does not (see `finance/expenses-list`). Use one rule?
- The API defines `account_rename_forbidden`, but no raise site was found in `apps/api`. The holder name is editable in the UI. Is renaming an account ever meant to be blocked?
- Provider empty state and provider action are inferred from the account pattern. Confirm the copy.
