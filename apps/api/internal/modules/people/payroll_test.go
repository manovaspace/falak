package people

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// payrollVectors is the shared vector file also read by
// packages/people/src/domain/payroll.vectors.test.ts.
type payrollVectors struct {
	Cases []struct {
		Name        string          `json:"name"`
		Employee    Employee        `json:"employee"`
		Categories  []KpiCategory   `json:"categories"`
		Evaluation  *Evaluation     `json:"evaluation"`
		Period      *string         `json:"period"`
		Expected    *PayCalculation `json:"expected"`
		ExpectedErr string          `json:"expectedError"`
	} `json:"cases"`
	Demo struct {
		Period   string `json:"period"`
		Document struct {
			Employees   []Employee    `json:"employees"`
			Categories  []KpiCategory `json:"categories"`
			Evaluations []Evaluation  `json:"evaluations"`
		} `json:"document"`
		ExpectedByEmployee map[string]PayCalculation `json:"expectedByEmployee"`
	} `json:"demo"`
}

// loadPayrollVectors reads the shared file from the repository. A missing file
// fails the test; it is never skipped.
func loadPayrollVectors(t *testing.T) payrollVectors {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	path := filepath.Join(filepath.Dir(here), "../../../../../packages/people/test-vectors/payroll.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read shared payroll vectors: %v", err)
	}
	var vectors payrollVectors
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatalf("decode shared payroll vectors: %v", err)
	}
	return vectors
}

func TestPayrollSharedVectors(t *testing.T) {
	vectors := loadPayrollVectors(t)
	if len(vectors.Cases) == 0 {
		t.Fatal("no vector cases")
	}
	for _, c := range vectors.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got, err := CalculatePay(c.Employee, c.Categories, c.Evaluation, c.Period)
			if c.ExpectedErr != "" {
				if err == nil || err.Error() != c.ExpectedErr {
					t.Fatalf("error = %v, want %s", err, c.ExpectedErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, *c.Expected) {
				t.Fatalf("CalculatePay = %+v\nwant %+v", got, *c.Expected)
			}
		})
	}
}

func TestPayrollDemoDocumentMatchesExpected(t *testing.T) {
	vectors := loadPayrollVectors(t)
	demo := vectors.Demo
	if len(demo.ExpectedByEmployee) != len(demo.Document.Employees) {
		t.Fatalf("demo expects %d employees, document has %d", len(demo.ExpectedByEmployee), len(demo.Document.Employees))
	}
	for _, employee := range demo.Document.Employees {
		var evaluation *Evaluation
		for i := range demo.Document.Evaluations {
			if demo.Document.Evaluations[i].EmployeeID == employee.ID && demo.Document.Evaluations[i].Period == demo.Period {
				evaluation = &demo.Document.Evaluations[i]
				break
			}
		}
		period := demo.Period
		got, err := CalculatePay(employee, demo.Document.Categories, evaluation, &period)
		if err != nil {
			t.Fatalf("%s: %v", employee.ID, err)
		}
		if want := demo.ExpectedByEmployee[employee.ID]; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: CalculatePay = %+v\nwant %+v", employee.ID, got, want)
		}
	}
}

func TestJSRoundIsMathRound(t *testing.T) {
	cases := map[float64]float64{
		500.5:               501,
		-500.5:              -500,
		2.5:                 3,
		-2.5:                -2,
		-1.5:                -1,
		0.49999999999999994: 0,
		833334.1666666667:   833334,
		33.33333333333333:   33,
		-0.4:                0,
	}
	for in, want := range cases {
		if got := jsRound(in); got != want {
			t.Errorf("jsRound(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestCalculatePayRefusesMismatchedEvaluations(t *testing.T) {
	employee := Employee{ID: "emp-1", Active: false}
	other := &Evaluation{EmployeeID: "emp-2", Period: "1405-08"}
	if _, err := CalculatePay(employee, nil, other, nil); !errors.Is(err, ErrEvaluationEmployeeMismatch) {
		t.Fatalf("other employee err = %v, want mismatch before the inactive short-circuit", err)
	}
	period := "1405-08"
	wrongPeriod := &Evaluation{EmployeeID: "emp-1", Period: "1405-07"}
	if _, err := CalculatePay(Employee{ID: "emp-1", Active: true}, nil, wrongPeriod, &period); !errors.Is(err, ErrEvaluationPeriodMismatch) {
		t.Fatalf("other period err = %v, want period mismatch", err)
	}
}
