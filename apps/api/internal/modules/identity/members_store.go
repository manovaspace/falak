package identity

import (
	"context"
	"database/sql"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

// Member reads use parameterised SQL rather than sqlc: a text[] parameter in
// sqlc output needs github.com/lib/pq, which this module does not depend on.
// Every read runs inside an organization-bound read-only transaction
// (inOrgRead), so the forced row-level security policy on the identity tables
// applies to the runtime role.
const (
	memberNamesSQL = `SELECT subject_id, display_name FROM identity.access_subjects
		WHERE org_id = $1 AND subject_id = ANY($2::text[]) AND display_name IS NOT NULL AND display_name <> ''`
	memberGrantsSQL = `SELECT id, subject, role_key, scope_type, scope_id FROM identity.role_assignments
		WHERE org_id = $1 AND subject = ANY($2::text[])
		ORDER BY subject, role_key, scope_type, scope_id`
	// matchMemberSubjectsSQL compares the subject id and the Falak display name
	// through public.search_norm, the normalisation every Falak search uses. The
	// term is a LIKE fragment the caller has already escaped.
	matchMemberSubjectsSQL = `SELECT m.subject FROM unnest($2::text[]) AS m(subject)
		LEFT JOIN identity.access_subjects a ON a.org_id = $1 AND a.subject_id = m.subject
		WHERE public.search_norm(m.subject) LIKE '%' || public.search_norm($3::text) || '%'
		   OR public.search_norm(COALESCE(a.display_name, '')) LIKE '%' || public.search_norm($3::text) || '%'`
)

// inOrgRead runs read inside a read-only transaction bound to the context's
// organization (app.org_id) and commits it once read returns nil. Reads must
// finish their rows before returning, so the commit follows them.
func (s *PostgresAccessStore) inOrgRead(ctx context.Context, read func(tx *sql.Tx) error) error {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := read(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// MemberNames returns the Falak display name for each subject that has one in
// the caller's organization. A subject without a name is absent from the map.
func (s *PostgresAccessStore) MemberNames(ctx context.Context, subjects []string) (map[string]string, error) {
	names := make(map[string]string, len(subjects))
	if len(subjects) == 0 {
		return names, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, memberNamesSQL, orgID(ctx), subjects)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var subject, name string
			if err := rows.Scan(&subject, &name); err != nil {
				return err
			}
			names[subject] = name
		}
		return rows.Err()
	})
	return names, err
}

// MemberGrants returns every role grant of each subject in the caller's
// organization, keyed by subject. A subject with no grant is absent from the map.
func (s *PostgresAccessStore) MemberGrants(ctx context.Context, subjects []string) (map[string][]AssignmentEntry, error) {
	grants := make(map[string][]AssignmentEntry)
	if len(subjects) == 0 {
		return grants, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, memberGrantsSQL, orgID(ctx), subjects)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var entry AssignmentEntry
			if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID); err != nil {
				return err
			}
			grants[entry.Subject] = append(grants[entry.Subject], entry)
		}
		return rows.Err()
	})
	return grants, err
}

// MatchMemberSubjects returns the subjects, out of the given list, whose subject
// id or Falak display name matches term.
func (s *PostgresAccessStore) MatchMemberSubjects(ctx context.Context, subjects []string, term string) (map[string]bool, error) {
	matched := make(map[string]bool)
	if len(subjects) == 0 {
		return matched, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, matchMemberSubjectsSQL, orgID(ctx), subjects, term)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var subject string
			if err := rows.Scan(&subject); err != nil {
				return err
			}
			matched[subject] = true
		}
		return rows.Err()
	})
	return matched, err
}
