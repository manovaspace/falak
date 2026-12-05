-- Receipt projection and void tombstone writes (ADR-082). Written inside the
-- inbox-claimed transaction of the receive-first and receive-voided consumers.

-- name: InsertUnbilledReceipt :execrows
INSERT INTO expenses.unbilled_receipts (org_id, batch_id, site_id, supplier_party_id, received_at)
VALUES (sqlc.arg(org_id), sqlc.arg(batch_id), sqlc.arg(site_id), sqlc.arg(supplier_party_id), sqlc.arg(received_at))
ON CONFLICT (org_id, batch_id) DO NOTHING;

-- name: InsertUnbilledReceiptLine :exec
INSERT INTO expenses.unbilled_receipt_lines (org_id, batch_id, line_index, item_id, location_id, quantity)
VALUES (sqlc.arg(org_id), sqlc.arg(batch_id), sqlc.arg(line_index), sqlc.arg(item_id), sqlc.arg(location_id), sqlc.arg(quantity));

-- name: InsertVoidedReceipt :exec
INSERT INTO expenses.voided_receipts (org_id, batch_id) VALUES (sqlc.arg(org_id), sqlc.arg(batch_id))
ON CONFLICT (org_id, batch_id) DO NOTHING;
