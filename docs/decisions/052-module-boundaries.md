---
title: ADR-052 Module boundaries
description: Inventory and expenses stay one deployable but two bounded modules, with cross-module reads through a port and entitlement keys as the product boundary.
rule: "Keep inventory and expenses as separate bounded modules in one deployable, reading across them only through a module port and never through another module's SQL. Treat the entitlement keys as the product boundary, and add a contract test for each new cross-module read."
status: accepted
date: 2026-11-04
supersedes: []
superseded_by: []
amends: []
related: [42, 45, 48]
enforced_by: clients/manova/falak/apps/api/internal/modules/boundary_test.go:TestCrossModuleSQLBoundary
scope: clients
tags: [architecture, modules, fryto, boundaries]
---

# ADR-052: Module boundaries

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Accepted, 2026-11-04. Answers question 1 in
`handbook/docs/superpowers/plans/2026-11-04-architecture-decisions.md`.

## Context

Fryto Ops carries inventory and expenses in one API. They are separate Go packages with separate
tables and separate screens, but one binary and one schema. Naming the long-term modules fixes
route ownership, entitlement keys and what an expense may compose.

## Decision

Keep **one deployable, two bounded modules**:

- `inventory` owns stock, items, locations and movements.
- `expenses` owns expenses (formerly receipts), payments and expense categories.
- An expense references inventory items but never writes inventory tables. Cross-module reads go
  through the module's Go port, never through another module's SQL.
- The entitlement keys `inventory` and `finance` are the product boundary; they already gate
  screens and routes.

Service extraction stays possible later because the boundary is an interface, not a shared table.

## Rejected alternative

Split them into two services now. A split adds a network hop, a second schema and a second deploy
before there is a second tenant, while the entitlement keys already give the product boundary.

## Consequences

- A new cross-module read needs a port method and a contract test, not a join.
- One schema migration still covers both modules; that is acceptable while one deployable exists.
- If a second paying tenant appears with different scaling, the ports make extraction a deploy
  decision rather than a rewrite.
