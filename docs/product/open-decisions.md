# Open decisions

Status date: 2026-12-05. Code at `origin/main` `20f2f067`. Issue states read with `gh` on 2026-12-05.

Each item below is a question the owner has not answered in a way the code follows. For each one:

- **Code now** says what the code does today. The code is the behaviour, even where the decision is open.
- **Recommended default** is an agent suggestion. It is not an owner decision. Until the owner decides, nothing here is a rule.

Owner answers that are already made are in `docs/ui/decisions.md`. Those are not open here. Where an owner answer and the code differ, the difference is in [known-gaps.md](known-gaps.md).

## Summary

| # | Decision | Status | Code now |
| --- | --- | --- | --- |
| 1 | Balances that reveal a salary (#642) | Open, owner to choose A or B | A |
| 2 | Payroll periods on Jalali months (#416) | Built in PR #855 | Jalali `YYYY-MM`; dev data reset |
| 3 | Posting a bill's payable after a short receive (#693) | Built in PR #854; owner sign-off open | Journal posts the payable and re-posts on change |
| 4 | Report source and parity (#836) | Parity test passes; flag has no writer | Reports read entries |
| 5 | Posting table Q1: supplier bill paid at once | Open in design | Bill and payment are separate records |
| 6 | Posting table Q2: advance settlement with no money side | Open in design | No journal line for a payment with no money account |
| 7 | Posting table Q3: other income in the other direction | Open in design | Refused |
| 8 | Posting table Q4: cheques and clearing | Open in design | Cheque-linked payments are not posted |
| 9 | Site-scope refusal: 403 or 409 | Open, no issue found | 403 |
| 10 | Developer role in tenant templates | Decided 2026-12-07 (#1103): Manova-only, see ADR-089 | Seeded into every tenant; tenants cannot grant, revoke, rename or clone it |
| 11 | First import adapter (M9) | Open, no issue found | None built |
| 12 | Cashier limit: how an admin changes it | Owner answered "configurable"; no setter found | Default only |
| 13 | Day cut-off per site | Owner answered "optional per site"; not built | One default, 04:00 |
| 14 | Payroll rows in unnarrowed lists | Open, no owner answer | Shown masked |
| 15 | Owner approvals of M2, M4 and M6 flow designs (#532, #608, #548) | Open | No approved screens for those flows |

## 1. Balances that reveal a salary (#642)

- **Question.** Should money account balances and reconciliations hide payroll payments from readers who lack `people.payroll.read`? A reader can infer a salary by watching a balance over time, even when the rows are masked.
- **Option A.** Balances stay true for everyone. Document that inference is possible. This is the current behaviour (see #544 in the issue).
- **Option B.** Hide payroll-sourced payments from the balances of readers without payroll read. Their balances then differ from the cash figure.
- **Code now.** Option A, as far as the code reviewed shows. The payroll row mask applies to finance list rows (`apps/api/internal/modules/expenses/payroll_scope.go:24-26`). No balance masking was found.
- **Recommended default.** Option A, as the issue's engineering default. The cash figure must stay true. Owner to confirm.

## 2. Payroll periods on Jalali months (#416)

- **Question.** Payroll periods move to Jalali months (owner answer Q8, 2026-11-24).
- **Code now.** Built in PR #855: `YYYY-MM` is a Jalali month (`apps/api/internal/modules/people/payslips.go:59`; `apps/api/internal/platform/jalali`). No data migration; the owner resets the dev database.
- **Recommended default.** Owner to confirm the dev reset. Nothing else is open.

## 3. Posting a bill's payable after a short receive (#693)

- **Question.** When goods arrive short, should the bill's journal entries post on the received payable, so the ledger shows the amount actually owed?
- **Code now.** The bill journal posts the payable (total minus the shortfall) and re-posts when the shortfall moves (PR #854; `apps/api/internal/modules/expenses/payable.go`, `ledger_post.go`). The bill total does not change (ticket #674).
- **Recommended default.** Keep it. Owner to confirm, and to decide the supplier credit entry (D14 in `docs/design/ledger-posting-table.md`).

## 4. Report source and parity (#836)

- **Question.** When should reports read from the journal (`ledger`) rather than from entries? The switch should not change any number once parity holds.
- **Code now.** Reports read from entries by default. The setting `ledger.report_settings.report_source` has a reader and no writer in the Go code (`apps/api/internal/sqlcgen/report_source.sql.go:18`; migration `00105_ledger_report_source.sql`). A parity test exists (`apps/api/internal/modules/reports/ledger_parity_integration_test.go`).
- **Recommended default.** Keep `entries` until the parity test passes on real data and the owner signs off. Then add the writer, with an audit entry.

## 5. Posting table Q1: a supplier bill paid at once

- **Question.** Paying at the counter creates two records: the bill (credit payable) and the payment (debit payable, credit money). Is a supplier bill always a bill, paid or not? The write path must never post the money on the bill as well.
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q1. The design says slice 2 depends on this.
- **Code now.** The posting function refuses money on a bill (`ErrMoneyOnBill`, named in the design). A payment is posted as its own record. A payment with no counterparty or no money account is skipped (`apps/api/internal/modules/expenses/ledger_post.go:214-225`).
- **Recommended default.** Yes, a supplier bill is always a bill. Owner to confirm.

## 6. Posting table Q2: advance settlement with no money side

- **Question.** An employee repays an advance through a payslip. That is a non-cash financing in: no money moves. Should the entry be debit the salary payable and credit the advance receivable, with no money line?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q2.
- **Code now.** The advance settlement books a non-cash repayment and an offset payment (`apps/api/internal/modules/expenses/payslip_advances.go:153-170`). The journal skips a payment with no money account, and says so in the skip reason, "non-cash settlement, ledger Q2" (`ledger_post.go`, about line 220).
- **Recommended default.** Adopt the design's proposal (debit salary payable, credit the advance account, no money line). Owner to confirm.

## 7. Posting table Q3: other income in the other direction

- **Question.** Other income normally comes in. Should an "out" in that nature be refused, or should it have a meaning, such as a refund of other income?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q3.
- **Code now.** The ledger refuses it. Its nature rules set `OtherAllowed` to false for other income (`apps/api/internal/modules/ledger/chart.go`; the design calls the refusal rule E8). The category rules do not refuse it: `NormalDirection` gives other income an "out" opposite direction (`apps/api/internal/modules/expenses/categories.go`). The two code paths disagree. See [known-gaps.md](known-gaps.md).
- **Recommended default.** Refuse it, as the code does, unless the owner names a meaning.

## 8. Posting table Q4: cheques and clearing

- **Question.** A cheque posts nothing when it is written or received. The payment posts when the cheque clears. Iranian practice may hold notes payable and receivable until clearing. Which applies? Does a cheque that is issued but not delivered have any posting?
- **Source.** `docs/design/ledger-posting-table.md`, section 7, Q4.
- **Code now.** A payment linked to a cheque is skipped by the journal: "clearing treatment is open, ledger Q4" (`ledger_post.go`, about line 214).
- **Recommended default.** Post when the cheque clears, as the code's skip implies. Owner to confirm, including the issued-but-not-delivered case.

## 9. Site-scope refusal: 403 or 409

- **Question.** When a user asks for a record at a site they may not use, should the response be 403 (forbidden) or 409 (conflict)?
- **Code now.** 403, with reason `scope` when the user holds the permission elsewhere (`apps/api/internal/modules/identity/structured_403.go:151-160`). Single records outside an own-only scope get 404. No decision was found in the issues or in `docs/ui/decisions.md`.
- **Recommended default.** Keep 403 with reason `scope`. It is the standard meaning of "not allowed". Record the decision in `docs/ui/decisions.md` so it does not drift.

## 10. Developer role in tenant templates

- **Decided 2026-12-07 (issue #1103).** `developer` is one Manova system role, present in every organization with its current permission set. Each tenant has an Owner, and tenants do not manage the developer role. Tenant callers cannot grant, revoke, rename or clone it, and it is not listed in the tenant role editor or role pickers. Manova staff grant it through `cmd/assign-role` or the staff API. ADR-089 records the rule.
- **Code now.** `SyncSystemRoles` seeds all eight system roles, including `developer`, into every organization (`apps/api/internal/modules/identity/role_sync.go:16-40`). The tenant IAM API refuses `developer` for every caller and `GET /api/v1/iam/roles` omits it.

## 11. First import adapter (M9)

- **Question.** Which outside source is the first import adapter? Import batches exist, but no source has an adapter yet.
- **Code now.** No adapter. The module's documentation says so (`apps/api/internal/modules/imports/doc.go`).
- **Design.** M9 includes "the import pipeline and the first adapter" (`docs/design/2026-11-26-money-domain-model.md`, milestone table, around line 1029). The design does not name the source.
- **Recommended default.** None from the agent. The owner must name the source.

## 12. Cashier limit: how an admin changes it

- **Question.** The owner answered on 2026-11-28 that the cashier amount limit defaults to 10,000,000 Toman and is configurable. Who may change it, and where?
- **Code now.** The default is in code (`apps/api/internal/modules/identity/store.go:14`, applied by `iam_store.go:752-757`). No setter was found in the code reviewed.
- **Recommended default.** Admins and owners set the limit per member, in the member's role grant, with an audit entry. Owner to confirm.

## 13. Day cut-off per site

- **Question.** The owner answered on 2026-11-28 that the day cut-off is one hour per organization (default 04:00), with an optional value per site.
- **Code now.** One default of 4 hours (`apps/api/internal/platform/businessday/businessday.go:16-18`). No per-site value was found.
- **Recommended default.** Build the per-site option as the owner answered. Until then, keep one value for the organization.

## 14. Payroll rows in unnarrowed lists

- **Question.** In a finance list that is not narrowed, should payroll rows be hidden or shown masked, for readers without `people.payroll.read`?
- **Code now.** Shown masked. Hidden only when the list is narrowed by search, a sort by amount, or a party, person, provider, receiver or payee filter (`apps/api/internal/modules/expenses/payroll_scope.go:142-156`).
- **Recommended default.** Hide them in every list for readers without payroll read. This is safer. Needs an owner answer, and the answer should be checked against #642.

## 15. Owner approval of the M2, M4 and M6 flow designs

- **Question.** Approve the screen designs for day close, discrepancies and reconciliation (#532), for cheques (#608), and for payroll, advances and tips (#548).
- **Code now.** No screens for these flows exist in the web app. The routes for the API exist.
- **Recommended default.** The owner reviews each flow spec in `docs/flows/` and approves or changes it. Approved designs go to `docs/ui/decisions.md` the same day.
