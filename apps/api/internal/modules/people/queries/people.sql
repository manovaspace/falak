-- name: GetPeopleState :one
SELECT version, state, updated_by, updated_at
FROM people.org_state
WHERE org_id = $1;

-- name: InsertPeopleState :one
INSERT INTO people.org_state (org_id, version, state, updated_by, updated_at)
VALUES ($1, 1, $2, $3, now())
ON CONFLICT (org_id) DO NOTHING
RETURNING version, updated_at;

-- name: UpdatePeopleState :one
UPDATE people.org_state
SET state = $2,
    version = version + 1,
    updated_by = $3,
    updated_at = now()
WHERE org_id = $1
  AND version = $4
RETURNING version, updated_at;
