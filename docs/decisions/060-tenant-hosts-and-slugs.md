---
title: ADR-060 Tenant hosts and organization slugs
description: Every tenant enters Falak on its own host named after its slug, with the slug owned by Orbit Auth, a public tenant lookup for the edge, and the rule that the host selects and brands but never authorizes.
rule: "Resolve every tenant from its own host slug before a page renders, and never let the host grant access; authorize only by the token's org claim. An unknown host answers 404, a failed lookup answers 503, and nothing falls back to a default tenant."
status: accepted
date: 2026-11-07
supersedes: []
superseded_by: []
amends: []
related: [28, 45, 46, 56, 59]
enforced_by: clients/manova/falak/apps/web/src/lib/tenant/proxy-logic.test.ts
scope: orbit
tags: [tenancy, hosts, slugs, falak, edge]
---

# ADR-060: Tenant hosts and organization slugs

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Accepted, 2026-11-07.

## Context

[ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) isolates tenants by `org_id`, row-level security and
the token's `org` claim, but gave each tenant no address of its own: every tenant used one host,
shared one browser origin (so shared `localStorage`), and the sign-in page could not be branded
because the branding route needed a session.

## Decision

| # | Decision |
| --- | --- |
| H1 | **One host per tenant**: `<slug>.falak.<env>` (demo: `*.falak.demo.manova.space`). Falak's modules (انبار, مالی, People, IAM) are inside it, not on their own hosts. |
| H2 | **The slug belongs to Orbit Auth** (`organizations.slug`): 3 to 30 lowercase letters, digits and single hyphens, starting with a letter, with a reserved list. A registry of every slug an organization has held keeps a slug unique across organizations and across time: a rename never frees an old host for someone else, and the old host redirects. |
| H3 | **The host selects and brands; it never authorizes.** Every authenticated request is scoped by the access token's `org` claim ([ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) D3). An account on a host of an organization it does not belong to sees "not a member" and nothing loads. |
| H4 | **A public, minimal lookup** serves the edge before sign-in: organization id, name, current slug and whether the slug is retired. Orbit Auth answers it unauthenticated (`TenantService.ResolveTenant`), the gateway exposes it, and Falak adds its branding. It never returns members, roles or entitlements. |
| H5 | **Unknown or unavailable never falls back to a default tenant.** An unknown host is a 404, a failed lookup a 503, a retired slug a redirect. Hosts that name no tenant (the legacy host, the apex) are served as before until retired. |
| H6 | **Login is per tenant host.** Each tenant is its own origin, so the refresh cookie (host-only) and `localStorage` are isolated without more work. A central login with token handoff is deferred until multi-tenant staff need one login. |
| H7 | **One API host.** Tenancy comes from the token, never from the API host. There are no per-tenant API hosts. |
| H8 | **Wildcard TLS** for `*.falak.demo.manova.space` is issued where the zone's DNS is controlled; the Cloudflare zone stays DNS-only. Custom domains per tenant are deferred. |

> **Note, 2026-11-22:** [ADR-062](062-central-sign-in-host.md) (accepted) keeps H6. Each tenant host keeps its own login. Google sign-in returns through one fixed auth host per environment, which hands the browser back to the tenant host. H1 to H8 are unchanged.

## Consequences

- Orbit Auth gains a slug column, a registry table, a rename operation (owner only) and a public
  resolve call; the gateway gains `GET /api/v1/public/tenants/{slug}`.
- Falak's web edge (`proxy.ts`) resolves the host before any page renders and brands the sign-in
  page; its API exposes `GET /api/v1/public/tenants/{slug}` with the logo and icon.
- Publishing a tenant host requires the wildcard DNS record and certificate, an owner-gated change
  outside the repositories.
- A reserved-slug list must stay in step between Orbit Auth and the web edge.

## Alternatives considered

- **A host per product** (`fryto.anbar...`, `fryto.mali...`): rejected. Falak is the entry; the
  products are modules inside it.
- **Path-based tenants** (`/t/fryto`): rejected. A shared origin shares `localStorage` and the
  cookie, and a path is not an address a tenant can own.
- **A slug owned by Falak**: rejected. It duplicates organization identity and drifts on rename
  ([ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) D1, D2).
- **A host per tenant API**: rejected by H7.

## Related

- [ADR-028: Subdomain, environment and deployment strategy](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/028-subdomain-and-deployment-strategy.md)
- [ADR-045: SaaS tenancy and access model](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md)
- [ADR-046: Frontend hosting on Vercel](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/046-frontend-hosting-on-vercel.md)
- [ADR-059: IAM is a bounded context inside orbit-auth](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/059-iam-bounded-context-in-orbit-auth.md)
