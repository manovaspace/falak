package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// PostgresAccessStore is the AccessStore implementation. Every SQL statement,
// transaction, and row lock the identity module uses lives in this file.
type PostgresAccessStore struct {
	db *sql.DB
}

func NewPostgresAccessStore(db *sql.DB) *PostgresAccessStore {
	return &PostgresAccessStore{db: db}
}

func (s *PostgresAccessStore) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT role FROM fryto_user_roles WHERE subject_id=$1 ORDER BY role`, subject)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	roles := make([]authorization.Role, 0, 2)
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, authorization.Role(role))
	}
	return roles, rows.Err()
}

// TouchSubject records a verified Orbit subject so an Admin can find and grant
// access to users who have signed in but do not yet have a Fryto role.
func (s *PostgresAccessStore) TouchSubject(ctx context.Context, subject string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id) VALUES($1) ON CONFLICT(subject_id) DO UPDATE SET last_seen_at=now()`, subject)
	return err
}

// DisplayName returns the self-reported name for a subject, or "" when unset.
func (s *PostgresAccessStore) DisplayName(ctx context.Context, subject string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(display_name,'') FROM fryto_access_subjects WHERE subject_id=$1`, subject).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// SetDisplayName stores the subject's name. Callers pass a trimmed, non-empty
// value.
func (s *PostgresAccessStore) SetDisplayName(ctx context.Context, subject, name string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id,display_name) VALUES($1,$2) ON CONFLICT(subject_id) DO UPDATE SET display_name=EXCLUDED.display_name`, subject, name)
	return err
}

// SubjectIsAdmin reports whether the subject holds an Admin or Developer role.
func (s *PostgresAccessStore) SubjectIsAdmin(ctx context.Context, subject string) (bool, error) {
	var isAdmin bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM fryto_user_roles WHERE subject_id=$1 AND role IN ('admin', 'developer'))`, subject).Scan(&isAdmin); err != nil {
		return false, err
	}
	return isAdmin, nil
}

// UpdateDisplayName renames an existing access subject and reports whether one
// was found.
func (s *PostgresAccessStore) UpdateDisplayName(ctx context.Context, subject, name string) (bool, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE fryto_access_subjects SET display_name=$2 WHERE subject_id=$1`, subject, name)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

const assignmentSource = ` FROM fryto_access_subjects u WHERE ($1::text = '' OR u.subject_id ILIKE $1)
		AND ($2::text = '' OR EXISTS (SELECT 1 FROM fryto_user_roles f WHERE f.subject_id=u.subject_id AND f.role=$2))
		AND ($3::text = '' OR ($3='pending' AND NOT EXISTS (SELECT 1 FROM fryto_user_roles f WHERE f.subject_id=u.subject_id))
		OR ($3='assigned' AND EXISTS (SELECT 1 FROM fryto_user_roles f WHERE f.subject_id=u.subject_id)))`

func (s *PostgresAccessStore) ListAssignments(ctx context.Context, query AssignmentQuery) ([]RoleAssignment, int, error) {
	args := []any{query.Pattern, query.Role, query.AccessState}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+assignmentSource, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	// Page accounts first, then join every role assigned to those accounts.
	// A role filter selects accounts without truncating their returned role arrays.
	listQuery := `WITH selected_accounts AS (
		SELECT u.subject_id,COALESCE(u.display_name,'') AS display_name,u.first_seen_at,u.last_seen_at,
		NOT EXISTS (SELECT 1 FROM fryto_user_roles f WHERE f.subject_id=u.subject_id) AS pending` + assignmentSource + `
		ORDER BY pending DESC,u.last_seen_at DESC,u.subject_id LIMIT $4 OFFSET $5)
		SELECT u.subject_id,u.display_name,r.role,u.first_seen_at,u.last_seen_at FROM selected_accounts u
		LEFT JOIN fryto_user_roles r ON r.subject_id=u.subject_id
		ORDER BY u.pending DESC,u.last_seen_at DESC,u.subject_id,r.role`
	args = append(args, query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]RoleAssignment, 0)
	for rows.Next() {
		var subject, displayName string
		var role sql.NullString
		var firstSeen, lastSeen time.Time
		if err := rows.Scan(&subject, &displayName, &role, &firstSeen, &lastSeen); err != nil {
			return nil, 0, err
		}
		if len(items) == 0 || items[len(items)-1].Subject != subject {
			items = append(items, RoleAssignment{Subject: subject, DisplayName: displayName, Roles: make([]string, 0, 1), FirstSeen: firstSeen, LastSeen: lastSeen})
		}
		if role.Valid {
			items[len(items)-1].Roles = append(items[len(items)-1].Roles, role.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ReplaceAssignment replaces the role set on one subject under the module's
// advisory lock. The last-admin guard runs inside the same transaction.
func (s *PostgresAccessStore) ReplaceAssignment(ctx context.Context, input ReplaceAssignmentInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}

	if !input.CanManageAdmins {
		var targetIsAdmin bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM fryto_user_roles WHERE subject_id=$1 AND role IN ('admin', 'developer'))`, input.Subject).Scan(&targetIsAdmin); err != nil {
			return err
		}
		if targetIsAdmin {
			return ErrAssignmentTargetIsAdmin
		}
	}

	if _, err = tx.ExecContext(ctx, `INSERT INTO fryto_access_subjects(subject_id) VALUES($1) ON CONFLICT(subject_id) DO NOTHING`, input.Subject); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM fryto_user_roles WHERE subject_id=$1`, input.Subject); err != nil {
		return err
	}
	keepsAdmin := false
	for _, role := range input.Roles {
		if role == "admin" || role == "developer" {
			keepsAdmin = true
			break
		}
	}
	if !keepsAdmin {
		var admins int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT subject_id) FROM fryto_user_roles WHERE role IN ('admin', 'developer')`).Scan(&admins); err != nil {
			return err
		}
		if admins == 0 {
			return ErrLastAdmin
		}
	}
	for _, role := range input.Roles {
		if _, err = tx.ExecContext(ctx, `INSERT INTO fryto_user_roles(subject_id,role,assigned_by) VALUES($1,$2,$3)`, input.Subject, role, input.ActorSubject); err != nil {
			return err
		}
	}
	return tx.Commit()
}
