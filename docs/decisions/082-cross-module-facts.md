---
title: ADR-082 Cross-module facts
description: Inventory and finance keep independent facts synchronized through transactional outbox events, idempotent consumers, deterministic writes and module-owned references and links.
rule: "Commit each module's own fact and outbox event without a cross-module transaction, consume events idempotently with deterministic derived keys, and keep links module-owned behind shared Ref and Describer ports."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: [052]
related: [079, 080, 083, 084]
enforced_by: "planned: apps/api/internal/platform/outbox/envelope_contract_test.go:TestCrossModuleEventEnvelopeContract (manovaspace/falak#459 planned slice 1; slice issue pending); planned: apps/api/internal/modules/inventory/purchase_events_integration_test.go:TestPurchaseConsumerReplayIsIdempotent (manovaspace/falak#459 planned slice 6; slice issue pending); apps/api/internal/app/purchase_discrepancies_integration_test.go:TestPurchaseDiscrepancyReplayIsIdempotent (manovaspace/falak#658; replays the expenses receive projection and bill-first outcomes); existing: apps/api/internal/modules/boundary_test.go:TestCrossModuleSQLBoundary"
scope: clients
tags: [architecture, modules, events, outbox, idempotency, inventory, finance]
---

# ADR-082: Cross-module facts

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

A chicken delivery creates two truths: Inventory owns what arrived, how much and where; Finance
owns what is owed, to whom and at what price. Neither module may write the other's tables, and the
split API processes cannot rely on one shared `*sql.Tx`. The design nevertheless requires bill-first
and receive-first work, safe redelivery and useful drill-down in both directions.

This ADR extends [ADR-052](052-module-boundaries.md) with the accepted
[cross-module consistency](../design/2026-11-26-money-domain-model.md#11-cross-module-consistency-buying-chicken)
and [source-reference](../design/2026-11-26-money-domain-model.md#12-source-references-across-modules)
rules. It does not permit cross-module SQL or shared module-owned tables.

## Decision

### Own fact plus outbox event

Each module commits its own fact and its transactional outbox event in one local transaction. A
consumer records its own fact and link in a later transaction. There is no cross-module database
transaction and no saga compensation for independently true facts; a failure is surfaced for
attention rather than erasing a delivery or an obligation.

A “purchase” is not a third entity. It is a line-level, many-to-many link between receive batches
and bills.

Both entry paths are supported:

- **Bill first.** Finance validates proposed receive allocations through the read-only Inventory
  `ValidateReceive` port, then commits the bill and `finance.purchase.posted`. Inventory consumes
  the event and creates a receive batch whose `request_id` is a UUIDv5 of `(org, bill id, bill line
  id, allocation index)`. Inventory emits `inventory.receive.recorded`; Finance stores the link and
  received quantity. Until then, the line is pending; a refused receive retains the Inventory error
  and a corrected allocation emits a new event for that line only.
- **Receive first.** Inventory records the receive with an optional supplier and an “invoice later”
  flag, then emits `inventory.receive.recorded`. Finance projects it as «دریافت‌شده، بدون فاکتور»,
  valued at the item's last bill price for accrual reports. A manager later selects matching
  receives for a bill. Linking writes only in Finance and does not call Inventory again.

### Module availability and later valuation

The [module availability rules](../design/2026-11-26-money-domain-model.md#11-cross-module-consistency-buying-chicken)
keep each module useful on its own. Inventory without Finance keeps receives working and still
writes events. When Finance is enabled later, the owner may import unbilled receives from a chosen
date. Finance without Inventory uses free bill lines; `ValidateReceive` returns
`module_not_enabled`, allocation fields are hidden, and no event asks Inventory for anything.

For later valuation, linking a priced bill line to a receive makes Finance emit
`finance.purchase.costed`. Inventory owns the receive cost layer and values consumption and waste,
using moving average per item and site first, then emits `inventory.usage.valued`; Finance posts
cost of goods. Until that exists, periodic cost of goods is opening stock + purchases − closing
count, valued at last price.

### Idempotency and references

Every consumer writes `<schema>.processed_events(envelope_id PRIMARY KEY, org_id, processed_at)` in
the same transaction as its effect. Every derived write also has a deterministic key, such as a
batch `request_id` or payment `idempotency_key`. The inbox suppresses duplicate delivery; the
deterministic key also protects the derived write when events are replayed from backup.

The shared `internal/platform/refs` package defines `Ref{Module, Type, ID, Version}`. A derived
record stores `source_module`, `source_type`, `source_id` and `source_version` as indexed columns,
not JSON. `source_version` records the source version used and lets a reader detect a later source
revision.

Each module owns its own `<schema>.links` rows and writes only those rows. The shared package owns
relation names `derived_from`, `matches`, `settles`, `reverses` and `returns`; there is no shared
`public.links` table. Drill-down uses each module's batch-shaped
`Describer.DescribeMany(ctx, refs)` port. Its summaries carry accessibility, label, status, path and
optionally amount, and run with the caller's principal so inaccessible references return a generic
label and no amount. Split mode uses the module's internal describe endpoint, not cross-module SQL.

### Events, edits and voids

The envelope is `orbit-kit/messagebus.Envelope` with `id`, `type`, `timestamp`, `correlation_id`,
`trace_id`, `payload` and `metadata`. Falak adds only the designed conventions:

- `metadata.org_id`, `metadata.actor_subject` and `metadata.schema = "v1"`;
- `id` is the consumer's idempotency key;
- `correlation_id` identifies the user request that started the chain, so the resulting bill,
  receives and journal entry share it in logs; and
- the payload carries `ref` for the changed record and `source` for its own source, when present.

Posted field edits do not propagate between independent facts. A posted bill-price edit changes
Finance only; a quantity correction is a new Inventory adjustment. Voiding a bill unlinks its
receives and returns them to «بدون فاکتور»; it never reverses physical stock. A real return requires
a new Inventory return movement and a linked Finance credit note.

More generally, a record that is only a derivation follows its source's reversal. An independent
fact is flagged and never rewritten by the consumer. Billed and received quantities remain separate
facts, and their variance is resolved in the owning module or accepted with a note.

## Rejected alternatives

- One cross-module SQL transaction was rejected because it works only in the combined process,
  couples lock lifetimes and turns later service extraction into a rewrite.
- Saga compensation was rejected because goods received and money owed remain independently true;
  the system must flag a failed projection, not pretend either event did not happen.
- A shared links or history table and direct cross-module queries were rejected because they would
  make every module a writer or reader of another module's storage.
- Propagating posted edits or voids into independent facts was rejected because a bill edit cannot
  change physical stock and a stock correction cannot silently rewrite a supplier bill.

## Consequences

- Cross-module screens can show pending and failed states for a short eventual-consistency window
  without weakening either module's ownership.
- Event replay and redelivery do not duplicate stock, payments or projections when both the inbox
  and deterministic keys are applied.
- Each side can answer its own link queries, while `Describer` preserves field and record access
  during drill-down.
- Corrections remain explicit facts in their owning modules, with discrepancies and attention
  states instead of invisible synchronization.
