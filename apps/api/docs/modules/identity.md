# Identity module

`internal/modules/identity` is the product boundary between Orbit Auth and Fryto
access control.

## Ownership

- Orbit Auth authenticates email/password or OTP and signs an RS256 access token.
- Fryto verifies the token through the shared
  `github.com/manovaspace/orbit-auth/token` package, which fetches and caches
  the gateway's JWKS. The signing private key is mounted only into Orbit Auth.
- The `github.com/manovaspace/orbit-auth/token` package documentation owns
  token validation, JWKS caching, and key-rotation rules.
- The API proxies auth gateway operations and moves refresh tokens into an
  HttpOnly, SameSite cookie. Access tokens stay in browser memory.
- Fryto stores only Orbit subject IDs in its access registry and role
  assignments in `identity.fryto_user_roles`; it does not copy Orbit credentials
  or profile records. Since `00017` both identity tables live in schema
  `identity` and every query qualifies `identity.<table>`.
- A database-backed repository resolves assignments on every protected request.
- `/auth/session` records each verified subject in
  `identity.fryto_access_subjects` under the request's organization, including
  users who have not been assigned a Fryto role. Admins can find pending
  accounts in Settings and assign their role there.
- Every access-subject and role query is filtered by `org_id`, and every insert
  writes it. The store reads the organization with `tenancy.MustOrg(ctx)`;
  transactions open through `database.BeginTx`. A subject or role in another
  organization is invisible, and by-id writes return no row.
- The expand schema keeps the existing `subject_id` primary key and
  `(subject_id, role)` role key. Making those keys organization-scoped is the
  later ADR-045 contract migration; until then the queries are scoped but one
  subject id can only own one access row.
- `permissions.go` is Fryto's role-to-permission policy. The immutable evaluator
  comes from Orbit Auth's framework-neutral `authorization` package.
- `client.go` is the in-process identity client other modules use for display
  names, role reads, display-name writes and movement-name search.
  `http_client.go` is the HTTP strategy: it calls the identity service's
  internal API with a shared bearer token, retries idempotent reads and maps
  statuses onto shared sentinel errors. Consumers declare only the narrow
  methods they call, so `cmd/all` and the split services use the same call
  sites. `IDENTITY_MODE` selects the strategy; `cmd/all` stays in-process.

## Internal API and the identity service

`cmd/identity` runs the module, its existing public routes and an internal API
under `/internal/identity/v1`. The public paths and JSON are unchanged. The
internal routes are:

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/internal/identity/v1/roles?subject=` | Fryto roles for one subject |
| `GET` | `/internal/identity/v1/display-name?subject=` | Display name, empty when unset |
| `POST` | `/internal/identity/v1/display-names` | Names for `{"subjects":[...]}` |
| `GET` | `/internal/identity/v1/subjects?pattern=` | Escaped ILIKE search over display names |
| `PUT` | `/internal/identity/v1/display-name?subject=` | Upsert a display name |

Every route requires `Authorization: Bearer $IDENTITY_INTERNAL_TOKEN`; a missing
or wrong token is `401`. An unknown route is the standard `404` envelope, and
invalid input is `400`. The group is registered only by `cmd/identity`, never
by `cmd/all`, and it is not in OpenAPI. The HTTP strategy maps `401`/`403` to
`ErrUnauthorized`, `404` to `ErrNotFound`, other `4xx` to `ErrRejected` and
`5xx`/transport failures to `ErrUnavailable`. Only idempotent reads retry.

Each process verifies Orbit access tokens itself through the shared
`orbit-auth/token` verifier; role resolution goes through the client port, so a
receipts or inventory process in split mode asks the identity service instead of
reading its tables.

Deployment shape, the environment contract and the
`identity-schema-rollback` are in [migrations.md](../migrations.md).

## Roles

Roles are defined in `permissions.go`, which is the authority. This table is a
summary for readers and must match that file.

| Role | Grants |
| --- | --- |
| `developer` | Every defined permission, including `system.manage` and `users.admins.manage` (may assign `admin` and `developer`) |
| `admin` | Catalog manage/read, balance read, adjust, inventory write, all movements, receipts read/write/export, `users.staff.manage`, reports read |
| `supervisor` | Catalog read, balance read, adjust, inventory write, all movements. No receipts, no user management |
| `staff` | Catalog read, inventory write, own movements only. No receipts, no user management |

Each route names a required permission where it is registered. Missing/invalid
tokens return 401, a verified subject without a Fryto role receives only the
session response and pending-access UI, and protected product routes return
403. A subject lacking a route permission also receives 403. Every `/admin` route
requires `users.staff.manage`. Assigning or revoking `admin` or `developer` also
requires `users.admins.manage`. The assignment API only accepts the fixed role
IDs and preserves at least one Admin or Developer. The first Admin is assigned through the one-time CLI after the
subject exists in Orbit Auth.

Do not trust request headers, JSON identity fields, browser role state, or a
display name as proof of identity. The verified token subject is movement audit
attribution.

`GET /admin/users/roles` returns the [shared pagination contract](../../internal/platform/pagination/pagination.go),
described in [OpenAPI](../../openapi/openapi.yaml). Invalid page
values return the standard 400 envelope before list SQL. Optional filters are
`q` (literal subject substring, maximum 200 bytes), `role` (`developer`, `admin`,
`supervisor`, `staff`), and `access_state` (`pending`, `assigned`); invalid filters return 400.
Pending accounts appear first, then most recently seen, with subject ID as the
unique tie-breaker. Counts and page bounds apply to accounts, and each returned
account includes all its roles even when filtering by one role.
