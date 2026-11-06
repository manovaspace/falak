package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// ownerGuardSQL counts the other organization-wide owners of one organization.
// It is deliberately scoped to org-wide grants: a location-scoped owner
// assignment does not confer ownership of the organization.
const ownerGuardSQL = `
	SELECT COUNT(DISTINCT subject)
	FROM identity.role_assignments
	WHERE org_id = $1
	  AND role_key = $2
	  AND scope_type = ''
	  AND scope_id = ''
	  AND subject <> $3`

// advisoryLockNamespaceIAM is the 32-bit namespace key used for PostgreSQL
// advisory locks on IAM role definition and assignment mutations. Combined
// with hashtext(orgID) as the second 32-bit key, advisory locks are strictly
// scoped per tenant organization so concurrent operations across organizations
// never block each other.
const advisoryLockNamespaceIAM = 812441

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
	var others int
	if err := tx.QueryRowContext(ctx, ownerGuardSQL, orgID, string(RoleOwner), subject).Scan(&others); err != nil {
		return fmt.Errorf("count organization owners: %w", err)
	}
	if others == 0 {
		return ErrLastOwner
	}
	return nil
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
