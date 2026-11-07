# Tenant entry module

`internal/modules/tenantentry` answers what the web edge asks before anyone has
signed in: which organization does this tenant host belong to, and how should its
sign-in page look.

A tenant host is `<slug>.falak.<env>` (decision of 2026-11-07: one host per
tenant, products are modules inside Falak). The slug is owned by Orbit Auth
(`organizations.slug`); Falak owns the branding. The module joins the two.

## Routes

All public; none authenticates. They return only what visiting the host reveals,
never members, roles or entitlements.

| Route | Answer |
| --- | --- |
| `GET /api/v1/public/tenants/{slug}` | `org_id`, `slug` (current), `name`, `retired`, and `branding` in the shape of `GET /branding`. Cache `public, max-age=30` |
| `GET /api/v1/public/tenants/{slug}/logo` | The organization's logo with a strong ETag and `public, max-age=300`, SVG with a script-blocking CSP |
| `GET /api/v1/public/tenants/{slug}/icon` | The same for the icon |

An unknown, malformed or reserved slug is one `404`. A gateway or branding outage
is a `503` with no detail. `branding.logo_url` and `icon_url` point at the public
routes under the **current** slug, because the authenticated image routes need a
session the sign-in page does not have.

A retired slug (the organization renamed itself) still resolves, with
`retired: true` and the current slug, so the edge can redirect to the current host.
The old slug stays reserved for that organization in Orbit Auth, so nobody else
can take the address over.

## Resolution

`GatewayResolver` calls the Orbit gateway's public `GET /api/v1/public/tenants/{slug}`
(`ORBIT_AUTH_GATEWAY_URL`) and caches the answer in process: 30 seconds for a hit,
5 seconds for a miss, at most 4096 entries (the cache is cleared rather than
grown). Failures are not cached. A label that is not a valid slug (3 to 30
lowercase letters, digits and single hyphens, starting with a letter) is refused
before any upstream call.

## What the host does not do

The host selects the tenant and brands the page. It never authorizes. Every
authenticated request is still scoped by the access token's `org` claim, and the
web reconciles the host's organization with the token's before showing anything
(ADR-045 D3). A user signed in to another organization who opens this host gets a
"not a member" page, never this tenant's data.

## Rollout

The routes are served by the default (`cmd/all`) process and by the split `api`
process, like branding. No migration is needed. The Orbit gateway and Orbit Auth
with organization slugs must be deployed first; until then every lookup is a 503.
