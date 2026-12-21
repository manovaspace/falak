# Sales module

`internal/modules/sales` owns the `sales` product area (entitlement `sales`):
sales channels, the closed payment-method catalog, per-site payment-method/channel
money-account mappings, and per-site/business-date day closes (Money doc §17,
§17.1, §21).

## Ownership

- Schema `sales` holds:
  - `sales.channels` (`id`, `org_id`, `kind`, `name`, `party_id`,
    `commission_basis_points`, `settlement_delay_days`, `is_active`,
    `created_at`, `updated_at`)
  - `sales.payment_method_accounts` (`id`, `org_id`, `site_id`,
    `payment_method`, `channel_id`, `money_account_id`, `created_at`,
    `updated_at`) — per-site mapping from closed payment method (+ optional
    marketplace channel) to a Finance money account
  - `sales.day_closes` (`id`, `org_id`, `site_id`, `business_date`, `status`,
    `version`, `notes`, `opening_cash_minor`, `counted_cash_minor`,
    `expected_cash_minor`, `over_short_minor`, `cash_box_id`,
    `tip_box_opening_minor`, `tip_box_counted_minor`, `tip_box_expected_minor`,
    `tip_box_over_short_minor`, `tip_box_id`, `discrepancy_id`,
    `tip_box_discrepancy_id`, `closed_at`,
    `closed_by_subject`, `reopened_at`, `reopened_by_subject`, `reopen_reason`,
    `created_by_subject`, `created_at`, `updated_at`) — unique per
    `(org_id, site_id, business_date)`
  - `sales.day_close_lines` (`id`, `org_id`, `day_close_id`, `channel_id`,
    `payment_method`, `amount_minor`, `order_count`, `position`, `created_at`)
  - `sales.day_close_tips` (`id`, `org_id`, `day_close_id`, `payment_method`,
    `person_party_id`, `split_mode`, `amount_minor`, `position`, `created_at`) —
    per-payment-method tips with optional `person_party_id` (`NULL` = `'shared'`)
  - `sales.day_close_revisions` — append-only revision history (`SELECT`,
    `INSERT` only for runtime role + DB trigger) driven by `revisions.Recorder`
- All `sales.*` tables are isolated per organization with forced row-level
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
- Permissions registered in the catalog (`Module: "sales"`):
  - `sales.channels.read` (`low`, `org`)
  - `sales.channels.manage` (`medium`, `org`, implies `sales.channels.read`)
  - `sales.day_close.read` (`low`, `org` + `site`)
  - `sales.day_close.write` (`medium`, `org` + `site`, implies `sales.day_close.read`)
  - `sales.day_close.finalize` (`high`, `org` + `site`, implies `sales.day_close.read`)
  - `sales.day_close.reopen` (`high`, `org` + `site`, implies `sales.day_close.read`)
- System role defaults:
  - `developer`, `owner`, `admin`: all `sales.channels.*` and `sales.day_close.*`
  - `site_manager`: `sales.day_close.read`, `sales.day_close.write`, `sales.day_close.finalize`, `sales.day_close.reopen`
  - `accountant`: `sales.day_close.read` (read-only)
  - `cashier`: `finance.entries.read.own`, `finance.entries.write.own`, `structure.sites.read`, `sales.day_close.read`, `sales.day_close.write`, `sales.day_close.finalize`

## Day Close & Finance Integration

- Creating a day close accepts either an explicit `business_date` (`YYYY-MM-DD`)
  or an `occurred_at` RFC3339 timestamp resolved against the site's cut-off hour
  via `structure` (`BusinessDateForSite`).
- Closing a day close aggregates lines per mapped `money_account_id` (channel-specific
  mappings take precedence over method defaults; missing mappings fail with
  HTTP `400 sales_payment_method_account_missing` naming the unmapped method/channel),
  locks the day close as `closed`, appends a `closed` revision, and atomically
  posts one `type='in'` entry (`nature='sales'`, `source_module='sales'`,
  `source_type='day_close'`, `source_id`, `source_version`, `occurred_at=EndOfDay(business_date, cutoff)`,
  valuation snapshot) + `in` payment/allocation per positive account total.
- Tips on a day close (`sales.day_close_tips`, `'shared'` or per `person_party_id`)
  post separate `type='in'` entries of category nature `'held_for_others'` (`slug='tips'`,
  preserving `person_party_id`), routing `'cash'` tips to the site's active tip box
  (`is_tip_box = true`, failing `400 sales_tip_box_not_found` when absent) and non-cash
  tips to that payment method's mapped account — keeping tips strictly excluded from
  `sales` and `staff` totals.
- When `counted_cash_minor` is provided, closing resolves the site's cash box
  opening balance (`< windowStart`) and in-day movements (`[windowStart, windowEnd)`),
  computes `ExpectedCash(opening, cashSales, cashIn, cashOut)` and
  `OverOrShort(counted, expected)`. When `over_short_minor != 0`, closing atomically
  posts one `type='adjustment'` (`adjustment_direction = 'in' | 'out'`) entry on the
  cash box and opens a `cash_over_short` discrepancy assigned to `site_manager`.
  Tip box counting (`tip_box_counted_minor`) is tracked separately from the cash box.
  When `tip_box_over_short_minor != 0`, closing opens a second `cash_over_short`
  discrepancy for the tip box, assigned to `site_manager`, with the same source
  (`sales.day_close`, `DayCloseID`, `Version`). The writer always inserts a new
  discrepancy, so the cash and tip-box records are distinct. Finalize stores each id
  on the day close: `discrepancy_id` for the cash box and `tip_box_discrepancy_id`
  for the tip box, both nullable and returned on every read. Day closes closed before
  this column existed keep it NULL; reads then find the tip-box id from the
  discrepancy's source.
- Reopening a closed day close requires `sales.day_close.reopen` and a non-empty
  `reason`, transitions back to `open`, records a `reopened` revision, voids the
  active `in` payments, posts system `type='reversal'` entries (`nature='sales'`
  and `nature='held_for_others'`, valuation snapshot), voids any `adjustment` entry
  from the closed version, clears `discrepancy_id` and `tip_box_discrepancy_id`, and
  auto-closes every open `cash_over_short` discrepancy for the close (cash and tip box).

## Ports & Boundaries (ADR-052)

- `sales` never queries `parties.*`, `structure.*`, `discrepancies.*`, or `expenses.*` SQL directly.
- Party existence and display-name enrichment go through `sales.PartyReader`
  (`PartyExists`, `PartyNames`), adapted from `parties.Store` in
  `internal/httpapi/routes.go`.
- The closed payment-method list is served from the single Go source in
  `internal/modules/expenses/payments.go` (`expenses.ClosedPaymentMethods()`)
  through `sales.PaymentMethodProvider`, adapted in `internal/httpapi/routes.go`.
- Site existence and business-day cut-offs go through `sales.SiteReader`,
  adapted from `structure.Port` in `internal/httpapi/routes.go`.
- Money-account validation/labels go through `sales.AccountReader`, cash/tip box
  period balance lookups go through `sales.SiteCashBoxReader`, and transactional
  Finance entry posting/reversal go through `sales.FinancePoster`, adapted from
  `expenses` in `internal/httpapi/routes.go`.
- Cross-module `cash_over_short` discrepancy opening and auto-closing go through
  `sales.DiscrepancyWriter`, adapted from `discrepancies.Port` in
  `internal/app/discrepancy_port.go`.

## API Routes

| Method | Path | Permission | Purpose |
| --- | --- | --- | --- |
| `GET` | `/api/v1/sales/payment-methods` | `sales.day_close.read` or `sales.channels.read` | Return the 9 closed payment methods (`key`, `name_fa`, `name_en`) |
| `GET` | `/api/v1/sales/channels` | `sales.day_close.read` or `sales.channels.read` | List organization sales channels (`?include_inactive=true` includes inactive rows) |
| `GET` | `/api/v1/sales/channels/{id}` | `sales.channels.read` | Read one sales channel |
| `POST` | `/api/v1/sales/channels` | `sales.channels.manage` | Create a sales channel |
| `PATCH` | `/api/v1/sales/channels/{id}` | `sales.channels.manage` | Update or activate/deactivate a sales channel |
| `GET` | `/api/v1/sales/sites/{siteId}/payment-method-accounts` | `sales.day_close.read` or `sales.channels.read` | List per-site payment-method/channel money-account mappings |
| `PUT` | `/api/v1/sales/sites/{siteId}/payment-method-accounts` | `sales.channels.manage` or `sales.day_close.finalize` | Replace per-site payment-method/channel money-account mappings |
| `GET` | `/api/v1/sales/day-closes` | `sales.day_close.read` (site-scoped) | List day closes (`site_id`, `from`, `to`, `status`, pagination) |
| `POST` | `/api/v1/sales/day-closes` | `sales.day_close.write` (site-scoped) | Create an open day close for `(site_id, business_date)` |
| `GET` | `/api/v1/sales/day-closes/{id}` | `sales.day_close.read` (site-scoped) | Read one day close and its lines |
| `PATCH` | `/api/v1/sales/day-closes/{id}` | `sales.day_close.write` (site-scoped) | Edit lines/notes while `open` (409 when `closed`) |
| `POST` | `/api/v1/sales/day-closes/{id}/close` | `sales.day_close.finalize` (site-scoped) | Finalize day close and post Finance entries |
| `POST` | `/api/v1/sales/day-closes/{id}/reopen` | `sales.day_close.reopen` (site-scoped) | Reopen closed day close (`reason` required) and reverse Finance entries |
| `GET` | `/api/v1/sales/day-closes/{id}/revisions` | `sales.day_close.read` (site-scoped) | Read append-only day close revision history |
