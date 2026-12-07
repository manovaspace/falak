package apierr

// Identity codes are owned by the identity module: iam, org, members, auth,
// the internal handlers and the Falak access checks.
const (
	InvalidAssignment              Code = "invalid_assignment"
	InvalidRole                    Code = "invalid_role"
	AdminRoleForbidden             Code = "admin_role_forbidden"
	AdminAssignmentForbidden       Code = "admin_assignment_forbidden"
	LastAdmin                      Code = "last_admin"
	LastOwner                      Code = "last_owner"
	RoleExists                     Code = "role_exists"
	RoleNotFound                   Code = "role_not_found"
	SystemRole                     Code = "system_role"
	InvalidAction                  Code = "invalid_action"
	AssignmentNotFound             Code = "assignment_not_found"
	RoleInUse                      Code = "role_in_use"
	InvalidContact                 Code = "invalid_contact"
	InvalidInvite                  Code = "invalid_invite"
	InvalidTier                    Code = "invalid_tier"
	InviteExpired                  Code = "invite_expired"
	NotOwner                       Code = "not_owner"
	LocationNotFound               Code = "location_not_found"
	RoleEscalation                 Code = "role_escalation"
	UnknownPermission              Code = "unknown_permission"
	InvalidScope                   Code = "invalid_scope"
	InvalidAccessState             Code = "invalid_access_state"
	DisplayNameRequired            Code = "display_name_required"
	AccountRenameForbidden         Code = "account_rename_forbidden"
	AccessNotAssigned              Code = "access_not_assigned"
	SessionExpired                 Code = "session_expired"
	InternalAuthenticationRequired Code = "internal_authentication_required"
	OrgIDRequired                  Code = "org_id_required"
	InvalidOrgID                   Code = "invalid_org_id"
	ScopeTypeRequired              Code = "scope_type_required"
	ScopeIDRequired                Code = "scope_id_required"
	TooManyScopes                  Code = "too_many_scopes"
	SubjectsRequired               Code = "subjects_required"
	TooManySubjects                Code = "too_many_subjects"
	PatternRequired                Code = "pattern_required"
	OrgSuspended                   Code = "org_suspended"
	MembershipSuspended            Code = "membership_suspended"
	MembershipRemoved              Code = "membership_removed"
	StateExpired                   Code = "state_expired"
	GoogleAlreadyLinked            Code = "google_already_linked"
	GoogleIdentityTaken            Code = "google_identity_taken"
	LastSignInMethod               Code = "last_sign_in_method"
	InviteInvalid                  Code = "invite_invalid"
	InviteNeedsPassword            Code = "invite_needs_password"
	CurrentPasswordInvalid         Code = "current_password_invalid"
	PasswordTooShort               Code = "password_too_short"
	NoPasswordIdentifier           Code = "no_password_identifier"
	GoogleCancelled                Code = "google_cancelled"
	GoogleNotAllowed               Code = "google_not_allowed"
	GoogleEmailMismatch            Code = "google_email_mismatch"
	GoogleFailed                   Code = "google_failed"
	SignUpDisabled                 Code = "sign_up_disabled"
	RoleRequired                   Code = "role_required"
	WorkspaceFull                  Code = "workspace_full"
	AmountLimitExceeded            Code = "amount_limit_exceeded"
	AccessRequestNotFound          Code = "access_request_not_found"
	AccessRequestResolved          Code = "access_request_resolved"
	InvalidDecision                Code = "invalid_decision"
)

// identityCodes holds codes owned by the identity module, including iam, org,
// members, auth and the internal handlers.
var identityCodes = []Code{
	InvalidAssignment,
	InvalidRole,
	AdminRoleForbidden,
	AdminAssignmentForbidden,
	LastAdmin,
	LastOwner,
	RoleExists,
	RoleNotFound,
	SystemRole,
	InvalidAction,
	AssignmentNotFound,
	RoleInUse,
	InvalidContact,
	InvalidInvite,
	InvalidTier,
	InviteExpired,
	NotOwner,
	LocationNotFound,
	RoleEscalation,
	UnknownPermission,
	InvalidScope,
	InvalidAccessState,
	DisplayNameRequired,
	AccountRenameForbidden,
	AccessNotAssigned,
	SessionExpired,
	InternalAuthenticationRequired,
	OrgIDRequired,
	InvalidOrgID,
	ScopeTypeRequired,
	ScopeIDRequired,
	TooManyScopes,
	SubjectsRequired,
	TooManySubjects,
	PatternRequired,
	OrgSuspended,
	MembershipSuspended,
	MembershipRemoved,
	StateExpired,
	GoogleAlreadyLinked,
	GoogleIdentityTaken,
	LastSignInMethod,
	InviteInvalid,
	InviteNeedsPassword,
	CurrentPasswordInvalid,
	PasswordTooShort,
	NoPasswordIdentifier,
	GoogleCancelled,
	GoogleNotAllowed,
	GoogleEmailMismatch,
	GoogleFailed,
	SignUpDisabled,
	RoleRequired,
	WorkspaceFull,
	AmountLimitExceeded,
	AccessRequestNotFound,
	AccessRequestResolved,
	InvalidDecision,
}
