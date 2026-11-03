package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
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

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func orgArg(ctx context.Context) uuid.UUID {
	return tenancy.MustOrg(ctx)
}

func (s *PostgresAccessStore) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	rows, err := s.queries.ListRoles(ctx, sqlcgen.ListRolesParams{SubjectID: subject, OrgID: orgArg(ctx)})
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
// access to users who have signed in but do not yet have a Fryto role. The
// first sighting writes the audit row in the same transaction; later sign-ins
// only move last_seen_at.
func (s *PostgresAccessStore) TouchSubject(ctx context.Context, subject string) error {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO identity.fryto_access_subjects (subject_id, org_id)
		VALUES ($1, $2)
		ON CONFLICT (org_id, subject_id) DO NOTHING`, subject, org)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted > 0 {
		if err := InsertAuditTx(ctx, tx, org, AuditEntry{
			ActorSubject: subject,
			Action:       AuditActionSubjectFirstSeen,
			TargetType:   "subject",
			TargetID:     subject,
			After:        map[string]any{"subject": subject},
		}); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE identity.fryto_access_subjects SET last_seen_at = now()
		WHERE subject_id = $1 AND org_id = $2`, subject, org); err != nil {
		return err
	}
	return tx.Commit()
}

// DisplayName returns the self-reported name for a subject, or "" when unset.
func (s *PostgresAccessStore) DisplayName(ctx context.Context, subject string) (string, error) {
	name, err := s.queries.AccessDisplayName(ctx, sqlcgen.AccessDisplayNameParams{SubjectID: subject, OrgID: orgArg(ctx)})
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
		OrgID:       orgArg(ctx),
		DisplayName: sql.NullString{String: name, Valid: true},
	})
}

// SubjectsMatching returns the subjects whose display name matches the escaped
// LIKE pattern. Inventory movement search uses it instead of joining this table.
func (s *PostgresAccessStore) SubjectsMatching(ctx context.Context, pattern string) ([]string, error) {
	return s.queries.ListAccessSubjectsMatching(ctx, sqlcgen.ListAccessSubjectsMatchingParams{
		DisplayName: sql.NullString{String: pattern, Valid: true},
		OrgID:       orgArg(ctx),
	})
}

// SubjectIsAdmin reports whether the subject holds an Admin or Developer role.
func (s *PostgresAccessStore) SubjectIsAdmin(ctx context.Context, subject string) (bool, error) {
	return s.queries.AccessSubjectIsAdmin(ctx, sqlcgen.AccessSubjectIsAdminParams{SubjectID: subject, OrgID: orgArg(ctx)})
}

// UpdateDisplayName renames an existing access subject and reports whether one
// was found.
func (s *PostgresAccessStore) UpdateDisplayName(ctx context.Context, subject, name string) (bool, error) {
	rows, err := s.queries.UpdateAccessDisplayName(ctx, sqlcgen.UpdateAccessDisplayNameParams{
		SubjectID:   subject,
		OrgID:       orgArg(ctx),
		DisplayName: sql.NullString{String: name, Valid: true},
	})
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

const assignmentSource = ` FROM identity.fryto_access_subjects u WHERE u.org_id=$1 AND ($2::text = '' OR u.subject_id ILIKE $2)
		AND ($3::text = '' OR EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.org_id=$1 AND f.subject_id=u.subject_id AND f.role=$3))
		AND ($4::text = '' OR ($4='pending' AND NOT EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.org_id=$1 AND f.subject_id=u.subject_id))
		OR ($4='assigned' AND EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.org_id=$1 AND f.subject_id=u.subject_id)))`

func (s *PostgresAccessStore) ListAssignments(ctx context.Context, query AssignmentQuery) ([]RoleAssignment, int, error) {
	args := []any{orgID(ctx), query.Pattern, query.Role, query.AccessState}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+assignmentSource, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	// Page accounts first, then join every role assigned to those accounts.
	// A role filter selects accounts without truncating their returned role arrays.
	listQuery := `WITH selected_accounts AS (
		SELECT u.subject_id,COALESCE(u.display_name,'') AS display_name,u.first_seen_at,u.last_seen_at,
		NOT EXISTS (SELECT 1 FROM identity.fryto_user_roles f WHERE f.org_id=$1 AND f.subject_id=u.subject_id) AS pending` + assignmentSource + `
		ORDER BY pending DESC,u.last_seen_at DESC,u.subject_id LIMIT $5 OFFSET $6)
		SELECT u.subject_id,u.display_name,r.role,u.first_seen_at,u.last_seen_at FROM selected_accounts u
		LEFT JOIN identity.fryto_user_roles r ON r.org_id=$1 AND r.subject_id=u.subject_id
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
	org := orgID(ctx)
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
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.fryto_user_roles WHERE subject_id=$1 AND org_id=$2 AND role IN ('admin', 'developer'))`, input.Subject, org).Scan(&targetIsAdmin); err != nil {
			return err
		}
		if targetIsAdmin {
			return ErrAssignmentTargetIsAdmin
		}
	}

	before, err := assignmentsForSubjectTx(ctx, tx, org, input.Subject)
	if err != nil {
		return err
	}
	if hasOrgWideOwnerEntry(before) && !replacementKeepsOrgWideOwner(input) {
		if err := ensureLastOwnerRemainsTx(ctx, tx, org, input.Subject); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT(org_id,subject_id) DO NOTHING`, input.Subject, org); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM identity.fryto_user_roles WHERE subject_id=$1 AND org_id=$2`, input.Subject, org); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM identity.role_assignments WHERE subject=$1 AND org_id=$2`, input.Subject, org); err != nil {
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
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT subject_id) FROM identity.fryto_user_roles WHERE org_id=$1 AND role IN ('admin', 'developer')`, org).Scan(&admins); err != nil {
			return err
		}
		if admins == 0 {
			return ErrLastAdmin
		}
	}
	for _, role := range input.Roles {
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by,org_id) VALUES($1,$2,$3,$4)`, input.Subject, role, input.ActorSubject, org); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, org, input.Subject, role, input.ScopeType, input.ScopeID); err != nil {
			return err
		}
	}
	after, err := assignmentsForSubjectTx(ctx, tx, org, input.Subject)
	if err != nil {
		return err
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: input.ActorSubject,
		Action:       AuditActionAssignmentReplaced,
		TargetType:   "subject",
		TargetID:     input.Subject,
		Before:       map[string]any{"assignments": before},
		After:        map[string]any{"assignments": after},
	}); err != nil {
		return err
	}
	return tx.Commit()
}
