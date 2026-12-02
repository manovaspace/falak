package apierr

// Codes owned by the sales module.
const (
	SalesChannelNotFound                Code = "sales_channel_not_found"
	SalesChannelInvalidKind             Code = "sales_channel_invalid_kind"
	SalesChannelPartyRequired           Code = "sales_channel_party_required"
	SalesChannelInvalidCommission       Code = "sales_channel_invalid_commission"
	SalesChannelInvalidDelay            Code = "sales_channel_invalid_delay"
	SalesDayCloseNotFound               Code = "sales_day_close_not_found"
	SalesDayCloseAlreadyExists          Code = "sales_day_close_already_exists"
	SalesDayCloseAlreadyClosed          Code = "sales_day_close_already_closed"
	SalesDayCloseAlreadyOpen            Code = "sales_day_close_already_open"
	SalesDayCloseVersionConflict        Code = "sales_day_close_version_conflict"
	SalesDayCloseInvalidPaymentMethod   Code = "sales_day_close_invalid_payment_method"
	SalesDayCloseDifferenceNoteRequired Code = "sales_day_close_difference_note_required"
	SalesPaymentMethodAccountMissing    Code = "sales_payment_method_account_missing"
	SalesMoneyAccountInvalid            Code = "sales_money_account_invalid"
	SalesMoneyAccountNotFound           Code = "sales_money_account_not_found"
	SalesCashBoxNotFound                Code = "sales_cash_box_not_found"
	SalesTipBoxNotFound                 Code = "sales_tip_box_not_found"
)

var salesCodes = []Code{
	SalesChannelNotFound,
	SalesChannelInvalidKind,
	SalesChannelPartyRequired,
	SalesChannelInvalidCommission,
	SalesChannelInvalidDelay,
	SalesDayCloseNotFound,
	SalesDayCloseAlreadyExists,
	SalesDayCloseAlreadyClosed,
	SalesDayCloseAlreadyOpen,
	SalesDayCloseVersionConflict,
	SalesDayCloseInvalidPaymentMethod,
	SalesDayCloseDifferenceNoteRequired,
	SalesPaymentMethodAccountMissing,
	SalesMoneyAccountInvalid,
	SalesMoneyAccountNotFound,
	SalesCashBoxNotFound,
	SalesTipBoxNotFound,
}
