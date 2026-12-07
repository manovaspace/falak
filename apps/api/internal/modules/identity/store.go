package identity

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// DefaultCashierMaxAmountMinorUnits is the default per-entry/payment amount
// limit for the cashier role template (10,000,000 toman = 100,000,000 Rials).
const DefaultCashierMaxAmountMinorUnits int64 = 100_000_000

// AccessStore owns the role assignments and access subjects: the tables
// `role_assignments`, `roles`, `role_permissions` and `access_subjects` belong
// to this module. SQL and transaction boundaries live in the Postgres
// implementation.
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

	// Role administration used by /iam. Roles and assignments are always
	// scoped to the organization in ctx.
	ListRoleDefinitions(ctx context.Context) ([]RoleDefinition, error)
	CreateRoleDefinition(ctx context.Context, role RoleDefinition, actor string) error
	CloneRoleDefinition(ctx context.Context, sourceKey string, role RoleDefinition, actor string) error
	UpdateRoleDefinition(ctx context.Context, key, name string, permissions []authorization.Permission, actor string) error
	DeleteRoleDefinition(ctx context.Context, key, actor string) error
	DeleteRoleDefinitionWithMove(ctx context.Context, key, moveTo, actor string) error
	ListRoleAssignmentEntries(ctx context.Context, subject string) ([]AssignmentEntry, error)
	// GetRoleAssignmentEntry reads one grant by id. An id outside the
	// organization in ctx returns ErrAssignmentNotFound.
	GetRoleAssignmentEntry(ctx context.Context, id uuid.UUID) (AssignmentEntry, error)
	CreateRoleAssignmentEntry(ctx context.Context, input CreateRoleAssignmentInput) (AssignmentEntry, error)
	UpdateRoleAssignmentEntry(ctx context.Context, input UpdateRoleAssignmentInput) (AssignmentEntry, error)
	DeleteRoleAssignmentEntry(ctx context.Context, id uuid.UUID, actor string) error
	ListAuditEntries(ctx context.Context, query AuditQuery) ([]IAMAuditEntry, int, error)

	// Organization member list reads. Each takes the organization from ctx and
	// reads only identity tables; the Orbit memberships come from the gateway.
	MemberNames(ctx context.Context, subjects []string) (map[string]string, error)
	MemberContacts(ctx context.Context, subjects []string) (map[string]MemberContact, error)
	MemberGrants(ctx context.Context, subjects []string) (map[string][]AssignmentEntry, error)
	MatchMemberSubjects(ctx context.Context, subjects []string, term string) (map[string]bool, error)

	// Invitation roles: the Falak role an invitation carries until it is accepted
	// through Falak. The organization comes from ctx.
	PutInviteRole(ctx context.Context, inviteID, roleKey, createdBy string) error
	InviteRoles(ctx context.Context, inviteIDs []string) (map[string]string, error)
	DeleteInviteRole(ctx context.Context, inviteID string) error
	// Invitation parties: the optional party_id an invitation carries until it
	// is accepted through Falak. The organization comes from ctx.
	PutInviteParty(ctx context.Context, inviteID string, partyID uuid.UUID, createdBy string) error
	InviteParties(ctx context.Context, inviteIDs []string) (map[string]uuid.UUID, error)
	DeleteInviteParty(ctx context.Context, inviteID string) error
	// GrantInviteRoles gives the subject the named organization-wide roles when
	// an invitation is accepted. The organization comes from ctx.
	GrantInviteRoles(ctx context.Context, subject, displayName string, roleKeys ...string) error
	// RecordInviteContacts stores the phone and email an accepted invitation
	// carried on the subject. An empty value keeps the stored one. The
	// organization comes from ctx.
	RecordInviteContacts(ctx context.Context, subject, phone, email string) error
	// ActivateAcceptedMembership lifts a stored removal of the subject when an
	// invitation is accepted without a role to grant. The organization comes from ctx.
	ActivateAcceptedMembership(ctx context.Context, subject string) error

	// Invitation seats. WithSeatLock serializes the seat checks of one
	// organization and runs fn while it is held (invite_seats_store.go).
	// AdmitSeat checks one more seat against the plan with pending open
	// invitations counted as seats; SubjectHoldsSeat reports whether a subject
	// already holds a seat. The organization is passed explicitly.
	WithSeatLock(ctx context.Context, org uuid.UUID, fn func(ctx context.Context) error) error
	AdmitSeat(ctx context.Context, org uuid.UUID, pending int64) error
	SubjectHoldsSeat(ctx context.Context, org uuid.UUID, subject string) (bool, error)
}

// RoleDefinition is one role as the IAM API returns it. System roles are seeded
// from code and cannot be edited or deleted.
type RoleDefinition struct {
	Key         string                     `json:"key"`
	Name        string                     `json:"name"`
	System      bool                       `json:"system"`
	Permissions []authorization.Permission `json:"permissions"`
}

// AssignmentEntry is one scoped role grant. An empty ScopeType means the whole
// organization.
type AssignmentEntry struct {
	ID                  uuid.UUID  `json:"id"`
	Subject             string     `json:"subject"`
	Role                string     `json:"role"`
	ScopeType           string     `json:"scope_type,omitempty"`
	ScopeID             string     `json:"scope_id,omitempty"`
	ExpiresAt           *time.Time `json:"expires_at,omitempty"`
	MaxAmountMinorUnits *int64     `json:"max_amount_minor_units,omitempty"`
	// MaxAmountSource is explicit or org_default. For org_default the stored
	// MaxAmountMinorUnits is a snapshot; the effective limit is read from the
	// organization default at check time.
	MaxAmountSource string `json:"max_amount_source,omitempty"`
}

// CreateRoleAssignmentInput adds one role grant to a subject. An empty
// MaxAmountSource with MaxAmountSet false inherits the organization default for
// a role with an amount limit concept; any other grant is explicit.
type CreateRoleAssignmentInput struct {
	Subject             string
	Role                string
	ScopeType           string
	ScopeID             string
	ExpiresAt           *time.Time
	MaxAmountMinorUnits *int64
	MaxAmountSet        bool
	MaxAmountSource     string
	ActorSubject        string
	Reason              string
}

// UpdateRoleAssignmentInput modifies expiry and/or amount limit on an existing
// assignment.
type UpdateRoleAssignmentInput struct {
	ID                  uuid.UUID
	SetExpiresAt        bool
	ExpiresAt           *time.Time
	SetMaxAmount        bool
	MaxAmountMinorUnits *int64
	// MaxAmountSource is the source after the update; empty keeps the stored one.
	MaxAmountSource string
	ActorSubject    string
	Reason          string
}

// InviteRoleSpec carries the role key, optional scope, assignment expiry,
// amount limit, and audit reason stored on a member-tier invitation until
// acceptance.
type InviteRoleSpec struct {
	RoleKey             string
	ScopeType           string
	ScopeID             string
	ExpiresAt           *time.Time
	MaxAmountMinorUnits *int64
	MaxAmountSource     string
	Reason              string
}

// InviteRoleLimitStore is an optional extension of AccessStore that persists
// and applies assignment expiry and amount limits on invitations.
type InviteRoleLimitStore interface {
	PutInviteRoleGrant(ctx context.Context, inviteID string, spec InviteRoleSpec, createdBy string) error
	InviteRoleGrants(ctx context.Context, inviteIDs []string) (map[string]InviteRoleSpec, error)
	GrantInviteRoleSpecs(ctx context.Context, subject, displayName string, specs ...InviteRoleSpec) error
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
	ErrLastAdmin = errors.New("at least one Falak admin must remain assigned")
	// ErrLastOwner refuses removing or demoting the only
	// organization-wide owner.
	ErrLastOwner = errors.New("at least one Falak owner must remain assigned")
	// ErrRoleNotFound is returned when a role key is not visible in the
	// caller's organization.
	ErrRoleNotFound = errors.New("role not found")
	// ErrRoleExists refuses a custom role whose key is already used.
	ErrRoleExists = errors.New("role already exists")
	// ErrRoleSystem refuses editing or deleting a role seeded from code.
	ErrRoleSystem = errors.New("system role")
	// ErrRoleInUse refuses deleting a role that still has assignments.
	ErrRoleInUse = errors.New("role in use")
	// ErrAssignmentNotFound is returned when an assignment id is not visible in
	// the caller's organization.
	ErrAssignmentNotFound = errors.New("assignment not found")
	// ErrInvitePartyNotFound is returned when a party_id named on an invite does not exist.
	ErrInvitePartyNotFound = errors.New("invite party not found")
	// ErrInvitePartyAlreadyLinked is returned when a party_id named on an invite is already linked to a member.
	ErrInvitePartyAlreadyLinked = errors.New("invite party already linked")
)

// PartyLinker connects Orbit Auth invitations and organization memberships to
// the core parties directory without coupling identity to parties SQL (ADR-081).
type PartyLinker interface {
	ValidateInviteParty(ctx context.Context, partyID uuid.UUID) error
	LinkAcceptedInviteParty(ctx context.Context, partyID uuid.UUID, subject, displayName, phone, email string) error
	EnsureMemberParty(ctx context.Context, subject, displayName, phone, email string) (uuid.UUID, error)
	PartyIDsBySubjects(ctx context.Context, subjects []string) (map[string]uuid.UUID, error)
}
