package apierr

// Codes owned by the core parties module.
const (
	PartyNotFound              Code = "party_not_found"
	PartyAlreadyLinked         Code = "party_already_linked"
	PartySubjectAlreadyLinked  Code = "party_subject_already_linked"
	PartyInvalidKind           Code = "party_invalid_kind"
	PartyInvalidRole           Code = "party_invalid_role"
	PartyInvalidPaymentKind    Code = "party_invalid_payment_kind"
	PartyInvalidEngagementType Code = "party_invalid_engagement_type"
	PartyPaymentDetailNotFound Code = "party_payment_detail_not_found"
	PartyPaymentDetailInactive Code = "party_payment_detail_inactive"
	PartyEngagementNotFound    Code = "party_engagement_not_found"
	PartyRevisionNotFound      Code = "party_revision_not_found"
	PartyMergeConflict         Code = "party_merge_conflict"
)

var partiesCodes = []Code{
	PartyNotFound,
	PartyAlreadyLinked,
	PartySubjectAlreadyLinked,
	PartyInvalidKind,
	PartyInvalidRole,
	PartyInvalidPaymentKind,
	PartyInvalidEngagementType,
	PartyPaymentDetailNotFound,
	PartyPaymentDetailInactive,
	PartyEngagementNotFound,
	PartyRevisionNotFound,
	PartyMergeConflict,
}
