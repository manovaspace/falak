-- name: InsertDiscrepancy :one
INSERT INTO discrepancies.discrepancies (
    id, org_id, site_id, kind, status,
    expected, actual, difference, unit,
    detected_at, assigned_role, assignee_subject, due_on
) VALUES (
    $1, $2, $3, $4, 'open',
    $5, $6, $7, $8,
    $9, $10, $11, $12
)
RETURNING id, org_id, site_id, kind, status,
          expected::text, actual::text, difference::text, unit,
          detected_at, assigned_role, assignee_subject, due_on,
          resolution_kind, resolution_note, resolved_by_subject, resolved_at,
          created_at, updated_at;

-- name: InsertDiscrepancyRef :exec
INSERT INTO discrepancies.discrepancy_refs (
    id, org_id, discrepancy_id, ref_role, module, type, record_id, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
);

-- name: GetDiscrepancy :one
SELECT id, org_id, site_id, kind, status,
       expected::text, actual::text, difference::text, unit,
       detected_at, assigned_role, assignee_subject, due_on,
       resolution_kind, resolution_note, resolved_by_subject, resolved_at,
       created_at, updated_at
FROM discrepancies.discrepancies
WHERE org_id = $1 AND id = $2;

-- name: GetDiscrepancyForUpdate :one
SELECT id, org_id, site_id, kind, status,
       expected::text, actual::text, difference::text, unit,
       detected_at, assigned_role, assignee_subject, due_on,
       resolution_kind, resolution_note, resolved_by_subject, resolved_at,
       created_at, updated_at
FROM discrepancies.discrepancies
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: ListDiscrepancyRefsByDiscrepancyIDs :many
SELECT discrepancy_id, ref_role, module, type, record_id, version
FROM discrepancies.discrepancy_refs
WHERE org_id = $1
  AND discrepancy_id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[])
ORDER BY created_at ASC, id ASC;

-- name: ResolveDiscrepancy :one
UPDATE discrepancies.discrepancies
SET status = 'resolved',
    resolution_kind = $3,
    resolution_note = $4,
    resolved_by_subject = $5,
    resolved_at = now(),
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'open'
RETURNING id, org_id, site_id, kind, status,
          expected::text, actual::text, difference::text, unit,
          detected_at, assigned_role, assignee_subject, due_on,
          resolution_kind, resolution_note, resolved_by_subject, resolved_at,
          created_at, updated_at;

-- name: DismissDiscrepancy :one
UPDATE discrepancies.discrepancies
SET status = 'dismissed',
    resolution_kind = 'dismissed',
    resolution_note = $3,
    resolved_by_subject = $4,
    resolved_at = now(),
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'open'
RETURNING id, org_id, site_id, kind, status,
          expected::text, actual::text, difference::text, unit,
          detected_at, assigned_role, assignee_subject, due_on,
          resolution_kind, resolution_note, resolved_by_subject, resolved_at,
          created_at, updated_at;

-- name: OpenDiscrepancyIDsBySourceForUpdate :many
SELECT d.id
FROM discrepancies.discrepancies d
WHERE d.org_id = $1
  AND d.status = 'open'
  AND EXISTS (
      SELECT 1
      FROM discrepancies.discrepancy_refs dr
      WHERE dr.org_id = d.org_id
        AND dr.discrepancy_id = d.id
        AND dr.ref_role = 'source'
        AND dr.module = $2
        AND dr.type = $3
        AND dr.record_id = $4
  )
ORDER BY d.id ASC
FOR UPDATE;

-- name: CloseDiscrepancyByID :execrows
UPDATE discrepancies.discrepancies
SET status = 'resolved',
    resolution_kind = 'auto_closed',
    resolution_note = $3,
    resolved_by_subject = $4,
    resolved_at = now(),
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'open';

-- name: UpsertTolerance :one
INSERT INTO discrepancies.tolerances (
    id, org_id, target_type, target_id, percent, absolute_amount, unit
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (org_id, target_type, target_id) DO UPDATE
SET percent = EXCLUDED.percent,
    absolute_amount = EXCLUDED.absolute_amount,
    unit = EXCLUDED.unit,
    updated_at = now()
RETURNING id, org_id, target_type, target_id,
          COALESCE(percent::text, '')::text AS percent,
          COALESCE(absolute_amount::text, '')::text AS absolute_amount,
          unit,
          created_at, updated_at;

-- name: GetTolerance :one
SELECT id, org_id, target_type, target_id,
       COALESCE(percent::text, '')::text AS percent,
       COALESCE(absolute_amount::text, '')::text AS absolute_amount,
       unit,
       created_at, updated_at
FROM discrepancies.tolerances
WHERE org_id = $1 AND target_type = $2 AND target_id = $3;

-- name: SummaryOpenTotals :one
SELECT COUNT(*)::int AS total_open,
       COUNT(*) FILTER (WHERE due_on IS NOT NULL AND due_on < (now() AT TIME ZONE 'Asia/Tehran')::date)::int AS overdue_count
FROM discrepancies.discrepancies
WHERE org_id = $1
  AND status = 'open'
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]));

-- name: SummaryOpenByModule :many
WITH attributed AS (
  SELECT d.id, dr.module
  FROM discrepancies.discrepancies d
  JOIN discrepancies.discrepancy_refs dr
    ON dr.org_id = d.org_id
   AND dr.discrepancy_id = d.id
   AND dr.ref_role = 'source'
  WHERE d.org_id = $1
    AND d.status = 'open'
    AND (sqlc.narg(site_id)::uuid IS NULL OR d.site_id = sqlc.narg(site_id)::uuid)
    AND (NOT sqlc.arg(restrict_sites)::boolean OR d.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
  UNION
  SELECT d.id, 'inventory'::text AS module
  FROM discrepancies.discrepancies d
  WHERE d.org_id = $1
    AND d.status = 'open'
    AND d.kind IN ('quantity_short', 'quantity_over')
    AND (sqlc.narg(site_id)::uuid IS NULL OR d.site_id = sqlc.narg(site_id)::uuid)
    AND (NOT sqlc.arg(restrict_sites)::boolean OR d.site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
)
SELECT module, COUNT(DISTINCT id)::int AS open_count
FROM attributed
GROUP BY module
ORDER BY module ASC;

-- name: SummaryOpenBySite :many
SELECT site_id, COUNT(*)::int AS open_count
FROM discrepancies.discrepancies
WHERE org_id = $1
  AND status = 'open'
  AND (sqlc.narg(site_id)::uuid IS NULL OR site_id = sqlc.narg(site_id)::uuid)
  AND (NOT sqlc.arg(restrict_sites)::boolean OR site_id = ANY(string_to_array(NULLIF(sqlc.arg(allowed_sites_csv)::text, ''), ',')::uuid[]))
GROUP BY site_id
ORDER BY site_id ASC NULLS LAST;

-- name: ReassignDiscrepancy :one
UPDATE discrepancies.discrepancies
SET assigned_role = COALESCE(NULLIF(sqlc.narg(assigned_role)::text, ''), assigned_role),
    assignee_subject = CASE
      WHEN sqlc.arg(clear_assignee)::boolean THEN NULL
      WHEN sqlc.narg(assignee_subject)::text IS NOT NULL THEN sqlc.narg(assignee_subject)::text
      ELSE assignee_subject
    END,
    due_on = CASE
      WHEN sqlc.arg(clear_due_on)::boolean THEN NULL
      WHEN sqlc.narg(due_on)::date IS NOT NULL THEN sqlc.narg(due_on)::date
      ELSE due_on
    END,
    updated_at = now()
WHERE org_id = $1 AND id = $2 AND status = 'open'
RETURNING id, org_id, site_id, kind, status,
          expected::text, actual::text, difference::text, unit,
          detected_at, assigned_role, assignee_subject, due_on,
          resolution_kind, resolution_note, resolved_by_subject, resolved_at,
          created_at, updated_at;

-- name: InsertDiscrepancyHistory :one
INSERT INTO discrepancies.discrepancy_history (
    id, org_id, discrepancy_id, event_kind, actor_subject,
    previous_assigned_role, new_assigned_role,
    previous_assignee_subject, new_assignee_subject,
    previous_due_on, new_due_on,
    resolution_kind, note
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7,
    $8, $9,
    $10, $11,
    $12, $13
)
RETURNING id, org_id, discrepancy_id, event_kind, actor_subject,
          previous_assigned_role, new_assigned_role,
          previous_assignee_subject, new_assignee_subject,
          previous_due_on, new_due_on,
          resolution_kind, note, created_at;

-- name: ListDiscrepancyHistory :many
SELECT id, org_id, discrepancy_id, event_kind, actor_subject,
       previous_assigned_role, new_assigned_role,
       previous_assignee_subject, new_assignee_subject,
       previous_due_on, new_due_on,
       resolution_kind, note, created_at
FROM discrepancies.discrepancy_history
WHERE org_id = $1 AND discrepancy_id = $2
ORDER BY created_at ASC, seq ASC;

-- name: ListOverdueOpenDiscrepancies :many
SELECT id, org_id, site_id, kind, status,
       expected::text, actual::text, difference::text, unit,
       detected_at, assigned_role, assignee_subject, due_on,
       resolution_kind, resolution_note, resolved_by_subject, resolved_at,
       created_at, updated_at
FROM discrepancies.discrepancies
WHERE org_id = $1
  AND status = 'open'
  AND due_on IS NOT NULL
  AND due_on < sqlc.arg(run_date)::date
ORDER BY due_on ASC, id ASC;

-- name: ListDiscrepancyStatusesByIDs :many
SELECT id, status, resolution_kind
FROM discrepancies.discrepancies
WHERE org_id = $1
  AND id = ANY(string_to_array(NULLIF(sqlc.arg(ids_csv)::text, ''), ',')::uuid[]);

-- name: ListDiscrepanciesBySourceRecords :many
SELECT DISTINCT d.id, dr.record_id AS source_record_id, dr.version AS source_version
FROM discrepancies.discrepancies d
JOIN discrepancies.discrepancy_refs dr
  ON dr.org_id = d.org_id
 AND dr.discrepancy_id = d.id
 AND dr.ref_role = 'source'
WHERE d.org_id = $1
  AND dr.module = $2
  AND dr.type = $3
  AND dr.record_id = ANY(string_to_array(NULLIF(sqlc.arg(record_ids_csv)::text, ''), ',')::uuid[])
ORDER BY d.id ASC;

-- name: ListOpenDiscrepanciesBySource :many
-- Open records of one source, oldest first. Reconciliation compares each one's kind
-- and difference with the desired state of the source (ADR-084).
SELECT d.id, d.kind, d.difference::text AS difference
FROM discrepancies.discrepancies d
WHERE d.org_id = sqlc.arg(org_id)
  AND d.status = 'open'
  AND EXISTS (
      SELECT 1
      FROM discrepancies.discrepancy_refs dr
      WHERE dr.org_id = d.org_id
        AND dr.discrepancy_id = d.id
        AND dr.ref_role = 'source'
        AND dr.module = sqlc.arg(source_module)
        AND dr.type = sqlc.arg(source_type)
        AND dr.record_id = sqlc.arg(source_id)
  )
ORDER BY d.detected_at, d.id;

-- name: AcceptedDiscrepancyExistsForSource :one
-- True when the owner resolved a record of this source, kind and difference by hand
-- (any resolution except auto_closed). A self-closed variance may reopen, so it does not count.
SELECT EXISTS (
  SELECT 1
  FROM discrepancies.discrepancies d
  WHERE d.org_id = sqlc.arg(org_id)
    AND d.status <> 'open'
    AND d.resolution_kind IS NOT NULL
    AND d.resolution_kind <> 'auto_closed'
    AND d.kind = sqlc.arg(kind)
    AND d.difference = sqlc.arg(difference)::numeric
    AND EXISTS (
        SELECT 1
        FROM discrepancies.discrepancy_refs dr
        WHERE dr.org_id = d.org_id
          AND dr.discrepancy_id = d.id
          AND dr.ref_role = 'source'
          AND dr.module = sqlc.arg(source_module)
          AND dr.type = sqlc.arg(source_type)
          AND dr.record_id = sqlc.arg(source_id)
    )
) AS accepted;
