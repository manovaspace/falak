# Provisioning module

`internal/modules/provisioning` is the product-side admission step from
[ADR-045 D11](/decisions/045-tenancy-and-access): an organization created in
Orbit Auth becomes usable in Fryto without an operator.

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

  1. the four system roles and their permissions through
     `identity.SyncOrganizationRolesTx`;
  2. the default modules from `DEFAULT_MODULES` into
     `entitlements.org_modules` with `ON CONFLICT DO NOTHING`;
  3. the `provisioning.orgs` row with `ON CONFLICT DO NOTHING`.

  Every step is idempotent, so replaying the same envelope leaves the same
  state. The first successful insert writes one `org.provisioned` audit row;
  a replay writes none.
- `RemoveSubjectAssignments(ctx, orgID, subject)` deletes one subject's scoped
  `identity.role_assignments` rows and legacy `identity.fryto_user_roles` rows
  in one organization and one transaction. Another organization's rows and
  another subject's rows are untouched. A non-empty removal writes one
  `assignments.removed` audit row with actor `system:auth-event` and the
  removed grants as its before value.

## Request gate

`Provisioning` on `identity.Authenticator` runs after `tenancy.RequireOrg` and
before any role, entitlement or permission check. An organization with no
provisioning row answers:

```json
403 {"error":"org_not_provisioned"}
```

The tenancy fallback organization (`DEFAULT_ORG_ID`) is provisioned by the
migration seed. The same store is wired in every process shape, including the
split inventory and receipts services, which read the shared database the way
they read entitlements today.

## Events

`Consumer` subscribes with `orbit-message-bus` (`transport.FromEnv`) to the
three-segment subjects in the Orbit event catalog, version `1`:

| Subject | Action |
| --- | --- |
| `auth.org.created` | `ProvisionOrg` |
| `auth.membership.added` | audit log only; no role is implied |
| `auth.membership.removed` | remove the subject's role assignments in that organization |
| `auth.membership.suspended` | remove the subject's role assignments in that organization |

A malformed or unsupported payload is logged and acknowledged; a database error
is returned so the transport retries. Handlers are idempotent on the envelope
id in process, and every operation behind them is idempotent on its own.

The consumer starts only in `cmd/all` and `cmd/identity` (the processes that own
identity data), never in the receipts or inventory split services. With
`BUS_TRANSPORT=inproc` the consumer is not started and the process logs one line
that provisioning events are disabled; the in-process transport cannot receive
events from another service. Graceful shutdown closes the bus after the HTTP
server stops.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `BUS_TRANSPORT` | `inproc` | Message transport: `inproc` or `nats`. `inproc` leaves events disabled. |
| `BUS_NATS_URL` | empty | NATS URL; required when `BUS_TRANSPORT=nats`. |
| `DEFAULT_MODULES` | `inventory,finance` | Comma list of modules a newly provisioned organization receives. An unknown name fails start-up. |

`BUS_REDIS_URL` and the other transport settings belong to the message bus and
are not read by this module.
