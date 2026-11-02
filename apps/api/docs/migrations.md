# Migrations, adoption and rollback

The API embeds goose migrations from `internal/platform/migrations` and applies
them through `go run ./cmd/migrate` (`up` by default). The server never mutates
the schema at start-up; it only checks that the applied version is current.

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
not read the S3 settings. A receipts process in split mode additionally reads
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

Item logos are files in object storage (`item-logos/<slug>.svg`), so they own no
table. The item row's `image_slug` stays with `inventory.items`. `cmd/seed`,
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

## Earlier migrations

Revisions 00001 to 00017 are unchanged. New schema changes add a file; they
never edit an applied migration. Squawk lints only changed migrations in CI, so
a rule added later does not fail an unrelated pull request.
