---
id: assets/assets-list-and-detail
module: assets
personas: [owner, admin, site_manager, staff, developer]
devices: [phone, tablet, desktop]
routes: [/assets, /assets/[id], /assets/counts]   # web routes (inferred); API under /api/v1/assets
permissions:
  - assets.read
  - assets.write
  - assets.move
  - assets.dispose
  - assets.counts.manage
  - assets.cost.read
  - assets.classes.manage
  - assets.history.read
entitlement: none   # (inferred) no apps/web/src/modules/assets/manifest.ts yet
status: draft
---

# Assets list, detail, drafts, and physical counts (اموال و اموال‌گردانی)

> Draft flow spec derived from the merged Go backend (`apps/api/internal/modules/assets/`). Web routes and UI layout details marked `(inferred)` await owner review and approval before UI implementation.

## Job
Track fixed assets across sites—from asset classes and manual or bill-driven registration, through moves, status changes, and disposals, to periodic physical counts and repair/improvement bill links.

## Entry points
- App navigation -> Assets (`/assets`) (inferred).
- QR tag scan -> `GET /api/v1/assets/scan?code=<code>` -> navigates to `/assets/[id]` (`qr_payload.path`) (inferred).
- Bill-driven asset drafts queue (`/assets/drafts` or drafts tab on `/assets`) (inferred) -> `GET /api/v1/assets/drafts`.
- Needs-attention / reminders -> `GET /api/v1/assets/reminders?within_days=30` (inferred).
- Physical counts -> `/assets/counts` (inferred) -> `GET /api/v1/assets/counts`.

## Steps

### 1. Manage asset classes (گروه‌های اموال)
1. List classes via `GET /api/v1/assets/classes?include_inactive=false` (`assets.read`).
2. Users with `assets.classes.manage` (org-scoped) create a class via `POST /api/v1/assets/classes` with:
   - `name` (required, 1–120 chars)
   - `depreciation_method`: `none` (default) or `straight_line`
   - `useful_life_months` (nullable, 1–1200)
   - `residual_percent` (nullable, 0–100)
   - `service_interval_days` (nullable, 1–36500)
   - `is_active` (bool, default `true`)
3. Edit a class via `PATCH /api/v1/assets/classes/:id` (`assets.classes.manage`). Absent fields keep their value; explicit `null` clears nullable fields.

### 2. Browse assets and scan QR tags
1. List assets via `GET /api/v1/assets?page=&page_size=&site_id=&class_id=&status=` (`assets.read`, site-scoped).
2. Filter by `site_id`, `class_id`, and `status` (`in_service`, `in_repair`, `idle`, `disposed`, `lost`).
3. Scan a tag via `GET /api/v1/assets/scan?code=<code>` (`assets.read`). Unknown codes and assets outside the caller's permitted sites both return `404` (`asset_not_found`) so site existence cannot be probed.
4. Open an asset detail via `GET /api/v1/assets/:id` (`assets.read` on the asset's `site_id`). Responses include `qr_payload` (`{"code": ..., "path": "/assets/<id>"}`).

### 3. Register an asset manually
1. Users with `assets.write` on the target `site_id` submit `POST /api/v1/assets` with required fields:
   - `class_id`, `code` (1–40 chars, unique per org), `name` (1–160 chars), `site_id`
   - `ownership`: `owned` | `leased` | `landlord` | `owner_lent`
   - `acquired_on`: `YYYY-MM-DD`
   - `acquisition`: `purchase` | `opening` | `owner_contribution` | `donation` | `found`
2. Optional fields: `brand`, `model`, `serial`, `location_label`, `custodian_party_id`, `cost_minor_units` (non-negative integer; setting it requires `assets.cost.read` on `site_id`), `quantity` (integer >= 1, default `1`), `warranty_until`, `insured_until`, `insurance_ref`, `notes`.
3. Server creates the asset with `status = in_service` and appends an `acquired` event.
4. Edit details later via `PATCH /api/v1/assets/:id` (`assets.write`, plus `assets.cost.read` if `cost_minor_units` is sent). Supports `expected_version` for optimistic concurrency and optional `note`. Site, location, custodian, and status cannot be changed via `PATCH`.

### 4. Complete or dismiss bill-driven drafts (دارایی‌های ثبت‌نشده)
1. Finance bill lines marked for asset registration (`finance.asset_line.posted`) create `open` drafts (`Draft` with `source_expense_id`, `source_line_id`, `unit_index`, `site_id`, `description`, `quantity`, `split`, `cost_minor_units`, `currency_code`, `acquired_on`, `seller_party_id`).
2. List drafts via `GET /api/v1/assets/drafts` (`assets.read`, site-scoped).
3. Users with `assets.write` on `draft.site_id` complete a draft via `POST /api/v1/assets/drafts/:id/complete` with required `class_id` and optional `name`, `brand`, `model`, `serial`, `location_label`, `custodian_party_id`, `warranty_until`. Server assigns `code` automatically, copies `cost_minor_units` and `site_id` from the draft, creates the `Asset`, and marks the draft `completed`.
4. Alternatively, dismiss an open draft via `POST /api/v1/assets/drafts/:id/dismiss` (`assets.write` on `draft.site_id`), marking it `dismissed`.
5. If the source bill is voided, open drafts become `unlinked`.

### 5. Move or assign custodian
1. Users with `assets.move` on the asset's current `site_id` submit `POST /api/v1/assets/:id/move` with optional `to_site_id`, `location_label`, `custodian_party_id`, `note`, and `expected_version`.
2. Moving to another site (`to_site_id != current.site_id`) requires `assets.move` on **both** the source and destination sites. If `location_label` is omitted on a cross-site move, `location_label` is cleared (`null`).

### 6. Change status and dispose
1. Submit `POST /api/v1/assets/:id/status` with `to_status` (`in_service`, `in_repair`, `idle`, `disposed`, `lost`), optional `note`, and `expected_version`.
   - `to_status = disposed` requires `assets.dispose` on `site_id` and a valid `disposal_kind`: `sale` | `scrap` | `donation` | `return_to_supplier` | `write_off`.
   - All other transitions require `assets.write` on `site_id`.
2. When `disposal_kind = sale`, optional `sale_amount_minor_units` (whole non-negative integer string) and `buyer_party_id` may be supplied; a priced sale emits `assets.asset.disposed` so finance creates a draft `in` entry (assets never posts money directly).
3. Allowed lifecycle transitions:
   - `in_service` -> `in_repair` | `idle` | `disposed` | `lost`
   - `in_repair` -> `in_service` | `disposed`
   - `idle` -> `in_service` | `disposed`
   - `lost` -> `in_service` | `disposed`
   - `disposed` -> terminal (no further transitions)

### 7. View bill links, history, and reminders
1. Bill links: `GET /api/v1/assets/:id/links` (`assets.read` on `site_id`) returns links with `relation` (`acquired_from`, `repairs`, `improves`), `remote_expense_id`, `remote_line_id`, `amount_minor_units` (masked without `assets.cost.read`), `occurred_on`, `party_id`, `warranty_covered` (true on `repairs` where `occurred_on <= warranty_until`), `unlinked_at`, and `unlinked_reason`.
2. History: `GET /api/v1/assets/:id/events` (`assets.history.read`) returns append-only events (`acquired`, `edited`, `moved`, `assigned`, `status_changed`, `disposed`, `repaired`, `improved`, `serviced`, `unlinked`, `completed`). `GET /api/v1/assets/:id/revisions` (`assets.history.read`) returns version revisions (cost masked without `assets.cost.read`).
3. Reminders: `GET /api/v1/assets/reminders?within_days=30` (`assets.read`, `within_days` 1–365) returns upcoming warranty end and service due dates across permitted sites.

### 8. Physical counts (اموال‌گردانی)
1. List counts via `GET /api/v1/assets/counts?site_id=` (`assets.read`, site-scoped).
2. Users with `assets.counts.manage` on `site_id` open a count via `POST /api/v1/assets/counts` (`{"site_id": "<uuid>"}`). Only one `open` count is allowed per site at a time.
3. Inspect a count and its lines via `GET /api/v1/assets/counts/:id` (`assets.read` on `count.site_id`).
4. Record or update a count line via `POST /api/v1/assets/counts/:id/lines` (`assets.counts.manage` on `count.site_id`) with `asset_id`, `result` (`found` | `missing` | `damaged` | `wrong_location` | `unexpected`), optional `note` (<= 1000 chars), and optional `found_location_label` (<= 120 chars).
5. Close the count via `POST /api/v1/assets/counts/:id/close` (`assets.counts.manage` on `count.site_id`). Closing automatically records `missing` for any expected asset at that site without a line, opens discrepancies for non-`found` lines, and returns `opened_discrepancies`.
6. Each non-`found` line carries a `proposed_resolution` (`missing` -> `lost`, `damaged` -> `in_repair`, `wrong_location` -> `moved`, `unexpected` -> `none`) and `discrepancy_id`. The asset itself does not change until a manager resolves the discrepancy with `corrected`.

## States
- **Loading:** List, detail, drafts, and counts views show skeletons (inferred).
- **Empty:** No assets, no open drafts, no reminders, or no counts show domain empty states (inferred).
- **Cost masked:** Without `assets.cost.read` on the asset/draft `site_id`, `cost_minor_units` (and `amount_minor_units` on links) is `null` and `cost_masked = true`; write/patch of `cost_minor_units` is forbidden (`403`).
- **Draft states:** `open`, `completed`, `dismissed`, `unlinked`. Completing or dismissing a non-`open` draft returns `409`.
- **Asset lifecycle states:** `in_service`, `in_repair`, `idle`, `disposed`, `lost`.
- **Count states:** `open`, `closed`. Recording lines on a `closed` count returns `409` (`asset_count_not_open`).
- **Error:**
  - `400` `invalid_body` / `invalid_id` / `invalid_date` / `asset_disposal_kind_required` / `asset_invalid_unit` / `asset_invalid_status` / `asset_count_line_invalid`
  - `403` missing site-scoped permission (structured 403 with `missing_permission`)
  - `404` `asset_not_found`, `asset_class_not_found`, `site_not_found`, `asset_custodian_not_found`, `asset_count_not_found`
  - `409` `asset_code_taken`, `asset_version_conflict`, `asset_invalid_transition`, `asset_count_not_open`, `asset_count_already_open`, draft not open (`invalid_request`)

## Rules
- `quantity > 1` is refused (`400` `asset_invalid_unit`) if the asset has a `serial`, `custodian_party_id`, or `warranty_until`; those require single units (`quantity = 1`).
- `sale_amount_minor_units` is only valid when `disposal_kind == "sale"`.
- Cross-site `move` requires `assets.move` on both source and destination sites.
- Cost visibility and cost editing are strictly gated by `assets.cost.read` on the asset's `site_id`.
- Only one `open` physical count per site is permitted (`409` `asset_count_already_open`).
- Closing a physical count opens discrepancies for non-`found` lines without mutating the asset until discrepancy resolution (`corrected`).

## Acceptance
- Given a user without `assets.cost.read`, when they view an asset or its bill links, then `cost_minor_units` / `amount_minor_units` is `null` and `cost_masked` is `true`.
- Given an open draft from a finance bill, when a user with `assets.write` submits `POST /api/v1/assets/drafts/:id/complete` with a valid `class_id`, then an `Asset` is created with a server-assigned `code` and the draft becomes `completed`.
- Given an asset in `in_service`, when a user with `assets.dispose` submits `POST /api/v1/assets/:id/status` with `to_status: "disposed"` and `disposal_kind: "sale"`, then the asset moves to terminal `disposed` and further status transitions return `409`.
- Given an open count for a site, when a user with `assets.counts.manage` tries to open a second count for the same site, then the server returns `409` (`asset_count_already_open`).
- Given a closed count with `missing`, `damaged`, or `wrong_location` lines, when the count closes, then discrepancies are opened with `proposed_resolution` (`lost`, `in_repair`, `moved`) and `opened_discrepancies` reflects the count.

## Screens
- `/assets` at 390, 768, 1440 (inferred)
- `/assets/[id]` at 390, 768, 1440 (inferred)
- `/assets/counts` at 390, 768, 1440 (inferred)
- Storybook: `none yet`

## Open questions
- Should asset classes (`/assets/classes`), bill-driven drafts (`/assets/drafts`), and reminders live as tabs/sheets inside `/assets` or as dedicated sub-routes?
- Should QR tag printing/export be part of `/assets/[id]` detail header or a bulk action from `/assets`?
- Which asset fields should be shown in the mobile card summary at 390 px (e.g., `code`, `name`, `status`, `site`, `location_label`)?
