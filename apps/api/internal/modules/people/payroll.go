package people

import (
	"errors"
	"math"
)

// This file is the Go port of packages/people/src/domain/payroll.ts calculatePay.
// The shared vectors in packages/people/test-vectors/payroll.json pin both
// implementations; a change to either one must change the vectors and the other.

// Pay status values, as payroll.ts names them.
const (
	PayStatusPayable  = "payable"
	PayStatusInactive = "inactive"
)

// PayWarningNegativeNetPay is the only warning calculatePay returns.
const PayWarningNegativeNetPay = "negative_net_pay"

// Errors returned for inputs that do not belong together. The codes match
// PayrollInputError in payroll.ts.
var (
	ErrEvaluationEmployeeMismatch = errors.New("evaluation_employee_mismatch")
	ErrEvaluationPeriodMismatch   = errors.New("evaluation_period_mismatch")
)

// Employee is the pay profile of one employee in the People document. Active
// is a plain bool: a missing or null flag is false, so the employee is inactive,
// as `!employee.active` is in TypeScript.
type Employee struct {
	ID            string             `json:"id"`
	BaseWageToman float64            `json:"baseWageToman"`
	Allowances    map[string]float64 `json:"allowances"`
	Deductions    map[string]float64 `json:"deductions"`
	Active        bool               `json:"active"`
}

// KpiMetric is one scored metric of a category.
type KpiMetric struct {
	ID string `json:"id"`
}

// KpiCategory is one bonus category with its maximum bonus.
type KpiCategory struct {
	ID            string      `json:"id"`
	MaxBonusToman float64     `json:"maxBonusToman"`
	Metrics       []KpiMetric `json:"metrics"`
}

// Evaluation holds the scores of one employee for one period. A score that is
// missing or null counts as zero.
type Evaluation struct {
	EmployeeID string             `json:"employeeId"`
	Period     string             `json:"period"`
	Scores     map[string]float64 `json:"scores"`
}

// CategoryPay is the result for one category.
type CategoryPay struct {
	CategoryID  string  `json:"categoryId"`
	EarnedRatio float64 `json:"earnedRatio"`
	BonusToman  float64 `json:"bonusToman"`
}

// PayCalculation is the result of calculatePay. Totals are whole Toman in the
// People document; the float64 type keeps the port's arithmetic identical to
// the JavaScript numbers it mirrors.
type PayCalculation struct {
	Status         string        `json:"status"`
	AllowanceTotal float64       `json:"allowanceTotal"`
	GrossTotal     float64       `json:"grossTotal"`
	KpiBonusTotal  float64       `json:"kpiBonusTotal"`
	DeductionTotal float64       `json:"deductionTotal"`
	NetPay         float64       `json:"netPay"`
	Categories     []CategoryPay `json:"categories"`
	Warnings       []string      `json:"warnings"`
}

// jsRound is JavaScript's Math.round: the integer nearest to x, with a tie going
// toward positive infinity (so -2.5 gives -2). math.Round rounds ties away from
// zero, which would differ on negative bonuses.
func jsRound(x float64) float64 {
	floor := math.Floor(x)
	if x-floor >= 0.5 {
		return floor + 1
	}
	return floor
}

// CalculatePay calculates one employee's pay for one period. evaluation may be
// nil. period, when non-nil, must equal the evaluation's period. The mismatch
// checks run before the inactive short-circuit, as in payroll.ts.
func CalculatePay(employee Employee, categories []KpiCategory, evaluation *Evaluation, period *string) (PayCalculation, error) {
	if evaluation != nil && evaluation.EmployeeID != employee.ID {
		return PayCalculation{}, ErrEvaluationEmployeeMismatch
	}
	if evaluation != nil && period != nil && evaluation.Period != *period {
		return PayCalculation{}, ErrEvaluationPeriodMismatch
	}
	if !employee.Active {
		results := make([]CategoryPay, 0, len(categories))
		for _, category := range categories {
			results = append(results, CategoryPay{CategoryID: category.ID, EarnedRatio: 0, BonusToman: 0})
		}
		return PayCalculation{
			Status:     PayStatusInactive,
			Categories: results,
			Warnings:   []string{},
		}, nil
	}

	allowanceTotal := sumValues(employee.Allowances)
	results := make([]CategoryPay, 0, len(categories))
	kpiBonusTotal := 0.0
	for _, category := range categories {
		scores := make([]float64, 0, len(category.Metrics))
		for _, metric := range category.Metrics {
			var score float64
			if evaluation != nil {
				score = evaluation.Scores[metric.ID]
			}
			scores = append(scores, score)
		}
		earnedRatio := 0.0
		if len(scores) > 0 {
			total := 0.0
			for _, score := range scores {
				total += score
			}
			earnedRatio = total / float64(len(scores))
		}
		bonus := jsRound(category.MaxBonusToman * earnedRatio)
		results = append(results, CategoryPay{CategoryID: category.ID, EarnedRatio: earnedRatio, BonusToman: bonus})
		kpiBonusTotal += bonus
	}

	deductionTotal := sumValues(employee.Deductions)
	netPay := employee.BaseWageToman + allowanceTotal + kpiBonusTotal - deductionTotal
	warnings := []string{}
	if netPay < 0 {
		warnings = append(warnings, PayWarningNegativeNetPay)
	}
	return PayCalculation{
		Status:         PayStatusPayable,
		AllowanceTotal: allowanceTotal,
		GrossTotal:     employee.BaseWageToman + allowanceTotal,
		KpiBonusTotal:  kpiBonusTotal,
		DeductionTotal: deductionTotal,
		NetPay:         netPay,
		Categories:     results,
		Warnings:       warnings,
	}, nil
}

// sumValues adds every value of the map, as Object.values(...).reduce does in
// payroll.ts. Map order does not matter for whole Toman amounts.
func sumValues(values map[string]float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total
}
