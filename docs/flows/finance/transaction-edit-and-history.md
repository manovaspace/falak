---
id: finance/transaction-edit-and-history
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/transactions]
permissions: [finance.entries.read, finance.entries.write, finance.entries.void, finance.history.read, finance.history.restore]
entitlement: finance
status: current
---

# Transaction detail, edit, history and restore (جزئیات، ویرایش، تاریخچه)

## Job
Fix a wrong field on a purchase, and see or restore an earlier version of it.

## Entry points
- Tap a row on `/finance/transactions`. The detail sheet «جزئیات تراکنش» (Transaction Details) opens full screen.
- Pen icon «ویرایش» (Edit) in the sheet header on the detail view. Needs `finance.entries.write` and `finance.entries.read`.
- History icon «تاریخچه» (History) in the sheet header on the detail view. Needs `finance.history.read`.
- Tap an older version in the history to open «نسخه {n}» (Version {n}).

## Steps
1. Edit: tap the pen. The edit view «ویرایش خرید» shows a skeleton until the fresh detail loads, because the form needs its version. Then the form shows the fields: title, amount, category, purchase date and time (`WheelDateTimePicker`), due date (`OptionalWheelDatePicker`), account, provider, optional site (only when the organization has more than one active site), and notes.
2. Change fields. «ذخیره» (Save) stays disabled until a field changes. With an inline error it stays enabled, but a tap does nothing and the error stays on its field (the submit handler returns early). «انصراف» (Cancel) returns to the detail.
3. Save sends only the changed fields, with the version the form started from. On success the view returns to the detail with «تغییرات ذخیره شد.» (Changes saved).
4. History: tap the history icon. The view «تاریخچه نسخه‌ها» (Version history) lists revisions 20 at a time. Each row shows the action, the version, the actor and the date and time. The current version is marked «نسخه فعلی» (Current version) and is not tappable.
5. Tap an older version to open its read-only snapshot.
6. Restore (only `finance.history.restore`, and not on the current version): tap «بازگردانی این نسخه» (Restore this version). Confirm «بازگردانی نسخه {n}؟» with «بازگردانی» (Restore). On success the detail shows «نسخه {n} بازگردانی شد.».

## States
- **Edit loading:** a skeleton of the form and footer, held for a minimum time.
- **Edit detail error:** «خریدها نیومدن! یه دفه دیگه امتحان کنین.» with retry.
- **Edit validation (inline, per field):**
  - title above 200 characters: «عنوان نمی‌تواند بیشتر از ۲۰۰ نویسه باشد.»
  - amount not above zero: «مبلغ باید بیشتر از صفر باشد.»
  - amount below paid: «مبلغ نمی‌تواند کمتر از مبلغ پرداخت‌شده باشد.»
  - no category: «یک دسته انتخاب کنید.»
  - no purchase date: «تاریخ خرید را وارد کنید.»
  - paid above zero and no account: «برای ثبت پرداخت، اول حساب رو انتخاب کن.»
  - notes above 10,000 characters: «یادداشت نمی‌تواند بیشتر از ۱۰۰۰۰ نویسه باشد.»
- **Saving:** «در حال ذخیره…» (Saving…).
- **Conflict (409):** «این خرید همین حالا تغییر کرده است. مقادیر تازه بارگذاری شد؛ تغییرات خود را دوباره اعمال کنید.» The form reloads from the fresh transaction.
- **History loading:** a skeleton.
- **History empty:** «هنوز تغییری ثبت نشده است.»
- **History error:** «تاریخچه بارگذاری نشد.» with retry. «نمایش موارد بیشتر» (Show more) loads the next 20.
- **Version not found / not loaded / no snapshot:** «این نسخه پیدا نشد.», «این نسخه بارگذاری نشد.», or «این نسخه جزئیات ذخیره‌شده‌ای ندارد.»
- **Restore conflict:** the same conflict copy appears in the version view.
- **No permission:** no pen without `finance.entries.write`; no history icon without `finance.history.read`; no restore button without `finance.history.restore`.

## Rules
- An edit carries `expected_version`. A stale version gets 409 `expense_version_conflict`, and the form reloads from the fresh transaction (`apps/web/src/lib/transaction-edit/`).
- Clearing an optional field sends null: title, due date, account, provider, site, notes.
- Moving an transaction between sites (or between a site and organization-wide) requires `finance.entries.write` on both source and target scopes; single-site organizations see no site field in detail or edit views.
- Amount cannot go below the amount already paid. Account is required once paid is above zero. The account cannot be cleared after a payment («بعد از ثبت پرداخت، حساب رو نمی‌شه خالی کرد.»).
- When «اصلاح» (`sales_correction`) is selected on an `in` or `out` entry, show the same informational two-line hint under the category (`role="status"`, never blocks saving): «فقط برای اصلاح فروش قبلی یا بازگشت کسر پلتفرم.» (`in`) or «برای بازپرداخت به مشتری یا کسر پلتفرم.» (`out`), followed by «اشتباه تایپی را با «ابطال ثبت» و ثبت دوباره اصلاح کنید.».
- The category picker offers active categories plus the transaction's current one. The account and provider pickers offer active rows plus the current one if it is inactive.
- The pen shows from the first frame, decided by the permission only, not by whether the detail loaded (`transaction-edit-gate.ts`).
- Every edit, payment, void and restore appends a history revision. Actions: created, edited, restored, payment recorded, payment voided, voided.
- Restore is one way. It appends a new revision that copies an older version. It never rewrites or deletes a revision. Restore is not offered for the current version.
- Restore does not change payments. The copy says so («پرداخت‌ها تغییر نمی‌کنند»). The handbook says the file and uploader are not restored too (inferred: server restore code not read).
- Purchase moment is picked in `Asia/Tehran` (Jalali date and 24-hour time via `WheelDateTimePicker`) and sent as a UTC ISO-8601 instant. Due date stays a calendar date (`OptionalWheelDatePicker`). Timestamps show in `Asia/Tehran`.
- After an edit or a restore, the detail shows the saved notice.
- Tapping an account card («حساب», «از حساب», or «به حساب») or the provider card («تامین‌کننده») in the detail view opens that account's or provider's detail sheet on top of the transaction detail sheet; closing the stacked sheet returns to the same transaction detail, still open.
- Detail metadata fields and transfer summary accounts each render as a full-width row with full, wrapping values (no truncation or multi-column grid).

## Acceptance
- Given an transaction at version 3 at 390, when the owner taps the pen, changes the title and taps «ذخیره», then the detail shows «تغییرات ذخیره شد.» and a new edited revision appears in history.
- Given the amount is set below the paid amount at 768, then «مبلغ نمی‌تواند کمتر از مبلغ پرداخت‌شده باشد.» shows, and tapping «ذخیره» saves nothing.
- Given another user changed the transaction first, when the owner saves at 390, then «این خرید همین حالا تغییر کرده است...» shows and the form shows the fresh values.
- Given version 2 of 4 at 1440 and the `finance.history.restore` permission, when the owner taps «بازگردانی این نسخه» and confirms, then the detail shows «نسخه ۲ بازگردانی شد.» and history gains a restored revision.
- Given the current version in history at 390, then its row shows «نسخه فعلی» and does not open anything.
- Given more than 20 revisions at 390, then «نمایش موارد بیشتر» shows and loads the next 20.
- Given an account with `finance.history.read` but without `finance.history.restore` at 390, then no restore button shows in any version view.
- Given a transaction's detail sheet is open at 390, 768, or 1440, when the user taps an account card («حساب», «از حساب», or «به حساب») or the provider card («تامین‌کننده»), then the corresponding detail sheet opens on top, and closing it returns to the same transaction detail, still open.

## Screens
- `/finance/transactions` with the detail sheet, at 390, 768, 1440
- Edit view, history view, version view, at 390 and 1440
- Storybook: `components-transactiondetaildialog--partial-transaction`, `components-transactiondetaildialog--read-only`

## Open questions
- The design note (2026-11-15) describes a header overflow menu. The code shows two icon buttons: pen and history. Code wins here; confirm.
- The restore copy and the handbook both say payments, file and uploader are not restored. The server was not read for this flow. Verify before the spec is final.
