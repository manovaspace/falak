---
title: ADR-084 Discrepancies
description: Detected operational and money mismatches become persistent, owned discrepancy records with explicit or automatic resolutions and never silently change facts or block work.
rule: "Record every detected mismatch as a persistent discrepancy with an owner and a resolution, and never resolve it silently or use it to hard-block work."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [079, 080, 082, 083, 086, 087]
enforced_by: "planned: apps/api/internal/modules/sales/business_date_test.go:TestBusinessDateAttribution (manovaspace/falak#454 planned slice 2; slice issue pending); planned: apps/api/internal/modules/sales/day_close_integration_test.go:TestDayCloseCreatesCashAndSettlementDiscrepancies (manovaspace/falak#454 planned slice 3; slice issue pending); apps/api/internal/modules/discrepancies/quantity_test.go:TestConvertQuantityAppliesFactorBeforeTolerance, TestCompareQuantityToleranceAndUnitConversion, TestComparePriceUsesTolerance; apps/api/internal/app/purchase_discrepancies_integration_test.go:TestPurchaseDiscrepancySelfClosesOnSecondReceive, TestAcceptedVarianceNeedsNoteAndIsNotReopened, TestUnlinkReopensUnbilledReceiveAtOnce, TestVoidingBillReopensReleasedReceiveAtOnce, TestUpdateEntryRejudgesUnitPrice (manovaspace/falak#658); apps/api/internal/modules/expenses/describer_bill_line_integration_test.go:TestBillLineDescriberFollowsBillVisibility (manovaspace/falak#658); planned: apps/api/internal/modules/finance/discrepancies_integration_test.go:TestDiscrepancySelfClosing (manovaspace/falak#454 planned slice 4; slice issue pending); apps/api/internal/modules/expenses/reconciliations_integration_test.go:TestReconciliationDifferenceSelfClosesAfterMissingEntries (manovaspace/falak#454)"
scope: clients
tags: [architecture, finance, sales, discrepancies, reconciliation, day-close]
---

# ADR-084: Discrepancies

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

Billed and received quantities can differ, a counted cash box can disagree with expected cash, and
a bank or marketplace settlement can differ from the day close. These are operational facts to
resolve, not validation errors that should stop work or transient notifications that can disappear.

The accepted [discrepancy model](../design/2026-11-26-money-domain-model.md#15-discrepancies-مغایرت)
keeps the mismatch visible while leaving each source fact owned by its module. It also connects
[account reconciliation](../design/2026-11-26-money-domain-model.md#7-money-accounts-and-balances)
and the [day close](../design/2026-11-26-money-domain-model.md#17-day-close-and-sales) to the same
record and resolution model.

## Decision

### Persistent records and kinds

Every mismatch the system detects becomes one persistent discrepancy rather than a silent fix or an
error message alone. Its record includes organization and site, kind, `open`, `resolved` or
`dismissed` status, one or more source references, expected and actual values, difference and unit,
detection time, default role and optional assignee and due date. Resolution records its kind, note,
actor, time and resulting references. A discrepancy is never deleted.

The designed kinds and their meanings are:

| Kind | Meaning and default treatment |
| --- | --- |
| `quantity_short` | Received is below billed. Payable uses received quantity times bill unit price, and the difference is credit expected from the supplier. Resolution may be a credit note, an explained loss or a later delivery. |
| `quantity_over` | Received exceeds billed. Stock follows the receive and the extra has no cost yet; resolution may be a later bill, free goods or return. |
| `price_variance` | The bill price differs from agreed or last price beyond tolerance. This is informational and the bill price stands until accepted or disputed. |
| `unbilled_receive` | A receive has no bill after the configured delay, seven days by default. Link a bill or mark “no invoice” with substitute evidence. |
| `cash_over_short` | Counted cash differs from expected cash at day close. Record an adjustment and explanation, optionally assigning the shift cashier. |
| `settlement_mismatch` | A bank or marketplace settlement differs from expectation. Correct the close, record a fee or follow up with the platform; there is no automatic source-fact rewrite. |
| `reconciliation_difference` | A counted account balance differs from the derived balance. Record the missing entries or a reasoned adjustment; recording the missing entries closes it automatically. |
| `cheque_bounced` | A bounced cheque reopens its obligation and requires replacement, another payment or follow-up. |
| `asset_count_difference` | An asset is missing or unknown at count. Resolve by finding it, writing it off or registering the new asset. |

Compare quantities after the item's supplier unit conversion. A missing conversion opens its own
discrepancy rather than producing a false mismatch. Tolerance may be configured per item or
category, such as a percentage or absolute quantity. Inside tolerance, open no discrepancy but keep
the variance in reports.

Discrepancies self-close when the later fact resolves them: a completing receive, a covering credit
note or a source void closes the record with that closing record as its resolution. If a bill
arrives after its original month closes, the bill posts in the open month and the discrepancy links
both facts.

### Ownership, notice and continued work

Each kind has a default owner role: Inventory management for quantity, Finance for price and
settlement, and the site manager for cash. Assignment follows site scope and the
[IAM containment rules](../design/2026-11-27-iam-design.md#6-scopes).

Discrepancy records remain module-owned. Open records appear in the owning module's “needs
attention” strip and in one cross-module inbox. In-app notifications fire when a discrepancy opens
and when it ages past its due date; Telegram or SMS notifications are later options.

An open discrepancy never hard-blocks operational work. Only closing a period warns about open
discrepancies in that period. Automatic effects defined for a kind remain explicit, traceable
records and resolutions; the system never invisibly edits an independent source fact to make a
mismatch disappear.

### Day close and reconciliation inputs

The day close supplies cash and settlement discrepancies. Expected cash is opening cash plus cash
sales and cash in, minus cash out. Counted cash produces `cash_over_short` when it differs. Card
sales by terminal establish the expected bank settlement, and marketplace settlements are compared
with their expected amounts; mismatches become `settlement_mismatch`.

There is one day close per site and business date. One organization cut-off setting defaults to
04:00 and may be overridden per site, so activity after midnight belongs to the intended business
day. A closed day is locked and reopening is audited.

Separately, account reconciliation compares a user's counted real balance with the derived system
balance. The difference is visible as `reconciliation_difference`; a reasoned `adjustment` records
an accepted correction, while finding and entering the missing records self-closes the discrepancy.

## Rejected alternatives

- Silent automatic correction of either source fact was rejected because it destroys the evidence
  needed to resolve the operational mismatch.
- A disappearing notification or a validation error without a persistent record was rejected
  because ownership, aging and resolution would be lost.
- Comparing raw units without supplier conversion, or opening discrepancies inside configured
  tolerance, was rejected because it creates false work.
- Hard-blocking receives, bills, closes or later work while a discrepancy is open was rejected;
  only period close carries a warning.

## Consequences

- Quantity, price, cash, settlement, reconciliation, cheque and asset mismatches share a persistent
  status and resolution trail without centralizing ownership of their source facts.
- Site-scoped ownership, a common inbox and aging notifications make unresolved work visible
  without stopping daily operations.
- Later receives, credit notes, source voids and recovered entries can close discrepancies with an
  exact closing reference rather than a manual status change alone.
- Day-close business-date attribution and account reconciliation use the same discrepancy model,
  while their adjustment and reopening actions remain explicit and audited.
