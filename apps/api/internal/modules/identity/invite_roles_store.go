package identity

import (
	"context"
	"database/sql"
	"fmt"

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
