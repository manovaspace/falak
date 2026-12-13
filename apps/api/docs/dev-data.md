# Development data and test accounts

This page describes the data a Falak development database starts with, what
the explicit seed command adds, what it never adds, and how a developer gets a
signed-in account with a Falak role. It applies to the shared **dev**
environment and to a local database. It does not apply to production.

Last verified against migrations 00001–00068 and `cmd/seed` on 2026-12-01.

## What migrations create

Migrations are the schema. Some of them also insert reference data, which every
database receives on `go run ./cmd/migrate`:

| Table | Rows | Source |
| --- | --- | --- |
| `inventory.categories` | 22 (5 top-level from 00001, the rest from 00005) | `00001_inventory.sql`, `00005_inventory_categories.sql` |
| `inventory.locations` | 4: `REST-MAIN` › `COLD-ROOM` › `FREEZER-1` › `FRZ-1-SHELF-B` | `00001_inventory.sql` |
| `expenses.currencies` | 1: `IRR` | `00003_receipts.sql` |
| `expenses.currency_denominations` | 1: Toman (`IRR`) | `00003_receipts.sql` |
| `expenses.expense_categories` | 6 (`ingredients`, `produce`, `packaging`, `equipment`, `utilities`, `other`) | `00003_receipts.sql` |
| `rates.reference_units` | 2 (`USD`, `GOLD_18K_GRAM`) | `00068_valuation_snapshot.sql` |
| `structure.sites` | 1 (`مرکز اصلی` per existing org) | `00058_structure_sites.sql` |

Migration 00007 creates the access-subject table and backfills it from existing
role rows; `00017` moves both identity tables into schema `identity`. On an
empty database the table stays empty until the API or the bootstrap CLI records
a subject.

## What `cmd/seed` adds

Run from `apps/api`:

```bash
DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f DATABASE_URL=... GOWORK=off go run ./cmd/seed
```

Flags:

- `-date YYYY-MM-DD`: `Asia/Tehran` reference date (defaults to today in `Asia/Tehran` so reports and charts load populated on the current Jalali month and week).
- `-mode full|m1`: `full` (default) seeds all modules (`entitlements`, `branding`, `structure`, `inventory`, `expenses`, `sales`, `assets`, `people`, `discrepancies`, `imports`, `notifications`, `ledger` backfill + previous fiscal month close); `m1` seeds only the legacy M1 `structure` + `inventory` + `expenses` fixture.
- `-upload-attachments`: when set alongside `S3_*` config, uploads minimal valid JPEG/PDF placeholder bytes for the `seed/...` attachment keys.
- `-offset-days N`: shifts the reference date by `N` days relative to `-date` (or today).
- `-profile restaurant|generic`, `-primary-site`, `-secondary-site`, `-reset`: factory-reset tenant data before seeding (`-reset`), or seed with generic/custom site names via `tenantdata.Service`.

In non-production environments (`DEPLOYMENT_ENVIRONMENT` != `production`/`prod`), `owner` and `developer` (or any role with `system.tenant_data.manage`) can reset/seed from `/org/data` (`POST /api/v1/tenant-data/*`). In all environments including production, `developer` staff can manage tenant data from `apps/console` (`POST /api/v1/staff/tenants/:orgID/data/*`), requiring MFA/step-up verification and a reason in production.

`cmd/seed` runs in order: `entitlements` + `branding` (all 6 modules enabled, Fryto palette), `structure.SeedDemoSites` (Qaren `قارن` and Salman `سلمان`), `inventory.PostgresStore.SeedDemoDataAt` (demo catalog with English and Persian names, locations, reasons, stock history), `expenses.SeedDemoExpensesAt` (Fryto corpus anchored to `-date`), `expenses.SeedPreviewFinanceDepth` (opening balances, realistic sales & refund, multi-site split, line-item bill, revision/void history, account reconciliations, cheque books, payment cheques, and guarantee cheques), `sales` (4 channels, payment-method mappings, closed + open day closes, tip payout), `assets` (3 classes, 6 tagged assets, closed asset count with variance), `people` (org state, 4 employees, KPI categories/evaluations, work logs, paid + draft payslips), `discrepancies` (tolerances, unit conversions, open + resolved discrepancies), `imports` (bank statement batch), `notifications`, and `ledger` backfill + previous Jalali fiscal period close.

| Data | Rows (fresh DB) | Notes |
| --- | --- | --- |
| `structure.sites` | 2 total | `قارن` (renames initial `مرکز اصلی` if present) and `سلمان` |
| `inventory.items` | 197 | 18 categories across protein, seafood, dairy, produce, bakery, dry goods, oils, sauces, spices, beverages, packaging, disposables, cleaning, smallwares, equipment, uniforms, office |
| `inventory.item_location_settings` | 412 | Min, warn and target at restaurant storage, warehouse, and fryer line |
| `inventory.locations` | 12 added (16 total) | Warehouse, Branch 2 (`سلمان`), and Qaren (`قارن`) storage locations |
| `inventory.reasons` | 7 | Four waste reasons and three usage reasons |
| `inventory.inventory_movement_batches` | 35 | About two weeks of inventory history |
| `inventory.stock_movements` | 2,036 | Receiving, transfers, daily use, waste, and monthly counts |
| `rates.rate_quotes` | 54 | Manual `USD` and `GOLD_18K_GRAM` quotes (`source = 'manual'`) anchored to the fixed reference date, with a gap for a stale case and entries before the earliest quote for a missing case |
| `parties.parties` | 13 | Suppliers, landlord, owners, staff, couriers, and tax authority, with roles, engagements, and **fake** payment details |
| `expenses.expense_categories` | 39 total (33 added) | Full `RestaurantTemplate()` across all 10 closed natures (`sales`, `cost_of_sales`, `staff`, `operating`, `other_income`, `tax`, `assets`, `owner`, `financing`, `held_for_others`) alongside the 6 migration rows |
| `expenses.accounts` | 13 | All 7 closed kinds (`cash_box`, `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`, `marketplace`, `personal`) plus «صندوق انعام» (`cash_box` with `is_tip_box = true`) across Qaren and Salman |
| `expenses.expenses` | 39 posted + 1 draft | ~1 month (`2026-10-02` to `2026-11-01`) of `in`, `out`, and `transfer` entries across Qaren and Salman, plus 1 unposted draft |
| `expenses.payments` | 32 | Immediate payments, 1 multi-bill spread payment, 1 unallocated prepayment, and 1 voided + replacement payment |
| `expenses.payment_allocations` | 33 | Allocations linking payments to posted entries without exceeding entry or payment amounts |
| `expenses.attachments` | 16 | Captioned `receipt` and `other` metadata rows across multi-attachment entries, alongside no-receipt entries |
| `expenses.valuations` | 142 | `USD` and `GOLD_18K_GRAM` snapshots on all 39 entries and 32 payments (fresh, stale, and missing cases) |
| `identity.access_subjects` | 2 | `seed-demo` (`دمو`) and `seed-finance` (`حسابداری`) |

### Shared Fryto M1 fixture

- **Fixed reference date (no wall clock):** `DemoReferenceDate` is fixed to
  `2026-11-01` in `Asia/Tehran` (`+03:30`). Every entry timestamp, due date,
  accounting period, and rate quote is anchored to this constant, and random
  amounts use the deterministic `demoCorpusRNG` splitmix64 generator with fixed
  UUIDs (`demoSeedID`).
- **Sites and accounts:** Every `in`/`out` entry and the draft carry a `site_id`
  (`قارن` or `سلمان`); `transfer` entries leave `site_id` NULL per
  `expenses_transfer_shape_check` and move money between typed accounts (including
  per-site cash boxes, tip boxes «صندوق انعام», petty cash, POS terminals, bank
  account, bank card, marketplace, and personal cards driving current-account
  Term A balances).
- **Fake payment details and identifiers:** Every seeded party card number
  (`0000-0000-0000-0001`..`0012`), IBAN (`IR00 0000 0000 0000 0000 0000 01`..`09`),
  account number (`0000-00000005`, `0000-00000013`), national code
  (`0000000001`–`0000000006`), and phone number is synthetic and cannot match real
  banking or identity records.
- **Units:** Toman is stored in `entered_amount` and Rial (`toman × 10`) in
  `amount_minor_units`.
- **Idempotence guarantee:** `cmd/seed` never deletes or overwrites existing
  rows. Every fixture record has a stable deterministic ID or idempotency key;
  categories, money accounts, entries, drafts, attachments, parties, and rate
  quotes check existence or conflict-ignore (`ON CONFLICT DO NOTHING` /
  idempotency key), so running `cmd/seed` twice leaves row counts and data
  unchanged.
- **Earlier site-less rows stay.** Rows written by the earlier demo seed, which
  have no site, are not deleted. `cmd/seed` only adds rows, so the demo keeps
  them next to the Qaren and Salman fixture. Removing them is a separate,
  reviewed step, decided by the owner.

## What is never seeded

A database that has only run migrations and `cmd/seed` has:

- **No object-storage bytes for attachments.** `expenses.attachments` contains
  captioned metadata rows (`seed/fryto/...`), and `cmd/seed` never uploads bytes
  to object storage (S3). Calling a file-download endpoint on those seeded keys
  will fail with not-found unless objects are uploaded separately.
- **No Orbit accounts and no Falak role assignments.** Sign-in is handled by Orbit
  Auth, and a Falak role must be granted to an existing subject (see below).
- **No users in the database.** The team list in the web app is browser-only.
- **Consume reasons are not accepted by movements.** The API only accepts a
  reason on waste. The three usage reasons are listed in `reasons` but no
  movement can use them yet.
- **Balances cover every pair.** The balances query returns every active item at
  every active location, so most of its rows are zero. The 407 pairs that hold
  stock are the ones to look at.

## Checking what a database holds

These queries are read-only. Run them with the environment's `DATABASE_URL`
(for example, from `apps/api/.env`). They print counts and role names only.

```bash
psql "$DATABASE_URL" -c "SELECT count(*) AS sites FROM structure.sites;"
psql "$DATABASE_URL" -c "SELECT count(*) AS items FROM inventory.items;"
psql "$DATABASE_URL" -c "SELECT count(*) AS locations FROM inventory.locations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS movements FROM inventory.stock_movements;"
psql "$DATABASE_URL" -c "SELECT count(*) AS parties FROM parties.parties;"
psql "$DATABASE_URL" -c "SELECT count(*) AS accounts FROM expenses.accounts;"
psql "$DATABASE_URL" -c "SELECT record_status, count(*) FROM expenses.expenses GROUP BY record_status ORDER BY record_status;"
psql "$DATABASE_URL" -c "SELECT count(*) AS payments FROM expenses.payments;"
psql "$DATABASE_URL" -c "SELECT count(*) AS allocations FROM expenses.payment_allocations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS attachments FROM expenses.attachments;"
psql "$DATABASE_URL" -c "SELECT count(*) AS valuations FROM expenses.valuations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS rate_quotes FROM rates.rate_quotes;"
psql "$DATABASE_URL" -c "SELECT role_key, count(*) FROM identity.role_assignments GROUP BY role_key ORDER BY role_key;"
```

A freshly seeded database that has run all migrations and `cmd/seed` should show
`sites = 2`, `items = 197`, `locations = 16`, `item_location_settings = 412`,
`stock_movements = 2036`, `parties = 13`, `expense_categories = 39`,
`accounts = 13`, `expenses = 39 posted + 1 draft`, `payments = 32`,
`payment_allocations = 33`, `attachments = 16`, `valuations = 142`, and
`rate_quotes = 54`. Role counts depend on who has been bootstrapped.

## Getting a signed-in account with a Falak role

A Falak role always attaches to an Orbit subject ID. Creating a Falak role does
not create a login.

1. **Orbit account.** A dev Orbit Auth instance can seed demo users when
   `DEMO_MODE=true` and `DEPLOYMENT_ENVIRONMENT=dev`. The users come from the
   `AUTH_DEMO_USERS` JSON array (see the `AUTH_DEMO_USERS` example in the Orbit Auth repository's `.env.example`). Production
   never sets this. Other accounts are admin-provisioned in Orbit Auth.
2. **First sign-in.** The account signs in to Falak once. The API records the
   verified subject in `identity.access_subjects`, and the user sees the
   pending-access screen.
3. **Role.** An existing Falak admin assigns the role in **Settings**. For the
   first admin, or when no admin can sign in, use the CLI from `apps/api`:

   ```bash
   go run ./cmd/assign-role -subject <orbit-subject> -role admin
   ```

   The CLI accepts `developer`, `admin`, `supervisor` or `staff`. Its default is
   `admin`.

Roles and their grants are defined in
`internal/modules/identity/permissions.go`. Do not copy the grant list into other
documents. Link to this file instead.

### Dev test accounts

Keep passwords out of this repository. Record only the mapping below, and keep
the credentials in the team password manager.

| Purpose | Orbit username | Orbit sign-in (mobile) | Falak role | Orbit subject ID |
| --- | --- | --- | --- | --- |
| Owner and developer | `fryto.owner` | +989120000001 | `developer` | `ff885a7c-c912-4aa0-a88f-953a28e676d4` |
| Admin walkthrough | `fryto.admin` | +989120000002 | `admin` | `9cde3cbd-c0c6-4bf0-9fdc-fba2775aedf1` |
| Supervisor check | `fryto.supervisor` | +989120000003 | `supervisor` | `0900c9c2-df23-4f97-8060-857f20cf5933` |
| Staff check | `fryto.staff` | +989120000004 | `staff` | `f51dc556-e01e-4bf9-8919-92832abddc09` |

The demo Orbit Auth organization is `461c9ad2-afef-4f6c-810c-0a828a51c23f`
("Fryto") and each account is an active member. With `TENANCY_FALLBACK=off`, a
token without that `org` claim is refused with `403 org_required`; the web
client binds the single organization during sign-in. Credentials stay in the
team password manager.

The table is the mapping a fully populated dev environment uses. The shared
**demo** environment was trimmed on 2026-11-24 and now keeps only the Fryto
owner (`fryto.owner`, role `developer`); the other three accounts and their
role assignments were removed. Re-create an account in the preview Orbit Auth
and assign its role (see above) to bring it back.

### Quick sign-in on the demo

The demo login page shows one button per role listed in the API's
`DEMO_FAST_LOGIN_ACCOUNTS` setting, so a walkthrough does not need typed
credentials. The browser asks `GET /auth/demo-accounts` for the role names and
sends only a role name to `POST /auth/demo-login`; the API holds the passwords
and signs in through Orbit Auth. An unknown role gets a plain `401`. The routes
exist only when the setting is non-empty, and the API refuses to start with it
in production. The password never reaches the browser or the repository. The
demo currently lists the `owner` role only (configured in the host environment).

Do not add a row for an account until its role is assigned and it has signed in
at least once. A subject ID that is not in `identity.access_subjects` is not yet
usable.

## Resetting a development database

There is no reset command, and the seed never deletes data. To start over in
dev, restore the `falak` database and its S3 bucket from the same backup,
or drop and re-provision the dedicated `falak` database. Then run
`cmd/migrate`, `cmd/seed` and the bootstrap step again. Never run any of this
against a client or production database.
