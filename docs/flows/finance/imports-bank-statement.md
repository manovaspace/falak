---
id: finance/imports-bank-statement
module: finance
personas: [owner, admin, accountant]
devices: [phone, tablet, desktop]
routes: [/finance/accounts, /finance/imports]
permissions: [imports.read, imports.review]
entitlement: finance
status: approved
---

# Bank statement import (درون‌ریزی صورت‌حساب بانکی)

## Job
Upload a bank statement CSV/TSV for one money account, stage its lines idempotently without duplicating already-imported rows, and review each pending line (`accept_as_draft`, `match`, or `skip`).

## Entry points
- Account detail sheet (`/finance/accounts`) or `/finance/imports` action «درون‌ریزی صورت‌حساب» (gated by `imports.review`).

## Steps
1. Choose the target money account, period (`period_start` .. `period_end`), amount unit (`toman` or `rial`), and select a CSV/TSV bank export file.
2. Submit to `POST /api/v1/imports/bank-statements`. The server stages new lines and reports `created_count`, `already_seen_external_ids`, and `replayed`.
3. Review staged lines in the batch detail list (`GET /api/v1/imports/batches/:id`):
   - **Accept as draft** (`accept_as_draft`): marks the line accepted for draft creation.
   - **Match** (`match`): links the line to an existing payment/transaction record (`matched_record_id`).
   - **Skip** (`skip`): ignores the line (for example, opening balance or duplicate).
   - Once no `pending` lines remain, the batch status transitions from `staged` to `reviewed`.

## Acceptance
- Given the same CSV uploaded twice for an account and period, the second upload returns `replayed: true` with `200` and creates zero new batches or lines.
- Given a caller without `imports.review`, `POST /api/v1/imports/bank-statements` returns `403`.
