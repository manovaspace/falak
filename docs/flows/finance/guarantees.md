---
id: finance/guarantees
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/cheques/guarantees]
permissions: [finance.guarantees.manage, parties.read, finance.accounts.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Guarantee cheques (چک‌های ضمانت)

> M4 flow spec and layout draft (#608, slice 5 of #456). Nothing here is owner-approved. Copy keys use the `guarantees.*` prefix. Layout: [docs/ui/m4-layouts/guarantees.md](../../ui/m4-layouts/guarantees.md). Source: [money model section 18.3 and 18.8](../../design/2026-11-26-money-domain-model.md#183-how-a-cheque-relates-to-payments-and-obligations), [ADR-086](../../decisions/086-cheques.md), `apps/api/openapi/openapi.yaml` (`/api/v1/guarantees`).

## Job
Keep a register of cheques given or taken as security (rent deposit, employment, contract), see which are still held and which are past their expected return date, and mark each one returned or enforced.

## Entry points
- Finance module navigation section «چک‌های ضمانت» (`/finance/cheques/guarantees`, permission `finance.guarantees.manage`).
- Finance home reminder row «ضمانت‌های گذشته از موعد» (see [finance/cheque-calendar-and-reminders](cheque-calendar-and-reminders.md)).
- `/finance/cheques/guarantees?open=<id>` opens the detail sheet.

## Steps
1. **Browse (`/finance/cheques/guarantees`).** `AppListPage` with `AdaptiveEntityTable` lists guarantees from `GET /api/v1/guarantees`. Row: party name, reason label, direction label, amount, expected return date (Jalali), status badge, and an overdue marker when `is_overdue` is true.
2. **Filter.** `FilterSheet`: reason (`rent_deposit`, `employment`, `contract`), direction (`issued`, `received`), status (`held`, `returned`, `enforced`), overdue only (`overdue=true`), party (`party_id`).
3. **Create.** `addAction` «ثبت چک ضمانت» opens a `full` sheet (field table in Rules). Posts `POST /api/v1/guarantees`.
4. **Detail sheet.** Loads `GET /api/v1/guarantees/{id}`, which includes `events`. Sections: header (party, reason, amount, status, overdue marker), facts (direction, serial, bank, branch, Sayad ID, issue and due dates, expected return date, money account, site, note), timeline (`events`: kind, `occurred_at`, actor, status change, note), footer actions.
5. **Return or enforce.** Footer «عودت چک ضمانت» (return) and «اجرای ضمانت» (enforce), each only while the status is `held`. Each opens a confirmation `AlertDialog` (cancel first, confirm last) that names the party, the amount and what the status becomes. Reason is optional and sent when filled. Posts `POST /api/v1/guarantees/{id}/transitions` with `kind` and `expected_version`.

## States
- **Loading:** list skeleton; the detail sheet shows field skeletons until `events` resolves.
- **Empty:** no guarantees in scope renders `EmptyState` (`guarantees.empty`) with the create action. No match renders `guarantees.noMatch`.
- **Error:** `InlineLoadError` with `common.retry`. `guarantee_not_found` (404) on a deep link shows `guarantees.notFound`.
- **Conflict:** `version_conflict` (409) or `guarantee_invalid_status` (409, already returned or enforced) reloads the record and shows `guarantees.stateChanged`.
- **Permission:** without `finance.guarantees.manage` the page shows `NotAllowed`; the nav section is hidden.
- **Saving:** dialog confirm disabled while the request runs; closing is refused in flight.

## Rules
- **Create fields.**

  | Field | Copy key | API | UI rule |
  | --- | --- | --- | --- |
  | Party | `guarantees.party` | `party_id` required | Required; `parties.read` picker |
  | Direction | `guarantees.direction` | `direction` required (`issued`, `received`) | Required; default `received` (taken as security) |
  | Reason | `guarantees.reason` | `reason` required (`rent_deposit`, `employment`, `contract`) | Required |
  | Expected return date | `guarantees.expectedReturn` | `expected_return_on` required | Required; Jalali picker |
  | Serial | `guarantees.serial` | `serial` required, max 64 | Required |
  | Bank code | `guarantees.bankCode` | `bank_code` required, max 32 | Required |
  | Branch | `guarantees.branch` | `branch` optional, max 120 | Optional |
  | Sayad ID | `guarantees.sayadId` | `sayad_id` optional, 16 digits, unique per organization | Optional; 16 digits checked on input |
  | Amount | `guarantees.amount` | `amount_minor_units` required, minimum 1 | Required; `AmountInput` |
  | Issue and due dates | `guarantees.issueDate`, `guarantees.dueDate` | optional dates | Optional; due date not before issue date |
  | Money account, site, cheque book | `guarantees.account`, `guarantees.site`, `guarantees.book` | optional | Optional; site defaults to the account's site |
  | Note | `guarantees.note` | optional, max 2000 | Optional |

- **Not a payment while held.** A held guarantee creates no payment, allocation or ledger posting. The create and detail copy say so once, under the amount.
- **Return and enforce.** Both are status changes from `held` only. `return` has no money effect. `enforce` posts a real `in` (received) or `out` (issued) entry, immediate payment, and ledger repost (`store_guarantees.go`, #1239), requiring `money_account_id` (pre-filled from the guarantee when set, or chosen in the enforce dialog). The confirmation copy states this money effect accurately.
- **Reason on transitions.** Optional for both (`reason` up to 1000 characters).
- **Overdue.** `is_overdue` is true when `expected_return_on` is before today in Tehran. The filter `overdue=true` uses the same rule.
- **Permission and scope.** `finance.guarantees.manage` for every action; the API checks the site on each request. Nothing is shown to cashier, supervisor or staff.
- **Copy.** Persian default. Reason labels: «اجاره» (rent deposit), «کارکنان» (employment), «قرارداد» (contract) — natural short labels, to be confirmed by the owner.

## API gaps
- **No `allowed_actions` on `Guarantee`.** The footer uses `status === "held"`; the rule is mirrored from the API.
- **No overdue count without a list call.** The reminder strip needs the count; `GET /api/v1/cheques/reminders` returns `overdue_guarantees` only when the caller holds the permission and then as full records. A count field would be lighter.
- **Enforce money effect implemented (#1239).** `store_guarantees.go` posts a real `in`/`out` entry and immediate payment on `enforce`, requiring `money_account_id` (optional `category_id`). `apps/api/openapi/openapi.yaml` still needs `money_account_id` and `category_id` added to `GuaranteeTransitionInput`.
- **Party picker needs `parties.read`.** The guarantee party is a party record; the list shows `party_name` only, so filtering by party needs a party search that the list endpoint does not expose beyond `party_id`.

## Acceptance
- Given a held guarantee whose expected return date is yesterday in Tehran, when I open the list with the overdue filter, then the row appears with the overdue marker.
- Given a held guarantee, when I tap return and confirm, then the status becomes `returned` after reload and the dialog said no payment is recorded.
- Given an enforced guarantee, when I open its sheet, then no transition action is shown.
- Given the create sheet with a due date before the issue date, when I submit, then the due date field shows the error and nothing is sent.
- Given a user without `finance.guarantees.manage`, when I open `/finance/cheques/guarantees`, then the `NotAllowed` state shows.

## Screens
- `/finance/cheques/guarantees` at 390, 768, 1440 (layout: [m4-layouts/guarantees](../../ui/m4-layouts/guarantees.md))
- Storybook: `none yet`

## Open questions
- Enforce money effect: resolved by #1239 and aligned in UI under #1446 (2026-12-21) — `enforce` posts an `in`/`out` entry + immediate payment on the selected `money_account_id`.
- Should the direction default be `received` or should the form ask first? Recommended default: ask first, no default.
- Should the reason labels be exactly the three in the design? Recommended default: yes.
