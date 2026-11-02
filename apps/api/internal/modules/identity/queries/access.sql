-- name: ListRoles :many
SELECT role FROM identity.fryto_user_roles WHERE subject_id=$1 AND org_id=$2 ORDER BY role;

-- name: TouchAccessSubject :exec
INSERT INTO identity.fryto_access_subjects(subject_id,org_id) VALUES($1,$2)
ON CONFLICT(subject_id) DO UPDATE SET last_seen_at=now()
WHERE identity.fryto_access_subjects.org_id=EXCLUDED.org_id;

-- name: AccessDisplayName :one
SELECT COALESCE(display_name,'') FROM identity.fryto_access_subjects WHERE subject_id=$1 AND org_id=$2;

-- name: SetAccessDisplayName :exec
INSERT INTO identity.fryto_access_subjects(subject_id,org_id,display_name) VALUES($1,$2,$3)
ON CONFLICT(subject_id) DO UPDATE SET display_name=EXCLUDED.display_name
WHERE identity.fryto_access_subjects.org_id=EXCLUDED.org_id;

-- name: ListAccessSubjectsMatching :many
SELECT subject_id FROM identity.fryto_access_subjects WHERE display_name ILIKE $1 AND org_id=$2 ORDER BY subject_id;

-- name: AccessSubjectIsAdmin :one
SELECT EXISTS(SELECT 1 FROM identity.fryto_user_roles WHERE subject_id=$1 AND org_id=$2 AND role IN ('admin', 'developer'));

-- name: UpdateAccessDisplayName :execrows
UPDATE identity.fryto_access_subjects SET display_name=$2 WHERE subject_id=$1 AND org_id=$3;
