# Falak

Falak is the operations SaaS platform owned by Manova (inventory, finance, and
tenant operations). Fryto is tenant #1. Receipts, authentication, product roles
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
cd ~/Dev/Manova/clients/fryto/ops
bun install
bun run dev   # http://localhost:16001
```

The web app proxies `/api/v1` to `API_INTERNAL_URL` (default `http://localhost:16000`).
Start the Go API separately with values from `apps/api/.env.example`:

```bash
# DEFAULT_ORG_ID is the Fryto organization id used by the 00019 backfill.
DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f go -C apps/api run ./cmd/migrate
go -C apps/api run ./cmd/all   # or the historical alias ./cmd/server
```

Migrations are explicit. Provision the dedicated `fryto_ops` database first;
the API does not create schema or fall back to memory. See
[`apps/api/docs/README.md`](apps/api/docs/README.md) for module contracts,
roles, upload storage, and export behavior.

### Process modes

`cmd/all` (and its thin alias `cmd/server`) runs every module in one process
through the in-process identity client. This is the demo and every current
deployment. `cmd/receipts` runs only receipts with its own HTTP server and its
own database connection; the receipts tables live in schema `receipts`.
`cmd/identity` runs only identity, its public routes and the internal service
API; the identity tables live in schema `identity`. `cmd/inventory` runs only
inventory and item logos; the inventory tables live in schema `inventory`, and
item logos come from object storage.

```bash
go -C apps/api run ./cmd/receipts
go -C apps/api run ./cmd/identity
go -C apps/api run ./cmd/inventory
```

They read `DATABASE_URL`, `PORT`, `ORBIT_AUTH_GATEWAY_URL`, `ORBIT_JWKS_URL`,
`CORS_ALLOWED_ORIGINS`, `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`,
`S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `RECEIPT_MAX_BYTES`,
`COOKIE_SECURE`, and `DEPLOYMENT_ENVIRONMENT`. `cmd/identity` does not read the
S3 settings and requires `IDENTITY_INTERNAL_TOKEN`; `cmd/inventory` requires the
S3 settings for item logos. A split receipts or inventory process sets
`IDENTITY_MODE=http`, `IDENTITY_URL` and the same token. The split Compose
services are opt-in: `docker compose --profile split up`. The named schema
rollbacks are in [`apps/api/docs/migrations.md`](apps/api/docs/migrations.md).

### Authentication and roles

Orbit Auth handles sign-in. Fryto stores product role assignments and resolves
them on each protected request. Admin (and Developer) manages Fryto assignments;
Supervisor and Staff have narrower product permissions. The role list and grants
are in `apps/api/internal/modules/identity/permissions.go`. Bootstrap the first Admin through
`go -C apps/api run ./cmd/assign-role -subject <orbit-subject> -role admin`.
An Orbit account with no Fryto assignment receives a pending-access screen.

### Receipts

Authorized users can upload PDF/JPEG/PNG receipts, maintain metadata, select a
purchase date/time with Fryto's timezone-aware control built from Manova UI
inputs, and export spreadsheet-safe
UTF-8 CSV for Google Sheets. Amounts are entered in tomans and stored as exact
Rial values. A receipt can also be recorded without a file when only its amount
is known. Every receipt carries an optional due date and tracks money against
an append-only payment ledger: partial payments in cash, card, transfer, cheque,
or other; voids with a reason; and paid, remaining, overdue, and status values
derived on every read. Receipt
metadata is in PostgreSQL; private file objects are in the
Fryto environment's bucket on Manova's shared S3-compatible object storage.
Receipt lists support search, category/date filters, bounded pages, and matching
CSV filters; the export appends the payment columns after its original ones.
Design: [`docs/superpowers/specs/2026-10-29-receipt-payments-design.md`](docs/superpowers/specs/2026-10-29-receipt-payments-design.md).

Demo path: continue → receive → transfer → waste → balances / audit. Manager: **People** + **Data**.

Inventory is server-authoritative. Existing browser-only Inventory mock data is
not imported. People records are stored on the API; a browser copy saved by an older build is imported once and removed.

## Environments

The first hosted environment is **dev**. The web app is served from Vercel:
`fryto.falak.demo.manova.space` is a DNS-only wildcard CNAME (`*.falak.demo`) and deploys through
[`.github/workflows/vercel.yml`](.github/workflows/vercel.yml). The Go API runs
on Manova's shared VPS and is published as `api.falak.demo.manova.space`
behind shared Caddy on Compose port `16000`; the hostname is an existing
endpoint, not a separate server. The legacy hosts `fryto-ops.demo.manova.space`
and `fryto-ops-api.demo.manova.space` redirect permanently. The demo deploy
tarball is API only. Port
`16001` is the local `bun run dev` port. Staging and Fryto production are not
provisioned yet. See [`DEPLOYMENT.md`](DEPLOYMENT.md) for the environment and
routing contract.
