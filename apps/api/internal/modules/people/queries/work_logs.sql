-- name: InsertWorkLog :one
INSERT INTO people.work_logs (
  id, org_id, engagement_id, party_id, site_id, log_date, minutes, shifts, note, recorded_by_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(engagement_id), sqlc.arg(party_id), sqlc.arg(site_id),
  sqlc.arg(log_date), sqlc.narg(minutes), sqlc.narg(shifts), sqlc.narg(note), sqlc.arg(recorded_by_subject)
)
RETURNING created_at;

-- name: ListWorkLogsForPeriod :many
SELECT id, engagement_id, party_id, site_id, log_date, minutes, shifts, note,
       recorded_by_subject, created_at
FROM people.work_logs
WHERE org_id = sqlc.arg(org_id)
  AND log_date >= sqlc.arg(from_date)
  AND log_date < sqlc.arg(to_date)
  AND voided_at IS NULL
  AND (sqlc.arg(all_sites)::boolean OR site_id = ANY(string_to_array(sqlc.arg(site_ids_csv)::text, ',')::uuid[]))
ORDER BY log_date, site_id, party_id, id;

-- name: GetWorkLogForVoid :one
-- Reads one log and locks it, so a void and a second void of the same log cannot both pass.
SELECT id, engagement_id, party_id, site_id, log_date, minutes, shifts, note,
       recorded_by_subject, created_at, voided_at, voided_by_subject, void_reason
FROM people.work_logs
WHERE org_id = sqlc.arg(org_id)
  AND id = sqlc.arg(id)
FOR UPDATE;

-- name: VoidWorkLog :one
-- Sets the void columns of a live log. Returns the time of the void; no row means the log is
-- already void or not in this organization.
UPDATE people.work_logs
SET voided_at = now(),
    voided_by_subject = sqlc.arg(voided_by_subject),
    void_reason = sqlc.arg(void_reason)
WHERE org_id = sqlc.arg(org_id)
  AND id = sqlc.arg(id)
  AND voided_at IS NULL
RETURNING voided_at;

-- name: ListRatesOfEngagement :many
SELECT effective_from, rate_minor_units::text AS rate_minor_units
FROM people.engagement_rates
WHERE org_id = sqlc.arg(org_id)
  AND engagement_id = sqlc.arg(engagement_id)
ORDER BY effective_from;


-- name: InsertEngagementRate :exec
INSERT INTO people.engagement_rates (
  id, org_id, engagement_id, effective_from, rate_minor_units, created_by_subject
) VALUES (
  sqlc.arg(id), sqlc.arg(org_id), sqlc.arg(engagement_id), sqlc.arg(effective_from),
  sqlc.arg(rate_minor_units)::numeric(30,0), sqlc.arg(created_by_subject)
);

-- name: ListEngagementRates :many
SELECT engagement_id, effective_from, rate_minor_units::text AS rate_minor_units
FROM people.engagement_rates
WHERE org_id = sqlc.arg(org_id)
ORDER BY engagement_id, effective_from;
