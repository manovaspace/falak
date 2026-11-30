package apierr

// Common codes are shared by every module.
const (
	InvalidRequest         Code = "invalid_request"
	AuthenticationRequired Code = "authentication_required"
	InvalidToken           Code = "invalid_token"
	Forbidden              Code = "forbidden"
	NotFound               Code = "not_found"
	MethodNotAllowed       Code = "method_not_allowed"
	Conflict               Code = "conflict"
	Gone                   Code = "gone"
	PayloadTooLarge        Code = "payload_too_large"
	UnsupportedMediaType   Code = "unsupported_media_type"
	RateLimited            Code = "rate_limited"
	InternalError          Code = "internal_error"
	UpstreamUnavailable    Code = "upstream_unavailable"
	ServiceUnavailable     Code = "service_unavailable"
	RequestFailed          Code = "request_failed"
	InvalidBody            Code = "invalid_body"
	InvalidID              Code = "invalid_id"
	InvalidPagination      Code = "invalid_pagination"
	InvalidCursor          Code = "invalid_cursor"
	InvalidQuery           Code = "invalid_query"
	InvalidFilter          Code = "invalid_filter"
	SubscriptionSuspended  Code = "subscription_suspended"
	SubscriptionExpired    Code = "subscription_expired"
	PlanLimitReached       Code = "plan_limit_reached"
	OrgNotProvisioned      Code = "org_not_provisioned"
	ModuleNotEnabled       Code = "module_not_enabled"

	// Field and request codes more than one module uses.
	NameRequired          Code = "name_required"
	InvalidName           Code = "invalid_name"
	InvalidStatus         Code = "invalid_status"
	InvalidSort           Code = "invalid_sort"
	InvalidDate           Code = "invalid_date"
	InvalidDateRange      Code = "invalid_date_range"
	ReasonRequired        Code = "reason_required"
	InvalidReason         Code = "invalid_reason"
	InvalidQuantity       Code = "invalid_quantity"
	InvalidAmount         Code = "invalid_amount"
	FileRequired          Code = "file_required"
	FileTooLarge          Code = "file_too_large"
	UnsupportedFileType   Code = "unsupported_file_type"
	InvalidFile           Code = "invalid_file"
	VersionConflict       Code = "version_conflict"
	SubjectRequired       Code = "subject_required"
	InvalidSubject        Code = "invalid_subject"
	PermissionRequired    Code = "permission_required"
	UnknownOptionalField  Code = "unknown_optional_field"
	OptionalFieldRequired Code = "optional_field_required"
	InvalidOptionalField  Code = "invalid_optional_field"
	InvalidDisplayName    Code = "invalid_display_name"
	PeriodClosed          Code = "period_closed"
)

var commonCodes = []Code{
	InvalidRequest,
	AuthenticationRequired,
	InvalidToken,
	Forbidden,
	NotFound,
	MethodNotAllowed,
	Conflict,
	Gone,
	PayloadTooLarge,
	UnsupportedMediaType,
	RateLimited,
	InternalError,
	UpstreamUnavailable,
	ServiceUnavailable,
	RequestFailed,
	InvalidBody,
	InvalidID,
	InvalidPagination,
	InvalidCursor,
	InvalidQuery,
	InvalidFilter,
	SubscriptionSuspended,
	SubscriptionExpired,
	PlanLimitReached,
	OrgNotProvisioned,
	ModuleNotEnabled,
	NameRequired,
	InvalidName,
	InvalidStatus,
	InvalidSort,
	InvalidDate,
	InvalidDateRange,
	ReasonRequired,
	InvalidReason,
	InvalidQuantity,
	InvalidAmount,
	FileRequired,
	FileTooLarge,
	UnsupportedFileType,
	InvalidFile,
	VersionConflict,
	SubjectRequired,
	InvalidSubject,
	PermissionRequired,
	UnknownOptionalField,
	OptionalFieldRequired,
	InvalidOptionalField,
	InvalidDisplayName,
	PeriodClosed,
}
