# Assets module

The assets module («اموال و تجهیزات») keeps asset classes and tagged assets per
site, moves them, changes their status and reads their history. Design:
[`docs/design/2026-11-27-assets-module.md`](../../../../docs/design/2026-11-27-assets-module.md).

## Scope of this slice

In: classes, assets (tag code, serial, site, location label, custodian, ownership,
acquisition, optional cost, quantity), the status lifecycle, moves with custodian
assignment, append-only `asset_events`, revisions through the shared Recorder,
cost masking and site-scoped reads.

Counts («اموال‌گردانی») are in this slice too; see the Counts section.

Out (later slices): bill-line drafts, repairs, disposal proposals to finance,
depreciation, attachments.

## Entitlement and permissions

- Entitlement `assets` (`entitlements.ModuleAssets`). Routes sit under
  `/api/v1/assets` behind `RequireModule`; turning it off answers
  `403 module_not_enabled` there and leaves inventory and finance untouched.
  Migration `00089` adds `assets` to the `pilot` plan. It inserts no
  `org_modules` rows, so organizations that already exist do not have the module
  until someone enables it for them.
- Permissions (`identity.PermAssets*`): `assets.read`, `assets.write`,
  `assets.move`, `assets.dispose`, `assets.counts.manage`, `assets.cost.read`,
  `assets.classes.manage`, `assets.history.read`. `assets.counts.manage` opens,
  records into and closes counts, and resolves their discrepancies.
- System roles: Owner and Admin and Developer hold all eight; Site manager holds
  all except `assets.classes.manage`; Accountant holds read, cost and history;
  Supervisor holds read, move and history; Cashier and Staff hold none.

## Data

Schema `assets`, migration `00089_assets.sql`:

- `asset_classes`: name, useful life, depreciation method (`none` or
  `straight_line`, stored only), residual percent, service interval, active flag.
- `assets`: class, unique `code` per organization, site (FK to `structure.sites`),
  free-text `location_label`, custodian (FK to `parties.parties`), ownership,
  acquisition, `cost_minor_units`, `quantity`, warranty and insurance dates, status,
  `status_at`, `disposal_kind`, version. Check constraints enforce the disposal
  pairing and that a unit above one has no serial, custodian or warranty.
- `asset_events`: append-only history (trigger refuses UPDATE and DELETE).
- `asset_revisions`: append-only revisions written by
  `platform/revisions.Recorder` (`created`, `updated`); `version` on `assets`
  is the latest revision.

RLS is forced on every table with `org_id = current_setting('app.org_id')`.

## Status lifecycle

`in_service` → `in_repair`, `idle`, `disposed`, `lost`; `in_repair`, `idle` and
`lost` → `in_service` or `disposed`; `disposed` is terminal. The rule is the pure
function `CheckTransition` in `status.go`; `status_test.go` covers all 25 pairs.
Disposing needs a `disposal_kind`.

## Routes and checks

- Reads need `assets.read` on the asset's site. List filters silently to the
  sites the caller may read; a single asset on another site answers 403.
- Create needs `assets.write` on the target site; a cost needs `assets.cost.read`.
- PATCH edits details only. Site, location, custodian and status change through
  `/move` and `/status`.
- A move to another site needs `assets.move` on both sites.
- Disposing needs `assets.dispose`; other status changes need `assets.write`.
- History and revisions need `assets.history.read`.
- Cost is `null` with `cost_masked: true` for callers without `assets.cost.read`
  on the site, in asset responses and in revision snapshots and changes.

## Choices

- Location is a free-text label, not a foreign key: the inventory `locations`
  table belongs to another module and no core locations port exists yet. Easy to
  replace with an id plus a port later.
- Classes are flat in v1; `parent_id` is not stored.
- Codes are entered by the caller and unique per organization.
- Revisions cover assets only; class edits are not revisioned.
- Concurrency: `expected_version` is optional on every write and conflicts with 409.
- Site and custodian existence are checked through the `SiteReader` and
  `PartyReader` ports wired in `httpapi`.

## Counts

Schema tables `asset_counts` and `asset_count_lines` (migration `00092`). Design
section 7 in the design doc.

- `POST /assets/counts {site_id}` opens a count. One open count per site; a second one
  answers 409 `asset_count_already_open`. Needs `assets.counts.manage` on the site.
- `POST /assets/counts/{id}/lines {asset_id, result, note?, found_location_label?}`
  records or replaces the line for one asset while the count is open. An asset at the
  count's site takes `found`, `missing`, `damaged` or `wrong_location` (the last one
  needs `found_location_label`). An asset at another site takes `unexpected` only.
  Recording needs `assets.counts.manage` on the count's site. Staff hold no assets
  permission, so staff cannot record yet (see Choices).
- `POST /assets/counts/{id}/close` closes the count. Inside one transaction it takes the
  count row lock, adds a `missing` line for every asset at the site in service, idle or in
  repair with no line, and opens one discrepancy (kind `asset_count_difference`, source
  ref `assets/asset_count_line`) per line that is not `found`. A second close, sequential
  or concurrent, answers 200 with `opened_discrepancies: 0` and creates nothing.
- `GET /assets/counts`, `GET /assets/counts/{id}` read counts. Each line carries
  `proposed_resolution` (`lost`, `in_repair`, `moved`, `none`) and the `discrepancy_id`
  the close opened.
- Resolution happens in the discrepancies inbox (`POST /discrepancies/{id}/resolve`
  or `/dismiss`). The discrepancies store calls the assets applier inside the same
  transaction (`discrepancies.ResolutionApplier`). The applier needs
  `assets.counts.manage` on the count's site, else 403. Only `corrected` changes an
  asset: `missing` becomes `lost`, `damaged` becomes `in_repair`, `wrong_location` moves
  the asset to the found label. Each change goes through the same code as `/status` and
  `/move`, so it writes the same revision and event rows, and the status rule applies.
  An invalid transition (an idle asset cannot go lost) or an `unexpected` line answers
  409 `discrepancy_resolution_refused`, and nothing commits. Other resolutions change
  nothing.

## Choices (counts)

- Missing lines are computed at close, not at open, so an asset added to the site
  during the count is expected only if it is in service, idle or in repair at close.
- Lost assets are not expected in a count. Finding one shows no discrepancy.
- Line recording uses `assets.counts.manage`, not a staff permission, because no
  existing permission fits. Replace the check in `counts_handler.go` `recordLine` when
  a count-recording permission is added.
- `unexpected` lines are not corrected automatically; a move across sites needs
  `assets.move` on both sites, which the resolve call does not check.
- Counts list is capped at 200 rows, newest first, with no paging yet.
