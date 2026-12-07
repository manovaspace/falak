# Identity module

`internal/modules/identity` is the product boundary between Orbit Auth and Falak
access control.

## Ownership

- Orbit Auth authenticates a password (username, email or mobile number) or Google, and signs an RS256
  access token. The API also proxies the OTP routes of Orbit Auth, but no sign-in method uses them
  ([ADR-062](../../../../docs/decisions/062-central-sign-in-host.md), C7). The Google hand-off and the
  account rules are in [accounts and access](../../../../docs/accounts-and-access.md).
- Falak verifies the token through the shared
  `github.com/manovaspace/orbit-auth/token` package, which fetches and caches
  the gateway's JWKS. The signing private key is mounted only into Orbit Auth.
- The `github.com/manovaspace/orbit-auth/token` package documentation owns
  token validation, JWKS caching, and key-rotation rules.
- The API proxies auth gateway operations and moves refresh tokens into an
  HttpOnly, SameSite cookie. Access tokens stay in browser memory. Falak
  forwards the resolved client IP as `X-Forwarded-For`; the gateway honours it
  only when Falak's address is in `RATE_LIMIT_TRUSTED_PROXIES`.
- Falak stores only Orbit subject IDs in its access registry and role
  assignments in `identity.role_assignments`;
  it does not copy Orbit credentials or profile records. Since `00017` the
  identity tables live in schema `identity` and every query qualifies
  `identity.<table>`.
- Permissions stay in code (`permissions.go`); roles are data per organization
  in `identity.roles`, `identity.role_permissions` and
  `identity.role_assignments` (ADR-045 D5-D6). System roles are seeded from the
  code definitions by `SyncSystemRoles`, which `cmd/migrate` and every process
  that owns the identity store call after the schema is current. The sync is
  idempotent.
- `identity.role_assignments` is the only role table. The expand migration
  `00021_authorization_roles.sql` copied the legacy `fryto_user_roles` rows into
  it with an organization-wide scope, and `00038_drop_legacy_user_roles.sql`
  dropped the legacy table (`identity.user_roles` since 00036).
- A database-backed repository resolves assignments on every protected request.
- `/auth/session` records each verified subject in
  `identity.access_subjects` under the request's organization, including
  users who have not been assigned a Falak role. Admins can find pending
  accounts in Settings and assign their role there. The response also includes
  `modules`, the enabled entitlement names for the active organization
  (`inventory`, `finance`), supplied through a `ModuleLister` so identity does
  not import the entitlements module.
- Every access-subject and role query is filtered by `org_id`, and every insert
  writes it. The store reads the organization with `tenancy.MustOrg(ctx)`;
  transactions open through `database.BeginTx`. A subject or role in another
  organization is invisible, and by-id writes return no row.
- `00028` is the ADR-045 contract step: the access-subject key is
  `(org_id, subject_id)` and the legacy role key is
  `(org_id, subject_id, role)`, so one Orbit subject can hold access in many
  organizations. `00029` forces row-level security on the identity tables with
  the `app.org_id` policy. Ordinary reads are scoped by the connection wrapper
  as well as the explicit `org_id` predicates.
- `permissions.go` is Falak's permission catalog plus the five system role
  definitions. `authorization.NewRBAC` is the scoped engine; its Postgres
  `authorization.Store` adapter lives in the identity module and caches role and
  assignment reads only for the lifetime of one request. The legacy `Evaluator`
  remains as the v1 reference for the golden compatibility test and as the
  fallback for callers not yet wired to the scoped authorizer.
- `client.go` is the in-process identity client other modules use for display
  names, role reads, display-name writes and movement-name search.
  `http_client.go` is the HTTP strategy: it calls the identity service's
  internal API with a shared bearer token, retries idempotent reads and maps
  statuses onto shared sentinel errors. Both expose `Check` so a split process
  can ask identity for a scoped decision instead of reading identity tables.
  Consumers declare only the narrow methods they call, so `cmd/all` and the
  split services use the same call sites. `IDENTITY_MODE` selects the
  strategy; `cmd/all` stays in-process.

## Gateway proxy routes

The auth handler also proxies the organization routes Orbit Auth owns. Both
require a verified access token but not an active organization claim, a
provisioned organization or a Falak role: an account must be able to list and
choose an organization before either gate can apply. They are registered beside
the other auth proxies, outside the tenancy, provisioning and entitlement
middleware.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/orgs` | Forward the caller's bearer token to Orbit Auth `GET /api/v1/orgs` and return its JSON body unchanged |
| `POST` | `/api/v1/session/org` | Exchange `{"org_id": "..."}` and the `falak_refresh` cookie for a new session |

`POST /api/v1/session/org` reads the refresh token only from the HttpOnly
`falak_refresh` cookie, never from the request body. It calls Orbit Auth
`POST /api/v1/session/org` with `{org_id, refresh_token}` and the caller's
bearer token, writes the rotated refresh cookie with the refresh handler's
attributes (`Path=/api/v1`, `HttpOnly`, `SameSite=Strict`, `Secure` per
configuration, 30-day expiry), and returns only `access_token` and
`expires_at` in the same shape as `/api/v1/auth/refresh`. A missing cookie is
`401`. Gateway `4xx` statuses keep their status, gateway `5xx` and transport
failures become `502`, and the gateway's error text is never forwarded.

## Internal API and the identity service

`cmd/identity` runs the module, its existing public routes and an internal API
under `/internal/identity/v1`. The public paths and JSON are unchanged. The
internal routes are:

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/internal/identity/v1/roles?subject=` | Falak roles for one subject |
| `POST` | `/internal/identity/v1/check` | Scoped permission decision for one subject |
| `POST` | `/internal/identity/v1/amount-limit` | Effective per-assignment amount limit for one subject, permission and scopes |
| `POST` | `/internal/identity/v1/allowed-scopes` | Bulk scopes where a subject holds one permission |
| `POST` | `/internal/identity/v1/capabilities` | Effective capability manifest (`org_id`, `version`, `modules`, `permissions`, `fields`) for one subject |
| `GET` | `/internal/identity/v1/display-name?subject=` | Display name, empty when unset |
| `POST` | `/internal/identity/v1/display-names` | Names for `{"subjects":[...]}` |
| `GET` | `/internal/identity/v1/subjects?pattern=` | Escaped ILIKE search over display names |
| `PUT` | `/internal/identity/v1/display-name?subject=` | Upsert a display name |

The check body is `{"subject": "...", "permission": "...", "scopes": [{"type": "location", "id": "..."}]}`.
The organization comes from `X-Org-ID`; the response is
`{"allowed": true, "reason": "granted"}`. The allowed-scopes body is
`{"subject": "...", "permission": "...", "scope_type": "location"}` and the
response is `{"all": false, "ids": ["..."]}`; `all` with an empty list means the
permission is held organization-wide. Inventory uses this once per list request
instead of checking every row.

Every route requires `Authorization: Bearer $IDENTITY_INTERNAL_TOKEN`; a missing
or wrong token is `401`. An unknown route is the standard `404` envelope, and
invalid input is `400`. The group is registered only by `cmd/identity`, never
by `cmd/all`, and it is not in OpenAPI. The HTTP strategy maps `401`/`403` to
`ErrUnauthorized`, `404` to `ErrNotFound`, other `4xx` to `ErrRejected` and
`5xx`/transport failures to `ErrUnavailable`. Only idempotent reads retry.

Each process verifies Orbit access tokens itself through the shared
`orbit-auth/token` verifier; authorization goes through the client port, so a
expenses or inventory process in split mode asks the identity service for a
`Check` decision instead of reading its tables.

Deployment shape, the environment contract and the
`identity-schema-rollback` are in [migrations.md](../migrations.md).

## Roles

Roles are data per organization. `permissions.go` is the authority for the
permission catalog and the five system role definitions; this table is a
summary for readers and must match that file. `SyncSystemRoles` upserts the
definitions into `identity.roles` and `identity.role_permissions` for every
existing organization; system roles cannot be edited.

| Role | Grants |
| --- | --- |
| `developer` | Every defined permission, including `system.manage`, `users.admins.manage`, `iam.roles.read`, `iam.roles.manage`, `iam.assignments.manage` and `iam.audit.read` (may assign `admin` and `developer`) |
| `owner` | Every permission `admin` holds, plus `users.admins.manage` (may grant and revoke `admin`). No other privilege difference from `admin` |
| `admin` | Catalog manage/read, balance read, adjust, inventory write, inventory receive, all movements, expenses read/write/export, `users.staff.manage`, reports read, `iam.roles.read`, `iam.roles.manage`, `iam.assignments.manage`, `iam.audit.read` |
| `supervisor` | Catalog read, balance read, adjust, inventory write, inventory receive, all movements. No expenses, no user management |
| `staff` | Catalog read, inventory write, inventory receive, own movements only. No expenses, no user management |

Ownership is organization-scoped and lives in Falak, not Orbit Auth. `owner` is
derived from the admin permission set, so it always holds every admin
permission; `users.admins.manage` is the one added grant. Developer also holds
that permission as part of its full set, so `owner` is the only non-developer
role that can manage admins. The last organization-wide owner cannot be
removed or demoted through Falak's own HTTP paths: the store checks inside the
same transaction and under the same advisory lock as the write and returns
`ErrLastOwner`, which the HTTP layer maps to `409 last_owner`. The check counts
only other owners who can act: a suspended or removed membership, or a disabled
account, does not count. A suspension keeps the owner role, so it does not run
this check. An Orbit Auth removal event is not refused by this guard (Orbit owns
membership); it deletes the grants and reports an organization left without an
acting owner, which the consumer logs. A scoped owner grant does not count as an
organization owner.

Each route names a required permission where it is registered and checks it
through `Authorizer.Check` with the request organization. Inventory routes that
act on one location pass `{"location", id}` scopes; a write that touches several
locations (a transfer) requires the permission on every one. List routes ask
`AllowedScopes` through `identity.AllowedLocations(ctx, permission)` and filter
one SQL query, never a `Check` per row. The authenticated request context carries
the scoped authorizer and principal for that helper. Missing/invalid tokens return 401, a
verified subject without a Falak role receives only the session response and
pending-access UI, and protected product routes return 403. A subject lacking a
route permission also receives 403. Assigning or revoking `admin`, `developer`,
`owner` or any role with a privileged permission (`iam.*` or `users.*` except
`.read`) also requires `users.admins.manage`. An optional `scope` object
(`{"type":"location","id":"..."}`) makes an assignment location-scoped; the
location must exist in the caller's organization or the API returns 404. The
identity module validates it through the `LocationValidator` port implemented by
inventory, never by reading inventory tables. The first Admin is assigned through
the one-time CLI after the subject exists in Orbit Auth.

### Role administration API

`/api/v1/iam` lets an organization's admins read the permission catalog, manage
custom roles, assign or revoke roles, and name members. Every route requires a
permission.

| Method | Path | Permission |
| --- | --- | --- |
| `GET` | `/api/v1/iam/permissions` | `iam.roles.read` |
| `GET` | `/api/v1/iam/roles` | `iam.roles.read` |
| `POST` | `/api/v1/iam/roles` | `iam.roles.manage` |
| `PATCH` | `/api/v1/iam/roles/{key}` | `iam.roles.manage` |
| `DELETE` | `/api/v1/iam/roles/{key}` | `iam.roles.manage` |
| `GET` | `/api/v1/iam/assignments?subject=` | `iam.roles.read` |
| `POST` | `/api/v1/iam/assignments` | `iam.assignments.manage` (per target scope) |
| `PATCH` | `/api/v1/iam/assignments/{id}` | `iam.assignments.manage` (per target scope) |
| `DELETE` | `/api/v1/iam/assignments/{id}` | `iam.assignments.manage` (per target scope) |
| `PUT` | `/api/v1/iam/members/{subject}/display-name` | `iam.assignments.manage` (plus `users.admins.manage` for admin/developer targets) |
| `GET` | `/api/v1/iam/audit?cursor=&action=&subject=` | `iam.audit.read` |
| `GET` | `/api/v1/iam/access-requests?status=` | `iam.assignments.manage` (lists the requests the caller may decide) |
| `POST` | `/api/v1/iam/access-requests/{id}/resolve` | `iam.assignments.manage` (the caller must be eligible for the request, see [Access requests](#access-requests)) |
| `GET` | `/api/v1/iam/review/permissions/{permission}` | `iam.review.read` (filtered to caller's allowed sites; JSON or CSV) |
| `GET` | `/api/v1/iam/review/members/{subject}` | `iam.review.read` (filtered to caller's allowed sites; JSON or CSV) |

### Capability manifest and version header

`GET /api/v1/me/capabilities` returns the authenticated caller's effective capability manifest computed from the same `Authorizer` store (`identity.roles`, `identity.role_permissions`, `identity.role_assignments`, and scope containment) and enabled modules that enforce route checks:

- `org_id` — active organization UUID
- `version` — deterministic `c-<hex>` SHA-256 digest of the manifest (`org_id`, `modules`, `permissions`, `fields`), bumping whenever role definitions, assignments, amount limits, expirations, or enabled modules/entitlements change for affected members
- `modules` — sorted list of enabled switchable modules for the organization
- `permissions` — effective permissions (after one-level `implies` and module filtering), each carrying `scope` (`org`, `sites`, or `locations`), `sites` / `locations` when scoped, and `max_amount` (minor units) when capped on an amount-limited permission
- `fields` — map of field states (empty `{}` until field groups are populated)

Every authenticated response passing through `Authenticator.Middleware*` sets the `X-Capabilities-Version` response header (exposed in CORS via `Access-Control-Expose-Headers`). Split services (`cmd/inventory`, `cmd/expenses`) resolve the manifest over `POST /internal/identity/v1/capabilities` through `HTTPClient.CapabilityManifest`.

A role key is lowercase and unique per organization. System roles are seeded
from code: editing or deleting one returns `409 system_role`. Deleting a custom
role that still has assignments returns `409 role_in_use`. The permission list
must come from the catalog, otherwise the request returns `400
unknown_permission`; a role key from another organization is `404
role_not_found`. `POST` and `PATCH` call `authorization.CanGrant` for the final
role permissions, and `POST /iam/assignments` calls it for the target role and
scope. Failure is `403 escalation`, so an Admin cannot create or hand out a role
with `users.admins.manage`. `POST /iam/assignments` also needs the subject to be
an active member of the organization in Orbit Auth: the API reads the gateway
member list with the caller's token, and a subject that is absent, suspended or
invited is `400 invalid_subject`. A gateway failure is `502`, so the grant is
refused rather than assumed. Falak keeps no membership rows of its own, so a
member who has never opened Falak can still receive a role. Revoking the last org-wide `admin` or `developer`
assignment is `409 last_admin`; demoting the last acting organization-wide
`owner` is `409 last_owner`. The admin count ignores people who cannot act: a
suspended or removed membership, or a disabled account, does not count.
Suspension keeps the grant itself, so a suspended admin still appears in grant
lists but holds no role at request time. The API writes an assignment id
(migration `00025`) so one scoped grant can be revoked without touching the
others.

### Assignment expiry and amount limits

Migration `00071_assignment_limits.sql` adds `expires_at`,
`max_amount_minor_units` (`numeric(30,0)`), and `expired_audited_at` to
`identity.role_assignments` and `expires_at` and `max_amount_minor_units` to
`identity.invite_roles`:

- **Expiry.** Assignments with `expires_at <= now` stop granting permissions on
  the next request (`ListAuthorizationAssignments`, `ListRoles`, `SessionAccess`).
  `ExpiryRunner` runs `ExpireAssignments` daily in `cmd/all` and `cmd/identity`,
  stamping `expired_audited_at` and writing one `assignment.expired` audit row
  per newly expired assignment (`actor_subject = "system:expiry"`).
- **Amount limits.** Permissions that support an amount cap
  (`finance.entries.write`, `finance.entries.write.own`,
  `finance.payments.record`) set `supports_amount_limit: true` in
  `GET /api/v1/iam/permissions`. Each assignment has a `max_amount_source`.
  `explicit` uses the assignment's own `max_amount_minor_units`, and `null`
  means no limit. `org_default` inherits the organization default for the role
  (see [Organization amount limit default](#organization-amount-limit-default)).
  A new `cashier` grant from `POST /api/v1/iam/assignments` or
  `POST /api/v1/members/invites` inherits the default when
  `max_amount_source` is omitted. Send `max_amount_source: explicit` with
  `max_amount_minor_units: null` to clear the cap for one assignment. Holding both a limited and an unlimited grant on the same
  scope resolves to unlimited (maximum across active matching grants). Finance
  enforces the resolved limit on entry/expense create, edit, draft post,
  payment record, and immediate payments, returning `403 amount_limit_exceeded`
  with `{"error":"amount_limit_exceeded","message":"...","limit_minor_units":...}`.
- **Delegation and invites.** `POST /api/v1/iam/assignments`,
  `PATCH /api/v1/iam/assignments/{id}`, `DELETE /api/v1/iam/assignments/{id}`,
  `POST /api/v1/members/invites`, `POST /api/v1/members/{subject}/suspend`, and
  `POST /api/v1/members/{subject}/reactivate` check scope containment
  (`org ⊃ site ⊃ location`), `CanGrantWithCatalog`, privileged-role
  (`users.admins.manage`), and limit/expiry bounds per scope. A `site_manager`
  holds `iam.members.invite`, `iam.members.suspend`, `iam.assignments.manage`,
  and `iam.review.read` within its own site and cannot touch org-scoped grants
  or other sites; refusals answer `403` with `details.fixable_by`.
  `POST /api/v1/members/invites` accepts optional `scope`, `expires_at` /
  `role_expires_at`, `max_amount_minor_units` / `max_amount`, and `reason`,
  persists them in `identity.invite_roles` (`00080_access_review.sql`), exposes
  them on `MemberInvite`, and applies them on acceptance.

### Organization amount limit default

Migration `00108_role_amount_limits.sql` adds `identity.role_amount_limits`,
one row for each organization and role, under row-level security. Each row
holds `max_amount_minor_units`. `NULL` means no limit. `SyncSystemRoles` seeds
`cashier` at `100000000` for each organization. The seed never overwrites an
existing row.

The effective limit of an assignment resolves in this order:

1. `max_amount_source: explicit` uses the assignment's own value. `NULL` means
   no limit.
2. `max_amount_source: org_default` uses the role row. A row with `NULL` means
   no limit.
3. With no row, the code default (`defaultMaxAmountForRole`) applies.

An inheriting assignment follows a changed default at check time. An explicit
assignment keeps its own value. An inheriting row also stores its effective
limit in `max_amount_minor_units`, so a previous binary reads a capped value
and never `NULL`.

Routes (both need `iam.assignments.manage` org-wide; a site-scoped holder gets
`403`):

- `GET /api/v1/iam/amount-limits` returns `items`, one per role that has an
  amount limit concept. `max_amount_minor_units` is the effective default
  (`null` means no limit). `stored` is `false` when no row exists and the code
  default applies.
- `PUT /api/v1/iam/amount-limits/{role}` sets the default. The body has
  `max_amount_minor_units` (integer or `null`, and the field is required) and
  `reason`. An unknown role returns `404`. A role without an amount limit
  concept returns `400`. `reason` is required when the role holds a high or
  critical permission, which includes `cashier`. The caller cannot set a
  default above its own limit for the role, org-wide.

Each change is audited as `amount_limit.updated` in the same transaction.
The web interface for these routes is not built.

### Access review

`GET /api/v1/iam/review/permissions/{permission}` answers who currently holds
the given canonical permission (directly or through one-level `implies`), with
the grant's `scope`, `source_type`, `source` role, and `via_implies`, filtered by
optional `scope_type` and `scope_id`. `GET /api/v1/iam/review/members/{subject}`
answers a member's active effective permissions (expanding one-level `implies`
and honoring expiry, membership suspension/removal, and account disablement).
Both routes require `iam.review.read` (scoped to the caller's allowed sites)
and export CSV (`text/csv; charset=utf-8` with UTF-8 BOM) when `format=csv` or
`Accept: text/csv` is sent.

### Access audit

Every access change writes exactly one row to `identity.iam_audit` in the same
transaction as the change, so a failed change writes none (ADR-045 D9). Changes
involving `high` or `critical` permissions (role create/clone/update/delete,
assignment grant/update/revoke, and member-tier invites) require a non-empty
`reason` (`400 reason_required`) and persist it on the audit row (for invites,
carried onto `assignment.granted` on acceptance). The
audited actions are `role.created`, `role.updated`, `role.deleted`,
`assignment.granted`, `assignment.updated`, `assignment.revoked`,
`assignment.replaced` (written by store-level `ReplaceAssignment`),
`assignment.expired`, `subject.first_seen`, `module.enabled`,
`module.disabled`, `org.provisioned`, `assignments.removed` (a membership
removal or suspension), `access.requested` and `access.request_resolved` (see
[Access requests](#access-requests)). `before` and `after` hold the changed object, null when
it did not exist on that side. The actor is the verified token subject, except
that the operator command records `operator:<unix user>`, the provisioning
consumer records `system:auth-event`, accepted invitations record
`system:invite`, and the daily expiry sweep records `system:expiry`.

`GET /api/v1/iam/audit` lists one organization's rows newest first. `cursor`
is the opaque `next_cursor` from the previous page; `page`/`page_size` remain
supported by the shared list contract. `action` matches exactly and `subject`
matches the actor, the target id or an assignment's `subject`. The table and
trigger are created by `00026_iam_audit.sql`; the trigger refuses every
`UPDATE` and `DELETE`, including for the database owner role the application uses in
this repository.

### Access requests

A member asks for a permission with `POST /api/v1/me/access-requests`. The
request is stored as an `access.requested` row in `identity.iam_audit`; there is
no separate table. A manager resolves it with
`POST /api/v1/iam/access-requests/{id}/resolve`, with the body
`{ "decision": "approved" | "dismissed", "note": "" }`. `note` is optional and
at most 500 runes.

- **Eligibility.** The caller must hold an active assignment that covers the
  request scope (an organization-wide assignment covers everything, a site
  assignment covers the site and its locations), grants `iam.assignments.manage`
  and grants the requested permission. This is the same rule the list uses, so
  a request a manager can see is one the manager can resolve. Otherwise the
  route returns `403 forbidden` with `fixable_by`.
- **Record only.** An `approved` decision records the answer and creates no
  assignment. Granting the role is a separate `POST /api/v1/iam/assignments`.
- **One decision.** The resolve runs in one transaction under an advisory lock
  on the request id. It appends an `access.request_resolved` row with the
  `request_id`, `decision`, `note` and the actor. A second resolve returns
  `409 access_request_resolved`. An unknown id, or an id that belongs to another
  organization, returns `404 access_request_not_found`. A bad decision returns
  `400 invalid_decision`.
- **Status.** The list derives `status` (`pending`, `approved` or `dismissed`)
  from the latest `access.request_resolved` row for each request. It also
  returns `resolved_at` and `resolved_by`, both `null` while the request is
  pending. `status` is an optional filter; without it the list returns every
  status. An unknown status returns `400 invalid_status`.

Do not trust request headers, JSON identity fields, browser role state, or a
display name as proof of identity. The verified token subject is movement audit
attribution.

## Invitation seats

The plan's seat limit counts the subjects that hold a Falak role in the
organization (`SeatsUsage`, distinct subjects in `identity.role_assignments`).
Open invitations take a seat too, so an organization cannot invite past its
limit by sending links it cannot yet staff.

- **Create** (`POST /api/v1/members/invites`): a member invitation needs a
  Falak role (`role_required`, 400). Before the gateway call the handler counts
  the roles plus the open invitations from the gateway list. An open invitation
  is pending and not past `expires_at`; an invitation for the same normalised
  email or phone is left out because the gateway replaces it. A count that
  would exceed the limit answers `403 plan_limit_reached` with the usual
  `PlanLimitError` body. No subscription or no seat limit admits the invite. An
  upstream list failure answers the same upstream error as before; the invite
  is never admitted without a count. Owner and admin invitations use the same
  check, because they also need a seat when accepted.
- **Accept** (`POST /api/v1/invites/accept` and the public sign-up accept):
  the handler previews the token through the gateway's public preview to learn
  the organization (`org_id`, or `org_slug` through the tenant lookup). A preview
  4xx forwards the request so the gateway answers; a preview 5xx or transport
  failure answers `502` and nothing is forwarded. Under `WithSeatLock` of the
  organization, a signed-in subject that already holds a role skips the check.
  Anyone else needs one free seat counted over roles only (open invitations do
  not count on accept). A full organization answers `403 workspace_full` and the
  gateway is not called, so the link stays valid.
- **Google sign-in with an invitation** (`beforeInviteAccept`): the check runs at
  start, when no subject is known, under the same lock. The race between start
  and finish is closed by `GrantInviteRoles`, which checks the limit again under
  the role-assignment lock. A grant refused by the limit leaves the membership
  without a role; the handler logs it at WARN with the organization, invitation
  and subject identifiers only, and the person sees the "access is being set
  up" screen.
- **Lock.** `WithSeatLock` takes the session advisory lock
  `pg_try_advisory_lock(812442, hashtext(org_id))` on one pinned connection and
  polls it for up to 10 seconds (`errSeatLockBusy`, answered `503
  service_unavailable`). The key space is separate from the role-assignment lock
  (`812441`, `pg_advisory_xact_lock`), because the grant takes that lock on
  another connection while the seat lock is held. The section context is bounded
  to 30 seconds; release runs on the pinned connection with a context that is
  not cancelled, and a failed or unconfirmed unlock closes that connection so the
  server drops the lock. Before it pins a connection, a request passes a gate
  inside the process: one section per organization and four in all, so waiting
  requests hold no connection. A section holds one pooled connection while its
  inner calls use another (`database.DefaultPool` is 20); when the pool is
  exhausted the request answers `503`, and it never admits silently.
- **Status.** `GET /api/v1/members/invites` passes the gateway status through.
  A pending invitation whose `expires_at` is in the past is answered `expired`.
  Other gateway statuses pass through unchanged; the list is not filtered.
- **Tokens.** The invitation token travels only in request bodies and is never
  logged or placed in an error message.
