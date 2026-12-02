package identity

import (
	"context"
	"database/sql"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// RecipientResolver resolves active, non-expired organization members eligible
// to receive notifications for a permission or role at an optional site scope.
type RecipientResolver interface {
	ResolvePermissionSubjects(ctx context.Context, permission authorization.Permission, siteID *uuid.UUID) ([]string, error)
	ResolveRoleSubjects(ctx context.Context, roleKey string, siteID *uuid.UUID) ([]string, error)
	SubjectActive(ctx context.Context, subject string) (bool, error)
}

// ListOrganizationIDs returns every organization that owns an identity record.
func (s *PostgresAccessStore) ListOrganizationIDs(ctx context.Context) ([]uuid.UUID, error) {
	return identityOrganizations(ctx, s.db)
}

// ResolvePermissionSubjects returns distinct active, non-expired subjects in
// the context's organization who hold permission (directly or via implication)
// with a scope covering siteID (org-wide when siteID is nil; org-wide or
// matching site scope when siteID is non-nil).
func (s *PostgresAccessStore) ResolvePermissionSubjects(ctx context.Context, permission authorization.Permission, siteID *uuid.UUID) ([]string, error) {
	perms := permissionsGranting(permission)
	if len(perms) == 0 {
		return nil, nil
	}
	org := orgID(ctx)
	var siteArg sql.NullString
	if siteID != nil && *siteID != uuid.Nil {
		siteArg = sql.NullString{String: siteID.String(), Valid: true}
	}
	var out []string
	err := s.inReadQuery(ctx, func(q *sqlcgen.Queries) error {
		var qErr error
		out, qErr = q.ListActiveSubjectsByPermissionsAndScope(ctx, sqlcgen.ListActiveSubjectsByPermissionsAndScopeParams{
			OrgID:          org,
			PermissionsCsv: strings.Join(perms, ","),
			SiteID:         siteArg,
			AsOf:           s.now(),
		})
		return qErr
	})
	return out, err
}

// ResolveRoleSubjects returns distinct active, non-expired subjects in the
// context's organization who hold roleKey with a scope covering siteID.
func (s *PostgresAccessStore) ResolveRoleSubjects(ctx context.Context, roleKey string, siteID *uuid.UUID) ([]string, error) {
	roleKey = strings.TrimSpace(roleKey)
	if roleKey == "" {
		return nil, nil
	}
	org := orgID(ctx)
	var siteArg sql.NullString
	if siteID != nil && *siteID != uuid.Nil {
		siteArg = sql.NullString{String: siteID.String(), Valid: true}
	}
	var out []string
	err := s.inReadQuery(ctx, func(q *sqlcgen.Queries) error {
		var qErr error
		out, qErr = q.ListActiveSubjectsByRoleAndScope(ctx, sqlcgen.ListActiveSubjectsByRoleAndScopeParams{
			OrgID:   org,
			RoleKey: roleKey,
			SiteID:  siteArg,
			AsOf:    s.now(),
		})
		return qErr
	})
	return out, err
}

// SubjectActive reports whether subject is not suspended/removed in the
// context's organization and its account is not disabled.
func (s *PostgresAccessStore) SubjectActive(ctx context.Context, subject string) (bool, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return false, nil
	}
	org := orgID(ctx)
	var active bool
	err := s.inReadQuery(ctx, func(q *sqlcgen.Queries) error {
		var qErr error
		active, qErr = q.IsSubjectActiveInOrg(ctx, sqlcgen.IsSubjectActiveInOrgParams{
			OrgID:   org,
			Subject: subject,
		})
		return qErr
	})
	return active, err
}

func (s *PostgresAccessStore) inReadQuery(ctx context.Context, fn func(q *sqlcgen.Queries) error) error {
	if tx, ok := database.TxFrom(ctx); ok {
		return fn(sqlcgen.New(tx))
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return fn(sqlcgen.New(tx))
}

func permissionsGranting(target authorization.Permission) []string {
	canonical := CanonicalPermission(target)
	if canonical == "" {
		return nil
	}
	specs := RegisteredPermissions()
	granting := map[authorization.Permission]struct{}{canonical: {}}
	// Fixed-point expansion over Implies so any permission that implies target
	// (directly or transitively) is included.
	changed := true
	for changed {
		changed = false
		for _, spec := range specs {
			if _, ok := granting[spec.Key]; ok {
				continue
			}
			for _, implied := range spec.Implies {
				if _, ok := granting[CanonicalPermission(implied)]; ok {
					granting[spec.Key] = struct{}{}
					changed = true
					break
				}
			}
		}
	}
	// Include any one-release deprecated aliases pointing to a granting permission.
	for alias, canon := range permissionAliases {
		if _, ok := granting[canon]; ok {
			granting[alias] = struct{}{}
		}
	}
	out := make([]string, 0, len(granting))
	for p := range granting {
		out = append(out, string(p))
	}
	sort.Strings(out)
	return out
}
