---
title: Assets module — equipment and fixed assets
status: proposed
date: 2026-11-27
owner_review: pending
scope: falak (new module `assets`)
related: 2026-11-26-money-domain-model.md, 2026-11-27-iam-design.md, ADR-052
---

# Assets module («اموال و تجهیزات»)

Status: **proposed**. Nothing is built. The owner asked to track equipment and other assets, and to remove or change the module later if tenants reject it (2026-11-27). This document is the module's design; the money domain model (section 19) states what finance relies on.


## 1. Decision: a separate `assets` module

Assets (اموال و تجهیزات) are a **separate module with its own entitlement `assets`**, built on the
core services (sites «مرکز», locations, parties, files) and linked to finance through events and
links, like inventory.

| Option | Verdict |
| --- | --- |
| Inside inventory | Rejected. Inventory tracks **quantities** of interchangeable items that are consumed (`receive`, `transfer`, `waste`, `consume`, `adjust` on `stock_movements`). An asset is **one identified thing** that is used, not consumed: it has a serial, a custodian, a repair history, a status and a value that falls over time. Forcing that into `items` + balances would add per-unit columns that every stock item ignores, and every stock screen would need "but not for assets" rules. |
| Inside finance | Rejected. Finance owns money. "Where is the second fridge, who has it, when was it last serviced" is not a money question, and staff who should never see finance need to move and count assets. |
| Separate module | **Chosen.** Small, clear boundary; sold separately or bundled; can be refactored or removed if owners reject it without touching inventory or finance tables (ADR-052). |

**Smallwares stay in inventory.** Glasses, plates, cutlery, trays and similar cheap, interchangeable
items are inventory items counted by quantity; breakage is a `waste` movement with a reason. They
are bought with the `operating` nature (or `cost_of_sales` for disposables), never as assets.

## 2. Asset or stock?

Something is an **asset** when all of these hold; otherwise it is stock or a cost:

1. It is used for more than one year and not consumed or sold.
2. It can be told apart from others of its kind (serial, tag, or simply "the left oven").
3. Its cost is at or above the organization's **capitalization threshold** (a setting, default
   10,000,000 toman; the restaurant template proposes it, the owner can change it).

Below the threshold the purchase is an `operating` cost even if it lasts years (a 300,000 toman
ladle). The threshold only drives a suggestion; the person recording the bill decides.

## 3. Entities

```text
asset_classes(id, org_id, name, parent_id?, useful_life_months?, depreciation_method: none|straight_line,
              residual_percent?, service_interval_days?, is_active)          -- «گروه اموال»: یخچال، اجاق، مبلمان
assets(id, org_id, class_id, code (tag), name, brand?, model?, serial?,
       site_id, location_id?, custodian_party_id?,                           -- «مرکز»، «مکان»، «تحویل‌گیرنده»
       ownership: owned|leased|landlord|owner_lent,
       acquired_on, acquisition: purchase|opening|owner_contribution|donation|found|improvement_of?,
       cost_minor_units?, valuation_snapshot?,                               -- money doc section 16
       warranty_until?, insured_until?, insurance_ref?,
       status, status_at, quantity (default 1), parent_asset_id?, notes, extras, version)
asset_events(id, org_id, asset_id, kind, occurred_at, actor_subject, from_*, to_*, amount_minor_units?,
             party_id?, note, source_module?, source_type?, source_id?)      -- append-only history
asset_counts(id, org_id, site_id, started_at, closed_at, status)             -- «اموال‌گردانی»
asset_count_lines(count_id, asset_id, result: found|missing|damaged|wrong_location|unexpected, note, photo)
attachments                                                                  -- core: invoice, photo, warranty card
links                                                                        -- assets.links (money doc section 12)
```

- **Tag (برچسب اموال).** Every asset gets a short code (`AST-0042`) printed as a QR label. Scanning it
  on a phone opens the asset page; that is how counts and moves stay fast for shift staff.
- **Bulk assets.** Decision: **one record per unit by default; an optional `quantity` for groups of
  identical, low-value, never-individually-moved items** (20 identical dining chairs bought on one
  bill). A group can be **split** later (move 4 chairs to the other branch → a new record with
  quantity 4, history copied by reference). Anything with a serial, a warranty, or a custodian is
  always quantity 1.
- **Components.** `parent_asset_id` links a part to its whole (compressor of a walk-in cold room) only
  when the part is replaced or serviced separately.

## 4. Status lifecycle

| Status | fa | Means | Next |
| --- | --- | --- | --- |
| `in_service` | در حال استفاده | Working at its site and location. | `in_repair`, `idle`, `disposed`, `lost` |
| `in_repair` | در تعمیر | At a repairer or out of order. | `in_service`, `disposed` |
| `idle` | بلااستفاده | Working but stored. | `in_service`, `disposed` |
| `disposed` | واگذارشده | Sold, scrapped, donated or returned (`disposal_kind`). Terminal. | — |
| `lost` | مفقود | Missing after a count or report. | `in_service` (found), `disposed` (written off) |

A move between sites is not a status; it is a `moved` event that changes `site_id` and
`location_id`. A move to another site needs a permission on both sites (or an organization-wide
grant).

Event kinds (`asset_events.kind`): `acquired`, `moved`, `assigned` (custodian), `status_changed`,
`repaired`, `serviced`, `inspected`, `improved`, `valued`, `disposed`, `counted`, `split`, `merged`,
`edited`. Events are append-only; the asset row is the current state and carries `version`
(the shared revisions pattern, money doc section 13).

## 5. How an asset enters the system

| Path | How | Finance effect |
| --- | --- | --- |
| **From a bill** | A bill line in a category of nature `assets` (or any line with "ثبت به‌عنوان دارایی" ticked) emits `finance.asset_line.posted`; the assets module creates **draft assets** («دارایی ثبت‌نشده») for a manager to complete (tag, location, serial). Quantity on the line > 1 offers "one per unit" or "one group". | Already posted by the bill (nature `assets`). |
| **Opening** | Assets that exist on the day the tenant starts: entered or imported with an estimated cost and `acquisition = opening`. | Optional opening balance entry. |
| **Owner contribution** | The owner brings their own espresso machine. | `owner` nature, `in` direction (contribution), no money moved. |
| **Found** | Found in a count with no record. | None until valued; flagged in the count. |
| **Leased / landlord's** | Recorded for tracking only (`ownership = leased|landlord`), cost empty. | None. Lease payments stay `operating`. |

Installment purchase: the bill is one obligation with a schedule (money doc section 6); the asset's cost is the
full price at acquisition, independent of how it is paid.

## 6. Repairs, service and improvements

- A repair or service bill line can name an asset (`links`: `repairs` relation). The asset page lists
  every repair with its cost, provider and date; finance keeps the money.
- **Repair** (keeps it working) is `operating`. **Improvement** (adds life or capacity, for example
  a new compressor that doubles life) is `assets` and is recorded as an `improved` event that adds to
  the asset's cost. The bill line's nature decides; the assets module never posts money.
- **Warranty:** `warranty_until`; a repair during warranty shows a warning «زیر گارانتی» with the
  seller's party.
- **Service schedule:** `service_interval_days` on the class (or the asset) creates reminders on the
  module home: «سرویس هود آشپزخانه ۱۲ روز دیگر». No automatic bills.
- **Insurance:** `insured_until` and a reference; the premium is an `operating` entry (category
  «بیمه اموال») linked to the assets it covers.

## 7. Asset count (اموال‌گردانی)

A count is opened per site. Staff scan tags or tick from a list. Each asset gets `found`,
`missing`, `damaged` or `wrong_location`; a scanned tag that is not in the site's list is
`unexpected`. Closing the count produces **discrepancies** (the shared discrepancy entity, money doc section 15): missing →
proposes `lost`, wrong location → proposes a `moved` event, damaged → proposes `in_repair`.
Nothing changes until a manager resolves each one; resolutions are events.

## 8. Value, depreciation and disposal

- **Cost** is the bill line amount (plus capitalized improvements), with the valuation snapshot of
  the acquisition date (money doc section 16), so the owner sees "bought for 200,000,000 toman, which was about
  N USD and M grams of gold then".
- **Depreciation is deferred.** v1 shows cost and age only. The class carries `useful_life_months`
  and `depreciation_method` now so straight-line depreciation can be computed later by the ledger
  (monthly postings, finance owns them) without changing asset data.
- **Disposal:** sale, scrap, donation, return to supplier or write-off sets `disposed` with
  `disposal_kind`. A sale emits `assets.asset.disposed`; finance proposes an `in` entry of nature
  `assets` (asset sale, «فروش زیرساخت / تجهیزات») with the buyer as counterparty. Gain or loss
  (sale price minus book value) is computed by finance once depreciation exists; until then the
  report shows sale price against cost.
- Disposal never deletes the asset; history stays readable.

## 9. Permissions

| Permission | Purpose |
| --- | --- |
| `assets.read` | See assets of the scoped sites. |
| `assets.write` | Create, edit, complete drafts. |
| `assets.move` | Move and assign custodians (shift staff may hold only this plus read). |
| `assets.dispose` | Dispose or write off. |
| `assets.counts.manage` | Open and close counts; resolve discrepancies. |
| `assets.cost.read` | See cost and valuation (masked otherwise, ADR-053 rule; catalog in the IAM doc). |
| `assets.classes.manage` | Asset classes, useful life, service intervals. |
| `assets.history.read` | Event history. |

All are site-scoped like the rest of the design.

## 10. Scope

- **v1:** module and entitlement; asset classes; assets with tag/QR, site, location, custodian,
  status; drafts from bill lines; opening import; events and history; repair links; warranty and
  service reminders; disposal → finance proposal; counts with discrepancies.
- **Later:** depreciation postings; insurance claims; lease contracts; label printing templates;
  maintenance contracts with providers; asset reports by class and site.
