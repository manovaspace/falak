---
id: finance/transaction-create
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance/transactions]
permissions: [finance.entries.read, finance.entries.write, finance.entries.write.own, finance.transfers.record]
entitlement: finance
status: current
---

# Create transaction (ثبت تراکنش)

## Job

Record an outgoing transaction, incoming transaction, or account transfer with its attachments and any immediate payment. Preserve unfinished work across reloads and devices.

## Entry points

- «ثبت تراکنش جدید» opens `/finance/transactions?action=transaction` from the header or the floating action below `lg`.
- `canOpenEntryCreate(can)` admits callers with entry-write permission or `finance.transfers.record`.
- `allowedCreateEntryTypes(can)` permits `out` and `in` for `finance.entries.write` or `finance.entries.write.own`. Transfer recording requires `finance.transfers.record`.
- Every caller starts at Step 1. Step 2 shows all three types and disables types the caller cannot create.

## Steps

### 1. Attachments («فاکتور»)

Keep the approved photo cards, defaults section, type sheet, and mobile upload controls from #1315 and #1317.

- Attachments are optional for transfers. For `in` and `out`, the selected category determines whether attachments are optional, required, or hidden.
- A required category shows «برای این دسته‌بندی پیوست دست‌کم یک مدرک الزامی است.». Do not describe its attachments as optional.
- The collapsible defaults section sets the attachment type and description. Each attachment inherits these values unless it has an explicit override.
- Kind and description overrides are independent. An explicit blank description stays blank. Reset removes the overrides and restores inheritance.
- Mobile offers camera capture and multi-file gallery/file selection without drag-and-drop instructions. Desktop also accepts dropped files.
- Accept JPEG, PNG, and PDF only. Compress eligible images before upload with the existing `1920px` maximum edge and JPEG quality `0.8`.
- Leave PDFs and PNGs below `1 MiB` unchanged. Keep the original image if compression does not reduce its size.
- Show one uniform card per attachment. Images have a full-width, tappable preview. PDFs have a badge, filename, size, and open-document action.
- Each card exposes the type sheet, description, inheritance/reset state, upload state, retry action, and bin action.
- The bin action names the file in its confirmation. Cancelling preserves the attachment and its metadata.
- Show capacity, including at the limit. Allow at most 20 attachments, at most 10 MiB each, with descriptions up to 500 characters.
- Queue overlapping file selections. Show processing while compression runs. Reserve capacity before processing and stop abandoned work after discard or unmount.
- Disable Continue while file processing or caption validation remains unresolved. Use «ادامه» with attachments and «ادامه بدون تصویر» without attachments.

### 2. Transaction type («نوع تراکنش»)

Show «هزینه / خرید», «درآمد / دریافت», and «جابه‌جایی» as one fixed choice set. Keep disallowed choices visible, disabled, and explained. Continue opens Step 3.

### 3. Transaction details («جزئیات تراکنش»)

Show the selected transaction type summary (`هزینه / خرید`, `درآمد / دریافت`, or `جابه‌جایی`) with a «تغییر» link back to Step 2, and the compact attachment strip above the fields. Both steps use the same preview and document actions. A preview identifies the selected file by its filename.

If the selected category requires an attachment, show an inline warning when none exists. Include an action that returns to Step 1.

Fields appear in this order when relevant to the transaction type and category:

- Transaction date and time use `WheelDateTimePicker`. Default to now in `Asia/Tehran`. «امروز» and «دیروز» preserve the selected time.
- Category opens a searchable picker and defaults to the first active category. Transfers do not require a category. When «اصلاح» (`sales_correction`) is selected, show an informational two-line hint under the category (`role="status"`, never blocks saving):
  - `in`: «فقط برای اصلاح فروش قبلی یا بازگشت کسر پلتفرم.» and «اشتباه تایپی را با «ابطال ثبت» و ثبت دوباره اصلاح کنید.»
  - `out`: «برای بازپرداخت به مشتری یا کسر پلتفرم.» and «اشتباه تایپی را با «ابطال ثبت» و ثبت دوباره اصلاح کنید.»
- Title is optional. Invoice/reference number is optional and unique per `(org_id, counterparty_party_id)` for non-void entries.
- Amount uses whole «تومان» digits.
- Account and provider pickers offer an explicit empty choice. Inline creation selects the new record. Transfers require distinct source and destination accounts.
- Paid amount is separate from the transaction amount. «تسویه کامل» follows later amount edits. Editing the paid amount clears that checkbox.
- Payment method appears when paid is positive. Choices are `cash`, `bank_transfer`, `card_on_pos`, and `other`. Derive the default from the account kind.
- A manual method choice remains manual after reload. Cheque payments remain in `PaymentSheet`.
- Payment date defaults to the transaction date until the user changes it. Preserve that manual choice after reload.
- Due date and the installment toggle appear while the transaction remains partly unpaid. An enabled installment schedule must sum to the transaction total.
- Credit-note/refund allocations can link an incoming credit or refund to open outgoing bills for the same counterparty.
- Person, period, and site fields follow the selected category. Multiple active sites expose «مرکز» as a dedicated searchable picker sheet with an organization-wide choice. When an active site is selected in the shell (`workspace/active-site-selector`) and the user can write to it, new transactions default `siteId` to that active site unless the category hides `site` or a draft is restored. Overriding `siteId` to differ from the active site shows an inline warning («ثبت برای {chosen}، در حالی که مرکز فعال شما {active} است.»).
- Notes remain separate from line descriptions.
- Outgoing item lines follow `field_toggles.item_lines`. Inventory-enabled callers with `inventory.catalog.read` can select items, supplier units, and receive allocations.
- Other callers retain free-text lines without stock controls. Preserve the existing line-total action and inventory permission rules from #1243 and #1310.

Record remains disabled while field, line, installment, or attachment validation fails. A positive paid amount requires an account and cannot exceed the transaction amount.

### Record and result

Record is the final action in Step 3, not another wizard step.

1. Freeze the current transaction snapshot and attachment manifest.
2. Flush the latest fields, metadata, uploads, and removals. Cancel the pending debounce first.
3. Stop if any required save fails. Keep the input and show a translated error with retry.
4. Post the synchronized draft with its expected revision and stable posting key.
5. Show success only after the server returns the posted result. Refresh the list and offer «بازگشت به خانه».

While posting, prevent edits, navigation, and discard from changing the frozen request. If the response is lost, retry that request before accepting edits or discard.

## States

- **Restoring:** load the author's authorized draft before permitting edits that could replace it. If any saved field (including item lines or attachments) became `hidden` on the selected category, clear those hidden values on restore and show «برخی فیلدها برای این دسته‌بندی مخفی شدند و پاک شدند.».
- **Processing:** show progress while preparing selected files. Do not mark an attachment saved because its preview exists.
- **Saving/uploading:** show the pending save and per-file upload state. Only server acknowledgement marks the current content and metadata saved.
- **Save/upload failure:** preserve fields and failed attachments. Show a translated explanation and retry action. Do not render raw exception text.
- **Preview failure:** retain the saved attachment and offer preview retry. A failed thumbnail does not prevent posting a valid transaction.
- **Document loading/failure:** show progress during authenticated PDF download. Offer retry after failure. Use the same action from the attachment card and summary strip.
- **Revision conflict:** preserve local input and stop automatic writes. Explain that another edit exists. Reload the server version only after an explicit action.
- **Submitting:** show a spinner and ignore duplicate taps. Resolve an uncertain result with the same posting key.
- **Posting refusal:** show the mapped offline, network, subscription, limit, permission, period, or validation error. Preserve the draft and its attachments.
- **Unavailable selection:** preserve a selected account, category, or provider that later becomes unavailable. Explain the invalid selection before posting.
- **Success:** replace the form with the success screen after the server confirms posting.
- **No permission:** hide the entry point without either entry-write or transfer-record permission. Recheck permissions on the server for every draft operation and post.

## Draft and attachment rules

- Use the existing `/api/v1/expenses/drafts` resource. Keep drafts on the authenticated server, never in browser storage.
- Create with a stable client draft UUID. Debounce meaningful edits by 400 ms. Preview and transient upload-state changes do not schedule another save.
- Store a typed, versioned `wizard_state` and monotonic `draft_revision`. The snapshot is authoritative for restoration.
- Preserve transaction type, exact step `0 | 1 | 2`, every form value, item lines, receive allocations, installment toggle and rows, and manual payment flags.
- Preserve attachment IDs, order, defaults, and independent overrides. Store file bytes and metadata through attachment records, never inside the snapshot.
- Incomplete wizard drafts use physical `out` placeholder rows. Their validated snapshot holds the intended `in`, `out`, or `transfer` type.
- Require the expected revision for snapshot mutations and posting. Serialize attachment changes with draft changes under the owner lock.
- Give each upload a stable client attachment UUID and immutable request fingerprint. Identical retries return the saved attachment.
- Reusing a draft, attachment, or posting ID with changed content returns `409`. A distinct attachment ID can intentionally carry identical file bytes.
- Freeze an upload's initial payload until the server resolves it. Apply later metadata edits through revision-checked changes.
- Keep removal pending while an upload is active. If removal wins, remove the resulting server attachment before synchronization succeeds.
- A late upload retry must not restore a removed attachment. Resolve uncertain commits before deleting objects.
- Posting requires the exact synchronized attachment-ID manifest. Missing, extra, or unresolved attachments prevent posting.
- Promote the same draft row in one database transaction. Preserve its attachment IDs and object keys without downloading and uploading files again.
- Record lines, receive allocations, installments, immediate payment, valuations, revisions, ledger effects, and outbox events once.
- Identical posting retries return the stored result, including concurrent retries and retries after a lost response.
- Keep drafts outside balances, reports, exports, stock positions, obligations, and payment allocation until full validation posts them.
- Keep existing bill and asset-sale draft callers compatible when `wizard_state` is absent.

## Access and lifecycle rules

- Scope every draft and attachment operation by organization and author.
- Transfer-only callers can create, list, restore, edit, attach files to, discard, and post their own transfer drafts.
- Transfer permission grants no access to ordinary transaction drafts. Authorize the intended transaction type, including each type change.
- Check both transfer account sites when selected and again at posting. Apply the same record-type and site checks to posted transfer attachment changes.
- Close an untouched, empty wizard without confirmation. Confirm discard when entered fields, lines, installments, defaults, or attachments contain work.
- Confirmed discard cancels pending processing and waits for active saves before deleting the server draft and its attachments.
- Report discard failure and retain the draft reference for retry. Do not report successful discard before the server acknowledges it.
- Do not allow discard while a posting result remains uncertain. Resolve the frozen posting request first.
- Revoke local object URLs after removal, replacement, or unmount. A late preview response must not retain an unused URL.
- Send whole Toman amounts with Latin digits. Show Persian digits on Persian pages.
- Send selected Jalali/Tehran moments as UTC ISO-8601 instants. Send due dates only when their fields apply.
- Confirm dialogs place Cancel first and the action last, as recorded on 2026-11-24 in #414.
- Searchable picker sheets retain their height and pinned search. Touch devices do not autofocus search or open the keyboard automatically.
- Do not promise future OCR. This flow does not extract data from attachments.

## Acceptance

Check the following cases at 390, 768, and 1440 px in Persian/RTL and English/LTR:

- A PDF selected first remains visible and counts toward required-attachment validation. Its document action works before and after reload.
- Mixed image/PDF cards preserve order, descriptions, defaults, and explicit overrides after reload. Explicit blank descriptions remain blank.
- Repeated default changes preserve overrides. Reset restores inheritance without affecting other attachments.
- Removing any attachment preserves the remaining metadata. Cancelling removal changes nothing. Removal during upload leaves no active server attachment.
- Overlapping selections respect the 20-file limit. Oversized or unsupported files show an error. Descriptions above 500 characters block progress.
- A failed preview can retry without losing a saved file. Preview selection stays correct between steps and after removal.
- A complete draft restores transaction type, all three possible steps, fields, lines, receive allocations, installments, and manual payment choices.
- Immediate Record after an edit flushes that edit before posting. Failed upload, metadata update, or removal prevents posting.
- Lost create, upload, update, or post responses can retry without duplicate drafts, attachments, transactions, payments, or receive effects.
- Concurrent identical posts return one result. Changed content under the same key conflicts. A stale revision preserves the local input.
- Transfer-only callers can restore and post their own transfer draft. Cross-author, cross-tenant, and unauthorized account-site operations fail.
- A required category explains disabled submission and offers return to Step 1. Optional categories and transfers permit no attachments.
- Paid amount above the total fails validation. Positive paid amount without an account explains the required account.
- «تسویه کامل» follows amount edits. An enabled installment schedule retains its rows and must match the total.
- Closing a dirty draft requires confirmation. Failed discard remains retryable. An uncertain post cannot discard a committed transaction.
- Keyboard focus, accessible names, error announcements, and 44 px touch targets work in both locales.

## Screens and verification

- Route: `/finance/transactions?action=transaction`.
- Storybook: `flows-finance-transactioncreate--create-transaction` and attachment failure, restore, transfer, PDF, and required-attachment variants.
- Capture all three steps, processing, save failure, revision conflict, and success at 390, 768, and 1440 px.
- Run `bun run ui:gallery -- --storybook --story-prefix flows-finance-transactioncreate --widths 390,768,1440`.
- Test server replay, revisions, authorization, and financial effects against disposable PostgreSQL databases and test object storage.

## Source

Owner-approved attachment reliability plan, 2026-12-12, manovaspace/falak#1320. This plan extends #1317 and supersedes its in-memory entry-ID retry mechanism.

## Open questions

None for this repair. Storage normalization and organization quotas remain in #1313.
