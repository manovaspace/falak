# Plan 003: Page and search everywhere; no inventory preload (WEB-1)

## Status

- **Priority**: P1
- **Effort**: L (four waves)
- **Risk**: MED (every inventory screen changes its data source)
- **Depends on**: API-10/11 (`stock_balances`), merged
- **Category**: architecture
- **Planned at**: commit `f812d6e`, 2026-11-15

## Why this matters

The owner decided on 2026-11-15: "page and search everywhere; no preload". Today
`useInventoryData` (`apps/web/src/lib/data/inventory.ts`) loads every
category, location and item, every balance pair with movements, and every
movement operator, page by page, before any inventory screen renders. The caps
are 1,000 rows for catalog lists and 3,000 balance pairs. Above them the stock
page, the alert bell, the pickers and the stock-limit checks are silently
incomplete. Only the item list shows a "cut short" banner. Item save also reads
the preloaded row to keep `sku` and `warn_threshold`, so a truncated preload can
overwrite those fields.

## Current state (scouted at `f812d6e`)

About 30 call sites read the preloaded store. They fall into five uses:

| Use | Examples | Replacement |
|---|---|---|
| Full list display with in-memory search, filter and paging | `CatalogPage`, `item-picker.ts`, `WizardComponents` location selector, history item picker | Server paging with `q` and filters |
| Lookup by id (names, units, categories) | Activity rows, transaction lines, movement review, item and location detail, catalog detail | `GET /{kind}/{id}`, or one batch `ids=` request per page of rows |
| Stock per item or per location | Item list rows, item detail, location detail, adjust wizard, movement item step | Stock on item rows; `GET /balances?item_id=` / `?location_id=` |
| Totals and alerts | Bell count, alerts sheet, location item counts, category item counts | `ItemPage.status_counts`; `GET /items?status=low|out`; `item_count` on location rows; `total` of a filtered list |
| Validation | Movement stock limit, item save fields | One balance row per item and location; item by id before save |

## Target

- No query loads a whole collection "just in case". Every screen asks for the page or the ids it shows.
- Categories (usually under 50, edited rarely) may still load in full with `is_active`, through one shared hook. That is a small reference list, not a preload, and it is still paged on the wire.
- The `(ops)` layout no longer waits for inventory data. Each screen shows its own loading and error state.
- The "cut short" banner and `truncated` plumbing are deleted.

## Wave A: API (two parallel slices, inventory module)

**A1 lookups.**
- `GET /items/{id}`, `GET /locations/{id}` and `GET /categories/{id}`, with the same read permission as the lists and 404 `item_not_found` / `location_not_found` / `category_not_found`.
- An `ids` query parameter (comma-separated UUIDs, at most 100; an invalid list is 400 `invalid_filter`) on `GET /items`, `/locations` and `/categories`.
- `q` on `GET /categories` and on `GET /movements/operators`.

**A2 stock on rows.**
- `GET /items` rows carry `current_stock` and `stock_status`. Stock is the total across locations, or the stock at `location_id` when that filter is given.
- New `in_stock=true` filter, and `sort=stock_desc` / `stock_asc`.
- `GET /locations` rows carry `item_count`: items with non-zero stock there.
- All of it is read from `inventory.stock_balances`.
- The stock fields follow the same location-scoped rule as `GET /balances` (`allowedLocations` with `inventory.balance.read` / `inventory.write`). A caller allowed everywhere gets totals across all locations. A caller with a scoped grant gets totals over its allowed locations. A caller asking for an allowed `location_id` gets that location's stock. A caller with no balance access gets rows without the stock fields, and the stock filters and sorts are refused with 403 `permission_required`.

## Wave B: web data layer (one slice)

`apps/web/src/lib/data/`:
- Paged hooks with search for items, locations and operators, built on the existing `useListPage` pattern.
- `useItem(id)`, `useLocation(id)`, `useCategories()`.
- `useNames({itemIds, locationIds})`: one batch request per kind per page of rows, cached by id.
- `useStockAlerts()`: two `page_size=1` requests that read `status_counts`.
- `useBalanceAt(itemId, locationId)` for stock limits.

The store keeps auth and permission state only.

## Wave C: screens (parallel slices, disjoint files)

- **C1 catalog:** `CatalogPage`, `CatalogDetailPanel`, `CatalogEntryDialog` and `AddItemDialog`. Item save reads the item by id.
- **C2 inventory lists and details:** `InventoryPage`, `ItemList`, `ItemDetailPage`, `LocationList`, `LocationDetailPage`, `ItemMovementRow`.
- **C3 wizards:** `AdjustWizard`, `MovementWizard`, `movement/*Step`, `WizardComponents`, `ItemPicker` / `item-picker.ts`, `lib/movements/rules.ts`.
- **C4 activity:** `ActivityPage`, `ActivityFilters`, `TransactionPage`, the history pages and the history item picker.
- **C5 shell:** `AppShell` bell, `AlertsSheet`, unused `_store` props (`HomePage`, `ReportsPage`), and the bare `useStore()` on `/me`.

## Wave D: removal (one slice)

- Delete the preload from `useInventoryData` and its gate in `(ops)/layout.tsx`.
- Delete `truncated`, `inventoryTruncated`, the banner, `MAX_PAGES` and the store collections.
- Add a guard test that fails if `collectPages` is used for items, balances or locations.

## Verification per wave

- **API:** `go test` for the inventory and httpapi packages with the integration database; `make -C apps/api openapi-check`.
- **Web:**
  - typecheck web, console and core; `biome check`; `bun test`;
  - a phone-width visual check (390/768/1440) of each touched route on the demo data, following the UI check method;
  - a demo organization seeded above the old caps (more than 1,000 items) shows every row through paging and search.
