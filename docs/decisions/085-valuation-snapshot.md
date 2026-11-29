---
title: ADR-085 Valuation snapshot
description: Priced records keep their reference-unit rate and equivalent value at the event time, using shared platform rates rather than report-time conversion.
rule: "Every priced record stores its equivalents in the tenant's reference units at the moment of the event; rates are platform data."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [53, 79, 83, 87]
enforced_by: "planned: apps/api/internal/modules/finance/valuation_test.go:TestValuationRateSelectionAndStaleness (M1 #453 planned slice 10; slice issue pending)."
scope: clients
tags: [architecture, finance, money, valuation]
---

# ADR-085: Valuation snapshot

## Status

Accepted, 2026-11-28. This ADR records the accepted [money domain model, section 16](../design/2026-11-26-money-domain-model.md#16-valuation-snapshot-usd-gold-and-other-units).

## Context

Toman totals from different months are misleading in a high-inflation economy. The owner needs the price of each bill, order or entry as it stood at the event, together with its value in units such as USD and gold. Converting an old Toman total with a current rate would erase that history. Backdated records also need the rate from when the money event happened, not from when somebody typed it.

## Decision

### Store the snapshot with every priced record

When an entry, bill line, payment, order total, day close or asset purchase is posted, Falak stores a valuation for each reference unit enabled by the tenant. The defaults are `USD` and `GOLD_18K_GRAM`. Each valuation stores the rate quote reference, `rate_in_irr` and `equivalent_amount` at the record's `occurred_at`. Later rates never change that snapshot.

Every bill line also keeps its unit price and valuations. Item and supplier price history can therefore be read in Toman and in each reference unit.

### Select, override and recompute rates explicitly

- Falak selects the latest quote at or before `occurred_at`. A quote older than 24 hours produces a valuation marked stale.
- A manager may override a rate with a reason. The override is audited.
- Changing an entry's amount or date recomputes its valuation from the rate at the new `occurred_at`. The previous valuation remains in the entry's history.

### Share rates and preserve reports

Reference units and rate quotes are platform data. A configured source is fetched on a schedule and shared by all tenants; tenants read the rates and none writes them. The existing `exchange_rates` table becomes `rate_quotes` in the accepted model.

Reports sum the equivalents stored on the individual records. They never convert a Toman total at today's rate. Paying in a foreign currency is a separate money-account currency feature and remains outside v1; valuation snapshots do not introduce foreign-currency accounts.

## Rejected alternatives

- **Convert totals at report time.** Rejected because later rates would rewrite the apparent historical value.
- **Use the data-entry time.** Rejected because a backdated event must use the rate at its own `occurred_at`.
- **Let each tenant maintain the shared rates.** Rejected because the rate feed is global platform data, read by every tenant and written by none.

## Consequences

- Historical totals remain stable when new quotes arrive, while stale valuations and manual overrides remain visible and auditable.
- Amount and date edits create a new snapshot without erasing the previous valuation from history.
- Reports must read stored record-level equivalents rather than perform a second conversion.
- Foreign-currency payment and account behaviour remains separate from valuation snapshots and outside v1.
