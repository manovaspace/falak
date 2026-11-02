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

## Earlier migrations

Revisions 00001 to 00015 are unchanged. New schema changes add a file; they
never edit an applied migration. Squawk lints only changed migrations in CI, so
a rule added later does not fail an unrelated pull request.
