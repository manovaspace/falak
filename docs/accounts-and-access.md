# Falak accounts and access

Status: accepted, 2026-11-22. This page states the rules the code follows. The sign-in host decision is
in [ADR-062](decisions/062-central-sign-in-host.md). Tenant hosts and slugs are in
[ADR-060](decisions/060-tenant-hosts-and-slugs.md). Falak roles and platform staff are in
[ADR-061](decisions/061-falak-platform-administration.md).

## 1. Four things that are kept apart

| Thing | Where it lives | What it answers | Who changes it |
| --- | --- | --- | --- |
| **Account** | Orbit Auth, one per person | Can this person sign in at all? | Platform staff can disable and enable it |
| **Sign-in method** | Orbit Auth: password, Google; identifiers: username, email, mobile | How does the person prove who they are? | The person, for their own account |
| **Membership** | Orbit Auth, one per person and tenant: tier `owner`, `admin` or `member` | May the person enter this tenant? | Owners and admins of the tenant |
| **Falak role** | Falak, per tenant | What may the person do inside it? | Owners and admins of the tenant, through the role assignment routes |

A person can work in a tenant only when the account is active, the tenant is active, the membership is
active and the person holds at least one Falak role. Each condition is checked on every request.

Platform staff do not add members to a customer's tenant, and they do not set passwords.

Hosts. The bare product host (for example `falak.manova.space`) serves only the workspace opener at `/`
and `/privacy`. Reserved hosts such as `auth.` redirect every document to the bare host, and serve only
`/privacy` and the API (the Google callback). Any other host under a product suffix that is not a valid
tenant slug is a 404. Nothing signs in without a tenant host. Localhost passes through for local
development only.

## 2. States and transitions

### Account

```
signup_pending --invitation accepted with the same email--> active
   (created only by open sign-up, AUTH_SIGNUP=open; an invitation takes the account over)

active <--enable-- disabled
   |                  |
   +----disable-------+      platform staff, with a reason
```

- A disabled account cannot sign in. Requests with its access token get `401 invalid_token` from the
  Falak API.
- An account in `signup_pending` signs in as if it did not exist.

### Invitation

```
pending --accepted--> accepted
pending --revoked--> revoked                 by an owner or admin of the tenant
pending --a new invitation to the same address--> revoked
                                             the old link stops working, the new one is sent
pending --7 days pass--> expired             the link is refused
```

- An invitation works once and for 7 days.
- Only one pending invitation exists per tenant and address. Inviting the same address again replaces the
  pending one.

### Membership

```
active <--suspend / reactivate--> suspended
   Falak roles are kept but refused while suspended.
   A suspended member still holds a seat.

active or suspended --remove--> gone
   Falak roles are deleted. A new invitation, or an owner adding the person, brings them back.
```

- An accepted invitation lifts a stored removal of the same person.
- A member carries the phone or email of the invitation they accepted, when the invitation had one. The member list returns it with the name.
- A suspended person cannot use an invitation to come back. An administrator reactivates them.

## 3. What a person sees

| Situation | Screen |
| --- | --- |
| Google account that no Falak account uses, no invitation | "No Falak account uses this Google account. Ask your administrator for an invitation." No account is created |
| Account active, member of no tenant | "You are not a member of any workspace" |
| Member without a Falak role | "Your access is being set up" |
| Membership suspended | "Your access to this workspace is paused". Other workspaces stay open |
| Tenant suspended | "This workspace is paused" |
| Membership removed | The same screen as a person who is not a member of the tenant |
| Account disabled | The same refusal as a wrong password or an unknown account, so nobody can test which accounts exist. A request with an older access token answers `401 invalid_token` |
| Invitation link expired, used or revoked | "This invitation is no longer valid. Ask for a new one." The same text for all three |
| Google sign-in refused | The sign-in page shows the message for the error. The URL carries only that error code |

## 4. Who can do what

| Action | Platform staff (console) | Owner | Admin | Member |
| --- | --- | --- | --- | --- |
| Create a tenant, invite its first owner or another owner | Yes, with a reason | | | |
| Invite an owner | Yes, with a reason | Yes | No | |
| Invite an admin | | Yes | No, an admin invites members only | |
| Invite a member | | Yes | Yes | |
| Revoke a pending invitation | | Yes | Yes | |
| Suspend, reactivate or remove a member | | Yes | Plain members only | |
| Change a tier | | Yes | No | |
| Leave a tenant | | Yes, unless the last owner | Yes | Yes |
| Disable or enable an account in every tenant | Yes, with a reason | | | |
| Set or reset a password | No one | No one | No one | Own password only |
| Assign a Falak role | | Yes | Yes, within its own rights | |

The tier rules are enforced by Orbit Auth. The Falak routes call Orbit Auth for them. An Admin cannot grant or revoke the Owner, Admin or Developer role, or any role with an `iam.*` or `users.*` permission other than a read-only one (a key ending in `.read`, such as `iam.audit.read`); only an Owner or a Developer can. The same applies to inviting someone into such a role, and to creating or editing a role so that it carries one of those permissions, or editing a role that already does.

A Falak role is granted only to an active member of the organization. Orbit Auth decides membership, and Falak asks it on every grant, so a member who has never opened Falak can receive a role. A subject that is not an active member is refused with `invalid_subject`.

Every action in this table leaves an audit row with the actor, the action, the target, the time and, for
platform staff, the reason. Orbit Auth writes the rows for accounts, invitations and memberships in the
same transaction as the change (`audit_events`); Falak writes the rows for Falak roles
(`identity.iam_audit`). The console shows the Orbit Auth rows of one account on the Users page.

## 5. Inviting by email

An owner or admin enters an email address, a tier and, for a member, a Falak role. Falak checks the seat
limit (section 7) and Orbit Auth sends a link by email. The link works once and for 7 days. The person
opens the link on the tenant host and chooses how to sign in.

| The invited person | What happens |
| --- | --- |
| No account, sets a password | The account is created with the invited address, marked verified by the link. The membership and the invited tier are added. The Falak role of the invitation is granted. The person then signs in with the address and the password |
| No account, chooses Google with the invited address | Allowed although open sign-up is off, because the invitation is the gate. The Google email must be verified and equal the invited address. The account is created from the Google identity; the membership and the Falak role are added |
| No account, chooses Google with another address | Refused. Nothing is created. "Use the address that received the invitation, or ask for a new invitation." |
| Account exists with this verified address, active | The person signs in with any method and then accepts. The sign-up form refuses with an existing-account answer and creates nothing |
| Account exists with another address | Refused with the invalid-invitation text. The person can ask for an invitation to the address they use |
| Already an active member | The invitation is used up. The membership and its tier do not change. The Falak role of the invitation is still granted |
| Suspended in this tenant | Refused. An administrator reactivates the person |
| Account disabled | Refused with the generic text. Signing in with a disabled account is refused too |
| No seat left | Refused with `workspace_full`. The link stays valid (section 7) |

Google is remembered by Google's own permanent subject identifier, not by the email address. A later
change of the email at Google does not lock the person out. A Google identity is linked to an existing
account only when Google is authoritative for the email (verified, and the domain is `gmail.com` or the
Workspace domain of the token) and the account's email is verified and has no Google link yet.

## 6. Phone invitations

- An owner or admin creates a phone invitation. Falak returns the link in the answer to the create
  request, as `/invite#<token>`. The administrator copies it and sends it by their own channel. Orbit
  Auth sends nothing for a phone invitation.
- The person opens the link on the tenant host, requests a one-time SMS confirmation code (`phone_code`), enters that code and sets a password. Both the confirmation code and the password are required. The account's mobile number is marked verified once confirmed.
- Google cannot accept a phone invitation, because Google does not prove a phone number. Such an
  invitation answers `invite_needs_password`. After the account exists, the person may connect Google in
  their profile.
- The same rules as section 5 apply to the membership, the tier and the Falak role.

## 7. Seats

A seat is a person who holds at least one Falak role in the tenant. Owner and admin tiers grant their
Falak role on acceptance, so they take a seat too.

- **When inviting:** used seats are the people who hold a role, plus the pending invitations that have not
  expired. The invitation being replaced for the same address does not count twice. If the new
  invitation would go over the limit, Falak refuses with `403 plan_limit_reached`, with the same body
  other writes use.
- **When accepting:** only people who hold a role count. A person who already holds a role keeps their
  seat. A person who holds none takes one. If the tenant is full, the acceptance is refused with
  `403 workspace_full` and the link stays valid. Retrying works once a seat is free.
- Both checks run under one lock per tenant, so two acceptances for the last seat cannot both pass.
- A suspended member keeps the seat. A removed member frees it.
- Granting a role to a person who holds none, outside an invitation, takes a seat too, and is refused at
  the limit with `plan_limit_reached`.
- A tenant without a subscription, or with a plan that does not limit seats, admits every write without a
  count.
- **Google invitations:** the seat check runs when the Google sign-in starts. A person can still win the
  last seat between the start and the return. In that case the membership exists without a role. The
  person sees "Your access is being set up", and the event is logged at warning level with identifiers only.

## 8. Google sign-in

- Falak asks Google only for `openid`, `email` and `profile`. Nobody visits the Google console to add a
  person. The invitation is the gate.
- The sign-in page shows the Google button only when Google is on and the page is on a tenant host.
- Google returns to one fixed auth host per environment. That host hands the browser back to the tenant
  host of the stored sign-in attempt. The details are in [ADR-062](decisions/062-central-sign-in-host.md).
- Google is on only when `GOOGLE_REDIRECT_URI` and `TENANT_URL_TEMPLATE` are both set.
- Linking Google from the profile uses the same hand-off. The last sign-in method of an account cannot be
  removed.
- Open sign-up (`AUTH_SIGNUP=open`) is needed for a Google account with no invitation and no membership to
  be created. Otherwise such an account is refused and nothing is created.

## 9. Mail in preview

Preview sends mail to Mailpit, not to real mailboxes. An invitation in preview is opened from the link the
members page or the console offers to copy, or from the message in Mailpit.

## 10. Where things live

**Orbit Auth** keeps the accounts, the sign-in methods (passwords, linked Google identities), the
memberships with their tiers and states, and the invitations. It applies the invitation rules in
section 5, checks the tier rules in section 4, and exchanges Google codes with the client secret.

**The gateway** serves the REST routes that Falak calls. For Google these are
`POST /api/v1/auth/google/start` and `POST /api/v1/auth/google/complete`. For the signed-in account they
are `/api/v1/session/sign-in-methods`, `/api/v1/session/password`,
`/api/v1/session/google/link/start`, `/api/v1/session/google/link/complete`, `/api/v1/session/google` and
`/api/v1/session/revoke-all`. Invitations and memberships use the organization routes.

**Falak** (`apps/api/internal/modules/identity`, `apps/api/internal/modules/provisioning`):

- Public routes: `GET /api/v1/public/auth-options`, `POST /api/v1/public/invites/preview`,
  `POST /api/v1/public/invites/phone-code` (a one-time code for a phone invitation; the sign-up
  accept then takes `phone_code`), `POST /api/v1/public/invites/accept`.
- Google routes: `POST /api/v1/auth/google/start`, `GET /api/v1/sso/google/callback` (the fixed host),
  `GET /api/v1/auth/google/finish` (the tenant host), `POST /api/v1/auth/google/link/start`,
  `POST /api/v1/auth/google/link/complete`, `DELETE /api/v1/auth/google`.
- Signed-in account routes: `GET /api/v1/auth/sign-in-methods`, `PUT /api/v1/auth/password`,
  `POST /api/v1/auth/sessions/revoke`.
- Invitation and member routes: `GET /api/v1/members`, `POST /api/v1/members/invites`, `GET /api/v1/members/invites`,
  `DELETE /api/v1/members/invites/{id}`, `POST /api/v1/invites/accept`, `POST /api/v1/members/{subject}/suspend`,
  `POST /api/v1/members/{subject}/reactivate`, `PUT /api/v1/members/{subject}/tier`,
  `DELETE /api/v1/members/{subject}`.
- IAM routes: `GET /api/v1/iam/permissions`, `GET /api/v1/iam/roles`, `POST /api/v1/iam/roles`,
  `PATCH /api/v1/iam/roles/{key}`, `DELETE /api/v1/iam/roles/{key}`, `GET /api/v1/iam/assignments`,
  `POST /api/v1/iam/assignments`, `DELETE /api/v1/iam/assignments/{id}`,
  `PUT /api/v1/iam/members/{subject}/display-name`, `GET /api/v1/iam/audit`.
- Falak keeps the Google hand-off rows in `identity.sso_states` (single use, 10 minutes) and stores only
  the SHA-256 of the state. It keeps mirrored membership and account states (`identity.membership_states`)
  and the Falak roles in `identity.role_assignments`.
- Falak follows these Orbit Auth events. The provisioning consumer handles each one:
  `auth.org.created`, `auth.org.slug_changed`, `auth.org.suspended`,
  `auth.org.reactivated`, `auth.membership.added`, `auth.membership.removed`,
  `auth.membership.suspended`, `auth.membership.reactivated`, `auth.membership.role_changed`,
  `auth.user.disabled`, `auth.user.enabled`.
- On a removal the Falak roles of the person are deleted. On a suspension they are kept and refused.

**Platform staff** use the console, with Keycloak staff sign-in. Their writes carry a reason and are audited.

## 11. Not covered

Deleting an account is not covered by these rules. Accounting records keep the name of the person who
wrote them, so deletion needs its own decision first.
