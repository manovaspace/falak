---
title: ADR-056 Naming and commercial scope
description: Falak is the confirmed platform name, with Manova as the company and product names below it; equity and revenue share stay out of scope until a legal structure holds them.
rule: "Name the application and product Falak, with Manova as the company name, and use Falak in new docs and identifiers. Keep equity and revenue share out of the platform until a legal structure holds them, and give the AI assistant no privileged path."
status: accepted
date: 2026-11-04
supersedes: []
superseded_by: []
amends: []
related: [45]
enforced_by: judgment
scope: orbit
tags: [naming, commercial, scope]
---

# ADR-056: Naming and commercial scope

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Accepted, 2026-11-04. Answers question 5 in
`handbook/docs/superpowers/plans/2026-11-04-architecture-decisions.md`.

## Context

"Falak" was used as the platform name in plans and docs but was never recorded as a decision. The
shares and revenue-share idea appears in early notes with no owner, contract or ADR.

## Decision

- **Falak is the application and product name**, owned by Manova. Fryto is tenant #1, not the
  product identity. Product repositories, paths and identifiers are migrated from `fryto-ops` to
  `falak`.
- **Equity and revenue share are out of scope** for the platform until there is a legal structure
  that can hold them. They are commercial instruments, not roadmap features.

### AI assistant identity

The in-app AI setup assistant acts strictly as a scoped member with a service identity (machine
account).

- It is bound by the same `Authorizer.Check` calls as human users: deny by default, with scoped
  role permissions.
- Every action taken by the AI assistant emits an IAM audit log row naming the service actor.
- No bypass or backdoor role exists.

## Rejected alternative

Treating revenue share as a product feature. It creates obligations the code cannot satisfy and
would bind billing to a contract that does not exist.

## Consequences

- New docs use Falak for the application and product and reserve "Manova" for the company and
  staff-facing tools. Product repositories, paths and identifiers move from `fryto-ops` to `falak`.
- The AI assistant has no privileged path: a missing permission fails for it exactly as for a
  member.
- No entitlement, meter or event models shares.
- Revisiting this needs a new ADR with the legal entity and the instrument named.
