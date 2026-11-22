-- name: InsertSSOState :exec
INSERT INTO identity.sso_states (state_hash, slug, purpose, return_to, org_id, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteExpiredSSOStates :exec
DELETE FROM identity.sso_states WHERE expires_at <= now();

-- name: GetLiveSSOState :one
SELECT state_hash, slug, purpose, return_to, org_id, expires_at
FROM identity.sso_states
WHERE state_hash = $1 AND expires_at > now();

-- name: DeleteSSOState :exec
DELETE FROM identity.sso_states WHERE state_hash = $1;
