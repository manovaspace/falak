package identity

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

// The invitation role table holds the Falak role a member-tier invitation carries
// until the invitation is accepted through Falak. Every statement runs inside a
// transaction bound to the context's organization, so the forced row-level
// security policy applies to the runtime role.

// PutInviteRole records the Falak role of one invitation in the caller's
// organization. createdBy is the signed-in subject that created the invitation.
func (s *PostgresAccessStore) PutInviteRole(ctx context.Context, inviteID, roleKey, createdBy string) error {
	return s.PutInviteRoleGrant(ctx, inviteID, InviteRoleSpec{
		RoleKey:         roleKey,
		MaxAmountSource: inheritedLimitSource(roleKey),
	}, createdBy)
}

// PutInviteRoleGrant records the Falak role and optional scope, expiry, amount
// limit, and audit reason of one invitation in the caller's organization.
func (s *PostgresAccessStore) PutInviteRoleGrant(ctx context.Context, inviteID string, spec InviteRoleSpec, createdBy string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	source, value, err := insertLimitTx(ctx, tx, org, spec.RoleKey, spec.MaxAmountSource, true, spec.MaxAmountMinorUnits)
	if err != nil {
		return fmt.Errorf("record the invitation role: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.invite_roles (org_id, invite_id, role_key, created_by, expires_at, max_amount_minor_units, scope_type, scope_id, reason, max_amount_source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		org, inviteID, spec.RoleKey, createdBy, nullTimeFromPtr(spec.ExpiresAt), nullStringFromInt64Ptr(value),
		spec.ScopeType, spec.ScopeID, spec.Reason, source,
	); err != nil {
		return fmt.Errorf("record the invitation role: %w", err)
	}
	return tx.Commit()
}

// InviteRoles returns the stored Falak role of each invitation id in the
// caller's organization, in one query. An invitation without a stored role is
// absent from the map.
func (s *PostgresAccessStore) InviteRoles(ctx context.Context, inviteIDs []string) (map[string]string, error) {
	grants, err := s.InviteRoleGrants(ctx, inviteIDs)
	if err != nil {
		return nil, err
	}
	roles := make(map[string]string, len(grants))
	for id, spec := range grants {
		roles[id] = spec.RoleKey
	}
	return roles, nil
}

// InviteRoleGrants returns the stored Falak role and optional scope, expiry,
// amount limit, and audit reason of each invitation id in the caller's organization.
func (s *PostgresAccessStore) InviteRoleGrants(ctx context.Context, inviteIDs []string) (map[string]InviteRoleSpec, error) {
	grants := make(map[string]InviteRoleSpec, len(inviteIDs))
	if len(inviteIDs) == 0 {
		return grants, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		defaults, err := defaultsTx(ctx, tx, orgID(ctx))
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT invite_id, role_key, expires_at, max_amount_minor_units, scope_type, scope_id, reason, max_amount_source FROM identity.invite_roles
			WHERE org_id = $1 AND invite_id = ANY($2::text[])`, orgID(ctx), inviteIDs)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var inviteID, roleKey, scopeType, scopeID, reason string
			var exp sql.NullTime
			var maxAmt sql.NullString
			var source string
			if err := rows.Scan(&inviteID, &roleKey, &exp, &maxAmt, &scopeType, &scopeID, &reason, &source); err != nil {
				return err
			}
			grants[inviteID] = InviteRoleSpec{
				RoleKey:             roleKey,
				ScopeType:           scopeType,
				ScopeID:             scopeID,
				ExpiresAt:           ptrFromNullTime(exp),
				MaxAmountMinorUnits: resolveEffectiveMaxAmount(roleKey, source, ptrFromNullInt64String(maxAmt), defaults),
				MaxAmountSource:     source,
				Reason:              reason,
			}
		}
		return rows.Err()
	})
	return grants, err
}

// DeleteInviteRole removes the stored role of one invitation in the caller's
// organization. A missing row is not an error.
func (s *PostgresAccessStore) DeleteInviteRole(ctx context.Context, inviteID string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM identity.invite_roles WHERE org_id = $1 AND invite_id = $2`, org, inviteID); err != nil {
		return fmt.Errorf("delete the invitation role: %w", err)
	}
	return tx.Commit()
}

// PutInviteParty records the optional party_id carried by one invitation in the
// caller's organization.
func (s *PostgresAccessStore) PutInviteParty(ctx context.Context, inviteID string, partyID uuid.UUID, createdBy string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.invite_parties (org_id, invite_id, party_id, created_by)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (org_id, invite_id) DO UPDATE
		SET party_id = EXCLUDED.party_id, created_by = EXCLUDED.created_by`, org, inviteID, partyID, createdBy); err != nil {
		return fmt.Errorf("record the invitation party: %w", err)
	}
	return tx.Commit()
}

// InviteParties returns the stored party_id of each invitation id in the
// caller's organization, in one query.
func (s *PostgresAccessStore) InviteParties(ctx context.Context, inviteIDs []string) (map[string]uuid.UUID, error) {
	parties := make(map[string]uuid.UUID, len(inviteIDs))
	if len(inviteIDs) == 0 {
		return parties, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT invite_id, party_id FROM identity.invite_parties
			WHERE org_id = $1 AND invite_id = ANY($2::text[])`, orgID(ctx), inviteIDs)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var inviteID string
			var partyID uuid.UUID
			if err := rows.Scan(&inviteID, &partyID); err != nil {
				return err
			}
			parties[inviteID] = partyID
		}
		return rows.Err()
	})
	return parties, err
}

// DeleteInviteParty removes the stored party link of one invitation in the
// caller's organization. A missing row is not an error.
func (s *PostgresAccessStore) DeleteInviteParty(ctx context.Context, inviteID string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM identity.invite_parties WHERE org_id = $1 AND invite_id = $2`, org, inviteID); err != nil {
		return fmt.Errorf("delete the invitation party: %w", err)
	}
	return tx.Commit()
}
