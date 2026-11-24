# Development data and test accounts

This page describes the data a Falak development database starts with, what
the explicit seed command adds, what it never adds, and how a developer gets a
signed-in account with a Falak role. It applies to the shared **dev**
environment and to a local database. It does not apply to production.

Last verified against migrations 00001–00050 and `cmd/seed` on 2026-11-20; account table and quick sign-in section checked against the demo on 2026-11-24. Migration 00051 renames the tables below (`expenses.accounts`, `expenses.providers`) and the expense columns; this page is updated for the new names but has not been re-run with `cmd/seed` since.

## What migrations create

Migrations are the schema. Some of them also insert reference data, which every
database receives on `go run ./cmd/migrate`:

| Table | Rows | Source |
| --- | --- | --- |
| `categories` | 22 (5 top-level from 00001, the rest from 00005) | `00001_inventory.sql`, `00005_inventory_categories.sql` |
| `locations` | 4: `REST-MAIN` › `COLD-ROOM` › `FREEZER-1` › `FRZ-1-SHELF-B` | `00001_inventory.sql` |
| `currencies` | 1: `IRR` | `00003_receipts.sql` |
| `currency_denominations` | 1: Toman (`IRR`) | `00003_receipts.sql` |
| `expense_categories` | 6 | `00003_receipts.sql` |

Migration 00007 creates the access-subject table and backfills it from existing
role rows; `00017` moves both identity tables into schema `identity`. On an
empty database the table stays empty until the API or the bootstrap CLI records
a subject.

## What `cmd/seed` adds

`go run ./cmd/seed` (from `apps/api`) loads a demo catalog and stock history for
a large multi-site restaurant, then four demo expenses with their payments.
Every item gets a logo from the food set
(`image_slug`, stored in object storage; see the handbook page
`handbook/docs/clients/manova/products/falak/item-logos.md`). Re-running the seed fills the logo
of rows that have none.

| Data | Rows | Notes |
| --- | --- | --- |
| `items` | 197 | 18 categories. Protein, seafood, dairy, produce, bakery, dry goods, oils, sauces, spices, beverages, packaging, disposables, cleaning, smallwares, equipment, uniforms, office |
| `item_location_settings` | 412 | Min, warn and target at the restaurant storage, the warehouse and, for fryer stock, the fryer line |
| `locations` | 12 added (16 in total) | Central Warehouse (chiller, freezer, dry store), Branch 2 (chiller, dry store), restaurant dry, beverage, packaging and chemical stores, fryer line fridge |
| `reasons` | 7 | Four waste reasons (the same codes the API accepts) and three usage reasons |
| `inventory_movement_batches` | 35 | About two weeks of history, 16–28 October |
| `stock_movements` | 2,036 | Receiving, warehouse to restaurant transfers, fryer line and Branch 2 transfers, daily use, waste with all four reasons, and monthly counts |
| `expenses` | 4 pinned + ~375 corpus | The four payment-state cases below, plus the report corpus (see below) |
| `expense_payments` | 4 pinned + ~400 corpus | Every method (`cash`, `card`, `transfer`, `cheque`, `other`), references, notes, and two voided rows |
| `expenses.accounts` | 3 | The restaurant's Saman and Mellat accounts and the manager's personal account |
| `expenses.providers` | 8 | Protein supplier, produce market, packaging vendor, the three utilities, the landlord and the equipment vendor |
| `identity.access_subjects` | 2 | `seed-demo` (دمو), uploader and payer on the pinned cases, and `seed-finance` (حسابداری), which records the corpus's bills, rent and supplier transfers |

The stock is a history, not a snapshot. Balances are the sum of its movements.
Some items are out at the restaurant but stocked at the warehouse, some are
low, and most are normal. None is negative.

The first five items are the original demo SKUs. They keep their names and
thresholds. Two of them, `RAW-CHK-01` and `SAU-FRY-01`, move from the legacy
Raw Ingredients and Sauces categories to Protein and Sauces & Condiments.

### Seeded expenses

Four file-less expenses cover the states the expenses screens render. The
`seed-demo` subject records all of them. Dates are relative to the Tehran
calendar day when the rows are first inserted; due dates count from the
purchase day. A later re-run adds nothing, so it does not move them.

| Case | Title | Category | Total (Toman) | Payments | Due |
| --- | --- | --- | --- | --- | --- |
| Fully paid | خرید مواد اولیه از بازار | `ingredients` | 4,500,000 | 4,500,000 cash | none |
| Unpaid, future | خرید هفتگی مواد اولیه | `ingredients` | 10,000,000 | none | purchase + 7 |
| Partial | خرید میوه و سبزیجات | `produce` | 10,000,000 | 2,000,000 transfer, 1,000,000 cash | purchase + 14 |
| Overdue | خرید تجهیزات آشپزخانه | `equipment` | 6,000,000 | 2,400,000 cash | purchase − 5 |

Because the dates are fixed at insertion, the unpaid case stops being
"future" seven days after its purchase, and the partial case follows two
weeks after that. Reset and re-seed a development database when a fresh set of
relative dates is needed.

### The report corpus

`SeedDemoExpenses` also inserts a deterministic year of demo expenses for the
finance reports: about 375 expenses and 400 payments over the last twelve
months, in `internal/modules/expenses/demo_seed_corpus.go`.

| Schedule | Rows | Notes |
| --- | --- | --- |
| Weekly purchases | ~215 | Chicken from the protein supplier, potatoes, burger buns and cheddar, and a produce run; a second produce run on some weeks |
| Biweekly purchases | ~52 | Frying oil and packaging boxes with greaseproof paper, on alternating weeks |
| Monthly bills | ~80 | Rent on the 3rd, electricity, gas, water, internet, cleaning supplies and small repairs; a month whose bill day has not passed yet contributes nothing |
| Occasional | ~10 | Fryer services every third month, hood and cooler repairs, uniforms twice a year, and a new industrial fryer bought on installments |
| Pinned specials | 10 | Cheque and card payments, a payment recorded twice and voided, a voided partial payment, an expense due today, a four-instalment campaign order and one `other`-method payment |

The corpus is built for the finance charts: every category and every payment
method is in use, monthly totals trend upward with a light inflation
discount on older rows, electricity and gas bills peak in summer and winter,
and the status mix covers fully paid, partially paid, unpaid with a future
due date and overdue rows of both kinds. Providers and accounts are
seeded first and referenced through `provider_id` and `account_id`, so
provider breakdowns have data too.

Every random value comes from a per-key splitmix64 generator seeded by the
row's own key, so the corpus is reproducible: building it twice on the same
day produces identical rows, and no row's values depend on the rows around
it. Row IDs are stable (`demoSeedID`), so like the pinned cases a re-run adds
nothing. The same relativity caveat applies: the year of history is anchored
to the day the seed first inserted it, and a later re-run does not move it.

`TestSeedDemoExpensesCorpusCoversReportCases` pins the coverage — a year of
months, all categories and methods, quantities, providers and
accounts, both voided rows, and every payment state including due-today and
overdue.

The command never resets data. Every row has a stable ID, so running it again,
on the same day or a later one, adds nothing. Stock batches are keyed by the
number of days from the run's day, not by timestamp, so a run on another day
resolves to the same batches. It does not import anything from a browser.

## What is never seeded

A database that has only run migrations and `cmd/seed` has:

- **No expense files.** Expense rows are inserted without a file, and the seed
  never uploads anything to object storage.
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
psql "$DATABASE_URL" -c "SELECT count(*) AS items FROM inventory.items;"
psql "$DATABASE_URL" -c "SELECT count(*) AS locations FROM inventory.locations;"
psql "$DATABASE_URL" -c "SELECT count(*) AS movements FROM inventory.stock_movements;"
psql "$DATABASE_URL" -c "SELECT count(*) AS expenses FROM expenses.expenses;"
psql "$DATABASE_URL" -c "SELECT count(*) AS payments FROM expenses.expense_payments;"
psql "$DATABASE_URL" -c "SELECT role_key, count(*) FROM identity.role_assignments GROUP BY role_key ORDER BY role_key;"
```

A freshly seeded database that has run all migrations should show
`items = 197`, `locations = 16`, `item_location_settings = 412`,
`stock_movements = 2036`, and about 380 expenses with about 408 payments
(four pinned cases plus the report corpus; the corpus count moves by a few
rows with the current day of the month). Role counts depend on who has been
bootstrapped.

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
demo currently lists the `owner` role only. See `DEPLOYMENT.md` for the setting.

Do not add a row for an account until its role is assigned and it has signed in
at least once. A subject ID that is not in `identity.access_subjects` is not yet
usable.

## Resetting a development database

There is no reset command, and the seed never deletes data. To start over in
dev, restore the `falak` database and its S3 bucket from the same backup,
or drop and re-provision the dedicated `falak` database. Then run
`cmd/migrate`, `cmd/seed` and the bootstrap step again. Never run any of this
against a client or production database.
