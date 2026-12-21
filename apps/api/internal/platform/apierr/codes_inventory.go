package apierr

// Codes owned by the inventory and itemlogos modules. A code is prefixed by its
// entity or concept when another module could use the same wording.
const (
	DateRangeRequired         Code = "date_range_required"
	InvalidSummaryInterval    Code = "invalid_summary_interval"
	SummaryRangeTooLarge      Code = "summary_range_too_large"
	InvalidTimezone           Code = "invalid_timezone"
	InvalidRecentLimit        Code = "invalid_recent_limit"
	InvalidHasMovements       Code = "invalid_has_movements"
	InvalidIsActive           Code = "invalid_is_active"
	InvalidReasonType         Code = "invalid_reason_type"
	InsufficientStock         Code = "insufficient_stock"
	StorageMismatch           Code = "storage_mismatch"
	CategoryInactive          Code = "category_inactive"
	CategoryHasActiveChildren Code = "category_has_active_children"
	CategoryHasActiveItems    Code = "category_has_active_items"
	DuplicateCode             Code = "duplicate_code"
	ReferenceConflict         Code = "reference_conflict"
	RequestIDReused           Code = "request_id_reused"
	ItemLogoNotFound          Code = "item_logo_not_found"
	ItemNotFound              Code = "item_not_found"
	CategoryNotFound          Code = "category_not_found"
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
	InsufficientStock,
	StorageMismatch,
	CategoryInactive,
	CategoryHasActiveChildren,
	CategoryHasActiveItems,
	DuplicateCode,
	ReferenceConflict,
	RequestIDReused,
	ItemLogoNotFound,
	ItemNotFound,
	CategoryNotFound,
}
