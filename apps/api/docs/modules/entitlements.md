# Entitlements module

`internal/modules/entitlements` owns what an organization subscribed to. It is
the product-side entitlement layer from ADR-045: billing will drive the rows
later, and an operator drives them today through `cmd/entitlements`.

## Ownership

- `entitlements.org_modules` holds one row per `(org_id, module)`. Its primary
  key is `(org_id, module)`, `org_id` is required, and every query filters by
  it. `module` is `inventory`, `finance` or `people`; receipts are the first
  finance feature.
- `entitlements.plans` is the global plan catalog (ADR-061). A plan lists the
  modules it allows and the limits on the billable meters (`limit_seats`,
  `limit_active_items`, `limit_receipts_per_month`, `limit_storage_bytes`; null
  is unlimited). `active` says whether new subscriptions may use it. Migration
  00039 seeds the `pilot` plan, which allows every module and has no limits.
- `entitlements.org_subscriptions` holds one subscription per organization: the
  plan key, a status (`active`, `trial` or `suspended`), `changed_by` and
  `reason`. An organization's enabled modules are always a subset of its plan's
  modules.
- `valid_until` is null for an entitlement that does not expire. A row whose
  `valid_until` is at or before the current time is disabled even when
  `enabled` is true.
- The port is `Entitlements.Enabled(ctx, orgID, module)`. `PostgresStore` is the
  in-process strategy. An HTTP strategy waits until a split service needs one.
- A missing row is disabled. ADR-045 D11 provisions an organization before it
  serves traffic; the migration seeds the organizations that already exist.
- `Enable` checks the plan. A module outside the organization's plan fails with
  `ErrModuleNotInPlan`, and an organization with no subscription fails with
  `ErrNoSubscription`; nothing is written in either case. A plan change
  (`SetSubscription`) disables every enabled module the new plan does not allow,
  and an upgrade enables nothing.
- Provisioning gives every new organization the plan named by `DEFAULT_PLAN`
  (default `pilot`) and enables only the `DEFAULT_MODULES` that plan allows. See
  [`provisioning.md`](provisioning.md).
- `RequireModule(module)` is registered on the inventory and receipts route
  prefixes before the permission middleware. A disabled module answers
  `403 {"error":"module_not_enabled","module":"…"}`, distinct from
  `insufficient permission`.
- `/auth/session` lists the enabled module names in `modules` so the web app can
  hide menus, and the subscribed plan in `plan` (`{key, name_fa, name_en}`, or
  `null` without a subscription). Identity receives a `ModuleLister` and a
  `PlanLister` from route wiring instead of importing this module.

## Operator command

```bash
cd apps/api
go run ./cmd/entitlements enable  --org <uuid> --module inventory
go run ./cmd/entitlements disable --org <uuid> --module finance
go run ./cmd/entitlements list    [--org <uuid>] [--module inventory|finance]

go run ./cmd/entitlements plan list
go run ./cmd/entitlements plan set --key lite --name-fa سبک --name-en Lite \
  --modules inventory [--limit-seats N] [--limit-active-items N] \
  [--limit-receipts-per-month N] [--limit-storage-bytes N] [--inactive]
go run ./cmd/entitlements subscription list [--org <uuid>]
go run ./cmd/entitlements subscription set --org <uuid> --plan lite \
  [--status active|trial|suspended] --reason "downgraded after the pilot"
```

`enable` is idempotent and clears `valid_until`. Unknown module names fail and
list the valid modules. It also fails when the module is outside the
organization's plan (the error names the plan) or when the organization has no
subscription; assign one with `subscription set` first. `list` prints one
tab-separated row per `(org, module)` with `org_id`, `module`, `enabled` and
`valid_until` (empty when null).

`plan set` stores a plan; omitting a limit makes it unlimited, and `--inactive`
keeps the plan from new subscriptions. `plan list` prints an aligned table with
`-` for an unlimited limit. `subscription set` requires `--reason`, moves the
organization to the plan, and disables the modules the plan no longer allows.
Its actor is the unix operator (`operator:<user>`). `subscription list` prints
`org_id`, `plan_key`, `status`, `ends_at` and `updated_at` for every
organization, or for one with `--org`.
