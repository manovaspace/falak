package identity

import (
	"context"
	"errors"

	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// AccessStore owns the role assignments and access subjects: the tables
// `fryto_user_roles` and `fryto_access_subjects` belong to this module. SQL and
// transaction boundaries live in the Postgres implementation.
type AccessStore interface {
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
	TouchSubject(ctx context.Context, subject string) error
	DisplayName(ctx context.Context, subject string) (string, error)
	SetDisplayName(ctx context.Context, subject, name string) error
	SubjectsMatching(ctx context.Context, pattern string) ([]string, error)
	SubjectIsAdmin(ctx context.Context, subject string) (bool, error)
	UpdateDisplayName(ctx context.Context, subject, name string) (bool, error)
	ListAssignments(ctx context.Context, query AssignmentQuery) ([]RoleAssignment, int, error)
	ReplaceAssignment(ctx context.Context, input ReplaceAssignmentInput) error
}

// AssignmentQuery is one page of the assignment list. Pattern is the escaped
// ILIKE pattern for the subject search.
type AssignmentQuery struct {
	Pattern     string
	Role        string
	AccessState string
	PageSize    int
	Offset      int
}

// ReplaceAssignmentInput replaces every role on one subject. CanManageAdmins
// decides whether an Admin or Developer target may be changed.
type ReplaceAssignmentInput struct {
	Subject string
	Roles   []string
	// ScopeType and ScopeID limit the replacement to one resource. Empty means
	// organization-wide.
	ScopeType       string
	ScopeID         string
	ActorSubject    string
	CanManageAdmins bool
}

var (
	// ErrAssignmentTargetIsAdmin refuses a non-developer editing an Admin or
	// Developer account.
	ErrAssignmentTargetIsAdmin = errors.New("cannot modify admin or developer role assignment")
	// ErrLastAdmin refuses a change that would leave no admin or developer.
	ErrLastAdmin = errors.New("at least one Fryto admin must remain assigned")
)
