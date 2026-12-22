---
id: finance/purchases-linking
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/transactions, /finance/transactions/[id]]   # web routes (inferred); API under /api/v1
permissions:
  - finance.entries.read
  - finance.entries.read.own
  - finance.entries.write
  - finance.entries.write.own
entitlement: finance
status: approved
---

# Purchase linking: bill-first receive and receive-first bill linking (تطبیق خرید و رسید انبار)

> Draft flow spec derived from the merged Go backend (`apps/api/internal/modules/expenses/receive.go`, `apps/api/internal/modules/expenses/receipts_handler.go`, `apps/api/internal/modules/expenses/handler.go`). Web routes and UI layout details marked `(inferred)` await owner review and approval before UI implementation.

## Job
Connect purchase bills (`out` entries) with inventory receipts in both directions: propose inventory receive allocations when creating a bill (bill-first), or link existing unbilled inventory receipts to a bill line (receive-first) and unlink them when needed.

## Entry points
- Create transaction / bill flow on `/finance/transactions` (`out` entry with item lines -> optional receive allocations per line) (inferred).
- Transaction detail (`/finance/transactions` detail sheet or `/finance/transactions/[id]`) (inferred) -> per-line receive allocation status / correction, and linked receipts section.
- Unbilled receipts picker inside a bill line's link action (`GET /api/v1/unbilled-receipts`) (inferred).

## Steps

### 1. Bill-first: propose receive allocations on bill creation
1. When creating a posted `out` entry (`POST /api/v1/entries`) with line items that have `item_id`, the user may attach `receive_allocations` to any line: each allocation specifies `location_id` (UUID) and `quantity` (> 0). Server assigns `index` from array order.
2. In the create-transaction wizard (`TransactionWizard`), when `inventory` is enabled and the caller holds `inventory.catalog.read`, each line shows the «کالای انبار» picker first (with «بدون کالای انبار» as an explicit non-stock choice and a subtle note that unlinked lines are not added to warehouse stock). Picking an item auto-fills «شرح قلم» when empty or still equal to the previously selected item's name, shows the item's base stock unit next to «مقدار», and offers an optional `supplier_unit` selector defaulting to the stock unit. When `inventory` is disabled or `inventory.catalog.read` is absent, lines show free-text «شرح قلم» with no stock controls or permission warning.
3. Before saving, the server checks `ReceivePort.ValidateReceive`:
   - If the `inventory` module is not enabled for the org, returns `403` (`module_not_enabled`).
   - If inventory refuses an allocation (e.g., invalid item/location), returns `409` with the inventory refusal code.
   - Caller must hold `finance.entries.write` or `finance.entries.write.own` on **every** allocation's location `site_id`.
3. On save, allocations are stored as `status: "pending"` and `finance.purchase.posted` is emitted in the same transaction.
4. Inventory processes the event asynchronously and replies with `inventory.receive.recorded` (allocation becomes `status: "recorded"` with `inventory_batch_id` and `received_quantity`) or `inventory.receive.refused` (allocation becomes `status: "failed"` with `error_code`).

### 2. Bill-first: correct refused receive allocations
1. If all `receive_allocations` on a posted, non-void `out` entry line have `status == "failed"`, a caller with write access (`finance.entries.write` on the entry's `site_id`, or `finance.entries.write.own` on an entry they uploaded) may replace them via `PUT /api/v1/entries/:id/lines/:lineId/receive-allocations` with `{"allocations": [{"location_id": "...", "quantity": ...}]}`.
2. The replacement list must keep the **same number of allocations** as the refused line (`400` `invalid_request` otherwise).
3. Server re-validates via `ValidateReceive` and site permissions, resets the allocations to `pending`, records an entry revision (`receive_correction`), and re-emits `finance.purchase.posted` for that line.

### 3. Receive-first: browse unbilled receipts
1. List receipts not yet fully linked to bills via `GET /api/v1/unbilled-receipts?site_id=&limit=` (default `limit = 50`, max `200`).
2. Requires `finance.entries.read` (note: `finance.entries.read.own` alone is not sufficient for the unbilled list) and restricts results to the caller's permitted `site_id` scopes.
3. Each item (`unbilledReceiptView`) returns `id` (the `batch_id`), `site_id`, `supplier_name` (if set), `received_at`, and `lines` (`item_id`, `location_id`, `quantity`). No prices, costs, or party IDs are exposed.

### 4. Receive-first: link unbilled receipts to a bill line
1. View active links on a bill line via `GET /api/v1/entries/:id/lines/:lineId/receipt-links` (`finance.entries.read` or `finance.entries.read.own` for own entry). Each link returns `id`, `batch_id`, `created_at`, and optional `summary` from the inventory describer.
2. Link 1 to 50 receipts to an `out` entry line via `POST /api/v1/entries/:id/lines/:lineId/receipt-links` with `{"batch_ids": ["<uuid>", ...]}`.
3. Checks enforced:
   - Entry is `out`, not `void`, and not a payroll entry.
   - Caller has write access (`finance.entries.write` or `finance.entries.write.own` if uploader) on the entry's `site_id` **and** write access on the `site_id` of **every** named receipt.
   - Target line has an `item_id`.
   - Every named receipt exists, is not `voided`, is not already actively linked to this line, and holds stock of the line's `item_id`.
4. Returns `201` with updated `{"links": [...]}`. Linking writes only in finance; inventory is not called.

### 5. Unlink a receipt or void a bill
1. Unlink a single receipt from a bill line via `DELETE /api/v1/entries/:id/lines/:lineId/receipt-links/:batchId`.
2. Requires write access on the entry's `site_id` (or own) **and** on the receipt's `site_id`, and entry must not be `void`. Returns `200` with remaining `{"links": [...]}`.
3. When a bill is voided (`POST /api/v1/entries/:id/void`), any active receipt links are automatically released (`bill_voided` reason) so those receipts return to `/api/v1/unbilled-receipts`, and any `receive_allocations` are unlinked with `finance.purchase.voided` emitted.

## States
- **Loading:** Unbilled receipts picker, line allocations, and receipt links show skeletons (inferred).
- **Empty:** No unbilled receipts available or no links on a line show inline empty states (inferred).
- **Allocation states (bill-first):** `pending` -> `recorded` (with `inventory_batch_id`, `received_quantity`) or `failed` (with `error_code`).
- **Receipt link states (receive-first):** Active link on line -> removed on `DELETE` or released on bill void (`bill_voided`).
- **Error:**
  - `400` `invalid_request` / `invalid_id` / `invalid_filter` (e.g., `receive_allocations` on non-`out` entry, missing `item_id`, non-positive quantity, `receive_allocations` sent on draft/update instead of create/correction, `batch_ids` empty or > 50, allocation count mismatch on correction)
  - `403` `module_not_enabled` (inventory disabled for bill-first allocations), or missing site-scoped `finance.entries.write` / `.write.own`
  - `404` `expense_not_found`, `receipt_not_found`, `receipt_link_not_found`, line not found (`invalid_request`)
  - `409` `expense_voided`, `receipt_voided`, `receipt_already_linked`, `receipt_item_mismatch`, `receive_not_correctable` (pending or recorded allocations cannot be corrected), or inventory refusal code on `ValidateReceive`

## Rules
- `receive_allocations` can only be recorded when creating a posted `out` bill (`POST /api/v1/entries`), never on drafts or general entry updates (`PUT/PATCH /api/v1/entries/:id`).
- Correcting `receive_allocations` (`PUT .../receive-allocations`) is allowed only when **all** allocations on that line are `failed`, and must preserve the exact allocation count.
- Replacing the lines of an entry is refused if the entry has any `receive_allocations` row (linked or unlinked) or any active `receipt_links`.
- Linking/unlinking receipts requires write permission on **both** the bill's `site_id` and every receipt's `site_id`.
- `GET /api/v1/unbilled-receipts` requires `finance.entries.read` (not `.read.own`) and hides prices/costs/party IDs.

## Acceptance
- Given an org with `inventory` enabled, when a user creates an `out` entry with `receive_allocations` on a line with `item_id`, then allocations are saved as `pending` and transition to `recorded` or `failed` when inventory answers.
- Given a bill line whose `receive_allocations` are all `failed`, when a permitted user submits `PUT /api/v1/entries/:id/lines/:lineId/receive-allocations` with the same number of allocations, then the allocations reset to `pending` and an entry revision is recorded.
- Given a bill line whose `receive_allocations` include a `pending` or `recorded` row, when a user submits `PUT .../receive-allocations`, then the server refuses with `409`.
- Given an unbilled receipt holding item X at site S, when a user with write access on both the bill's site and site S links it to a bill line for item X, then the link is created (`201`) and the receipt leaves `/api/v1/unbilled-receipts` once all its stock lines are linked.
- Given a bill with active receipt links, when the bill is voided, then its receipt links are released and the receipts reappear in `/api/v1/unbilled-receipts`.

## Screens
- `/finance/transactions` at 390, 768, 1440
- `/finance/transactions/[id]` at 390, 768, 1440 (inferred)
- Storybook: `flows-finance-transactioncreate--item-lines-with-catalog`, `flows-finance-transactioncreate--item-lines-without-catalog-read`, `flows-finance-transactioncreate--item-lines-inventory-disabled`

## Open questions
- Should receive-first linking (`unbilled-receipts` picker) live inside the transaction detail sheet per line, or also have a standalone "Unbilled receipts" tab/queue under `/finance/transactions`?
- How should `failed` receive allocations surface in the UI (e.g., inline retry/edit button on the bill line + needs-attention badge)?
