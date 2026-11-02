package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// PostgresAccessStore is the AccessStore implementation. Every SQL statement,
// transaction, and row lock the identity module uses lives in this file.
type PostgresAccessStore struct {
	db      *sql.DB
	queries *sqlcgen.Queries
}

func NewPostgresAccessStore(db *sql.DB) *PostgresAccessStore {
	return &PostgresAccessStore{db: db, queries: sqlcgen.New(db)}
}

func (s *PostgresAccessStore) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	rows, err := s.queries.ListRoles(ctx, subject)
	if err != nil {
		return nil, err
	}
	roles := make([]authorization.Role, 0, len(rows))
	for _, role := range rows {
		roles = append(roles, authorization.Role(role))
	}
	return roles, nil
}

// TouchSubject records a verified Orbit subject so an Admin can find and grant
// access to users who have signed in but do not yet have a Fryto role.
func (s *PostgresAccessStore) TouchSubject(ctx context.Context, subject string) error {
	return s.queries.TouchAccessSubject(ctx, subject)
}

// DisplayName returns the self-reported name for a subject, or "" when unset.
func (s *PostgresAccessStore) DisplayName(ctx context.Context, subject string) (string, error) {
	name, err := s.queries.AccessDisplayName(ctx, subject)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// SetDisplayName stores the subject's name. Callers pass a trimmed, non-empty
// value.
func (s *PostgresAccessStore) SetDisplayName(ctx context.Context, subject, name string) error {
	return s.queries.SetAccessDisplayName(ctx, sqlcgen.SetAccessDisplayNameParams{
		SubjectID:   subject,
		DisplayName: sql.NullString{String: name, Valid: true},
	})
}

// SubjectsMatching returns the subjects whose display name matches the escaped
// LIKE pattern. Inventory movement search uses it instead of joining this table.
func (s *PostgresAccessStore) SubjectsMatching(ctx context.Context, pattern string) ([]string, error) {
	return s.queries.ListAccessSubjectsMatching(ctx, sql.NullString{String: pattern, Valid: true})
}

// SubjectIsAdmin reports whether the subject holds an Admin or Developer role.
func (s *PostgresAccessStore) SubjectIsAdmin(ctx context.Context, subject string) (bool, error) {
	return s.queries.AccessSubjectIsAdmin(ctx, subject)
}

// UpdateDisplayName renames an existing access subject and reports whether one
// was found.
func (s *PostgresAccessStore) UpdateDisplayName(ctx context.Context, subject, name string) (bool, error) {
	rows, err := s.queries.UpdateAccessDisplayName(ctx, sqlcgen.UpdateAccessDisplayNameParams{
		SubjectID:   subject,
		DisplayName: sql.NullString{String: name, Valid: true},
	})
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

const assignmentSource = ` FROM identity.fryto_access_subjects u WHERE ($1::text = '' OR u.subject_id ILIKE $1)
		AND ($2::text = '' OR EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.subject_id=u.subject_id AND f.role=$2))
		AND ($3::text = '' OR ($3='pending' AND NOT EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.subject_id=u.subject_id))
		OR ($3='assigned' AND EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.subject_id=u.subject_id)))`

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
		NOT EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.subject_id=u.subject_id) AS pending` + assignmentSource + `
		ORDER BY pending DESC,u.last_seen_at DESC,u.subject_id LIMIT $4 OFFSET $5)
		SELECT u.subject_id,u.display_name,r.role,u.first_seen_at,u.last_seen_at FROM selected_accounts u
		LEFT JOIN identity.fryto_user_roles r ON r.subject_id=u.subject_id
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
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(812441)`); err != nil {
		return err
	}

	if !input.CanManageAdmins {
		var targetIsAdmin bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.fryto_user_roles WHERE subject_id=$1 AND role IN ('admin', 'developer'))`, input.Subject).Scan(&targetIsAdmin); err != nil {
			return err
		}
		if targetIsAdmin {
			return ErrAssignmentTargetIsAdmin
		}
	}

	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_access_subjects(subject_id) VALUES($1) ON CONFLICT(subject_id) DO NOTHING`, input.Subject); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM identity.fryto_user_roles WHERE subject_id=$1`, input.Subject); err != nil {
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
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT subject_id) FROM identity.fryto_user_roles WHERE role IN ('admin', 'developer')`).Scan(&admins); err != nil {
			return err
		}
		if admins == 0 {
			return ErrLastAdmin
		}
	}
	for _, role := range input.Roles {
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by) VALUES($1,$2,$3)`, input.Subject, role, input.ActorSubject); err != nil {
			return err
		}
	}
	return tx.Commit()
}
