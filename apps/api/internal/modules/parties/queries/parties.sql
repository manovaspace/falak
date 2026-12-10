-- name: GetPartyRow :one
SELECT id, org_id, kind, display_name, first_name, last_name, national_code,
       legal_name, national_id, economic_code, mobile, email, description,
       user_subject, is_active, version, extras, created_by_subject, created_at, updated_at
FROM parties.parties
WHERE org_id = $1 AND id = $2;

-- name: GetPartyRowForUpdate :one
SELECT id, org_id, kind, display_name, first_name, last_name, national_code,
       legal_name, national_id, economic_code, mobile, email, description,
       user_subject, is_active, version, extras, created_by_subject, created_at, updated_at
FROM parties.parties
WHERE org_id = $1 AND id = $2
FOR UPDATE;

-- name: GetPartyBySubject :one
SELECT id, org_id, kind, display_name, first_name, last_name, national_code,
       legal_name, national_id, economic_code, mobile, email, description,
       user_subject, is_active, version, extras, created_by_subject, created_at, updated_at
FROM parties.parties
WHERE org_id = $1 AND user_subject = $2;

-- name: InsertPartyRow :one
INSERT INTO parties.parties (
    id, org_id, kind, display_name, first_name, last_name, national_code,
    legal_name, national_id, economic_code, mobile, email, description,
    user_subject, is_active, version, extras, created_by_subject
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, 1, $16, $17
)
RETURNING id, org_id, kind, display_name, first_name, last_name, national_code,
          legal_name, national_id, economic_code, mobile, email, description,
          user_subject, is_active, version, extras, created_by_subject, created_at, updated_at;

-- name: UpdatePartyRow :one
UPDATE parties.parties
SET kind = $3,
    display_name = $4,
    first_name = $5,
    last_name = $6,
    national_code = $7,
    legal_name = $8,
    national_id = $9,
    economic_code = $10,
    mobile = $11,
    email = $12,
    description = $13,
    is_active = $14,
    extras = $15,
    updated_at = now()
WHERE org_id = $1 AND id = $2
RETURNING id, org_id, kind, display_name, first_name, last_name, national_code,
          legal_name, national_id, economic_code, mobile, email, description,
          user_subject, is_active, version, extras, created_by_subject, created_at, updated_at;

-- name: SetPartyUserSubject :one
UPDATE parties.parties
SET user_subject = $3, updated_at = now()
WHERE org_id = $1 AND id = $2
RETURNING id, org_id, kind, display_name, first_name, last_name, national_code,
          legal_name, national_id, economic_code, mobile, email, description,
          user_subject, is_active, version, extras, created_by_subject, created_at, updated_at;

-- name: DeactivatePartyRow :exec
UPDATE parties.parties
SET is_active = FALSE, user_subject = NULL, updated_at = now()
WHERE org_id = $1 AND id = $2;

-- name: ListPartyRolesByParty :many
SELECT id, org_id, party_id, role, since, until, created_at
FROM parties.party_roles
WHERE org_id = $1 AND party_id = $2
ORDER BY created_at ASC, role ASC;

-- name: ListPartyRolesByPartyIDs :many
WITH tehran AS (
    SELECT (now() AT TIME ZONE 'Asia/Tehran')::date AS today
)
SELECT party_id, role
FROM parties.party_roles
CROSS JOIN tehran
WHERE org_id = $1
  AND party_id = ANY(string_to_array(NULLIF(sqlc.arg(party_ids_csv)::text, ''), ',')::uuid[])
  AND (since IS NULL OR since <= tehran.today)
  AND (until IS NULL OR until >= tehran.today)
ORDER BY created_at ASC, role ASC;

-- name: UpsertPartyRole :one
INSERT INTO parties.party_roles (id, org_id, party_id, role, since, until)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (org_id, party_id, role) DO UPDATE
SET since = COALESCE(EXCLUDED.since, parties.party_roles.since),
    until = COALESCE(EXCLUDED.until, parties.party_roles.until)
RETURNING id, org_id, party_id, role, since, until, created_at;

-- name: DeletePartyRole :execrows
DELETE FROM parties.party_roles
WHERE org_id = $1 AND party_id = $2 AND role = $3;

-- name: ListPartyPaymentDetails :many
SELECT id, org_id, party_id, kind, value, bank_code, holder_name,
       is_default, is_active, deactivated_at, deactivated_by_subject,
       created_by_subject, created_at
FROM parties.party_payment_details
WHERE org_id = $1 AND party_id = $2
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
ORDER BY is_active DESC, is_default DESC, created_at DESC, id DESC;

-- name: GetPartyPaymentDetailForUpdate :one
SELECT id, org_id, party_id, kind, value, bank_code, holder_name,
       is_default, is_active, deactivated_at, deactivated_by_subject,
       created_by_subject, created_at
FROM parties.party_payment_details
WHERE org_id = $1 AND party_id = $2 AND id = $3
FOR UPDATE;

-- name: InsertPartyPaymentDetail :one
INSERT INTO parties.party_payment_details (
    id, org_id, party_id, kind, value, bank_code, holder_name, is_default, is_active, created_by_subject
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, TRUE, $9
)
RETURNING id, org_id, party_id, kind, value, bank_code, holder_name,
          is_default, is_active, deactivated_at, deactivated_by_subject,
          created_by_subject, created_at;

-- name: DeactivatePartyPaymentDetail :execrows
UPDATE parties.party_payment_details
SET is_active = FALSE,
    is_default = FALSE,
    deactivated_at = now(),
    deactivated_by_subject = $4
WHERE org_id = $1 AND party_id = $2 AND id = $3 AND is_active = TRUE;

-- name: ListPartyEngagements :many
SELECT id, org_id, party_id, site_id, type, label, position,
       starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at
FROM parties.engagements
WHERE org_id = $1 AND party_id = $2
  AND (sqlc.arg(include_inactive)::boolean OR is_active)
ORDER BY is_active DESC, created_at DESC, id DESC;

-- name: GetPartyEngagement :one
SELECT id, org_id, party_id, site_id, type, label, position,
       starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at
FROM parties.engagements
WHERE org_id = $1 AND party_id = $2 AND id = $3;

-- name: GetPartyEngagementForUpdate :one
SELECT id, org_id, party_id, site_id, type, label, position,
       starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at
FROM parties.engagements
WHERE org_id = $1 AND party_id = $2 AND id = $3
FOR UPDATE;

-- name: InsertPartyEngagement :one
INSERT INTO parties.engagements (
    id, org_id, party_id, site_id, type, label, position,
    starts_on, ends_on, insured, insurance_number, is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12
)
RETURNING id, org_id, party_id, site_id, type, label, position,
          starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at;

-- name: UpdatePartyEngagement :one
UPDATE parties.engagements
SET site_id = $4,
    type = $5,
    label = $6,
    position = $7,
    starts_on = $8,
    ends_on = $9,
    insured = $10,
    insurance_number = $11,
    is_active = $12,
    updated_at = now()
WHERE org_id = $1 AND party_id = $2 AND id = $3
RETURNING id, org_id, party_id, site_id, type, label, position,
          starts_on, ends_on, insured, insurance_number, is_active, created_at, updated_at;

-- name: CountActiveOtherPartyRoles :one
WITH tehran AS (
    SELECT (now() AT TIME ZONE 'Asia/Tehran')::date AS today
)
SELECT COUNT(*)::bigint
FROM parties.party_roles
CROSS JOIN tehran
WHERE org_id = $1
  AND party_id = $2
  AND role <> 'staff'
  AND (since IS NULL OR since <= tehran.today)
  AND (until IS NULL OR until >= tehran.today);

-- name: LookupPartyNames :many
WITH tehran AS (
    SELECT (now() AT TIME ZONE 'Asia/Tehran')::date AS today
)
SELECT p.id, p.display_name, p.kind, p.is_active
FROM parties.parties p
CROSS JOIN tehran
WHERE p.org_id = sqlc.arg(org_id)::uuid
  AND p.is_active = TRUE
  AND (sqlc.narg(party_kind)::text IS NULL OR p.kind = sqlc.narg(party_kind)::text)
  AND (sqlc.narg(party_role)::text IS NULL OR EXISTS (
      SELECT 1
      FROM parties.party_roles r
      WHERE r.org_id = p.org_id
        AND r.party_id = p.id
        AND r.role = sqlc.narg(party_role)::text
        AND (r.since IS NULL OR r.since <= tehran.today)
        AND (r.until IS NULL OR r.until >= tehran.today)
  ))
  AND ((sqlc.narg(site_id)::uuid IS NULL AND sqlc.narg(engagement_type)::text IS NULL) OR EXISTS (
      SELECT 1
      FROM parties.engagements e
      WHERE e.org_id = p.org_id
        AND e.party_id = p.id
        AND e.is_active = TRUE
        AND (sqlc.narg(site_id)::uuid IS NULL OR e.site_id = sqlc.narg(site_id)::uuid)
        AND (sqlc.narg(engagement_type)::text IS NULL OR e.type = sqlc.narg(engagement_type)::text)
  ))
  AND (sqlc.narg(search)::text IS NULL
       OR search_norm(p.display_name) LIKE '%' || search_norm(sqlc.narg(search)::text) || '%')
ORDER BY p.display_name ASC, p.id ASC
LIMIT sqlc.arg(row_limit)::int;

-- name: SearchPartyIDs :many
SELECT id
FROM parties.parties
WHERE org_id = sqlc.arg(org_id)::uuid
  AND search_norm(display_name) LIKE '%' || search_norm(sqlc.arg(search)::text) || '%'
ORDER BY id ASC;
