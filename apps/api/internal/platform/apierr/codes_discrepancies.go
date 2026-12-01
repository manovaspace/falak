package apierr

// Codes owned by the core discrepancies module.
const (
	DiscrepancyNotFound               Code = "discrepancy_not_found"
	DiscrepancyAlreadyClosed          Code = "discrepancy_already_closed"
	DiscrepancyResolutionKindRequired Code = "discrepancy_resolution_kind_required"
	DiscrepancyInvalidKind            Code = "discrepancy_invalid_kind"
)

var discrepanciesCodes = []Code{
	DiscrepancyNotFound,
	DiscrepancyAlreadyClosed,
	DiscrepancyResolutionKindRequired,
	DiscrepancyInvalidKind,
}
