package identity

import (
	"context"
	"database/sql"
	"fmt"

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
	memberContactsSQL = `SELECT subject_id, phone, email FROM identity.access_subjects
		WHERE org_id = $1 AND subject_id = ANY($2::text[]) AND (phone IS NOT NULL OR email IS NOT NULL)`
	// recordInviteContactsSQL keeps a stored contact when the accepted invitation
	// carries none: a NULL argument never overwrites a stored value.
	recordInviteContactsSQL = `INSERT INTO identity.access_subjects (subject_id, org_id, phone, email)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (org_id, subject_id) DO UPDATE
		SET phone = COALESCE(EXCLUDED.phone, identity.access_subjects.phone),
		    email = COALESCE(EXCLUDED.email, identity.access_subjects.email)`
	memberGrantsSQL = `SELECT id, subject, role_key, scope_type, scope_id, expires_at, max_amount_minor_units, max_amount_source FROM identity.role_assignments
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

// MemberContact is the phone and email a member arrived with. An empty field is
// not stored.
type MemberContact struct {
	Phone string
	Email string
}

// MemberContacts returns the stored phone and email of each subject in the
// caller's organization that has one. A subject with neither is absent from the map.
func (s *PostgresAccessStore) MemberContacts(ctx context.Context, subjects []string) (map[string]MemberContact, error) {
	contacts := make(map[string]MemberContact, len(subjects))
	if len(subjects) == 0 {
		return contacts, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, memberContactsSQL, orgID(ctx), subjects)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var subject string
			var phone, email sql.NullString
			if err := rows.Scan(&subject, &phone, &email); err != nil {
				return err
			}
			contacts[subject] = MemberContact{Phone: phone.String, Email: email.String}
		}
		return rows.Err()
	})
	return contacts, err
}

// RecordInviteContacts stores the phone and email of an accepted invitation on
// the subject in the caller's organization. An empty value is stored as NULL and
// never overwrites a stored value. With both empty it writes nothing.
func (s *PostgresAccessStore) RecordInviteContacts(ctx context.Context, subject, phone, email string) error {
	if phone == "" && email == "" {
		return nil
	}
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, recordInviteContactsSQL, subject, org, nullableText(phone), nullableText(email)); err != nil {
		return fmt.Errorf("record the invitation contact: %w", err)
	}
	return tx.Commit()
}

// nullableText maps an empty string to NULL.
func nullableText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

// MemberGrants returns every role grant of each subject in the caller's
// organization, keyed by subject. A subject with no grant is absent from the map.
func (s *PostgresAccessStore) MemberGrants(ctx context.Context, subjects []string) (map[string][]AssignmentEntry, error) {
	grants := make(map[string][]AssignmentEntry)
	if len(subjects) == 0 {
		return grants, nil
	}
	err := s.inOrgRead(ctx, func(tx *sql.Tx) error {
		defaults, err := defaultsTx(ctx, tx, orgID(ctx))
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, memberGrantsSQL, orgID(ctx), subjects)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var entry AssignmentEntry
			var exp sql.NullTime
			var maxAmt sql.NullString
			if err := rows.Scan(&entry.ID, &entry.Subject, &entry.Role, &entry.ScopeType, &entry.ScopeID, &exp, &maxAmt, &entry.MaxAmountSource); err != nil {
				return err
			}
			entry.ExpiresAt = ptrFromNullTime(exp)
			entry.MaxAmountMinorUnits = ptrFromNullInt64String(maxAmt)
			entry.MaxAmountMinorUnits = entry.effectiveMaxAmount(defaults)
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
