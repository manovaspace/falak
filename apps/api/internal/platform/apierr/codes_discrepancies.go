package apierr

// Codes owned by the core discrepancies module.
const (
	DiscrepancyNotFound               Code = "discrepancy_not_found"
	DiscrepancyAlreadyClosed          Code = "discrepancy_already_closed"
	DiscrepancyResolutionKindRequired Code = "discrepancy_resolution_kind_required"
	DiscrepancyInvalidResolutionKind  Code = "discrepancy_invalid_resolution_kind"
	DiscrepancyResolutionNoteRequired Code = "discrepancy_resolution_note_required"
	DiscrepancyInvalidKind            Code = "discrepancy_invalid_kind"
	DiscrepancyResolutionRefused      Code = "discrepancy_resolution_refused"
)

var discrepanciesCodes = []Code{
	DiscrepancyNotFound,
	DiscrepancyAlreadyClosed,
	DiscrepancyResolutionKindRequired,
	DiscrepancyInvalidResolutionKind,
	DiscrepancyResolutionNoteRequired,
	DiscrepancyInvalidKind,
	DiscrepancyResolutionRefused,
}
