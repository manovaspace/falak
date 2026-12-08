package apierr

// Codes owned by the people payslips.
const (
	PayslipNotFound    Code = "payslip_not_found"
	PayslipNotDraft    Code = "payslip_not_draft"
	PayslipNotVoidable Code = "payslip_not_voidable"
	PayslipNotApproved Code = "payslip_not_approved"
	// PayslipNetNotPayable means the net pay is zero or negative, or more than the entry still owes.
	PayslipNetNotPayable Code = "payslip_net_not_payable"
	// PayslipNotPaid means a payment reversal was asked for a payslip that is not paid.
	PayslipNotPaid Code = "payslip_not_paid"

	// AdvanceCategoryMissing means no active staff advance category with nature financing exists.
	AdvanceCategoryMissing Code = "advance_category_missing"
	// AdvanceSettlementExceedsOpen means a settlement exceeds the party's open advance balance.
	AdvanceSettlementExceedsOpen Code = "advance_settlement_exceeds_open"

	// EngagementRateDateTaken means an engagement already has a rate effective from that date.
	EngagementRateDateTaken Code = "engagement_rate_date_taken"
	// WorkLogDayTaken means a live work log already exists for that engagement on that day.
	WorkLogDayTaken Code = "work_log_day_taken"
	// WorkLogNoRate means no engagement rate is in effect on the work log date.
	WorkLogNoRate Code = "work_log_no_rate"
	// WorkLogOutsideEngagement means the work log date is outside the engagement's dates.
	WorkLogOutsideEngagement Code = "work_log_outside_engagement"
	// WorkLogWrongEngagementType means the engagement is neither hourly nor daily.
	WorkLogWrongEngagementType Code = "work_log_wrong_engagement_type"
)

var payslipsCodes = []Code{
	PayslipNotFound,
	PayslipNotDraft,
	PayslipNotVoidable,
	PayslipNotApproved,
	PayslipNetNotPayable,
	PayslipNotPaid,
	AdvanceCategoryMissing,
	AdvanceSettlementExceedsOpen,
	EngagementRateDateTaken,
	WorkLogDayTaken,
	WorkLogNoRate,
	WorkLogOutsideEngagement,
	WorkLogWrongEngagementType,
}
