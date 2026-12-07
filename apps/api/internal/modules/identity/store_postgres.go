package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresAccessStore is the AccessStore implementation. Every SQL statement,
// transaction, and row lock the identity module uses lives in this file.
type PostgresAccessStore struct {
	db      *sql.DB
	queries *sqlcgen.Queries
	// Now returns the clock for active-role checks. Nil uses time.Now.
	Now func() time.Time
	// limits refuses a grant that takes a seat the plan has no room for. nil
	// admits every grant; the production wiring always sets it (WithLimits).
	limits planlimits.Limits
	// seatGate keeps waiters of the invitation seat lock off the connection pool.
	seatGate seatGate
}

func (s *PostgresAccessStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func NewPostgresAccessStore(db *sql.DB) *PostgresAccessStore {
	return &PostgresAccessStore{db: db, queries: sqlcgen.New(db), seatGate: newSeatGate()}
}

// WithLimits sets the plan limit port the role grants check. It returns the
// store so the wiring reads in one expression.
func (s *PostgresAccessStore) WithLimits(limits planlimits.Limits) *PostgresAccessStore {
	s.limits = limits
	return s
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

func orgArg(ctx context.Context) uuid.UUID {
	return tenancy.MustOrg(ctx)
}

func (s *PostgresAccessStore) Roles(ctx context.Context, subject string) ([]authorization.Role, error) {
	rows, err := s.queries.ListRoles(ctx, sqlcgen.ListRolesParams{Subject: subject, OrgID: orgArg(ctx), Column3: s.now()})
	if err != nil {
		return nil, err
	}
	// System roles only, at any scope: custom roles are evaluated by the
	// scoped authorizer and never appear in the principal's role list.
	system := make(map[string]bool)
	for _, key := range systemRoleKeys() {
		system[key] = true
	}
	roles := make([]authorization.Role, 0, len(rows))
	for _, role := range rows {
		if system[role] {
			roles = append(roles, authorization.Role(role))
		}
	}
	return roles, nil
}

// TouchSubject records a verified Orbit subject so an Admin can find and grant
// access to users who have signed in but do not yet have a Falak role. The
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
		INSERT INTO identity.access_subjects (subject_id, org_id)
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
		UPDATE identity.access_subjects SET last_seen_at = now()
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
	return s.queries.AccessSubjectIsAdmin(ctx, sqlcgen.AccessSubjectIsAdminParams{Subject: subject, OrgID: orgArg(ctx), Column3: s.now()})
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

// assignmentSource filters access subjects. $5 is the system role key array:
// a subject counts as holding a role when it has a system-role assignment at
// any scope. The list query uses $6 and $7 for LIMIT and OFFSET.
const assignmentSource = ` FROM identity.access_subjects u WHERE u.org_id=$1 AND ($2::text = '' OR u.subject_id ILIKE $2)
		AND ($3::text = '' OR EXISTS (SELECT 1 FROM identity.role_assignments f WHERE f.org_id=$1 AND f.subject=u.subject_id AND f.role_key=$3 AND f.role_key=ANY($5::text[])))
		AND ($4::text = '' OR ($4='pending' AND NOT EXISTS (SELECT 1 FROM identity.role_assignments f WHERE f.org_id=$1 AND f.subject=u.subject_id AND f.role_key=ANY($5::text[])))
		OR ($4='assigned' AND EXISTS (SELECT 1 FROM identity.role_assignments f WHERE f.org_id=$1 AND f.subject=u.subject_id AND f.role_key=ANY($5::text[]))))`

// ListAssignments reads one page of accounts inside an organization-bound read
// transaction, so the forced row-level security policy applies to the runtime role.
func (s *PostgresAccessStore) ListAssignments(ctx context.Context, query AssignmentQuery) ([]RoleAssignment, int, error) {
	var items []RoleAssignment
	var total int
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		var err error
		items, total, err = listAssignmentsTx(ctx, tx, query)
		return err
	})
	return items, total, err
}

func listAssignmentsTx(ctx context.Context, tx *sql.Tx, query AssignmentQuery) ([]RoleAssignment, int, error) {
	args := []any{orgID(ctx), query.Pattern, query.Role, query.AccessState, systemRoleKeys()}
	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*)`+assignmentSource, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	// Page accounts first, then join every system role assigned to those accounts.
	// A role filter selects accounts without truncating their returned role arrays.
	listQuery := `WITH selected_accounts AS (
		SELECT u.subject_id,COALESCE(u.display_name,'') AS display_name,u.first_seen_at,u.last_seen_at,
		NOT EXISTS (SELECT 1 FROM identity.role_assignments f WHERE f.org_id=$1 AND f.subject=u.subject_id AND f.role_key=ANY($5::text[])) AS pending` + assignmentSource + `
		ORDER BY pending DESC,u.last_seen_at DESC,u.subject_id LIMIT $6 OFFSET $7)
		SELECT u.subject_id,u.display_name,r.role_key,u.first_seen_at,u.last_seen_at FROM selected_accounts u
		LEFT JOIN (SELECT DISTINCT subject, role_key FROM identity.role_assignments WHERE org_id=$1 AND role_key=ANY($5::text[])) r ON r.subject=u.subject_id
		ORDER BY u.pending DESC,u.last_seen_at DESC,u.subject_id,r.role_key`
	args = append(args, query.PageSize, query.Offset)
	rows, err := tx.QueryContext(ctx, listQuery, args...)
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
	if err = lockIAMTx(ctx, tx, org); err != nil {
		return err
	}

	if !input.CanManageAdmins {
		var targetIsAdmin bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM identity.role_assignments WHERE subject=$1 AND org_id=$2 AND role_key IN ('owner', 'admin', 'developer'))`, input.Subject, org).Scan(&targetIsAdmin); err != nil {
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
	if len(input.Roles) > 0 {
		if err := s.admitNewSeatTx(ctx, tx, org, input.Subject); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT(org_id,subject_id) DO NOTHING`, input.Subject, org); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM identity.role_assignments WHERE subject=$1 AND org_id=$2`, input.Subject, org); err != nil {
		return err
	}
	keepsAdmin := false
	for _, role := range input.Roles {
		if role == "owner" || role == "admin" || role == "developer" {
			keepsAdmin = true
			break
		}
	}
	if !keepsAdmin {
		var admins int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT subject) FROM identity.role_assignments WHERE org_id=$1 AND role_key IN ('owner', 'admin', 'developer')`, org).Scan(&admins); err != nil {
			return err
		}
		if admins == 0 {
			return ErrLastAdmin
		}
	}
	for _, role := range input.Roles {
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
