# Falak API modules

The API is a modular monolith: one process and one PostgreSQL database, with
module-owned tables, migrations, HTTP routes, validation, and persistence.
`internal/platform` owns only shared process infrastructure. Modules call
other modules through exported application contracts; they do not write into
each other's tables.

| Package | Owns | Must not own |
| --- | --- | --- |
| `platform/config` | Validated environment settings, secret requirements | Domain defaults or database records |
| `platform/database` | PostgreSQL pool and connection lifecycle | Schema changes or domain queries |
| `platform/storage` | Private S3-compatible object storage port/adapter | Expense rules or public object URLs |
| `platform/migrations` | One ordered Goose stream and startup schema check | Demo data or server startup migration execution |
| `modules/identity` | Verified Orbit subject, Falak role assignments, permission map and checks; the in-process client port other modules call | User authentication or Orbit user records |
| `modules/entitlements` | Organization module subscriptions and plan limits (ADR-045) | Billing charges or Orbit org creation |
| `modules/provisioning` | Product-side org admission after Orbit Auth creates the org (ADR-045 D11) | Auth accounts or role grants |
| `modules/tenantentry` | Pre-sign-in tenant host → organization lookup and sign-in branding | Authenticated product APIs |
| `modules/structure` | Sites and business-day cut-off settings (ADR-080) | Money movements or inventory stock |
| `modules/parties` | Party directory and payment details (ADR-081) | Expense entries or payroll documents |
| `modules/inventory` | Catalog, locations, stock thresholds, movement ledger, derived balances; item logos via `itemlogos` | Expense tables or roles |
| `modules/expenses` | Finance schema `expenses`: categories, entries, payments, money accounts, cheques, guarantees, reconciliations, drafts, valuation, attachments, purchase hooks | Inventory tables, identity tables, or auth tokens |
| `modules/discrepancies` | Cross-module mismatch records, tolerance, self-close and inbox API (ADR-084) | Source bill/receive/stock rows |
| `modules/sales` | Sales entitlement: channels, payment-method mappings, per-site day closes | Finance ledger posts or inventory stock |
| `modules/people` | Subscribed People module: payroll/KPI document and payslips | Finance tables (payslip money goes through expenses ports) |
| `modules/assets` | Subscribed assets module: classes, tagged assets, counts, bill-line drafts, disposal proposals | Finance or inventory tables |
| `modules/reports` | Profit/loss, cash and grouped totals from posted finance (and optional day closes) | Mutating finance or sales writes |
| `modules/notifications` | Per-subject in-app notifications and member inbox API | Push/email delivery providers |
| `modules/branding` | Tenant display name, palette, logo and icon in schema `branding` | Module entitlements or inventory records |

Module details: [`docs/modules/`](modules/).

## Local lifecycle

1. Provision a dedicated `falak` database/user on the shared development PostgreSQL cluster. Never reuse a client's production database.
2. In the Orbit Auth checkout, create a local RSA key pair and name the public
   PEM after its key ID:

   ```sh
   mkdir -p secrets
   openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:3072 -out secrets/jwt-private.pem
   mkdir -p secrets/jwt-public-keys
   openssl pkey -in secrets/jwt-private.pem -pubout -out secrets/jwt-public-keys/orbit-dev-1.pem
   chmod 600 secrets/jwt-private.pem
   ```

   Configure Orbit Auth with `JWT_PRIVATE_KEY_FILE`,
   `JWT_ACTIVE_KEY_ID=orbit-dev-1`, and `JWT_PUBLIC_KEYS_DIR`. Mount the
   public-key directory into both Orbit Auth and the gateway; Falak reads the gateway's
   `ORBIT_JWKS_URL`. Keep the private PEM in Orbit Auth's ignored `secrets/`
   directory; it is never copied to verifiers.
3. From `apps/api`, apply schema with
   `DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f go run ./cmd/migrate`
   (the Fryto organization id used by the 00019 backfill).
4. Optionally add inventory sample records with `go run ./cmd/seed`. See
   [dev-data.md](dev-data.md) for what the seed adds and what it leaves out.
5. Bootstrap the first administrator after the Orbit account exists:
   `DEFAULT_ORG_ID=<organization-id> go run ./cmd/assign-role -subject <orbit-subject> -role admin`.
   `cmd/assign-role`, `cmd/seed` and `cmd/item-logos` require `DEFAULT_ORG_ID`;
   no organization is assumed.
6. Start with `go run ./cmd/all` (or the historical alias `go run ./cmd/server`).
   To run expenses, identity or inventory alone, use `go run ./cmd/expenses`,
   `go run ./cmd/identity` and `go run ./cmd/inventory`.

The server never applies migrations or falls back to in-memory persistence.
Back up PostgreSQL and the environment's private S3 bucket as one recovery
unit. Restoring only one can leave expense metadata or file objects unavailable.

## Process modes and environment

| Entrypoint | Modules | Notes |
| --- | --- | --- |
| `cmd/all` | identity, inventory, expenses, item logos, branding | Every module in one process with the in-process identity client. Default. |
| `cmd/server` | same as `cmd/all` | Thin historical alias; existing Dockerfile and docs keep working. |
| `cmd/expenses` | expenses only | Own Fiber server and own database connection. Expenses tables live in schema `expenses`. |
| `cmd/identity` | identity only | Own Fiber server and own database connection. Serves the public identity routes and `/internal/identity/v1`. Identity tables live in schema `identity`. |
| `cmd/inventory` | inventory and item logos | Own Fiber server and own database connection. Inventory tables live in schema `inventory`; item logos come from object storage, so the S3 settings are required. |

They read `DATABASE_URL`, `PORT`, `ORBIT_AUTH_GATEWAY_URL`, `ORBIT_JWKS_URL`,
`CORS_ALLOWED_ORIGINS`, `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`,
`S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `RECEIPT_MAX_BYTES`,
`COOKIE_SECURE`, and `DEPLOYMENT_ENVIRONMENT`. `cmd/expenses` needs the S3
variables because it serves expense files; `cmd/inventory` needs them for item
logos; `cmd/identity` does not read them.
`cmd/identity` requires `IDENTITY_INTERNAL_TOKEN`, the shared bearer token for
its internal API. A split expenses or inventory process sets `IDENTITY_MODE=http`,
`IDENTITY_URL` and the same token; `cmd/all` always uses the in-process
identity strategy. The optional Compose services are under profile `split`.
Schema adoption, the environment contract and the named
`receipts-schema-rollback`, `identity-schema-rollback` and
`inventory-schema-rollback` are in [migrations.md](migrations.md).

### Demo fast sign-in: `DEMO_FAST_LOGIN_ACCOUNTS`

Demo environments only. The optional `DEMO_FAST_LOGIN_ACCOUNTS` variable turns on
`GET /api/v1/auth/demo-accounts`, which lists the configured role names, and
`POST /api/v1/auth/demo-login`, which signs in as a role. The browser sends only
the role name; the identifier and password stay on the server and are forwarded
to Orbit Auth's `/api/v1/auth/login`. The response and refresh cookie are the
same as for `/auth/login`. Unset or blank leaves both routes unregistered (404).

The value is a JSON object keyed by role. Role names match
`^[a-z][a-z0-9-]{1,23}$`; every account needs a non-empty `identifier` and
`password`. Use placeholders in every file, never a real account:

```json
{"owner":{"identifier":"<demo-identifier>","password":"<demo-password>"}}
```

The API refuses to start when the variable is set and `DEPLOYMENT_ENVIRONMENT`
is `production` or `prod`. Config errors never echo the value.

## Authorization contract

Orbit Auth verifies credentials and signs RS256 access tokens with a `kid`.
The gateway publishes public keys at `/.well-known/jwks.json`; Falak fetches
and caches that set using the shared Orbit verifier. Only Orbit Auth holds the
signing private key. Falak resolves current product roles from its database
and calls the shared
`github.com/manovaspace/orbit-auth/authorization` evaluator. Roles are
`developer`, `admin`, `supervisor`, and `staff`; the role list and grants are in
`internal/modules/identity/permissions.go`, summarized in `modules/identity`.
An authenticated subject without an assignment gets 403 on product routes.
Every route declares a permission at registration. Caller headers, submitted
operator fields, and browser role state have no authorization authority.

The Go module pins `github.com/manovaspace/orbit-auth` at the version in `apps/api/go.mod` and
Orbit Observability at its immutable Go proxy pseudo-version. Orbit Auth's
released module metadata pins its Notifications and Observability dependencies;
Falak does not use local source replacements. The API can build from the
`apps/api` directory without a Manova workspace checkout.

## Expenses contract

Expenses use Rial (`IRR`) as the currency and Toman as the input denomination.
`entered_amount` preserves the Toman amount; `amount_minor_units` stores its
exact Rial value. Rates are effective-dated and are not applied until another
currency is enabled. Purchase instants are stored in UTC; the UI displays and
edits them in `Asia/Tehran`.

Files use opaque `expenses/{uuid}` object keys in a private, environment-specific
bucket on Manova's shared S3-compatible object-storage service. Accept only
PDF/JPEG/PNG after content sniffing, with a configurable default 10 MiB size
limit. The API streams authenticated downloads; the bucket is not public. CSV
uses UTF-8, stable headers, UTC timestamps, decimal strings, and formula-safe
text cells. CSV can be imported into Google Sheets; direct Sheets API
integration remains a separate integration decision.
