-- Valuation snapshots: org unit preferences, snapshot writes, current rows, history and manual overrides.
-- Nullable numeric and uuid columns are selected as text with '' for NULL so the
-- Go mapping keeps the exact ::text output and NULL semantics.

-- name: ListOrgValuationUnitCodes :many
SELECT unit_code
FROM expenses.org_valuation_units
WHERE org_id = sqlc.arg(org_id)
ORDER BY position ASC, unit_code ASC;

-- name: InsertValuationSnapshot :exec
INSERT INTO expenses.valuations (
    id, org_id, record_type, record_id, unit_code,
    rate_quote_id, rate_in_irr, quoted_at, equivalent_amount,
    is_stale, is_manual_override, record_version
) VALUES (
    sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(record_type), sqlc.arg(record_id), sqlc.arg(unit_code),
    sqlc.narg(rate_quote_id), sqlc.narg(rate_in_irr)::numeric, sqlc.narg(quoted_at), sqlc.narg(equivalent_amount)::numeric,
    sqlc.arg(is_stale), false, sqlc.arg(record_version)
);

-- name: SupersedeCurrentEntryValuations :exec
UPDATE expenses.valuations
SET superseded_at = now(), superseded_reason = 'edited'
WHERE org_id = sqlc.arg(org_id)
  AND record_type = 'entry'
  AND record_id = sqlc.arg(record_id)
  AND superseded_at IS NULL;

-- name: ListCurrentValuationRows :many
SELECT v.record_id::text AS record_id,
       v.id::text AS id,
       v.unit_code,
       CASE WHEN v.rate_quote_id IS NULL THEN '' ELSE v.rate_quote_id::text END AS rate_quote_id,
       CASE WHEN v.rate_in_irr IS NULL THEN '' ELSE v.rate_in_irr::text END AS rate_in_irr,
       v.quoted_at,
       CASE WHEN v.equivalent_amount IS NULL THEN '' ELSE v.equivalent_amount::text END AS equivalent_amount,
       v.is_stale,
       v.is_manual_override
FROM expenses.valuations v
LEFT JOIN expenses.org_valuation_units ovu
  ON ovu.org_id = v.org_id AND ovu.unit_code = v.unit_code
WHERE v.org_id = sqlc.arg(org_id)
  AND v.record_type = sqlc.arg(record_type)
  AND v.record_id = ANY(string_to_array(NULLIF(sqlc.arg(record_ids_csv)::text, ''), ',')::uuid[])
  AND v.superseded_at IS NULL
ORDER BY COALESCE(ovu.position, 999) ASC, v.unit_code ASC;

-- name: EntryValuationRecordExists :one
SELECT EXISTS(
    SELECT 1
    FROM expenses.expenses
    WHERE org_id = sqlc.arg(org_id)
      AND id = sqlc.arg(id)
      AND record_status IN ('posted', 'void')
);

-- name: ListEntryValuationHistory :many
SELECT v.record_id::text AS record_id,
       v.id::text AS id,
       v.unit_code,
       CASE WHEN v.rate_quote_id IS NULL THEN '' ELSE v.rate_quote_id::text END AS rate_quote_id,
       CASE WHEN v.rate_in_irr IS NULL THEN '' ELSE v.rate_in_irr::text END AS rate_in_irr,
       v.quoted_at,
       CASE WHEN v.equivalent_amount IS NULL THEN '' ELSE v.equivalent_amount::text END AS equivalent_amount,
       v.is_stale,
       v.is_manual_override,
       v.override_actor,
       v.override_reason,
       v.computed_at,
       v.record_version,
       v.superseded_at,
       v.superseded_reason
FROM expenses.valuations v
LEFT JOIN expenses.org_valuation_units ovu
  ON ovu.org_id = v.org_id AND ovu.unit_code = v.unit_code
WHERE v.org_id = sqlc.arg(org_id)
  AND v.record_type = 'entry'
  AND v.record_id = sqlc.arg(record_id)
ORDER BY (v.superseded_at IS NOT NULL) ASC, COALESCE(ovu.position, 999) ASC, v.unit_code ASC, v.computed_at DESC, v.id DESC;

-- name: GetExpenseAmountMinorUnits :one
SELECT amount_minor_units::text
FROM expenses.expenses
WHERE org_id = sqlc.arg(org_id) AND id = sqlc.arg(id);

-- name: GetCurrentEntryValuationRate :one
SELECT CASE WHEN rate_in_irr IS NULL THEN '' ELSE rate_in_irr::text END
FROM expenses.valuations
WHERE org_id = sqlc.arg(org_id)
  AND record_type = 'entry'
  AND record_id = sqlc.arg(record_id)
  AND unit_code = sqlc.arg(unit_code)
  AND superseded_at IS NULL;

-- name: SupersedeCurrentEntryUnitValuation :exec
UPDATE expenses.valuations
SET superseded_at = now(), superseded_reason = 'overridden'
WHERE org_id = sqlc.arg(org_id)
  AND record_type = 'entry'
  AND record_id = sqlc.arg(record_id)
  AND unit_code = sqlc.arg(unit_code)
  AND superseded_at IS NULL;

-- name: InsertManualValuationOverride :exec
INSERT INTO expenses.valuations (
    id, org_id, record_type, record_id, unit_code,
    rate_quote_id, rate_in_irr, quoted_at, equivalent_amount,
    is_stale, is_manual_override, override_actor, override_reason,
    record_version
) VALUES (
    sqlc.arg(id), sqlc.arg(org_id), 'entry', sqlc.arg(record_id), sqlc.arg(unit_code),
    NULL, sqlc.arg(rate_in_irr)::numeric, NULL, sqlc.arg(equivalent_amount)::numeric,
    false, true, sqlc.arg(override_actor), sqlc.arg(override_reason),
    sqlc.arg(record_version)
);
