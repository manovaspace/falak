---
title: ADR-088 Ledger
description: Posted money records deterministically produce a hidden balanced double-entry ledger with Jalali periods, while early reports read the source records directly.
rule: "Hidden double entry; Jalali fiscal periods for every tenant; period locks."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [52, 79, 83, 85, 86, 87]
enforced_by: "planned: apps/api/internal/modules/finance/ledger_test.go:TestDeterministicBalancedPostings and apps/api/internal/modules/finance/ledger_integration_test.go:TestBackfillAndReportParity (M8 #460 planned slices 1-4; slice issue pending)."
scope: clients
tags: [architecture, finance, ledger, jalali, reporting]
---

# ADR-088: Ledger

## Status

Accepted, 2026-11-28. This ADR records [money domain model, section 22](../design/2026-11-26-money-domain-model.md#22-ledger-hidden) and the first-release delivery cut in [section 27.1](../design/2026-11-26-money-domain-model.md#271-scope-cuts-for-the-first-releases).

## Context

Correct cash per account, profit per site and obligations such as tips, wages, tax and personal accounts require double entry. Retrofitting it onto loosely recorded data would require manual reclassification. Falak's accepted money records already carry their type, category nature, money account, counterparty and site, so a posting is a deterministic function of those facts.

The ledger is the target model, but its engine does not block the first money releases. Reports read the complete source records until the engine arrives; the engine can then be backfilled without re-entry.

## Decision

### Hidden balanced double entry

Every posted entry, payment and transfer writes a balanced journal entry. Users never see debit and credit. The seeded chart of accounts maps the ten natures and the money accounts into the Iranian کل / معین structure. Site, party and person on each posting form the تفصیلی level, making an accountant export a mapping rather than a manual reconstruction.

The ledger remains hidden behind product concepts and reports; it does not introduce a user-facing debit-and-credit workflow.

### Jalali periods and corrections

Every tenant uses fiscal periods that are Jalali months of the Jalali year. Closing a month locks it. A late correction posts in the open month and carries a reference to the original record; it does not rewrite the locked month.

### Deferred deterministic engine

The ledger engine ships in M8. Until then, v1 reports are computed directly from entries, payments and transfers: profit and loss by nature, cash per account, and totals by site, category and recorder. This is a delivery cut, not a different ledger decision.

Because postings are deterministic functions of those records, the M8 engine is backfilled from them. No source record is entered again and no row is manually reclassified for backfill.

## Rejected alternatives

- **Leave double entry out of the target model.** Rejected because later manual reconstruction would lose the cash, site-profit and obligation consistency the design requires.
- **Expose debit and credit to ordinary users.** Rejected; the chart and journal stay hidden.
- **Use tenant-specific or non-Jalali fiscal periods.** Rejected; every tenant uses Jalali months within the Jalali year.
- **Edit a closed month for a late correction.** Rejected; the correction belongs in the open month with an original-record reference.
- **Wait for the ledger engine before shipping reports.** Rejected because the source records support direct reports and deterministic later backfill.

## Consequences

- Entries, payments and transfers must retain the nature, account, counterparty and site facts needed for deterministic posting.
- Direct-record reports and later ledger reports describe the same accepted money model; parity and backfill tests are planned for M8.
- Period locks preserve closed Jalali months, while corrections remain possible in an open month with traceable references.
- Accountants can receive a chart mapping without exposing double-entry mechanics throughout the product.
