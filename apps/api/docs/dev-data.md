# Development data and test accounts

This page describes the data a Fryto development database starts with, what
the explicit seed command adds, what it never adds, and how a developer gets a
signed-in account with a Fryto role. It applies to the shared **dev**
environment and to a local database. It does not apply to production.

Last verified against migrations 00001–00010 and `cmd/seed` on 2026-10-28.

## What migrations create

Migrations are the schema. Some of them also insert reference data, which every
database receives on `go run ./cmd/migrate`:

| Table | Rows | Source |
| --- | --- | --- |
| `categories` | 22 (5 top-level from 00001, the rest from 00005) | `00001_inventory.sql`, `00005_inventory_categories.sql` |
| `locations` | 4: `REST-MAIN` › `COLD-ROOM` › `FREEZER-1` › `FRZ-1-SHELF-B` | `00001_inventory.sql` |
| `currencies` | 1: `IRR` | `00003_receipts.sql` |
| `currency_denominations` | 1: Toman (`IRR`) | `00003_receipts.sql` |
| `receipt_categories` | 6 | `00003_receipts.sql` |

Migration 00007 creates `fryto_access_subjects` and backfills it from existing
`fryto_user_roles` rows. On an empty database it stays empty until the API or
the bootstrap CLI records a subject.

## What `cmd/seed` adds

`go run ./cmd/seed` (from `apps/api`) inserts five demo items:

| SKU | Name (en) | Unit | Storage | Category |
| --- | --- | --- | --- | --- |
| `RAW-CHK-01` | Marinated Chicken Breast | kg | fridge | Raw Ingredients |
| `PRD-POT-01` | Belgian Fresh Potatoes | kg | ambient | Produce |
| `SAU-FRY-01` | Special Fryto Sauce | kg | fridge | Sauces |
| `PKG-BOX-L` | Large Fry Box | each | ambient | Packaging |
| `BEV-COL-01` | Coca-Cola Can | pack | ambient | Beverages |

The command is idempotent for these rows (`ON CONFLICT (sku) DO NOTHING`). It
does not reset data, and it does not import anything from a browser.

## What is never seeded

A database that has only run migrations and `cmd/seed` has:

- **No stock.** There are no movements, batches or balances, so every item is at
  zero in every location. Inventory balances, alerts and the history ledger show
  their empty states.
- **No reasons.** The `reasons` table is empty. Movements that rely on a reason
  list will have nothing to choose from.
- **No receipts.** Receipt rows come from manual use, not from a seed.
- **No Orbit accounts and no Fryto role assignments.** Sign-in is handled by Orbit
  Auth, and a Fryto role must be granted to an existing subject (see below).
- **No item-to-location settings.** `item_location_settings` stays empty until
  someone sets pars or storage for a location.

## Checking what a database holds

These queries are read-only. Run them with the environment's `DATABASE_URL`
(for example, from `apps/api/.env`). They print counts and role names only.

```bash
psql "$DATABASE_URL" -c "SELECT count(*) AS items FROM items;"
psql "$DATABASE_URL" -c "SELECT count(*) AS locations FROM locations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS movements FROM stock_movements;"
psql "$DATABASE_URL" -c "SELECT role, count(*) FROM fryto_user_roles GROUP BY role ORDER BY role;"
```

A freshly seeded dev database should show `items = 5`, `locations = 4`,
`movements = 0`. Role counts depend on who has been bootstrapped.

## Getting a signed-in account with a Fryto role

A Fryto role always attaches to an Orbit subject ID. Creating a Fryto role does
not create a login.

1. **Orbit account.** A dev Orbit Auth instance can seed demo users when
   `DEMO_MODE=true` and `DEPLOYMENT_ENVIRONMENT=dev`. The users come from the
   `AUTH_DEMO_USERS` JSON array (see the `AUTH_DEMO_USERS` example in the Orbit Auth repository's `.env.example`). Production
   never sets this. Other accounts are admin-provisioned in Orbit Auth.
2. **First sign-in.** The account signs in to Fryto once. The API records the
   verified subject in `fryto_access_subjects`, and the user sees the
   pending-access screen.
3. **Role.** An existing Fryto admin assigns the role in **Settings**. For the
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

| Purpose | Orbit sign-in (mobile or email) | Fryto role | Orbit subject ID | Credentials kept in |
| --- | --- | --- | --- | --- |
| Admin walkthrough | _to fill_ | `admin` | _to fill_ | _to fill_ |
| Supervisor check | _to fill_ | `supervisor` | _to fill_ | _to fill_ |
| Staff check | _to fill_ | `staff` | _to fill_ | _to fill_ |
| Developer | _to fill_ | `developer` | _to fill_ | _to fill_ |

Do not add a row for an account until its role is assigned and it has signed in
at least once. A subject ID that is not in `fryto_access_subjects` is not yet
usable.

## Resetting a development database

There is no reset command, and the seed never deletes data. To start over in
dev, restore the `fryto_ops` database and its S3 bucket from the same backup,
or drop and re-provision the dedicated `fryto_ops` database. Then run
`cmd/migrate`, `cmd/seed` and the bootstrap step again. Never run any of this
against a client or production database.
