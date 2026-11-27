---
title: Money domain model — entries, natures, categories, sites, parties
status: proposed
date: 2026-11-26
revised: 2026-11-27
owner_review: in progress
scope: falak (finance, sales, people, inventory, core)
---

# Money domain model

Status: **proposed, revision 2**. Nothing here is built. Revision 1 (2026-11-26) answered the owner's
finance requirements list for Fryto. Revision 2 records the owner's answers of 2026-11-27, replaces
the 17 "kinds" of revision 1 with three entry types and ten natures, and adds identity, cross-module
consistency, version history and an IAM assessment. Each decision below becomes an ADR only after the
owner accepts it (section 20).

## 0. Owner answers (2026-11-27)

| # | Question | Answer | Effect on the design |
| --- | --- | --- | --- |
| 1 | Persian name for Site | **«مرکز»** | Site = «مرکز» everywhere. |
| 2 | Which locations are sites | Today's data is seeded and fake; design something solid. | Every organization gets one site on provisioning («مرکز اصلی»); every location belongs to exactly one site (section 9). |
| 3 | Business paying from a personal card | Wanted: the business can owe someone. | `personal` money accounts post to the holder's current account (section 7). |
| 4 | How tips are split | Unknown. | Tips go to a person or to "shared"; the split is decided at payout (section 8). |
| 5 | Per order or daily close | Both. Early users write the day's sales on paper; never force per-order entry. | Day close is the default grain, orders are optional (section 15). |
| 6 | Payment methods | Support many; some may be integrated later. | Methods are a closed list; owners add *accounts* and *channels*, which carry integrations (section 15). |
| 7 | Equipment threshold | Not clear. | Dropped. Explained in section 18. |
| 8 | Fiscal year | Jalali calendar year, every tenant. | Fixed, not configurable. |
| 9 | Several legal entities | Unknown. | Not built (section 18). |
| 10 | Second approver | Not now. | Not built; `status` keeps the seam (section 18). |
| 11 | VAT | Unknown. | Not built; a tax nature and a seam on sales (section 18). |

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

## 2. Entry types: how many?

The owner asked whether two types, in and out, are enough. They are not quite: three are needed
for users, and three more exist only for the system.

| Type | fa | Our accounts touched | Counterparty | Example |
| --- | --- | --- | --- | --- |
| `out` | پرداخت / هزینه | one (money leaves) | usually | Rent, salary, chicken, R&D, owner draw |
| `in` | دریافت | one (money arrives) | sometimes | Day's sales, a refund from a supplier, owner puts money in |
| `transfer` | انتقال | two (one out, one in) | never | Cash box to bank, POS settlement, Snappfood payout, card to card between our cards |
| `opening` | مانده اول دوره | one | — | System: a money account's balance on the day the tenant starts. |
| `adjustment` | اصلاح / مغایرت | one | — | System: the difference found by a cash count or a bank statement (section 7). |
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

| Nature | Categories (fa) | Toggles |
| --- | --- | --- |
| `sales` | Sales come from day closes and orders, by channel (section 15). Category: «اصلاح فروش» for corrections. | — |
| `cost_of_sales` | «مواد اولیه» › «خوراکی» (گوشت و مرغ، نان، سبزیجات، نوشیدنی…), «بسته‌بندی و یکبار مصرف» (ظروف، قاشق و چنگال، کیسه) | item lines, counterparty |
| `staff` | «حقوق»، «اضافه‌کار و پاداش»، «بیمه کار» (سهم کارفرما)، «غذای پرسنل» | person required |
| `operating` | «اجاره»، «انرژی» › «آب»، «برق»، «گاز»، «لجستیک»، «تعمیرات و نگهداری» (نقاشی، تاسیسات)، «شوینده و بهداشتی»، «لوازم مصرفی» (منگنه…)، «تحقیق و توسعه»، «بازاریابی»، «کارمزد بانک و پلتفرم»، «خدمات» (حسابداری، نرم‌افزار)، «بیمه اموال»، «سایر» | rent and energy: period; logistics: person = responsible |
| `other_income` | «سایر درآمدها» | — |
| `tax` | «مالیات بر درآمد»، «عوارض شهرداری» | period |
| `assets` | «تجهیزات»، «بازسازی و طراحی داخلی» | counterparty |
| `owner` | «برداشت مدیر»، «آورده شرکا» | person required |
| `financing` | «رهن و ودیعه»، «وام»، «مساعده پرسنل» | counterparty or person |
| `held_for_others` | «انعام» | person optional (section 8) |

R&D is the owner's own example: it is simply the category «تحقیق و توسعه» with the `operating`
nature. Amount and description, nothing special — exactly as the owner said.

## 5. The entry

```text
entries(id, org_id, type: in|out|transfer|opening|adjustment|reversal,
        occurred_on (date), recorded_at (instant), period_from?, period_to?,
        site_id?, category_id?  (null only for transfer and system types),
        counterparty_party_id?, person_party_id?,   -- who was paid / who it was for or who handled it
        description, total_minor_units, currency,
        status: posted|void   (draft reserved, section 18),
        source_module?, source_type?, source_id?, source_version?,   -- section 11
        recorded_by, version, extras)
entry_lines(id, entry_id, category_id?, description, site_id?, item_id?, quantity, unit,
            amount_minor_units)                      -- optional; one implicit line when absent
entry_allocations(entry_id | line_id, site_id, percent)   -- one bill, several sites
attachments(id, org_id, owner_type, owner_id, file_id, kind, caption, sha256)   -- many, captioned
```

- The nature is never stored on the entry; it is read from the category. Reports join the category.
- Today's `expenses.expenses` row is an `out` entry. Its lines, extras, revisions and payment ledger
  carry over (section 19).
- The owner's lists of fields per category («مبلغ کل», «دریافت کننده», «پرداخت کننده», «تاریخ و
  ساعت», «توضیحات», «رسیدها: عکس + توضیحات») are all core fields; a category only toggles which are
  required.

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
- Later: bank statement import matches lines to entries and proposes entries for the rest.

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
close (section 15) has one "tips" field per payment method. That fits how the owner's staff work
today (paper at the end of the day) and loses nothing.

Who it belongs to (answer 4 was "unknown"): every tip is either for **one person** or **shared**.
Shared tips are split **at payout**, not at recording, by whatever rule the manager uses that week
(equal, by hours, by hand). The design does not need the owner's rule in advance.

Paying out: either a separate "pay tips" `out` entry (nature `held_for_others`), or, once payroll
is connected, a "tips" line in the payroll run that pays them with the salary. Either way the tips
balance per person goes to zero, and salary stays salary.

## 9. Sites («مرکز») and locations

- Every organization gets one site on provisioning, «مرکز اصلی». Single-site tenants never see the
  word.
- Every inventory location belongs to exactly one site (`site_id NOT NULL`); the location tree lives
  inside a site. «انبار بالا» is a location of «شعبه سلمان».
- Site types are a closed list with open names: branch (شعبه), production (کارگاه، آشپزخانه مرکزی),
  warehouse (انبار مرکزی), office (دفتر), virtual (برند آنلاین).
- A site is an access scope (section 17), a money dimension (`site_id` on entries and lines,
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
  Orbit subject. That is what makes the staff "Me" space possible later (section 16), without any
  shared row between tenants.
- Today the same idea is scattered as plain-text subject columns with no foreign key:
  `expenses.accounts.holder_subject`, `employee.subject` in the People document, `stock_movements
  .operator_id`. They converge on `parties.user_subject`.

### 10.3 Engagement («نوع همکاری»)

Collaboration type is on the engagement, not on the person: time-bounded, per site, with a closed
type and open label (`full_time`, `part_time`, `hourly`, `daily`, `contractor`, `intern`,
`partner`). The People module's employee becomes a party with an engagement and a pay profile.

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
| Document, draft | Freely editable, deletable by its author. | Revisions (cheap, keeps "who changed the draft"). |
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

## 14. Ledger (hidden)

Every posted entry, payment and transfer writes a balanced journal entry to a seeded chart of
accounts. Users never see debit and credit. The chart maps the ten natures and the money accounts to
accounts in the Iranian کل / معین structure; site, party and person on each posting are the
تفصیلی level, so an accountant's export is a mapping. Fiscal periods are Jalali months of the Jalali
year for every tenant (answer 8); closing a month locks it, and a late correction posts in the open
month with a reference to the original.

Why now: correct cash per account, profit per site, and what the business owes (tips, wages, tax,
personal accounts) only come together in double entry. Retrofitting it onto months of single-entry
data means reclassifying every row by hand. The ledger is internal to finance and can ship in the
second phase, as long as entries already carry nature (through category), accounts and sites.

## 15. Sales: day close, orders, channels, methods

- **Day close is the default** (answer 5): per site and business date, totals per channel and per
  payment method, tips per method, sales corrections, cash counted. It replaces the paper sheet
  one-for-one. Business date follows a cut-off hour, so a night open past midnight is one day.
- **Orders are optional**: a tenant without a POS can record orders one by one; a day close can then
  be built from them. A tenant can switch at any time. Never both for the same site and day: a site
  day is either summary or itemized.
- **Channels** (delivery types, managed by the admin): closed kind (`dine_in`, `takeaway`,
  `own_delivery`, `marketplace`, `online`) with open names. A marketplace channel names its party
  (Snappfood), commission and settlement delay.
- **Payment methods are a closed list**: cash, card on POS, card to card, bank transfer (paya,
  satna, pol), cheque, online gateway, marketplace, wallet, other. Owners do **not** add methods
  (answer 6): reports, reconciliation and integrations depend on knowing what a method is. Owners add
  **money accounts** (this POS terminal, that card, our Snappfood account) and **channels**, and
  those are where integrations attach (a POS terminal account with a bank API, a marketplace account
  with its settlement API). A new method is a Manova release, which is rare.

## 16. Network effects

Inside the product (owner's meaning): one fact, recorded once, appears consistently in every module
that cares — buying chicken in stock and in money, a payroll run in people and in money, a day close
in sales and in money. Sections 11 and 12 are that design.

Across businesses (revision 1, kept): accountants serving many tenants; suppliers whose invoice
arrives as the buyer's draft bill; staff with one "Me" space across employers; templates and
benchmarks built on standard categories. All consent-based; no shared rows.

## 17. IAM assessment

Scout of `apps/api/internal/modules/identity` and `orbit/orbit-auth/authorization`, verified in
`permissions.go`.

What is solid:

- Permissions are declared in code (`permissions.go`, 25 keys, `<module>.<noun>.<verb>`), listed by
  `GET /api/v1/iam/permissions`; unknown keys are refused.
- **Tenants can define custom roles today.** `POST/PATCH/DELETE /api/v1/iam/roles` with
  `iam.roles.manage`, which Owner and Admin both hold (`adminRolePermissions`). The web has a role
  editor at `/org/roles`. System roles are seeded from code and read-only.
- Assignments are `(org, subject, role, scope)`; `orbit-auth/authorization` `rbac.Check` is
  default-deny.
- No escalation: a grant needs every permission of the role (`CanGrant`); privileged permissions
  (`iam.*`, `users.*`) need `users.admins.manage`; the last owner and last admin cannot be removed.
- Every access change is audited in `identity.iam_audit` (append-only), readable through
  `GET /api/v1/iam/audit`.
- Entitlement before permission (`entitlements/middleware.go`, `403 module_not_enabled`).

Gaps this design needs closed:

| Gap | Needed for | Proposal |
| --- | --- | --- |
| Only scope type `location`; scope enforced only in inventory | Site managers | Add scope type `site`; a site scope covers its locations; enforce it in finance, sales and people reads and writes. |
| No groups | Not needed yet | Roles already are the "group of permissions". A "group of people" (all cashiers of Salman) adds value only with many members; defer. |
| Permission catalog is coarse for money (`expenses.*`) | Section 18 permissions | Rename to `finance.*` with aliases, add the new keys. |
| Two write paths (legacy `/admin/users/...` and `/iam/assignments`) | Hygiene | Retire the legacy routes (separate issue). |
| Payroll amounts visible through payments | Salary privacy | Mask payroll-sourced amounts and persons unless the caller holds `people.payroll.read`. |
| No deny rules, inheritance or wildcards | — | Deliberately absent; keep it that way. |

## 18. Not built now, and why the design still allows it

| Feature | Why not now | Seam that keeps it possible |
| --- | --- | --- |
| **Legal entities** | Only matters for official, separate books per registered company (separate economic codes per branch). Falak does not file taxes. | Add `legal_entity_id` with one default per organization later; a backfill, not a redesign. |
| **Second approver** (answer 10) | Not needed; adds friction. | `entries.status` reserves `draft`. Approval later is a rule "these entries start as draft until someone with `finance.entries.post` posts them". Nothing else changes. |
| **Equipment threshold** (answer 7) | Was about this: a 200,000,000 toman fridge is used for years, so accountants count it as an asset, not as one month's cost; a 300,000 ladle is just a cost. The threshold is the amount where one becomes the other. The `assets` nature already lets the user say "this is equipment"; the threshold would only be an automatic suggestion. | A per-tenant suggestion setting later; depreciation later. |
| **VAT** (answer 11) | Matters only if the tenant charges VAT on its receipts. Then the VAT part of sales is not the business's money. | A `tax` field on the day close and on entry lines; a VAT liability account in the ledger. |
| **Cheques** | Real in Iran, but a lifecycle of its own. | Method `cheque` exists; a cheque record with due date and status attaches to a payment later. |
| **Groups in IAM** | See section 17. | Assignments can later name a group as subject. |

## 19. Migration from today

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

## 20. ADRs: what they are and what the owner decides

An ADR (architecture decision record) is a one-page file in `docs/decisions/` that records one
decision: the context, the decision, the alternatives rejected and the consequences. Falak already
has them (ADR-052 module boundaries, ADR-053 tenant fields). Agents and developers read the
one-line rule of each ADR before changing code, so a decision written as an ADR stays decided.

The owner does not write them. The owner says **accept, change or reject** for each decision below;
the engineer then writes the ADR text and its enforcing test.

| Proposed ADR | Decision |
| --- | --- |
| Entries, natures and categories | One entry shape; 3 entry types; 10 closed natures; tenant categories carry a nature and only toggle core fields (extends ADR-053). |
| Sites | «مرکز» is core org structure; every location belongs to one site; site is an access scope and a money dimension. |
| Parties | A Falak core party directory, separate from Orbit Auth; linked to accounts only through invitations; engagements carry collaboration type. |
| Cross-module facts | Each module commits its own fact plus an outbox event; the other side consumes it idempotently (inbox table) and keeps its own links; no cross-module transaction; every derived record names its source (extends ADR-052). |
| Ledger | Hidden double entry; Jalali fiscal periods for every tenant; period locks. |
| Edit and history rules | Which records are editable, versioned, void-only or immutable; the shared revisions mechanism. |

## 21. Open questions

1. Day close: is one cut-off hour per site enough (for example 04:00)?
2. Tips: should the tip box («صندوق انعام») be a separate cash box, or a part of the main cash box?
3. Should staff (not only managers) be able to record `out` entries from their phone, for example
   small purchases from petty cash?
4. Is there any POS in use today whose daily report could be imported?
5. Should shift staff be able to record a receive with a supplier (receive-first path), or only managers?
6. When a delivered quantity differs from the bill, should the default resolution be "trust the receive" (credit note) or "trust the bill" (inventory adjustment)?
7. May a draft document be deleted by its author, or should even drafts only be voided?
8. Is periodic cost of goods (month-end stock count × last price) acceptable for the first reports, before perpetual valuation exists?

## 22. Files this work touches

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

Docs: `docs/flows/finance/*`, `docs/ui/decisions.md`, `docs/decisions/` (new ADRs),
`apps/api/docs/modules/expenses.md`; handbook `clients/manova/products/falak/modules/finance.md`,
`modules/people.md`, `architecture.md`, `tenancy-and-access.md`, `orbit/architecture/events.md`
(Falak events are missing from the catalog).
