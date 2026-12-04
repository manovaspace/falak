# Assets module

The assets module («اموال و تجهیزات») keeps asset classes and tagged assets per
site, moves them, changes their status and reads their history. Design:
[`docs/design/2026-11-27-assets-module.md`](../../../../docs/design/2026-11-27-assets-module.md).

## Scope of this slice

In: classes, assets (tag code, serial, site, location label, custodian, ownership,
acquisition, optional cost, quantity), the status lifecycle, moves with custodian
assignment, append-only `asset_events`, revisions through the shared Recorder,
cost masking and site-scoped reads.

Out (later slices): bill-line drafts, repairs, disposal proposals to finance,
counts, depreciation, attachments.

## Entitlement and permissions

- Entitlement `assets` (`entitlements.ModuleAssets`). Routes sit under
  `/api/v1/assets` behind `RequireModule`; turning it off answers
  `403 module_not_enabled` there and leaves inventory and finance untouched.
  Migration `00089` adds `assets` to the `pilot` plan. It inserts no
  `org_modules` rows, so organizations that already exist do not have the module
  until someone enables it for them.
- Permissions (`identity.PermAssets*`): `assets.read`, `assets.write`,
  `assets.move`, `assets.dispose`, `assets.counts.manage`, `assets.cost.read`,
  `assets.classes.manage`, `assets.history.read`. `assets.counts.manage` is
  declared now for the counts slice; no route uses it yet.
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
