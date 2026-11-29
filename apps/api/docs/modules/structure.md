# Structure module

`internal/modules/structure` owns core organization structure: sites («مرکز»,
[ADR-080](../../../../docs/decisions/080-sites.md)).

## Ownership

- Schema `structure` holds `structure.sites` (`id`, `org_id`, `name`, `type`,
  `active`, `created_at`, `updated_at`), isolated per tenant with forced row-level
  security (`app.org_id`).
- Closed site types: `branch`, `production`, `warehouse`, `office`, `virtual`.
- Every organization receives one initial active site `«مرکز اصلی»` (`branch`) on
  provisioning via `EnsureDefaultSiteTx`, and migration `00058_structure_sites`
  seeds it for pre-existing organizations.
- `structure` is a core module (not gated on any subscribable entitlement), matching
  `identity` and `branding`.
- Permissions registered in the catalog: `structure.sites.read`,
  `structure.sites.manage`.

## Ports & Boundaries (ADR-052)

- `structure` never reads `inventory.locations` SQL. Before deactivating a site, it
  consults `ActiveLocationChecker.HasActiveLocationsForSite` (implemented by
  `inventory.Store`).
- `inventory`, `identity` and other modules never query `structure.sites` SQL; they
  resolve sites through `structure.Port` (`ListSites`, `SiteExists`, `SiteOfLocation`).
  `SiteOfLocation` delegates to `inventory.Store.LocationSite` through `LocationSiteLookup`.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/structure/sites` | `structure.sites.read` | List organization sites (`?include_inactive=true` includes inactive rows) |
| `GET` | `/api/v1/structure/sites/{id}` | `structure.sites.read` | Read one site |
| `POST` | `/api/v1/structure/sites` | `structure.sites.manage` | Create a site |
| `PATCH` | `/api/v1/structure/sites/{id}` | `structure.sites.manage` | Rename a site |
| `PATCH` | `/api/v1/structure/sites/{id}/active` | `structure.sites.manage` | Activate or deactivate a site (refuses deactivation when active locations exist) |
