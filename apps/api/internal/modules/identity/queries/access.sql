-- name: ListRoles :many
-- A suspended or removed membership, a disabled account, or an expired
-- assignment holds no role here: the request gate already refuses them, and
-- this read is the second check.
SELECT DISTINCT ra.role_key FROM identity.role_assignments ra
WHERE ra.subject = $1 AND ra.org_id = $2
  AND (ra.expires_at IS NULL OR ra.expires_at > $3::timestamptz)
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
ORDER BY ra.role_key;

-- name: TouchAccessSubject :exec
INSERT INTO identity.access_subjects(subject_id,org_id) VALUES($1,$2)
ON CONFLICT(org_id,subject_id) DO UPDATE SET last_seen_at=now();

-- name: AccessDisplayName :one
SELECT COALESCE(display_name,'') FROM identity.access_subjects WHERE subject_id=$1 AND org_id=$2;

-- name: SetAccessDisplayName :exec
INSERT INTO identity.access_subjects(subject_id,org_id,display_name) VALUES($1,$2,$3)
ON CONFLICT(org_id,subject_id) DO UPDATE SET display_name=EXCLUDED.display_name;

-- name: ListAccessSubjectsMatching :many
SELECT subject_id FROM identity.access_subjects WHERE display_name ILIKE $1 AND org_id=$2 ORDER BY subject_id;

-- name: AccessSubjectIsAdmin :one
-- A suspended or removed membership, a disabled account, or an expired
-- assignment is not an admin.
SELECT EXISTS(
  SELECT 1 FROM identity.role_assignments ra
  WHERE ra.subject = $1 AND ra.org_id = $2 AND ra.role_key IN ('admin', 'developer')
  AND (ra.expires_at IS NULL OR ra.expires_at > $3::timestamptz)
  AND NOT EXISTS (
    SELECT 1 FROM identity.membership_states ms
    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
  AND NOT EXISTS (
    SELECT 1 FROM identity.account_states acct
    WHERE acct.subject = ra.subject AND acct.status = 'disabled')
);

-- name: UpdateAccessDisplayName :execrows
UPDATE identity.access_subjects SET display_name=$2 WHERE subject_id=$1 AND org_id=$3;
