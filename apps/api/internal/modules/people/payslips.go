package people

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Payslip statuses. Only draft payslips change through generation or the draft
// edit; paid is set by PayPayslip (POST .../pay) and cleared by VoidPayslipPayment.
const (
	PayslipDraft    = "draft"
	PayslipApproved = "approved"
	PayslipPaid     = "paid"
	PayslipVoid     = "void"
)

// PayslipCurrency is the currency of every minor-unit amount. One Toman is ten
// Rials, as in the expenses module.
const (
	PayslipCurrency = "IRR"
	// minorUnitsPerToman converts the Toman of the People document to Rial minor units.
	minorUnitsPerToman = 10
	// maxTomanAmount bounds one Toman amount so the Rial value fits int64 with room.
	maxTomanAmount = 1e15
)

// Line kinds, matching the payslip_lines check constraint.
const (
	LineBase      = "base"
	LineAllowance = "allowance"
	LineKPIBonus  = "kpi_bonus"
	LineDeduction = "deduction"
	// LineWork is the pay of one engagement's work logs for the period. Its code is the
	// engagement type and engagement id, so each engagement is one line.
	LineWork = "work"
)

var (
	// ErrPayslipNotFound means no payslip with that id exists in the organization.
	ErrPayslipNotFound = errors.New("payslip not found")
	// ErrPayslipNotDraft means the payslip is approved, paid or void, so its
	// draft-only changes are refused.
	ErrPayslipNotDraft = errors.New("payslip is not a draft")
	// ErrPayslipNotVoidable means a paid or already void payslip cannot be voided.
	ErrPayslipNotVoidable = errors.New("payslip cannot be voided in its status")
	// ErrPayslipPeriod means the period is not a YYYY-MM key of a Jalali month, the form
	// the People page stores for an evaluation period.
	ErrPayslipPeriod = errors.New("period must be YYYY-MM")
)

var periodPattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

// ValidPeriod reports whether period is a YYYY-MM key.
func ValidPeriod(period string) bool { return periodPattern.MatchString(period) }

// PayslipLine is one amount on a payslip, in Rial minor units.
type PayslipLine struct {
	Position    int    `json:"position"`
	Kind        string `json:"kind"`
	Code        string `json:"code"`
	AmountMinor int64  `json:"amount_minor_units"`
}

// Payslip is one employee's payslip for one period.
type Payslip struct {
	ID             uuid.UUID
	Period         string
	EmployeeID     string
	PartyID        uuid.UUID
	EngagementID   uuid.UUID
	Status         string
	AllowanceMinor int64
	GrossMinor     int64
	KPIBonusMinor  int64
	DeductionMinor int64
	NetMinor       int64
	Note           *string
	VoidReason     *string
	Version        int64
	Lines          []PayslipLine
	// Finance state after approve/pay. Approve sets FinanceEntryID;
	// PayPayslip sets FinancePaymentID, MoneyAccountID and PaidAt.
	FinanceEntryID       *uuid.UUID
	FinanceSourceVersion *int64
	FinancePaymentID     *uuid.UUID
	MoneyAccountID       *uuid.UUID
	PaidAt               *time.Time
	DocumentDraftHash    *string
	// AdvanceSettlementMinor is the advance the payslip settles on pay, in Rial
	// minor units; zero when it has none. Set by loadPayslip, so every detail
	// answer carries it.
	AdvanceSettlementMinor int64
}

// Draft is the payslip generation computes from the document for one employee.
type Draft struct {
	Period         string
	EmployeeID     string
	PartyID        uuid.UUID
	EngagementID   uuid.UUID
	AllowanceMinor int64
	GrossMinor     int64
	KPIBonusMinor  int64
	DeductionMinor int64
	NetMinor       int64
	Lines          []PayslipLine
}

// PayslipPlan is what one document produces for one period, before anything is
// written. Counts explain the employees that were not drafted.
type PayslipPlan struct {
	Drafts   []Draft
	Inactive int
	Unlinked int
	// Invalid counts employees whose amounts are out of range. Fractions are not
	// counted here: generation refuses them.
	Invalid int
}

// document is the part of the People document the payslips read.
type payrollDocument struct {
	Employees   []Employee    `json:"employees"`
	Categories  []KpiCategory `json:"categories"`
	Evaluations []Evaluation  `json:"evaluations"`
}

// BuildPayslipPlan calculates pay for every employee of the document for period.
// links maps each employee id to its party and engagement; an active employee
// without a link is counted as unlinked and not drafted. Inactive employees are
// not paid (calculatePay returns inactive), so they get no payslip. An employee
// whose amounts are out of range is counted as invalid. A fraction is refused
// with a *FractionalTomanError, see BuildPayslipPlanWithWork.
func BuildPayslipPlan(data []byte, period string, links map[string]EmployeeLink) (PayslipPlan, error) {
	return BuildPayslipPlanWithWork(data, period, links, nil)
}

// BuildPayslipPlanWithWork is BuildPayslipPlan with the work-log pay of the period. work maps a
// party to what each of its hourly or daily engagements earned (CalculateWorkPay). Each
// engagement becomes one 'work' line, and the work total adds to gross and net pay. Amounts
// from the work logs are already Rial minor units, so they are not converted from Toman.
// A pay amount that is not a whole Toman returns a *FractionalTomanError that lists every
// such amount, and no plan is made.
func BuildPayslipPlanWithWork(data []byte, period string, links map[string]EmployeeLink, work WorkPayByParty) (PayslipPlan, error) {
	items, err := wholeTomanItems(data)
	if err != nil {
		return PayslipPlan{}, err
	}
	if len(items) > 0 {
		return PayslipPlan{}, &FractionalTomanError{Items: items}
	}
	var doc payrollDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return PayslipPlan{}, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	var plan PayslipPlan
	for _, employee := range doc.Employees {
		if !employee.Active {
			plan.Inactive++
			continue
		}
		link, linked := links[employee.ID]
		if !linked {
			plan.Unlinked++
			continue
		}
		evaluation := evaluationFor(doc.Evaluations, employee.ID, period)
		periodValue := period
		calc, err := CalculatePay(employee, doc.Categories, evaluation, &periodValue)
		if err != nil {
			return PayslipPlan{}, err
		}
		if calc.Status != PayStatusPayable {
			plan.Inactive++
			continue
		}
		draft, ok := draftFor(employee, doc.Categories, calc, period, link, work[link.PartyID])
		if !ok {
			plan.Invalid++
			continue
		}
		plan.Drafts = append(plan.Drafts, draft)
	}
	return plan, nil
}

func evaluationFor(evaluations []Evaluation, employeeID, period string) *Evaluation {
	for i := range evaluations {
		if evaluations[i].EmployeeID == employeeID && evaluations[i].Period == period {
			return &evaluations[i]
		}
	}
	return nil
}

// draftFor converts one calculation to Rial minor units and builds the lines.
// It reports false when an amount is out of range. Fractions never reach it:
// BuildPayslipPlanWithWork refuses them first.
func draftFor(employee Employee, categories []KpiCategory, calc PayCalculation, period string, link EmployeeLink, work []EngagementPay) (Draft, bool) {
	allowance, ok1 := tomanToMinor(calc.AllowanceTotal)
	gross, ok2 := tomanToMinor(calc.GrossTotal)
	bonus, ok3 := tomanToMinor(calc.KpiBonusTotal)
	deduction, ok4 := tomanToMinor(calc.DeductionTotal)
	net, ok5 := tomanToMinor(calc.NetPay)
	base, ok6 := tomanToMinor(employee.BaseWageToman)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
		return Draft{}, false
	}
	lines := []PayslipLine{{Position: 1, Kind: LineBase, Code: "base", AmountMinor: base}}
	position := 2
	for _, key := range sortedKeys(employee.Allowances) {
		amount, ok := tomanToMinor(employee.Allowances[key])
		if !ok {
			return Draft{}, false
		}
		lines = append(lines, PayslipLine{Position: position, Kind: LineAllowance, Code: key, AmountMinor: amount})
		position++
	}
	var workTotal int64
	for _, pay := range work {
		lines = append(lines, PayslipLine{Position: position, Kind: LineWork, Code: workLineCode(pay), AmountMinor: pay.AmountMinor})
		position++
		workTotal += pay.AmountMinor
	}
	for index, category := range categories {
		if index >= len(calc.Categories) {
			return Draft{}, false
		}
		amount, ok := tomanToMinor(calc.Categories[index].BonusToman)
		if !ok {
			return Draft{}, false
		}
		lines = append(lines, PayslipLine{Position: position, Kind: LineKPIBonus, Code: category.ID, AmountMinor: amount})
		position++
	}
	for _, key := range sortedKeys(employee.Deductions) {
		amount, ok := tomanToMinor(employee.Deductions[key])
		if !ok {
			return Draft{}, false
		}
		lines = append(lines, PayslipLine{Position: position, Kind: LineDeduction, Code: key, AmountMinor: amount})
		position++
	}
	return Draft{
		Period:         period,
		EmployeeID:     employee.ID,
		PartyID:        link.PartyID,
		EngagementID:   link.EngagementID,
		AllowanceMinor: allowance,
		GrossMinor:     gross + workTotal,
		KPIBonusMinor:  bonus,
		DeductionMinor: deduction,
		NetMinor:       net + workTotal,
		Lines:          lines,
	}, true
}

// workLineCode names a work line: the engagement type and id, within the 64-character code.
func workLineCode(pay EngagementPay) string {
	return pay.Type + ":" + pay.EngagementID.String()
}

// tomanToMinor converts whole Toman to Rial minor units (ten per Toman). It
// reports false for a fraction, a non-finite value or a value out of range.
func tomanToMinor(toman float64) (int64, bool) {
	if !isWholeToman(toman) {
		return 0, false
	}
	if math.Abs(toman) > maxTomanAmount {
		return 0, false
	}
	return int64(toman) * minorUnitsPerToman, true
}

func sortedKeys(values map[string]float64) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// formatMinor renders a minor-unit amount as text, as expenses does, so JSON
// keeps every digit.
func formatMinor(value int64) string { return strconv.FormatInt(value, 10) }

// payslip returns the payslip a draft describes. A refresh keeps the stored note;
// the amounts, party, engagement and lines come from the draft.
func (d Draft) payslip(note *string) Payslip {
	return Payslip{
		Period:         d.Period,
		EmployeeID:     d.EmployeeID,
		PartyID:        d.PartyID,
		EngagementID:   d.EngagementID,
		Status:         PayslipDraft,
		AllowanceMinor: d.AllowanceMinor,
		GrossMinor:     d.GrossMinor,
		KPIBonusMinor:  d.KPIBonusMinor,
		DeductionMinor: d.DeductionMinor,
		NetMinor:       d.NetMinor,
		Note:           note,
		Lines:          d.Lines,
	}
}

// snapshot is the revision snapshot of a payslip. It holds what a reader needs
// to see what changed, and nothing that changes without a business edit.
func snapshot(p Payslip) map[string]any {
	lines := make([]map[string]any, 0, len(p.Lines))
	for _, line := range p.Lines {
		lines = append(lines, map[string]any{
			"position":           line.Position,
			"kind":               line.Kind,
			"code":               line.Code,
			"amount_minor_units": formatMinor(line.AmountMinor),
		})
	}
	result := map[string]any{
		"period":                p.Period,
		"employee_id":           p.EmployeeID,
		"party_id":              p.PartyID.String(),
		"engagement_id":         p.EngagementID.String(),
		"status":                p.Status,
		"allowance_minor_units": formatMinor(p.AllowanceMinor),
		"gross_minor_units":     formatMinor(p.GrossMinor),
		"kpi_bonus_minor_units": formatMinor(p.KPIBonusMinor),
		"deduction_minor_units": formatMinor(p.DeductionMinor),
		"net_minor_units":       formatMinor(p.NetMinor),
		"lines":                 lines,
	}
	if p.Note != nil {
		result["note"] = *p.Note
	} else {
		result["note"] = nil
	}
	if p.VoidReason != nil {
		result["void_reason"] = *p.VoidReason
	} else {
		result["void_reason"] = nil
	}
	return result
}
