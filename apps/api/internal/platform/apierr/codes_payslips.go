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
)

var payslipsCodes = []Code{
	PayslipNotFound,
	PayslipNotDraft,
	PayslipNotVoidable,
	PayslipNotApproved,
	PayslipNetNotPayable,
	PayslipNotPaid,
}
