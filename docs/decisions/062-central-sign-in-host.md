---
title: ADR-062 Central sign-in host with Google and one-time codes
rule: "Sign people in only on the product's sign-in host auth.<product>.<env>; tenant hosts get a session only by exchanging a single-use PKCE authorization code, and never show a credential form. Accept the fixed OTP only when DEPLOYMENT_ENVIRONMENT is exactly dev, and never let a non-production environment use the production auth database."
description: Each product signs people in on one sign-in host per environment, hands tenant hosts an organization-bound session through a PKCE authorization code, and offers Google plus phone one-time codes (fixed 111111 in dev and demo; production login methods deferred), with demo running its own Orbit Auth.
status: proposed
date: 2026-11-18
supersedes: []
superseded_by: []
amends: [60]
related: [11, 16, 45, 59, 60, 61]
enforced_by: judgment
scope: orbit
tags: [auth, iam, tenancy, falak, google, otp]
---

# ADR-062: Central sign-in host with phone OTP and Google

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Proposed, 2026-11-18; revised 2026-11-20. Owner decisions recorded in the 2026-11-18 and 2026-11-20
sessions; the implementation plan is [2026-11-18-central-sign-in](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/plans/2026-11-18-central-sign-in.md).
Revision: production login methods are deferred, because no Falak production exists yet. Phone-only
accounts cannot sign in on production, which the owner accepted.

## Context

[ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) already gives a person one account that belongs to many
organizations, with the active organization in the access token's `org` claim.
[ADR-060](060-tenant-hosts-and-slugs.md) H6 then put sign-in on every tenant host, so a
person who belongs to two tenants signs in twice, and nothing shows them all their workspaces in one
place. H6 deferred a central login "until multi-tenant staff need one login".

Three new needs make that deferral end now:

1. **Google sign-in.** Google accepts only exact redirect URIs, never wildcards. One Google client
   cannot serve `<slug>.falak.<env>` for every slug, so Google sign-in needs one fixed host.
2. **Phone OTP and Google as sign-in methods**. Development and the demo use a fixed code so that local
   work needs no SMS. No SMS provider exists, so production phone sign-in waits. Orbit Auth today generates a random code and asks orbit-notifications to send
   it; orbit-notifications has no SMS provider wired (`sms provider not configured` outside dev).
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
| C6 | **Falak offers Google everywhere, and phone OTP on dev and demo.** Google is always offered. Dev and demo offer phone OTP. Production login methods are deferred until production exists; the owner chooses them with the production launch. Until an SMS provider exists, a phone-only account cannot sign in on production, which the owner accepted. Password login stays in Orbit Auth ([ADR-016](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)) for other products and operators, but the Falak sign-in host does not offer it. |
| C7 | **Phone OTP is six digits. In development and on the demo it is always `111111`; production never uses a fixed code.** Orbit Auth reads `AUTH_FIXED_OTP`; when set, every OTP challenge uses that code and nothing is sent. Orbit Auth refuses to start with `AUTH_FIXED_OTP` unless `DEPLOYMENT_ENVIRONMENT` is exactly `dev`, the same fail-closed rule as `DEMO_MODE`. Production phone OTP waits for an SMS provider in orbit-notifications. |
| C8 | **Google sign-in is OpenID Connect, run by Orbit Auth.** The authorization code flow uses PKCE, `state` and `nonce`, scopes `openid email profile`. Google redirects to the sign-in host (`/api/v1/sso/google/callback`), and the Falak API forwards the `code` and `state` to Orbit Auth. Orbit Auth holds the client secret, exchanges the code, verifies the ID token (issuer, audience, expiry, nonce) and never trusts claims the browser passes. |
| C9 | **Outside identities are linked by provider subject, never by email alone.** A new table keeps `(provider, subject)` to user. A known Google `sub` signs in to its linked account. An unknown `sub` links to an existing account only when Google is authoritative for the email (`email_verified` is true and the address is `@gmail.com` or the token has an `hd` claim) and that account's email is verified. Otherwise Orbit Auth creates a new account from the Google identity alone; a phone number is not required. A signed-in person can link or unlink Google from their profile, and the last sign-in method cannot be removed. |
| C10 | **An account without a membership can sign in but sees no tenant.** Phone OTP already creates the account on first use; Google does the same. Access to a tenant still comes only from an invitation or an owner adding the member ([ADR-061](061-falak-platform-administration.md)). An invitation by phone is accepted by an account that has verified that phone, and accepting it by OTP adds the phone to a Google-only account. |
| C11 | **Each non-production environment runs its own Orbit Auth stack.** The demo runs Orbit Auth, the gateway and orbit-notifications with `DEPLOYMENT_ENVIRONMENT=dev`, their own databases, JWT keys and rate-limit keyspace. Demo accounts are never production accounts, and the demo is reset and re-seeded freely. `manova-prod` keeps serving production products unchanged. |
| C12 | **Sign-out has two scopes.** Signing out on a tenant host revokes that host's refresh token only. "Sign out everywhere" on the sign-in host revokes the central session and every refresh token of the account. Switching workspace navigates to the other tenant host, which passes through the sign-in host without a form. |
| C13 | **Staff are out of scope.** The Falak console keeps Keycloak staff sign-in ([ADR-061](061-falak-platform-administration.md)); staff identity is not merged into tenant identity. |
| C14 | **Development and the demo never share a database with production.** Orbit Auth development uses `auth_dev`; `auth` belongs to `manova-prod`. A development process that connects to `auth` is a defect. |
| C15 | **The Orbit Auth schema is hardened in stages before the new identity tables are added.** The review, defects and staged migrations are in the [schema hardening spec](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/specs/2026-11-18-orbit-auth-schema-hardening.md). Nothing is applied until the owner approves the production run. |

## Consequences

- Orbit Auth gains: the fixed development code, registered clients with redirect templates,
  authorization codes, refresh tokens without an organization used as the central session, an
  outside-identity table, and Google OpenID Connect. The gateway exposes the matching REST routes
  with rate limits.
- The Falak API backend serves both the sign-in host and the tenant hosts: it keeps the central
  session cookie on the sign-in host and the refresh cookie on tenant hosts.
- Falak's web edge treats `auth` as a system label: it serves only sign-in pages there. The tenant
  login form is replaced by a redirect, and the development quick-login switches from password
  `1111` to OTP `111111`.
- ADR-060 H6 (login per tenant host) is replaced by C1 to C3. The tenant refresh cookie stays
  host-only, so `localStorage` and cookies on tenant hosts remain isolated.
- The demo moves to its own Orbit Auth, gateway and notifications stack on its own database. Existing
  demo accounts and the Fryto demo organization are re-seeded there; nothing in production changes.
- Production sign-in methods are deferred. A person whose account has only a phone cannot sign in on
  production; the owner accepted this (plan, decisions table).
- The owner registers a Google OAuth client per environment, with the redirect URI on the sign-in
  host, and the sign-in host needs its certificate on Vercel. The steps are in the plan, owner steps O-1.
- Production phone OTP is blocked until orbit-notifications has an SMS provider. Production Google
  sign-in depends on outbound access from Orbit Auth to Google when production is launched.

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
- **A fixed code driven by `DEPLOYMENT_ENVIRONMENT` alone:** rejected in favour of an explicit
  `AUTH_FIXED_OTP` that fails closed outside dev, so a misconfigured environment cannot accept
  `111111` silently.
- **A fixed code in production until SMS exists:** rejected. A fixed code lets anyone sign in as any
  phone number. Production has no fixed code (C7) and its login methods are deferred (C6).

## Related

- [ADR-011: Platform auth and notifications](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/011-platform-auth-notifications.md)
- [ADR-016: Password login and API tokens](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)
- [ADR-045: SaaS tenancy and access model](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md)
- [ADR-059: IAM is a bounded context inside orbit-auth](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/059-iam-bounded-context-in-orbit-auth.md)
- [ADR-060: Tenant hosts and organization slugs](060-tenant-hosts-and-slugs.md)
- [ADR-061: Falak platform administration](061-falak-platform-administration.md)
