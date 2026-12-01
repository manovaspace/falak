# Sales module

`internal/modules/sales` owns the `sales` product area (entitlement `sales`):
sales channels and the closed payment-method catalog (Money doc §17, §17.1).

## Ownership

- Schema `sales` holds `sales.channels` (`id`, `org_id`, `kind`, `name`,
  `party_id`, `commission_basis_points`, `settlement_delay_days`, `is_active`,
  `created_at`, `updated_at`), isolated per organization with forced row-level
  security (`app.org_id`).
- Closed channel kinds: `dine_in`, `takeaway`, `own_delivery`, `marketplace`,
  `online`.
- Marketplace channels (`kind = 'marketplace'`) require `party_id`; `commission_basis_points`
  is optional in `0..10000` (0%–100%), and `settlement_delay_days` is optional
  and non-negative (`>= 0`).
- Every new organization receives `dine_in` «سالن» and `takeaway` «بیرون‌بر»
  via `sales.EnsureRestaurantTemplateTx` during provisioning, and migration
  `00069_sales_channels` seeds them once for pre-existing organizations.
- `sales` is a subscribable entitlement (`ModuleSales = "sales"`). Every
  `/api/v1/sales/...` route is gated by `entitlements.RequireModule` and
  `entitlements.RequireWritableSubscription`, answering `403 module_not_enabled`
  when disabled.
- Permissions registered in the catalog (`Module: "sales"`, `ScopeOrg`):
  - `sales.channels.read` (`low`)
  - `sales.channels.manage` (`medium`, implies `sales.channels.read`)
  Granted to `developer`, `owner`, and `admin` system roles.

## Ports & Boundaries (ADR-052)

- `sales` never queries `parties.*` or `expenses.*` SQL directly.
- Party existence and display-name enrichment go through `sales.PartyReader`
  (`PartyExists`, `PartyNames`), adapted from `parties.Store` in
  `internal/httpapi/routes.go`.
- The closed payment-method list is served from the single Go source in
  `internal/modules/expenses/payments.go` (`expenses.ClosedPaymentMethods()`)
  through `sales.PaymentMethodProvider`, adapted in `internal/httpapi/routes.go`.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/sales/payment-methods` | `sales.channels.read` | Return the 9 closed payment methods (`key`, `name_fa`, `name_en`) |
| `GET` | `/api/v1/sales/channels` | `sales.channels.read` | List organization sales channels (`?include_inactive=true` includes inactive rows) |
| `GET` | `/api/v1/sales/channels/{id}` | `sales.channels.read` | Read one sales channel |
| `POST` | `/api/v1/sales/channels` | `sales.channels.manage` | Create a sales channel |
| `PATCH` | `/api/v1/sales/channels/{id}` | `sales.channels.manage` | Update or activate/deactivate a sales channel |
