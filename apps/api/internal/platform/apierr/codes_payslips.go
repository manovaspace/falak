package apierr

// Codes owned by the people payslips.
const (
	PayslipNotFound    Code = "payslip_not_found"
	PayslipNotDraft    Code = "payslip_not_draft"
	PayslipNotVoidable Code = "payslip_not_voidable"
)

var payslipsCodes = []Code{
	PayslipNotFound,
	PayslipNotDraft,
	PayslipNotVoidable,
}
