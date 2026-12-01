package apierr

// Codes owned by the sales module.
const (
	SalesChannelNotFound          Code = "sales_channel_not_found"
	SalesChannelInvalidKind       Code = "sales_channel_invalid_kind"
	SalesChannelPartyRequired     Code = "sales_channel_party_required"
	SalesChannelInvalidCommission Code = "sales_channel_invalid_commission"
	SalesChannelInvalidDelay      Code = "sales_channel_invalid_delay"
)

var salesCodes = []Code{
	SalesChannelNotFound,
	SalesChannelInvalidKind,
	SalesChannelPartyRequired,
	SalesChannelInvalidCommission,
	SalesChannelInvalidDelay,
}
