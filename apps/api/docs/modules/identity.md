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
  assignments in `fryto_user_roles`; it does not copy Orbit credentials or
  profile records.
- A database-backed repository resolves assignments on every protected request.
- `/auth/session` records each verified subject in `fryto_access_subjects`,
  including users who have not been assigned a Fryto role. Admins can find
  pending accounts in Settings and assign their role there.
- `permissions.go` is Fryto's role-to-permission policy. The immutable evaluator
  comes from Orbit Auth's framework-neutral `authorization` package.
- `client.go` is the in-process identity client other modules use for display
  names, role reads and movement-name search. `http_client.go` is the HTTP
  strategy stub: it returns `ErrNotImplemented` until the identity service
  exposes its internal HTTP surface, which is a later delivery. Consumers
  declare only the narrow methods they call, so splitting identity out needs no
  consumer code change.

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
