# Assets

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file covers the assets module: the register of equipment and fixed assets, their status and moves, disposal, counts, reminders, the QR scan, and the link to money. The assets module has an API. It has no web pages yet. Its entitlement key is `assets` (`apps/api/internal/modules/entitlements/entitlements.go`), and its routes are mounted at `apps/api/internal/httpapi/routes.go:841`.

The design is in `docs/design/2026-11-27-assets-module.md`. The owner accepted it on 2026-11-28 (`docs/ui/decisions.md`). This file describes what the code does.

## What an asset is

An asset is one tagged item the business owns: a machine, a fridge, a vehicle, a piece of furniture. Each asset has:

- a class (its type, for example equipment), with a depreciation method,
- a code (its tag), shown in a QR label,
- a site and, where set, a location,
- a status,
- a cost (shown only to people with `assets.cost.read`).

Routes: `apps/api/internal/modules/assets/handler.go:34-60`.

## Classes

A class groups assets of one kind. Classes are org-wide.

- Creating and changing a class needs `assets.classes.manage` (`handler.go:36` and `:38`). Reading needs `assets.read`.
- A class's depreciation method is `none` or `straight_line` (`handler.go:200-203`). Default is `none` (`handler.go:156`).

Gap. The depreciation method is stored, but no depreciation calculation was found in the code reviewed. See [known-gaps.md](known-gaps.md).

## Status

| Status | Can move to |
| --- | --- |
| `in_service` | `in_repair`, `idle`, `disposed`, `lost` |
| `in_repair` | `in_service`, `disposed` |
| `idle` | `in_service`, `disposed` |
| `lost` | `in_service`, `disposed` |
| `disposed` | Nothing. Terminal. |

Source: `apps/api/internal/modules/assets/status.go:12-39` (`transitions`). A status never moves to itself. A move the table does not allow is refused with `ErrInvalidTransition`.

Permission for a status change: `assets.write` or `assets.dispose`. Either one is enough. The route checks the two with an any-of rule (`handler.go:57`). The route does not check disposal on its own, so a holder of `assets.write` can set a status. Whether that is intended is not recorded. See [open-decisions.md](open-decisions.md).

## Moves

Moving an asset from one location to another needs `assets.move` (`handler.go:56`). Events are listed at `/:id/events`, which needs `assets.history.read` (`handler.go:59`).

## Disposal

Disposal ends an asset's life. Disposal needs a kind:

| Kind | Meaning |
| --- | --- |
| `sale` | Sold. May carry a sale price and a buyer. |
| `scrap` | Thrown away or broken beyond use. |
| `donation` | Given away. |
| `return_to_supplier` | Sent back to the supplier. |
| `write_off` | Removed from the books without a sale. |

Source: `apps/api/internal/modules/assets/status.go:23-27`. The API refuses a disposal with no kind (`ErrDisposalKindRequired`, `handler.go:91-92`).

### Sale price

A sale price is accepted only with the `sale` kind. Any other kind with a price is refused (`disposalSale`, `bill_handler.go:236-242`). A buyer must be a party of the organization.

### What disposal does to money

The assets module never writes money. Its rule is written in the code:

1. Disposal publishes an event, `assets.asset.disposed` (`apps/api/internal/modules/assets/bill.go:31`, published at `bill.go:916-954`).
2. The finance module receives it. It creates a draft only when the disposal is a `sale` with a positive amount. The draft is in the `assets`, `sales` or `other_income` nature (`ApplyAssetDisposed`, `apps/api/internal/modules/expenses/asset_lines.go:492-585`).
3. The draft is not posted by the assets module. A person completes or dismisses it (`/drafts/:id/complete` and `/drafts/:id/dismiss`, `handler.go:47-48`; both need `assets.write`).

The finance module refuses asset flags on the lines of an asset sale. An entry in money never registers or links assets (`refuseAssetSaleLines`, `asset_lines.go:296-310`).

## Asset lines on expenses

A purchase line can register a new asset. The owner answered on 2026-11-28 that a purchase is marked with a «ثبت به‌عنوان دارایی» checkbox, with no amount limit (`docs/ui/decisions.md`).

- A line that names an asset must name one the caller may see. Otherwise it fails with a `module_not_enabled` or not-found refusal (`apps/api/internal/modules/expenses/asset_lines.go:124, 171, 178`).
- A line for the assets module is refused when the module is not enabled (`ErrAssetsModuleNotEnabled`, `asset_lines.go:59-61`).

## Cost masking

An asset's cost is removed from the response unless the caller has `assets.cost.read` (`maskAsset`, `apps/api/internal/modules/assets/access.go:74-82`). Owner, admin, developer, site manager and accountant hold it (matrix). Cashier, supervisor and staff do not.

## Site scope

Asset lists are limited to the sites the caller may use (`assetQueryScopes`, `siteScopeFor`, `apps/api/internal/modules/assets/access.go:33-48`).

## Counts

A count checks that the assets on record are at a site.

1. Open a count. Only one count may be open per site (`OpenCount`, `apps/api/internal/modules/assets/counts_store.go:112-126`). Needs `assets.counts.manage`.
2. Record a line for each asset found (`RecordCountLine`, `counts_store.go:130-190`).
3. Close the count (`CloseCount`, `counts_store.go:201-206`). The close lists missing assets and discrepancies. The count's discrepancies are opened in the discrepancy module (`AssetCounts`, `apps/api/internal/httpapi/routes.go:84`).
4. Resolutions are applied to the assets (`ApplyCountResolutionTx`, `counts_store.go:278-284`).

Routes: `handler.go:40-44` (list, open, read, record line, close).

## Reminders

Reminders warn about dates that are coming up:

- warranty end,
- service due.

Source: `apps/api/internal/modules/assets/bill.go:878-910`. The list is at `/reminders`, with a `within_days` window (`bill_handler.go:207-226`). Needs `assets.read`.

## QR scan

Each asset has a QR label. The payload is JSON with the asset's code and a path (`/assets/<id>`). It is built by `qrPayloadFor` and does not depend on cost or site masking (`apps/api/internal/modules/assets/qr.go:5-22`).

The scan route is `GET /scan` (`handler.go:51`). It needs a `code`. Without it the request is refused (`scanAsset`, `handler.go:564-585`). An asset outside the caller's sites is answered with 404, so the caller cannot tell it exists.

## Permissions

| Permission | Who holds it (matrix) |
| --- | --- |
| `assets.read` | Owner, admin, developer, site manager, accountant, supervisor |
| `assets.write` | Owner, admin, developer, site manager |
| `assets.move` | Owner, admin, developer, site manager, supervisor |
| `assets.dispose` | Owner, admin, developer, site manager |
| `assets.counts.manage` | Owner, admin, developer, site manager |
| `assets.history.read` | Owner, admin, developer, site manager, accountant, supervisor |
| `assets.cost.read` | Owner, admin, developer, site manager, accountant |
| `assets.classes.manage` | Owner, admin, developer |

Source: the matrix in [permissions-visibility.md](permissions-visibility.md), generated from `apps/api/internal/modules/identity/permissions.go`.

## Open questions

- Depreciation calculation (stored but not computed). See [known-gaps.md](known-gaps.md).
- Web pages for assets. See [known-gaps.md](known-gaps.md).
