# Development data and test accounts

This page describes the data a Falak development database starts with, what
the explicit seed command adds, what it never adds, how to reset a tenant back
to a fresh seed, and how a developer gets a signed-in account with a Falak
role. It applies to the shared **dev** environment, the demo environment and a
local database. It does not apply to production.

Last verified against migrations 00001–00119 and `cmd/seed` on 2026-12-14.

## What migrations create

Migrations are the schema. Some of them also insert reference data, which every
database receives on `go run ./cmd/migrate`:

| Table | Rows | Source |
| --- | --- | --- |
| `inventory.categories` | 22 (5 top-level from 00001, the rest from 00005) | `00001_inventory.sql`, `00005_inventory_categories.sql` |
| `inventory.locations` | 4: `REST-MAIN` › `COLD-ROOM` › `FREEZER-1` › `FRZ-1-SHELF-B` | `00001_inventory.sql` |
| `expenses.currencies` | 1: `IRR` | `00003_receipts.sql` |
| `expenses.currency_denominations` | 1: Toman (`IRR`) | `00003_receipts.sql` |
| `expenses.expense_categories` | 6 legacy rows (`ingredients`, `produce`, `packaging`, `equipment`, `utilities`, `other`) | `00003_receipts.sql` |
| `rates.reference_units` | 2 (`USD`, `GOLD_18K_GRAM`) | `00068_valuation_snapshot.sql` |
| `structure.sites` | 1 (`مرکز اصلی` per existing org) | `00058_structure_sites.sql` |

Migration `00062` adds the category nature and standard-category columns to the
six legacy category rows. `cmd/seed` then reconciles those rows into the
canonical 38-category restaurant template: five legacy slugs are updated in
place, a missing legacy `utilities` row is removed when nothing references it,
and the remaining template categories are inserted with deterministic IDs. The
result after a full seed is 38 active categories spanning all ten closed natures
and no legacy `utilities` slug.

Migration 00007 creates the access-subject table and backfills it from existing
role rows; `00017` moves both identity tables into schema `identity`. On an
empty database the table stays empty until the API or the bootstrap CLI records
a subject. Migration `00119` adds `public.reset_org_rows(uuid, text[])` for
factory resets; see [Resetting a tenant](#resetting-a-tenant).

## What `cmd/seed` adds

Run from `apps/api`:

```bash
DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f DATABASE_URL=... GOWORK=off go run ./cmd/seed
```

Flags:

- `-date YYYY-MM-DD`: `Asia/Tehran` reference date (defaults to today in `Asia/Tehran` so reports and charts load populated on the current Jalali month and week). Every seeded entry, movement, close, payslip period and rate quote is anchored to this date.
- `-offset-days N`: shifts the reference date by `N` days relative to `-date` (or today).
- `-mode full|m1`: `full` (default) seeds all modules; `m1` seeds only the legacy M1 `structure` + `inventory` + `expenses` fixture.
- `-reset`: factory-resets tenant data through `tenantdata.Service.Reset` before seeding, in one transaction, then runs the normal seed. This is the supported way to start a dev/demo tenant from a clean seeded state.
- `-profile restaurant|generic`, `-primary-site`, `-secondary-site`: used by the `tenantdata` seed path (the `m1` profile/custom-site path and the tenant-data API). The default `full` fixture always seeds the Fryto restaurant sites `قارن` and `سلمان`.
- `-upload-attachments`: when set alongside `S3_*` config (`S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, optional `S3_REGION`), uploads minimal, structurally valid PDF/JPEG placeholder bytes for every `seed/%` attachment key, padded to the exact `size_bytes` recorded on the attachment row. Without this flag `cmd/seed` writes metadata only and never calls object storage.

The full fixture is intentionally Persian-first: all visible seeded titles,
notes, labels, movement notes, party names, account names, provider names, sales
notes, asset names, discrepancy text including unit labels (never raw `IRR`),
notification text and generated payroll finance titles are Persian. Inventory
items and expense categories carry both `name_fa` and `name_en` because the
schema and the English locale display both; `name_fa` uses Persian-only labels
and `name_en` is the English translation field, not a missing Persian label.
Re-seeding heals earlier catalog item, location, account-label and provider rows
in place.

In non-production environments (`DEPLOYMENT_ENVIRONMENT` != `production`/`prod`),
`owner` and `developer` (or any role with `system.tenant_data.manage`) can
reset/seed from `/org/data` (`POST /api/v1/tenant-data/*`). In all environments
including production, `developer` staff can manage tenant data from
`apps/console` (`POST /api/v1/staff/tenants/:orgID/data/*`), requiring
MFA/step-up verification and a reason in production.

`cmd/seed` (full mode) runs in order:

1. `entitlements` + `branding`: all 6 modules enabled and the Fryto palette.
2. `structure.SeedDemoSites`: Qaren (`قارن`) and Salman (`سلمان`).
3. `inventory.PostgresStore.SeedDemoDataAt`: catalog with Persian/English names, locations, reasons, and stock history.
4. `expenses.SeedDemoExpensesAt`: Fryto corpus anchored to `-date`, including the canonical category reconciliation.
5. `expenses.SeedPreviewFinanceDepth`: opening balances, sales and refund, multi-site split, line-item bill, revision/void history, account reconciliations, cheque books, payment cheques and guarantee cheques.
6. Sales: 4 channels, payment-method mappings, 11 day closes covering closed/mismatch/reopened/open states, multi-channel and payment mappings, shared and per-person tips, and 3 tip payouts.
7. Assets: 3 classes, 15 assets covering `in_service`, `idle`, `in_repair`, `disposed` and `lost`, ownership/acquisition/disposal/insurance/transfer cases, asset counts with variance, revisions and events.
8. People: org state, 5 employee parties (including an inactive one), KPI categories/evaluations, 8 work logs, payroll periods with paid/approved/void/draft payslips, revisions and an advance settlement.
9. Discrepancies, imports, notifications and unit conversions.
10. Ledger backfill and previous Jalali fiscal period close.
11. Optional seed-attachment upload (only with `-upload-attachments`).

| Data | Rows (fresh full seed at `-date 2026-12-13`) | Notes |
| --- | --- | --- |
| `structure.sites` | 2 | `قارن` (renames initial `مرکز اصلی` if present) and `سلمان` |
| `inventory.categories` | 22 | Protein, seafood, dairy, produce, bakery, dry goods, oils, sauces, spices, beverages, packaging, disposables, cleaning, smallwares, equipment, uniforms, office |
| `inventory.items` | 197 | All have distinct `name_fa` and `name_en` translations |
| `inventory.item_location_settings` | 412 | Min, warn and target at restaurant storage, warehouse and fryer line |
| `inventory.locations` | 16 | 4 from migrations plus warehouse, branch 2 (`سلمان`) and Qaren (`قارن`) storage locations |
| `inventory.reasons` | 7 | Four waste reasons and three usage reasons |
| `inventory.inventory_movement_batches` | 35 | About two weeks of inventory history |
| `inventory.stock_movements` | 2,036 | Receiving, transfers, daily use, waste and monthly counts |
| `inventory.stock_balances` | 443 | Projection maintained by the ledger trigger |
| `rates.rate_quotes` | 54 | Manual `USD` and `GOLD_18K_GRAM` quotes anchored to the reference date, including stale and missing cases |
| `parties.parties` | 19 | Suppliers, landlord, owners, staff, couriers and tax authority, with synthetic payment details |
| `expenses.providers` | 5 | Supplier providers sharing the five supplier party IDs, with Persian names/descriptions and linked supplier entries and draft |
| `expenses.expense_categories` | 38 | Canonical `RestaurantTemplate()` across all 10 natures; no legacy `utilities` row |
| `expenses.expense_audit` | 53 | Includes category seeding updates and reseed-safe audit rows |
| `expenses.accounts` | 15 | All 7 kinds (`cash_box`, `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`, `marketplace`, `personal`) plus «صندوق انعام» (`is_tip_box = true`) across Qaren and Salman; every active label is a Persian display name |
| `expenses.expenses` | 133 | 127 posted, 5 void, 1 draft; types: 59 `in`, 47 `out`, 9 `adjustment`, 7 `transfer`, 6 `opening`, 5 `reversal` |
| `expenses.expense_lines` | 3 | Relational line items on the expense corpus |
| `expenses.entry_allocations` | 2 | Spread allocation between entries |
| `expenses.reconciliations` | 5 | Account reconciliation coverage |
| `expenses.expense_revisions` | 137 | Revision history for seeded corrections and voids |
| `expenses.payments` | 96 | Immediate, spread, prepayment, voided and replacement payments |
| `expenses.payment_allocations` | 97 | Allocations never exceed entry or payment amounts |
| `expenses.attachments` | 19 | Captioned `receipt` and `other` metadata rows, including multi-attachment entries |
| `expenses.valuations` | 446 | `USD` and `GOLD_18K_GRAM` snapshots across entries and payments, with fresh/stale/missing cases |
| `expenses.cheque_books` | 2 | Cheque books |
| `expenses.cheques` | 22 | Payment, post-dated, clearing and guarantee cheques in varied states |
| `sales.channels` | 4 | Sales channels |
| `sales.payment_method_accounts` | 18 | Payment-method account mappings |
| `sales.day_closes` | 11 | 8 closed, 3 open, plus mismatch and reopened cases |
| `sales.day_close_revisions` | 21 | Day-close revision history |
| `sales.tip_payouts` | 3 | Shared and per-person tip payouts |
| `assets.asset_classes` | 3 | Asset classes |
| `assets.assets` | 15 | 10 `in_service`, 1 `idle`, 1 `in_repair`, 2 `disposed`, 1 `lost` |
| `assets.asset_counts` | 2 | Physical counts with variance cases |
| `assets.asset_revisions` | 22 | Asset revision history |
| `assets.asset_events` | 24 | Asset lifecycle events |
| `people.employee_parties` | 5 | Includes one inactive employee |
| `people.org_state` | 1 | Payroll/KPI state document |
| `people.work_logs` | 8 | Work logs |
| `people.payslips` | 8 | Paid, approved, void and draft payslips across two periods |
| `people.payslip_revisions` | 9 | Payslip revision history |
| `people.payslip_advance_settlements` | 1 | Advance settlement on a draft payslip |
| `discrepancies.discrepancies` | 12 | Covers `asset_count_difference`, `cash_over_short`, `price_variance` and `quantity_short` |
| `discrepancies.discrepancy_history` | 14 | Append-only discrepancy history |
| `discrepancies.supplier_unit_conversions` | 2 | Supplier unit conversions |
| `imports.batches` | 1 | Bank statement import batch |
| `notifications.notifications` | 6 | Notification coverage |
| `ledger.journal_entries` | 144 | Ledger backfill |
| `ledger.fiscal_periods` | 1 | Previous Jalali fiscal period closed |
| `identity.access_subjects` | 2 | `seed-demo` (`دمو`) and `seed-finance` (`حسابداری`) |
| `branding.org_branding` | 1 | Fryto branding |
| `itemlogos.objects` | 0 | Item-logo mappings are created by the API upload path, not by seed |
| `storageobjects.objects` / `org_accounts` | 0 / 0 | Populated by storage reconciliation or uploads; see below |
| `metering.processed_events` / `org_usage_projections` | 0 / 0 | Populated when storage baseline is established |

### Shared Fryto M1 fixture

- **Fixed reference date (no wall clock):** `DemoReferenceDate` is fixed to
  `2026-11-01` in `Asia/Tehran` (`+03:30`). Every entry timestamp, due date,
  accounting period and rate quote is anchored to this constant, and random
  amounts use the deterministic `demoCorpusRNG` splitmix64 generator with fixed
  UUIDs (`demoSeedID`). The full seed uses `-date` (default today in Asia/Tehran)
  for its corpus while keeping deterministic IDs.
- **Sites and accounts:** Every `in`/`out` entry and the draft carry a `site_id`
  (`قارن` or `سلمان`); `transfer` entries leave `site_id` NULL per
  `expenses_transfer_shape_check` and move money between typed accounts (including
  per-site cash boxes, tip boxes «صندوق انعام», petty cash, POS terminals, bank
  account, bank card, marketplace, and personal cards driving current-account
  term balances).
- **Fake payment details and identifiers:** Every seeded party card number
  (`0000-0000-0000-0001`..`0012`), IBAN (`IR00 0000 0000 0000 0000 0000 01`..`09`),
  account number (`0000-00000005`, `0000-00000013`), national code
  (`0000000001`–`0000000006`), and phone number is synthetic and cannot match real
  banking or identity records.
- **Units:** Toman is stored in `entered_amount` and Rial (`toman × 10`) in
  `amount_minor_units`.
- **Idempotence guarantee:** `cmd/seed` is idempotent. Every fixture record has a
  stable deterministic ID or idempotency key; providers, categories, money
  accounts, entries, drafts, attachments, parties, and rate quotes check
  existence or conflict-ignore (`ON CONFLICT DO NOTHING` / idempotency key). The
  provider, location, item and account-label reconcilers update only seed-owned
  rows whose fields differ, so a second run leaves row counts, IDs and audit
  counts unchanged. Running `cmd/seed` twice without `-reset` leaves row counts
  and data unchanged.
- **Stock projections:** `inventory.stock_balances` is maintained by a database
  ledger trigger running as the owner; the runtime role has SELECT only on it.

## Storage placeholders and reconciliation

`expenses.attachments` rows point at `seed/fryto/...` keys with recorded
`size_bytes`, `media_type` and captions. `cmd/seed -upload-attachments` builds a
structurally valid minimal PDF or JPEG of exactly the recorded `size_bytes` and
puts it at each key, so object inspection (HEAD metadata, media type, size and
reported SHA) agrees with the attachment rows.

Storage usage and the `storageobjects` registry are established by the
`storageinventory` reconciler, not by `cmd/seed` itself:

- On an uninitialized tenant (`storageobjects.org_accounts.backfill_version = 0`)
  the reconciler checks every bucket object against the module sources
  (expense attachments, branding assets, item-logo mappings), computes the
  verified total and, with apply, imports registry rows and initializes the
  storage baseline (`backfill_version = 1`) through `metering.SetStorageBaselineTx`.
- A factory reset clears expense and branding registry rows, resets the storage
  account to `backfill_version = 0`, and clears the storage meter events and
  projection, while preserving `itemlogos` mappings and their registry rows. After
  reset and reseed/upload, reconciliation re-imports the reseeded attachments and
  re-establishes the baseline without conflicting with managed item-logo uploads.
- Without `-upload-attachments`, the seeded attachment keys exist only as
  metadata; downloading them fails until the objects are uploaded or reconciled
  from a backing store.

## What is never seeded

A database that has only run migrations and `cmd/seed` (without
`-upload-attachments` and without reconciliation) has:

- **No object-storage bytes for attachments or logos.** Metadata rows and
  mappings exist, but bytes must be uploaded with `-upload-attachments` or
  written by the normal upload flow.
- **No Orbit accounts and no Falak role assignments.** Sign-in is handled by
  Orbit Auth, and a Falak role must be granted to an existing subject (see
  below). The two seeded `identity.access_subjects` rows are fixture subjects
  (`seed-demo`, `seed-finance`) used as audit actors.
- **No seeded storage baseline or usage projection.** Those are computed when
  objects are uploaded/reconciled.
- **Balances cover every active pair.** The balances query returns every active
  item at every active location, so most rows are zero; the nonzero pairs are the
  ones to inspect.

## Checking what a database holds

These queries are read-only. Run them with the environment's `DATABASE_URL`
(for example, from `apps/api/.env`). They print counts only.

```bash
psql "$DATABASE_URL" -c "SELECT count(*) AS sites FROM structure.sites;"
psql "$DATABASE_URL" -c "SELECT count(*) AS items FROM inventory.items;"
psql "$DATABASE_URL" -c "SELECT count(*) AS locations FROM inventory.locations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS movements FROM inventory.stock_movements;"
psql "$DATABASE_URL" -c "SELECT count(*) AS parties FROM parties.parties;"
psql "$DATABASE_URL" -c "SELECT count(*) AS providers FROM expenses.providers;"
psql "$DATABASE_URL" -c "SELECT count(*) AS categories FROM expenses.expense_categories WHERE slug <> 'utilities';"
psql "$DATABASE_URL" -c "SELECT count(*) AS accounts FROM expenses.accounts;"
psql "$DATABASE_URL" -c "SELECT record_status, count(*) FROM expenses.expenses GROUP BY record_status ORDER BY record_status;"
psql "$DATABASE_URL" -c "SELECT count(*) AS payments FROM expenses.payments;"
psql "$DATABASE_URL" -c "SELECT count(*) AS allocations FROM expenses.payment_allocations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS attachments FROM expenses.attachments;"
psql "$DATABASE_URL" -c "SELECT count(*) AS valuations FROM expenses.valuations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS rate_quotes FROM rates.rate_quotes;"
psql "$DATABASE_URL" -c "SELECT count(*) AS assets FROM assets.assets;"
psql "$DATABASE_URL" -c "SELECT count(*) AS day_closes FROM sales.day_closes;"
psql "$DATABASE_URL" -c "SELECT count(*) AS payslips FROM people.payslips;"
psql "$DATABASE_URL" -c "SELECT count(*) AS discrepancies FROM discrepancies.discrepancies;"
psql "$DATABASE_URL" -c "SELECT role_key, count(*) FROM identity.role_assignments GROUP BY role_key ORDER BY role_key;"
```

A freshly seeded database that has run all migrations through 00119 and a full
`cmd/seed` should show `sites = 2`, `items = 197`, `locations = 16`,
`movements = 2036`, `parties = 19`, `providers = 5`, `categories = 38`, `accounts = 15`,
`expenses = 127 posted + 5 void + 1 draft`, `payments = 96`,
`allocations = 97`, `attachments = 19`, `valuations = 446`,
`rate_quotes = 54`, `assets = 15`, `day_closes = 11`, `payslips = 8`, and
`discrepancies = 12`. Role counts depend on who has been bootstrapped.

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

## Resetting a tenant

A development or demo tenant can be reset to a clean seeded state with the seed
command:

```bash
DEFAULT_ORG_ID=461c9ad2-afef-4f6c-810c-0a828a51c23f DATABASE_URL=... GOWORK=off \
  go run ./cmd/seed -reset -date 2026-12-13
```

`-reset` calls `tenantdata.Service.Reset`, which takes a per-tenant advisory
lock and runs inside one transaction:

1. Each module's `ResetOrgData` deletes its tenant rows in dependency order:
   notifications, imports, discrepancies, sales, ledger, people, assets,
   expenses (including `expenses.providers`), rates (no-op), parties,
   inventory, branding, storage objects, then metering storage reset and
   structure.
2. `storageobjects.ResetOrgData` deletes expense and branding registry rows and
   sets `storageobjects.org_accounts.backfill_version = 0`,
   `backfilled_at = NULL`; it preserves `itemlogos` mappings and their registry
   rows. `metering.ResetStorageOrgData` clears `metering.processed_events` and
   `metering.org_usage_projections` for the `storage_bytes` meter.
3. `structure.ResetOrgData` deletes the organization's sites and settings and
   restores the day-1 default site `مرکز اصلی`.
4. An `identity` audit row (`tenant_data.reset`) records the actor and reason.
5. Identity roles/assignments, entitlements and provisioning rows are
   preserved.

Deletes that must cross append-only or insert-only tables (for example expense
audit/revisions, discrepancy history, party revisions, rate quotes and day-close
revisions) go through `database.DeleteOrgRows`, which validates schema-qualified
table names and calls `public.reset_org_rows(uuid, text[])`. That function is
`SECURITY DEFINER` with `search_path = pg_catalog`:

- It requires `app.org_id` (the tenant context set by the reset transaction) to
  be non-empty and equal to the target organization, otherwise it raises SQLSTATE
  `42501`.
- Every table argument must resolve through `to_regclass`, must not live in
  `pg_catalog`, `information_schema` or `pg_toast*`, and must have an `org_id`
  column.
- For each table it runs `DISABLE TRIGGER USER`, deletes `WHERE org_id = $1` and
  immediately runs `ENABLE TRIGGER USER`; foreign-key system triggers stay
  enabled and trigger state is restored even on rollback.
- `PUBLIC` has no `EXECUTE`; the function is granted to the configured
  `falak.app_role` (or `falak` by default) when that role exists.

Never run `-reset` or any seed command against a client or production database.
Resetting deletes the tenant's transactional data; use it only on dev, demo or a
local database. For a full clean start including identity and provisioning, drop
and re-provision the dedicated database, then run `cmd/migrate`, `cmd/seed` and
the bootstrap step again.
