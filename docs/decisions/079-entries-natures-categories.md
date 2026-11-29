---
title: ADR-079 Entries, natures and categories
description: One money entry shape uses closed system meaning and open tenant vocabulary, while payments, balances, tips, day closes and instants retain distinct rules.
rule: "Use one entry shape with three user entry types and three system entry types and ten closed natures, while tenant-owned categories each carry exactly one nature and configure only core fields."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: [053]
related: [080, 081, 082, 083, 084]
enforced_by: "planned: apps/api/internal/modules/finance/categories_test.go:TestCategoryNatureAndCoreFieldToggles (manovaspace/falak#453 planned slice 5; slice issue pending); planned: apps/api/internal/modules/finance/entries_test.go:TestEntryShapeAndTypeContract (manovaspace/falak#453 planned slice 6; slice issue pending); planned: apps/api/internal/modules/finance/payments_test.go:TestPaymentSpreading (manovaspace/falak#453 planned slice 7; slice issue pending); planned: apps/api/internal/modules/finance/reports_test.go:TestNatureToReportMapping (manovaspace/falak#455 planned slice 1; slice issue pending); planned: apps/web/src/lib/expense-edit.test.ts:preserves real purchase and payment times (manovaspace/falak#450, existing slice issue)"
scope: clients
tags: [architecture, finance, entries, natures, categories, tenancy]
---

# ADR-079: Entries, natures and categories

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

Rent, salary, R&D, supplier bills and tip payouts need one operational workflow, but tenants need
their own category names. Fixed reports must nevertheless have the same meaning for every tenant.
The accepted model separates the record shape, system meaning and tenant vocabulary in its
[summary](../design/2026-11-26-money-domain-model.md#1-summary),
[entry types](../design/2026-11-26-money-domain-model.md#2-entry-types-how-many),
[natures](../design/2026-11-26-money-domain-model.md#3-natures-the-closed-set) and
[category rules](../design/2026-11-26-money-domain-model.md#41-how-closed-natures-and-open-categories-live-together).

## Decision

### One entry and its classification

Use the [single entry model](../design/2026-11-26-money-domain-model.md#5-the-entry) for every
money event. Its core fields include the instant, amount and currency, money account, counterparty,
person, site, category, description and attachments. Optional entry lines and site allocations do
not create per-purpose record shapes. An entry does not store a nature directly; reports obtain it
from the category.

The closed entry types are:

- User types: `out`, `in` and `transfer`.
- System types: `opening`, `adjustment` and `reversal`.

A transfer is one entry with two of the organization's accounts, no counterparty and no nature. It
cannot change profit. A transfer fee is a separate line with nature `operating`, not a mismatch
between an `out` and an `in`. An unpaid bill remains an `out`; payment state is not another entry
type.

The ten closed natures are `sales`, `cost_of_sales`, `staff`, `operating`, `other_income`, `tax`,
`assets`, `owner`, `financing` and `held_for_others`. Reports and accounting depend on natures, not
on tenant labels. The opposite of a nature's normal direction represents its refund or correction,
so the set does not fork into separate refund natures.

Each tenant category has exactly one nature. A child inherits its parent's nature and may override
it. Once an entry uses a category, that nature is locked; changing meaning requires a new category
and archival of the old one, or an audited support reclassification. Category trees have at most
three levels. The six category toggles—counterparty, person, site, item lines, attachment and
period—only make existing core fields required, optional or hidden. Code, reports and permissions
never branch on a category label. An optional standard-category mapping supports benchmarks without
making tenant labels machine meaning.

This extends [ADR-053](053-tenant-field-configuration.md), without weakening it. Required fields
and entry lines remain relational. Up to ten tenant custom fields remain validated, versioned
`extras` for display, search, filtering and export; they never become system-report terms and never
cause per-tenant DDL.

### Payments, balances and tips

Under the [bill and payment rules](../design/2026-11-26-money-domain-model.md#6-bills-payments-and-spreading-a-payment),
a payment allocates to open entries for one counterparty. “Pay supplier” proposes allocations to
that supplier's open bills, oldest due date first, and the user may change the split before saving.
The usual bill-and-immediate-payment flow saves the entry and its fully allocated payment together.
An excess remains an unallocated prepayment for a later bill from that supplier. Paid, remaining,
partial and overdue states are derived from allocations. Voiding a payment voids its allocations.

Money-account balances are derived from entries, payments and transfers rather than stored as an
independent total, as specified for
[money accounts and balances](../design/2026-11-26-money-domain-model.md#7-money-accounts-and-balances).
Reconciliation compares a counted real balance with the derived balance; recording the difference
requires a reason and creates an `adjustment`. A payment from a `personal` account creates a current
account for its holder: the business may owe that person, or the person may owe the business. Its
nature is `owner` for an owner and `financing` for anyone else.

[Tips](../design/2026-11-26-money-domain-model.md#8-tips-separate-from-salary) use
`held_for_others`, never `sales` when received or `staff` when paid. Each site has a separate tip
cash box, «صندوق انعام», counted separately at day close. A tip belongs to one person or to “shared”;
shared tips are split at payout, not at recording. A payout may be separate or accompany payroll,
but it remains distinct from salary. Cash handed directly to a worker is at most a memo and never
changes a business balance.

### Day-close grain, methods and time

The [day close](../design/2026-11-26-money-domain-model.md#17-day-close-and-sales) is the source
fact for one site's business day. There is one close per site and business date. Summary day closes
and itemized orders never both feed revenue for the same site and day. The organization cut-off
hour defaults to 04:00, with an optional per-site override, so post-midnight activity can remain in
the preceding business day. Closing locks the record; reopening is audited.

[Payment methods](../design/2026-11-26-money-domain-model.md#171-orders-channels-and-payment-methods)
are a closed list: cash, card on POS, card to card, bank transfer, cheque, online gateway,
marketplace, wallet and other. Owners add money accounts and channels, including their integration
settings; they do not add payment methods. A new method requires a Manova release.

The [date and time rule](../design/2026-11-26-money-domain-model.md#21-date-and-time) distinguishes
three storage kinds. Moments such as `occurred_at` and `paid_at` are UTC `timestamptz` values shown
in Asia/Tehran with a Jalali date-and-time picker. Calendar days such as due dates, period
boundaries and a day-close business date are `date` values with a Jalali date-only picker. Fiscal
periods and bill periods store a Jalali year and month. Day attribution, “today” and valuation
timing use the moment's Tehran date; moments are not replaced by a fixed noon UTC.

## Rejected alternatives

- Different record shapes for expenses, bills, salary and tips were rejected because the accepted
  model changes classification, not the entry shape.
- Open natures or behavior attached to tenant labels were rejected because they would make reports
  tenant-specific. Category-driven behavior beyond core-field configuration is likewise excluded.
- Treating a transfer as an `out` plus an `in`, or treating tips as sales and salary, was rejected
  because both distort reports.
- Tenant-defined payment methods and date-only storage for money events were rejected because
  reconciliation needs known methods and valuation and day attribution need real instants.

## Consequences

- One fixed nature-to-report mapping works across tenants while category vocabulary stays open.
- Payment allocation and account balances remain derived and auditable; personal payments create an
  explicit current-account obligation rather than disappearing into an expense total.
- Tips, transfers, assets, owner movements and financing stay outside operating cost where the
  design requires it.
- Day closes provide daily sales, cash, settlement, marketplace and tip facts without forcing
  per-order entry, while their business-date rule remains explicit and testable.
- The existing `extras` validation, relational line items, sensitive-field masking and prohibition
  on per-tenant DDL remain in force under ADR-053.
