---
title: ADR-062 Central sign-in host with password and Google
rule: "People sign in on their tenant host with a username, email or mobile number and a password, or with Google. Google returns to one fixed host per product and environment (auth.<product>.<env>), which only hands the browser back to the tenant host named by the stored sign-in attempt. Never accept a fixed one-time code. Never let a non-production environment use the production auth database."
description: Each product signs people in on its tenant host with a password or Google. Google returns to one fixed auth host per environment that hands the browser back to the tenant host of the stored sign-in attempt. No central session is built.
status: accepted
date: 2026-11-18
supersedes: []
superseded_by: []
amends: []
related: [11, 16, 45, 59, 60, 61]
enforced_by: judgment
scope: orbit
tags: [auth, iam, tenancy, falak, google, password]
---

# ADR-062: Central sign-in host with password and Google

Moved from the Manova handbook on 2026-11-22; the handbook keeps a stub.

## Status

Accepted, 2026-11-22. First proposed 2026-11-18; revised 2026-11-20 and 2026-11-22. The implementation
plan is [2026-11-18-central-sign-in](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/plans/2026-11-18-central-sign-in.md).

The central session and the authorization-code exchange in the earlier text of this ADR (C2, C3, C4, C5,
and the "everywhere" part of C12) are not built. The hand-off below replaces them. It needs no client
registry, no central cookie and no second sign-in service, and it solves the one real need: a single
redirect URI for Google.

Revision 2026-11-22: people sign in with a username, email or mobile number and a password, or with
Google. The fixed one-time code `111111` is dropped, and phone one-time codes are not a sign-in method
until an SMS provider exists. ADR-060 H6 stays: login is on each tenant host.

## Context

[ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md) already gives a person one account that belongs to many
organizations, with the active organization in the access token's `org` claim.
[ADR-060](060-tenant-hosts-and-slugs.md) H6 puts sign-in on every tenant host. A person who belongs to two
tenants signs in once per tenant. The central login that H6 deferred is not needed for the current
requirements, so it stays deferred.

Three needs came up:

1. **Google sign-in.** Google accepts only exact redirect URIs, never wildcards. One Google client
   cannot serve `<slug>.falak.<env>` for every slug, so Google sign-in needs one fixed host.
2. **Sign-in that works without SMS.** Orbit Auth generates a random code and asks orbit-notifications
   to send it, but no SMS provider is wired (`sms provider not configured` outside dev). Sign-in must
   not depend on one: a password or Google works in every environment.
3. **The demo signs in against production.** The Falak demo API proxied sign-in to the production
   gateway and Orbit Auth (`manova-prod`), so demo accounts were production accounts. A fixed development
   code there would let anyone sign in to production as any phone number.

The bare product host (`falak.demo.manova.space`) has no site: it falls through to the `*.demo`
record on the VPS, where Caddy has no certificate, and answers a TLS error.

## Decision

| # | Decision |
| --- | --- |
| C1 | **One fixed auth host per product and environment: `auth.<product>.<env>`.** Falak demo: `auth.falak.demo.manova.space`. It receives Google's callback only and serves no sign-in pages. Tenant hosts keep their own login form. The bare product host is unchanged. `auth` is a reserved label in the Falak web host rules, so no organization can own that host. Production follows the 2026-11-21 domain patterns (`<product>.manova.space`), so its auth host is `auth.falak.manova.space` when production launches. |
| C2 | **A tenant host starts a Google sign-in through its API.** The tenant host posts `/api/v1/auth/google/start` with its slug. The API looks up the slug, asks Orbit Auth for the Google authorization URL with the fixed redirect URI, stores only `sha256(state)` with the slug, the purpose (`sign_in`, `invite` or `link`) and the return path in `identity.sso_states` (10 minutes, single use), and sets the host-only cookie `falak_sso=<state>` (`HttpOnly`, `SameSite=Lax`, `Path=/api/v1/auth/google`, 600 seconds). The answer is the authorization URL only. The URL must be an `https://accounts.google.com/` address, or the API answers 502. |
| C3 | **The fixed host hands the browser back to the tenant host.** The callback on the fixed host looks the state up and answers `303` to the tenant host built from `TENANT_URL_TEMPLATE` and the stored slug. The address never comes from the request. The redirect carries only `code` and `state`, or `error=cancelled` and `state`. The tenant host's `/api/v1/auth/google/finish` route requires the `falak_sso` cookie to equal the state, deletes the stored row, exchanges the code with Orbit Auth, and sets the ordinary host-only refresh cookie. The access token never leaves the API. The fixed host and the finish route answer `Cache-Control: no-store` and `Referrer-Policy: no-referrer`. Why this is safe: a code alone does nothing without the browser's cookie (login CSRF and code injection), the row is single use, and Orbit Auth checks PKCE, `state` and `nonce` itself. The code is exchanged once, by Orbit Auth, which holds the client secret. |
| C4 | **A person who is not a member is answered on the tenant host.** The tenant host shows its own screen for a person without an active membership in that tenant. ADR-060 H3 still holds: the host never authorizes; the token's `org` claim does. |
| C5 | **Linking Google from the profile uses the same hand-off.** The purpose is `link`. The finish route does not complete the link itself: it sets the `falak_sso` cookie again and redirects to the return path with `code` and `state` in the URL fragment. The page reads the fragment once, removes it from the address bar, and completes the link with its own bearer token at `/api/v1/auth/google/link/complete`. The fragment is used because the refresh cookie is `SameSite=Strict`, and browsers do not send it on a cross-site navigation. |
| C6 | **People sign in with a username, email or mobile number and a password, or with Google, in every environment.** Password login is the Orbit Auth one ([ADR-016](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)). Email works as an identifier because an email invitation can create an account that has only an email address. Google is offered only where its client is configured. |
| C7 | **No fixed one-time code in any environment.** `111111` and `AUTH_FIXED_OTP` are dropped. Phone one-time codes are not offered as a sign-in method until orbit-notifications has an SMS provider; offering them then needs its own decision. |
| C8 | **Google sign-in is OpenID Connect, run by Orbit Auth.** The authorization code flow uses PKCE, `state` and `nonce`, with the scopes `openid email profile`. Google redirects to the fixed host at `/api/v1/sso/google/callback`, served by the Falak API, which hands `code` and `state` to the tenant host as in C3. Orbit Auth holds the client secret, exchanges the code, verifies the ID token (issuer, audience, expiry, nonce) and never trusts claims the browser passes. |
| C9 | **Outside identities are linked by provider subject, never by email alone.** A table keeps `(provider, subject)` to the account. A known Google subject always signs in to its linked account. An unknown subject links to an existing account only when Google is authoritative for the email (the email is verified, and its domain is `gmail.com` or the Google Workspace domain of the token) and that account's email is verified and has no Google link yet. Otherwise Orbit Auth creates a new account from the Google identity only while open sign-up is on; a phone number is not required. A signed-in person can link or unlink Google from their profile, and the last sign-in method cannot be removed. |
| C10 | **An account without a membership can sign in but sees no tenant.** Google creates an account on first use only where open sign-up is on (`AUTH_SIGNUP=open`). Everywhere else an unknown Google account is refused and nothing is created. An invited person may use Google although sign-up is off: the Google email must be verified and equal the invited address, and a phone invitation needs a password, because Google does not prove a phone number. Access to a tenant comes only from an invitation or from an owner adding the member ([ADR-061](061-falak-platform-administration.md)). Accepting an invitation is described in [ADR-061 section 5](061-falak-platform-administration.md). |
| C11 | **Each non-production environment runs its own Orbit Auth stack.** The demo runs Orbit Auth, the gateway and orbit-notifications with `DEPLOYMENT_ENVIRONMENT=dev`, their own databases, JWT keys and rate-limit keyspace. Demo accounts are never production accounts, and the demo is reset and re-seeded freely. `manova-prod` keeps serving production products unchanged. |
| C12 | **Revised 2026-11-22. Sign-out ends the session of the host it is used on.** Signing out on a tenant host revokes that host's refresh token only. "Sign out everywhere" in the profile revokes every refresh token of the account, and may keep the current one. |
| C13 | **Staff are out of scope.** The Falak console keeps Keycloak staff sign-in ([ADR-061](061-falak-platform-administration.md)); staff identity is not merged into tenant identity. |
| C14 | **Development and the demo never share a database with production.** Orbit Auth development uses `auth_dev`; `auth` belongs to `manova-prod`. A development process that connects to `auth` is a defect. |
| C15 | **The Orbit Auth schema is hardened in stages before the new identity tables are added.** The review, defects and staged migrations are in the [schema hardening spec](https://github.com/manovaspace/handbook/blob/main/docs/superpowers/specs/2026-11-18-orbit-auth-schema-hardening.md). Nothing is applied until the owner approves the production run. |

## Consequences

- Orbit Auth gains Google OpenID Connect, an outside-identity table, and the sign-in methods routes
  (linked Google identities, password set or change, revoke all sessions). The gateway exposes the
  matching REST routes with rate limits.
- The Falak API serves the fixed host's callback and the tenant host's start and finish routes. It keeps
  the hand-off rows in `identity.sso_states` and the `falak_sso` cookie. It sets the refresh cookie on
  tenant hosts only. No cookie is set on the fixed host.
- The Google routes answer `404 not_found` while `GOOGLE_REDIRECT_URI` or `TENANT_URL_TEMPLATE` is not
  set. The public `auth-options` route tells the sign-in page whether Google is on.
- ADR-060 H6 (login per tenant host) stays. Each tenant host keeps its own refresh cookie and
  `localStorage`, isolated from other tenants.
- The demo uses its own preview Orbit Auth stack and database (`auth_preview`). Demo accounts are
  preview accounts, and nothing in production changes.
- A person with only a phone number needs a password to sign in, set when the invitation is accepted.
- The owner registers a Google OAuth client per environment, with the redirect URI on the fixed host.
  The steps are in the plan, owner steps O-1.
- Phone one-time codes wait for an SMS provider in orbit-notifications. Production Google sign-in
  depends on outbound access from Orbit Auth to Google when production is launched.

## Alternatives considered

- **Central session with authorization-code exchange (the earlier text of this ADR):** not built. It
  can be added later if several products need one session. It needs a client registry, a central
  cookie on a second host and a second sign-in service.
- **A path on the product host (`falak.<env>/auth`):** rejected. Browsers isolate by host, not by
  path; a cookie on that host would be readable by every page on it, including a future marketing site.
- **A refresh cookie shared across `*.falak.<env>`:** rejected. One script injection on any tenant
  host would expose every tenant's session, and the cookie cannot reach tenant custom domains.
- **Keycloak for tenant users:** rejected. Users, organizations, memberships and phone OTP live in
  Orbit Auth; Keycloak would split one person's identity across two systems. Keycloak stays for
  staff.
- **Link Google accounts by email alone:** rejected. A non-Google address can change hands, so only
  addresses Google is authoritative for are linked by email (C9).
- **A fixed one-time code in development and on the demo:** first accepted, dropped on 2026-11-22. A
  fixed code lets anyone sign in as any phone number, and a password already covers
  development and the demo.
- **A fixed code in production until SMS exists:** rejected for the same reason.

## Related

- [ADR-011: Platform auth and notifications](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/011-platform-auth-notifications.md)
- [ADR-016: Password login and API tokens](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/016-orbit-auth-password-and-api-tokens.md)
- [ADR-045: SaaS tenancy and access model](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md)
- [ADR-059: IAM is a bounded context inside orbit-auth](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/059-iam-bounded-context-in-orbit-auth.md)
- [ADR-060: Tenant hosts and organization slugs](060-tenant-hosts-and-slugs.md)
- [ADR-061: Falak platform administration](061-falak-platform-administration.md)
- [Falak accounts and access](../accounts-and-access.md)
