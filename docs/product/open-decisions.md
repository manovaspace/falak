# Open decisions

Status date: 2026-12-10. Code at `main` `a254ae0e`. Issue states read with `gh` on 2026-12-07; selected finance items re-verified against code on 2026-12-10.

Each item below is a question the owner has not answered in a way the code follows. For each one:

- **Code now** says what the code does today. The code is the behaviour, even where the decision is open.
- **Recommended default** is an agent suggestion. It is not an owner decision on its own. An item marked "Decided" is a rule. An item marked "Decided by default" holds until the owner changes it. Any other item is not a rule until the owner decides.

Owner answers that are already made are in `docs/ui/decisions.md`. Those are not open here. Where an owner answer and the code differ, the difference is in [known-gaps.md](known-gaps.md).

## Summary

| # | Decision | Status | Code now |
| --- | --- | --- | --- |
| 1 | Balances that reveal a salary (#642) | Decided 2026-12-08: option A (owner accepted the default; M6 Q19) | A |
| 2 | Payroll periods on Jalali months (#416) | Built in PR #855; #416 closed | Jalali `YYYY-MM`; dev data reset |
| 3 | Posting a bill's payable after a short receive (#693) | Built in PR #854; #693 closed; owner sign-off open, no issue found | Journal posts the payable and re-posts on change |
| 4 | Report source and parity (#836) | #836 closed; the flag still has no writer, tracked by #460 | Reports read entries |
| 5 | Posting table Q1: supplier bill paid at once | Decided 2026-12-08: a supplier bill is always a bill; tracked by #460 | Bill and payment are separate records |
| 6 | Posting table Q2: advance settlement with no money side | Decided 2026-12-08 and built (#1184): debit 2101, credit 1210, no money line | Journaled on the financing-in entry; payment row without money account is skipped |
| 7 | Posting table Q3: other income in the other direction | Decided 2026-12-08: refuse the other direction; tracked by #460 | Refused by the ledger; category rules still allow it |
| 8 | Posting table Q4: cheques and clearing | Decided 2026-12-08 and built (#1184): post when the cheque clears | Un-cleared cheques skipped; cleared cheque payments post at `ChequeStatusAt` |
| 9 | Site-scope refusal: 403 or 409 | Decided 2026-12-08: 403 with reason `scope` | 403 |
| 10 | Developer role in tenant templates | Decided 2026-12-07 (#1103): Manova-only, see ADR-089 | Seeded into every tenant; tenants cannot grant, revoke, rename or clone it |
| 11 | First import adapter (M9) | Decided by default 2026-12-08: bank statement; owner may change; tracked by #461 | None built |
| 12 | Cashier limit: how an admin changes it | Decided 2026-12-07 (#1102): per assignment, with an organization default | Org default per role and per-assignment limit (API); web UI for the default not built |
| 13 | Day cut-off per site | Built 2026-12-07 (migration 00070) | Per site; organization default 04:00 |
| 14 | Payroll rows in unnarrowed lists | Decided 2026-12-08: hide in every list for readers without `people.payroll.read`; not built yet | Shown masked |
| 15 | Owner approvals of M2, M4 and M6 flow designs (#532, #608, #548) | Decided 2026-12-08: approved | No approved screens for those flows |
| 16 | Write gate for parties, discrepancies and sites | Decided 2026-12-07 (owner) | Those routes skip the suspended and expired write gate |
| 17 | Handbook as a source of truth for this repo | Decided 2026-12-07 (owner) | Not a code question |
| 18 | Money domain gaps D1–D8 (#1255) | Decided 2026-12-10 (owner-delegated); see [decisions.md](../ui/decisions.md#2026-12-10--money-domain-gaps-d1d8-manovaspacefalak1255) | Being implemented on `feat/money-gaps-1255` |

## 1. Balances that reveal a salary (#642)

- **Question.** Should money account balances and reconciliations hide payroll payments from readers who lack `people.payroll.read`? A reader can infer a salary by watching a balance over time, even when the rows are masked.
- **Option A.** Balances stay true for everyone. Document that inference is possible. This is the current behaviour (see #544 in the issue).
- **Option B.** Hide payroll-sourced payments from the balances of readers without payroll read. Their balances then differ from the cash figure.
- **Code now.** Option A, as far as the code reviewed shows. The payroll row mask applies to finance list rows (`apps/api/internal/modules/expenses/payroll_scope.go:24-26`). No balance masking was found.
- **Decided 2026-12-08.** Option A. The owner accepted the recommended default (M6 owner review, question 19). The cash figure must stay true.

## 2. Payroll periods on Jalali months (#416)

- **Question.** Payroll periods move to Jalali months (owner answer Q8, 2026-11-24).
- **Code now.** Built in PR #855: `YYYY-MM` is a Jalali month (`apps/api/internal/modules/people/payslips.go:59`; `apps/api/internal/platform/jalali`). No data migration; the owner resets the dev database. #416 is closed.
- **Recommended default.** Owner to confirm the dev reset. Nothing else is open.

## 3. Posting a bill's payable after a short receive (#693)

- **Question.** When goods arrive short, should the bill's journal entries post on the received payable, so the ledger shows the amount actually owed?
- **Code now.** The bill journal posts the payable (total minus the shortfall) and re-posts when the shortfall moves (PR #854; `apps/api/internal/modules/expenses/payable.go`, `ledger_post.go`). The bill total does not change (ticket #674, closed).
- **Recommended default.** Keep it. Owner to confirm, and to decide the supplier credit entry (D14 in `docs/design/ledger-posting-table.md`). No open issue found for the sign-off.

## 4. Report source and parity (#836)

- **Question.** When should reports read from the journal (`ledger`) rather than from entries? The switch should not change any number once parity holds.
- **Code now.** Reports read from entries by default. The setting `ledger.report_settings.report_source` has a reader and no writer in the Go code (`apps/api/internal/sqlcgen/report_source.sql.go:18`; migration `00105_ledger_report_source.sql`). A parity test exists (`apps/api/internal/modules/reports/ledger_parity_integration_test.go`).
- **Tracking.** #836 is closed. Milestone #460 (M8, slice 4) covers the switch. No issue names the writer.
- **Recommended default.** Keep `entries` until the parity test passes on real data and the owner signs off. Then add the writer, with an audit entry.

## 5. Posting table Q1: a supplier bill paid at once

- **Question.** Paying at the counter creates two records: the bill (credit payable) and the payment (debit payable, credit money). Is a supplier bill always a bill, paid or not? The write path must never post the money on the bill as well.
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q1. The design says slice 2 depends on this.
- **Code now.** The posting function refuses money on a bill (`ErrMoneyOnBill`, `apps/api/internal/modules/ledger/post.go:25`). A payment is posted as its own record. A payment with no counterparty or no money account is skipped (`apps/api/internal/modules/expenses/ledger_post.go:241-242`, `:245`).
- **Recommended default.** Yes, a supplier bill is always a bill. Owner to confirm.
- **Decided 2026-12-08.** A supplier bill is always a bill, paid or not. Recorded in [decisions.md](../ui/decisions.md#2026-12-08--ledger-questions-and-open-decisions).
- **Tracking.** Milestone #460 (M8). No slice issue found.

## 6. Posting table Q2: advance settlement with no money side

- **Question.** An employee repays an advance through a payslip. That is a non-cash financing in: no money moves. Should the entry be debit the salary payable and credit the advance receivable, with no money line?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q2.
- **Code now.** The advance settlement books a non-cash repayment and an offset payment (`apps/api/internal/modules/expenses/payslip_advances.go:153-170`). Built in #1184: `ledger_post.go:174-177` journals the financing-in entry with a party and no money account, while `ledger_post.go:247-249` skips the separate payment record (`"payment without a money account (non-cash settlement, journaled on the financing entry)"`).
- **Recommended default.** Adopt the design's proposal (debit salary payable, credit the advance account, no money line). Owner to confirm.
- **Decided 2026-12-08 and built (#1184).** Debit salary payable (2101), credit the employee advance account (1210), with no money line.
- **Tracking.** Milestone #460 (M8). No slice issue found.

## 7. Posting table Q3: other income in the other direction

- **Question.** Other income normally comes in. Should an "out" in that nature be refused, or should it have a meaning, such as a refund of other income?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q3.
- **Code now.** The ledger refuses it. Its nature rules set `OtherAllowed` to false for other income (`apps/api/internal/modules/ledger/chart.go:143`; the design calls the refusal rule E8). The category rules do not refuse it: `NormalDirection` gives other income an "out" opposite direction (`apps/api/internal/modules/expenses/categories.go`). The two code paths disagree. See [known-gaps.md](known-gaps.md).
- **Recommended default.** Refuse it, as the code does, unless the owner names a meaning.
- **Decided 2026-12-08.** Refuse the "out" direction. No meaning is named. Not built yet: the category rules still allow it (see [known-gaps.md](known-gaps.md), D4).
- **Tracking.** Milestone #460 (M8). No slice issue found.

## 8. Posting table Q4: cheques and clearing

- **Question.** A cheque posts nothing when it is written or received. The payment posts when the cheque clears. Iranian practice may hold notes payable and receivable until clearing. Which applies? Does a cheque that is issued but not delivered have any posting?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q4.
- **Code now.** Built in #1184 (`apps/api/internal/modules/expenses/ledger_post.go:234-242`): a payment linked to a cheque is skipped while the cheque is not `cleared` (`"cheque-linked payment (cheque is not cleared yet)"`), and posts using `ChequeStatusAt` once the cheque is `cleared`.
- **Recommended default.** Post when the cheque clears, as implemented. Owner to confirm, including the issued-but-not-delivered case.
- **Decided 2026-12-08 and built (#1184).** Post when the cheque clears. The case of a cheque issued but not delivered is not decided.
- **Tracking.** Milestone #460 (M8), with cheques milestone #456 (M4) for the cheque flows. No slice issue found.

## 9. Site-scope refusal: 403 or 409

- **Question.** When a user asks for a record at a site they may not use, should the response be 403 (forbidden) or 409 (conflict)?
- **Code now.** 403, with reason `scope` when the user holds the permission elsewhere (`apps/api/internal/modules/identity/structured_403.go:148-160`). Single records outside an own-only scope get 404. No decision was found in the issues or in `docs/ui/decisions.md`.
- **Recommended default.** Keep 403 with reason `scope`. It is the standard meaning of "not allowed". Record the decision in `docs/ui/decisions.md` so it does not drift.
- **Decided 2026-12-08.** Keep 403 with reason `scope`. Recorded in [decisions.md](../ui/decisions.md#2026-12-08--ledger-questions-and-open-decisions).
- **Tracking.** No issue found.

## 10. Developer role in tenant templates

- **Decided 2026-12-07 (issue #1103).** `developer` is one Manova system role, present in every organization with its current permission set. Each tenant has an Owner, and tenants do not manage the developer role. Tenant callers cannot grant, revoke, rename or clone it, and it is not listed in the tenant role editor or role pickers. Manova staff grant it through `cmd/assign-role` or the staff API. ADR-089 records the rule.
- **Code now.** `SyncSystemRoles` seeds all eight system roles, including `developer`, into every organization (`apps/api/internal/modules/identity/role_sync.go:16-40`). The tenant IAM API refuses `developer` for every caller and `GET /api/v1/iam/roles` omits it.

## 11. First import adapter (M9)

- **Question.** Which outside source is the first import adapter? Import batches exist, but no source has an adapter yet.
- **Code now.** No adapter. The module's documentation says so (`apps/api/internal/modules/imports/doc.go`).
- **Design.** M9 includes "the import pipeline and the first adapter" (`docs/design/2026-11-26-money-domain-model.md`, milestone table, around line 1029). The design does not name the source.
- **Recommended default.** None from the agent. The owner must name the source.
- **Decided by default 2026-12-08.** The first adapter is a bank statement. The owner may change it. Reason: the owner deferred POS integration (answer 18 in [the money domain model](../design/2026-11-26-money-domain-model.md), section 0). No adapter is built.
- **Tracking.** #461 (milestone M9).

## 12. Cashier limit: how an admin changes it

- **Question.** The owner answered on 2026-11-28 that the cashier amount limit defaults to 10,000,000 Toman and is configurable. Who may change it, and where?
- **Decided 2026-12-07 (issue #1102, PR #1152).** The limit is set per assignment, with an organization default per role.
- **Code now.** The organization default per role is set by `PUT /api/v1/iam/amount-limits/{role}` (`apps/api/internal/modules/identity/iam_handler.go:34`). An assignment can override it with `max_amount_minor_units` on assignment requests. `PATCH /api/v1/iam/assignments/:id` changes an existing assignment (`iam_handler.go:37`). The cashier default is in `apps/api/internal/modules/identity/store.go:14`, applied in `iam_store.go:790`. The web UI for the organization default is not built.
- **Tracking.** No issue filed for the web UI yet (see known-gaps D6).

## 13. Day cut-off per site

- **Question.** The owner answered on 2026-11-28 that the day cut-off is one hour per organization (default 04:00), with an optional value per site.
- **Built 2026-12-07.** Migration `00070_business_day_cutoff.sql` adds a per-site cut-off to `structure.sites`. The day close reads it (`apps/api/internal/modules/sales/handler_day_close.go:578-583`). The organization default is 04:00 (`apps/api/internal/platform/businessday/businessday.go:16-18`).
- **Recommended default.** None. Closed.

## 14. Payroll rows in unnarrowed lists

- **Question.** In a finance list that is not narrowed, should payroll rows be hidden or shown masked, for readers without `people.payroll.read`?
- **Code now.** Shown masked. Hidden only when the list is narrowed by search, a sort by amount, or a party, person, provider, receiver or payee filter (`apps/api/internal/modules/expenses/payroll_scope.go:142-156`).
- **Recommended default.** Hide them in every list for readers without payroll read. This is safer. Needs an owner answer, and the answer should be checked against #642.
- **Decided 2026-12-08.** Hide them in every list for readers without `people.payroll.read`. Not built yet: the code still shows them masked.
- **Tracking.** No issue found. Related: #642. The #642 default (item 1) covers balances and reconciliations only. This list question is still open.

## 15. Owner approval of the M2, M4 and M6 flow designs

- **Question.** Approve the screen designs for day close, discrepancies and reconciliation (#532), for cheques (#608), and for payroll, advances and tips (#548).
- **Code now.** No screens for these flows exist in the web app. The routes for the API exist.
- **Recommended default.** The owner reviews each flow spec in `docs/flows/` and approves or changes it. Approved designs go to `docs/ui/decisions.md` the same day.
- **Decided 2026-12-08.** The M2, M4 and M6 designs are approved. Recorded in [decisions.md](../ui/decisions.md).
- **Tracking.** #532 (M2), #608 (M4), #548 (M6).

## 16. Write gate for parties, discrepancies and sites

- **Question.** Should a suspended or expired tenant still be able to edit parties, discrepancies and sites?
- **Decided 2026-12-07 (owner).** Yes. These routes skip the suspended and expired write gate on purpose.
- **Code now.** `RequireWritableSubscription` is applied only to the route groups behind inventory, finance, people, sales, assets and imports (`apps/api/internal/httpapi/routes.go:399, 412, 588, 800, 859, 886, 1183`). The parties, discrepancies and structure routes are not in that list.

## 17. Handbook as a source of truth for this repo

- **Decided 2026-12-07 (owner).** The handbook repository is out of scope as a source of truth for this repo. This repo's own docs are the source of truth. Handbook pages it cites are context only.
- **Code now.** Not a code question. `AGENTS.md` still links handbook pages.

## 18. Money domain gaps (D1–D8, #1255)

- **Decided 2026-12-10 (owner-delegated).** Recorded in [decisions.md](../ui/decisions.md#2026-12-10--money-domain-gaps-d1d8-manovaspacefalak1255):
  - **D1:** Wizard «روش پرداخت» selector (`cash`, `bank_transfer`, `card_on_pos`, `other`) defaulting from selected account kind; cheques stay in `PaymentSheet`.
  - **D2:** Optional «تاریخ پرداخت» (`WheelDateTimePicker`, `Asia/Tehran`) when `paid > 0`, defaulting to purchase date.
  - **D3:** Party balances & aging tab in `/finance/reports` + summary in `ProviderDetailSheet` (payables/receivables separate, buckets: `current`, `1–30`, `31–60`, `61–90`, `90+`; respects #642 salary visibility).
  - **D4:** Credit-note / refund allocation linking an `in` credit/refund entry to open `out` bill(s) of the same counterparty (`expenses.credit_allocations`).
  - **D5:** Optional installment schedule (`expenses.entry_installments`, sum = entry total, FIFO paid status) on bills/financing entries; no separate loan-interest entity.
  - **D6:** First-class `reference_no` on entries, unique per `(org_id, counterparty_party_id)` for non-void entries (`409 duplicate_reference_no`).
  - **D7:** Web pickers migrate to `GET /api/v1/parties/lookup` (`parties.names.read || parties.read`); `/api/v1/providers` mirror kept for one-release compatibility.
  - **D8:** Wizard notes field standardized as «توضیحات» (distinct from «اقلام فاکتور و تحویل انبار»).
