---
title: Money domain model — entries, natures, sites, parties, cheques, valuation
status: accepted
date: 2026-11-26
revised: 2026-11-27 (revision 3)
owner_review: accepted 2026-11-28
scope: falak (finance, sales, people, inventory, core)
---

# Money domain model

Status: **accepted 2026-11-28, revision 3**. Core money domain primitives—entries, payments, allocations, cheques, and the hidden ledger—are built (see `docs/product/money-domain.md` and `docs/product/known-gaps.md` for current implementation status and remaining gaps). Revision 1 (2026-11-26) answered the owner's finance requirements list for Fryto. Revision 2 replaced kinds with three entry types and ten natures, and added identity, cross-module consistency, version history and an IAM assessment. Revision 3 records the owner's second round of answers (section 0) and adds drafts, discrepancies, the valuation snapshot, the day close purpose, cheques, assets, imports and the date and time rule. Companion documents: `2026-11-27-iam-design.md` (permissions, roles, capabilities) and `2026-11-27-assets-module.md`. The owner accepted every decision on 2026-11-28; each becomes an ADR (section 28).

## 0. Owner answers

Round 1 (2026-11-26):

| # | Question | Answer | Effect on the design |
| --- | --- | --- | --- |
| 1 | Persian name for Site | «مرکز» | Site = «مرکز» everywhere. |
| 2 | Which locations are sites | Today's data is seeded and fake. | Every organization gets «مرکز اصلی»; every location belongs to one site (section 9). |
| 3 | Paying from a personal card | The business can owe someone. | Personal money accounts and a current account per person (section 7). |
| 4 | How tips are split | Unknown. | Tips go to a person or to "shared", split at payout (section 8). |
| 5 | Per order or daily close | Both; never force per-order entry. | Day close is the default grain (section 17). |
| 6 | Payment methods | Many, some integrated later. | Closed method list; owners add accounts and channels (section 17). |
| 7 | Equipment threshold | Not clear at first; then "assets are really useful". | Assets module; the threshold idea was replaced by a checkbox (answer 32). |
| 8 | Fiscal year | Jalali calendar year, every tenant. | Fixed. |
| 9 | Several legal entities | Unknown. | Not built (section 24). |
| 10 | Second approver | Not now. | Not built; drafts keep the seam (section 14). |
| 11 | VAT | Unknown. | Not built; seam kept (section 24). |

Round 2 (2026-11-27):

| # | Topic | Answer | Effect on the design |
| --- | --- | --- | --- |
| 12 | Assets | Track them; reject later if owners don't want it. | Separate `assets` module, removable without touching other modules (section 19, assets module doc). |
| 13 | Cheques | Must be in the system. | Issued, received and guarantee cheques (section 18). |
| 14 | IAM | Solid and professional; managers manage users and permissions; the UI shows pages and fields per user. | IAM design doc; capability manifest and form builder. |
| 15 | Day close | Why? | Explained (section 17). |
| 16 | Tip box | Asked for the better design. | A separate cash box «صندوق انعام» per site (section 8). |
| 17 | Staff recording expenses | Yes, managed by permissions. | `finance.entries.write.own` with an optional amount limit (IAM doc). |
| 18 | POS and existing software | POS used; integration deferred; existing web finance software may be connected later by reading its requests. | One import pipeline; adapters later (section 20). |
| 19 | Who records a receive | Permissions decide; UI follows permissions. | Receive is inventory's; supplier picker rule (section 11); UI from capabilities (IAM doc). |
| 20 | Billed vs received | Trust the receive, but manageable. | Discrepancy entity (section 15). |
| 21 | Drafts | What are they? | Defined (section 14). |
| 22 | Prices | Keep prices per bill, order and entry, with USD and gold equivalents at that time. | Valuation snapshot (section 16). |
| 23 | Date pickers | Some need the hour. | Date and time rule (section 21). |

Round 3 (2026-11-28): the owner accepted every decision in section 28.

| # | Topic | Answer | Effect on the design |
| --- | --- | --- | --- |
| 24 | Paying with cheques | Asked whether payments by cheque are possible. | Yes: a cheque is a payment method; an issued cheque pays supplier bills and a received cheque settles what a customer owes; money moves when it clears (section 18). |
| 25 | Day cut-off hour | Asked what it means and whether it is needed. | One organization setting, default 04:00, with an optional per-site override; nobody sees it unless they change it (section 17). |
| 26 | Purchase with no receipt | Allowed without a photo. | No attachment is required; such entries are flagged "no receipt" in reports. |
| 27 | Tips paid as food | Unknown. | Default: a tip payout "in kind"; the food's menu value is a sale paid from the tip balance. Changeable later. |
| 28 | Delino settlement | Unknown. | Commission and settlement delay are channel settings, filled in when known. |
| 29 | Reference units | USD and gold. | Default units: USD and 18-karat gold per gram (section 16). |
| 30 | Site manager inviting staff | Everything should be a configurable permission; the UI shows pages and hides, shows read-only or lets edit each field per person. | Decided by roles in IAM: the default site manager role may invite within its site; an owner who wants otherwise uses a clone of the role without it. Field states follow permissions (IAM doc section 7). |
| 31 | Cashier amount limit | 10,000,000 toman, configurable. | Default `max_amount` on the cashier grant; changeable per assignment. |
| 32 | Asset threshold | No amount threshold; a simple checkbox. | Bill lines have «ثبت به‌عنوان دارایی»; categories of nature `assets` tick it by default (section 19). |
| 33 | Second factor | Optional; an admin can turn it on; the system admin manages admins and their sign-in security. | Per-member and per-role requirement set by admins; the owner manages admins' sign-in security (IAM doc section 10). |
| 35 | Month-end cost of goods | Not answered. | Default: periodic cost of goods (opening stock + purchases − closing count) until perpetual valuation exists. |

## 1. Summary

**One entry shape for every money event.** R&D, rent, salary, a tip payout and a supplier bill are
all the same record: a date, an amount, an account, a counterparty, a site, a category, a
description, attachments. What changes between them is never the shape. It is three small things:

| Layer | Who owns it | Size | Decides |
| --- | --- | --- | --- |
| **Entry type** | System, closed | 3 (+3 system) | Which way money moved: in, out, or between our own accounts. |
| **Nature** | System, closed | 10 | What it means for the business: cost, asset, owner, loan, money held for staff… Reports and accounting are built on natures only. |
| **Category** | Tenant, open | any | The tenant's own words, as a tree. Each category has one nature. Optional: a standard category for benchmarks. |

Everything else in this document hangs off that split: tenants get their own vocabulary, every
report works for every tenant, and no per-tenant code, table or report is ever needed.

Revision 3 adds: drafts (section 14), discrepancies (section 15), the USD and gold valuation snapshot (section 16), the purpose of the day close (section 17), cheques (section 18), the assets module (section 19, with its own design doc), imports (section 20) and the date and time rule (section 21). Permissions and the IAM model moved to their own design doc, `2026-11-27-iam-design.md`, which holds the one permission catalog every other document uses.

## 2. Entry types: how many?

The owner asked whether two types, in and out, are enough. They are not quite: three are needed
for users, and three more exist only for the system.

| Type | fa | Our accounts touched | Counterparty | Example |
| --- | --- | --- | --- | --- |
| `out` | پرداخت / هزینه | one (money leaves) | usually | Rent, salary, chicken, R&D, owner draw |
| `in` | دریافت | one (money arrives) | sometimes | Day's sales, a refund from a supplier, owner puts money in |
| `transfer` | انتقال | two (one out, one in) | never | Cash box to bank, POS settlement, Snappfood payout, card to card between our cards |
| `opening` | مانده اول دوره | one | — | System: a money account's balance on the day the tenant starts. |
| `adjustment` | تعدیل | one | — | System: the difference found by a cash count or a bank statement (section 7); it resolves a discrepancy (section 15). |
| `reversal` | ابطال | mirrors the original | mirrors | System: voiding an entry writes its mirror; nothing is deleted. |

**Why transfer must be its own type.** A transfer is not an out followed by an in. If it were, a
cash deposit to the bank would show as a cost and an income of the same amount, inflating both, and
a mismatch between the two halves would leave money vanishing. A transfer is one entry with two of
our accounts, no counterparty and no nature, and it can never change profit. A transfer may carry a
fee (the bank's charge, Snappfood's commission): the fee is a separate line with the `operating`
nature, so "sent 10,000,000, received 9,700,000" is a transfer of 9,700,000 plus a 300,000 cost.

**Unpaid bills are not a fourth type.** An `out` entry can be paid now, partly, or later (section
6). Recording an entry and moving money are two facts; the type describes the entry.

## 3. Natures: the closed set

Ten natures cover every money event of a restaurant (and of most small businesses). Every one has a
fixed place in the reports, so a report written once works for every tenant.

| # | Nature | fa | Normal direction | The other direction means | In profit? |
| --- | --- | --- | --- | --- | --- |
| 1 | `sales` | فروش | in | refund or sales correction (اصلاح فروش) | yes |
| 2 | `cost_of_sales` | مواد اولیه و بسته‌بندی | out | supplier refund or return | yes |
| 3 | `staff` | پرسنل | out | an employee repays an overpayment | yes |
| 4 | `operating` | هزینه‌های جاری | out | refund of a cost | yes |
| 5 | `other_income` | سایر درآمدها | in | — | yes |
| 6 | `tax` | مالیات و عوارض | out | tax refund | yes |
| 7 | `assets` | دارایی و تجهیزات | out = buy | sell (فروش تجهیزات) | no |
| 8 | `owner` | شرکا | out = withdrawal (برداشت) | contribution (آورده) | no |
| 9 | `financing` | وام، ودیعه، مساعده | out = lend, repay, deposit | borrow, get repaid, deposit back | no |
| 10 | `held_for_others` | امانی (انعام) | in = received for staff | out = paid out to staff | no |

The rule "the other direction means a refund of that nature" keeps the set at ten instead of twenty.

**The fixed report** (same for every tenant; tenant categories appear as rows inside each section):

```text
  Sales (in)                         فروش
− Sales refunds (sales, out)
= Net sales
− Cost of sales                      بهای مواد            → food cost %
= Gross profit
− Staff                              پرسنل                → labor cost %
− Operating                          هزینه‌های جاری
= Operating profit
+ Other income
− Tax
= Net profit                         سود خالص

Outside profit (cash flow): assets, owner, financing, held for others, transfers.
```

Food cost % and labor cost % are the two numbers every restaurant owner watches. They are only
correct if tips are not staff cost, equipment is not operating cost, and owner draws are not costs at
all — which is what the natures guarantee.

A purchase of nature `assets` also creates draft assets in the assets module (section 19).

## 4. Categories: the tenant's words

### 4.1 How closed natures and open categories live together

The owner was right that "admin defines everything" is a disaster for multi-tenant reports. The
answer is a contract with four rules:

1. **Behavior never hangs on a label.** Code, reports and permissions only ever read the nature, the
   entry type and the core fields. No `if category == "rent"` anywhere. A category is data for
   people, not for code.
2. **Every category has exactly one nature**, set when it is created. Children inherit the parent's
   nature and may override it. Once an entry uses a category, its nature is locked; to change it,
   the owner creates a new category and archives the old one (or a support action reclassifies
   history with an audit record).
3. **A category can only tighten existing core fields, never add meaning.** It can say "person is
   required", "site is optional", "item lines are shown", "a photo is required", "the period
   covered is asked". It cannot invent a field that reports or accounting would need to understand.
4. **Custom fields are for people, not for reports.** A tenant may add extra fields (ADR-053
   `extras`: a meter number on electricity bills, a plate number on logistics). They are shown,
   searched, filtered and exported. They are never summed by a system report.

**Standard categories (optional, for the network).** Manova keeps a global list of standard
categories (rent, electricity, gas, water, meat and poultry, bread, packaging, cleaning supplies,
repairs, marketing, R&D…). A tenant category may map to one. Tenants never have to see it: industry
templates set it. It is what makes cross-tenant benchmarks and accountant exports possible without
reading tenant labels.

### 4.2 How deep

| Limit | Value | Why |
| --- | --- | --- |
| Entry types | 3 user + 3 system | Section 2. |
| Natures | 10, closed, changed only by a Manova release | Reports and accounting. |
| Category depth | 3 levels | Deeper trees are never used on a phone. |
| Category toggles | 6: counterparty, person, site, item lines, attachment, period | They only change required/optional/hidden on core fields. |
| Custom fields | up to 10 per organization, ADR-053 `extras` | Display, filter, export. |

### 4.3 The restaurant template

A new tenant picks an industry template; the restaurant template is the owner's list, normalized.
Labels are editable afterwards.

| Nature | Categories (fa) | Toggles (counterparty / person / site / item_lines / attachment / period) |
| --- | --- | --- |
| `sales` | Sales come from day closes and orders, by channel (section 17). Category: «اصلاح فروش» for corrections. | `sales_correction`: optional / hidden / optional / hidden / optional / hidden |
| `cost_of_sales` | «مواد اولیه» › «خوراکی» (گوشت و مرغ، نان، سبزیجات، نوشیدنی…), «بسته‌بندی و یکبار مصرف» (ظروف، قاشق و چنگال، کیسه) | optional / hidden / optional / optional / optional / hidden |
| `staff` | «حقوق»، «اضافه‌کار و پاداش»، «بیمه کار» (سهم کارفرما)، «غذای پرسنل» | `salary`, `overtime_bonus`, `employer_insurance`: hidden / required / optional / hidden / optional / optional; `staff_meals`: optional / required / optional / optional / optional / hidden |
| `operating` | «اجاره»، «انرژی» › «آب»، «برق»، «گاز»، «لجستیک»، «تعمیرات و نگهداری» (نقاشی، تاسیسات)، «شوینده و بهداشتی»، «لوازم مصرفی» (منگنه…)، «تحقیق و توسعه»، «بازاریابی»، «کارمزد بانک و پلتفرم»، «خدمات» (حسابداری، نرم‌افزار)، «بیمه اموال»، «سایر» | `rent`, `utilities`, `water`, `electricity`, `gas`: optional / hidden / optional / hidden / optional / optional; `logistics`: optional / optional / optional / hidden / optional / hidden; `repairs_maintenance`, `services`, `rd`, `marketing`, `cleaning_supplies`, `consumables`: optional / hidden / optional / optional / optional / hidden; `bank_platform_fees`, `property_insurance`, `other`: optional / hidden / optional / hidden / optional / hidden |
| `other_income` | «سایر درآمدها» | optional / hidden / optional / hidden / optional / hidden |
| `tax` | «مالیات بر درآمد»، «عوارض شهرداری» | optional / hidden / optional / hidden / optional / optional |
| `assets` | «تجهیزات»، «بازسازی و طراحی داخلی» | optional / hidden / optional / optional / optional / hidden |
| `owner` | «برداشت مدیر»، «آورده شرکا» | hidden / required / hidden / hidden / optional / hidden |
| `financing` | «رهن و ودیعه»، «وام»، «مساعده پرسنل» | `deposit_lease`, `loan`: optional / hidden / optional / hidden / optional / optional; `staff_advance`: hidden / required / optional / hidden / optional / hidden |
| `held_for_others` | «انعام» | hidden / optional / optional / hidden / hidden / hidden |

R&D is the owner's own example: it is simply the category «تحقیق و توسعه» with the `operating`
nature. Amount and description, nothing special — exactly as the owner said.

## 5. The entry

```text
entries(id, org_id, type: in|out|transfer|opening|adjustment|reversal,
        occurred_at (instant, section 21), recorded_at (instant), period_from?, period_to?,
        site_id?, category_id?  (null only for transfer and system types),
        counterparty_party_id?, person_party_id?,   -- who was paid / who it was for or who handled it
        description, total_minor_units, currency,
        status: draft|posted|void (section 14),
        source_module?, source_type?, source_id?, source_version?,   -- section 12
        recorded_by, version, extras)
entry_lines(id, entry_id, category_id?, description, site_id?, item_id?, quantity, unit,
            amount_minor_units)                      -- optional; one implicit line when absent
entry_allocations(entry_id | line_id, site_id, percent)   -- one bill, several sites
attachments(id, org_id, owner_type, owner_id, file_id, kind, caption, sha256)   -- many, captioned
```

- The nature is never stored on the entry; it is read from the category. Reports join the category.
- Today's `expenses.expenses` row is an `out` entry. Its lines, extras, revisions and payment ledger
  carry over (section 26).
- The owner's lists of fields per category («مبلغ کل», «دریافت کننده», «پرداخت کننده», «تاریخ و
  ساعت», «توضیحات», «رسیدها: عکس + توضیحات») are all core fields; a category only toggles which are
  required.
- Every posted entry and entry line stores its valuation snapshot (section 16).

## 6. Bills, payments and spreading a payment

The owner confirmed the feature: record one payment to a supplier and let the system spread it
across that supplier's open bills.

```text
payments(id, org_id, money_account_id, direction, amount_minor_units, paid_at, method,
         counterparty_party_id?, payment_detail_id?, reference, note, idempotency_key,
         voided_at, voided_by, void_reason)
payment_allocations(id, payment_id, entry_id, amount_minor_units)
```

- An `out` entry is **open** while its allocations sum to less than its total. Paid, remaining,
  partial and overdue are derived from allocations, as the expense payment ledger does today.
- **Spread:** "Pay supplier" takes an amount and allocates it to that supplier's open entries,
  oldest due date first. The user sees the proposed split and can change it before saving.
- **Money left over** after every open bill is covered stays unallocated: a prepayment (advance) to
  that supplier. The next bill from the same supplier offers to consume it.
- **Paying at the moment of the bill** (the usual case) is one screen: the entry and a payment fully
  allocated to it, saved together.
- A payment allocates to entries of one counterparty only. Voiding a payment voids its allocations.

## 7. Money accounts and balances

Our money accounts: `cash_box` (صندوق, per site), `petty_cash` (تنخواه, held by a person),
`bank_account`, `bank_card`, `pos_terminal`, `marketplace` (Snappfood), `personal` (someone's own
card used for the business). The counterparty's card or IBAN is a payment detail of the party, not a
money account.

**Do we keep a balance?** We never store it; we derive it from entries, payments and transfers,
like today's paid totals. The real question is what happens when money moves outside Falak.

- **Yes, the goal is that everything is logged**, and the product should make logging cheap enough
  that people do it: a day close in one screen, photo-first entries, "same as last month" for rent.
- **But never assume it.** Each account can be **reconciled**: the user types the real balance (cash
  counted in the box, the bank app's balance). The difference is shown, and saving it creates an
  `adjustment` entry with a required reason. The account shows "last reconciled 3 days ago,
  difference 120,000 toman".
- The finance home shows accounts not reconciled for a while and growing differences. That is how
  the product teaches complete logging without blocking anyone.
- Later: bank statement import (section 20) matches lines to entries and proposes drafts for the rest.
- Balances never include uncleared cheques; an account shows "balance" and "balance after due cheques" (section 18).

**Personal accounts** (answer 3). A payment from a `personal` account means the business now owes
the holder. Falak tracks a **current account per person** (حساب جاری): money the business owes
them (they paid for it) or they owe the business (they took an advance or drew money). It is the
`owner` nature for owners and the `financing` nature for anyone else, and its balance is shown on the
person's page.

## 8. Tips: separate from salary?

**Yes — separate when it is recorded, merged when it is paid.**

Tips are a different kind of money. Salary is a cost of the business. A tip is the customer's money
that the business only holds for staff. If card tips were booked as sales and their payout as salary,
both sales and labor cost would be inflated by the same amount: profit would not change, but labor
cost %, the second most watched number, would be wrong, and so would any "sales per site" report.

How tips actually appear in a restaurant, and how Falak records each:

| How the tip arrives | Money passes through | Recorded |
| --- | --- | --- |
| Cash, handed straight to the waiter | no business account | Optional memo only (who, how much), for fairness and KPI. Never touches a balance. |
| Cash into the shared tip box | the tip box (a `cash_box`, «صندوق انعام») | `in` entry, nature `held_for_others`. |
| Card, added to the bill on the POS | our bank account | `in` entry, nature `held_for_others`, or a field of the day close. |

When it is recorded: **at the moment it happens is ideal, at the day close is enough.** The day
close (section 17) has one "tips" field per payment method. That fits how the owner's staff work
today (paper at the end of the day) and loses nothing.

Who it belongs to (answer 4 was "unknown"): every tip is either for **one person** or **shared**.
Shared tips are split **at payout**, not at recording, by whatever rule the manager uses that week
(equal, by hours, by hand). The design does not need the owner's rule in advance.

Paying out: either a separate "pay tips" `out` entry (nature `held_for_others`), or, once payroll
is connected, a "tips" line in the payroll run that pays them with the salary. Either way the tips
balance per person goes to zero, and salary stays salary.

**The tip box is its own cash box** («صندوق انعام», one per site), even when the money sits in the same drawer: tips are not the business's money, so mixing them makes every cash count ambiguous. The day close counts the two boxes separately. Tips paid as food are open question 4.

## 9. Sites («مرکز») and locations

- Every organization gets one site on provisioning, «مرکز اصلی». Single-site tenants never see the
  word.
- Every inventory location belongs to exactly one site (`site_id NOT NULL`); the location tree lives
  inside a site. «انبار بالا» is a location of «شعبه سلمان».
- Site types are a closed list with open names: branch (شعبه), production (کارگاه، آشپزخانه مرکزی),
  warehouse (انبار مرکزی), office (دفتر), virtual (برند آنلاین).
- A site is an access scope (section 23), a money dimension (`site_id` on entries and lines,
  optional: empty means the whole business) and a place for engagements (section 10).
- Sites belong to a core module, not to inventory: finance and people need sites even when a tenant
  does not subscribe to inventory.

## 10. Parties and identity

### 10.1 Party, user and member are three different things

| Concept | Lives in | What it is | Can exist without the others |
| --- | --- | --- | --- |
| **Account** (user) | Orbit Auth `users` | A login: mobile, email, username, password or Google. Global, one per human. | Yes: someone with a Falak account and no business data yet. |
| **Member** | Orbit Auth memberships + Falak roles | An account that belongs to this organization, with a tier and roles. | No: needs an account. |
| **Party** | Falak, tenant data (new) | Someone or some company this business deals with: staff, supplier, landlord, courier, owner, customer, tax office. Name, national code, phone, payment details. | Yes: most parties never sign in. |

Orbit Auth has **no placeholder person**: every `users` row is a login-capable account, and an
invitee exists only as an invitation row until accepted (scout of `orbit/orbit-auth`, migrations
001–019, `application/invites.go`). So the party directory cannot live in Orbit Auth. It also should
not: ADR-059 keeps IAM a narrow bounded context, and a supplier's IBAN is business data, not
identity.

### 10.2 How they connect

```text
parties(id, org_id, kind: person|organization, display_name, first_name, last_name,
        national_code, legal_name, national_id, economic_code, mobile, email,
        user_subject?,      -- Orbit user id, set when this party is (or becomes) a member
        is_active, extras)
party_roles(party_id, role, since, until)     -- staff, supplier, customer, landlord, owner, courier, authority
party_payment_details(id, party_id, kind: card|iban|account, value, bank_code, holder_name, is_default)
engagements(id, party_id, site_id?, type, position, starts_on, ends_on, insured, insurance_number?)
```

- **A party that never signs in** is complete as it is: staff paid in cash, a supplier, the landlord.
- **A party who signs in later.** From the party's page, a manager taps "invite to Falak". The
  existing phone or email invitation is sent with the party id attached. When it is accepted, the
  Falak invitation consumer (`apps/api/internal/modules/identity/invites.go`, which already records
  the invite's contacts) sets `parties.user_subject`. From then on the member and the party are the
  same human in every list.
- **Never link by phone match alone.** A phone number can be recycled; linking always goes through
  an invitation that names the party, or an explicit "this member is this party" action by a manager.
- **A member who is not a party yet** (an admin invited directly) gets a party created on acceptance
  with role `staff`, so every member has exactly one party.
- **Names are Falak's.** Falak already keeps the display name itself (`identity.access_subjects
  .display_name`; Orbit tokens carry no name). The party becomes that source of truth.
- **One human, several businesses**: two parties in two organizations, both linked to the same
  Orbit subject. That is what makes the staff "Me" space possible later (section 25), without any
  shared row between tenants.
- Today the same idea is scattered as plain-text subject columns with no foreign key:
  `expenses.accounts.holder_subject`, `employee.subject` in the People document, `stock_movements
  .operator_id`. They converge on `parties.user_subject`.

### 10.3 Engagement («نوع همکاری»)

Collaboration type is on the engagement, not on the person: time-bounded, per site, with a closed
type and open label (`full_time`, `part_time`, `hourly`, `daily`, `contractor`, `intern`,
`partner`). The People module's employee becomes a party with an engagement and a pay profile.

What a member may do (roles, scopes, field visibility) is in the IAM design doc.

## 11. Cross-module consistency (buying chicken)

The owner's example: a supplier delivers 50 kg of chicken. Inventory must show 50 kg received into
«سردخانه» at «شعبه سلمان»; finance must show a bill of 12,000,000 toman owed to the supplier, and
later its payment. The two must never silently disagree.

**What the code allows today.** The demo runs `cmd/inventory` (10110) and `cmd/expenses` (10111) as
separate processes with separate connections, and modules read each other only through Go ports
that have an HTTP strategy in split mode (`expenses.ItemPort`, `identity.HTTPClient`). Inventory
already has idempotent batches (`inventory_movement_batches.request_id UNIQUE` + `request_hash`).
Expenses already writes events through a transactional outbox (`public.outbox_events`, migration
`00032`, `internal/platform/outbox`, subject `payments.payment.created`) and metering already
consumes with an inbox table (`metering.processed_events`, keyed by envelope id).

**Options.**

| Option | How | Verdict |
| --- | --- | --- |
| (a) One transaction | A "purchase" flow calls both modules' stores inside one `*sql.Tx`. | Rejected. It works only in `cmd/all`, breaks the split processes already deployed, puts inventory's row locks (`lockItems`, `lockLocations`) inside finance's transaction, and turns ADR-052's "extraction is a deploy decision" into a rewrite. |
| (b) Events, eventual consistency | Each module commits its own fact plus an outbox event; the other consumes idempotently and records its own fact and a link. | **Recommended.** Uses what exists; each side stays the only writer of its tables. |
| (c) Saga with compensation | An orchestrator runs steps and undoes earlier ones on failure. | Not needed. Both facts are independently true (goods did arrive; money is owed), so a failure is flagged for a person, not rolled back by a machine. Option (b) is a two-step choreography with "needs attention" instead of compensation. |

**One owner per fact.** Inventory owns *what arrived, how much, where*. Finance owns *what is owed,
to whom, at what price*. Neither writes the other's fact. A "purchase" is not an entity; it is a
link between a receive batch and a bill (the classic receipt/invoice match, without purchase
orders for now).

**Two entry paths, both needed in a restaurant.**

1. **Bill first** (the manager has the invoice when the goods arrive). The finance command
   `record purchase` takes bill lines; each item line may carry receive allocations
   (`location_id`, `quantity`). Before committing, finance calls a read-only inventory port
   `ValidateReceive(lines)` (item active, location active, storage compatible, module enabled), so
   nearly every rejection happens at submit, in the same screen. Finance commits the bill and the
   event `finance.purchase.posted` in one transaction. Inventory consumes it and records a receive
   batch whose `request_id` is a UUIDv5 of `(org, bill id, bill line id, allocation index)`, so a
   redelivered event cannot double the stock. Inventory emits `inventory.receive.recorded` with the
   source ref; finance stores the link and the line's received quantity. Until then the bill line
   shows «در انتظار ثبت در انبار»; with a 500 ms relay this is about a second.
2. **Receive first** (shift staff at the back door, no finance permission). Inventory's Receive
   flow gains an optional supplier (party) and an «فاکتور بعداً می‌آید» flag. It emits
   `inventory.receive.recorded`. Finance projects it into **«دریافت‌شده، بدون فاکتور»**
   (goods received, not billed), valued at the item's last bill price for accrual reports. When the
   manager enters the bill, they pick the matching receives; linking writes only in finance.
   Inventory is not called again.

**Rules for mismatch, edit and void.**

- **Billed quantity and received quantity are two facts.** A posted bill line keeps `billed_qty`;
  its `received_qty` is the sum of linked receives. A difference (20 kg billed, 19.5 kg received)
  is shown as a variance on both sides and listed in "needs attention". The user resolves it in the
  owning module: an inventory adjustment, a supplier credit note in finance, or "accept variance"
  with a note. Nothing edits the other side automatically.
- **Edits do not propagate after posting.** Only creation crosses modules. Editing a posted bill's
  price changes money only. Correcting a quantity is an inventory adjustment movement (inventory is
  already append-only; it never edits a movement).
- **Voiding the bill does not reverse stock.** The chicken physically arrived and may already be
  cooked. The void unlinks: the receives return to «بدون فاکتور». If the goods were sent back, that
  is an inventory `return_to_supplier` movement (a new receive-reversal action) plus a finance
  credit note, linked to each other like any purchase.
- **A refused receive** (location deactivated between validation and consumption, storage mismatch)
  marks the bill line «ثبت انبار ناموفق» with the inventory error code; the manager fixes the
  allocation and finance emits a new event for that line only.
- **Partial delivery:** one bill line links to several receives across days. **Weekly invoice:** one
  bill links to many daily receives. **One delivery, two bills** (meat and packaging from one
  supplier): one receive batch links to two bills. Links are many-to-many at line level.

**Module not enabled.** Inventory without finance: receives work as today; events are still written
(cheap). When finance is turned on, the owner may import unbilled receives from a chosen date.
Finance without inventory: bill lines are free lines; `ValidateReceive` answers
`module_not_enabled`, so the allocation fields are hidden, and no event asks inventory for anything.

**Idempotency, twice.** Every consumer keeps an inbox table `<schema>.processed_events(envelope_id
PRIMARY KEY, org_id, processed_at)` written in the same transaction as its effect (the metering
pattern), and every derived write has a deterministic key (`request_id` for batches,
`idempotency_key` for payments). Either alone is enough; together they survive a replay from
backup.

**UI, both ways.** The bill sheet shows «دریافت: ۳۰ از ۵۰ کیلوگرم · سردخانه · ۲ دریافت»; the receive
sheet shows «فاکتور ۱۲۳ · مرغ‌فروشی امین · ۱۲٬۰۰۰٬۰۰۰ تومان · پرداخت‌نشده». Both come from the link
plus `Describe` (next section), each line a link to the other sheet when the viewer has access.

**Cost of goods, later.** Today inventory carries no cost (its spec says so; `items.cost_per_unit`
is an unused seed column). When finance links a receive to a priced bill line it emits
`finance.purchase.costed {receive_movement_id, unit_cost}`. Inventory, which owns valuation,
stores a cost layer per receive and values consumption and waste (moving average per item and
site first; FIFO only if a tenant needs it). It emits `inventory.usage.valued`, and finance posts
cost of goods. Before that exists, finance can report cost of goods the periodic way: opening stock
+ purchases − closing stock count, valued at last price, which is what most restaurants do on paper.

**Owner decisions (round 2).** Receive («ورود کالا») is an inventory action, `inventory.receive`. A holder of `inventory.receive` sees a supplier picker with names only; identifiers and prices need `parties.sensitive.read` and `inventory.cost.read`. When billed and received quantities differ, the receive is trusted and a discrepancy opens (section 15).

**Purchase discrepancies, as built (#622).** A bill line and an unbilled receive are judged again after each change commits: a bill is created, updated (including a line replacement) or voided, a receive is recorded, refused or voided, a receive is linked to or unlinked from a bill line, and once a day for unbilled receives. The expenses module only reads its own facts and asks the discrepancies module to judge them. The kinds and their rules are in section 15 (15.1 is the as-built summary); the code map is in `apps/api/docs/modules/discrepancies.md`. A discrepancy never changes the bill, the receive or the stock.

## 12. Source references across modules

**The reference.** One shared Go type in `internal/platform/refs`:

```go
type Ref struct {
    Module  string // "inventory", "finance", "sales", "people"
    Type    string // "receive_batch", "document", "document_line", "payroll_run"
    ID      uuid.UUID
    Version int64  // the source record's version when the ref was taken; 0 for immutable records
}
```

A record derived from another carries its source as columns, not JSON, so it can be indexed:
`source_module, source_type, source_id, source_version`. Journal entries, inventory batches created
from a bill, and finance documents created from a payroll run all use the same four columns.
`source_version` tells a reader whether the source changed after the derivation ("the payroll run
was revised after this posting").

**Links, not a shared table.** A shared `public.links` table would be one table written by every
module, the exact coupling ADR-052 forbids. Instead each module has its own
`<schema>.links(org_id, local_type, local_id, remote_module, remote_type, remote_id,
remote_version, relation, created_at, unlinked_at, unlinked_reason)`, and the shared `refs` package
owns the relation names: `derived_from`, `matches`, `settles`, `reverses`, `returns`. Each side
writes its own row when it creates or consumes an event, so "which bills does this receive have?" is
answered by inventory alone, and "which receives does this bill have?" by finance alone. This is
the same split as version history: shared code, module-owned tables.

**Drill-down without cross-module SQL.** Each module implements one port:

```go
type Describer interface {
    DescribeMany(ctx context.Context, refs []Ref) ([]Summary, error)
}
type Summary struct {
    Ref        Ref
    Accessible bool   // false: the caller may not see it; label is generic
    Label      string // "Bill 123 · Amin Poultry"
    Status     string // "posted", "void", "partial"
    Path       string // "/finance/expenses/…", the web route
    Amount     *Money // omitted when masked
}
```

`internal/app` registers one describer per module; in split mode it is an HTTP client to the
module's `/internal/refs/describe`. It runs with the caller's principal, so a payroll-derived
payment described to someone without `people.payroll.read` returns `Accessible: false` and no
amount. It is batch-shaped so a list of 50 rows costs one call per module.

**Voids and deletes.** Nothing is hard-deleted. A void emits `<module>.<type>.voided` carrying the
ref. Consumers follow one rule:

- A record that is **only a derivation** of the source follows it: when a payroll run is reversed,
  finance reverses the journal entry it posted from that run, automatically.
- A record that is **an independent fact** is flagged, never changed: a voided bill unlinks its
  receives and puts them back in «بدون فاکتور»; a reversed receive flags its bill line.

**Event envelope.** The bus envelope is `orbit-kit/messagebus.Envelope` (`id`, `type`,
`timestamp`, `correlation_id`, `trace_id`, `payload`, `metadata`). Falak conventions on top:
`metadata.org_id`, `metadata.actor_subject`, `metadata.schema` (`v1`); `id` is the consumer's
idempotency key; `correlation_id` is the user request that started the chain, so a bill, its
receives and its journal entry share one correlation id in logs. Payload carries `ref` (the
record that changed) and `source` (its own source, if any).

**Example: the chicken purchase.**

```json
{
  "id": "6f0c…",
  "type": "finance.purchase.posted",
  "timestamp": "2026-11-27T07:12:03Z",
  "correlation_id": "req-91ab…",
  "metadata": { "org_id": "461c…", "actor_subject": "u-manager", "schema": "v1" },
  "payload": {
    "ref": { "module": "finance", "type": "document", "id": "d-123", "version": 1 },
    "supplier_party_id": "p-amin",
    "site_id": "s-salman",
    "lines": [
      { "line_id": "l-1", "item_id": "i-chicken", "billed_qty": "50", "unit": "kg",
        "allocations": [ { "location_id": "loc-cold", "quantity": "50" } ] }
    ]
  }
}
```

| Table | Row |
| --- | --- |
| `inventory.inventory_movement_batches` | `request_id = uuidv5(org, d-123, l-1, 0)`, `action = receive`, `source = (finance, document, d-123, 1)` |
| `inventory.links` | `(receive_batch b-77) matches (finance, document_line, l-1)` |
| `finance.links` | `(document_line l-1) matches (inventory, receive_batch, b-77)` |
| `finance.journal_entries` | `source = (finance, document, d-123, 1)`: inventory asset 12,000,000 / payable to p-amin |
| `inventory.processed_events` / `finance.processed_events` | the two envelope ids |

**Refs used by purchase discrepancies, as built (#622).** A quantity record has the bill line as its source (`finance/document_line`), and a price record has the same line as a separate source (`finance/document_line_price`), so a price record never closes with a quantity record. The code names the bill's module `finance`, the design's name for expenses. An unbilled record has the receive as its source (`inventory/receive_batch`). Closing refs are stored as `resulting` rows: a quantity record closed by a receive names that receive batch, and an unbilled record closed by a bill link names that bill line as `finance/document_line`. Discrepancy refs are stored in the discrepancies module's own `discrepancy_refs` table, not in a shared `links` table. The expenses describer answers for both bill-line refs (`document_line`, `document_line_price`): a finance reader gets the bill's path and the line's label, anyone else gets a restricted summary. The inventory describer answers for `receive_batch`.

## 13. Version history and edit rules

**Do we need Google-Docs-like history?** Not the realtime part. Nobody co-edits a bill
character by character, and multi-cursor editing would cost months for no restaurant need. What
owners do need is the other half of Google Docs: **"who changed this, when, from what, and put it
back"**. In a small restaurant the person entering expenses is often the only check on the cash;
"the amount was 2,000,000 yesterday and is 2,800,000 today" is the fraud and error control the owner
will actually use. So: per-record history with diff and restore, yes; collaborative editing, no;
whole-workspace time travel, no.

Four different things, often confused:

| Layer | Question it answers | Falak mechanism |
| --- | --- | --- |
| Record revisions | What did this record look like at each step, and can I restore it? | `<entity>_revisions`, snapshot + diff (exists for expenses). |
| Audit log | Who did which action across the organization? | Settings and access changes: `identity.iam_audit` (exists). A cross-module activity feed reads revisions through ports, later. |
| Ledger immutability | Can money history change? | Never. Payments and journal entries are insert-only; corrections are voids and reversing entries. |
| Collaborative editing | Can two people edit at once? | No. Optimistic concurrency (`expected_version`, 409) is enough. |

**Edit rules by entity.**

| Entity | Rule | History |
| --- | --- | --- |
| Document, draft | Freely editable; deletable by its author or a manager, audited (section 14). | Revisions (cheap, keeps "who changed the draft"). |
| Document, posted | Editable through the revision path; each edit reverses the previous journal entry and posts the new one in the same transaction. Refused in a closed period (use a correcting document), and refused when the total drops below the amount paid (existing rule). | Revisions + restore. |
| Document, void | Terminal. No edit, no restore; "duplicate as new" instead. | The void is the last revision. |
| Payment | Insert-only; void once with a reason (trigger exists). | Recorded as `payment_recorded` / `payment_voided` on the document's history (exists). |
| Journal entry, posting | Insert-only, never voided directly; reversed by a new entry. | They are the history. |
| Inventory movement | Insert-only (exists); corrected by an adjustment. | They are the history. |
| Party | Editable (name, phone, notes). | Revisions. |
| Party payment detail (card, IBAN) | Immutable row; a change is a new row and deactivating the old, because payments point at the exact detail they used. | Rows are the history. |
| Category, money account, site | Label and notes editable; `kind`, currency and site type immutable once used. | Audit entry (before/after), no restore. |
| Configuration (templates, field config, roles, channels) | Editable. | Audit entry; config changes are reviewed like schema (ADR-053). |
| Day close | Editable until closed; reopening is an audited action. | Revisions. |
| Cheque | Details editable until delivered or received; status changes only through events (section 18). | Events. |
| Asset | Details editable; moves, status changes and disposal are events (section 19). | Events and revisions. |
| Valuation | Never edited; recomputed only when the amount or date changes, the previous one kept (section 16). | Revisions of its record. |
| Discrepancy | Open, then resolved or dismissed with a resolution; never deleted (section 15). | Its own record. |

**Restore on a posted document** is an edit: it applies the old snapshot through the same
validation path, appends a `restored` revision, reverses the current journal entry and posts the
restored one. Restore never touches payments, links, attachments or inventory, and it is refused in
a closed period. This is the existing expenses rule extended with the re-post step.

**The generic mechanism.** Keep the pattern that already exists, and make it cheaper to adopt:

- Shared code stays in `internal/platform/revisions` (action names, `Change`, `Diff` exist). Add a
  `Recorder` that, given a transaction, a table name and an entity's snapshot, locks, checks
  `expected_version`, diffs, appends the row and bumps `version`, so a new module adopts history in
  about fifty lines instead of copying `expenses/history.go`.
- Each module keeps its own `<schema>.<entity>_revisions` table with the shape in the handbook's
  "Version history" page (grants `SELECT, INSERT` only, forced row-level security, no `ON DELETE`).
  No shared history table, for the same reason as links.
- Revision reads apply the same masking as record reads (a payroll-derived document's history must
  not show salaries to a reader without `people.payroll.read`).
- Do not use `orbit-event-log` for this: it is an event-sourcing WAL in a separate `event_log`
  database, so a revision could not commit in the same transaction as the change.
- Promote `revisions` to `orbit-kit` only when a second product needs it (rule of two); until then a
  library with one user is a maintenance cost with no gain.

**Cost and retention.** One snapshot per change, about 1–2 KB of `jsonb`. A busy tenant with 20,000
documents a year and five changes each stores about 200 MB a year: negligible next to receipt
photos. Keep financial history for the life of the organization by default; a retention setting is
not worth building until a tenant or a law asks for one.

**Now versus later.** Now: the `Recorder` helper, revisions on documents and parties, the re-post
rule for posted edits, DB triggers that make payments, postings and payment details immutable.
Later: an organization-wide activity page that merges revisions and audit entries through ports;
"show every change to this field" search; promotion to `orbit-kit`.

## 14. Drafts («پیش‌نویس»)

A draft is a saved entry that does not count yet: it changes no balance, report, stock or obligation, and it can be edited freely. It is posted when someone with the right permission confirms it.

Where drafts come from: a staff member's quick photo of a receipt finished later by a manager; a recurring rent or bill generated each month waiting for the real amount; a supplier invoice arriving from the supplier's Falak; imported lines (POS, bank, existing software, section 20); an entry waiting for approval when approval is turned on later.

Rules: a draft can be deleted by its author or a manager, and the deletion is audited (it never touched money); a draft older than 30 days is listed in "needs attention"; posting runs full validation; once posted, a record follows the edit rules (section 13) and is never deleted. Today's browser-only expense draft (local storage) becomes a server draft so it survives devices and is visible to managers.

## 15. Discrepancies («مغایرت»)

Owner answer: when billed and received differ, trust the receive, but it must be manageable. Every mismatch the system detects becomes one **discrepancy** record instead of an error message, a silent fix or a notification that disappears.

```text
discrepancies(id, org_id, site_id, kind, status: open|resolved|dismissed,
              source refs (one or more), expected, actual, difference, unit,
              detected_at, assigned_role, assignee?, due_on?,
              resolution: kind, note, resolved_by, resolved_at, resulting refs)
```

| Kind | Detected when | Default (automatic) effect | Resolutions |
| --- | --- | --- | --- |
| `quantity_short` | received < billed | Payable is based on the **received** quantity × bill unit price; the difference becomes "credit expected from supplier". | Supplier credit note received; accept loss (expense) with reason; supplier will deliver the rest (keeps it open until the later receive). |
| `quantity_over` | received > billed | Stock follows the receive; the extra has no cost yet. | Supplier will bill later; free goods (zero cost); return to supplier. |
| `price_variance` | bill unit price differs from the agreed or last price by more than the tolerance | Information only; the bill price stands. | Accept; dispute with supplier (credit note). |
| `unbilled_receive` | a receive has no bill after N days (default 7) | None. | Link a bill; mark "no invoice" with a substitute receipt (weighbridge slip, photo). |
| `cash_over_short` | counted cash ≠ expected cash at day close | Adjustment entry to the cash box. | Explain (reason); assign to the cashier of that shift. |
| `settlement_mismatch` | bank or marketplace settlement ≠ expected | None. | Correct the day close; record the fee; follow up with the platform. |
| `reconciliation_difference` | a money account's counted balance ≠ the system balance | Adjustment entry with reason. | Find and record the missing entries, which closes it automatically. |
| `cheque_bounced` | a cheque is marked bounced | Obligation reopens (section 18). | Replacement cheque; cash payment; legal follow-up. |
| `asset_count_difference` | an asset count does not find an asset or finds an unknown one | None. | Found later; write off; register as a new asset. |

Rules:

- **Tolerance per item or category** (for example ±1 % or ±0.2 kg for chicken, which loses water weight). Inside the tolerance no discrepancy is opened; the variance is still reported.
- **Unit conversion first.** A bill in crates and a receive in kg are compared after the item's supplier unit conversion; a missing conversion is itself a discrepancy, not a false mismatch.
- **Self-closing.** A later receive that completes the quantity, a credit note that covers the difference, or a void of the source closes the discrepancy automatically, with the closing record as its resolution.
- **Late facts.** A bill arriving after the month is closed posts in the open month; the discrepancy links both.
- **Ownership.** Each kind has a default role (inventory manager for quantity, finance for price and settlement, site manager for cash). Assignment follows site scope (IAM).
- **Visibility.** Open discrepancies appear in the module's "needs attention" strip and in one cross-module inbox. Notifications (in-app first; Telegram or SMS later) fire on open and on aging past the due date.
- **Never a hard block.** Work continues while a discrepancy is open; only closing a period warns about open discrepancies in that period.

### 15.1 As built for purchases (#622)

Four of the nine kinds come from bill lines and receives. Code: `apps/api/internal/modules/discrepancies/` (`quantity.go`, `reconcile.go`, `unbilled.go`), with the hooks in `apps/api/internal/modules/expenses/discrepancy_reconcile.go`.

- **`quantity_short` and `quantity_over`.** Raised on a bill line that has at least one receive, while no receive allocation of the line is pending or failed. Expected is the billed quantity times the conversion factor, which is 1 today. Actual is the received quantity. Short when actual is below expected, over otherwise. Difference is actual minus expected.
- **`price_variance`.** Raised on a posted bill line whose unit price differs from its baseline, the latest posted price of the same item on another posted bill. Difference is price minus baseline. The bill price stands.
- **`unbilled_receive`.** Raised for a receive that is older than 7 days, is not voided, and has at least one stock line that no active bill link covers. It is raised by the daily sweep and again at once when a link is removed, a bill is voided or a link covers only part of the receive. Expected is 0. Actual and difference are the uncovered received quantity, summed over the uncovered stock lines only.

**Order of checks.** The billed quantity is converted to stock units first, then compared with the received quantity under the item's tolerance. A tolerance allows a percentage of the expected quantity, an absolute amount, or either one. With no tolerance, the match must be exact. Tolerance is read per item only. The price is compared with its baseline under the same item tolerance. A result inside tolerance opens nothing and stores nothing.

**Self-close.** Each judgement makes the open records of its source match the current facts. An open record of another kind or another difference closes, with the closing receive or bill line as its resulting reference and resolution `auto_closed`. An open record with the same kind and difference stays. A receive whose stock lines are all covered closes its unbilled record, with the bill line as the resulting reference.

**Accepting a variance needs a note.** Resolving a `quantity_short`, `quantity_over` or `price_variance` with `explained` needs a non-empty resolution note. A record accepted this way is not reopened for the same difference. An `auto_closed` record may reopen.

**Decisions (#658).**

- **Unlink reopens at once.** Unlinking a receive, voiding its bill or covering only part of it reopens the uncovered quantity immediately, not at the next daily sweep. Within the 7-day grace nothing opens. The daily sweep stays as the backstop for receives that age past grace.
- **No `missing_conversion` kind.** The closed set stays at nine kinds (ADR-084). Quantities use factor 1 and the literal unit `unit`, because no supplier conversion table exists yet. Until one does, the rule above that a missing conversion opens its own discrepancy is not met; the gap is tracked in [manovaspace/falak#675](https://github.com/manovaspace/falak/issues/675), and a conversion table is the next step.
- **Payable on received quantity** (the first `quantity_short` default above) is built for #674. A short bill line owes the received quantity times the bill unit price; the difference stays a `quantity_short` record, the credit expected from the supplier. The bill total stays as billed and the reduction is stored on the expense (`payable_reduction_minor_units`), so balances, payments and aging read the payable. The ledger re-post seam is still a no-op, so no journal entry changes until it is wired.

## 16. Valuation snapshot (USD, gold and other units)

Owner requirement: keep the prices of each bill, order or entry as they were, and also the equivalent value in USD, gold or other units at that moment. In a high-inflation economy, Toman totals over months are misleading; the owner wants to see real value.

```text
reference_units (platform, global): code, name, kind: currency|metal, decimals
   e.g. USD (free-market), EUR, GOLD_18K_GRAM, EMAMI_COIN
rate_quotes (platform, global): unit, source, quoted_at, rate_in_irr, is_manual
org_valuation_units (tenant): which reference units this tenant keeps (default USD and GOLD_18K_GRAM)
valuations (on each priced record): record ref, unit, rate_quote_id, rate_in_irr, equivalent_amount
```

- **Snapshot, not recomputation.** When an entry, bill line, payment, order total, day close or asset purchase is posted, Falak stores the rate used and the equivalent amount for each of the tenant's units. Later rates never change it.
- **The rate is taken at the moment the money event happened** (`occurred_at`), not when it was typed. A backdated entry uses the rate of its own date and time.
- **Missing or stale rates.** The latest quote at or before `occurred_at` is used; if it is older than 24 hours the valuation is marked stale. A manager can override a rate with a reason (audited).
- **Edits.** Changing the amount or the date of an entry recomputes its valuation from the rate at the new `occurred_at`; the previous valuation stays in the entry's history.
- **Rates are platform data**, fetched on a schedule from `tgju.org` (`tgju-ajax-v1`, with fallback to the last stored quote when unreachable or incomplete and staff-entered manual quotes via `POST /api/v1/staff/rate-quotes`) and shared by all tenants (each tenant reads, none writes). This is one of the network benefits: one rate feed serves everyone. Today's `exchange_rates` table becomes `rate_quotes`.
- **Item prices.** Every bill line keeps its unit price and its valuations, so price history per item and supplier is available in Toman and in each unit ("chicken rose 40 % in Toman but 5 % in USD").
- **Reports** can show any total in Toman or in a reference unit, summing the stored equivalents (not converting the Toman total at today's rate).
- **Paying in a foreign currency** (rare) is a different feature: the money account's currency. The schema already separates currency and denomination; it stays out of v1.

## 17. Day close and sales

The day close is the one record of a site's business day. It is not a report; it is the source fact that five other things read:

| Consumer | What it takes from the day close |
| --- | --- |
| Sales revenue | Sales per channel and per payment method, without entering orders one by one. Today this number lives on paper. |
| Cash box balance | Expected cash = opening cash + cash sales + cash in − cash out. The counted cash is typed; the difference is over/short (a discrepancy, section 15). This is the main theft and error control in a restaurant. |
| Bank and POS matching | Card sales per terminal are what the bank should settle tomorrow; a mismatch is a discrepancy. |
| Tips | Tips per payment method create money held for staff (nature `held_for_others`). |
| Marketplace receivables | Snappfood and Delino sales are money owed to us until the platform settles, minus commission. |

Rules: one day close per site and business date. The **cut-off hour** decides which business day a late sale belongs to: with the default 04:00, a sale at 01:30 on Tuesday belongs to Monday's day close, so a night that runs past midnight is one day. It is one organization setting with an optional per-site override, invisible unless changed (answer 25). A closed day is locked and reopening is audited; a day close and itemized orders never both feed revenue for the same site and day. Phase 1 input is the final numbers read from Hami (Qaren) and Sepidz (Salman); import comes later (section 20).

### 17.1 Orders, channels and payment methods

- **Orders are optional**: a tenant without a POS can record orders one by one; a day close can then
  be built from them. A tenant can switch at any time. Never both for the same site and day: a site
  day is either summary or itemized.
- **Channels** (delivery types, managed by the admin): closed kind (`dine_in`, `takeaway`,
  `own_delivery`, `marketplace`, `online`) with open names. A marketplace channel names its party
  (Snappfood, Delino), commission and settlement delay.
- **Payment methods are a closed list**: cash, card on POS, card to card, bank transfer (paya,
  satna, pol), cheque, online gateway, marketplace, wallet, other. Owners do **not** add methods
  (answer 6): reports, reconciliation and integrations depend on knowing what a method is. Owners add
  **money accounts** (this POS terminal, that card, our Snappfood account) and **channels**, and
  those are where integrations attach (a POS terminal account with a bank API, a marketplace account
  with its settlement API). A new method is a Manova release, which is rare.

## 18. Cheques («چک»)

### 18.1 Iranian context the model must follow

- Since the cheque law amendment (قانون اصلاح قانون صدور چک، ۱۳۹۷), fully in force from ۱۴۰۰, every
  new cheque must be **registered in Sayad** (سامانه صیاد) by the drawer, **confirmed** by the
  named payee, and any **transfer** to another person is also registered in Sayad. Paper endorsement
  (ظهرنویسی) of a Sayad cheque no longer transfers it. Bearer cheques (در وجه حامل) are not allowed.
- Each cheque leaf has a 16-digit **Sayad ID** (شناسه صیادی), unique nationally, plus the printed
  serial and the bank and branch. Falak stores and validates it (16 digits); it does **not** talk to
  Sayad in v1; staff do the Sayad steps in their bank app and tick them in Falak.
- Clearing happens through the bank (چکاوک) after the cheque is deposited for collection
  (واگذاری به بانک) on or after the due date. A bounced cheque gets a **certificate of non-payment**
  (گواهی عدم پرداخت) from the bank.
- **Guarantee cheques** (چک ضمانت / تضمین) are given or taken as security (to a landlord, from an
  employee or a franchisee). They are not payments and never move money unless enforced.

### 18.2 Entities

```text
cheque_books(id, org_id, money_account_id, bank_code, series, first_serial, leaf_count,
             received_on, status: active|finished|cancelled)                 -- «دسته چک»
cheques(id, org_id, direction: issued|received, purpose: payment|guarantee,
        sayad_id (16), serial, bank_code, branch?, cheque_book_id?,           -- issued from a book
        money_account_id?,                    -- issued: our account it draws on; received: account deposited to
        drawer_party_id?, payee_party_id?,    -- received: drawer = customer/third party; issued: payee
        amount_minor_units, currency, issue_date, due_date,                   -- «تاریخ صدور»، «تاریخ سررسید»
        sayad_registered_at?, sayad_confirmed_at?,
        status, status_at, replaces_cheque_id?, note, extras, version)
cheque_events(id, cheque_id, kind, occurred_at, actor_subject, from_status, to_status,
              party_id?, money_account_id?, amount_minor_units?, note)        -- append-only
```

Attachments (core): front and back photo of the cheque, the Sayad confirmation screenshot, the
non-payment certificate.

### 18.3 How a cheque relates to payments and obligations

- A **payment cheque** is a payment with `method = cheque` and `cheque_id`. It allocates to
  obligations like any payment (section 6), but its money moves **only when it clears**:
  - Issued: on delivery the obligation to the supplier is settled and a liability «چک‌های پرداختنی»
    takes its place; on clearing, money leaves the bank account and the liability closes.
  - Received: on receipt the customer's receivable is settled and an asset «چک‌های دریافتنی (اسناد
    در جریان)» appears; on clearing, money enters the deposit account.
- Account balances and reconciliation therefore never include an uncleared cheque. The account page
  shows "balance" and "balance after due cheques" separately.
- **Partial payment by cheque** is normal: a 40,000,000 bill paid with one 25,000,000 cheque and
  cash; allocations handle it.
- **Guarantee cheques** have no payment, no allocation and no ledger posting; they are a register
  with a party, an amount, a reason (`rent_deposit`, `employment`, `contract`) and an expected return
  date. They appear in the party's page and in a «چک‌های ضمانت» list.

### 18.4 Statuses and transitions

Issued cheques (چک پرداختنی):

| Status | fa | From | Money effect |
| --- | --- | --- | --- |
| `drafted` | ثبت در فلک | (new leaf from a book) | none |
| `registered` | ثبت در صیاد | drafted | none |
| `delivered` | تحویل‌شده | registered | obligation settled; cheques payable up |
| `cleared` | پاس‌شده | delivered | bank account down; cheques payable down |
| `bounced` | برگشت‌خورده | delivered | obligation reopens; cheques payable down |
| `cancelled` | ابطال‌شده | drafted, registered | none (leaf voided, kept in the book) |
| `returned` | عودت‌شده | delivered, bounced | payment voided; obligation reopens unless replaced |

Received cheques (چک دریافتنی):

| Status | fa | From | Money effect |
| --- | --- | --- | --- |
| `received` | دریافت‌شده | (new) | receivable settled; cheques in hand up |
| `confirmed` | تایید در صیاد | received | none |
| `deposited` | واگذار به بانک | confirmed | none (in collection) |
| `cleared` | وصول‌شده | deposited | deposit account up; cheques in hand down |
| `bounced` | برگشتی | deposited | receivable reopens; cheques in hand down |
| `transferred` | انتقال‌یافته | confirmed | used as our payment to a supplier: Sayad transfer registered; the supplier's obligation is settled; cheques in hand down |
| `returned` | عودت به صادرکننده | received, confirmed, bounced | payment voided; receivable reopens unless replaced |

Guarantee cheques (`purpose: guarantee`) have their own statuses and never enter the payment tables
above. Transitions run from `held` only, through `POST /api/v1/guarantees/:id/transitions` with kind
`return` or `enforce`:

| Status | From | Money effect |
| --- | --- | --- |
| `held` | (new) | none |
| `returned` | held | none |
| `enforced` | held | none in the API today: the status changes only, and whether enforcing posts an entry is open (`docs/flows/finance/guarantees.md`) |

Every transition is an event; no status is edited directly. A wrong transition is undone by a
reverse event with a reason, never by editing history.

### 18.5 Bounce handling

1. Mark `bounced` with the bank's reason and the date; attach the non-payment certificate.
2. The linked payment is reversed (ledger reversal), so the supplier's bill or the customer's
   receivable is open again; nothing else is edited.
3. Bank bounce fees are an `operating` entry (category «کارمزد بانک») linked to the cheque.
4. Follow-up: a note field and a due-for-follow-up date; legal steps stay outside Falak.
5. **Replacement cheque:** a new cheque with `replaces_cheque_id`; the old one moves to `returned`.

### 18.6 Calendar and reminders

- A **cheque calendar** («سررسید چک‌ها») per money account and site: issued and received cheques by
  Jalali due date, with running "balance after cheques" for issued ones. This is the cash-flow view
  owners ask for most.
- Reminders on the finance home: issued cheques due in 3 days whose account balance is short;
  received cheques due today not yet deposited; delivered cheques not yet registered in Sayad;
  guarantee cheques past their return date.

### 18.7 Corner cases

| Case | Handling |
| --- | --- |
| Due date before issue date | Refused. |
| Due date in a closed period | Allowed; the clearing posts in the period it clears. |
| Lost or stolen leaf (issued) | `cancelled` with reason; attach the bank's stop notice. |
| Stop payment by drawer (received) | Shown as `bounced` with reason «دستور عدم پرداخت». |
| Third-party cheque received (drawer ≠ customer) | `drawer_party_id` ≠ counterparty; both shown. |
| Cheque for a deposit or rent | Payment cheque with the matching category (`financing` for رهن/ودیعه, `operating` for rent). |
| Cheque in foreign currency | Allowed with `currency`; cleared amount in IRR recorded at clearing. Rare; no conversion logic in v1. |
| Same Sayad ID entered twice | Refused (unique per organization). |
| Cheque book finished or cancelled | No new leaves; existing cheques unaffected. |
| A cleared issued cheque was actually bounced later (bank error) | Reverse event `cleared → bounced` with reason, owner permission only. |

### 18.8 Permissions

| Permission | Purpose |
| --- | --- |
| `finance.cheques.read` | See cheques and the calendar (site-scoped by the money account's site). |
| `finance.cheques.write` | Create, attach, register Sayad steps, deliver, deposit. |
| `finance.cheques.settle` | Mark cleared, bounced, returned, transferred. |
| `finance.cheques.cancel` | Cancel issued leaves. |
| `finance.cheque_books.manage` | Add and close cheque books. |
| `finance.guarantees.manage` | Guarantee cheque register. |

### 18.9 Scope

- **v1:** issued and received payment cheques with the lifecycles above; cheque books; guarantee
  register; Sayad fields as manual ticks; photos; calendar and reminders; bounce and replacement.
- **Later:** Sayad or bank integration (status sync); printing cheque leaves; cheque reports for the
  accountant export; promissory notes (سفته), which can reuse the guarantee register.

## 19. Assets

Assets («اموال و تجهیزات») are a **separate module** with its own entitlement `assets`. The full design is in `2026-11-27-assets-module.md`. What the money model relies on:

- **Asset or stock.** An asset is one identified, durable thing used for more than a year. There is no amount threshold (answer 32): the person recording the bill ticks «ثبت به‌عنوان دارایی» on the line, and categories of nature `assets` tick it by default. Cheap interchangeable smallwares (glasses, cutlery) stay inventory quantities; breakage is a `waste` movement.
- **From a bill.** A bill line with «ثبت به‌عنوان دارایی» ticked creates draft assets in the assets module through an event; a manager completes tag, location and serial. The money is already posted by the bill.
- **Repairs vs improvements.** A repair is `operating`; an improvement that adds life or capacity is `assets` and adds to the asset's cost. The bill line's nature decides; the assets module never posts money.
- **Disposal.** A sale emits an event; finance proposes an `in` entry of nature `assets` with the buyer as counterparty. Depreciation is deferred; asset classes already carry useful life so it can be added later without changing asset data.
- **Valuation.** The asset keeps its acquisition cost with the valuation snapshot of its acquisition moment (section 16).
- **Removable.** If owners reject the module, it is turned off or removed without touching finance or inventory tables; bills of nature `assets` stay valid.

## 20. Imports and integrations

Owner answers: POS integration is deferred; later Falak may connect to the restaurant's existing web-based finance and POS software, for example by reading the requests their web app makes.

One import pipeline serves every source, so each new integration is an adapter, not a new feature:

```text
source adapter (CSV upload, browser extension, partner API, bank statement)
  → import batch (source, account, period, file or payload, idempotency key)
  → staged lines (raw values, mapping result, suggested match)
  → user review: accept as draft, match to an existing record, or skip
  → drafts → posted records (normal rules, permissions, valuations)
```

- Every imported line carries its external id, so importing the same day twice creates nothing new.
- Imported data always lands as drafts or matches, never as posted money without a person's confirmation in v1.
- A browser extension that reads another web app's traffic runs in the user's browser with the user's own session to that app; it sends Falak only the mapped lines, through a scoped integration key (IAM). Fragility is expected (the other app can change), so the adapter is versioned and fails into "needs attention", never into wrong data. Check each vendor's terms before shipping an adapter.

## 21. Date and time

Owner note: some pickers need the hour too.

| Field kind | Stored as | Picker | Examples |
| --- | --- | --- | --- |
| A moment something happened | `timestamptz` (UTC), shown in Asia/Tehran | Jalali date **and time**, default now, quick "today" / "yesterday" keep the time | entry `occurred_at`, payment `paid_at`, receive time, cheque received/handed over at, asset acquired at |
| A calendar day | `date` | Jalali date only | due date, cheque due date (سررسید), business date of a day close, period from/to |
| A month or year | Jalali year and month | month picker | fiscal period, bill period (برق مهر) |

Valuation snapshots, day attribution and "today" all use the moment's Tehran date. A list filter by date uses whole Tehran days (already the API rule).

## 22. Ledger (hidden)

Every posted entry, payment and transfer writes a balanced journal entry to a seeded chart of
accounts. Users never see debit and credit. The chart maps the ten natures and the money accounts to
accounts in the Iranian کل / معین structure; site, party and person on each posting are the
تفصیلی level, so an accountant's export is a mapping. Fiscal periods are Jalali months of the Jalali
year for every tenant (answer 8); closing a month locks it, and a late correction posts in the open
month with a reference to the original.

Why double entry: correct cash per account, profit per site, and what the business owes (tips,
wages, tax, personal accounts) only come together in double entry. Retrofitting it onto loosely
recorded data would mean reclassifying every row by hand. That risk is gone here because every
entry, payment and transfer already carries its type, nature (through category), money account,
counterparty and site, so postings are a deterministic function of them. The ledger engine therefore
ships late (milestone M8, section 27) and is backfilled from the records; until then reports are
computed from entries directly.

## 23. Permissions

The permission model, the role templates and the one permission catalog are in the IAM design doc (`2026-11-27-iam-design.md`). Rules this document depends on:

- Every money record carries a site; site-scoped grants filter lists and refuse writes outside the site.
- Sensitive fields (cost and supplier prices, salaries and payroll-sourced amounts, card numbers, IBANs, national codes, asset cost) are masked server-side unless the caller holds the unmasking permission.
- Amount limits on money-moving grants (for example a cashier recording petty-cash expenses up to a limit).
- The web renders pages, fields and actions from the server's capability manifest and per-record `allowed_actions`; the server enforces every call.

## 24. Not built now, and why the design still allows it

| Feature | Why not now | Seam that keeps it possible |
| --- | --- | --- |
| Legal entities | Matters only for separate official books per registered company. Falak does not file taxes. | Add `legal_entity_id` with one default per organization later; a backfill. |
| Second approver | Not needed now (answer 10). | Drafts (section 14): a rule can later keep entries above an amount as drafts until someone with `finance.entries.post` posts them. |
| VAT | Matters only if the tenant charges VAT on receipts. | A tax field on the day close and on entry lines; a VAT liability account in the ledger. |
| Depreciation | Needs the ledger and owner agreement on method. | Asset classes carry useful life and method (section 19). |
| Sayad or bank integration for cheques | Manual ticks are enough to start. | Sayad fields and events exist (section 18). |
| POS and existing-software adapters | Deferred by the owner (answer 18). | Import pipeline (section 20). |
| Teams, second factor, session list | IAM phases 3 and 4. | IAM design doc. |

## 25. Network effects

Inside the product (owner's meaning): one fact, recorded once, appears consistently in every module
that cares — buying chicken in stock and in money, a payroll run in people and in money, a day close
in sales and in money. Sections 11 and 12 are that design.

Across businesses (revision 1, kept): accountants serving many tenants; suppliers whose invoice
arrives as the buyer's draft bill; staff with one "Me" space across employers; templates and
benchmarks built on standard categories. All consent-based; no shared rows.

One platform rate feed serves every tenant's valuation snapshots (section 16).

## 26. Migration from today

Today's data is seeded and fake (answer 2), so migration can be direct rather than defensive.

| Today | Becomes |
| --- | --- |
| `expenses.expenses`, lines, revisions, extras | `out` entries; same ids. |
| `expenses.expense_payments` (append-only ledger) | `payments` + one allocation each. |
| `expenses.expense_categories` | Categories with a nature (restaurant template mapping). |
| `expenses.providers` | Parties with role `supplier`. |
| `expenses.accounts` (holder, bank, number, `holder_subject`) | Money accounts (`bank_card`, ownership by holder) + a party for the holder. |
| One file per expense | One attachment row. |
| Inventory locations | Each gets `site_id` of the organization's «مرکز اصلی». |
| People JSON document employees (`subject?`) | Parties + engagements; pay profile stays in People. |
| `/api/v1/expenses`, `/accounts`, `/providers` | Kept as aliases for one release. |
| `expenses.currencies`, `currency_denominations`, `exchange_rates` (IRR only, unused) | Platform `reference_units` and `rate_quotes` (section 16); currency and denomination stay for amounts. |
| Browser-only expense draft (local storage) | Server draft (section 14). |
| Purchase and payment dates saved at 12:00 UTC | `occurred_at` and `paid_at` with the real time (section 21). |

## 27. Delivery plan

The design is the target; delivery is small slices. Every milestone is a set of issue-sized pull requests behind its module entitlement, and a milestone is done when the owner has used it on real Fryto data for a week. Nothing waits for the whole design.

### 27.1 Scope cuts for the first releases

| Cut | Why it is safe |
| --- | --- |
| **Ledger engine later (M8).** Reports v1 (profit and loss by nature, cash per account, totals by site, category and recorder) are computed directly from entries, payments and transfers. | Postings are a deterministic function of those records, so the ledger is backfilled later without re-entering anything. The accepted ledger decision stays the target; it leaves the first releases. |
| **Orders later.** Day close only. | Fryto writes daily totals on paper today (answer 5). |
| **Assets, cheques, payroll bridge, cross-module purchases and imports after the money core is used daily.** | Each is its own module or feature with its own entitlement or flag; none changes the core tables. |
| **IAM phase 1 first; capabilities (phase 2) before the new finance screens; teams, service accounts and support windows later.** | Site scope and the catalog are needed by every module; the rest is additive. |

### 27.2 Milestones

| Milestone | Ships | Size |
| --- | --- | --- |
| M0 Foundations | IAM phase 1 (catalog metadata, `finance.*` rename, site scope enforced in finance, legacy routes retired); sites with «مرکز اصلی»; Jalali date and time picker and real times (manovaspace/design-system#167, manovaspace/falak#450); server drafts (manovaspace/falak#451). | M |
| M1 Money core | Parties (providers and account holders folded in); money accounts incl. tip box and petty cash; categories with natures and the restaurant template; in, out, transfer entries; payments with spreading and prepayments; captioned attachments; valuation snapshot in USD and gold. | L |
| M2 Day close | Day close per site (sales by channel and method, tips, cash count, over/short); discrepancies inbox; account reconciliation. | M |
| M3 Reports and capabilities | Reports from entries; capability manifest, `allowed_actions` and the form builder, used first by the finance screens. | M |
| M4 Cheques | Issued, received and guarantee cheques; cheque books; calendar and reminders. | M |
| M5 Assets | Assets module v1. | M |
| M6 People bridge | Relational payslips; salary, insurance, hourly couriers, advances, tips payout. | L |
| M7 Purchases across modules | Bill-first and receive-first paths, links, quantity and price discrepancies. | M |
| M8 Ledger | Postings backfilled from M1 to M7 records, period close, balance views. | M |
| M9 Imports | Import pipeline and the first adapter. | M |

IAM phases (IAM doc section 15) ride with these milestones: phase 1 in M0; assignment expiry and amount limits in M2 (the cashier's limit needs them); phase 2 in M3; teams after M3; service accounts in M9 (integrations use them); phase 4 after Orbit Auth adds a second factor.

New screens follow the UI rules: a flow spec and an owner-approved design before any build (AGENTS.md, UI delivery guide). The API of a milestone can ship before its screens.

Tracking: epic manovaspace/falak#452, one issue per milestone (M0 is manovaspace/falak#471); slices are sub-issues of their milestone.

### 27.3 Testing

- **Money rules as pure functions with table tests**: payment spreading, prepayment use, valuation rate selection and staleness, discrepancy detection with tolerance and unit conversion, nature-to-report mapping, cheque transitions, scope containment. Most money bugs live here.
- **API integration tests per module** against PostgreSQL (the existing `*_integration_test.go` pattern), including tenancy isolation and one site-scope contract test per module.
- **Cross-module tests**: event envelope contract tests and replay tests proving consumers are idempotent.
- **One Fryto-shaped fixture**: two sites (Qaren, Salman), a month of entries, day closes, cheques and receives, shared by tests and the demo seed.
- **Web**: no browser suite (factory decision); typecheck, data-layer unit tests and `bun run ui:gallery` screenshots at 390, 768 and 1440 px.
- Every pull request passes the repository gates (`selfcheck`, `test`, `typecheck`, `lint`, `build`, `go test`).

## 28. ADRs: what they are and what the owner decides

An ADR (architecture decision record) is a one-page file in `docs/decisions/` that records one decision: context, decision, rejected alternatives and consequences. Falak already has them (ADR-052 module boundaries, ADR-053 tenant fields). The owner does not write them; the owner says **accept, change or reject** for each decision, and the engineer writes the ADR and its enforcing test.

| ADR | Decision |
| --- | --- |
| [Entries, natures and categories](../decisions/079-entries-natures-categories.md) | One entry shape; 3 entry types; 10 closed natures; tenant categories carry a nature and only toggle core fields (extends ADR-053). |
| [Sites](../decisions/080-sites.md) | «مرکز» is core org structure; every location belongs to one site; site is an access scope and a money dimension. |
| [Parties](../decisions/081-parties.md) | A Falak core party directory, separate from Orbit Auth; linked to accounts only through invitations; engagements carry collaboration type. |
| [Cross-module facts](../decisions/082-cross-module-facts.md) | Each module commits its own fact plus an outbox event; consumers are idempotent and keep their own links; no cross-module transaction (extends ADR-052). |
| [Edit, drafts and history](../decisions/083-edit-drafts-history.md) | Edit, void and immutability rules per entity; drafts never count; the shared revisions mechanism. |
| [Discrepancies](../decisions/084-discrepancies.md) | Every detected mismatch is a discrepancy record with an owner and a resolution; never a silent fix or a hard block. |
| [Valuation snapshot](../decisions/085-valuation-snapshot.md) | Every priced record stores its equivalents in the tenant's reference units at the moment of the event; rates are platform data. |
| [Cheques](../decisions/086-cheques.md) | Money moves only at clearing; obligations settle at delivery or receipt; guarantee cheques are a register. |
| [Assets module](../decisions/087-assets-module.md) | A separate module with its own entitlement; finance keeps the money, assets keeps the things. |
| [Ledger](../decisions/088-ledger.md) | Hidden double entry; Jalali fiscal periods for every tenant; period locks. |
| [IAM](../decisions/089-iam.md) | Site scope with containment; permission metadata; capability manifest; amount limits and expiry; no wildcards or deny rules (IAM doc). |

## 29. Open questions

Round 3 answered every earlier question (section 0, answers 24 to 35). All three items below were confirmed by the owner on 2026-12-02 (11 Azar 1405); see `docs/ui/decisions.md`:

1. Food tips — **confirmed 2026-12-02 (11 Azar 1405)**: recorded as food at menu value, charged against the tip balance that paid it (answer 27).
2. Delino commission and settlement time — **confirmed 2026-12-02 (11 Azar 1405)**: entered in the sales channel settings once known (answer 28).
3. Gold and dollar rate source — **confirmed 2026-12-02 (11 Azar 1405)**: a free-market source chosen at build time, shown on every valuation, swappable (section 16; current build adapter: `tgju.org` `tgju-ajax-v1` with fallback to the last stored quote and manual staff quote entry).

## 30. Files this work touches

API (`apps/api`):

- `internal/modules/expenses/` — becomes finance: `store_postgres.go`, `payments.go`,
  `accounts.go`, `providers.go`, `history.go`, `extras.go`, `handler.go`, `ports.go`, `queries/`.
- `internal/modules/inventory/` — `site_id` on locations; movement `source` fields; receive port.
- `internal/modules/identity/permissions.go`, `iam_handler.go`, `auth_handler.go` (`assignmentScope`),
  `identity.go` (scoped middleware), `invites.go` (party link on acceptance).
- `internal/modules/people/` — employees to parties and engagements.
- `internal/modules/provisioning/` — default site on organization provisioning.
- `internal/platform/revisions/revisions.go` — shared history (`Recorder` helper).
- `internal/platform/refs/` (new) — `Ref`, relation names, `Describer` port.
- `internal/platform/outbox/outbox.go` — events for cross-module facts.
- `internal/platform/migrations/` — new migrations.
- `internal/app/`, `internal/httpapi/routes.go` — module wiring and routes.
- `openapi/openapi.yaml`.

Web (`apps/web`):

- `src/lib/data/expenses.ts`, `expense-categories.ts`, `accounts.ts`, `finance-accounts.ts`,
  `providers.ts`, `ledger.ts`, `reports.ts`, `iam.ts`, `members.ts`.
- `src/lib/i18n.tsx` — fa and en copy.

Packages: `packages/people/src/domain/types.ts`, `packages/core/src`.

New modules and services: `internal/modules/assets/`, `internal/modules/sales/`, a platform rate feed (`reference_units`, `rate_quotes`), discrepancy records per module with one inbox, the import pipeline.

Web: one page and form builder reading the capability manifest (IAM doc); a Jalali date and time picker in `@manovaspace/ui` (the kit has `WheelDatePicker` without time and a Gregorian `DateTimePicker`); `ExpenseWizard.tsx`, `expense-edit.ts` and `PaymentSheet.tsx` stop forcing 12:00 UTC.

Docs: `docs/design/2026-11-27-iam-design.md`, `docs/design/2026-11-27-assets-module.md`, `docs/flows/finance/*`, `docs/ui/decisions.md`, `docs/decisions/` (new ADRs),
`apps/api/docs/modules/expenses.md`; handbook `clients/manova/products/falak/modules/finance.md`,
`modules/people.md`, `architecture.md`, `tenancy-and-access.md`, `orbit/architecture/events.md`
(Falak events are missing from the catalog).
