---
title: "ADR-061 Falak platform administration: console, plans, module toggles and phone invites"
description: Staff run tenants from a Falak console, plans are data before billing, owners toggle modules within their plan, and members are invited by phone with a shareable link.
rule: "Let staff administer tenants only through the Falak console, with a recorded reason on every write, and never give the console a role editor. Keep each organization's enabled modules inside its plan; owners toggle modules only within that set."
status: accepted
date: 2026-11-09
supersedes: []
superseded_by: []
amends: [54]
related: [45, 54, 55, 59, 60]
enforced_by: judgment
scope: clients
tags: [tenancy, billing, iam, falak]
---

# ADR-061: Falak platform administration: console, plans, module toggles and phone invites

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Accepted, 2026-11-09. Owner decisions recorded from manovaspace/falak#177.

## Context

Falak's web was rejected by the owner and is being redesigned. Modules are switched only with the
`cmd/entitlements` operator command. There is no plan concept and no limit, so nothing in the product
says what a tenant may use beyond the module list an operator wrote.

[ADR-054](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/054-iam-operator-surface.md) named `orbit-staff` as the staff surface. That tool
does not serve Falak: there is no staff UI, and gateway staff routes accept only HS256 tokens signed
with a shared secret that nothing issues to a person. Staff cannot sign in as themselves.

[ADR-055](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/055-metering-and-entitlements.md) says a plan grants module entitlements and limits,
and that billing comes later in Phase 7. Until then the plan has to exist as data.

Orbit Auth invites take an email address only. Falak users sign in with a mobile number, so an
invited member without an email cannot be invited at all.

## Decision

### 1. Staff console

Staff administer tenants in a Falak console app, `apps/console` in `manovaspace/falak`, served on
`console.falak.<env>`.

- Staff sign in with their Keycloak staff identity. The gateway accepts Keycloak staff tokens on
  staff routes. The console never uses the shared-secret HS256 staff tokens; that path stays only for
  `orbit-cli` until it moves to Keycloak too.
- The console calls the same gateway endpoints as the tenant web, with a staff identity and a
  recorded reason on every write. Every write lands in the same audit log.
- The console has no role editor and no second permission model. Tenant roles stay with the tenant
  ([ADR-054](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/054-iam-operator-surface.md)).
- The console never carries tenant branding.

### 2. Plans are data before billing

Falak keeps a plan catalog. A plan row holds a key, a Persian and an English display name, the
modules the plan allows, and limits on the [ADR-055](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/055-metering-and-entitlements.md) meters:
`seats`, `active_items`, `receipts` per month and `storage_bytes`. An empty limit means unlimited.

- Staff assign one plan to each organization.
- The enabled modules of an organization are always a subset of its plan's modules.
- A limit is enforced at write time and answers `403 plan_limit_reached`. Reads never fail on a
  limit.
- Billing attaches prices to plan rows later, without a schema change.
- Fryto moves to a `pilot` plan with every module and no limits, so nothing changes for it.

### 3. Owners toggle modules within the plan

The tenant web opens on a launcher that lists every module.

- A holder of `settings.modules.manage` turns on or off any module the plan allows. The permission is
  seeded on the owner role.
- A module outside the plan shows "request upgrade". The request is recorded and staff are notified
  through orbit-notifications. Staff approve or decline it in the console.
- Turning a module off keeps its data. Its routes answer `403 module_not_enabled`.
- A lapsed or lowered plan never locks a tenant out of members, roles, branding or settings.

### 4. Phone invites with a shareable link

Orbit Auth invites accept an E.164 phone number as well as an email address. An invite carries an
invited tier, and the owner, admin and member authority rules of
[ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) apply unchanged.

- The inviter receives a single-use link once. Only its hash is stored.
- The link expires after 7 days and can be revoked.
- Until the SMS channel is live, holding the link is the proof of invitation, and the new account's
  phone is marked unverified.
- Once the SMS channel is live, accepting also requires a one-time code sent to that phone.

### 5. Accepting an invitation

Added 2026-11-22. Section 4 defined how an invitation is issued; this section defines how it ends in a
person who can work.

- The link opens `/invite` on the tenant host. The token is in the URL fragment, so it never reaches
  a server log, a referrer or a proxy. The page removes the fragment at once and keeps the token in
  memory only.
- The page never learns the recipient. The preview returns the organization, the tier, the expiry,
  the channel and whether an account already exists.
- A person without an account sets a name and a password and is signed in. A person with an account
  signs in and accepts. Both work for phone and email invitations: holding the token of an email
  invitation proves the mailbox, so that account's email is verified.
- An invitation email carries the acceptance link as well as the code. Orbit Auth builds the link from
  `accept_url`, and accepts only hosts listed in `AUTH_INVITE_ACCEPT_HOSTS`.
- Accepting through Falak also grants the Falak role. Tier owner gives `owner`, tier admin gives
  `admin`, and tier member gives the role the inviter chose; a member invitation must name a role.
  The inviter can choose only a role they may already assign, and never owner, admin or
  developer. The organization and the role come from Orbit Auth's answer, never from the browser.
- The membership event grants owner and admin as a fallback, so an invitation accepted outside Falak
  ends in the same place. The event never grants a member role.
- Staff create a tenant and invite its first owner from the console, and can invite another owner
  later. The Falak API forwards the staff member's own Keycloak token to the gateway; Falak holds no
  staff credential. The reason is mandatory and audited. The link is shown once.

## Consequences

- The console and the tenant web share one API and one audit log. A staff action differs from a
  tenant action only in the actor and the recorded reason.
- Staff authentication moves from shared-secret HS256 tokens to Keycloak.
- Falak owns plan and subscription tables until billing exists.
- A new limit error, `403 plan_limit_reached`, is distinct from `403 module_not_enabled` and from
  `forbidden`.
- Invite links are bearer secrets. They are single-use, short-lived, revocable, rate limited and
  never logged.
- [ADR-054](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/054-iam-operator-surface.md) is amended: for Falak, the console, not
  `orbit-staff`, is the staff surface. It still has no role editor.

## Alternatives considered

- **A generic Orbit staff console.** Reusable, but slower to build, and no second product needs it
  yet.
- **A hidden admin area inside the tenant web.** It mixes staff and tenant surfaces on tenant hosts.
- **Module toggles without plans.** There is no place to put limits, so billing would need a later
  migration.
- **A request-only launcher.** Staff become a bottleneck for modules the tenant already pays for.
- **Free self-enable.** There is no commercial boundary.
- **Email-only invites.** Falak users have no email login.
- **Owner-created accounts with temporary passwords.** Passwords travel out of band, and accounts
  exist before the person consents.

## Related

- [ADR-045: SaaS tenancy and access model](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md)
- [ADR-054: IAM operator and support access](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/054-iam-operator-surface.md)
- [ADR-055: Metering and entitlement projection](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/055-metering-and-entitlements.md)
- [ADR-059: IAM is a bounded context inside orbit-auth](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/059-iam-bounded-context-in-orbit-auth.md)
- [ADR-060: Tenant hosts and organization slugs](060-tenant-hosts-and-slugs.md)
- [Falak tenancy and access](https://github.com/manovaspace/handbook/blob/main/docs/clients/manova/products/falak/tenancy-and-access.md)
- [Falak accounts and access](../accounts-and-access.md)
