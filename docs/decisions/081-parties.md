---
title: ADR-081 Parties
description: A tenant-owned party directory represents business relationships separately from Orbit Auth accounts and memberships, with explicit identity links and time-bounded engagements.
rule: "Keep a tenant-owned Falak party directory separate from Orbit Auth accounts and memberships, link parties to members only by accepted invitation or explicit manager action, and put collaboration type on engagements."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [059, 079, 080, 083]
enforced_by: "planned: apps/api/internal/modules/parties/parties_integration_test.go:TestPartyDirectoryTenantIsolation (manovaspace/falak#453 planned slice 3; slice issue pending); planned: apps/api/internal/modules/identity/party_invites_integration_test.go:TestAcceptedInvitationLinksNamedParty (manovaspace/falak#453 planned slice 3; slice issue pending); planned: apps/api/internal/modules/identity/party_invites_integration_test.go:TestPartyLinkRequiresInvitationOrManagerAction (manovaspace/falak#453 planned slice 3; slice issue pending); planned: apps/api/internal/modules/identity/party_invites_integration_test.go:TestAcceptanceLeavesOnePartyPerMember (manovaspace/falak#453 planned slice 3; slice issue pending)"
scope: clients
tags: [architecture, parties, identity, tenancy, people, engagements]
---

# ADR-081: Parties

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

A supplier, landlord, cash-paid employee or customer may never sign in. Conversely, an Orbit Auth
account can exist before it has any Falak business relationship, and membership describes access
to one organization rather than a supplier's payment details or an employee's engagement.

The accepted model distinguishes these concepts in
[Parties and identity](../design/2026-11-26-money-domain-model.md#10-parties-and-identity). Orbit
Auth has no placeholder person: every account is login-capable, and an invitee exists only as an
invitation until acceptance. A business directory therefore cannot live in Orbit Auth.

## Decision

### Three concepts and a tenant directory

Keep the three concepts separate:

| Concept | Owner | Meaning |
| --- | --- | --- |
| Account | Orbit Auth | One global login for a human, using mobile, email, username, password or Google. |
| Member | Orbit Auth membership plus Falak roles | An account belonging to one organization, with tier, state and access. |
| Party | Falak tenant data | A person or organization this business deals with, whether or not they sign in. |

Falak owns a party directory in each organization. Parties may be people or organizations and carry
business data such as names, national identifiers, contact details and payment details. Party roles
describe relationships such as staff, supplier, customer, landlord, owner, courier or authority. A
party is complete without an account or membership. Falak, not an Orbit token, owns the party's
display name.

### Explicit account links

Never link a party to an account by phone match alone. Phone numbers can be recycled. A link occurs
only through:

1. an invitation that names the party and is subsequently accepted; or
2. an explicit manager action declaring that a member is that party.

When a manager invites an existing party, the invitation carries the party id. On acceptance, the
Falak invitation consumer sets that party's `user_subject`. When a directly invited member has no
party yet, acceptance creates one with role `staff`. After acceptance, every member has exactly one
party in that organization, and the member and party represent the same human in Falak lists.

One human working with several businesses has a separate party row in each organization. Those
rows may point to the same Orbit subject, but no party row is shared between tenants.

### Engagements and migration

Collaboration type belongs to an engagement, not permanently to the person or party. An engagement
is time-bounded, may name a site, and has a closed type with an open label: `full_time`,
`part_time`, `hourly`, `daily`, `contractor`, `intern` or `partner`. It also carries position and
the employment fields defined by the design. A party can consequently have different engagements
over time or at different sites without changing their identity.

The [migration model](../design/2026-11-26-money-domain-model.md#26-migration-from-today) folds
existing providers into supplier parties and account holders into parties beside their money
accounts. People-document employees become parties with engagements; their pay profiles remain in
People. Existing subject references converge on `parties.user_subject` rather than introducing a
second identity directory.

## Rejected alternatives

- Putting suppliers and non-signing staff in Orbit Auth was rejected because accounts are logins,
  not placeholder business contacts, and party payment details are tenant business data.
- Automatic phone-based linking was rejected because a recycled number could join the wrong human
  to a party and its history.
- One global party row shared by tenants was rejected; only the Orbit subject may be common across
  a person's separate tenant parties.
- Storing collaboration type directly on a party was rejected because collaboration is a dated,
  site-specific engagement rather than an intrinsic property of a person.

## Consequences

- Most parties never need credentials, while members receive a consistent party identity after
  invitation acceptance or an explicit manager link.
- Identity linking is deliberate rather than inferred from reusable contact data.
- Party history remains tenant-owned, and the same human can have independent relationships with
  several businesses without cross-tenant business rows.
- People retains pay profiles while the core directory supplies the shared party and engagement
  identity used by money and structure records.
