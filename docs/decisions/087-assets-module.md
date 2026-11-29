---
title: ADR-087 Assets module
description: Durable identifiable assets live in a removable module with its own entitlement, while finance owns all money and inventory keeps interchangeable quantities.
rule: "A separate module with its own entitlement; finance keeps the money, assets keeps the things."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [52, 53, 79, 82, 83, 84, 85, 89]
enforced_by: "planned: apps/api/internal/modules/assets/assets_test.go:TestAssetLifecycle and apps/api/internal/modules/assets/assets_integration_test.go:TestDisabledAssetsModuleLeavesFinanceAndInventoryValid (M5 #457 planned slices 1-7 and exit criterion; slice issue pending)."
scope: clients
tags: [architecture, assets, finance, inventory, modules]
---

# ADR-087: Assets module

## Status

Accepted, 2026-11-28. This ADR records the accepted [assets module design](../design/2026-11-27-assets-module.md#assets-module-اموال-و-تجهیزات) and the finance boundary in [money domain model, section 19](../design/2026-11-26-money-domain-model.md#19-assets).

## Context

Inventory tracks quantities of interchangeable items that are consumed or moved. An asset is an identified durable thing with a custodian, location, status and repair history. Finance owns its acquisition cost and other money facts. Putting assets in either module would mix those responsibilities and make later removal difficult.

The owner requires a separately subscribed module that can be turned off or removed without touching finance or inventory data.

## Decision

### Separate module and explicit classification

Assets are a separate `assets` module with entitlement `assets`. The module uses core sites, locations, parties and files and connects to finance through events and links. It does not become part of inventory or finance. [Section 1](../design/2026-11-27-assets-module.md#1-decision-a-separate-assets-module) defines this boundary.

An asset is used for more than one year, is not consumed or sold, and can be identified by a serial, tag or description such as “the left oven.” The person recording the bill explicitly selects «ثبت به‌عنوان دارایی». Categories of nature `assets` select it by default, but any bill line may be selected or cleared. There is no amount threshold. [Section 2](../design/2026-11-27-assets-module.md#2-asset-or-stock) makes the checkbox, not price, decisive.

Smallwares such as glasses, plates, cutlery and trays remain inventory quantities. Breakage is a `waste` movement with a reason. They use `operating`, or `cost_of_sales` for disposables, never the assets nature.

### Records, units and history

The [entity model](../design/2026-11-27-assets-module.md#3-entities) contains asset classes, assets, append-only asset events and site-based counts with count lines. Assets retain class, tag, identity, site and location, custodian, ownership, acquisition, cost and valuation snapshot, warranty and insurance fields, status, quantity, optional parent and revisions. Asset classes retain useful life, depreciation method, residual percentage and service interval even while depreciation is deferred.

Every asset receives a short tag rendered as a QR label; scanning opens its page for counts and moves. One record per unit is the default. A quantity group is allowed only for identical, low-value items that are never moved individually. A group may split into a new quantity record with history copied by reference. Anything with a serial, warranty or custodian always has quantity one. `parent_asset_id` is reserved for a component replaced or serviced separately.

The [status lifecycle](../design/2026-11-27-assets-module.md#4-status-lifecycle) is fixed:

- `in_service` may move to `in_repair`, `idle`, `disposed` or `lost`.
- `in_repair` may return to `in_service` or become `disposed`; `idle` may return to `in_service` or become `disposed`.
- `disposed` is terminal. `lost` may return to `in_service` when found or become `disposed` when written off.

A site or location move is a `moved` event, not a status. Moving between sites requires permission on both sites or an organization-wide grant. Event kinds cover acquisition, movement, assignment, status change, repair, service, inspection, improvement, valuation, disposal, counting, splitting, merging and editing. Events are append-only; the asset row holds current state and `version`.

### Entry paths and the finance boundary

A selected bill line emits `finance.asset_line.posted`. Assets consumes that event and creates draft assets for a manager to complete with tag, location and serial. A line quantity above one offers one record per unit or one constrained group. The bill has already posted the money with nature `assets`; assets never posts it again. [Section 5](../design/2026-11-27-assets-module.md#5-how-an-asset-enters-the-system) also accepts these paths:

- Opening assets carry an estimated cost and `acquisition = opening`, with an optional finance opening-balance entry.
- An owner contribution uses `owner` nature and `in` direction without moving money. A found asset has no finance effect until valued.
- Leased and landlord-owned items are tracked with empty cost; lease payments remain `operating`.
- An installment purchase records the full acquisition price as asset cost, independently of its payment schedule.

Repair and service bill lines link to the asset, whose page shows cost, provider and date while finance retains the money. A repair that keeps an asset working is `operating`. An improvement that adds life or capacity is `assets` and appends an `improved` event that increases asset cost. The bill line's nature decides. Warranty dates produce a warning on covered repairs, service intervals produce reminders without automatic bills, and insurance premiums remain linked `operating` entries. These are the rules in [section 6](../design/2026-11-27-assets-module.md#6-repairs-service-and-improvements).

### Counts, value and disposal

A count is opened per site and performed by scanning tags or ticking a list. Results are `found`, `missing`, `damaged`, `wrong_location` or `unexpected`. Closing creates shared discrepancy records: missing proposes `lost`, wrong location proposes a move, and damaged proposes `in_repair`. Nothing changes until a manager resolves each discrepancy, and resolutions are events. [Section 7](../design/2026-11-27-assets-module.md#7-asset-count-اموالگردانی) prohibits automatic count corrections.

Cost is the bill line amount plus capitalized improvements, with the acquisition-date valuation snapshot from ADR-085. Depreciation is deferred: v1 shows cost and age only. Useful-life and depreciation fields remain so the ledger can later compute straight-line monthly postings, owned by finance, without changing asset data.

Sale, scrap, donation, supplier return or write-off sets `disposed` with a disposal kind and never deletes history. A sale emits `assets.asset.disposed`; finance proposes an `in` entry of nature `assets` with the buyer as counterparty. Finance computes gain or loss once depreciation exists; until then the report shows sale price against cost. [Section 8](../design/2026-11-27-assets-module.md#8-value-depreciation-and-disposal) defines these rules.

### Permissions, scope and removal

The site-scoped permissions are `assets.read`, `assets.write`, `assets.move`, `assets.dispose`, `assets.counts.manage`, `assets.cost.read`, `assets.classes.manage` and `assets.history.read`, with the responsibilities in [section 9](../design/2026-11-27-assets-module.md#9-permissions). Cost and valuation are masked without `assets.cost.read` under ADR-053.

V1 includes the entitlement, classes, tagged assets, drafts from bill lines, opening import, event history, repair links, warranty and service reminders, disposal-to-finance proposals, and counts with discrepancies. Depreciation postings, insurance claims, lease contracts, label templates, maintenance contracts and asset reports are later scope in [section 10](../design/2026-11-27-assets-module.md#10-scope).

The module can be disabled or removed without changing finance or inventory tables. Bills of nature `assets` remain valid.

## Rejected alternatives

- **Put assets in inventory.** Rejected because per-unit identity, custody, service and status do not belong to interchangeable stock quantities.
- **Put assets in finance.** Rejected because asset location, custody, movement and counting are not money questions and need different access.
- **Use an amount threshold.** Rejected; durability, identifiability and the recorder's checkbox decide.
- **Let assets post money or counts change assets automatically.** Rejected; finance owns money, and count discrepancies require managed resolution.
- **Delete disposed assets or require depreciation in v1.** Rejected because disposal history remains readable and depreciation fields can precede the deferred engine.

## Consequences

- Finance and assets each commit their own facts and communicate through events and links; assets never creates money postings.
- Managers must complete draft identity and location data after an asset-bearing bill posts.
- Bulk groups stay constrained so serial, warranty, custodian and independent movement rules cannot be bypassed.
- Site moves require access on both sites, and count discrepancies remain pending until resolved.
- Disabling the entitlement or removing the module leaves finance and inventory records intact.
