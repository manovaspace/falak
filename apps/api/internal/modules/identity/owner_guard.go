package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// ownerGuardSQL counts the other organization-wide owners of one organization
// who can act: a suspended or removed membership, or a disabled account, does
// not keep the organization owned. It is deliberately scoped to org-wide grants:
// a location-scoped owner assignment does not confer ownership of the
// organization. The predicates match CountOtherOrgWideAdmins.
const ownerGuardSQL = `
	SELECT COUNT(DISTINCT ra.subject)
	FROM identity.role_assignments ra
	WHERE ra.org_id = $1
	  AND ra.role_key = $2
	  AND ra.scope_type = ''
	  AND ra.scope_id = ''
	  AND ra.subject <> $3
	  AND (ra.expires_at IS NULL OR ra.expires_at > now())
	  AND NOT EXISTS (
	    SELECT 1 FROM identity.membership_states ms
	    WHERE ms.org_id = ra.org_id AND ms.subject = ra.subject AND ms.status <> 'active')
	  AND NOT EXISTS (
	    SELECT 1 FROM identity.account_states a
	    WHERE a.subject = ra.subject AND a.status = 'disabled')`

// advisoryLockNamespaceIAM is the 32-bit namespace key used for PostgreSQL
// advisory locks on IAM role definition and assignment mutations. Combined
// with hashtext(orgID) as the second 32-bit key, advisory locks are strictly
// scoped per tenant organization so concurrent operations across organizations
// never block each other.
const advisoryLockNamespaceIAM = 812441

// advisoryLockNamespaceSeats is the first key of the session advisory lock that
// serializes the invitation seat checks of one organization (WithSeatLock). It
// is a different key space from advisoryLockNamespaceIAM on purpose: the grant
// that follows an accept takes the IAM lock on another connection while the
// seat lock is held, so the two must never be the same lock. Nothing takes the
// seat lock while it holds the IAM lock, so the two cannot deadlock.
const advisoryLockNamespaceSeats = 812442

func lockIAMTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2::text))`, advisoryLockNamespaceIAM, orgID.String())
	return err
}

// holdsOrgWideOwner reports whether subject currently holds an organization-wide
// owner grant. The caller must be inside a transaction that already holds the
// role-assignment advisory lock.
func holdsOrgWideOwner(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (bool, error) {
	var holds bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM identity.role_assignments
			WHERE org_id = $1 AND subject = $2 AND role_key = $3
			  AND scope_type = '' AND scope_id = ''
			  AND (expires_at IS NULL OR expires_at > now())
		)`, orgID, subject, string(RoleOwner)).Scan(&holds); err != nil {
		return false, fmt.Errorf("check owner assignment: %w", err)
	}
	return holds, nil
}

// ensureLastOwnerRemainsTx refuses a write that would leave the organization
// without an organization-wide owner. It runs in the caller's transaction so a
// concurrent write cannot pass the same check and then remove the other owner.
func ensureLastOwnerRemainsTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) error {
	holds, err := holdsOrgWideOwner(ctx, tx, orgID, subject)
	if err != nil {
		return err
	}
	if !holds {
		return nil
	}
	others, err := countOtherActingOwnersTx(ctx, tx, orgID, subject)
	if err != nil {
		return err
	}
	if others == 0 {
		return ErrLastOwner
	}
	return nil
}

// countOtherActingOwnersTx counts the organization-wide owners other than subject
// who can act. It runs in the caller's transaction.
func countOtherActingOwnersTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, subject string) (int, error) {
	var others int
	if err := tx.QueryRowContext(ctx, ownerGuardSQL, orgID, string(RoleOwner), subject).Scan(&others); err != nil {
		return 0, fmt.Errorf("count organization owners: %w", err)
	}
	return others, nil
}

// CheckNotLastOwner verifies that suspending or demoting subject does not
// leave the organization without an acting organization-wide owner.
func (s *PostgresAccessStore) CheckNotLastOwner(ctx context.Context, subject string) error {
	org := orgID(ctx)
	return s.inOrgRead(ctx, func(tx *sql.Tx) error {
		return ensureLastOwnerRemainsTx(ctx, tx, org, subject)
	})
}

// isOrgWideOwnerGrant reports whether one assignment is an organization-wide
// owner grant. A scoped owner grant does not grant ownership of the organization
// in the scoped authorizer.
func isOrgWideOwnerGrant(role, scopeType, scopeID string) bool {
	return role == string(RoleOwner) && scopeType == "" && scopeID == ""
}

// hasOrgWideOwnerEntry reports whether a subject's assignment set contains an
// organization-wide owner grant.
func hasOrgWideOwnerEntry(entries []AssignmentEntry) bool {
	for _, entry := range entries {
		if isOrgWideOwnerGrant(entry.Role, entry.ScopeType, entry.ScopeID) {
			return true
		}
	}
	return false
}

// replacementKeepsOrgWideOwner reports whether a legacy role replacement keeps
// an organization-wide owner grant. The replacement writes every role at the
// same scope, so a scoped replacement cannot preserve ownership.
func replacementKeepsOrgWideOwner(input ReplaceAssignmentInput) bool {
	if input.ScopeType != "" || input.ScopeID != "" {
		return false
	}
	for _, role := range input.Roles {
		if role == string(RoleOwner) {
			return true
		}
	}
	return false
}
