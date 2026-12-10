# Ledger posting table

Status: draft for review. Contract for milestone #460 slices 2 to 4 (issue
manovaspace/falak#833). The code is `apps/api/internal/modules/ledger/`: `chart.go` (chart
and rule tables), `record.go` (input and output types), `post.go` (the posting function) and
the tests. This document and the code change together.

Source: [money domain model](2026-11-26-money-domain-model.md) sections 2, 3, 5, 7, 8, 19 and
22; [ADR-088](../decisions/088-ledger.md); [ADR-079](../decisions/079-entries-natures-categories.md).

## 1. How a posting works

Every posting is two lines. The rule is a single sign per direction:

- **out**: debit the nature account (or the asset, financing or equity account); credit the
  counter account.
- **in**: debit the counter account; credit the nature account.

The counter account is money, or the party's payable or receivable when the record is an unpaid
bill (section 3). A **refund** is the other direction of the nature. Its lines are the normal
lines with debit and credit swapped. A **reversal** is the mirror of its original record.

Each nature has one account (section 3). The direction sets the side. Lines carry the record's
site on every line. The party is on lines whose account has party detail, and the person is on
lines whose account has person detail. The money account id is on lines that move money.

## 2. Chart of accounts

Codes are 4 digits: the first two are the کل (general ledger), the last two the معین
(subsidiary). The first digit is the class.

| Code | Class | Name (fa / en) | Detail |
| --- | --- | --- | --- |
| 1101 | asset | صندوق / Cash box | |
| 1102 | asset | صندوق انعام / Tip box | cash_box with the tip flag |
| 1103 | asset | تنخواه گردان / Petty cash | |
| 1104 | asset | بانک / Bank account | |
| 1105 | asset | کارت بانکی / Bank card | |
| 1106 | asset | تسویه‌حساب پوز / POS settlements | |
| 1107 | asset | تسویه‌حساب درگاه فروش / Marketplace settlements | |
| 1201 | asset | طلب از اشخاص / Receivables from parties | party (required) |
| 1210 | asset | حساب جاری مالی اشخاص / Financing current account per party | party (required) |
| 1301 | asset | اموال و تجهیزات / Fixed assets and equipment | |
| 2101 | liability | پرداختنی به اشخاص / Payables to parties | party (required) |
| 2201 | liability | امانی انعام / Tips held for staff | person (optional: shared tips have none) |
| 2210 | liability | حساب جاری دارندگان حساب شخصی / Current account of personal-account holders | party = holder (required) |
| 3101 | equity | حساب جاری شرکا / Owners' current account | person (required) |
| 3201 | equity | مانده اول دوره / Opening equity | |
| 3301 | equity | تعدیل مغایرت / Discrepancy adjustment | |
| 4101 | income | فروش / Sales | |
| 4201 | income | سایر درآمدها / Other income | |
| 5101 | expense | بهای مواد و بسته‌بندی / Cost of sales | |
| 5201 | expense | حقوق و دستمزد / Staff cost | person |
| 5301 | expense | هزینه‌های جاری / Operating expenses | |
| 5401 | expense | مالیات و عوارض / Taxes and levies | |

Money kinds map to accounts: `cash_box` 1101 (1102 with the tip flag), `petty_cash` 1103,
`bank_account` 1104, `bank_card` 1105, `pos_terminal` 1106, `marketplace` 1107, `personal` 2210.
These are the seven closed kinds of the expenses money-account model.

## 3. Natures

Each nature has one account. Its normal direction and whether a bill applies are the rule:

| Nature | Account | Normal direction | Unpaid bill with party | Other direction |
| --- | --- | --- | --- | --- |
| sales | 4101 | in | receivable 1201 | refund, bill rule applies |
| other_income | 4201 | in | receivable 1201 | **error** (design says "—") |
| cost_of_sales | 5101 | out | payable 2101 | supplier refund, bill rule applies |
| staff | 5201 | out | payable 2101 | repayment, bill rule applies |
| operating | 5301 | out | payable 2101 | refund, bill rule applies |
| tax | 5401 | out | payable 2101 | refund, bill rule applies |
| assets | 1301 | out | payable 2101 | sale: money only (no bill) |
| owner | 3101 | out (withdrawal) | no (money only) | contribution (in) |
| financing | 1210 | out (lend, deposit, advance) | no (money only) | borrow or repaid (in) |
| held_for_others | 2201 | in (received for staff) | no (money only) | out (paid to staff) |

## 4. Posting table (one row per record type and direction)

Notation: `Dr` debit, `Cr` credit, `money` the money account of the record, `party` the
record's party, `person` its person.

| # | Record type | Direction | Debit | Credit | Notes |
| --- | --- | --- | --- | --- | --- |
| E1 | entry, nature cost_of_sales / operating / tax / staff | out, with party | nature account (5101 / 5301 / 5401 / 5201) | Cr 2101 (party) | bill; no money account on the record |
| E2 | entry, same natures | out, no party | nature account | money | |
| E3 | entry, nature assets | out, with party | Dr 1301 | Cr 2101 (party) | bill |
| E3b | entry, nature assets | out, no party | Dr 1301 | money | |
| E4 | entry, nature owner | out | Dr 3101 (person) | money | withdrawal; party not allowed |
| E5 | entry, nature financing | out | Dr 1210 (party, required) | money | loan, deposit, advance |
| E6 | entry, nature held_for_others | out | Dr 2201 (person optional) | money | tip payout |
| E7 | entry, nature sales (refund) | out, with party | Dr 4101 | Cr 1201 (party) | credit note against the party |
| E7b | entry, nature sales (refund) | out, no party | Dr 4101 | money | |
| E8 | entry, nature other_income | out | **error** | | no other direction (section 7, Q3) |
| E9 | entry, nature sales | in, no party | money | Cr 4101 | day-close tenders, tip-box food variant |
| E10 | entry, nature sales | in, with party | Dr 1201 (party) | Cr 4101 | unpaid sale on account |
| E11 | entry, nature other_income | in, no party | money | Cr 4201 | |
| E11b | entry, nature other_income | in, with party | Dr 1201 (party) | Cr 4201 | |
| E12 | entry, nature cost_of_sales / operating / tax / staff (refund) | in, with party | Dr 2101 (party) | Cr nature account | supplier credit note |
| E12b | entry, same natures | in, no party | money | Cr nature account | |
| E13 | entry, nature assets (sale of equipment) | in, no party | money | Cr 1301 | cash sale |
| E13b | entry, nature assets (sale of equipment) | in, with party | Dr 1201 (party) | Cr 1301 | sale on credit; no money account on the record (section 7, Q7) |
| E14 | entry, nature owner (contribution) | in | money | Cr 3101 (person) | |
| E15 | entry, nature financing (borrow or repaid) | in | money | Cr 1210 (party, required) | section 7, Q2 |
| E16 | entry, nature held_for_others (tips received) | in | money | Cr 2201 (person optional) | day-close tips; shared tips have no person |
| T1 | transfer | (none) | money to (receiving) | money from (sending) | no party, person or nature; the fee is a separate out entry, nature operating (E2) |
| O1 | opening | in | money | Cr 3201 | |
| O2 | opening | out | Dr 3201 | money | negative opening balance |
| A1 | adjustment | in | money | Cr 3301 | count or statement difference |
| A2 | adjustment | out | Dr 3301 | money | |
| R1 | reversal | (mirror) | original's credit lines | original's debit lines | original in `Record.Reverses`; any record type |
| P1 | payment (of a bill) | out | Dr 2101 (party) | money | pays a payable |
| P2 | payment (of a bill) | in | money | Cr 1201 (party) | receives a receivable |

A payment record carries no entry type and no nature. Its party is required. Paying from a
personal account credits 2210 with the holder as party (the business owes the holder).

## 5. Record types on main

The source tables below come from the migrations and the code on `main`. A row marked "confirm
in slice 2" is one whose exact table or source string was not checked.

| Record type | Source (on main) | Posting | Status |
| --- | --- | --- | --- |
| Entries in and out | entries table, migration `00065_finance_entries` (confirm the exact table in slice 2) | E1 to E16 | confirmed shape |
| Payments | `expenses.payments`, migration `00066_finance_payments`; cheque-linked payments are payments too | P1, P2 | confirmed |
| Transfers | entries of type `transfer` with a receiving money account (`to_money_account_id`) | T1 | confirmed shape |
| Cheques | `expenses.cheques`, `expenses.cheque_events` (migration `00083`) | none of its own; money moves through the linked payment when cleared (Q4) | **built (Q4)** |
| Asset sale | in entry, nature assets, source type `asset_disposal` (`store_drafts.go`) | E13, E13b | **built (Q7)** |
| Asset bill line | bill entry with the asset tick, nature assets | E3 or E3b (the bill posts the money; the assets module posts none) | confirmed |
| Payslip | `people.payslips` (migration `00093`); entry source `people` / `payslip` (`payslip_finance.go`) | E1: Dr 5201 (person), Cr 2101 (employee); payout P1 | confirmed. The issue's "pending M6" note is out of date: payroll is on `main` |
| Advance | entry of category slug `staff_advance`, nature financing, paid out (`payslip_advances.go`) | E5 | confirmed for the advance |
| Advance settlement | non-cash financing in through a payslip (`payslip_advances.go`) | Dr 2101 (employee), Cr 1210 (employee), no money line (Q2) | **built (Q2)** |
| Day close sales | `sales.day_closes`, `sales.day_close_lines` (migrations `00074`, `00076`) | E9 per tender account | **confirm in slice 2: entry shape and source strings** |
| Day close tips | `sales.day_close_tips` | E16 per tender account, person optional | confirm in slice 2 |
| Day close cash over or short | in or out entry with the adjustment direction (`day_close.go`) | A1 or A2 | **confirm in slice 2: type and category** |
| Tip payout, recipient line | `sales.tip_payouts`, `sales.tip_payout_lines` (migration `00101`; `tip_payout_finance.go`) | E6 (person = recipient, money = tip box) | confirm the line source strings in slice 2 |
| Tip payout, food variant | in entry, nature sales, into the tip box (`tip_payout_finance.go` header) | E9 | confirmed in the code header |

## 6. Defaults taken

Each of these is a choice beyond the brief or the design. The owner should confirm it.

- **D1 One account per nature.** Owner, financing and held_for_others each use one account for both
  directions (3101, 1210, 2201). Direction sets the side. This meets "every nature maps to exactly
  one account" and matches the owners' current account of Iranian practice (حساب جاری شرکا).
- **D2 Bill rule.** An entry with a party and a billable nature posts to payable (out) or
  receivable (in) and must carry no money account. The payment is a separate record. The entry
  posting never depends on whether a payment is linked.
- **D3 Payment posts the bill's account.** P1 debits 2101 and P2 credits 1201. There is no
  per-bill account.
- **D4 Money kinds.** The seven kinds of the money-account model map as in section 2. `bank_card`,
  `pos_terminal` and `marketplace` get their own accounts (1105 to 1107) rather than sharing
  "bank". The tip box is cash_box with the tip flag (1102).
- **D5 Personal money account is a liability.** A payment from a personal account credits 2210
  with the holder as party. The design (section 7) says the business owes the holder. The brief
  listed it as an asset; the design wins.
- **D6 Detail rules.** Site goes on every line. Party goes on lines whose account has party detail
  (1201, 1210, 2101, 2210). Person goes on lines whose account has person detail (2201, 3101,
  5201). A required detail that is missing is an error.
- **D7 Unused party or person is an error.** A party or person that no line carries (for example
  an owner with a customer party) is refused, not dropped.
- **D8 Money account id on lines.** Each money line carries the money account id, so cash per
  account can be rebuilt. This is an addition to the line fields in the brief.
- **D9 Reversal.** `Record.Reverses` holds the original. There is no separate `Reverse(lines)`.
  A reversal of a reversal gives the original's lines.
- **D10 Discrepancy adjustment.** The adjustment suspense account is 3301, named "discrepancy
  adjustment" in English (the brief's name), "تعدیل مغایرت" in Persian.
- **D11 Transfer.** Between two money accounts of any kind. The two accounts must differ by id, not
  by kind. **Amended (#836, default applied).** A transfer with a personal account is posted. The
  personal side is a liability to its holder (D5), so its line carries the holder as party on the
  2210 account: a transfer out of a personal account credits 2210, a transfer into one debits 2210.
  A personal account in a transfer needs its holder (ErrHolderRequired). This reverses the earlier
  refusal (ErrPersonalTransfer is removed). The fixture has two such transfers, and the parity test
  (#836) needs them in the journal. The owner should confirm the direction (Q5).
- **D12 Errors, not skips.** Unknown kinds, natures, directions and accounts are errors. A
  money-moving record without a money account is an error. A bill with a money account is an error.
- **D13 Pure package.** `apps/api/internal/modules/ledger/` imports only the standard library and
  `github.com/google/uuid`. It holds no table names and no database, HTTP or clock code.

- **D14 Bill payable (#693, default applied).** A bill posts its payable: the billed total less the
  received shortfall (`expenses.expenses.payable_reduction_minor_units`, money design section 15,
  #674). The credit expected from the supplier is not a journal line: it stays a `quantity_short`
  discrepancy record until the owner decides its resolution. The payable line (2101 or 1201) and the
  nature line carry the payable. Reports keep the billed total for a bill (#674: the bill total stays as
  billed, and the entries path reads it), so the ledger read takes a bill's amount from the entry read
  model. The journal and the report total therefore differ by the shortfall of a short bill, by design.
- **D15 Bill journal key (#693, default applied).** A bill's journal key is its expense version plus its
  payable generation times 1,000,000 (`expenses.expenses.payable_ledger_generation`, migration 00106).
  Generation 0 keeps the plain version, so existing keys do not change. Every change of the shortfall
  moves the generation by one, and the journal reverses the live posting under its key and posts the
  new one (`resyncLedgerEntryTx`). A key never repeats, so a shortfall that returns to an earlier value
  posts a new entry. The generation moves only when a journal reposter re-posts (`WithLedgerReposter`,
  wired in `internal/app/run.go` by `expenses.NewLedgerJournalReposter`); without one the journal and the
  key stay as they were.
- **D16 Person detail (#836, default applied).** A person is posted only on the natures whose account takes
  person detail (5201 staff, 3101 owner, 2201 held for others; D6). The person of any other nature
  (operating, cost of sales, tax, assets, financing, sales, other income) is not journaled. The person
  stays on the entry record for the reports.
- **D17 Advance party (#836, default applied).** An advance (nature financing, account 1210) with no
  counterparty takes its employee as the party. The 1210 account is party detail only, so the employee is
  the party line and not the person.
- **D18 Residual skipped shapes (#836).** The journal still skips these shapes, with their reasons in the
  backfill stats. None is in the Fryto fixture, so the parity test does not cover them: an unpaid entry
  with no party and no payment (no money side, D12); a split payment of a non-bill entry (its money is
  not one line, only a single payment is journaled); a cheque-linked payment (Q4); a draft (the entries
  path excludes drafts too). The parity claim holds for the fixture only.
- **D19 Deployment caveat (#693).** A bill journaled before this change with a non-zero shortfall keeps
  the total it was posted at (generation 0). Its next change reverses the payable, not the total, so
  the pair is not mirrored. Before this runs in production, bills with a shortfall and a journal entry
  need a one-off repair (re-journal at the current payable under generation 0 after reversing the total).

## 7. Open questions for the owner

Q1 is the first thing to settle, because slice 2 depends on it.

**Q1. Double posting when a bill is paid at once.** Under D2 an entry with a party is always a bill.
Paying at the counter is therefore two records: the bill (E-row, Cr payable) and the payment (P1,
Dr payable, Cr money). Slice 2 must never post the money on the bill as well. The rejection
(`ErrMoneyOnBill`) enforces this inside the posting function, but the write path must also send
the bill with no money account. Confirm that a supplier bill is always a bill, paid or not.

**Decided 2026-12-08 (Q1).** A supplier bill is always a bill, paid or not. The write path never posts money on the bill.

**Q2. Financing in and advance settlement.** Design section 3 gives financing in the meaning
"borrow, get repaid or deposit back". The brief said "Cr 2xxx payable". An employee repaying an
advance would then never clear the 1210 receivable. This contract uses one account for both
directions (1210), so a repayment credits 1210 (E15). The settlement of an advance through a payslip
is a non-cash financing in: there is no money side. Proposed rule: Dr 2101 (employee, salary
payable), Cr 1210 (employee), with no money line. The current code requires a money account on
E15, so the settlement has no rule yet. Confirm the proposal.

**Decided 2026-12-08 (Q2).** A settlement of an advance through a payslip posts debit 2101 (employee, salary payable) and credit 1210 (employee), with no money line. **Built** (`postEntry` in `ledger/post.go`, `loadLedgerEntry` in `expenses/ledger_post.go`, `SettleAdvanceTx` in `expenses/payslip_advances.go`).

**Q3. Other income in the other direction.** Design section 3 gives "—" (no meaning). The code
refuses it (E8). The brief said to mirror. Confirm that other_income out is refused, or name the
meaning (a correction of other income would normally be a sales-style refund).

**Decided 2026-12-08 (Q3).** An "out" record in other income is refused. No meaning is named. Not built yet in the category rules.

**Q4. Cheques.** A cheque posts nothing when written or received. Its payment posts when it
clears, through the linked payment. Iranian practice may hold notes payable and receivable until
clearing. Confirm which applies, and whether a cheque issued but not delivered has any posting.

**Decided 2026-12-08 (Q4).** A cheque posts when it clears, through its linked payment. **Built** (`loadLedgerPayment` in `expenses/ledger_post.go`, `applyChequeTransitionMoneyEffectTx` in `expenses/store_cheques.go`). The case of a cheque issued but not delivered is not decided.

**Q5. Personal account direction (D5).** Confirm that a payment from a personal account is a
liability to the holder (2210), not an asset as the brief said.

**Decided 2026-12-08 (Q5).** A payment from a personal account is a liability to its holder (2210), as D5 says.

**Q6. Owners' current account (D1).** Confirm that withdrawals and contributions share one
account (3101), or whether drawings and capital must be separate accounts. Separate accounts
would break the one-account-per-nature rule and need a different rule for the nature.

**Decided 2026-12-08 (Q6).** Withdrawals and contributions share one account (3101), as D1 says.

**Q7. Asset sale on credit.** A sale of equipment to a buyer on credit has no rule (the record
needs a money account). Confirm whether it needs a receivable from the buyer, and which account.

**Decided 2026-12-10 (Q7).** Asset sale on credit is allowed and posts a receivable to the counterparty party: Dr 1201 (party), Cr 1301 (E13b). **Built** (`natureRules[NatureAssets].BillOnOther` in `ledger/chart.go`, `postEntry` in `ledger/post.go`, `loadLedgerEntry` in `expenses/ledger_post.go`).

**Q8. Refunds against a party.** A credit note on a bill (E7, E12) uses the payable or receivable.
Confirm this is what the owner expects for supplier and customer credit notes.

**Decided 2026-12-08 (Q8).** Supplier and customer credit notes use the payable or the receivable (E7, E12).

**Q9. Account names.** The Persian and English names in section 2 are drafts. Confirm them with
the accountant before the export mapping (slice 4).

**Q10. Day-close cash over or short.** Confirm the entry type and category the day close writes
(section 5), so the posting can be checked against it in slice 2.

**Q11. Per-account detail.** D8 adds the money account id to lines. Confirm, because the brief did
not list it.

## 8. Mismatches between the sources

- The issue puts the code in `apps/api/internal/modules/finance/`. The brief puts it in
  `apps/api/internal/modules/ledger/`. This package follows the brief. ADR-088's `enforced_by` path
  points at `finance/`. Either the issue or the ADR should be corrected.
- The issue says the payroll rows are "pending M6". The brief says M6 is on `main`. The payslip and
  tip payout code is on `main`, so section 5 treats both as present.
- The issue says "no test run before merge". The brief asks for unit tests. The package is pure and
  its tests need no database, so the tests were run.
