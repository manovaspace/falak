---
id: finance/expense-create
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/expenses]
permissions: [finance.entries.read, finance.entries.write, finance.entries.write.own]
entitlement: finance
status: current
---

# Create expense (ثبت خرید)

## Job
Record a purchase with its receipt photo, its amount, and whatever I have already paid.

## Entry points
- «ثبت تراکنش جدید» (or «ثبت خرید جدید») in the header of `/finance/expenses`, or the floating button below `lg`.
- Both push `/finance/expenses?action=expense` (`apps/web/src/shell/OpsFrame.tsx`, `handleAction`).
- Entry creation is gated by `canOpenEntryCreate(can)` (`canWriteEntries(can) || canRecordTransfers(can)`, `apps/web/src/lib/entry-rules.ts` and `apps/web/src/lib/operations.ts`). Inside `ExpenseWizard`, `allowedCreateEntryTypes(can)` limits the entry-type switch to `"out"` and `"in"` for `finance.entries.write` / `finance.entries.write.own`, and `"transfer"` for `finance.transfers.record`. Transfer-only callers start directly on Step 1.

## Steps
1. Step «فاکتور» (Receipt / Attachments). Attachments are always optional («عکس فاکتور اختیاریه؛ اگه عکس نداری همینجا ادامه بده.»), including for transfers. A top defaults card sets the default attachment type (via a bottom sheet) and default description for the transaction's attachments. Below it, mobile shows a clean upload card («عکس‌برداری مستقیم» and «انتخاب از گالری / فایل» with multi-file selection; no drag-and-drop on mobile), while desktop also supports drag-and-drop. Large JPEG/PNG images are compressed client-side (max `1920px` longest edge, JPEG `0.8`, skipping PNGs `< 1 MiB`); PDFs are untouched. Attached files render as uniform cards with a full-width photo preview on top, type sheet picker, description input, and bin delete button with confirmation (up to 20 attachments). Primary button: «ادامه» with an attachment, «ادامه بدون تصویر» without.
2. Step «نوع تراکنش» (Transaction type). A focused single step showing the three transaction directions («هزینه / خرید», «درآمد / دریافت», «جابه‌جایی»). Disallowed types for the user's permissions remain visible but muted/disabled with a brief permission notice. Primary button: «ادامه».
3. Step «جزئیات تراکنش» (Transaction Details), with fields in this order:
   - «تاریخ تراکنش» (transaction date and time). Defaults to now in `Asia/Tehran` (`WheelDateTimePicker`). Quick links «امروز» and «دیروز» shift the Tehran day while keeping the time.
   - «دسته‌بندی هزینه» (category). Opens a picker sheet with search. Defaults to the first active category.
   - «عنوان خرید» (title). Optional.
   - «شماره فاکتور / مرجع» (`reference_no`, D6). Optional, unique per `(org_id, counterparty_party_id)` for non-void entries (`409 duplicate_reference_no`).
   - «مبلغ هزینه» (amount), in «تومان».
   - «حساب» (account). Picker with «بدون حساب» (no account), shown while paid is 0. «افزودن حساب» adds one inline.
   - «تامین‌کننده» (provider / counterparty, via `GET /api/v1/parties/lookup` per D7). Picker with «بدون تامین‌کننده». «افزودن تامین‌کننده» adds one inline.
   - «پرداخت‌شده» (paid), in «تومان». The checkbox «تسویه کامل» (paid in full) sets paid to the amount and follows later amount edits. Typing in paid clears the checkbox.
   - «روش پرداخت» (payment method, D1). Shown when `paid > 0`: `cash`, `bank_transfer`, `card_on_pos`, `other`, defaulting from the selected money account kind (`cash` → `cash`, `bank` → `bank_transfer`, `card` → `card_on_pos`, else `other`). Cheque payments remain in `PaymentSheet` («ثبت پرداخت»).
   - «تاریخ پرداخت» (payment date, D2). Optional `WheelDateTimePicker` (`Asia/Tehran`) shown when `paid > 0`, defaulting to the purchase date.
   - «تاریخ سررسید» (due date) and optional installment schedule (`expenses.entry_installments`, D5). Due date is shown while amount > 0 and paid < amount; optional installment rows must sum to the entry total and track FIFO paid status on bills/financing entries.
   - Credit-note / refund allocation (`expenses.credit_allocations`, D4). For `in` credit/refund entries, allows linking to open `out` bill(s) of the same counterparty.
   - «مرکز» (site). Shown only when the organization has more than one active site; defaults to «کل کسب‌وکار» (organization-wide overhead).
   - «توضیحات» (notes, D8). Optional (distinct from «اقلام فاکتور و تحویل انبار»).
   - «اقلام فاکتور و تحویل انبار» (bill item lines & inventory receive, #1243, #1310; `ExpenseWizardItemLinesSection`). Shown for `out` entries with an active `orgId` when `selectedCategory?.field_toggles?.item_lines !== "hidden"` (optional or required per `field_toggles.item_lines`). When `inventory` is enabled and the caller holds `inventory.catalog.read`, each line shows «کالای انبار» first (with «بدون کالای انبار» as an explicit non-stock choice and a subtle note), auto-fills «شرح قلم» when empty or unchanged from the previous item, shows the item's base stock unit next to «مقدار», offers an optional `supplier_unit` selector defaulting to the stock unit, and allows attaching bill-first `receive_allocations` (location + quantity). When `inventory` is disabled or `inventory.catalog.read` is absent, lines show free-text «شرح قلم» with no stock controls or permission warning. Also allows applying the lines total to the entry amount («اعمال جمع اقلام به‌عنوان مبلغ»).
3. Tap «ثبت» (Record). It is disabled until: amount > 0, a category is set, paid is not above amount, and an account is set when paid > 0.
4. Success shows «خرید جا گرفت و ذخیره شد!» with «بازگشت به خانه» (Return home), which closes the wizard. The list refreshes.

## States
- **Loading:** the category picker shows its loading state while categories load.
- **Submitting:** «ثبت» shows a spinner. Further taps are ignored.
- **Submit error:** a message appears above the actions with a retry button that resends the same values. The copy depends on the cause:
  - no connection while offline: «دستگاه آفلاین است؛ تغییرات ذخیره نشدند.»
  - server unreachable: «به سرور وصل نشدیم؛ ...»
  - plan limit: «به سقف طرح رسیده.»
  - suspended or expired subscription, and storage mismatch: their own copy
  - anything else: «کارش جور ونشد. یه دفه دیگه امتحان کنین.»
- **File error:** «فایل از ۱۰ مگابایت بزرگتره؛ یه فایل کوچیکتر بفرستین.» (over 10 MiB) or «فقط عکس JPEG یا PNG و فایل PDF قبوله؛ بقیه ونه.» (other type). The file is not attached.
- **Draft restored:** reopening the wizard restores the last values and step (see Rules).
- **Success:** the success screen replaces the form.
- **No permission:** `canOpenEntryCreate(can)` (`apps/web/src/lib/operations.ts`, `entry-rules.ts`) hides the wizard entry point when the caller has neither `finance.entries.write` / `finance.entries.write.own` nor `finance.transfers.record`; `ExpensesPage` hides the add-expense button without `canWriteEntries(can)`. Inside the wizard, `allowedCreateEntryTypes(can)` (`ExpenseWizard.tsx:69`, `entry-rules.ts:43-52`) restricts available entry types to those the caller is permitted to create.

## Rules
- Amounts and paid are whole «تومان» digits.
- The purchase moment is picked in `Asia/Tehran` (Jalali date and 24-hour time via `WheelDateTimePicker`) and sent as a UTC ISO-8601 instant. Quick «امروز» / «دیروز» links use the `Asia/Tehran` calendar day and preserve the selected time.
- Only money actually paid becomes a payment. Paid of 0 sends no `paidAmount`.
- The due date is sent only when the field is shown and set. Title and notes are trimmed; empty values are not sent.
- Attachment limits: up to 20 captioned attachments per entry (JPEG, PNG or PDF; at most 10 MiB each; `apps/web/src/features/finance/model/expense-wizard.ts`).
- Draft: saved on the server (`POST /api/v1/expenses/drafts` then debounced `PUT /api/v1/expenses/drafts/:id` 400 ms after a change), including optional attachment upload and `draft_step`. Empty drafts are not saved. Opening the wizard auto-loads the author's latest server draft across reloads and devices; confirming posts the draft (`POST /api/v1/expenses/drafts/:id/post`). Drafts are excluded from balances, summaries, reports, exports, and payment allocation.
- Closing (X) with no photo, no amount and no title closes at once and deletes any server draft (`DELETE /api/v1/expenses/drafts/:id`), even if notes, account or provider were typed. Otherwise «از این عملیات خارج می‌شوید؟» asks first. «خروج از عملیات» deletes the server draft.
- The account and provider pickers list active rows only. An inline add selects the new row.
- Multi-site organizations (`activeSites.length > 1`) see the optional «مرکز» selector with «کل کسب‌وکار» (null `site_id`) and each active site; single-site organizations see no site field. Site-scoped callers may create drafts and expenses only for their permitted sites.
- With a photo attached, the photo step shows a notice about future OCR («در نسخه آینده، موتور هوشمند...»). No extraction runs in code.
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).
- Searchable picker sheets (`EntityPickerSheet`): do not auto-focus the search input on touch devices (`(pointer: coarse)`), keeping desktop autofocus intact; keep the opened sheet height (at most `85dvh`), fit `visualViewport` above the on-screen keyboard with search pinned at the top and the list scrolling inside, and show a one-tap «پاک کردن جستجو» button when no results match.

## Acceptance
- Given step 2 with amount 500000 and a category, paid empty, when the owner taps «ثبت» at 390, then the success screen «خرید جا گرفت و ذخیره شد!» shows and the list refreshes.
- Given paid 300000 and no account at 768, then «ثبت» is disabled and the account field shows «برای ثبت پرداخت، اول حساب رو انتخاب کن.».
- Given paid above amount at 390, then the paid field shows «مبلغ پرداختی از مبلغ خرید بیشتر است.» and «ثبت» is disabled.
- Given «تسویه کامل» is checked with amount 800000 at 1440, when the amount changes to 900000, then paid reads 900000.
- Given a 12 MB photo at 390, when the owner chooses it, then «فایل از ۱۰ مگابایت بزرگتره؛ ...» shows and no photo attaches.
- Given an amount typed and the page reloaded at 768, when the owner reopens the wizard, then the amount and the step are restored.
- Given the server answers a plan limit on submit at 390, then «به سقف طرح رسیده.» shows with a retry button and the values stay.
- Given a searchable picker sheet (`EntityPickerSheet`) on a touch device (`(pointer: coarse)`) at 390, when it opens, then the search input is not auto-focused, search stays pinned at the top, typing or clearing does not collapse the sheet height, and no-results shows a one-tap «پاک کردن جستجو» action.

## Screens
- `/finance/expenses?action=expense` at 390, 768, 1440 (photo step; details step; success)
- Storybook: `flows-finance-expensecreate--create-expense`

## Open questions
- Closing with only notes, an account or a provider typed clears the draft with no prompt. The prompt covers only photo, amount, title and item lines. Intended?
- A draft that names an account or provider deactivated since it was saved: the picker lists active rows only, so the label is blank while the id still submits (inferred). Drop the id or keep it?
- The upload hint says «JPG، PNG، WebP یا PDF»; the code accepts only JPEG, PNG and PDF. Fix the copy or the code.
- The OCR notice promises a future feature. Keep it?
