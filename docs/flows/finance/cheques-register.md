---
id: finance/cheques-register
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/cheques]
permissions: [finance.cheques.read, finance.cheques.write, finance.cheques.settle, finance.cheques.cancel, finance.cheque_books.manage, finance.accounts.read, parties.read, discrepancies.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Cheque register (چک‌ها)

> M4 flow spec and layout draft (#608, slices 1 to 4 of #456). Nothing here is owner-approved. Copy keys use the `cheques.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m4-layouts/cheques-register.md](../../ui/m4-layouts/cheques-register.md). Design and API source: [ADR-086](../../decisions/086-cheques.md), [money model section 18](../../design/2026-11-26-money-domain-model.md#18-cheques-چک), `apps/api/openapi/openapi.yaml`.

## Job
See every payment cheque I issued or received, find the one I need by its due date, money account or status, and open it to see its details, Sayad steps, attachments and history.

## Entry points
- `/finance` tile «چک‌ها» (see [finance/cheque-calendar-and-reminders](cheque-calendar-and-reminders.md) for the home strip).
- Finance module navigation section «چک‌ها» (new `cheques` section in `apps/web/src/modules/finance/manifest.ts`, permission `finance.cheques.read`).
- `/finance/cheques?open=<id>` opens the cheque sheet directly (deep link from the calendar, reminders, discrepancies and payment rows).
- `/finance/cheques?book=<id>` lists the cheques of one book (link from the book sheet).

## Steps
1. **Browse (`/finance/cheques`).** A switch at the top chooses **پرداختنی** (`direction=issued`) or **دریافتنی** (`direction=received`). Default: issued. The list is `AppListPage` with `AdaptiveEntityTable` and calls `GET /api/v1/cheques`.
2. **Filter.** `FilterSheet` holds: status (one value from the status list for the chosen direction), money account (`money_account_id`, permitted accounts only), sort, due date range (`due_from`, `due_to`, Jalali `OptionalWheelDatePicker`), and «نمایش برگ‌های خام» (`?show_blank=1`, issued view only when `status` is not `drafted` and no `?book=` filter is active). Active filters show as removable chips. Tab and filter state stay synced with the URL (`?direction=received` pushes history; other filters replace history).
3. **Row.** Counterparty (`payee_party_name` for issued, `drawer_party_name` for received; `—` when empty), amount with currency, Jalali due date (`due_date`), status `ToneBadge`. Sorting is not offered (see API gaps).
4. **Open the cheque sheet.** A `full` `ResponsiveSheet` loads `GET /api/v1/cheques/{id}` and `GET /api/v1/cheques/{id}/events`. Sections, top to bottom:
   - **Header:** serial, counterparty, status badge, due date.
   - **Facts:** direction, serial, bank code and branch, cheque book (link to the book sheet), money account, amount, currency, issue date, due date, note, `replaces_cheque_id` and replacement links.
   - **Sayad:** `sayad_id` (16 digits, `ltr` DataValue), and two ticks: «ثبت در صیاد» (`sayad_registered_at`) and «تایید در صیاد» (`sayad_confirmed_at`). Ticks are read-only; the transitions set them.
   - **Bounce block** (only when `bounced`): `bounce_reason`, `bounced_on`, certificate attachment link, `follow_up_note`, `follow_up_on`, bank fee entry link, discrepancy link (`discrepancy_id`, only with `discrepancies.read`).
   - **Attachments:** list of `attachments` (kind, caption, file name, size). Download opens `/file`. Add, edit caption or kind, and remove are offered only with `finance.cheques.write` or `finance.cheques.settle`.
   - **Timeline:** `events` in time order: kind, `occurred_at` in Tehran, actor name, status change `from_status` → `to_status`, amount and note when present.
   - **Footer:** only the actions the status allows (see [finance/cheque-payments-and-transitions](cheque-payments-and-transitions.md) for the table). Primary action last.
5. **Create a received cheque.** `addAction` «ثبت چک دریافتی» opens a `full` sheet with the form in the Rules section. It posts `POST /api/v1/cheques` with `direction: received`. On success the sheet switches to the new cheque's detail.

## States
- **Loading:** rows as `Skeleton`, delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash). The sheet shows form skeletons until detail and events resolve.
- **Empty:** no cheques in scope renders `EmptyState` (`cheques.emptyIssued` or `cheques.emptyReceived`) with the create action when `finance.cheques.write` is held. Filters with no match render `cheques.noMatch` with `common.clearFilters`.
- **Error:** list or detail failure renders `InlineLoadError` with `common.retry`. A 403 renders the `NotAllowed` state. A 404 on a deep link renders `cheques.notFound` and a link back to the list.
- **Saving:** submit disables the footer and keeps typed values.

## Rules
- **Direction and status.** Issued statuses: drafted, registered, delivered, cleared, bounced, cancelled, returned. Received statuses: received, confirmed, deposited, cleared, bounced, transferred, returned. The filter lists only the statuses of the chosen direction.
- **Site scope.** The API scopes the list and detail by the money account's site. The UI never adds its own site filter for this register.
- **Create received cheque fields.**

  | Field | Copy key | API | UI rule |
  | --- | --- | --- | --- |
  | Serial | `cheques.serial` | `serial` required, max 64 | Required |
  | Bank code | `cheques.bankCode` | `bank_code` required, max 32 | Required |
  | Branch | `cheques.branch` | `branch` optional, max 120 | Optional |
  | Sayad ID | `cheques.sayadId` | `sayad_id` optional, 16 digits, unique per organization | Optional; 16 digits checked on input; `cheque_duplicate_sayad_id` shown inline |
  | Drawer (customer) | `cheques.drawer` | `drawer_party_id` optional | Recommended required; picker from `parties.read` |
  | Deposit account | `cheques.depositAccount` | `money_account_id` optional | Recommended required; `finance.accounts.read` |
  | Amount | `cheques.amount` | `amount_minor_units` required, minimum 1 | Required; `AmountInput` |
  | Issue date | `cheques.issueDate` | `issue_date` required | Required; Jalali `WheelDatePicker` |
  | Due date | `cheques.dueDate` | `due_date` required | Required; not before issue date (`cheque_invalid_dates`) |
  | Note | `cheques.note` | `note` optional, max 2000 | Optional |

- **No status is edited directly.** The sheet never offers a status control.
- **Money is not moved here.** Creating a received cheque does not record the receipt payment; the payment is recorded from the payment sheet (see the payments flow).
- **Copy.** Persian is default. Persian digits on `fa` through `DataValue`; Sayad ID and serial are shown left to right.

## API gaps
- **Closed by `#1240` and `#1446` Phase 2:** `sort` (`due_asc`, `due_desc`, `amount_desc`, `amount_asc`, `newest`, `oldest`), `q` search, and multi-status `status` are live and wired in `ChequesRegisterPage` / `ChequeFilters`.
- **Closed by `#1231` and `#1446` Phase 2:** Attachment kinds (`front_photo`, `back_photo`, `sayad_screenshot`, `non_payment_certificate`, `other`) are implemented, with upload and delete in `ChequeDetailSections`.
- **Closed by `#1446` Phase 2:** `PATCH /api/v1/cheques/{id}` edits `drafted` (cheque-book leaf) and `received` cheques not yet linked to a payment via `ChequeEditDialog`; `PaymentChequePicker` links blank (`amount_minor_units === 0`) leaves directly to edit.
- **Closed by M4:** `allowed_actions` is returned on `Cheque` and drives `ChequeActionFooter`.
- **Cheque has no link to its payment.** The picker for "unpaid" leaves cannot tell whether a cheque already has an active payment (`cheque_already_linked_to_payment` is only known after a failed submit).
- **Amount unit.** `amount_minor_units` is an integer; the sheet converts the toman entry the same way the payment sheet does (`toman * 10`).

## Acceptance
- Given the owner, when I open `/finance/cheques`, then the issued tab is selected and each row shows counterparty, Persian-digit amount, Jalali due date and status.
- Given a received cheque with status `confirmed`, when I open its sheet, then the footer offers «واگذاری به بانک», «انتقال» and «عودت» and no issued-only action.
- Given a due date before the issue date, when I submit the create sheet, then submit is blocked and the due-date error shows before any request.
- Given a Sayad ID with 15 digits, when I type it, then the field shows an inline error and no request is sent.
- Given a cashier, when I open `/finance/cheques`, then the page shows the `NotAllowed` state and the nav section is hidden.
- Given an accountant, when I open a cheque, then every action is hidden and the attachments are download-only.

## Screens
- `/finance/cheques` at 390, 768, 1440 (layout: [m4-layouts/cheques-register](../../ui/m4-layouts/cheques-register.md))
- Storybook: `none yet`

## Open questions
- Default direction tab: issued (proposed) or received?
- Default status filter: all statuses (proposed) or an "open" preset (needs the multi-status gap closed)?
- Should the create-received sheet also offer «ثبت پرداخت همین چک» (one step: cheque plus receipt payment)? Recommended default: no, keep two steps so each action has one API call.
- Should issued cheques be created outside a book (`POST /api/v1/cheques` with `direction: issued`) from this page? Recommended default: no in v1; issued cheques come from books.
