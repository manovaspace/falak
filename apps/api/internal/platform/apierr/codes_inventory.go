package apierr

// Codes owned by the inventory and itemlogos modules. A code is prefixed by its
// entity or concept when another module could use the same wording.
const (
	DateRangeRequired      Code = "date_range_required"
	InvalidSummaryInterval Code = "invalid_summary_interval"
	SummaryRangeTooLarge   Code = "summary_range_too_large"
	InvalidTimezone        Code = "invalid_timezone"
	InvalidRecentLimit     Code = "invalid_recent_limit"
	InvalidHasMovements    Code = "invalid_has_movements"
	InvalidIsActive        Code = "invalid_is_active"
	InvalidReasonType      Code = "invalid_reason_type"
	UnknownOptionalField   Code = "unknown_optional_field"
	OptionalFieldRequired  Code = "optional_field_required"
	InvalidOptionalField   Code = "invalid_optional_field"
	InsufficientStock      Code = "insufficient_stock"
	StorageMismatch        Code = "storage_mismatch"
	CategoryInactive       Code = "category_inactive"
	DuplicateCode          Code = "duplicate_code"
	ReferenceConflict      Code = "reference_conflict"
	RequestIDReused        Code = "request_id_reused"
	ItemLogoNotFound       Code = "item_logo_not_found"
)

// inventoryCodes holds codes owned by the inventory and itemlogos modules.
var inventoryCodes = []Code{
	DateRangeRequired,
	InvalidSummaryInterval,
	SummaryRangeTooLarge,
	InvalidTimezone,
	InvalidRecentLimit,
	InvalidHasMovements,
	InvalidIsActive,
	InvalidReasonType,
	UnknownOptionalField,
	OptionalFieldRequired,
	InvalidOptionalField,
	InsufficientStock,
	StorageMismatch,
	CategoryInactive,
	DuplicateCode,
	ReferenceConflict,
	RequestIDReused,
	ItemLogoNotFound,
}
