---
id: finance/cheque-books
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/cheques/books]
permissions: [finance.cheques.read, finance.cheque_books.manage, finance.accounts.read]
entitlement: finance
status: "draft, pending owner approval"
---

# Cheque books (دسته چک)

> M4 flow spec and layout draft (#608, slice 2 of #456). Nothing here is owner-approved. Copy keys use the `chequeBooks.*` prefix. Layout: [docs/ui/m4-layouts/cheque-books.md](../../ui/m4-layouts/cheque-books.md). Source: [money model section 18.2](../../design/2026-11-26-money-domain-model.md#182-entities), [ADR-086](../../decisions/086-cheques.md), `apps/api/openapi/openapi.yaml` (`/api/v1/cheque-books`).

## Job
Register the cheque book my bank gave us, see its leaves and their status, and close a book when it is finished or lost.

## Entry points
- Finance module navigation section «دسته چک» (`/finance/cheques/books`, permission `finance.cheques.read`).
- Link «دسته‌های چک» on the cheque register page.
- `/finance/cheques/books?open=<id>` opens a book sheet directly.

## Steps
1. **Browse (`/finance/cheques/books`).** `AppListPage` with `AdaptiveEntityTable` lists books from `GET /api/v1/cheque-books`. Row: bank code, series, serial range (`first_serial`–`last_serial`), leaf count, money account, status badge.
2. **Filter.** `FilterSheet`: money account (`money_account_id`), status (`active`, `finished`, `cancelled`).
3. **Create a book.** `addAction` «ثبت دسته چک» opens a `full` sheet (Rules, field table). Posts `POST /api/v1/cheque-books`. The API creates one drafted issued leaf per serial. On success the sheet switches to the book detail.
4. **Open a book sheet.** Loads `GET /api/v1/cheque-books/{id}`, which includes `leaves`. Shows book facts, a counts line (drafted, registered, delivered, cleared, bounced, cancelled, returned, computed from `leaves`), and the leaves as a `RowList`. Each leaf row shows serial, status, due date, counterparty and amount. Tapping a leaf opens the cheque sheet in the register.
5. **Finish or cancel.** Footer actions «پایان دسته» and «ابطال دسته», each with an `AlertDialog` (cancel first, confirm last). Both post with `expected_version` and an optional note. The dialog names the number of leaves that stay unchanged.

## States
- **Loading:** list skeleton. The sheet shows leaf skeletons until `leaves` resolves.
- **Empty:** no books in scope renders `EmptyState` (`chequeBooks.empty`) with the create action when `finance.cheque_books.manage` is held. No match renders `chequeBooks.noMatch`.
- **Error:** `InlineLoadError` with `common.retry`. A book already finished or cancelled shows the read-only state with `chequeBooks.closedNotice`.
- **Conflict:** `version_conflict` (409) shows an inline `Alert` with a reload action; typed input is kept.

## Rules
- **Create book fields.**

  | Field | Copy key | API | UI rule |
  | --- | --- | --- | --- |
  | Money account | `chequeBooks.account` | `money_account_id` required | Required; active accounts only (`account_unavailable` otherwise) |
  | Bank code | `chequeBooks.bankCode` | `bank_code` optional, max 32 | Pre-filled from the account; required when the account has none (`ErrChequeBookBankCodeRequired`) |
  | Series | `chequeBooks.series` | `series` required, max 64 | Required |
  | First serial | `chequeBooks.firstSerial` | `first_serial` required, integer, at least 1 | Required; digits as input |
  | Leaf count | `chequeBooks.leafCount` | `leaf_count` required, 1 to 1000 | Required; the sheet shows the resulting last serial |
  | Received on | `chequeBooks.receivedOn` | `received_on` optional date | Defaults to today (Tehran) |
  | Branch | `chequeBooks.branch` | `branch` optional, max 120 | Optional |
  | Note | `chequeBooks.note` | `note` optional, max 2000 | Optional |

- **Overlap.** An overlapping serial range for the same bank and series returns `cheque_book_serial_overlap` (409); show it inline on the serial fields.
- **Closed books take no leaves.** A finished or cancelled book accepts no new leaves; existing cheques are unaffected (ADR-086). The book sheet never offers a leaf-add action.
- **Finish and cancel are different.** Finish means the book is used up. Cancel means the book was lost or voided. Both leave every leaf unchanged; a lost leaf is cancelled from its own cheque sheet with a reason.
- **Permission.** `finance.cheque_books.manage` for create, finish and cancel. Read needs `finance.cheques.read`. The API scopes by the account's site.
- **Copy.** Serial numbers are shown left to right with Persian digits on `fa` through `DataValue`.

## API gaps
- **Leaves are not paged.** `GET /api/v1/cheque-books/{id}` returns every leaf in `leaves` (up to 1000). The sheet needs a leaf-page endpoint or a `leaves` page parameter for large books.
- **No leaf counts by status.** The counts line is computed in the UI from `leaves`, so it is wrong when leaves are paged later.
- **No `allowed_actions` on the book.** Finish and cancel are shown from the `status` value only; the rule (`active` only) is mirrored in the UI.
- **No cancel-reason field on the book.** `ChequeBookCloseInput` accepts `reason` and `note`, but the book itself stores only `note`; confirm where a cancel reason is kept.

## Acceptance
- Given an active book with 40 leaves, when I open its sheet, then the leaves list shows 40 rows with status and the counts line matches.
- Given a serial range that overlaps an existing book, when I submit, then the serial fields show `cheque_book_serial_overlap` and no book is created.
- Given a finished book, when I open its sheet, then the finish and cancel actions are hidden and `chequeBooks.closedNotice` shows.
- Given a site manager of site A, when I open a book for site B, then the book is not listed.
- Given an accountant, when I open a book, then create, finish and cancel are hidden.

## Screens
- `/finance/cheques/books` at 390, 768, 1440 (layout: [m4-layouts/cheque-books](../../ui/m4-layouts/cheque-books.md))
- Storybook: `none yet`

## Open questions
- Who may cancel a book: the same `finance.cheque_books.manage` holders (proposed), or owner only?
- Should a book sheet show each leaf's payment link (needs the cheque-to-payment gap closed)? Recommended default: no in v1.
- Should a leaf be printable from the book (out of scope per ADR-086; recommended default: no)?
