# Money domain

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file explains how Falak records money: entries, bills, payments, money accounts, cheques, reconciliations, rates, edits and history, the hidden ledger, fiscal periods and reports. It describes what the code does. Where an older design says something else, the difference is in [open-decisions.md](open-decisions.md) or [known-gaps.md](known-gaps.md).

Design background: `docs/design/2026-11-26-money-domain-model.md` (accepted 2026-11-28) and `docs/design/ledger-posting-table.md` (draft). Decision record: `docs/decisions/079-entries-natures-categories.md` to `088-ledger.md`.

## The business idea in one paragraph

A business has money in several places (a cash box, a bank account, a card terminal, a marketplace balance, a personal account). Money comes in from sales and goes out for goods, wages, tax and other costs. Falak records each movement as an entry, links it to a category (its nature), a money account and a site, and records payments against bills. From these records it produces cash per account, profit per site and totals. The owner does not see debit and credit. The books are kept in the background (see "The hidden ledger" below).

## Core records

### Entries

An entry is one money movement. Entries have a direction.

- Direction: `in` (money comes in), `out` (money goes out) or `transfer` (money moves between two accounts). The 2026-12-02 owner approval of the M1 screens lists `in`, `out`, `transfer`, attachments and valuation snapshots (`docs/ui/decisions.md`). Entry direction names are in the ledger (`apps/api/internal/modules/ledger/chart.go`, `EntryIn`, `EntryOut`, `EntryTransfer`).
- Entry types: the expenses module stores six entry types — `out`, `in`, `transfer`, `opening`, `adjustment`, and `reversal` (`apps/api/internal/modules/expenses/entries.go`).
- Entries carry a category. The category sets the nature, the normal direction and the accounting class.
- Entries carry a site and, where used, a party (a supplier, customer, person or other counterparty) and a money account.
- Entries are created, edited and voided through the expenses module (`apps/api/internal/modules/expenses/`).

### Natures

Every category has one of ten closed natures (`apps/api/internal/modules/expenses/categories.go`, `allCategoryNatures` and `ValidNature`). The nature sets the normal direction (`NormalDirection`, same file).

| Nature | Meaning | Normal direction | Opposite direction (refund, return, correction) |
| --- | --- | --- | --- |
| `sales` | Money from sales | in | out |
| `other_income` | Other income | in | out |
| `held_for_others` | Money held for someone else, for example tips | in | out |
| `cost_of_sales` | Cost of goods sold | out | in |
| `staff` | Wages and staff costs | out | in |
| `operating` | Running costs | out | in |
| `tax` | Tax | out | in |
| `assets` | Fixed assets | out | in |
| `owner` | Owner's current account | out | in |
| `financing` | Loans, deposits and advances | out | in |

Rule. A nature is closed. A tenant cannot add a new nature (`ValidNature`).

Rule. A category may be nested to a depth of three (`MaxCategoryDepth = 3`, `categories.go`).

Rule. The core fields of an entry (for example whether a party is required) are set per category: required, optional or hidden (`CoreFieldMode` in `categories.go`, ADR-079).

### Money accounts

A money account is where money sits. It has a kind, an optional site, and an active flag.

| Kind | Meaning | Ledger account |
| --- | --- | --- |
| `cash_box` | Cash at a site. A cash box can also be the tip box. | 1101 (tip box is 1102, `ledger/chart.go:41-42`) |
| `petty_cash` | Small cash float. | 1103 |
| `bank_account` | Bank account. | 1104 |
| `bank_card` | Bank card. | 1105 |
| `pos_terminal` | Card terminal settlement. | 1106 |
| `marketplace` | Marketplace balance. | 1107 |
| `personal` | A person's account. The business owes the holder. | 2210 |

Source: `apps/api/internal/modules/ledger/chart.go:159-165` (kinds) and `:41-55` (accounts).

Rule. A payment from a money account needs the payment permission at that account's site. A writer with a site scope pays only from accounts at their own site. An account with no site needs an organization-level permission. Source: `apps/api/internal/modules/expenses/payslip_gate.go:40-53` (`requireSitePermission(account.SiteID, ...)`). Owner answer: `docs/ui/decisions.md`, 2026-12-01, item 3.

Rule. An inactive money account cannot be used for a payment. The request fails with `account_unavailable` (`payslip_gate.go:44-47`).

### Parties

A party is a supplier, customer, person or other counterparty. Parties have roles and optional payment details. Parties are a core module (`apps/api/internal/modules/parties/`). Sensitive fields are masked without `parties.sensitive.read` (see [permissions-visibility.md](permissions-visibility.md)).

## Bills, payments and allocation

### Bills

A bill is an entry that a party is owed (for example a supplier invoice). It is recorded as an `out` entry with a counterparty. Its payment status (unpaid, partly paid, paid, overdue) is derived from payments and allocations.

### Payments

A payment pays one or more bills. The closed list of payment methods is:

`cash`, `card_on_pos`, `card_to_card`, `bank_transfer`, `cheque`, `online_gateway`, `marketplace`, `wallet`, `other` (`apps/api/internal/modules/expenses/payments.go:229-237`).

Rule. A payment spreads across open bills in this order: earliest due date first, then earliest occurrence, then the smaller id (`SpreadPayment`, `payments.go:349-375`). Any amount left over is returned as unallocated.

Rule. A bill cannot be voided while it has active payments. The request is refused (`ErrExpenseHasActivePayments`, `apps/api/internal/modules/expenses/handler.go:932`). Owner answer: `docs/ui/decisions.md`, 2026-12-01, item 1.

### Short receives reduce the payable

When goods arrive short, the amount owed to the supplier falls by the value of the shortfall. The bill total does not change (`apps/api/internal/modules/expenses/payable.go:1-30`, ticket #674). A line with a receive still pending or failed contributes nothing. The journal posts the reduced payable and re-posts when it moves (PR #854). Whether the owner has signed this rule off is open (see [open-decisions.md](open-decisions.md), item 3).

### Advances and cash settlement

Advances to staff and their settlement are in [people-payroll.md](people-payroll.md).

## Cheques

A cheque is a paper or electronic promise to pay. Falak records cheques issued by the business and cheques received.

- Direction: `issued` or `received`. Purpose: `payment` only (`apps/api/internal/modules/expenses/cheque_machine.go`, `ErrChequeInvalidDirection`, `ErrChequeInvalidPurpose`).
- Status: 13 values. `drafted`, `registered`, `delivered`, `received`, `confirmed`, `deposited`, `cleared`, `bounced`, `transferred`, `cancelled`, `returned`, `held`, `enforced` (`cheque_machine.go:35-47`).
- Lifecycle events are append-only (12 kinds, event constants in `cheque_machine.go`): register, deliver, confirm, deposit, clear, bounce, transfer, cancel, return, reverse_bounce, follow_up, enforce.
- A transition not in the rule table (`chequeTransitionRule` in `cheque_machine.go`) is refused with `ErrChequeInvalidTransition` (409).
- A Sayad ID, when given, must be exactly 16 digits (`ErrChequeInvalidSayadID`). Sayad is required to register a cheque in the Sayad system (`ErrChequeSayadIDRequired`). Sayad IDs are unique per organization (`ErrChequeDuplicateSayadID`).
- Reversing a cleared cheque needs owner permission (`ErrChequeOwnerRequired`).
- Reasons are limited to 1,000 characters and notes to 2,000 (constants `maxChequeReasonRunes` and `maxChequeNoteRunes` in `cheque_machine.go`).
- Cleared cheque payments are posted to the hidden ledger at `ChequeStatusAt` (#1184; un-cleared cheque payments are skipped until cleared — see "The hidden ledger" below).

Permissions: `finance.cheques.read`, `.write`, `.cancel`, `.settle`, and `finance.cheque_books.manage`. See the matrix in [permissions-visibility.md](permissions-visibility.md).

## Reconciliation

A reconciliation checks a money account's balance against the counted or bank figure.

- The time of the reconciliation is the server's current time, in UTC (`store_reconciliations.go:24`).
- If the counted and recorded figures differ, a reason is required (`ErrReconciliationReasonRequired`, `store_reconciliations.go:76-77`).
- A difference creates an adjustment entry and, where needed, a discrepancy record (`store_reconciliations.go:60-80`).
- A reconciliation dated in a closed period is refused (`isPeriodClosed`, `store_reconciliations.go:79`).

Permission: `finance.accounts.reconcile` (high risk). See the matrix.

## Rates and valuation

Gold, dollar and other values are stored as valuation snapshots on an entry.

- A quote older than 24 hours is marked stale (`StaleQuoteAge = 24 * time.Hour`, `apps/api/internal/modules/expenses/valuation.go:11-12`).
- Changing a valuation by hand needs `finance.rates.override` (`PUT` valuations, `handler.go:165`).
- Quotes come from the tgju source (`apps/api/internal/platform/rates/tgju.go:16-18`). Owner answer on 2026-12-02 says the source is free-market and chosen at build time, and is shown on every valuation. Whether every valuation shows the source is not checked here.

## Edits, versions and history

- Every change to an entry, payment or other money record raises its version (`expenses.expenses.version`, bumped by the revisions recorder). Each version is kept (`apps/api/internal/modules/expenses/ledger_post.go:22-30`).
- History is read with `finance.history.read`. A past version can be restored with `finance.history.restore` (owner, admin, developer and accountant hold it; see the matrix).
- Edit drafts are described in ADR-083 (`docs/decisions/083-edit-drafts-history.md`). Drafts are not posted to the ledger (`ledger_post.go` skip list, below). Where drafts are stored is not settled: the Falak `AGENTS.md` says expense drafts use `localStorage` and also that expenses are never persisted in the browser. See [open-decisions.md](open-decisions.md).

## Fiscal periods

- Every tenant uses Jalali months as fiscal periods (ADR-088). The time zone is Tehran (+03:30, no daylight saving time) (`apps/api/internal/modules/ledger/jalali.go:5-19`).
- Closing a month locks its entries and payments. A create, edit or void dated in a closed month is refused with `period_closed` (see [permissions-visibility.md](permissions-visibility.md)).
- Close and reopen need `finance.periods.close` and `finance.periods.reopen`. Both belong to owner, admin and developer only (`apps/api/internal/modules/ledger/periods/handler.go:57-58`).
- Closing does not stop on open discrepancies. It returns them as warnings (`closePeriod`).
- Reopening a month that is open, or was never closed, is refused with `ErrPeriodNotClosed` (`apps/api/internal/modules/ledger/store/periods.go:16-18`).
- A late correction posts in the open month and points to the original. It does not change the closed month (ADR-088; `ledger_post.go:22-30`).

## The hidden ledger

Falak writes a balanced double-entry journal behind each money record. Users never see debits and credits. The design is in ADR-088 and money design section 22.

### What is written

- Each posted entry, payment and transfer writes a balanced journal entry. The posting is a pure function of the record: the same record always gives the same lines (`apps/api/internal/modules/ledger/post.go:40-45`, `Post`; per-type functions at `post.go:109-206`).
- Lines go to accounts in the chart. The nature picks the account (`natureRules`, `apps/api/internal/modules/ledger/chart.go`). The money kind picks the cash or bank account (`moneyAccountCodes`).
- Writes happen in the same database transaction as the money write (`apps/api/internal/modules/expenses/ledger_post.go:1-30`). Journal entries are keyed by source type, id and version (`ledger/store`, `PostTx`).

### What is skipped

Some records have no journal entry by design. The loader skips them and says why (`ledger_post.go:214-225`):

| Skip | Reason in code |
| --- | --- |
| Payment linked to an un-cleared cheque | Cheque is not cleared yet (cleared cheques post at `ChequeStatusAt`, #1184). |
| Payment with no counterparty | The entry carries the money. |
| Payment with no money account | Non-cash settlement (ledger question Q2). |
| Payment that settles a non-bill entry | Not a bill payment. |
| Entry whose money is not yet paid, and drafts | No money has moved. |

A refusal is different. If the posting logic refuses a record, the user-facing write logs it and writes no journal entry for that record, but the write still succeeds (`ledger_post.go:1-30`). The backfill collects refusals as gaps and exits with an error.

### Edits and corrections

- A change posts the new version and a reversal of the previous version, in the same transaction (`resyncLedgerEntryTx`).
- When the previous version's month is closed, both lines go to the open month at the time of the change. They point to the previous version (`correctLedgerEntryTx`, `ledger_post.go:474-505`).

### Backfill

Existing records are posted with `BackfillLedger` (`apps/api/internal/modules/expenses/ledger_backfill.go`). It uses the same loader as the write paths, so a record gets the same lines whichever path writes it first.

### Reports read from entries today

A reports setting (`ledger.report_settings.report_source`) can point reports at the journal (`ledger`) or at the entries (`entries`). The default is `entries` (migration `apps/api/internal/platform/migrations/00105_ledger_report_source.sql`).

- Only a reader exists for that setting in the Go code (`apps/api/internal/sqlcgen/report_source.sql.go:18`). No code path writes it, so every tenant reads from entries today. See [known-gaps.md](known-gaps.md).
- A parity test exists that compares the two sources (`apps/api/internal/modules/reports/ledger_parity_integration_test.go`). Its result is not recorded here.

## Reports

Reports are read-only. They need `reports.read` (owner, admin, developer and accountant hold it) and the finance module (`apps/api/internal/httpapi/routes.go:1170`).

| Report | Routes (under `/api/v1/reports`) | Source |
| --- | --- | --- |
| Profit and loss | `profit-and-loss`, with CSV variant | Entries or journal (see above) |
| Cash | `cash`, with CSV variant | Entries or journal |
| Totals | `totals`, with CSV variant | Entries or journal |

Routes are in `apps/api/internal/modules/reports/handler.go:31-41`. The source switch is `reportSource` (`handler.go:271-282`). The CSV variant route names were not re-checked line by line.

No web page for reports exists yet (see [known-gaps.md](known-gaps.md)). The inventory reports page is separate.

## Glossary

| Term | Meaning here |
| --- | --- |
| Entry | One money movement with a direction, category, site, party and account. |
| Nature | One of ten closed kinds of category. Sets the normal direction. |
| Bill | An entry owed to a party. Paid by payments. |
| Payment | Money that pays one or more open bills. |
| Allocation | The part of a payment applied to one bill. |
| Tip box | A cash box that holds tips (ledger account 1102). See [sales-tips.md](sales-tips.md). |
| Day close | A daily count of cash and tips at a site. See [sales-tips.md](sales-tips.md). |
| Period | A Jalali month, closed or open. |
