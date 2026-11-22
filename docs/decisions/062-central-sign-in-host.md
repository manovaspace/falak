---
title: ADR-062 Central sign-in host with password and Google
rule: "Sign people in only on the product's sign-in host auth.<product>.<env>; tenant hosts get a session only by exchanging a single-use PKCE authorization code, and never show a credential form. Offer username or mobile with a password, and Google; never accept a fixed one-time code in any environment. Never let a non-production environment use the production auth database."
description: Each product signs people in on one sign-in host per environment, hands tenant hosts an organization-bound session through a PKCE authorization code, and offers a username or mobile number with a password, plus Google, with demo running its own Orbit Auth.
status: proposed
date: 2026-11-18
supersedes: []
superseded_by: []
amends: [60]
related: [11, 16, 45, 59, 60, 61]
enforced_by: judgment
scope: orbit
tags: [auth, iam, tenancy, falak, google, password]
---

# ADR-062: Central sign-in host with password and Google

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Proposed, 2026-11-18; revised 2026-11-20 and 2026-11-22. Owner decisions recorded in the 2026-11-18 and 2026-11-20
sessions; the implementation plan is [2026-11-18-central-sign-in](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/plans/2026-11-18-central-sign-in.md).
Revision 2026-11-22: people sign in with a username or mobile number and a password, or with Google.
The fixed one-time code `111111` is dropped, and phone one-time codes are not a sign-in method until
an SMS provider exists. This replaces the earlier text of C6 and C7.

## Context

[ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) already gives a person one account that belongs to many
organizations, with the active organization in the access token's `org` claim.
[ADR-060](060-tenant-hosts-and-slugs.md) H6 then put sign-in on every tenant host, so a
person who belongs to two tenants signs in twice, and nothing shows them all their workspaces in one
place. H6 deferred a central login "until multi-tenant staff need one login".

Three new needs make that deferral end now:

1. **Google sign-in.** Google accepts only exact redirect URIs, never wildcards. One Google client
   cannot serve `<slug>.falak.<env>` for every slug, so Google sign-in needs one fixed host.
2. **Sign-in that works without SMS.** Orbit Auth generates a random code and asks orbit-notifications
   to send it, but no SMS provider is wired (`sms provider not configured` outside dev). Sign-in must
   not depend on one: a password or Google works in every environment.
3. **The demo signs in against production.** The Falak demo API proxies sign-in to the production
   gateway and Orbit Auth (`manova-prod`). A fixed development code there would let anyone sign in
   to production as any phone number, and demo accounts are production accounts today.

The bare product host (`falak.demo.manova.space`) has no site: it falls through to the `*.demo`
record on the VPS, where Caddy has no certificate, and answers a TLS error.

## Decision

| # | Decision |
| --- | --- |
| C1 | **One sign-in host per product and environment: `auth.<product>.<env>`.** Falak demo: `auth.falak.demo.manova.space`. Tenant hosts never show a credential form; they send the browser to the sign-in host. The bare product host (`falak.<env>`) redirects to the sign-in host. `auth` is already a reserved slug, so no organization can own that host. Production follows the 2026-11-21 domain patterns (`<product>.manova.space`), so its sign-in host is `auth.falak.manova.space` when production launches. |
| C2 | **The sign-in host keeps a central session.** After a successful sign-in, Orbit Auth issues a refresh token with no `org` claim. The sign-in host's backend keeps it in a host-only cookie `__Host-<product>_session` (`HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`). Only sign-in pages are served on that host. |
| C3 | **Tenant hosts receive an organization-bound session through an authorization code with PKCE (S256).** A tenant host with no session redirects to the sign-in host's `/authorize` with its client id, tenant slug, redirect URI, `state` and `code_challenge`. With a valid central session and an active membership, Orbit Auth issues a single-use code (60 seconds, stored hashed) bound to user, organization, client, redirect URI and challenge. The tenant host's backend exchanges code and verifier for a token pair whose `org` is that organization, and sets its own host-only refresh cookie as today. A person already signed in on the sign-in host passes through without seeing a form. |
| C4 | **Redirect URIs come from a registered client, never from the request alone.** Orbit Auth keeps each client (for example `falak-web`) with a redirect template such as `https://{slug}.falak.demo.manova.space/api/v1/auth/sso/callback`. The slug in the request must be the organization's current slug. Any mismatch is shown as an error on the sign-in host; the browser is never redirected to an unchecked address. |
| C5 | **Not a member is answered on the sign-in host.** When the account has no active membership in the requested organization, no code is issued: the sign-in host shows "not a member" and the account's own workspaces. ADR-060 H3 still holds on the tenant host: the host never authorizes; the token's `org` claim does. |
| C6 | **People sign in with a username or mobile number and a password, or with Google, in every environment.** Email also works as the identifier, because an email invitation creates an account that has only an email address. Password login is the Orbit Auth one ([ADR-016](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)). Google is shown only where its client is configured. |
| C7 | **No fixed one-time code in any environment.** `111111` and `AUTH_FIXED_OTP` are dropped. Phone one-time codes are not offered as a sign-in method until orbit-notifications has an SMS provider; offering them then needs its own decision. |
| C8 | **Google sign-in is OpenID Connect, run by Orbit Auth.** The authorization code flow uses PKCE, `state` and `nonce`, scopes `openid email profile`. Google redirects to the sign-in host (`/api/v1/sso/google/callback`), and the Falak API forwards the `code` and `state` to Orbit Auth. Orbit Auth holds the client secret, exchanges the code, verifies the ID token (issuer, audience, expiry, nonce) and never trusts claims the browser passes. |
| C9 | **Outside identities are linked by provider subject, never by email alone.** A new table keeps `(provider, subject)` to user. A known Google `sub` signs in to its linked account. An unknown `sub` links to an existing account only when Google is authoritative for the email (`email_verified` is true and the address is `@gmail.com` or the token has an `hd` claim) and that account's email is verified. Otherwise Orbit Auth creates a new account from the Google identity alone; a phone number is not required. A signed-in person can link or unlink Google from their profile, and the last sign-in method cannot be removed. |
| C10 | **An account without a membership can sign in but sees no tenant.** Google creates the account on first use only where open sign-up is on (`AUTH_SIGNUP=open`); everywhere else an unknown Google account is refused and nothing is created. Access to a tenant still comes only from an invitation or an owner adding the member ([ADR-061](061-falak-platform-administration.md)). Accepting an invitation is described in [ADR-061 section 5](061-falak-platform-administration.md). |
| C11 | **Each non-production environment runs its own Orbit Auth stack.** The demo runs Orbit Auth, the gateway and orbit-notifications with `DEPLOYMENT_ENVIRONMENT=dev`, their own databases, JWT keys and rate-limit keyspace. Demo accounts are never production accounts, and the demo is reset and re-seeded freely. `manova-prod` keeps serving production products unchanged. |
| C12 | **Sign-out has two scopes.** Signing out on a tenant host revokes that host's refresh token only. "Sign out everywhere" on the sign-in host revokes the central session and every refresh token of the account. Switching workspace navigates to the other tenant host, which passes through the sign-in host without a form. |
| C13 | **Staff are out of scope.** The Falak console keeps Keycloak staff sign-in ([ADR-061](061-falak-platform-administration.md)); staff identity is not merged into tenant identity. |
| C14 | **Development and the demo never share a database with production.** Orbit Auth development uses `auth_dev`; `auth` belongs to `manova-prod`. A development process that connects to `auth` is a defect. |
| C15 | **The Orbit Auth schema is hardened in stages before the new identity tables are added.** The review, defects and staged migrations are in the [schema hardening spec](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/specs/2026-11-18-orbit-auth-schema-hardening.md). Nothing is applied until the owner approves the production run. |

## Consequences

- Orbit Auth gains: registered clients with redirect templates,
  authorization codes, refresh tokens without an organization used as the central session, an
  outside-identity table, and Google OpenID Connect. The gateway exposes the matching REST routes
  with rate limits.
- The Falak API backend serves both the sign-in host and the tenant hosts: it keeps the central
  session cookie on the sign-in host and the refresh cookie on tenant hosts.
- Falak's web edge treats `auth` as a system label: it serves only sign-in pages there. The tenant
  login form is replaced by a redirect. The development quick-login keeps the password `1111`.
- ADR-060 H6 (login per tenant host) is replaced by C1 to C3. The tenant refresh cookie stays
  host-only, so `localStorage` and cookies on tenant hosts remain isolated.
- The demo moves to its own Orbit Auth, gateway and notifications stack on its own database. Existing
  demo accounts and the Fryto demo organization are re-seeded there; nothing in production changes.
- A person with only a phone number needs a password to sign in, set when the invitation is accepted.
- The owner registers a Google OAuth client per environment, with the redirect URI on the sign-in
  host, and the sign-in host needs its certificate on Vercel. The steps are in the plan, owner steps O-1.
- Phone one-time codes wait for an SMS provider in orbit-notifications. Production Google sign-in
  depends on outbound access from Orbit Auth to Google when production is launched.

## Alternatives considered

- **Keep login per tenant host (ADR-060 H6):** rejected. Google cannot be offered without one
  redirect URI per tenant, and a member of two tenants signs in twice.
- **A path on the product host (`falak.<env>/auth`):** rejected. Browsers isolate by host, not by
  path; the central session cookie would be readable by every page on that host, including a future
  marketing site.
- **A refresh cookie shared across `*.falak.<env>`:** rejected. One script injection on any tenant
  host would expose every tenant's session, and the cookie cannot reach tenant custom domains.
- **Keycloak for tenant users:** rejected. Users, organizations, memberships and phone OTP live in
  Orbit Auth; Keycloak would split one person's identity across two systems. Keycloak stays for
  staff.
- **Link Google accounts by email alone:** rejected. A non-Google address can change hands, so only
  addresses Google is authoritative for are linked by email (C9).
- **A fixed one-time code in development and on the demo:** first accepted, dropped on 2026-11-22. A
  fixed code lets anyone sign in as any phone number, and the password quick-login already covers
  development and the demo.
- **A fixed code in production until SMS exists:** rejected for the same reason.

## Related

- [ADR-011: Platform auth and notifications](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/011-platform-auth-notifications.md)
- [ADR-016: Password login and API tokens](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)
- [ADR-045: SaaS tenancy and access model](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md)
- [ADR-059: IAM is a bounded context inside orbit-auth](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/059-iam-bounded-context-in-orbit-auth.md)
- [ADR-060: Tenant hosts and organization slugs](060-tenant-hosts-and-slugs.md)
- [ADR-061: Falak platform administration](061-falak-platform-administration.md)
