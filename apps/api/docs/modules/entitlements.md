# Entitlements module

`internal/modules/entitlements` owns what an organization subscribed to. It is
the product-side entitlement layer from ADR-045: billing will drive the rows
later, and an operator drives them today through `cmd/entitlements`.

## Ownership

- `entitlements.org_modules` is the only table. Its primary key is
  `(org_id, module)`, `org_id` is required, and every query filters by it.
  `module` is `inventory` or `finance`; receipts are the first finance feature.
- `valid_until` is null for an entitlement that does not expire. A row whose
  `valid_until` is at or before the current time is disabled even when
  `enabled` is true.
- The port is `Entitlements.Enabled(ctx, orgID, module)`. `PostgresStore` is the
  in-process strategy. An HTTP strategy waits until a split service needs one.
- A missing row is disabled. ADR-045 D11 provisions an organization before it
  serves traffic; the migration seeds the organizations that already exist.
- `RequireModule(module)` is registered on the inventory and receipts route
  prefixes before the permission middleware. A disabled module answers
  `403 {"error":"module_not_enabled","module":"…"}`, distinct from
  `insufficient permission`.
- `/auth/session` lists the enabled module names in `modules` so the web app can
  hide menus. Identity receives a `ModuleLister` from route wiring instead of
  importing this module.

## Operator command

```bash
cd apps/api
go run ./cmd/entitlements enable  --org <uuid> --module inventory
go run ./cmd/entitlements disable --org <uuid> --module finance
go run ./cmd/entitlements list    [--org <uuid>] [--module inventory|finance]
```

`enable` is idempotent and clears `valid_until`. Unknown module names fail and
list the valid modules. `list` prints one tab-separated row per
`(org, module)` with `org_id`, `module`, `enabled` and `valid_until` (empty when
null).
