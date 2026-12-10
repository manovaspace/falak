# Migrations, adoption and rollback

The API embeds goose migrations from `internal/platform/migrations` and applies
them through `go run ./cmd/migrate` (`up` by default). The server never mutates
the schema at start-up; it only checks that the applied version is current.

## Numbering

- A new migration takes the next free number above the current maximum. The
  current maximum is `00111`, so the next file is `00112_<name>.sql`.
- Never reuse a gap. Do not add a file at a number that has no file, even when
  the gap looks like a lost migration. A database that has already run a number
  skips a different file at that number.
- Every migration has a `-- +goose Down` section.
- `TestMigrationNumbering` in `numbering_test.go` fails on a duplicate number, on
  a file at a gap listed below, and on a missing number that is not listed.

### Gaps

| Number | Status | Reason | Evidence |
| --- | --- | --- | --- |
| `00077`, `00078`, `00079` | Never existed | Skipped. No commit on any ref adds, renames or deletes a file with these numbers, and no pull request names them. They sit between `00076` (day close cash, `fff2072b`, 2026-12-02) and `00080` (access review, `9ad221af`, 2026-12-02). | `git log --all -- apps/api/internal/platform/migrations` |
| `00088` | Never existed | Skipped, with the same evidence. It sits between `00087` (guarantee cheques, #614) and `00089` (assets, `531ac831`). | same |
| `00095` | Renumbered to `00097` | The asset bill lines migration was added as `00095` in #650 (merged 2026-12-04). The demo database had already applied `00096`, so goose rejected `00095` as missing. #651 renamed it to `00097` (`c0d7e6ac`). Nothing had applied `00095`. Its schema is in `00097`, not in a later file under the old number. | https://github.com/manovaspace/falak/pull/650, https://github.com/manovaspace/falak/pull/651 |

## 00016 receipts schema (expand step)

`00016_receipts_schema.sql` creates schema `receipts` and moves only the tables
that the receipts module alone owns:

| Table | Owner evidence |
| --- | --- |
| `receipts` | only `internal/modules/receipts` and its migrations name it |
| `receipt_payments` | same |
| `receipt_categories` | same |
| `currencies` | same |
| `currency_denominations` | same |
| `exchange_rates` | created by the receipts migration; no code reads it |

`ALTER TABLE ... SET SCHEMA` is metadata-only. Rows do not move, and each
table's indexes, constraints, triggers and identity are carried with it. The
store now writes `receipts.<table>` and does not depend on `search_path`.
`internal/platform/migrations/receipts_schema_integration_test.go` builds a
database at revision 15 with a real-shaped receipt and payment, applies the
move, reads the row through the store, runs the Up section twice, runs Down and
checks the rows are back in `public`.

### Named rollback: `receipts-schema-rollback`

1. Take a dump first: `pg_dump --format=custom --file receipts-before-00016.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. That binary reads the tables in `public` again.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" receipts-before-00016.dump`.

`migrate down` is destructive by nature. For this migration it only moves
tables; it drops the now-empty `receipts` schema. The dump is the recovery
point if anything else goes wrong.

### Expand then contract

This release is the expand step. The receipts code reads `receipts.<table>`,
while the previous binary reads unqualified names in `public`; a deployment
rollback therefore needs the Down section. A later step adds the receipts
service and then removes any `public` compatibility path, at which point the
contract migration is written separately.

## 00017 identity schema (expand step)

`00017_identity_schema.sql` creates schema `identity` and moves only the tables
that the identity module alone owns:

| Table | Owner evidence |
| --- | --- |
| `fryto_access_subjects` | only `internal/modules/identity` and its queries name it |
| `fryto_user_roles` | only `internal/modules/identity` and `cmd/assign-role` name it |

Migration `00036` renames both tables to `identity.access_subjects` and `identity.user_roles`; see [00036](#00036-falak-rename).

Other modules' tests inserted fixture rows into these tables; that ended when
the display-name and role ports replaced direct joins. The identity store and
`cmd/assign-role` now write `identity.<table>`, and sqlc queries are
schema-qualified, so `search_path` is not a dependency. The test helper adds
`identity` to its connection `search_path` for fixtures only.

`internal/platform/migrations/identity_schema_integration_test.go` builds a
database at revision 16 with a named account and a role assignment, applies the
move, reads both rows through the store, runs the Up section twice, runs Down
and checks the rows are back in `public`.

### Named rollback: `identity-schema-rollback`

1. Take a dump first: `pg_dump --format=custom --file identity-before-00017.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. That binary resolves the tables in `public` again.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" identity-before-00017.dump`.

`migrate down` only moves the two tables and drops the now-empty `identity`
schema. The dump is the recovery point if anything else goes wrong.

### Identity service environment

The identity service (`cmd/identity`) reads `DATABASE_URL`, `PORT`,
`ORBIT_AUTH_GATEWAY_URL`, `ORBIT_JWKS_URL`, `CORS_ALLOWED_ORIGINS`,
`COOKIE_SECURE`, `DEPLOYMENT_ENVIRONMENT` and `IDENTITY_INTERNAL_TOKEN`. It does
not read the S3 settings. An expenses process in split mode additionally reads
`IDENTITY_MODE=http`, `IDENTITY_URL` and the same `IDENTITY_INTERNAL_TOKEN`.
`cmd/all` ignores `IDENTITY_MODE` and always uses the in-process strategy. The
token value lives only in the environment; no value is committed.

## 00018 inventory schema (expand step)

`00018_inventory_schema.sql` creates schema `inventory` and moves only the
tables that the inventory and item-logo modules alone own:

| Table | Owner evidence |
| --- | --- |
| `categories` | only `internal/modules/inventory` and its migrations name it |
| `locations` | same |
| `items` | same |
| `item_location_settings` | same |
| `inventory_movement_batches` | same |
| `stock_movements` | same |
| `reasons` | created by the inventory migration; only inventory reads it |

Item logos are files in object storage (`<org_id>/item-logos/<slug>.svg` for new
uploads, with the legacy `item-logos/<slug>.svg` key still readable), so they
own no table. The item row's `image_slug` stays with `inventory.items`, and the
legacy lookup checks that the owning row belongs to the requesting organization. `cmd/seed`,
`cmd/item-logos` and the demo seed keep working: the seed writes through the
qualified store, and the logo sync command never touches the database.

`ALTER TABLE ... SET SCHEMA` is metadata-only. Rows do not move, and each
table's indexes, constraints, defaults and identity are carried with it. The
store now writes `inventory.<table>`, sqlc queries are schema-qualified, and
`search_path` is not a dependency. The inventory tables define no trigger or
sequence today, so the adoption test adds one of each to a public inventory
table before the move and asserts both follow it into `inventory`; that keeps
the proof independent of the current schema.

`internal/platform/migrations/inventory_schema_integration_test.go` builds a
database at revision 17 with a category, location, item, threshold, reason,
movement batch and two stock movements, applies the move, reads the rows through
the store (items, balances, movements, settings), runs the Up section twice,
runs Down and checks the rows, indexes and constraints are back in `public`.

### Named rollback: `inventory-schema-rollback`

1. Take a dump first: `pg_dump --format=custom --file inventory-before-00018.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. That binary reads the tables in `public` again.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" inventory-before-00018.dump`.

`migrate down` only moves the seven tables and drops the now-empty `inventory`
schema. The dump is the recovery point if anything else goes wrong.

### Inventory service environment

The inventory service (`cmd/inventory`) runs inventory and item logos. It
reads `DATABASE_URL`, `PORT`, `ORBIT_AUTH_GATEWAY_URL`, `ORBIT_JWKS_URL`,
`CORS_ALLOWED_ORIGINS`, `COOKIE_SECURE`, `DEPLOYMENT_ENVIRONMENT`, the required
object-storage settings `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY_ID` and
`S3_SECRET_ACCESS_KEY` (plus optional `S3_REGION`) because item logos are stored
there. In split mode it also reads `IDENTITY_MODE=http`, `IDENTITY_URL` and
`IDENTITY_INTERNAL_TOKEN`; with the default `inproc` it reads the identity
tables in-process. `cmd/all` ignores `IDENTITY_MODE` and always uses the
in-process strategy. The token value lives only in the environment; no value is
committed.

## Tenancy

Fryto is organization number one in the ADR-045 tenancy model. The Fryto
organization id is `461c9ad2-afef-4f6c-810c-0a828a51c23f`. Migration `00019`
backfills existing rows with that value through the migration-time setting
`falak.default_org_id`; `cmd/migrate` reads it from `DEFAULT_ORG_ID` and sets it
on every connection it opens.

Every table in the `expenses`, `inventory` and `identity` schemas is
tenant-owned unless the table is global reference data that is identical for
every customer and is never edited by one:

| Schema | Table | Ownership | Reason |
| --- | --- | --- | --- |
| `expenses` | `expense_categories` | tenant-owned | Categories are product data and may diverge per organization. |
| `expenses` | `currencies` | global reference | ISO currency list; identical for every customer and not edited by one. |
| `expenses` | `currency_denominations` | global reference | Denominations are tied to the global currency list. |
| `expenses` | `exchange_rates` | tenant-owned | Effective-dated rate rows; default tenant-owned until a shared rate source is decided. |
| `expenses` | `expenses` | tenant-owned | Purchase records belong to one organization. |
| `expenses` | `expense_payments` | tenant-owned | Payments belong to an expense. |
| `inventory` | `categories` | tenant-owned | Catalog rows belong to one organization. |
| `inventory` | `locations` | tenant-owned | Physical locations belong to one organization. |
| `inventory` | `items` | tenant-owned | Catalog rows belong to one organization. |
| `inventory` | `item_location_settings` | tenant-owned | Thresholds belong to an item and location. |
| `inventory` | `inventory_movement_batches` | tenant-owned | Movement requests belong to one organization. |
| `inventory` | `stock_movements` | tenant-owned | The movement ledger belongs to one organization. |
| `inventory` | `reasons` | tenant-owned | Waste and consume reasons are product data that an organization may customize. |
| `identity` | `access_subjects` (`fryto_access_subjects` before 00036) | tenant-owned | Accounts seen in this organization; default tenant-owned in the expand step. The key is `(org_id, subject_id)`. |
| `identity` | `user_roles` (`fryto_user_roles` before 00036) | tenant-owned | Legacy role assignments, kept until the ADR-045 contract migration. The key is `(org_id, subject_id, role)`. |
| `identity` | `roles` | tenant-owned | System and custom role definitions per organization. |
| `identity` | `role_permissions` | tenant-owned | Permissions granted by each role. |
| `identity` | `role_assignments` | tenant-owned | Scoped `(subject, role)` assignments; the scoped authorizer's source. |
| `identity` | `iam_audit` | tenant-owned | Append-only access-change log; every query filters by `org_id`. |
| `entitlements` | `org_modules` | tenant-owned | One row per organization and module; the key is `(org_id, module)`. |
| `provisioning` | `orgs` | tenant-owned | One row per provisioned organization; `org_id` is the primary key. |
| `branding` | `org_branding` | tenant-owned | One branding row per organization; `org_id` is the primary key. |

### 00019 org_id expand

`00019_org_id_expand.sql` adds a nullable `org_id uuid` to every tenant-owned
table and backfills existing rows from
`current_setting('falak.default_org_id')::uuid` (the setting was
`fryto.default_org_id` before the Falak rename). The column stays nullable and
no unique key changes in this release, so the previous binary keeps working
(ADR-042 D4). `DEFAULT_ORG_ID` is required only while `00019` is pending;
`cmd/migrate` refuses to run without it and names the variable in the error. The
value is the Fryto organization id above for this environment.

### 00020 org_id indexes

`00020_org_id_indexes.sql` adds `(org_id)` indexes to `inventory.stock_movements`,
`receipts.receipts` and `receipts.receipt_payments`. `CREATE INDEX
CONCURRENTLY` cannot run inside a transaction, so the migration declares
`-- +goose NO TRANSACTION`. Down drops the indexes concurrently.

### Named rollback: `org-id-expand-rollback`

1. Take a dump first: `pg_dump --format=custom --file org-id-before-00019.dump "$DATABASE_URL"`.
2. Roll back `00020`: `go -C apps/api run ./cmd/migrate down`.
3. Roll back `00019`: `go -C apps/api run ./cmd/migrate down`.
4. Deploy the previous image. It does not read `org_id`.
5. If either down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" org-id-before-00019.dump`.

Both down steps only drop what the expand step added. Rows are unchanged, and
the dump is the recovery point if anything else goes wrong.

## 00021 authorization roles (expand step)

`00021_authorization_roles.sql` implements ADR-045 D5-D6: permissions stay in
code, roles and assignments become organization-scoped data.

| Table | Purpose |
| --- | --- |
| `identity.roles` | Role definitions per organization, with a `system` flag |
| `identity.role_permissions` | Permissions each role grants |
| `identity.role_assignments` | `(org, subject, role, scope)` grants; an empty scope type is organization-wide |

The migration copies every `identity.fryto_user_roles` row (`identity.user_roles` since 00036) into
`identity.role_assignments` with an organization-wide scope (`scope_type = ''`,
`scope_id = ''`) and keeps `fryto_user_roles` until the contract migration. The
role-administration API and `cmd/assign-role` write both tables so the previous
binary keeps working.

System roles are not SQL literals. `identity.SyncSystemRoles` reads the four
definitions from `permissions.go`, validates them against the catalog and
upserts `identity.roles` and `identity.role_permissions` for every organization
that already owns an identity row plus `DEFAULT_ORG_ID`. It is idempotent and is
called by `cmd/migrate` after `Up` and by every process that owns the identity
store after `EnsureCurrent`.

### 00022 role assignment scopes

`00022_role_assignment_scopes.sql` adds
`identity.role_assignments (org_id, subject, scope_type, scope_id)` so the
authorizer can list a subject's scoped grants once per request. The unique key
already carries the same columns for writes. The index is `CREATE INDEX
CONCURRENTLY` under `lock_timeout`/`statement_timeout`, so the migration runs
without a transaction; Down drops it concurrently. It changes no rows.

### Named rollback: `authorization-scopes-rollback`

1. Take a dump first: `pg_dump --format=custom --file authorization-before-00021.dump "$DATABASE_URL"`.
2. Roll back five times so `00026` (audit), `00025` (assignment ids), `00024` (provisioning), `00023` (entitlements) and `00022` (the scope index) are removed: `go -C apps/api run ./cmd/migrate down` five times.
3. Deploy the previous image. It does not read the scope index.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" authorization-before-00021.dump`.

### Named rollback: `authorization-roles-rollback`

1. Take a dump first: `pg_dump --format=custom --file authorization-before-00021.dump "$DATABASE_URL"`.
2. Roll back six times so `00026`, `00025`, `00024`, `00023`, `00022` and `00021` are removed: `go -C apps/api run ./cmd/migrate down` six times.
3. Deploy the previous image. It reads and writes `identity.fryto_user_roles`
   (`identity.user_roles` after 00036) only, and the copy did not change that table.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" authorization-before-00021.dump`.

The down step drops only the three tables added by this migration. The legacy
assignments remain in `identity.fryto_user_roles` (`identity.user_roles` after 00036).

## 00023 entitlements

`00023_entitlements.sql` implements ADR-045 D8. It creates schema `entitlements`
and one table:

| Table | Purpose |
| --- | --- |
| `entitlements.org_modules` | One row per `(org_id, module)` with `enabled`, an optional `valid_until` and `updated_at` |

The table is tenant-owned: `org_id` is part of the primary key and every query
filters by it. The module names are `inventory` and `finance`; expenses are the
first finance feature. The migration enables both modules for every
organization that already owns identity data, plus the organization in
`falak.default_org_id` (`fryto.default_org_id` before the rename), and leaves an operator's existing choice alone on a
re-run.

`cmd/entitlements` is the operator switch and is deliberately not an HTTP route:

```bash
cd apps/api
go run ./cmd/entitlements enable  --org <uuid> --module inventory
go run ./cmd/entitlements disable --org <uuid> --module finance
go run ./cmd/entitlements list    [--org <uuid>] [--module inventory|finance]
go run ./cmd/entitlements plan list
go run ./cmd/entitlements subscription set --org <uuid> --plan pilot --reason "..."
```

`enable` is idempotent and clears `valid_until`; an unknown module name fails
and lists the valid modules. It also refuses a module the organization's plan
does not allow. `list` prints one row per `(org, module)`, including
`valid_until`. The plan and subscription subcommands are documented in
[`modules/entitlements.md`](modules/entitlements.md).

`internal/modules/entitlements` checks the module on every inventory and
expenses route before the permission check. A disabled or expired module
answers `403 {"error":"module_not_enabled","module":"…"}`. `/auth/session`
returns the enabled module names in `modules` so the web app can hide menus.

### Named rollback: `entitlements-rollback`

1. Take a dump first: `pg_dump --format=custom --file entitlements-before-00023.dump "$DATABASE_URL"`.
2. Roll back four times so `00026`, `00025` and `00024` are removed first, then `00023` itself: `go -C apps/api run ./cmd/migrate down` four times.
3. Deploy the previous image. It does not read the entitlements table.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" entitlements-before-00023.dump`.

The down step drops only the table added by this migration.

## 00024 provisioning

`00024_provisioning.sql` implements ADR-045 D11. It creates schema
`provisioning` and one table:

| Table | Purpose |
| --- | --- |
| `provisioning.orgs` | One row per organization that has been seeded with its system roles and default entitlements |

The table is tenant-owned: `org_id` is the primary key and every query filters by
it. `source` is `migration` for the seed and `auth.org.created` when a lifecycle
event wrote the row. The migration seeds every organization that already owns
identity data, plus the organization in `falak.default_org_id`, matching the
entitlements seed. An existing row is left alone on a re-run.

Until the row exists, every protected route for that organization answers
`403 {"error":"org_not_provisioned"}`. `cmd/all` and `cmd/identity` consume
`auth.org.created` through `orbit-kit/messagebus` and write the row with the
system roles, the `DEFAULT_PLAN` subscription and the `DEFAULT_MODULES` entitlements in one transaction. See
[`docs/modules/provisioning.md`](modules/provisioning.md).

### Named rollback: `provisioning-rollback`

1. Take a dump first: `pg_dump --format=custom --file provisioning-before-00024.dump "$DATABASE_URL"`.
2. Roll back three times so `00026` and `00025` are removed first, then `00024` itself: `go -C apps/api run ./cmd/migrate down` three times.
3. Deploy the previous image. It does not read the provisioning table and does
   not consume the lifecycle events, so an organization created in the meantime
   stays unprovisioned until this release is restored.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" provisioning-before-00024.dump`.

The down step drops only the table and the schema added by this migration. It
does not delete identity roles, role assignments or entitlements written after
the row was created.

## 00025 role assignment ids

`00025_role_assignment_ids.sql` adds an `id uuid` to
`identity.role_assignments`, backfills existing rows with `gen_random_uuid()`,
makes it `NOT NULL` with that default, and adds the unique index
`role_assignments_id_idx`. It also adds
`role_assignments_role_scope_idx (org_id, role_key, scope_type)` for the
`role_in_use` and last-holder guards. The migration runs without a transaction
because the indexes are created `CONCURRENTLY`; it changes no assignment rows
beyond the new id. The IAM API addresses `DELETE /api/v1/iam/assignments/{id}`
by this id.

### Named rollback: `role-assignment-ids-rollback`

1. Take a dump first: `pg_dump --format=custom --file role-assignment-ids-before-00025.dump "$DATABASE_URL"`.
2. Roll back three times so `00027` (branding), `00026` (audit) and `00025` are removed: `go -C apps/api run ./cmd/migrate down` three times.
3. Deploy the previous image. It does not read the assignment id column.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" role-assignment-ids-before-00025.dump`.

The down step drops both indexes and the `id` column.

## 00026 IAM audit

`00026_iam_audit.sql` implements ADR-045 D9: every access change is recorded
with its actor, organization, before and after value in
`identity.iam_audit`.

| Column | Meaning |
| --- | --- |
| `id` | Audit row id; the keyset tie-breaker with `created_at` |
| `org_id` | Organization that owns the change |
| `actor_subject` | Verified subject, `system:auth-event`, or `operator:<unix user>` |
| `action` | Stable action name (`role.created`, `assignment.granted`, …) |
| `target_type`, `target_id` | Changed object, for example `role`/`cashier` |
| `before`, `after` | JSON snapshots; null on create and delete respectively |
| `created_at` | Append time |

The table is append-only. This repository's compose and deploy shapes connect
with one `DATABASE_URL`, which is the database owner, so a table privilege grant
to a separate application role is not expressible here. The migration therefore
enforces append-only with `identity.iam_audit_append_only`, a trigger that
raises on every `UPDATE` and `DELETE` (the same shape as the expense-payment
ledger). A deployment that introduces a non-owner application role should grant
that role `INSERT` and `SELECT` only; do not grant `UPDATE` or `DELETE`.

Indexes cover `(org_id, created_at DESC, id DESC)` for the list and the action,
actor and target filters.

### Named rollback: `iam-audit-rollback`

1. Take a dump first: `pg_dump --format=custom --file iam-audit-before-00026.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. It does not read the audit table.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" iam-audit-before-00026.dump`.

The down step drops only the trigger, the trigger function and the table added
by this migration.

## 00027 branding

`00027_branding.sql` creates schema `branding` and its single table
`branding.org_branding`, keyed by `org_id`. The table stores only normalized
inputs and object keys: display name, primary/accent colors, the derived
primary foreground, and the logo/icon keys. Colors are constrained to
`#RRGGBB`; display names are limited to 60 characters. Branding is not a
module entitlement, so the migration seeds no rows and changes no existing
organization. Images are objects under `<org_id>/branding/logo` and
`<org_id>/branding/icon`; the table stores their keys only.

### Named rollback: `branding-rollback`

1. Take a dump first: `pg_dump --format=custom --file branding-before-00027.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. It does not know the `branding` schema.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" branding-before-00027.dump`.

The down step drops the table and then the now-empty `branding` schema. Object
keys under the organization prefix are not deleted by the migration; restore or
remove them under the environment's object-storage recovery plan.

## 00028 org_id contract

`00028_org_id_contract.sql` is the contract step. It turns every tenant-owned
`org_id` from nullable to `NOT NULL`, guarded by a loop that names the first
table that still has a NULL instead of letting `SET NOT NULL` fail with a
generic message. No rows are backfilled here; `00019` did that.

The keys that identify a row inside a tenant now include `org_id`:

| Table | Key |
| --- | --- |
| `identity.fryto_access_subjects` (`identity.access_subjects` after 00036) | `PRIMARY KEY (org_id, subject_id)` |
| `identity.fryto_user_roles` (`identity.user_roles` after 00036) | `PRIMARY KEY (org_id, subject_id, role)` |
| `inventory.categories` | `(org_id, slug)`, `(org_id, name_fa)`, `(org_id, name_en)`, `(org_id, id)` |
| `inventory.locations` | `(org_id, code)`, `(org_id, name_fa)`, `(org_id, name_en)`, `(org_id, id)` |
| `inventory.items` | `(org_id, sku)`, `(org_id, name_fa)`, `(org_id, name_en)`, `(org_id, id)` |
| `inventory.item_location_settings` | `(org_id, item_id, location_id)`, `(org_id, id)` |
| `inventory.inventory_movement_batches` | `(org_id, request_id)`, `(org_id, id)` |
| `inventory.reasons` | `(org_id, slug)` |
| `expenses.expense_categories` | `(org_id, slug)`, `(org_id, name_fa)`, `(org_id, name_en)`, `(org_id, id)` |
| `expenses.expenses` | `(org_id, object_key)`, `(org_id, id)` |
| `expenses.expense_payments` | `(org_id, idempotency_key)`, `(org_id, id)` |
| `expenses.exchange_rates` | `(org_id, base_currency, quote_currency, effective_at)` |

Foreign keys between tenant tables include `org_id`, so a child cannot point at
another organization's parent: category parent, location parent, item category,
item-location settings, stock movements (item, location, batch), expense
category and payment expense. The stores' `ON CONFLICT` targets match the new
keys, including `(org_id, subject_id)`, `(org_id, subject_id, role)`,
`(org_id, idempotency_key)`, `(org_id, request_id)` and
`(org_id, item_id, location_id)`.

### Narrow cross-organization reads

Three paths legitimately read across organizations: role synchronisation
(`identity.list_authorization_orgs`), `cmd/entitlements list` without `--org`
(`entitlements.list_module_entitlements`), and the public item-logo route,
which has no session and must name the organization that owns an image slug
(`inventory.item_logo_org`). They are `SECURITY DEFINER` functions that expose
only those columns or the owning organization. The migration role owns them and
must be a superuser or have `BYPASSRLS`; `SET row_security = off` makes the
function fail loudly if it is not. The application role is never granted
`BYPASSRLS`.

Migrations run as the database owner; the API connects as `falak` (the role
named by `APP_DB_ROLE`) through `DATABASE_URL`. The three `SECURITY DEFINER` functions above are owned by the
migration role, so that role must be a superuser or have `BYPASSRLS` for their
`SET row_security = off` to work. The
contract migration runs DDL only; the `00019` backfill ran before any policy
existed. Seeds and background jobs (`cmd/seed`, `cmd/assign-role`,
`cmd/entitlements`, `cmd/branding`, the provisioning consumer and the role sync)
use `database.BeginTx`, which sets `app.org_id` with `SET LOCAL` for every
statement in the transaction. Ordinary reads outside an explicit transaction are
covered by the connection wrapper in `internal/platform/database`, which sets the
request's organization on the session before the query and clears it when the
context has none.

`TENANCY_FALLBACK` is `off` by default in the application, in every compose
file and in the demo. W01 sends the selected organization and every access token
carries an `org` claim, so a token without one is refused with
`403 org_required` instead of silently reading `DEFAULT_ORG_ID`.

There is no built-in default organization. `DEFAULT_ORG_ID` is unset by
default and the API treats unset as "no fallback". It is required only by
`cmd/migrate` while the 00019 backfill is pending, by `cmd/seed`,
`cmd/assign-role` and `cmd/item-logos`, and by the explicit
`TENANCY_FALLBACK=on` escape hatch, which is meant to be temporary:
`TENANCY_FALLBACK=on` without `DEFAULT_ORG_ID` fails at start-up.

## 00029 row-level security

`00029_org_id_rls.sql` enables and forces row-level security on every
tenant-owned table and creates one `tenant_isolation` policy per table:

```sql
USING (org_id = current_setting('app.org_id')::uuid)
WITH CHECK (org_id = current_setting('app.org_id')::uuid)
```

`current_setting` is called without `missing_ok`, so a statement without the
setting fails instead of quietly returning nothing. `FORCE ROW LEVEL SECURITY`
makes the policy apply to the table owner too. The application role does not
get `BYPASSRLS`; the three maintenance functions above are the only cross-tenant
read path.

### Named rollback: `org-id-contract-rollback`

1. Take a dump first: `pg_dump --format=custom --file org-id-contract-before-00028.dump "$DATABASE_URL"`.
2. Roll back `00030` first (drops the application grants): `go -C apps/api run ./cmd/migrate down`.
3. Roll back `00029` (policies and forced RLS): `go -C apps/api run ./cmd/migrate down`.
4. Roll back `00028` (contract keys and `NOT NULL`): `go -C apps/api run ./cmd/migrate down`.
5. Deploy the previous image. It reads the nullable `org_id` and the old global keys.
6. If any down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" org-id-contract-before-00028.dump`.

The down steps restore the expand-step shape: `org_id` is nullable again on the
tables `00019` changed, the old global unique keys and primary keys return, the
policies are dropped and the three maintenance functions are removed. Tables
added after `00019` keep the `NOT NULL` they were created with. A rollback
fails if two organizations now share a business key or one subject holds access
in two organizations; merge or remove those rows first, or restore the dump.

Rolling back `00030` only drops the grants; it does not move table ownership.
A rollback to the pre-A7 shape, where the application role (`fryto_ops` before the Falak rename) was the database owner and
owned every table, therefore also needs the database recreated with the
application role owning it, or the dump restored.

## 00030 application grants

`00030_grants.sql` splits the migration role from the application role
(ADR-045 D4). The API connects as `falak` through `DATABASE_URL`. `falak`
(`fryto_ops` before the Falak rename) is a login-only role: not the owner, not a
superuser and no `BYPASSRLS`, and after this change it owns no table. Without
ownership it has no implicit privilege, so these grants are the only reason it
can read or write, and the `FORCE ROW LEVEL SECURITY` policies from `00029`
still apply to everything it runs.

In each of `receipts`, `inventory`, `identity`, `entitlements`, `provisioning`
and `branding` the migration grants the application role (`falak` by default):

| Grant | Why |
| --- | --- |
| `USAGE` on the schema | Resolve the schema-qualified names the stores use |
| `SELECT`, `INSERT`, `UPDATE`, `DELETE` on all tables | The application role is the only writer; RLS, not a privilege split, enforces tenancy |
| `USAGE`, `SELECT` on all sequences | Identity columns need the sequence |
| `ALTER DEFAULT PRIVILEGES` for tables and sequences | Future migrations create tables the role can already use without a follow-up grant |

`public` gets no DML. It holds only `goose_db_version`, and the application role
receives exactly two grants there: `USAGE` on schema `public` and `SELECT` on
`public.goose_db_version`. A repeat `migrate up` can therefore read the version
ledger, confirm the schema is current and exit without DDL, while every write on
`public` stays with the owner. Nothing grants `BYPASSRLS`, `SUPERUSER`, schema
`CREATE` or table ownership. `identity.iam_audit` receives the same table grants
as every other table; its append-only trigger, not a missing privilege, still
rejects `UPDATE` and `DELETE`.

The whole block runs inside a `DO` guard that checks `pg_roles`. Integration
tests connect as the owner and do not create `falak`, so the migration is a
no-op there instead of failing.

### Applying a migration on the shared demo host

On the shared demo host the Postgres superuser is reachable only over the unix
socket: `pg_hba.conf` rejects the `postgres` role over TCP on purpose. The
deploy's `migrate` service therefore connects as `falak` using
`DATABASE_URL`, not as the owner. It can read the version ledger and exits
without DDL when the schema is already current, but it cannot apply a migration
that changes the schema; that needs the owner role. A release that adds
migrations is applied by an operator first:

1. Take a dump:
   `pg_dump --format=custom --file <release>-before-<migration>.dump "$DATABASE_URL"`.
2. Copy the release's `falak-migrate` binary into the Postgres container and run it
   over the unix socket as `postgres`, the only role the socket admits:

   ```bash
   docker cp falak-migrate manova-postgres:/tmp/falak-migrate
   docker exec -e DATABASE_URL='postgres://postgres@/falak?host=/var/run/postgresql' \
     manova-postgres /tmp/falak-migrate up
   docker exec manova-postgres rm /tmp/falak-migrate
   ```

3. Deploy normally. The compose `migrate` service runs as `falak`, finds the
   schema current and exits.

A release that adds migrations and is deployed **before** this operator step
fails the compose `migrate` service with a permission error, and the demo gate
rolls the release back. That is intentional and loud, not silent drift between
the version ledger and the schema.

### Named rollback: `application-grants-rollback`

1. Take a dump first: `pg_dump --format=custom --file application-grants-before-00030.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. That binary expects the owner role it connects as
   to own the tables, which this migration does not restore; recreate ownership
   or restore the dump first.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" application-grants-before-00030.dump`.

The down step revokes the default privileges, the sequence and table grants and
the schema usage for the same six schemas, plus `SELECT` on
`public.goose_db_version` and `USAGE` on `public`, under the same role guard.

## 00031 owner role

`00031_owner_role.sql` adds the `owner` value to the
`identity.fryto_user_roles` role check (`identity.user_roles` after 00036) and seeds one owner per existing
organization. Role definitions and permissions stay in code: `permissions.go`
now defines owner as admin plus `users.admins.manage`, and the normal
`SyncSystemRoles` step after `migrate up` writes it into
`identity.roles`/`identity.role_permissions` for every organization.

The backfill is a `SECURITY DEFINER` function,
`identity.backfill_owner_roles()`, because migrations run under forced
row-level security and must write across organizations. It is idempotent: an
existing owner is kept and mirrored into both tables, so re-running it never
creates a second owner. Its deterministic rule is:

1. the earliest-created user holding `admin` in the organization (the earliest
   of the legacy assignment time and the scoped assignment time) becomes owner;
2. otherwise the earliest access subject becomes owner. Falak does not store the
   Orbit organization creator, so the first sign-in is the deterministic
   creator fallback;
3. otherwise no owner row is created and the organization stays unmanaged.

The function writes both `identity.role_assignments` and the legacy
`identity.fryto_user_roles` row (`identity.user_roles` after 00036), with actor `migration`, so the previous binary
and the legacy evaluator see the same owner. It is revoked from `PUBLIC`; only
the migration owner can call it. The migration itself calls it once, after the
check constraint change.

### Named rollback: `owner-role-rollback`

1. Take a dump first: `pg_dump --format=custom --file owner-role-before-00031.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`.
3. Deploy the previous image. It does not know the owner role and ignores the
   remaining owner rows.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" owner-role-before-00031.dump`.

The down step drops the maintenance function and restores the old role check as
`NOT VALID`, so a backfilled owner row does not block the rollback. It leaves
the owner rows in place; remove them before a later rollback that must restore
the old constraint as valid.

## Application role (`APP_DB_ROLE`)

`cmd/migrate` reads `APP_DB_ROLE`, the login role the API connects as. Unset
means `falak`. The value travels as the connection runtime parameter
`falak.app_role` on every connection the command opens, for `up` and for
`down`, the same way `falak.default_org_id` carries `DEFAULT_ORG_ID`; a goose
step that discards a pooled connection keeps the setting.

- `00030`, `00034` and `00035` read `falak.app_role` (an empty setting falls
  back to `falak`) and grant privileges to that role. Each block checks
  `pg_roles` first and skips the role when it does not exist, so a fresh local
  database or an integration test runs without it.
- The API's own connection is `DATABASE_URL`. `APP_DB_ROLE` must name the role
  in that URL; otherwise the API connects as a role with no grants.
- The demo `migrate` service sets `APP_DB_ROLE: "falak"` in
  `deploy/demo/docker-compose.yml`. `DEFAULT_ORG_ID` is set there too;
  `cmd/migrate` sets `falak.default_org_id` from it on every connection, and it
  is required only while `00019` is pending.

## 00036 Falak rename

`00036_falak_rename.sql` finishes the product rename inside the schema. It
drops the old product prefix from two identity tables and from the search
function:

| Before | After |
| --- | --- |
| `identity.fryto_access_subjects` | `identity.access_subjects` |
| `identity.fryto_user_roles` | `identity.user_roles` |
| `public.fryto_norm(text)` | `public.search_norm(text)` |

Constraints and indexes that carry the old prefix are renamed with them:
primary keys, the role check, `fryto_user_roles_role_idx` and the named
`NOT NULL` constraints. PostgreSQL 18 names implicit `NOT NULL` constraints;
older versions have none, so each name is checked first. A `NOT NULL` rename
is best effort and keeps its old name if the server refuses it.

The migration also redefines `identity.list_authorization_orgs()` and
`identity.backfill_owner_roles()` against the new table names. Their bodies are
otherwise the definitions from `00028` and `00031`. Rows, grants, row-level
security policies and index expressions are unchanged: an index refers to the
function by OID, and a rename keeps that OID. `lock_timeout` is 5 s and
`statement_timeout` is 60 s.

### Who must run it

The migration changes tables and functions that the migration role owns. On the
shared demo the two `SECURITY DEFINER` functions were created by the Postgres
superuser `postgres`, so `postgres` must run this step. The application role
`falak` alone fails with `must be owner of function` (or of the table). Run it
over the unix socket with the procedure in
[Applying a migration on the shared demo host](#applying-a-migration-on-the-shared-demo-host),
as `postgres`.

Order matters. The new binaries read the new names and the previous binaries
read the old ones. Apply `00036` before the release is deployed. A release
deployed before the step fails its `migrate` service with a permission error,
and the demo gate rolls it back. After `00036` is applied, the previous image
no longer works until the down step below is run.

### Named rollback: `falak-rename-rollback`

1. Take a dump as the owner: `pg_dump --format=custom --file falak-rename-before-00036.dump "$DATABASE_URL"`.
2. Roll back exactly one migration, run as the same owner (`postgres` on the demo): the release's `falak-migrate down`.
3. Deploy the previous image. The down step restores the old names, which that image reads.
4. If the down step fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" falak-rename-before-00036.dump`.

The down step first renames the constraints and indexes back, then the two
tables and `search_norm`, and then restores the `00028` and `00031` function
bodies. It drops nothing and does not touch rows.

## 00037 runtime role grants

`00037_runtime_role_grants.sql` re-applies every runtime grant for the
application role named by `falak.app_role`: `USAGE` on the schemas `receipts`,
`inventory`, `identity`, `entitlements`, `provisioning`, `branding`, `metering`
and `people`, `SELECT`, `INSERT`, `UPDATE`, `DELETE` on their tables and
`USAGE, SELECT` on their sequences, with the matching default privileges. It
also grants the runtime role what 00032 left out: `public.outbox_events`, its
`outbox_events_id_seq` sequence, and read access to `goose_db_version`. The
grants are idempotent, so one `migrate up` with `APP_DB_ROLE` set to a new
runtime role leaves that role complete. The migration must run with
`APP_DB_ROLE` set to the runtime role; without it the grants go to `falak`. The
demo runtime role is `falak_app`, a login role that owns no table, while
migrations keep running as the owner `falak`. Its Down revokes only the outbox
table and sequence grants, because the other grants are also made by 00030,
00034 and 00035, whose own Down steps revoke them.

## 00046 outbox parked rows

`00046_outbox_failed_at.sql` adds a nullable `failed_at timestamptz` to
`public.outbox_events` with no default and no backfill, so the table is not
rewritten. The relay sets it on a row it can never publish: an envelope that
fails `UnmarshalEnvelope`, or a row whose publish failure reaches `MaxAttempts`
(default 20). A parked row keeps its `attempts` and `last_error`, is logged at
error level by id and subject, and is never selected again, so the events behind
it publish. A transient bus failure holds only its own domain (the subject's first
segment) for the rest of the pass: its later rows wait, rows of other domains
publish. On NATS, the relay declares each domain's JetStream stream before its first
publish, so a domain with no consumer, such as `meter`, accepts its events.

Requeueing a parked row is an operator action; nothing does it automatically. After
the cause is fixed, clear the marker for one subject with
`UPDATE public.outbox_events SET failed_at = NULL WHERE failed_at IS NOT NULL AND subject LIKE 'meter.%';`.
`attempts` stays at the cap, so one more failure parks the row again at once; reset it
with `attempts = 0` in the same statement if a fresh budget is wanted. Requeued rows
publish after newer rows of their domain, which is safe while the consumer is
idempotent on the envelope id. The runtime role needs no new grant, because 00037
grants the table, not single columns. The Down drops the column, which discards the parked markers; run it only
after the parked rows have been inspected or removed. Someone must watch for
parked rows, so a count of `failed_at IS NOT NULL` belongs in the health or
metrics output as a follow-up. Squawk lints this file in CI; it was not run
locally.

## 00038 drop legacy user roles

`00038_drop_legacy_user_roles.sql` is the ADR-045 contract step for 00021. The
expand step copied every legacy `identity.user_roles` row into the scoped
`identity.role_assignments` table, and since falak#168 no Go code reads or writes
the legacy table. Only two `SECURITY DEFINER` functions still named it, so this
migration does three things in order:

1. It redefines `identity.list_authorization_orgs()` to take organizations from
   `identity.access_subjects` and `identity.role_assignments`. The body and
   attributes are otherwise those of 00036. The function is re-granted
   `EXECUTE` to `PUBLIC` as in 00028. The API calls it at every start, so an
   organization that exists only as a scoped role assignment is still found.
2. It drops `identity.backfill_owner_roles()`. Migration 00031 ran it once and
   nothing calls it now.
3. It drops `identity.user_roles`.

Down restores the 00037 state. It recreates the table with the 00036 names of
its primary key and role check, backfills one row per subject and system role
held at any scope in `identity.role_assignments` (the shape the binaries before
falak#168 wrote and read; custom roles never had a legacy row),
enables and forces the `tenant_isolation` row-level policy from 00029, and
gives the table the owner of `identity.role_assignments` and the runtime role
the grant 00037 gives. It then restores both functions with their 00036 bodies.
It does not run the backfill. The rows are restored with `assigned_by` set to
`migration-00038-down`, so they are distinguishable from the original rows.

On an existing database the two functions are owned by `postgres`, so this
migration must be applied by `postgres` (the migrate binary over the local
socket, as for 00036); the application role `falak` fails with `must be owner
of function`. Deploy the release that stopped using the table first, then apply
the step as `postgres` before a deploy runs migrate as the owner role.

`internal/platform/migrations/drop_legacy_user_roles_integration_test.go`
builds a database at revision 37 with an organization that exists only as a
scoped role assignment and a custom role, applies Up and checks the table and
the backfill function are gone and both organizations are listed, applies Down
and checks the table, policy, restored row and both functions, and applies Up
again.

### Named rollback: `drop-legacy-user-roles-rollback`

1. Take a dump as the owner: `pg_dump --format=custom --file drop-legacy-user-roles-before-00038.dump "$DATABASE_URL"`.
2. Roll back exactly one migration as `postgres` on the demo: the release's `falak-migrate down`.
3. Deploy the previous image only if it still reads the legacy table; the down step has rebuilt it from the scoped table.
4. If the down step fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" drop-legacy-user-roles-before-00038.dump`.

Up drops the legacy rows. Until falak#168 every write went to both tables;
since then only `identity.role_assignments` is written, so it holds every
assignment. Down rebuilds the system-role rows from the scoped table with a
new `assigned_by` and the earliest scoped `created_at`, so the dump is the only
exact copy of the legacy table as it stood before 00038.

## 00051 accounts and providers

`00051_accounts_providers.sql` renames the expense payer and receiver in the
finance module. A payer (a bank account) becomes an account, and a receiver
becomes a provider.

| Before | After |
| --- | --- |
| `expenses.bank_accounts` | `expenses.accounts` |
| `expenses.receivers` | `expenses.providers` |
| `expenses.expenses.payer_account_id` | `expenses.expenses.account_id` |
| `expenses.expenses.receiver_id` | `expenses.expenses.provider_id` |
| `bank_accounts_pkey`, `bank_accounts_org_id_id_key`, `bank_accounts_org_active_holder_idx` | `accounts_pkey`, `accounts_org_id_id_key`, `accounts_org_active_holder_idx` |
| `receivers_pkey`, `receivers_org_id_id_key`, `receivers_org_active_name_idx` | `providers_pkey`, `providers_org_id_id_key`, `providers_org_active_name_idx` |
| `expenses_org_payer_account_fkey`, `expenses_org_receiver_fkey` | `expenses_org_account_fkey`, `expenses_org_provider_fkey` |
| `expenses_payer_account_id_idx`, `expenses_receiver_id_idx` | `expenses_account_id_idx`, `expenses_provider_id_idx` |

Constraint names are renamed before index names, and the rename covers the
generated `NOT NULL` and `CHECK` names on the renamed tables. Rows, grants and
the `tenant_isolation` policy follow the table rename, so nothing is copied.

`expenses.expense_revisions` is rewritten, not appended. Each snapshot key
`payer_account_id` and `receiver_id` becomes `account_id` and `provider_id`, and
each change entry whose `field` is one of those names is renamed the same way.
The table is append-only for the runtime role. The migration runs as the owner
and lifts `FORCE ROW LEVEL SECURITY` for that one statement, as 00044 does, then
applies it again before the migration ends. The Down rewrites the keys back and
restores the 00043 and 00044 names.

Stored audit rows (`identity.iam_audit`, `metering.processed_events`,
`outbox_events`) keep their historic names.

Up and Down both run in one goose transaction each. A round trip with a revision
that names both references is checked by
`TestAccountProviderRenameRoundTripKeepsRevisionKeys`.

## 00056 member contacts

`00056_member_contacts.sql` adds two nullable columns, `phone` and `email`, to
`identity.access_subjects`. The accept path of an invitation stores the phone or
email the invitation carried on the accepted subject, and the member list returns
them. Nothing is backfilled, so every existing row keeps null. The columns need no
grant and no policy change: the table already has forced row-level security and
the runtime role's table grants.

### Named rollback: `member-contacts-rollback`

1. Take a dump first: `pg_dump --format=custom --file member-contacts-before-00056.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It drops the two columns and the contacts stored in them.
3. Deploy the previous image. Its member list does not read the columns.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" member-contacts-before-00056.dump`.

## 00057 finance permission keys

`00057_finance_permission_keys.sql` rewrites stored `expenses.*` permission keys in
`identity.role_permissions` to their canonical `finance.*` keys (`finance.entries.read`,
`finance.entries.write`, `finance.entries.export`, `finance.payments.record`,
`finance.categories.manage`, `finance.history.read`, `finance.history.restore`).
Because `identity.role_permissions` enforces `FORCE ROW LEVEL SECURITY`, the migration
runs as the table owner and temporarily lifts `FORCE ROW LEVEL SECURITY` for the
cross-tenant update before restoring it in the same transaction. Duplicate rows where
both the legacy and canonical keys exist are removed before updating.

### Named rollback: `finance-permission-keys-rollback`

1. Take a dump first: `pg_dump --format=custom --file finance-permissions-before-00057.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It maps the seven `finance.*` permission keys in `identity.role_permissions` back to `expenses.*`.
3. Deploy the previous image (note that the current release accepts both `expenses.*` and `finance.*` aliases during the one-release transition).
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" finance-permissions-before-00057.dump`.

## 00058 structure sites

`00058_structure_sites.sql` creates schema `structure` and table `structure.sites`
(`id`, `org_id`, `name`, `type` checked against `branch`, `production`, `warehouse`,
`office`, `virtual`, `active`, timestamps) with forced tenant RLS and runtime role grants.
It seeds one active `«مرکز اصلی»` (`branch`) site for every existing organization, adds
`site_id uuid NOT NULL` to `inventory.locations` with a composite foreign key
`(org_id, site_id) REFERENCES structure.sites (org_id, id)`, and backfills every
existing location to its organization's initial site under temporary `NO FORCE ROW LEVEL SECURITY`
before restoring forced RLS in the same transaction.

### Named rollback: `structure-sites-rollback`

1. Take a dump first: `pg_dump --format=custom --file structure-sites-before-00058.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It drops `inventory.locations.site_id` (and its FK/index) and drops `structure.sites` and schema `structure`.
3. Deploy the previous image. Its location queries do not read `site_id` or `structure.sites`.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" structure-sites-before-00058.dump`.

## 00063 parties

`00063_parties.sql` creates schema `parties` (`parties`, `party_roles`,
`party_payment_details` with immutability trigger, `engagements`, `party_revisions`
with append-only trigger), `identity.invite_parties`, and `people.employee_parties`,
all under forced tenant RLS (`app.org_id`) and runtime role grants.
It temporarily lifts forced RLS on `expenses.providers`, `expenses.accounts`, and
`people.org_state` (within the single transaction, restoring `FORCE ROW LEVEL SECURITY`
before commit) to backfill existing suppliers (preserving `expenses.providers.id` with
role `supplier`), one party per distinct `expenses.accounts.holder_name` per org,
and People document employees (with `staff` role and engagement). `expenses.providers`
and `expenses.accounts` remain untouched for backwards compatibility, and no `user_subject`
is inferred by matching phone or email.

### Named rollback: `parties-rollback`

1. Take a dump first: `pg_dump --format=custom --file parties-before-00063.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It drops `people.employee_parties`, `identity.invite_parties`, the five `parties.*` tables, trigger functions, and schema `parties`.
3. Deploy the previous image. Its handlers do not read `parties.*`, `identity.invite_parties`, or `people.employee_parties`.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" parties-before-00063.dump`.

## 00090 people employees as parties

`00090_people_employee_parties.sql` is a data-only backfill. For every employee in
`people.org_state` without a `people.employee_parties` row it creates one staff party, one
`full_time` engagement and the link. An account subject joins the party that already holds it;
a subject held by a party linked to another employee is left off the new party and reported as
a NOTICE.
A new party with a subject stays active even when the employee is inactive; only the staff
engagement follows the employee's active flag. Re-running it creates nothing, because linked employees are skipped.

It lifts FORCE RLS on `people.org_state` for the cross-tenant read and sets `app.org_id` for each
organization's writes. It restores FORCE before commit.

`internal/platform/migrations/owner_rls_integration_test.go` runs it as the non-superuser owner
over employees in two organizations, and checks that a second run changes nothing.

### Named rollback: `people-employee-parties-rollback`

Nothing to undo: `Down` is a no-op. The parties it created stay in the directory. The previous
build does not read `people.employee_parties`, so a deployment rollback needs no data step.

## 00091 bill-first receive

`00091_bill_first_receive.sql` adds the tables that the bill-first purchase
flow writes (manovaspace/falak#620, ADR-082). It creates no data and backfills
no rows. Every table is tenant-owned and forced under row-level security on
`app.org_id`.

| Table | Purpose |
| --- | --- |
| `inventory.processed_events` | Consumer inbox: the envelope id is written in the same transaction as its effect |
| `expenses.processed_events` | Consumer inbox for finance |
| `inventory.voided_purchase_lines` | Void tombstones, one row per voided bill line; rows are never deleted |
| `inventory.links` | Inventory's side of the purchase link; one receive batch matches one bill line (`relation = 'matches'`) |
| `expenses.receive_allocations` | Finance's side of the purchase: one row per receive allocation on a bill line, with `status` `pending`, `recorded` or `failed` |

The inboxes have primary key `envelope_id`. `inventory.links` and
`expenses.receive_allocations` have unique keys on `(org_id, id)`, and the
allocations also on `(org_id, line_id, allocation_index)` and `(org_id, request_id)`.
`inventory.links` has a partial unique index on the active link
(`unlinked_at IS NULL`). Its batch reference is a composite foreign key to
`inventory.inventory_movement_batches`. `expenses.receive_allocations` has
composite foreign keys to `expenses.expenses` and `expenses.expense_lines`, and
a check that `recorded` rows carry a batch id and received quantity while
`failed` rows carry an error code. The remote id in `inventory.links` is a
plain uuid: no foreign key crosses the module boundary.

The runtime role (`falak.app_role`, default `falak`) gets insert-only access to
the inboxes and the void tombstones, select, insert and update on
`inventory.links`, and select, insert, update and delete on
`expenses.receive_allocations`. The migration skips the grants when the role
does not exist.

Down drops the five tables with `DROP TABLE IF EXISTS`, including all rows they
hold. The `expenses` and `inventory` schemas stay. Run it only before any
purchase has posted receive allocations or links.

## 00092 asset counts

`00092_asset_counts.sql` adds `assets.asset_counts` (one open count per site, enforced by a
partial unique index) and `assets.asset_count_lines` (one line per asset per count, unique on
`org_id, count_id, asset_id`). Both carry composite tenant keys, forced RLS and the runtime
grants of 00089. It creates no discrepancies and changes no asset; closing a count and resolving
its discrepancies is application code.

Down refuses to run while any count row exists. It lifts FORCE RLS on both tables for the owner's
read and restores it afterwards, the same shape as 00089. It works as the non-superuser owner.

## 00093 people payslips

`00093_people_payslips.sql` creates `people.payslips`, `people.payslip_lines` and the
append-only `people.payslip_revisions` (written by the shared Recorder), all under forced
tenant RLS and runtime role grants. It adds `engagements_org_id_id_key` on
`parties.engagements` so a payslip can reference its engagement with a composite key.
There is no backfill: the People document holds no pay records, so nothing is copied.

Guards in the database: a partial unique index allows one live (non-void) payslip per
employee and period; `payslips_guard` freezes the amounts, party, engagement, period and note
once a payslip leaves draft, refuses a return to draft and a void that comes back, and refuses
deleting a non-draft; `payslip_lines_guard` writes lines only while the payslip is a draft;
revisions refuse update and delete.

### Named rollback: `people-payslips-rollback`

1. Take a dump first: `pg_dump --format=custom --file people-payslips-before-00093.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It refuses while
   `people.payslips` has rows, so clear or keep them first; it then drops the three tables, their
   functions, and `engagements_org_id_id_key`.
3. Deploy the previous image. Its handlers do not read `people.payslip*`.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" people-payslips-before-00093.dump`.

## 00094 receive first

`00094_receive_first.sql` lets a receive name a supplier and be left unbilled until a bill
arrives (manovaspace/falak#621, ADR-082). Inventory keeps the supplier and an "invoice later"
flag on each receive batch. Finance projects each receive into an unbilled receipt and links
receipt lines to bill lines. No row is backfilled.

Inventory gets two columns on `inventory.inventory_movement_batches`: `supplier_party_id uuid`
(nullable, no foreign key across the module boundary) and `invoice_later boolean NOT NULL
DEFAULT false`. The check `inventory_movement_batches_invoice_later_check` allows
`invoice_later` only on `action = 'receive'`.

| Table | Purpose |
| --- | --- |
| `expenses.unbilled_receipts` | One receipt per receive batch, keyed on `(org_id, batch_id)`; holds the site, supplier, `received_at` |
| `expenses.unbilled_receipt_lines` | Receipt lines in event order, keyed on `(org_id, batch_id, line_index)`; `quantity > 0`; composite foreign key to the receipt, `ON DELETE RESTRICT` |
| `expenses.voided_receipts` | Void tombstones, keyed on `(org_id, batch_id)`, for a void that arrives before its receive |
| `expenses.receipt_links` | A bill line linked to a receipt: `id` with unique `(org_id, id)`, composite foreign keys to `expenses.expenses` and to the receipt, `created_by` and `unlinked_reason` length checks, and a check that `unlinked_at` and `unlinked_reason` are both set or both null |

`expenses.receipt_links` has a partial unique index on `(org_id, line_id, batch_id)` where
`unlinked_at IS NULL`, so one bill line links to one receipt at most once while active. Two
more indexes cover `(org_id, batch_id)` and `(org_id, expense_id)` for active links. The
`line_id` has no foreign key to `expense_lines`, so a released link keeps its history when a
bill's lines are replaced.

All four finance tables have row-level security enabled and forced, with the
`tenant_isolation` policy on `app.org_id`. The runtime role (`falak.app_role`, default
`falak`) gets select and insert on the receipts, the receipt lines and the tombstones, and
select, insert and update on `expenses.receipt_links`. The migration skips the grants when
the role does not exist.

Down drops `expenses.receipt_links`, `expenses.voided_receipts`,
`expenses.unbilled_receipt_lines` and `expenses.unbilled_receipts` with `DROP TABLE IF
EXISTS`, which deletes every row they hold and has no guard. It then drops the
`invoice_later` check and the `invoice_later` and `supplier_party_id` columns. Run Down only
before any receive-first record or link exists.

## 00097 asset bill lines

`00097_asset_bill_lines.sql` (renumbered from 00095 so it sorts after 00096) adds the tables that turn bill lines into draft assets (falak#624):
`assets.asset_drafts` (one row per unit or group, deterministic ids from `refs.AssetDraftID`),
`assets.links` (acquisition, repair and improvement references to bill lines, with unlink
tombstones), `assets.voided_bill_lines`, `assets.processed_events` (the inbox for the assets
schema) and `assets.code_counters` (server-assigned `AST-NNNN` codes). Each table carries a
composite tenant key, forced RLS and the runtime grants. It adds the asset and bill-line columns
to expenses (`register_as_asset`, `asset_split`, `asset_id`), the `asset_disposal` source type
on drafts, and a unique index that allows one disposal draft per asset. It changes no existing
row.

It applies after `00094_receive_first.sql` and touches none of its tables, so `down` by one step
rolls back only this migration while 00094 stays applied.

Down refuses to run while any draft, link, improvement, asset-line or asset-disposal draft row
exists, or while an event kind added here is in use. It lifts FORCE RLS on the new tables for the
owner's read and restores it afterwards. It works as the non-superuser owner.

## Earlier migrations

New schema changes add a file; they never change what an applied migration
does. The one exception is the Falak rename: 00019, 00023 and 00024 now read
the session setting `falak.default_org_id`, and 00030, 00034 and 00035 take the
application role from `falak.app_role` (default `falak`) instead of the literal
`fryto_ops`. Databases that already ran them are unaffected; a fresh database
runs them through `cmd/migrate`, which sets both settings. Squawk lints only changed migrations in CI, so
a rule added later does not fail an unrelated pull request.

## 00096 people payslip payments

`00096_people_payslip_payments.sql` links a payslip to its salary entry and payment
(`finance_entry_id`, `finance_payment_id`, `money_account_id`, `paid_at`, `finance_source_version`,
`document_draft_hash`). A paid payslip must name its payment, account and instant
(`payslips_paid_state_check`). One entry and one payment per payslip, per organization, are unique
partial indexes; the database also refuses a second posted salary entry for one payslip.
The revision action check allows `paid` and `payment_voided` (a payment reversal returns the
payslip to approved and records the reason).

Rollback: `Down` refuses while paid payslips, or `paid` or `payment_voided` revisions, exist. Take a
dump first, then clear or keep those rows before rolling back.

## 00100 people work logs

`00100_people_work_logs.sql` adds hourly and daily pay (manovaspace/falak#545, money design
section 10.3). It creates `people.engagement_rates`, the rate history of an hourly or daily
engagement (Rial minor units, per hour or per shift, from a date), and `people.work_logs`, one
row per engagement per day (`minutes` or `shifts`, site, party, note). Both are append-only,
under forced tenant RLS and runtime role grants. It adds `engagements_org_id_party_site_key` on
`parties.engagements` so a log can reference its engagement with party and site, and it widens
the `people.payslip_lines` kind check to allow `work`. No row is backfilled: no engagement has a
rate yet, so no existing payslip changes until a rate is set and logs are recorded.

Guards in the database: `engagement_rates_guard` refuses an engagement that is neither hourly nor
daily; `work_logs_guard` refuses a log when no rate is in effect on its date, when its quantity
does not match the engagement type (minutes for hourly, shifts for daily), or when its date falls
outside the engagement dates. Both tables refuse update and delete.

Generation reads these logs: a payslip gets one `work` line per hourly or daily engagement with
logs in the period, and the work total adds to gross and net. Generation stops with 409 when a
log cannot be priced (no rate in effect or out of dates), so no party is paid short.

### Named rollback: `people-work-logs-rollback`

1. Take a dump first: `pg_dump --format=custom --file people-work-logs-before-00100.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It refuses while
   `people.work_logs` or `people.engagement_rates` has rows, and while `people.payslip_lines`
   has `work` lines. Clear or void those first. It then drops the two tables, their functions,
   `engagements_org_id_party_site_key`, and restores the 00093 kind check.
3. Deploy the previous image. Its generation does not read `people.work_logs`.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" people-work-logs-before-00100.dump`.

## Operator notes, 00060 to 00107

One line per migration that needs an operator note or a named rollback. "Down
refuses" means the Down section stops with an error while the named rows exist.
"Lifts FORCE RLS" means the migration runs as the table owner for a short
window. Migrations not listed here have no operator step.

- `00060` finance site scope: lifts FORCE RLS on the referencing tables. No named rollback.
- `00061` void and revision immutability: Down refuses while voided expenses or voided revisions exist.
- `00062` finance categories and natures: Down refuses while category audit rows exist.
- `00063` parties: backfills `expenses.providers` into parties. Named rollback: see `## 00063 parties`.
- `00064` money accounts: Down refuses while account audit rows or non-bank accounts exist.
- `00065` finance entries: backfills `counterparty_party_id` from `provider_id`. Down refuses while non-out entries or entry allocations exist.
- `00066` finance payments: backfills `expenses.expense_payments` into `expenses.payments`, keeping IDs. Down refuses once payments change.
- `00067` finance attachments: backfills single-file columns into `expenses.attachments`. Down refuses once attachments change.
- `00068` valuation snapshot: backfills USD and gold valuation units. Down refuses once valuations are recorded.
- `00069` sales channels: Down refuses while non-seeded channels exist or `sales` rows are in `entitlements.org_modules`.
- `00071` assignment limits: backfills cashier assignments to the 10,000,000 toman limit and lifts FORCE RLS for that backfill. Down has no refusal.
- `00072` discrepancies: lifts FORCE RLS on `structure.sites`. No named rollback.
- `00074` day closes: lifts FORCE RLS on the referenced tables. No named rollback.
- `00075` reconciliations: Down refuses while reconciliation rows or entries with `adjustment_direction` exist.
- `00076` day close cash: lifts FORCE RLS while validating constraints. No named rollback.
- `00082` discrepancy history: lifts FORCE RLS on `discrepancies.discrepancies`. No named rollback.
- `00083` cheques: Down refuses while cheque rows exist. Lifts FORCE RLS.
- `00084` cheque books: Down refuses while cheque book rows exist. Lifts FORCE RLS.
- `00085` cheque payments: Down refuses while cheque-linked payments exist.
- `00086` cheque bounce follow-up: Down refuses while cheque attachments or bounce metadata exist. Lifts FORCE RLS.
- `00087` guarantee cheques: Down refuses while guarantee cheque rows or events exist. Lifts FORCE RLS.
- `00089` assets: Down refuses while `assets` rows exist in `entitlements.org_modules` or `module_requests`.
- `00090` People employee parties: lifts FORCE RLS on `people.org_state` for the cross-tenant read and creates one party per employee. Named rollback: `people-employee-parties-rollback`.
- `00092` asset counts: Down refuses while count rows exist.
- `00093` People payslips: Down refuses while payslip rows exist; dump and clear them first. Named rollback: `people-payslips-rollback`.
- `00096` People payslip payments: Down refuses while paid payslips or paid or reversed revisions exist. Named rollback: see `## 00096 people payslip payments`.
- `00097` asset bill lines: Down refuses while asset drafts, links or the new asset event kinds exist.
- `00098` payable received reduction: Down drops `payable_reduction_minor_units` with no refusal. Dump first.
- `00099` imports: Down refuses while `imports` rows exist in the entitlements tables.
- `00100` People work logs: Down refuses while work logs, rates or `work` lines exist. Named rollback: `people-work-logs-rollback`.
- `00101` sales tip payouts: Down drops the payout tables with no refusal, and payouts are money records. Dump first.
- `00102` People advances: Down refuses while settlements or advance revisions exist.
- `00103` ledger journal: Down refuses while journal rows exist.
- `00104` ledger fiscal periods: Down refuses while period rows or late corrections exist.
- `00105` ledger report source: Down drops `ledger.report_settings`; reports read the entries path again.
- `00106` payable ledger generation: Down drops `payable_ledger_generation` with no refusal. The generation keys of moved bills are lost. Dump first.
- `00107` day close tip-box discrepancy: Down drops `tip_box_discrepancy_id` with no refusal. The tip-box discrepancy IDs are lost. Dump first.


## 00108 role amount limits

`00108_role_amount_limits.sql` (manovaspace/falak#1102) adds `identity.role_amount_limits`, one row
per organization and role, under forced tenant RLS and runtime role grants. It adds
`max_amount_source` (`explicit` or `org_default`) to `identity.role_assignments` and
`identity.invite_roles`. Existing cashier rows that hold `100000000` become `org_default`. Every
other row stays `explicit`. Each organization gets a `cashier` seed row at `100000000`, and the
seed never overwrites an existing row. An inheriting row stores its effective limit in
`max_amount_minor_units`, so a binary from before this migration reads a capped value and not
`NULL` (unlimited).

### Named rollback: `role-amount-limits-rollback`

1. Take a dump first: `pg_dump --format=custom --file role-amount-limits-before-00108.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It drops
   `identity.role_amount_limits` and both `max_amount_source` columns. The organization defaults are
   lost. Inheriting rows keep their snapshot in `max_amount_minor_units`.
3. Deploy the previous image. It reads `max_amount_minor_units` only, so each inheriting row keeps
   the limit that was in effect.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" role-amount-limits-before-00108.dump`.

## 00109 people work log void

`00109_people_work_log_void.sql` (manovaspace/falak#1176) adds `voided_at`, `voided_by_subject` and
`void_reason` to `people.work_logs`, set together by a void. The one-log-per-day key becomes a
partial unique index on live logs (`work_logs_org_engagement_day_live_key`), so a voided day can be
recorded again. The guard trigger allows one update: the void of a live log, which changes only the
three void columns. The runtime role gets `UPDATE` on those three columns only.

### Named rollback: `work-log-void-rollback`

1. Take a dump first: `pg_dump --format=custom --file work-log-void-before-00109.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It refuses while any
   voided log exists, because the void record would be lost. A database with voided logs cannot
   roll back without losing them; dump first and decide with the owner. When it has none, the down
   step restores the table-wide day key and the 00100 guard.
3. If the down step fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" work-log-void-before-00109.dump`.

## 00111 cheque attachment kinds

`00111_cheque_attachment_kinds.sql` (manovaspace/falak#1231) widens `expenses.attachments.kind`
(`attachments_kind_check`) to accept `front_photo`, `back_photo`, and `sayad_screenshot` alongside
`receipt`, `other`, and `non_payment_certificate`.

### Named rollback: `cheque-attachment-kinds-rollback`

1. Take a dump first: `pg_dump --format=custom --file cheque-attachment-kinds-before-00111.dump "$DATABASE_URL"`.
2. Roll back exactly one migration: `go -C apps/api run ./cmd/migrate down`. It refuses while any
   attachment row uses `front_photo`, `back_photo`, or `sayad_screenshot`; when none exist, it
   restores the `00086` check constraint (`receipt`, `other`, `non_payment_certificate`).
3. Deploy the previous image.
4. If the down step or the previous image fails, restore the dump:
   `pg_restore --clean --if-exists --dbname "$DATABASE_URL" cheque-attachment-kinds-before-00111.dump`.
