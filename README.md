# Falak

Falak is the operations SaaS platform owned by Manova (inventory, finance, and
tenant operations). Fryto is tenant #1. Expenses, authentication, product roles
and Inventory use the Go API and PostgreSQL. People is a separately subscribed module whose records live on the API.

## Monorepo

| Package | Role |
| --- | --- |
| `@falak/web` | Next.js App Router UI (`apps/web`) — see [Frontend Architecture](docs/FRONTEND_ARCHITECTURE.md) |
| `@falak/core` | Inventory domain rules and typed API client (`packages/core`) |
| `@falak/people` | Employee, payroll, KPI domain (`packages/people`); records stored on the API |
| Go API | Modular Fiber API, PostgreSQL modules, migrations (`apps/api`) |

Uses Bun workspaces for Falak packages and the `@manovaspace/versioning` package. `@manovaspace/ui` and `@manovaspace/tokens` resolve from their published semver releases; Turbopack bundles the remaining workspace packages.

## Quick start (Manova workspace)

```bash
cd ~/Dev/Manova/clients/manova/falak
bun install
bun run dev   # http://localhost:10102
```

The web app proxies `/api/v1` to `API_INTERNAL_URL` (default `http://localhost:10101`).
Start the Go API separately with values from `apps/api/.env.example`:

```bash
# DEFAULT_ORG_ID is the Fryto organization id used by the 00019 backfill.
# APP_DB_ROLE is the login role the API connects as (default falak).
DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f APP_DB_ROLE=falak go -C apps/api run ./cmd/migrate
go -C apps/api run ./cmd/all   # or the historical alias ./cmd/server
```

Migrations are explicit. Provision the dedicated `falak` database and the `falak`
login role first (`APP_DB_ROLE` names the role the API connects as, default `falak`);
the API does not create schema or fall back to memory. Migration `00036` renames
the identity tables and the search function, and must be run by the database owner;
see [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md#00036-falak-rename). See
[`apps/api/docs/README.md`](apps/api/docs/README.md) for module contracts,
roles, upload storage, and export behavior.

### Process modes

`cmd/all` (and its thin alias `cmd/server`) runs every module in one process
through the in-process identity client. The demo runs it on port `10101`
alongside the three split processes below behind Caddy. `cmd/expenses` runs only expenses with its own HTTP server and its
own database connection; the expenses tables live in schema `expenses`.
`cmd/identity` runs only identity, its public routes and the internal service
API; the identity tables live in schema `identity`. `cmd/inventory` runs only
inventory and item logos; the inventory tables live in schema `inventory`, and
item logos come from object storage.

```bash
go -C apps/api run ./cmd/expenses
go -C apps/api run ./cmd/identity
go -C apps/api run ./cmd/inventory
```

They read `DATABASE_URL`, `PORT`, `ORBIT_AUTH_GATEWAY_URL`, `ORBIT_JWKS_URL`,
`CORS_ALLOWED_ORIGINS`, `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`,
`S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `RECEIPT_MAX_BYTES`,
`COOKIE_SECURE`, and `DEPLOYMENT_ENVIRONMENT`. `cmd/identity` does not read the
S3 settings and requires `IDENTITY_INTERNAL_TOKEN`; `cmd/inventory` requires the
S3 settings for item logos. A split expenses or inventory process sets
`IDENTITY_MODE=http`, `IDENTITY_URL` and the same token. The split Compose
services are opt-in: `docker compose --profile split up`. The root `docker-compose.yml`
reads `DATABASE_URL` and the `S3_*` settings from `.env` (see `.env.example`)
and passes them to the API. The named schema
rollbacks are in [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md).

### Authentication and roles

Orbit Auth handles sign-in. Falak stores product role assignments and resolves
them on each protected request. Owner and Admin manage Falak assignments; only an
Owner assigns the Owner and Admin roles. The other roles have narrower product
permissions. The role list and grants are in
`apps/api/internal/modules/identity/permissions.go`, and the full role-by-permission
matrix is in [`docs/product/permissions-visibility.md`](docs/product/permissions-visibility.md). Bootstrap the first Admin through
`go -C apps/api run ./cmd/assign-role -subject <orbit-subject> -role admin`.
An Orbit account with no Falak assignment receives a pending-access screen.

### Expenses

Authorized users can upload PDF/JPEG/PNG expense files, maintain metadata, select a
purchase date/time with Falak's timezone-aware control built from Manova UI
inputs, and export spreadsheet-safe
UTF-8 CSV for Google Sheets. Amounts are entered in tomans and stored as exact
Rial values. An expense can also be recorded without a file when only its amount
is known. Every expense carries an optional due date and tracks money against
an append-only payment ledger: partial payments by one of nine closed methods
(`cash`, `card_on_pos`, `card_to_card`, `bank_transfer`, `cheque`, `online_gateway`,
`marketplace`, `wallet`, `other`; see `apps/api/internal/modules/expenses/payments.go`),
each recorded against a money account; voids with a reason; and paid, remaining, overdue, and status values
derived on every read. Expense
metadata is in PostgreSQL; private file objects are in the
environment's private bucket (`falak-dev` in dev) on Manova's shared S3-compatible object storage.
Expense lists support search, category/date filters, bounded pages, and matching
CSV filters; the export appends the payment columns after its original ones.

Payments are stored in `expenses.payments`. The older `expenses.expense_payments`
table has been frozen and unread since migration `00066`. Money accounts are described
in [`apps/api/docs/modules/expenses.md`](apps/api/docs/modules/expenses.md#money-accounts-and-derived-balances-adr-079-adr-083).

Inventory is server-authoritative. Existing browser-only Inventory mock data is
not imported. People records are stored on the API; a browser copy saved by an older build is not imported.

## Environments

The first hosted environment is **dev**. The web app is served from Vercel:
`fryto.falak.demo.manova.space` is a DNS-only wildcard CNAME (`*.falak.demo`) and deploys through
[`.github/workflows/vercel.yml`](.github/workflows/vercel.yml). The Go API runs
on Manova's shared VPS and is published as `api.falak.demo.manova.space`
behind shared Caddy on Compose port `10101`; the hostname is an existing
endpoint, not a separate server. The demo deploy tarball is API only. Port
`10102` is the local `bun run dev` port. Staging and production are not
provisioned yet. See [`DEPLOYMENT.md`](DEPLOYMENT.md) for the environment and
routing contract.
