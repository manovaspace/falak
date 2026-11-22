-- name: SetMembershipStatus :execrows
-- Applies one membership status event. The row changes only when the event is
-- strictly newer than the stored status; equal or older answers zero rows.
INSERT INTO identity.membership_states (org_id, subject, status, status_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, subject) DO UPDATE
SET status = EXCLUDED.status, status_at = EXCLUDED.status_at
WHERE identity.membership_states.status_at < EXCLUDED.status_at;

-- name: SetMembershipTier :execrows
-- Applies one tier event. A row created here has no status event yet; it is
-- active with the epoch as status_at, so any real status event is newer.
INSERT INTO identity.membership_states (org_id, subject, status, status_at, tier, tier_at)
VALUES ($1, $2, 'active', '0001-01-01 00:00:00+00', $3, $4)
ON CONFLICT (org_id, subject) DO UPDATE
SET tier = EXCLUDED.tier, tier_at = EXCLUDED.tier_at
WHERE identity.membership_states.tier_at IS NULL
   OR identity.membership_states.tier_at < EXCLUDED.tier_at;

-- name: GetMembershipState :one
SELECT status, COALESCE(tier, '')::text AS tier
FROM identity.membership_states
WHERE org_id = $1 AND subject = $2;

-- name: ActivateAcceptedMembership :execrows
-- An accepted invitation lifts a stored removal until the Orbit event arrives.
-- It writes only when the row is removed or absent; it never lifts a suspension.
INSERT INTO identity.membership_states (org_id, subject, status, status_at)
VALUES ($1, $2, 'active', now())
ON CONFLICT (org_id, subject) DO UPDATE
SET status = 'active', status_at = now()
WHERE identity.membership_states.status = 'removed';

-- name: SetAccountStatus :execrows
-- Applies one account event with the same strictly-newer rule as memberships.
INSERT INTO identity.account_states (subject, status, status_at)
VALUES ($1, $2, $3)
ON CONFLICT (subject) DO UPDATE
SET status = EXCLUDED.status, status_at = EXCLUDED.status_at
WHERE identity.account_states.status_at < EXCLUDED.status_at;

-- name: GetAccessStates :one
-- The request gate's single read: the organization status (provisioning.orgs),
-- the membership status and the account status. A missing row answers active.
SELECT
  COALESCE((SELECT o.status FROM provisioning.orgs o WHERE o.org_id = sqlc.arg(org_id)::uuid), 'active')::text AS org_status,
  COALESCE((SELECT m.status FROM identity.membership_states m
            WHERE m.org_id = sqlc.arg(org_id)::uuid AND m.subject = sqlc.arg(subject)::text), 'active')::text AS membership_status,
  COALESCE((SELECT a.status FROM identity.account_states a WHERE a.subject = sqlc.arg(subject)::text), 'active')::text AS account_status;

-- name: GetAccountStatus :one
-- The verified-only gate: no organization is known, so only the account is read.
SELECT COALESCE((SELECT a.status FROM identity.account_states a WHERE a.subject = $1), 'active')::text AS account_status;
