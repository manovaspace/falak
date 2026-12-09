-- name: UpsertSupplierUnitConversion :one
INSERT INTO discrepancies.supplier_unit_conversions (
  org_id, supplier_party_id, item_id, supplier_unit, stock_unit, factor
) VALUES (
  sqlc.arg(org_id),
  sqlc.arg(supplier_party_id),
  sqlc.arg(item_id),
  btrim(sqlc.arg(supplier_unit)),
  btrim(sqlc.arg(stock_unit)),
  sqlc.arg(factor)
)
ON CONFLICT (org_id, supplier_party_id, item_id, supplier_unit)
DO UPDATE SET
  stock_unit = EXCLUDED.stock_unit,
  factor = EXCLUDED.factor,
  updated_at = now()
RETURNING id, org_id, supplier_party_id, item_id, supplier_unit, stock_unit, factor::text AS factor, created_at, updated_at;

-- name: GetSupplierUnitConversion :one
SELECT id, org_id, supplier_party_id, item_id, supplier_unit, stock_unit, factor::text AS factor, created_at, updated_at
FROM discrepancies.supplier_unit_conversions
WHERE org_id = sqlc.arg(org_id)
  AND supplier_party_id = sqlc.arg(supplier_party_id)
  AND item_id = sqlc.arg(item_id)
  AND lower(supplier_unit) = lower(btrim(sqlc.arg(supplier_unit)));

-- name: ListSupplierUnitConversions :many
SELECT id, org_id, supplier_party_id, item_id, supplier_unit, stock_unit, factor::text AS factor, created_at, updated_at
FROM discrepancies.supplier_unit_conversions
WHERE org_id = sqlc.arg(org_id)
  AND (sqlc.narg(supplier_party_id)::uuid IS NULL OR supplier_party_id = sqlc.narg(supplier_party_id)::uuid)
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id)::uuid)
ORDER BY updated_at DESC, id;

-- name: DeleteSupplierUnitConversion :execrows
DELETE FROM discrepancies.supplier_unit_conversions
WHERE org_id = sqlc.arg(org_id)
  AND id = sqlc.arg(id);
