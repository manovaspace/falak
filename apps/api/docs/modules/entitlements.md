# Entitlements module

`internal/modules/entitlements` owns what an organization subscribed to. It is
the product-side entitlement layer from ADR-045: billing will drive the rows
later, and an operator drives them today through `cmd/entitlements`.

## Ownership

- `entitlements.org_modules` holds one row per `(org_id, module)`. Its primary
  key is `(org_id, module)`, `org_id` is required, and every query filters by
  it. `module` is `inventory`, `finance` or `people`; expenses are the first
  finance feature.
- `entitlements.plans` is the global plan catalog (ADR-061). A plan lists the
  modules it allows and the limits on the billable meters (`limit_seats`,
  `limit_active_items`, `limit_expenses_per_month`, `limit_storage_bytes`; null
  is unlimited). `active` says whether new subscriptions may use it. Migration
  00039 seeds the `pilot` plan, which allows every module and has no limits.
- `entitlements.org_subscriptions` holds one subscription per organization: the
  plan key, a status (`active`, `trial` or `suspended`), `changed_by` and
  `reason`. An organization's enabled modules are always a subset of its plan's
  modules.
- The effective subscription state is computed from `status`, `ends_at` and the
  current time (`EffectiveState` in `subscription_state.go`): `suspended` is
  suspended; `active` or `trial` past `ends_at` is `expired`; `trial` is `trial`;
  otherwise `active`. An organization without a row is `active`. `suspended` and
  `expired` refuse writes (any method other than GET, HEAD or OPTIONS) on the
  inventory, expenses and people routes with 403 `subscription_suspended` or
  `subscription_expired`, and keep reads. Identity, members, roles, branding,
  launcher, plan and staff routes are not gated. `GET /api/v1/plan` and the
  session `plan` object carry the state as `state`.
- `entitlements.module_requests` holds one row per upgrade request: the requester,
  note, status (`open`, `approved`, `declined` or `cancelled`), resolver and
  resolution note. A partial unique index allows one `open` row per
  `(org_id, module)`; other rows stay as history. Row-level security is forced,
  as for `org_subscriptions`.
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
- `RequireModule(module)` is registered on the inventory, expenses and people route
  prefixes before the permission middleware. A disabled module answers
  `403 {"error":"module_not_enabled","module":"…"}`, distinct from
  `insufficient permission`.
- `/auth/session` lists the enabled module names in `modules` so the web app can
  hide menus, and the subscribed plan in `plan` (`{key, name_fa, name_en}`, or
  `null` without a subscription). Identity receives a `ModuleLister` and a
  `PlanLister` from route wiring instead of importing this module.

## Module launcher

ADR-061: the tenant web opens on a launcher that lists every catalog module.
`GET /api/v1/modules` has no module guard, so it answers when every module is
off. Like `/api/v1/people`, it is registered only in the all-in-one process
(`cmd/all`).

The HTTP handler lives in `internal/modules/launcher`, which imports identity
for sign-in and permissions. `internal/modules/entitlements` never imports
identity (lint rule `entitlements-boundary`).

`catalog.go` is the source of the names, descriptions and icon keys, in display
order. The web maps `icon` to its icon set.

| Key | `name_fa` / `name_en` | `description_fa` / `description_en` | `icon` |
| --- | --- | --- | --- |
| `inventory` | انبار / Inventory | موجودی، ورود و خروج، انتقال و شمارش / Stock, receiving, transfers and counts | `box` |
| `finance` | مالی / Finance | خریدها، پرداخت‌ها و دسته‌های هزینه / Expenses, payments and expense categories | `receipt` |
| `people` | پرسنل / People | حقوق، ارزیابی و پرونده کارکنان / Payroll, KPIs and staff records | `people` |

Each entry's `state`:

- `enabled`: the plan allows the module and its switch is on.
- `available`: the plan allows the module and its switch is off.
- `not_in_plan`: the plan does not allow the module, whatever its switch says.

`request` is the open upgrade request as `{id, created_at}`, or `null`.
`can_manage` is true when the caller holds `settings.modules.manage`, which the
`owner` and `developer` system roles hold and `admin` does not.

| Route | Permission | Behaviour |
| --- | --- | --- |
| `GET /api/v1/modules` | authenticated member | The launcher: every module with `state`, `request` and `can_manage`. |
| `POST /api/v1/modules/{key}/enable` | `settings.modules.manage` | Turns the module on and answers its entry. |
| `POST /api/v1/modules/{key}/disable` | `settings.modules.manage` | Turns the module off and answers its entry. The module's data is kept. |
| `POST /api/v1/modules/{key}/requests` | `settings.modules.manage` | Asks staff for a module outside the plan. Optional body `{"note": "…"}`, trimmed, at most 500 characters. Answers `201` with the request. |
| `DELETE /api/v1/modules/{key}/requests/{id}` | `settings.modules.manage` | Cancels the organization's open request for the module. Answers `204`. |

400, 404 and 409 bodies are `{"error": "<code>"}`. A missing permission answers
the standard error envelope with `insufficient permission`.

| Status | Code | When |
| --- | --- | --- |
| 404 | `module_not_found` | Unknown `key`. |
| 404 | `request_not_found` | No open request with that `id` for the module, or a malformed `id`. |
| 409 | `module_not_in_plan` | Enabling a module the plan does not allow. |
| 409 | `no_subscription` | Enabling a module for an organization with no subscription. Requests do not need a subscription. |
| 409 | `module_in_plan` | Requesting a module the plan allows. |
| 409 | `request_exists` | The module already has an open request. |
| 400 | `note_too_long` | The note is longer than 500 characters after trimming. |
| 400 | `invalid_module_request` | The body does not parse, or there is no signed-in requester. |

Switch changes write `module.enabled` or `module.disabled` to `identity.iam_audit`
with the before and after state. Disabling keeps the module's data; its routes
answer `403 module_not_enabled` until it is enabled again.

Upgrade requests: one open request per organization and module. A request is
refused for a module the plan allows. Approving or declining does not change the
plan or any switch; the console calls `SetSubscription` and `Enable` for that.

| Change | Audit action (`identity.iam_audit`) | Outbox subject (`public.outbox_events`) |
| --- | --- | --- |
| Request created | `module.requested` | `falak.module.requested` |
| Request cancelled | `module.request_cancelled` | none |
| Request resolved (store only) | `module.request_resolved` | `falak.module.request_resolved` |

Each change commits with its audit row in one transaction, and its outbox event
(where listed) commits with it. Audit rows use target type `module` and the module
key as target id. `falak.module.requested` carries `org_id`, `module`,
`requested_by` and `note`; `falak.module.request_resolved` carries `org_id`,
`module`, `status`, `resolved_by` and `resolution_note`.

`ListModuleRequests` and `ResolveModuleRequest` are store methods only, with no
HTTP route or operator command yet; the staff console (#182) will call them.
`ListModuleRequests` reads every organization through the
`entitlements.list_module_requests()` reader and is for staff tooling only.
`ResolveModuleRequest` sets `approved` or `declined`, with the resolver and
resolution note.

## Operator command

```bash
cd apps/api
go run ./cmd/entitlements enable  --org <uuid> --module inventory
go run ./cmd/entitlements disable --org <uuid> --module finance
go run ./cmd/entitlements list    [--org <uuid>] [--module inventory|finance]

go run ./cmd/entitlements plan list
go run ./cmd/entitlements plan set --key lite --name-fa سبک --name-en Lite \
  --modules inventory [--limit-seats N] [--limit-active-items N] \
  [--limit-expenses-per-month N] [--limit-storage-bytes N] [--inactive]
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

## Staff tenant domain

When the operator sets `VERCEL_TOKEN` and `VERCEL_PROJECT_ID`, the staff API registers each
tenant host (`<slug>.falak.<env>`) on the Vercel project. Vercel then issues the
TLS certificate for the host.

- `POST /api/v1/staff/tenants` creates the tenant and answers `201` in every case.
  The `domain` object shows whether the registration worked. A failed registration
  does not undo the tenant.
- `GET /api/v1/staff/tenants/{id}` reads the host state from Vercel and sets `domain`.
- `POST /api/v1/staff/tenants/{id}/domain` registers the host again. The body is
  `{"reason": "..."}`, at least 3 characters. The answer is `200` with `domain`.
  Each call writes a `staff.tenant.domain_retry` audit row with the staff actor.
  A host that is already registered stays registered, and a repeated call changes nothing.

`domain.status` has one of three values:

- `registered`: Vercel has the host on the project.
- `failed`: the host is not registered. `error_code` gives the reason.
- `skipped`: this environment has no hosting provider. This happens when the `VERCEL_*`
  variables are not set, when `TENANT_URL_TEMPLATE` is not set, or when the host is local.

The `failed` error codes are:

- `vercel_request_failed`: Vercel did not answer, or it refused the call.
- `vercel_conflict`: Vercel assigns the host to another project.
- `not_registered`: the host is not on the project. The tenant read reports it.
- `invalid_host`: `TENANT_URL_TEMPLATE` does not give a valid host.

The server log holds Vercel's error text only. It never reaches a response
or an audit row.

A slug change in Orbit Auth updates the local slug. It does not register the new
host. The tenant read then reports `not_registered` for the new host. Use the retry
route to register it.
