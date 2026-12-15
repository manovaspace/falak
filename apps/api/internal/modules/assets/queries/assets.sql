-- name: ListAssetClasses :many
SELECT id, org_id, name, useful_life_months, depreciation_method, residual_percent, service_interval_days, is_active, created_at, updated_at
FROM assets.asset_classes
WHERE org_id = sqlc.arg(org_id)
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
ORDER BY name ASC, id ASC;

-- name: GetAssetClass :one
SELECT id, org_id, name, useful_life_months, depreciation_method, residual_percent, service_interval_days, is_active, created_at, updated_at
FROM assets.asset_classes
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);

-- name: InsertAssetClass :one
INSERT INTO assets.asset_classes (id, org_id, name, useful_life_months, depreciation_method, residual_percent, service_interval_days, is_active)
VALUES (sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(name), sqlc.narg(useful_life_months), sqlc.arg(depreciation_method), sqlc.narg(residual_percent), sqlc.narg(service_interval_days), sqlc.arg(is_active))
RETURNING id, org_id, name, useful_life_months, depreciation_method, residual_percent, service_interval_days, is_active, created_at, updated_at;

-- name: UpdateAssetClass :one
UPDATE assets.asset_classes
SET name = sqlc.arg(name),
    useful_life_months = sqlc.narg(useful_life_months),
    depreciation_method = sqlc.arg(depreciation_method),
    residual_percent = sqlc.narg(residual_percent),
    service_interval_days = sqlc.narg(service_interval_days),
    is_active = sqlc.arg(is_active),
    version = version + 1,
    updated_at = now()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
RETURNING id, org_id, name, useful_life_months, depreciation_method, residual_percent, service_interval_days, is_active, created_at, updated_at;

-- name: ListAssets :many
SELECT id, org_id, class_id, code, name, brand, model, serial, site_id, location_label, custodian_party_id,
       ownership, acquired_on, acquisition, cost_minor_units, quantity, warranty_until, insured_until, insurance_ref,
       status, status_at, disposal_kind, notes, version, created_at, updated_at
FROM assets.assets
WHERE org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(class_id)::uuid IS NULL OR class_id = sqlc.narg(class_id)::uuid)
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
  AND (sqlc.arg(search)::text = '' OR code ILIKE '%' || sqlc.arg(search)::text || '%' OR name ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(brand, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(model, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(serial, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(location_label, '') ILIKE '%' || sqlc.arg(search)::text || '%')
  AND (sqlc.narg(from_date)::date IS NULL OR COALESCE(acquired_on, created_at::date) >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR COALESCE(acquired_on, created_at::date) <= sqlc.narg(to_date)::date)
ORDER BY code ASC, id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountAssets :one
SELECT count(*)
FROM assets.assets
WHERE org_id = sqlc.arg(org_id)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(site_ids_csv)::text, ''), ',')::uuid[]))
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (sqlc.narg(class_id)::uuid IS NULL OR class_id = sqlc.narg(class_id)::uuid)
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
  AND (sqlc.arg(search)::text = '' OR code ILIKE '%' || sqlc.arg(search)::text || '%' OR name ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(brand, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(model, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(serial, '') ILIKE '%' || sqlc.arg(search)::text || '%' OR COALESCE(location_label, '') ILIKE '%' || sqlc.arg(search)::text || '%')
  AND (sqlc.narg(from_date)::date IS NULL OR COALESCE(acquired_on, created_at::date) >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR COALESCE(acquired_on, created_at::date) <= sqlc.narg(to_date)::date);

-- name: GetAsset :one
SELECT id, org_id, class_id, code, name, brand, model, serial, site_id, location_label, custodian_party_id,
       ownership, acquired_on, acquisition, cost_minor_units, quantity, warranty_until, insured_until, insurance_ref,
       status, status_at, disposal_kind, notes, version, created_at, updated_at
FROM assets.assets
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
FOR UPDATE;

-- name: GetAssetByCode :one
SELECT id, org_id, class_id, code, name, brand, model, serial, site_id, location_label, custodian_party_id,
       ownership, acquired_on, acquisition, cost_minor_units, quantity, warranty_until, insured_until, insurance_ref,
       status, status_at, disposal_kind, notes, version, created_at, updated_at
FROM assets.assets
WHERE org_id = sqlc.arg(org_id) AND code = sqlc.arg(code);

-- name: InsertAsset :one
INSERT INTO assets.assets (
  id, org_id, class_id, code, name, brand, model, serial, site_id, location_label, custodian_party_id,
  ownership, acquired_on, acquisition, cost_minor_units, quantity, warranty_until, insured_until, insurance_ref,
  status, status_at, disposal_kind, notes
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(class_id), sqlc.arg(code), sqlc.arg(name), sqlc.narg(brand), sqlc.narg(model), sqlc.narg(serial),
  sqlc.arg(site_id), sqlc.narg(location_label), sqlc.narg(custodian_party_id),
  sqlc.arg(ownership), sqlc.arg(acquired_on), sqlc.arg(acquisition), sqlc.narg(cost_minor_units), sqlc.arg(quantity),
  sqlc.narg(warranty_until), sqlc.narg(insured_until), sqlc.narg(insurance_ref),
  sqlc.arg(status), sqlc.arg(status_at), sqlc.narg(disposal_kind), sqlc.narg(notes)
)
RETURNING id, org_id, class_id, code, name, brand, model, serial, site_id, location_label, custodian_party_id,
          ownership, acquired_on, acquisition, cost_minor_units, quantity, warranty_until, insured_until, insurance_ref,
          status, status_at, disposal_kind, notes, version, created_at, updated_at;

-- name: UpdateAssetState :exec
UPDATE assets.assets
SET class_id = sqlc.arg(class_id),
    code = sqlc.arg(code),
    name = sqlc.arg(name),
    brand = sqlc.narg(brand),
    model = sqlc.narg(model),
    serial = sqlc.narg(serial),
    site_id = sqlc.arg(site_id),
    location_label = sqlc.narg(location_label),
    custodian_party_id = sqlc.narg(custodian_party_id),
    ownership = sqlc.arg(ownership),
    acquired_on = sqlc.arg(acquired_on),
    acquisition = sqlc.arg(acquisition),
    cost_minor_units = sqlc.narg(cost_minor_units),
    quantity = sqlc.arg(quantity),
    warranty_until = sqlc.narg(warranty_until),
    insured_until = sqlc.narg(insured_until),
    insurance_ref = sqlc.narg(insurance_ref),
    status = sqlc.arg(status),
    status_at = sqlc.arg(status_at),
    disposal_kind = sqlc.narg(disposal_kind),
    notes = sqlc.narg(notes),
    updated_at = now()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);

-- name: InsertAssetEvent :exec
INSERT INTO assets.asset_events (
  id, org_id, asset_id, kind, occurred_at, actor_subject,
  from_site_id, to_site_id, from_location_label, to_location_label,
  from_custodian_party_id, to_custodian_party_id, from_status, to_status, disposal_kind, note
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(asset_id), sqlc.arg(kind), sqlc.arg(occurred_at), sqlc.arg(actor_subject),
  sqlc.narg(from_site_id), sqlc.narg(to_site_id), sqlc.narg(from_location_label), sqlc.narg(to_location_label),
  sqlc.narg(from_custodian_party_id), sqlc.narg(to_custodian_party_id), sqlc.narg(from_status), sqlc.narg(to_status),
  sqlc.narg(disposal_kind), sqlc.narg(note)
);

-- name: ListAssetEvents :many
SELECT id, asset_id, kind, occurred_at, actor_subject,
       from_site_id, to_site_id, from_location_label, to_location_label,
       from_custodian_party_id, to_custodian_party_id, from_status, to_status, disposal_kind, note
FROM assets.asset_events
WHERE org_id = sqlc.arg(org_id) AND asset_id = sqlc.arg(asset_id)
ORDER BY occurred_at DESC, id DESC;

-- name: ListAssetRevisions :many
SELECT id, asset_id, revision, parent_revision, restored_from, action, actor_subject, created_at, snapshot, changes
FROM assets.asset_revisions
WHERE org_id = sqlc.arg(org_id) AND asset_id = sqlc.arg(asset_id)
ORDER BY revision DESC;
