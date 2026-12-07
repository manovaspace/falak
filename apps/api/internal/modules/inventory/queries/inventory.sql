-- name: GetCategory :one
SELECT id,parent_id,slug,name_fa,name_en,icon,sort_order,path::text,depth,is_active,created_at
FROM inventory.categories WHERE id=$1 AND org_id=$2;

-- name: GetLocation :one
SELECT id,site_id,parent_id,code,name_fa,name_en,type,path::text,is_active,is_facility,zone_slug,class_slug,storage_capability,nlevel(path)-1,created_at,updated_at
FROM inventory.locations WHERE id=$1 AND org_id=$2;

-- name: GetItem :one
SELECT i.id,i.category_id,c.slug,i.sku,i.name_fa,i.name_en,i.unit,i.min_threshold,i.warn_threshold,i.target_stock,i.storage_requirement,i.image_slug,i.glyph,i.color,i.is_active,i.created_at,i.updated_at,i.extras
FROM inventory.items i JOIN inventory.categories c ON c.id=i.category_id
WHERE i.id=$1 AND i.org_id=$2 AND c.org_id=$2;

-- name: GetReason :one
SELECT id, slug, name_fa, name_en, type, is_other, is_active, created_at
FROM inventory.reasons WHERE id=$1 AND org_id=$2;

-- name: SetReasonActive :execrows
UPDATE inventory.reasons SET is_active=$2 WHERE id=$1 AND org_id=$3;

-- name: GetMovementSummary :many
WITH ops AS (
	SELECT COALESCE(sm.batch_id, sm.id) AS op_id,
	       CASE sm.movement_type
	         WHEN 'INBOUND' THEN 'intake'
	         WHEN 'TRANSFER_OUT' THEN 'transfer'
	         WHEN 'OUTBOUND' THEN 'usage'
	         WHEN 'CONSUME' THEN 'usage'
	         WHEN 'WASTE' THEN 'waste'
	         WHEN 'ADJUSTMENT' THEN 'adjust'
	       END AS kind,
	       sm.created_at AT TIME ZONE $3::text AS local_at
	FROM inventory.stock_movements sm
	WHERE sm.org_id = $6 AND sm.created_at >= $1 AND sm.created_at < $2
	  AND ($4::text = '' OR sm.operator_id = $4)
	  AND (NOT sqlc.arg(restrict_visibility)::boolean OR (
	    (NULLIF(sqlc.arg(read_all_locs_csv)::text, '') IS NOT NULL AND (
	      sm.location_id = ANY(string_to_array(sqlc.arg(read_all_locs_csv)::text, ',')::uuid[]) OR (sm.movement_type = 'TRANSFER_OUT' AND EXISTS (
	        SELECT 1 FROM inventory.stock_movements incoming
	        WHERE incoming.org_id = $6 AND incoming.movement_type = 'TRANSFER_IN'
	          AND incoming.location_id = ANY(string_to_array(sqlc.arg(read_all_locs_csv)::text, ',')::uuid[]) AND incoming.item_id = sm.item_id
	          AND ((sm.batch_id IS NOT NULL AND incoming.batch_id = sm.batch_id)
	            OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id = sm.reference_id))
	      ))
	    ))
	    OR
	    (sm.operator_id = sqlc.arg(caller_subject)::text AND (
	      sqlc.arg(all_own)::boolean OR (NULLIF(sqlc.arg(read_own_locs_csv)::text, '') IS NOT NULL AND (
	        sm.location_id = ANY(string_to_array(sqlc.arg(read_own_locs_csv)::text, ',')::uuid[]) OR (sm.movement_type = 'TRANSFER_OUT' AND EXISTS (
	          SELECT 1 FROM inventory.stock_movements incoming
	          WHERE incoming.org_id = $6 AND incoming.movement_type = 'TRANSFER_IN'
	            AND incoming.location_id = ANY(string_to_array(sqlc.arg(read_own_locs_csv)::text, ',')::uuid[]) AND incoming.item_id = sm.item_id
	            AND ((sm.batch_id IS NOT NULL AND incoming.batch_id = sm.batch_id)
	              OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id = sm.reference_id))
	        ))
	      ))
	    ))
	  ))
)
SELECT ((CASE WHEN $5::text = 'day' THEN date_trunc('day', local_at)
             ELSE date_trunc('day', local_at) + floor(extract(hour FROM local_at) / 3) * interval '3 hours'
        END) AT TIME ZONE $3::text)::timestamptz AS bucket_start,
       kind::text AS kind, COUNT(DISTINCT op_id)
FROM ops WHERE kind IS NOT NULL
GROUP BY 1, 2 ORDER BY 1;

-- name: ReasonExists :one
SELECT EXISTS(SELECT 1 FROM inventory.reasons WHERE id=$1 AND org_id=$2);

-- name: InsertReason :exec
INSERT INTO inventory.reasons(id, slug, name_fa, name_en, type, is_other, is_active, created_at, org_id)
VALUES($1, $2, $3, $4, $5, $6, TRUE, now(), $7);

-- name: UpdateReason :exec
UPDATE inventory.reasons SET slug=$2, name_fa=$3, name_en=$4, type=$5, is_other=$6
WHERE id=$1 AND org_id=$7;
