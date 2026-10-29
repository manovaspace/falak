# Receipt Payments Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a receipt keep a fixed total while recording multiple partial payments, with derived paid/remaining/status and an immutable audit trail.

**Architecture:** Add a `receipt_payments` ledger inside the existing Go `receipts` module. Totals stay on `receipts`; paid, remaining, status, and overdue are derived on read from non-voided payments, so no cached balance can drift. The Next.js app records payments through a bottom sheet, shows progress in the list, and keeps receipt creation at two steps.

**Tech Stack:** Go 1.24 / Fiber / PostgreSQL (numbered goose migrations), Next.js 16 App Router, TanStack Query, `@manovaspace/ui`, Bun 1.4, `@hey-api/openapi-ts`.

**Spec:** `docs/superpowers/specs/2026-10-29-receipt-payments-design.md`

## Global Constraints

- Work on branch `feat/receipt-payments`; Conventional Commits; merge through a PR (`o pr create` / `o pr deliver`), never direct to `main`.
- Money: exact integer Rial in `amount_minor_units`; Toman in `entered_amount`; one Toman = ten Rial. No floats. No new currency support.
- Payments are append-only. Corrections are voids with actor, timestamp, and reason of at least 3 characters. No edit, no delete.
- `status` and `is_overdue` are derived on read. Never add a status column.
- `due_on` is a PostgreSQL `DATE`, not a timestamp. Overdue uses today in `Asia/Tehran`.
- `0 <= paid <= total` is enforced inside a transaction holding `SELECT ... FOR UPDATE` on the receipt row. Overpay returns `409`; the error envelope (`middleware/error_envelope.go`) has no extra fields, so the message names the remaining amount.
- Voided payments never count toward paid/remaining but always remain in the receipt's payment history.
- CSV export keeps its existing column order and appends `due_on, paid_remaining_toman, paid_toman, status` at the end.
- UI: import from `@manovaspace/ui` only; semantic Tailwind tokens only (`bg-status-success`, `bg-status-warning`, `text-muted-foreground`); no hex, no `style={{}}`; Persian numerals through `DataValue`, `PriceValue`, `PriceInput`, `localizeDigits`.
- Receipt creation stays two steps. No new wizard step, no new modal on the happy path.
- No new runtime dependencies in any package.
- Integration tests require `FRYTO_TEST_DATABASE_URL` (database name must end in `_test`) and `FRYTO_TEST_ALLOW_DB_RESET=true`. A skipped integration test is not a passing gate for this feature.
- Gates: `bun run lint`, `bun run typecheck`, `bun test`, `bun run build`, `GOWORK=off go -C apps/api build ./...`, `go -C apps/api run ./cmd/openapi-check`.

## Review Focus

1. **Double-submit on a flaky mobile connection** records the same payment twice. The sheet reuses one idempotency key per opening and the API returns the original row on replay.
2. **Two payments racing on the same receipt** can exceed the total. Both requests must serialize on the receipt row; exactly one succeeds and the other gets `409`.
3. **Editing a receipt total below the amount already paid** produces a negative remaining. `PUT /receipts/:id` must reject it with `409`.
4. **A voided payment** must disappear from paid/remaining but stay visible in the timeline. The void test pins exclusion; the timeline visibility is a manual check in the final verification.
5. **The Tehran day boundary** flips `is_overdue` at 20:30 UTC, not midnight UTC. Derived values take the current instant and compute the Tehran date explicitly.

---

### Task 1: Payments schema

**Files:**
- Create: `apps/api/internal/platform/migrations/00014_receipt_payments.sql`
- Create: `apps/api/internal/modules/receipts/payments_integration_test.go`

**Interfaces:**
- Consumes: `testutil.OpenPostgres(t)`, `migrations.Up(db)`, `newReceiptTestServer(t)`, `server.upload(...)` from `receipts_integration_test.go`.
- Produces: table `receipt_payments` with the columns below; `receipts.due_on DATE`.

```
receipt_payments(
  id uuid pk, receipt_id uuid fk, entered_amount numeric(24,8) > 0,
  amount_minor_units numeric(30,0) > 0, paid_at timestamptz,
  recorded_at timestamptz default now(), method varchar(20),
  reference varchar(120), note text, recorded_by_subject varchar(128),
  idempotency_key varchar(64) unique, voided_at timestamptz,
  voided_by_subject varchar(128), void_reason varchar(200)
)
```

- [ ] **Step 1: Write the failing schema test**

In `payments_integration_test.go`:

```go
func TestPaymentSchemaConstraints(t *testing.T) {
	server := newReceiptTestServer(t)
	receipt := decodeReceipt(t, server.upload(t, receiptFields("schema", "2026-10-10T06:00:00+03:30", ""), "r.pdf", []byte("%PDF-1.7\nx")))
	const insert = `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key) VALUES($1,$2,$3,$4,now(),'cash','tester',$5)`
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "0", "0", uuid.NewString()); err == nil {
		t.Fatal("zero-amount payment was accepted")
	}
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "1", "10", "same-key"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(insert, uuid.New(), receipt.ID, "1", "10", "same-key"); err == nil {
		t.Fatal("duplicate idempotency key was accepted")
	}
	var dueOn *string
	if err := server.db.QueryRow(`SELECT due_on::text FROM receipts WHERE id=$1`, receipt.ID).Scan(&dueOn); err != nil {
		t.Fatalf("due_on column missing: %v", err)
	}
}
```

- [ ] **Step 2: Run it and confirm it fails**

Run: `FRYTO_TEST_DATABASE_URL=postgres://fryto_ops:...@localhost:5432/fryto_ops_test?sslmode=disable FRYTO_TEST_ALLOW_DB_RESET=true GOWORK=off go -C apps/api test ./internal/modules/receipts -run TestPaymentSchemaConstraints -v`
Expected: FAIL with `relation "receipt_payments" does not exist`.

- [ ] **Step 3: Write `00014_receipt_payments.sql`**

`-- +goose Up`: `ALTER TABLE receipts ADD COLUMN due_on DATE;` then create the table exactly as specified above, with the `voided_at` consistency `CHECK`, the unique idempotency key, and:

```sql
CREATE INDEX receipt_payments_active_idx
  ON receipt_payments(receipt_id, paid_at)
  WHERE voided_at IS NULL;
```

`-- +goose Down`: drop the index and table, then drop `receipts.due_on`. Do not delete receipt rows.

- [ ] **Step 4: Run the test and confirm it passes**

Same command. Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/platform/migrations/00014_receipt_payments.sql apps/api/internal/modules/receipts/payments_integration_test.go
git commit -m "feat(api): add receipt payment ledger schema"
```

---

### Task 2: Derived read model (list, get, CSV)

**Files:**
- Modify: `apps/api/internal/modules/receipts/handler.go:36-57` (Receipt struct), `:193-201` (`receiptSelect`, `scanReceipt`), `:203-234` (list), `:297-318` (`get`/`find`), `:432-514` (CSV)
- Create: `apps/api/internal/modules/receipts/amounts.go`
- Create: `apps/api/internal/modules/receipts/amounts_test.go`

**Interfaces:**
- Produces:
  - `func fromMinorUnits(minor string) (string, error)` — Rial integer string to trimmed Toman decimal (`"2000"` → `"200"`, `"1255"` → `"125.5"`).
  - `func deriveReceipt(r *Receipt, now time.Time)` — sets `PaidEnteredAmount`, `PaidMinorUnits`, `RemainingEnteredAmount`, `RemainingMinorUnits`, `Status`, `IsOverdue`.
  - `func todayTehran(now time.Time) string` — `YYYY-MM-DD`.
  - `func loadReceipt(ctx context.Context, db *sql.DB, id string) (Receipt, *string, error)` — full receipt with `Payments`.
  - `Receipt.DueOn *string`, `PaidEnteredAmount`, `PaidMinorUnits`, `RemainingEnteredAmount`, `RemainingMinorUnits`, `Status string`, `IsOverdue bool`, `Payments []Payment` with `json:"payments,omitempty"`.
  - `type Payment struct` (fields from the spec).
  - `const paymentSelect` — joins `fryto_access_subjects rb ON rb.subject_id=p.recorded_by_subject` to fill `RecordedByName` — and `func loadPayments(ctx, db, receiptID) ([]Payment, error)`.

- [ ] **Step 1: Write the failing unit test**

In `amounts_test.go`, assert:
- `fromMinorUnits("2000") == "200"`, `fromMinorUnits("1255") == "125.5"`, `fromMinorUnits("0") == "0"`.
- A 10,000,000 Toman receipt with 2,000,000 paid is `partial`, remaining `8,000,000`.
- Paid 0 → `unpaid`; paid equal to total → `paid`.
- `due_on = "2026-10-30"`, `now = 2026-10-29T20:00:00Z` (Tehran 2026-10-29 23:30) → not overdue; `now = 2026-10-29T20:31:00Z` (Tehran 2026-10-30 00:01) → overdue when remaining > 0.

Run: `GOWORK=off go -C apps/api test ./internal/modules/receipts -run TestDeriveReceipt -v`
Expected: FAIL — `undefined: deriveReceipt`.

- [ ] **Step 2: Implement `amounts.go`**

Use `big.Rat` for the Rial→Toman division and trim trailing zeros. Compare paid and total as `int64` after `strconv.ParseInt` (the existing 16-digit Toman validation keeps values well inside `int64`). `deriveReceipt` must not mutate `AmountMinorUnits`.

- [ ] **Step 3: Run the unit test to green**

Same command. Expected: PASS.

- [ ] **Step 4: Extend the read queries**

In `handler.go`:
- `receiptSelect` adds `r.due_on::text` and a lateral aggregate alias:

```sql
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid
  FROM receipt_payments p
  WHERE p.receipt_id = r.id AND p.voided_at IS NULL
) pay ON TRUE
```

and selects `COALESCE(pay.paid,0)::text`.
- `scanReceipt` scans the two new columns, then `deriveReceipt(&item, time.Now())` is applied by callers.
- `list` derives each row before appending.
- `find` becomes a wrapper over `loadReceipt`, which fetches payments ordered by `paid_at, recorded_at, id` and returns them oldest-first.
- `exportCSV` selects the same aggregate and appends `due_on`, `remaining_entered_amount`, `paid_entered_amount`, `status` to each CSV record. `receiptCSVStream` gains a `today string` field set from `todayTehran(time.Now())` so every row uses one day boundary.

- [ ] **Step 5: Write the failing integration test**

`TestReceiptDerivedAmountsAndCSV`: create two receipts through the upload helper, insert a 2,000,000 Toman payment directly for the first, then `GET /api/v1/receipts` and assert the first is `partial`, paid `2000000`, remaining `8000000`, and the second is `unpaid`. Export CSV and assert the new trailing columns without changing indices 0–12.

Run the integration command for `-run TestReceiptDerivedAmountsAndCSV`. Expected: FAIL before Step 4 lands, PASS after.

- [ ] **Step 6: Commit**

```bash
git add apps/api/internal/modules/receipts
git commit -m "feat(api): derive receipt paid, remaining, status and overdue"
```

---

### Task 3: Create receipt with optional initial payment and due date

**Files:**
- Modify: `apps/api/internal/modules/receipts/application.go:25-101`
- Modify: `apps/api/internal/modules/receipts/handler.go:130-191` (`create`)
- Test: `apps/api/internal/modules/receipts/payments_integration_test.go`

**Interfaces:**
- Produces:
  - `CreateReceiptInput.DueOn *string` (`YYYY-MM-DD` or nil)
  - `CreateReceiptInput.InitialPayment *CreatePaymentInput`
  - `type CreatePaymentInput struct { EnteredAmount, AmountMinorUnits, Method string; PaidAt time.Time }`
  - `func (a *ReceiptCreationApplication) Create(ctx, input) (Receipt, error)` wraps the receipt insert and the optional payment insert in one `sql.Tx`; after commit it calls `loadReceipt(ctx, a.db, id)` and discards the object-key return value.

- [ ] **Step 1: Write the failing integration test**

`TestCreateReceiptWithInitialPayment`:
- Upload with `paid_amount=2000000`, `payment_method=transfer`, `due_on=2026-11-10`, amount `10000000`.
- Expect `201`, `status=partial`, `paid_entered_amount=2000000`, `remaining_entered_amount=8000000`, `due_on=2026-11-10`, one payment with method `transfer`.
- Upload with `paid_amount=11000000` on a `10000000` receipt → `400`, and `SELECT count(*) FROM receipts` unchanged.

- [ ] **Step 2: Run it and confirm it fails**

Run the integration command with `-run TestCreateReceiptWithInitialPayment`.
Expected: FAIL — paid fields are zero and the overpaid create returns `201`.

- [ ] **Step 3: Implement the transaction**

In `Create`:
- Parse/validate `DueOn` with `time.Parse("2006-01-02", ...)`; store as `DATE`.
- Validate the initial payment amount with `toMinorUnits`, and reject `minor > receipt minor` with `400` before uploading the file.
- `BEGIN`; insert the receipt (`due_on` added); if `InitialPayment != nil`, insert into `receipt_payments` with a generated UUID, `paid_at` defaulting to `PurchaseAt`, `recorded_by_subject = UploaderSubject`, and no idempotency key; `COMMIT`.
- On rollback after a successful upload, the existing cleanup path deletes the object. `persisted` becomes true only after commit.
- In `create`, parse `due_on`, `paid_amount`, `payment_method` (default `cash`), `paid_at` (RFC3339; default `purchase_at`).

- [ ] **Step 4: Run both create tests to green**

Expected: PASS, including the existing upload/update/CSV test.

- [ ] **Step 5: Commit**

```bash
git add apps/api/internal/modules/receipts
git commit -m "feat(api): record an initial payment when creating a receipt"
```

---

### Task 4: Record and void payments, guard total edits

**Files:**
- Create: `apps/api/internal/modules/receipts/payments.go`
- Modify: `apps/api/internal/modules/receipts/handler.go:59-67` (routes), `:342-430` (`update`)
- Test: `apps/api/internal/modules/receipts/payments_integration_test.go`

**Interfaces:**
- Produces:
  - `type PaymentApplication struct{ db *sql.DB }`, `func NewPaymentApplication(db *sql.DB) *PaymentApplication`
  - `type RecordPaymentInput struct { ReceiptID, EnteredAmount, AmountMinorUnits, Method string; PaidAt time.Time; Reference, Note, ActorSubject, IdempotencyKey string }`
  - `func (a *PaymentApplication) Record(ctx context.Context, in RecordPaymentInput) (Payment, error)`
  - `func (a *PaymentApplication) Void(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error)`
  - Errors: `type OverpaymentError struct{ RemainingMinorUnits string }` with `Error() string`, plus `ErrReceiptNotFound`, `ErrPaymentNotFound`, `ErrPaymentAlreadyVoided`.
  - Routes: `POST /receipts/:id/payments` and `POST /receipts/:id/payments/:paymentId/void`, both behind `identity.PermissionReceiptsPaymentsRecord`.
  - `identity.PermissionReceiptsPaymentsRecord = "receipts.payments.record"` added to the Developer and Admin policy only.

- [ ] **Step 1: Add the permission and routes**

In `permissions.go`, add `PermReceiptsPaymentsRecord` and include it in `RoleSystemAdmin` and `RoleAdmin`. Register both routes before `GET /receipts/:id` so Fiber does not treat `payments` as an id.

- [ ] **Step 2: Write the failing tests**

`TestRecordPaymentOverpayIdempotencyAndVoid`:
- Create a 10,000,000 receipt; POST `{amount:"2000000", method:"cash", idempotency_key:"k1"}` → `201`, status `partial`.
- Repeat the same key → `201`, `SELECT count(*)` for that receipt is `1`.
- POST `{amount:"9000000", method:"cash"}` → `409`, paid stays `2000000`.
- POST `{amount:"8000000", method:"cash"}` → `201`; now settled.
- Replay key `k1` again → `201` and still two payment rows. The replay must return the original payment, not `409` for exceeding the now-zero remaining.
- Void the 2,000,000 payment with reason `"wrong entry"` → `200`; GET receipt → `status=partial`, one non-voided payment, the voided one still present with `voided_at`.

`TestConcurrentPaymentsCannotExceedTotal`:
- Create a 10,000,000 receipt; fire two concurrent 6,000,000 payments.
- Exactly one `201`, one `409`; `SELECT SUM(amount_minor_units)` is `6000000`.

`TestUpdateBelowPaidIsRejected`:
- Record 8,000,000; `PUT /receipts/:id {"amount":"5000000"}` → `409`; `GET` still shows total 10,000,000.

Run each with the integration command. Expected: FAIL — route missing / overpay accepted / update accepted.

- [ ] **Step 3: Implement `Record`**

Idempotency is checked before the balance, so a retry of a payment that already
succeeded returns the original row instead of failing the overpay check:

```
if idempotency_key != "": SELECT the existing payment by key and return it
BEGIN
SELECT amount_minor_units FROM receipts WHERE id=$1 FOR UPDATE   // ErrReceiptNotFound
SELECT COALESCE(SUM(amount_minor_units),0) FROM receipt_payments
  WHERE receipt_id=$1 AND voided_at IS NULL
if paid + new > total: return OverpaymentError{RemainingMinorUnits: total-paid}
INSERT ... ON CONFLICT (idempotency_key) DO NOTHING RETURNING id
if no row: SELECT the existing payment by key and return it
COMMIT
```

Map `OverpaymentError` in the handler to `fiber.NewError(409, fmt.Sprintf("payment exceeds remaining %s Toman", fromMinorUnits(err.RemainingMinorUnits)))`; map not-found to `404`, invalid method/amount/reference to `400`. Validate method against the five values, amount with `toMinorUnits`, and reference ≤ 120 / note ≤ 1000 characters.

- [ ] **Step 4: Implement `Void`**

```sql
UPDATE receipt_payments
SET voided_at=now(), voided_by_subject=$3, void_reason=$4
WHERE id=$1 AND receipt_id=$2 AND voided_at IS NULL
RETURNING ...
```

No receipt row lock needed: voiding only lowers paid. Reject blank or shorter-than-3-character reasons with `400`. Return `404` for unknown payment, `409` for an already-voided one.

- [ ] **Step 5: Guard `update`**

Inside a transaction: `SELECT amount_minor_units FROM receipts WHERE id=$1 FOR UPDATE`, compute paid, reject when `newTotal < paid` with `409`, then update. Accept `due_on` as `YYYY-MM-DD` to set it and `null` to clear it; keep the existing field validation order.

- [ ] **Step 6: Run all receipt tests**

Expected: PASS. The existing `TestReceiptUploadUpdateDownloadPaginationAndCSVExport` must still pass because it never records a payment.

- [ ] **Step 7: Commit**

```bash
git add apps/api/internal/modules/receipts apps/api/internal/modules/identity/permissions.go
git commit -m "feat(api): record and void receipt payments"
```

---

### Task 5: OpenAPI contract and generated client

**Files:**
- Modify: `apps/api/openapi/openapi.yaml:628-730` (receipt paths), `:1090-1130` (schemas)
- Regenerate: `apps/api/openapi/openapi.json`
- Regenerate: `packages/core/src/api/generated/*`
- Modify: `packages/core/src/api/client.ts:321-360`

**Interfaces:**
- Produces generated operations `recordReceiptPayment`, `voidReceiptPayment` and types `ReceiptPayment`, `RecordReceiptPaymentInput`, `VoidReceiptPaymentInput`.
- Produces client methods:
  - `recordReceiptPayment(id: string, body: RecordReceiptPaymentInput): Promise<ReceiptPayment>`
  - `voidReceiptPayment(id: string, paymentId: string, body: VoidReceiptPaymentInput): Promise<ReceiptPayment>`

- [ ] **Step 1: Update the YAML**

Add the two paths with operationIds `recordReceiptPayment` and `voidReceiptPayment`, `ReceiptPayment` schema, and request schemas named `RecordReceiptPaymentInput` / `VoidReceiptPaymentInput` in `components/schemas` (named schemas produce the generated types the client wrappers import). Add the new `Receipt` fields (`due_on`, paid/remaining, `status` enum, `is_overdue`, `payments`). Add `due_on`, `paid_amount`, `payment_method`, `paid_at` to the multipart create body and `due_on` to `ReceiptUpdateInput`. Document `409` responses for overpay, void conflict, and total-below-paid.

- [ ] **Step 2: Regenerate and check the contract**

```bash
go -C apps/api run ./cmd/openapi-export
go -C apps/api run ./cmd/openapi-check
bunx @hey-api/openapi-ts -f openapi-ts.config.ts
```

Expected: `OpenAPI paths and operation IDs match the Fiber route table`.

- [ ] **Step 3: Add the client wrappers**

Import the generated functions in `client.ts`, add the two methods next to `createReceipt`, and keep the existing `OperationResult` error handling.

- [ ] **Step 4: Typecheck**

Run: `bun run typecheck`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/openapi packages/core/src/api
git commit -m "feat(api): publish receipt payment contract"
```

---

### Task 6: Web types, mappers, and data actions

**Files:**
- Modify: `apps/web/src/lib/store.ts:86-115`
- Modify: `apps/web/src/lib/data/mappers.ts:304-338`
- Modify: `apps/web/src/lib/data/mappers.test.ts:238-300`
- Modify: `apps/web/src/lib/data/receipts.ts:50-61`

**Interfaces:**
- Produces:
  - `export type ReceiptStatus = "unpaid" | "partial" | "paid"`
  - `export type PaymentMethod = "cash" | "card" | "transfer" | "cheque" | "other"`
  - `export type ReceiptPayment = { id, amount, paidAt, recordedAt, method, reference?, note?, recordedByName, voidedAt?, voidReason? }`
  - `Receipt` gains `dueOn?`, `paid`, `remaining`, `status`, `isOverdue`, `payments: ReceiptPayment[]`
  - `ReceiptDraft` gains `dueOn?`, `paidAmount?`, `paymentMethod?`, `paidAt?`
  - `paymentToUi(p: ApiReceiptPayment): ReceiptPayment`
  - `recordPayment(receiptId, input: PaymentInput): Promise<ReceiptPayment>` and `voidPayment(receiptId, paymentId, reason): Promise<void>` on `useReceiptActions`
  - `type PaymentInput = { amount: number; paidAt: string; method: PaymentMethod; reference?: string; note?: string; idempotencyKey: string }`
  - `getReceipt(id): Promise<Receipt>` on `OpsApiClient`; `receiptKeys.detail(id)`; `useReceiptDetail(id, enabled)` returning `{ receipt, status }`
  - List rows omit `payments`, so the ledger is loaded only by the detail query.

- [ ] **Step 1: Write the failing mapper tests**

Extend `mappers.test.ts`:
- A full API receipt with `paid_entered_amount: "2000000"`, `remaining_entered_amount: "8000000"`, `status: "partial"`, `is_overdue: false`, one payment maps to `paid: 2000000`, `remaining: 8000000`, `payments.length: 1`.
- A legacy fixture without the new fields (the existing test object) maps to `paid: 0`, `status: "unpaid"`, `payments: []` — no `NaN`.
- `receiptDraftToBody` includes `due_on` and `paid_amount` only when set, and omits them for the default paid-at-purchase case only when the caller omits them.

Run: `bun test apps/web/src/lib/data/mappers.test.ts`
Expected: FAIL — `receipt.paid` undefined.

- [ ] **Step 2: Implement the types and mappers**

Use `Number(receipt.paid_entered_amount ?? "0")` and default `payments` to `[]`. `receiptDraftToBody` sends `paid_amount: String(draft.paidAmount)` and `payment_method` only when `paidAmount` is defined; sends `due_on` only when defined.

- [ ] **Step 3: Add the actions**

Both mutations invalidate `receiptKeys.all`. `recordPayment` calls `opsApi.recordReceiptPayment(receiptId, body)` and maps the result. `voidPayment` calls the generated client and resolves `void`.

- [ ] **Step 4: Run tests and typecheck**

Run: `bun test apps/web/src/lib/data/mappers.test.ts` and `bun run typecheck`.
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src/lib
git commit -m "feat(web): model receipt payments in the data layer"
```

---

### Task 7: Detail balance, payment timeline, and payment sheet

**Files:**
- Create: `apps/web/src/lib/receipt-payments.ts`
- Create: `apps/web/src/lib/receipt-payments.test.ts`
- Create: `apps/web/src/components/ReceiptPaymentProgress.tsx`
- Create: `apps/web/src/components/ReceiptPaymentsTimeline.tsx`
- Create: `apps/web/src/components/PaymentSheet.tsx`
- Modify: `apps/web/src/components/ReceiptsPage.tsx:382-537` (detail dialog)
- Modify: `apps/web/src/lib/i18n.tsx` (both locales)

**Interfaces:**
- Produces: `progressPercent(paid: number, total: number): number` (0–100, rounded, clamps at 100) and `matchesStatus(receipt: Receipt, filter: ReceiptStatus | "overdue" | "all"): boolean`.
- `ReceiptPaymentProgress({ paid, total, locale })`
- `ReceiptPaymentsTimeline({ receipt, canVoid, onVoid })`
- `PaymentSheet({ receipt, open, onOpenChange, onSubmit })` where `onSubmit: (input: PaymentInput) => Promise<void>`; the sheet owns the idempotency key per opening.
- `ReceiptsPage` keeps `selectedReceiptId`, renders the cached list row immediately, and reads the ledger from `useReceiptDetail(selectedReceiptId)` so the timeline and derived amounts stay fresh after a payment.
- `canVoid` is `usePermissions().has("receipts.payments.record")`. The session exposes it once the API grants the new permission; hide the action when absent.

- [ ] **Step 1: Write the failing helper test**

`receipt-payments.test.ts`: 2m of 10m → 20; 0 → 0; overpaid → 100; `matchesStatus` covers unpaid/partial/paid/overdue and treats an overdue partial as overdue.

Run: `bun test apps/web/src/lib/receipt-payments.test.ts`
Expected: FAIL — module not found.

- [ ] **Step 2: Implement the helpers and progress component**

- `progressPercent`: `Math.min(100, Math.max(0, Math.round((paid / total) * 100)))`, returning 0 when total is 0.
- `matchesStatus`: derive the receipt's filter bucket; `overdue` matches when `isOverdue`, otherwise bucket by `status`; `all` always matches.
- `ReceiptPaymentProgress`: 2px track `bg-muted`, fill `bg-status-warning` when partial/unpaid and `bg-status-success` when paid; label `۲۰٪ پرداخت شده` via `localizeDigits`.

Run the helper test. Expected: PASS.

- [ ] **Step 3: Implement the timeline and payment sheet**

- `ReceiptPaymentsTimeline`: each row shows date (`formatDate`), method label, `PriceValue`, recorder, reference/note. Voided rows get `line-through text-muted-foreground` and the reason.
- `PaymentSheet`: `Sheet` + `PriceInput` + method chips + date input + reference/note. Chips: `مانده کامل` fills remaining, `نصف` fills half, `+۱ میلیون` adds. Disable submit when amount is 0 or above remaining; show the remaining under the input. Submit label states the amount. Generate the idempotency key with `crypto.randomUUID()` in a `useRef` reset on open.

- [ ] **Step 4: Wire the detail dialog**

Add status badge + due date to the header, replace the single amount block with total/paid/remaining + progress, add the timeline, and add `ثبت پرداخت` when `remaining > 0`. Add a void action per non-voided row behind a confirm dialog. Wire `onSubmit` as `async (input) => { await recordPayment(receipt.id, input); }` so the sheet's `Promise<void>` contract holds.

- [ ] **Step 5: Wire the actions through the store**

Expose `recordPayment` and `voidPayment` from `useStore()` next to `createReceipt` and pass them to the receipts page. After success, close the sheet; query invalidation re-renders the derived receipt.

- [ ] **Step 6: Test and typecheck**

Run: `bun test apps/web/src/lib/receipt-payments.test.ts`, `bun run typecheck`, `bun run lint`.
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add apps/web/src
git commit -m "feat(web): record payments from the receipt detail"
```

---

### Task 8: List progress, status filters, and wizard payment choice

**Files:**
- Modify: `apps/web/src/components/ReceiptsPage.tsx:65-380`
- Modify: `apps/web/src/components/wizards/ReceiptWizard.tsx:107-201`, `:460-560`, `:660-690`
- Modify: `apps/web/src/lib/i18n.tsx` (both locales)

**Interfaces:**
- Consumes: `progressPercent`, `matchesStatus`, `ReceiptStatus`, `PaymentMethod` from Task 7/6.
- Produces: `ReceiptStatusFilter = "all" | "unpaid" | "partial" | "paid" | "overdue"`; `ReceiptSort` gains `"remainingHigh" | "dueSoon"`.

- [ ] **Step 1: Extend the list**

- Amount cell: keep the total, add `ReceiptPaymentProgress` and `۸٬۰۰۰٬۰۰۰ مانده` under it.
- Status badge beside the category: success for paid, warning for partial/overdue, secondary for unpaid. Overdue wins over partial.
- Mobile row: same badge plus a `+` IconButton (44px) for unpaid/partial that opens the payment sheet.
- Filters: add a status FilterGroup; `matchesStatus` applies before search.
- Sorts: `بیشترین مانده` (remaining desc) and `نزدیکترین سررسید` (due date asc, no-due last).

- [ ] **Step 2: Add the wizard choice**

Below the amount block, two chip buttons in the existing category-pill style: `پرداخت شد` (default) and `بعداً پرداخت میکنم`. When "later" is selected, show an optional `تاریخ سررسید` native date input; when "paid", hide it. On submit send `paidAmount: parsedAmount` for "paid", omit it for "later", and include `dueOn` when set. Keep the submit enabled only for a positive amount and category.

- [ ] **Step 3: Add copy in both locales**

Add the keys listed in the spec (`receiptStatus*`, `receiptPaid`, `receiptRemaining`, `receiptDueDate`, `receiptPaidNow`, `receiptPayLater`, `recordPayment`, `paymentAmount`, `paymentMethod`, `paymentDate`, `paymentReference`, `voidPayment`, `voidReason`, `paidProgress`, `remainingAmount`, `paymentRecorded`). Every key must exist in `fa` and `en`; `MessageKey` is inferred from `en`.

- [ ] **Step 4: Verify**

Run: `bun run typecheck`, `bun run lint`, `bun run build`.
Expected: PASS. Manually open `/receipts` in `fa` and check: digits are Persian, the default wizard path still creates a fully paid receipt in one submit, and an unpaid row shows the `+` action.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src
git commit -m "feat(web): show payment progress and status in receipts"
```

---

### Task 9: Demo seed, docs, and dev reset

**Files:**
- Create: `apps/api/internal/modules/receipts/demo_seed.go`
- Modify: `apps/api/cmd/seed/main.go:1-26`
- Modify: `apps/api/docs/dev-data.md:55-70`
- Modify: `apps/api/docs/modules/receipts.md`
- Modify: `README.md:48-57`

**Interfaces:**
- Produces: `func SeedDemoReceipts(ctx context.Context, db *sql.DB) error`, idempotent, called after `inventory.SeedDemoData`.

- [ ] **Step 1: Write the seed**

Four fixed-UUID, file-less receipts (allowed by migration 00012) uploaded by a `seed-demo` subject with display name `دمو`:

| Case | Total | Payments | Due |
| --- | --- | --- | --- |
| fully paid | 4,500,000 | 4,500,000 cash | none |
| unpaid future | 10,000,000 | none | today + 7 |
| partial | 10,000,000 | 2,000,000 transfer, 1,000,000 cash | today + 14 |
| overdue | 6,000,000 | 2,400,000 cash | today − 5 |

Use `ON CONFLICT (id) DO NOTHING` for both tables and `ON CONFLICT (subject_id) DO UPDATE SET display_name=EXCLUDED.display_name` for the subject. Dates come from `(now() AT TIME ZONE 'Asia/Tehran')::date`.

- [ ] **Step 2: Reset the dev database and seed**

```bash
dropdb --if-exists fryto_ops && createdb fryto_ops
bun --env-file=apps/api/.env run -- go -C apps/api run ./cmd/migrate
bun --env-file=apps/api/.env run -- go -C apps/api run ./cmd/seed
```

Expected: migrate and seed exit 0; re-running seed inserts nothing new; `/receipts` shows the four states.

- [ ] **Step 3: Update docs**

- `docs/modules/receipts.md`: add a `## Payments` section covering the ledger, derived values, overpay guard, idempotency, voids, and the fact that CSV columns are appended.
- `docs/dev-data.md`: replace the "No receipts are seeded" bullet with the four seeded cases.
- `README.md`: extend the Receipts paragraph with partial payments and link the spec.

- [ ] **Step 4: Run the full gate**

```bash
bun run lint
bun run typecheck
bun test
bun run build
GOWORK=off go -C apps/api build ./...
go -C apps/api run ./cmd/openapi-check
FRYTO_TEST_DATABASE_URL=postgres://fryto_ops:...@localhost:5432/fryto_ops_test?sslmode=disable FRYTO_TEST_ALLOW_DB_RESET=true GOWORK=off go -C apps/api test ./internal/modules/receipts -v
```

Expected: all exit 0; no integration test says `SKIP`.

- [ ] **Step 5: Commit**

```bash
git add apps/api/cmd/seed apps/api/internal/modules/receipts apps/api/docs README.md
git commit -m "chore: seed and document receipt payments"
```

---

## Manual verification (after Task 9)

1. Create a 10,000,000 receipt with `بعداً پرداخت میکنم` and no due date → row shows `پرداختنشده`, progress 0%.
2. Record 2,000,000 → detail shows `۲۰٪`, remaining 8,000,000, timeline one entry.
3. Tap `مانده کامل` and submit → status `تسویهشده`, `+` action disappears, progress full.
4. Try to submit 1,000,000 on the settled receipt → the sheet is not reachable; direct API returns `409`.
5. Void the 2,000,000 payment → status returns to `partial`, row stays in the timeline with the reason.
6. Set the overdue seed's due date in the past, open the list → badge `سررسید گذشته`, filter matches it.
7. Switch to `en` → labels are English, numerals Latin; switch back → Persian numerals.
