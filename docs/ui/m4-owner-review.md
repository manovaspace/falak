---
title: M4 owner review — cheque flow specs and layout drafts
description: Approval checklist and open owner questions for the five M4 cheque screens (#608).
---

# M4 owner review

Five M4 flow specs and layouts for the cheque feature (#456, ADR-086).

**Status:** approved on 2026-12-08. The owner accepted the recommended default for questions 1 to 15, approved all five layouts, and accepted the recommended fixes for the three named API gaps. See [decisions.md](decisions.md#2026-12-08--m4-layouts-approved-and-defaults-taken).

## What the owner must approve (one line per screen)

1. **Cheque register** ([`finance/cheques-register`](../flows/finance/cheques-register.md), layout [`m4-layouts/cheques-register`](m4-layouts/cheques-register.md)): Approve `/finance/cheques` as a list with an issued and received switch, the row fields, the full sheet with Sayad ticks, attachments and timeline, and the create-received sheet.
2. **Cheque books** ([`finance/cheque-books`](../flows/finance/cheque-books.md), layout [`m4-layouts/cheque-books`](m4-layouts/cheque-books.md)): Approve `/finance/cheques/books` with the create-book sheet and the book sheet that lists its leaves with status.
3. **Pay by cheque and transitions** ([`finance/cheque-payments-and-transitions`](../flows/finance/cheque-payments-and-transitions.md), layout [`m4-layouts/cheque-payments-and-transitions`](m4-layouts/cheque-payments-and-transitions.md)): Approve method «چک» in the payment sheet with a leaf or received-cheque picker, the per-status action table, the minimal fields per transition, bounce fields, replacement and the owner-only reverse action.
4. **Guarantee cheques** ([`finance/guarantees`](../flows/finance/guarantees.md), layout [`m4-layouts/guarantees`](m4-layouts/guarantees.md)): Approve `/finance/cheques/guarantees` with the create sheet, the detail sheet, and return and enforce each behind a confirmation dialog.
5. **Cheque calendar and reminders** ([`finance/cheque-calendar-and-reminders`](../flows/finance/cheque-calendar-and-reminders.md), layout [`m4-layouts/cheque-calendar-and-reminders`](m4-layouts/cheque-calendar-and-reminders.md)): Approve `/finance/cheques/calendar` as a date-grouped row list at all widths with the running balance per day, and the reminder strip on `/finance` that hides zero rows.

## Open questions, each with the recommended default

| # | Screen | Question | Recommended default |
| --- | --- | --- | --- |
| 1 | Register | Default direction tab: issued or received? | Issued |
| 2 | Register | Default status filter: all, or an "open" preset? (needs a multi-status API filter) | All statuses |
| 3 | Register | Offer «ثبت پرداخت همین چک» in the create-received sheet (one step)? | No; two steps |
| 4 | Register | Create issued cheques outside a book from this page? | No in v1 |
| 5 | Books | Who may cancel a book: the book managers, or the owner only? | Book managers |
| 6 | Transitions | Transfer and the supplier payment as one action, or two steps? | Two steps until the API gap is decided |
| 7 | Transitions | Bounce: certificate required when a bank reason is given? | Optional, as the design says |
| 8 | Transitions | Bank fee: default category with a read-only name, or a picker? | Default category, read-only name |
| 9 | Transitions | Show the owner reverse-bounce action to the Developer role? | No; API allows only the owner role |
| 10 | Guarantees | Should enforce create an entry, or stay status-only? | Status only in v1; copy says no payment |
| 11 | Guarantees | Direction default for a new guarantee? | Ask, no default |
| 12 | Guarantees | Reason labels exactly as the design: rent deposit, employment, contract? | Yes |
| 13 | Calendar | Default calendar range: 30 days, or the current Tehran month? | 30 days |
| 14 | Calendar | Keep the "delivered, not registered in Sayad" reminder, or flag "not confirmed" instead? | Keep the design wording; the row stays hidden when zero |
| 15 | Calendar | Reminder strip for every role with `finance.cheques.read`, or owner and admin only? | Every role with the permission, scoped to their sites |

## API gaps to decide before implementation

These are listed in full in each flow spec under `## API gaps`. The ones that change the design:

- **Transaction payments cannot link a cheque.** `POST /api/v1/expenses/{id}/payments` has no `cheque_id`; cheque payments need `POST /api/v1/payments`. Recommended: add an optional `cheque_id` to the transaction payment request.
- **No `allowed_actions` on cheques or guarantees.** Footers mirror the state machine and can drift. Recommended: add the field as `FinancePayment` already has.
- **Owner-only reverse bounce has no permission key.** Recommended: an `allowed_actions` entry or a dedicated key.
- **Transfer records no supplier payment.** The payment is a separate request, and the API accepts it only once the cheque is `transferred`.
- **Attachment kinds do not cover the front and back photos or the Sayad screenshot** (only `receipt`, `other`, `non_payment_certificate`).
- **No sort, no free-text search, no multi-status filter** on `GET /api/v1/cheques`.
- **Enforce a guarantee moves no money** in the API.

## Notes for the reviewer

- The register list follows `components/page/AppListPage.tsx`. The brief named `ListPage.tsx`; that file does not exist in the repo.
- Persian copy is proposed in each layout's Copy table. Empty and error lines follow the repo's light, plain Persian tone; the owner should confirm the wording.
- Nothing has been built. Gallery and Storybook screens are `none yet`.
