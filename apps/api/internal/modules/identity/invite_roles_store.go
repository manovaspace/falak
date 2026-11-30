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
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.invite_roles (org_id, invite_id, role_key, created_by)
		VALUES ($1, $2, $3, $4)`, org, inviteID, roleKey, createdBy); err != nil {
		return fmt.Errorf("record the invitation role: %w", err)
	}
	return tx.Commit()
}

// InviteRoles returns the stored Falak role of each invitation id in the
// caller's organization, in one query. An invitation without a stored role is
// absent from the map.
func (s *PostgresAccessStore) InviteRoles(ctx context.Context, inviteIDs []string) (map[string]string, error) {
	roles := make(map[string]string, len(inviteIDs))
	if len(inviteIDs) == 0 {
		return roles, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT invite_id, role_key FROM identity.invite_roles
			WHERE org_id = $1 AND invite_id = ANY($2::text[])`, orgID(ctx), inviteIDs)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var inviteID, roleKey string
			if err := rows.Scan(&inviteID, &roleKey); err != nil {
				return err
			}
			roles[inviteID] = roleKey
		}
		return rows.Err()
	})
	return roles, err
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
