# Structure module

`internal/modules/structure` owns core organization structure: sites («مرکز»,
[ADR-080](../../../../docs/decisions/080-sites.md)) and business-day cut-off settings
(Money doc §17, §21; owner answer 25).

## Ownership

- Schema `structure` holds:
  - `structure.sites` (`id`, `org_id`, `name`, `type`, `active`,
    `business_day_cutoff` nullable `time` override, `created_at`, `updated_at`),
    isolated per tenant with forced row-level security (`app.org_id`).
  - `structure.org_settings` (`org_id`, `business_day_cutoff` `time` defaulting to
    `04:00:00`, `created_at`, `updated_at`), isolated per tenant with forced
    row-level security (`app.org_id`). When no row exists for an organization, the
    effective default cut-off is `04:00`.
- Closed site types: `branch`, `production`, `warehouse`, `office`, `virtual`.
- Every organization receives one initial active site `«مرکز اصلی»` (`branch`) on
  provisioning via `EnsureDefaultSiteTx`, and migration `00058_structure_sites`
  seeds it for pre-existing organizations.
- `structure` is a core module (not gated on any subscribable entitlement), matching
  `identity` and `branding`.
- Permissions registered in the catalog: `structure.sites.read`,
  `structure.sites.manage`.
- Changes to organization `business_day_cutoff` (`structure.settings.updated`) and
  per-site `business_day_cutoff` overrides (`structure.site.cutoff_updated`) are
  recorded inside the same transaction in `identity.iam_audit` via `iamaudit.InsertTx`.

## Ports & Boundaries (ADR-052)

- `structure` never reads `inventory.locations` SQL. Before deactivating a site, it
  consults `ActiveLocationChecker.HasActiveLocationsForSite` (implemented by
  `inventory.Store`).
- `inventory`, `identity`, `sales`, `finance` and other modules never query
  `structure.sites` or `structure.org_settings` SQL; they resolve sites and
  effective business-day cut-offs through `structure.Port` (`ListSites`,
  `SiteExists`, `SiteOfLocation`, `LocationsOfSite`, `BusinessDayCutoff`,
  `BusinessDateForSite`). `SiteOfLocation` delegates to `inventory.Store.LocationSite`
  through `LocationSiteLookup`.
- Pure Tehran (`Asia/Tehran`, +03:30) civil business-date calculation lives in
  `internal/platform/businessday`.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/structure/settings` | `structure.sites.read` (org-wide or any site scope) | Read organization structure settings (`business_day_cutoff`, default `"04:00"`) |
| `PATCH` | `/api/v1/structure/settings` | `structure.sites.manage` (org-wide) | Update organization `business_day_cutoff` (`"HH:MM"`), audited |
| `GET` | `/api/v1/structure/sites` | `structure.sites.read` | List organization sites (`?include_inactive=true` includes inactive rows) |
| `GET` | `/api/v1/structure/sites/{id}` | `structure.sites.read` | Read one site |
| `POST` | `/api/v1/structure/sites` | `structure.sites.manage` | Create a site (with optional `business_day_cutoff`) |
| `PATCH` | `/api/v1/structure/sites/{id}` | `structure.sites.manage` | Rename a site and/or set or clear (`null`) its `business_day_cutoff` override |
| `PATCH` | `/api/v1/structure/sites/{id}/active` | `structure.sites.manage` | Activate or deactivate a site (refuses deactivation when active locations exist) |
