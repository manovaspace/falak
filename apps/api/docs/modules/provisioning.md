# Provisioning module

`internal/modules/provisioning` is the product-side admission step from
[ADR-045 D11](/decisions/045-tenancy-and-access): an organization created in
Orbit Auth becomes usable in Falak without an operator.

## Ownership

- `provisioning.orgs` is the only table the module owns. Its primary key is
  `org_id`, `source` records `migration` for seeded rows and `auth.org.created`
  for event-driven rows.
- Migration `00024_provisioning.sql` seeds every organization that already owns
  identity data plus the migration-time default organization, the same
  organizations the entitlement seed covers.
- `Provisioned(ctx, orgID)` is the port. `Store` caches positive answers in
  process; a negative answer is re-read on the next request so a delivered event
  takes effect without a restart.
- `ProvisionOrg(ctx, orgID)` runs in one transaction opened with
  `database.BeginTx` and `tenancy.WithOrg`:

  1. the five system roles and their permissions through
     `identity.SyncOrganizationRolesTx`;
  2. the subscription to `DEFAULT_PLAN` (status `active`, `changed_by`
     `provisioning`, `reason` `auth.org.created`) with `ON CONFLICT DO NOTHING`.
     An unknown or inactive default plan fails the whole transaction, so the
     event is retried and no organization is provisioned without a plan;
  3. the default modules from `DEFAULT_MODULES` that the organization's plan
     allows into `entitlements.org_modules` with `ON CONFLICT DO NOTHING`;
  4. the `provisioning.orgs` row with `ON CONFLICT DO NOTHING`.

  Every step is idempotent, so replaying the same envelope leaves the same
  state. A replay never overwrites an operator's subscription, and the modules
  are intersected with the plan the organization is subscribed to, so a replay
  after a plan change follows that plan. The first successful insert writes one
  `org.provisioned` audit row; a replay writes none.
- `GrantTierRole(ctx, orgID, subject, tier)` gives an active member the Falak
  role that matches its Orbit tier (falak#142; tier rule decided 2026-11-15).
  Orbit Auth says the tier in `auth.membership.added`. `owner` grants the
  `owner` system role and `admin` grants the `admin` system role, both
  organization-wide; any other tier grants nothing and answers false. The store
  provisions the organization first, because the events of one organization
  arrive on separate subjects with no ordering guarantee, then in one
  transaction under the IAM advisory lock grants the role: the access subject,
  the scoped assignment, the legacy role row the request path reads, and one
  `assignment.granted` audit row with actor `system:auth-event`. A repeated
  event for the same subject and role is a no-op, so redelivery changes
  nothing. A second owner membership also receives the owner role. Orbit's
  `owner` and `admin` tiers are not mapped to any other Falak role.
- `RemoveSubjectAssignments(ctx, orgID, subject)` deletes one subject's scoped
  `identity.role_assignments` rows in one organization and one transaction. Another organization's rows and
  another subject's rows are untouched. A non-empty removal writes one
  `assignments.removed` audit row with actor `system:auth-event` and the
  removed grants as its before value. The consumer does not call it directly;
  `RemoveMembership` does, under the state rule below.

## Lifecycle state

Orbit Auth lifecycle events are recorded as state, not as role changes alone.
Tables (migration `00054`):

- `identity.membership_states` holds one row per (organization, subject): a
  `status` (`active`, `suspended`, `removed`) with `status_at`, and an optional
  `tier` with `tier_at`. No row means active with no tier.
- `identity.account_states` holds one row per Orbit account: `status`
  (`active`, `disabled`) with `status_at`. It has no tenant column and no
  row-level security policy.
- `provisioning.orgs` gains `status` (`active`, `suspended`) and `status_at`.

Every state write takes the event's `occurred_at` (the envelope timestamp when
the payload omits it) and applies only when that time is strictly newer than the
stored one. A stale or repeated event changes nothing, so out-of-order and
redelivered events converge on the same state.

- A removal that applies deletes the subject's Falak role assignments and writes
  one `assignments.removed` audit row. A stale removal changes nothing. The Falak
  last-owner guard does not apply to an Orbit removal, so the removal is always
  recorded and acknowledged. When the removed subject held the organization-wide
  owner role and no other owner who can act remains, the consumer logs a Warn
  line (`NoOwnerLeft`); Orbit Auth protects its own last owner.
- A suspension sets the membership state only. Roles are kept and the seat is
  still counted; the person is refused at request time (see Request gate).
- A reactivation sets the membership back to active. No role is restored
  because none was removed.
- An add grants the tier role only when the stored status is not removed, and
  the tier that decides the role is the stored one.
- A tier change (`auth.membership.role_changed`) grants the new tier's system
  role and revokes the previous one. The Falak guards may refuse the revoke
  (last owner, last admin that can act); the role is then kept, the event is
  still acknowledged, and the decision is logged.
- `org.suspended` and `org.reactivated` write `provisioning.orgs.status`. An
  organization with no provisioning row is logged and acknowledged.
- `user.disabled` and `user.enabled` write `identity.account_states`.

## Request gate state checks

`identity.Authenticator` reads the lifecycle state on every authenticated request
with an organization (one query, never cached), after the provisioning check:

| State | Response |
| --- | --- |
| account disabled | `401 invalid_token` |
| organization suspended | `403 org_suspended` |
| membership suspended | `403 membership_suspended` |
| membership removed | `403 membership_removed` |

Verified-only routes (no organization) check the account only. A state read
error answers `500`.

## Request gate

`Provisioning` on `identity.Authenticator` runs after `tenancy.RequireOrg` and
before any role, entitlement or permission check. An organization with no
provisioning row answers:

```json
403 {"error":"org_not_provisioned"}
```

The tenancy fallback organization (`DEFAULT_ORG_ID`) is provisioned by the
migration seed. The same store is wired in every process shape, including the
split inventory and expenses services, which read the shared database the way
they read entitlements today.

## Events

`Consumer` subscribes with `orbit-kit/messagebus` (`transport.FromEnv`) to the
three-segment subjects in the Orbit event catalog, version `1`:

| Subject | Action |
| --- | --- |
| `auth.org.created` | `ProvisionOrg` |
| `auth.membership.added` | an active member with Orbit `role` `owner` (the organization's creator) gets the Falak `owner` role, and an active `admin` gets the Falak `admin` role (`GrantTierRole`); a repeated event grants nothing; any other tier only gets a log line, and no role is implied |
| `auth.membership.removed` | records the removal; deletes the subject's role assignments only when the removal is newer than the stored status |
| `auth.membership.suspended` | records the suspension only; roles are kept |
| `auth.membership.reactivated` | records the membership as active; no role change |
| `auth.membership.role_changed` | records the tier; grants the new tier role and revokes the previous one |
| `auth.org.suspended` | records the organization as suspended |
| `auth.org.reactivated` | records the organization as active |
| `auth.user.disabled` | records the account as disabled |
| `auth.user.enabled` | records the account as active |

A malformed or unsupported payload is logged and acknowledged; a database error
is returned so the transport retries. Handlers are idempotent on the envelope
id in process, and every operation behind them is idempotent on its own.

The consumer starts only in `cmd/all` and `cmd/identity` (the processes that own
identity data), never in the expenses or inventory split services. With
`BUS_TRANSPORT=inproc` the consumer is not started and the process logs one line
that provisioning events are disabled; the in-process transport cannot receive
events from another service. Graceful shutdown closes the bus after the HTTP
server stops.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `BUS_TRANSPORT` | `inproc` | Message transport: `inproc` or `nats`. `inproc` leaves events disabled. |
| `BUS_NATS_URL` | empty | NATS URL; required when `BUS_TRANSPORT=nats`. |
| `DEFAULT_MODULES` | `inventory,finance` | Comma list of modules a newly provisioned organization receives, limited to the modules its plan allows. An unknown name fails start-up. |
| `DEFAULT_PLAN` | `pilot` | Plan key a newly provisioned organization is subscribed to. A malformed key fails start-up; a missing or inactive plan fails each provisioning attempt. |

`BUS_REDIS_URL` and the other transport settings belong to the message bus and
are not read by this module.
