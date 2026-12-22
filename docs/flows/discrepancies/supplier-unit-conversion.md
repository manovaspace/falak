---
id: discrepancies/supplier-unit-conversion
module: discrepancies
personas: [owner, admin, site_manager, accountant]
devices: [phone, tablet, desktop]
routes: [/finance/transactions, /inventory, /discrepancies]
permissions: [inventory.catalog.manage, inventory.catalog.read, discrepancies.read, finance.entries.write]
entitlement: finance
status: approved
---

# Supplier unit on bill lines and conversion table (واحد تأمین‌کننده و جدول تبدیل)

## Job
Record a purchase line in the supplier's billing unit (for example «کارتن») even when the inventory item is stocked in a different unit (for example «کیلوگرم»), convert billed quantities before comparing with receives, and surface any missing conversion as a `price_variance` discrepancy (`missing_conversion`).

## Entry points
1. **Bill line unit (Step 1):** on `/finance/transactions?action=transaction` (or transaction edit) when `expense_lines_enabled` is on and a line selects an inventory item, an optional `supplier_unit` field defaults to the item's stock unit and can be changed to the supplier's unit.
2. **Conversion table (Step 2):** on the inventory item detail sheet (or supplier detail sheet) under «تبدیل واحد تأمین‌کننده» (`GET/PUT/DELETE /api/v1/discrepancies/unit-conversions`), gated by `inventory.catalog.manage` for writes and `inventory.catalog.read` or `discrepancies.read` for reads.

## Rules
- **Closed discrepancy kinds (ADR-084):** keep the nine closed kinds (`#675`, decision 2026-12-08). A missing conversion does **not** add a tenth kind.
- **Missing conversion behaviour:** when a bill line's `supplier_unit` differs from the item's stock `unit` and no `(supplier_party_id, item_id, supplier_unit)` conversion exists:
  - Quantity comparison proceeds using factor `1` (`DefaultConversionFactor`).
  - A `price_variance` discrepancy is opened on the bill line's conversion source (`document_line_conversion`) with reason `missing_conversion`, assigned to `accountant`.
- **Conversion table:** keyed per `(org_id, supplier_party_id, item_id, supplier_unit)` with a positive `factor` (stock units per 1 supplier unit). Edited by `inventory.catalog.manage`.
- **Auto-close:** when a matching conversion is added (or the bill line's `supplier_unit` is changed to match the stock unit) and the bill line reconciles, the `missing_conversion` discrepancy auto-closes.

## Acceptance
- Given an item stocked in `kg` and a bill line entered as `2` `crate` from supplier S with no conversion, when the bill reconciles, then quantity comparison uses factor `1` and an open `price_variance` discrepancy with reason `missing_conversion` appears in `/discrepancies`.
- Given a conversion `1 crate = 12 kg` saved by `inventory.catalog.manage` for supplier S and the item, when the bill line reconciles against a `24 kg` receive, then quantity matches with `0` variance and the `missing_conversion` discrepancy closes.
- Given a caller without `inventory.catalog.manage`, `PUT` and `DELETE /api/v1/discrepancies/unit-conversions` return `403`.
