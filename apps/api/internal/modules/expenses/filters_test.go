package expenses

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestExpenseStatusFiltersAcceptEveryValue covers the full status contract
// without a database: the predicate each value produces is what the list and
// export queries append to their WHERE clause.
func TestExpenseStatusFiltersAcceptEveryValue(t *testing.T) {
	cases := []struct {
		status      string
		wantArgs    []any
		wantInWhere []string
	}{
		{
			status:      statusUnpaid,
			wantArgs:    []any{statusUnpaid},
			wantInWhere: []string{"(CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid'", "END) = $1"},
		},
		{
			status:      statusPartial,
			wantArgs:    []any{statusPartial},
			wantInWhere: []string{"(CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid'", "END) = $1"},
		},
		{
			status:      statusPaid,
			wantArgs:    []any{statusPaid},
			wantInWhere: []string{"pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units)", "END) = $1"},
		},
		{
			// Overdue is a predicate over the row and the ledger, not a bind
			// value, so it adds no argument slot.
			status:      statusFilterOverdue,
			wantArgs:    nil,
			wantInWhere: []string{"r.due_on IS NOT NULL", "now() AT TIME ZONE 'Asia/Tehran'", "pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units)"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			app := newTestApp()
			var where string
			var args []any
			var buildErr error
			app.Get("/", func(c fiber.Ctx) error {
				where, args, _, buildErr = expenseFilters(c)
				return c.SendStatus(204)
			})
			if _, err := app.Test(httptest.NewRequest("GET", "/?status="+tc.status, nil), fiber.TestConfig{Timeout: 0}); err != nil {
				t.Fatal(err)
			}
			if buildErr != nil {
				t.Fatalf("status %q rejected: %v", tc.status, buildErr)
			}
			if len(args) != len(tc.wantArgs) {
				t.Fatalf("args = %#v, want %#v", args, tc.wantArgs)
			}
			for i, want := range tc.wantArgs {
				if args[i] != want {
					t.Fatalf("args[%d] = %#v, want %#v", i, args[i], want)
				}
			}
			for _, fragment := range tc.wantInWhere {
				if !strings.Contains(where, fragment) {
					t.Fatalf("where clause missing %q: %s", fragment, where)
				}
			}
		})
	}
}

func TestExpenseStatusFilterRejectsUnknownValues(t *testing.T) {
	for _, value := range []string{"lost", "Overdue", "over due"} {
		if _, _, err := expenseStatusCondition(value, 1); err == nil {
			t.Fatalf("status %q was accepted", value)
		}
	}
}

// TestExpenseSortAcceptsEveryValue pins the ORDER BY each sort value produces.
// Every order ends with r.id so paging is deterministic.
func TestExpenseSortAcceptsEveryValue(t *testing.T) {
	cases := []struct {
		sort   string
		ranked bool
		wantBy string
	}{
		{"", true, "r.purchase_at DESC,r.created_at DESC,r.id DESC"},
		{"newest", true, "r.purchase_at DESC,r.created_at DESC,r.id DESC"},
		{"oldest", true, "r.purchase_at ASC,r.created_at ASC,r.id ASC"},
		{"amount_desc", false, "r.amount_minor_units DESC,r.id DESC"},
		{"amount_asc", false, "r.amount_minor_units ASC,r.id ASC"},
		{"remaining_desc", false, "(r.amount_minor_units - r.payable_reduction_minor_units - pay.paid) DESC,r.id DESC"},
		{"due_asc", false, "r.due_on ASC NULLS LAST,r.id ASC"},
	}
	for _, tc := range cases {
		name := tc.sort
		if name == "" {
			name = "default"
		}
		t.Run(name, func(t *testing.T) {
			spec, err := expenseSort(tc.sort)
			if err != nil {
				t.Fatalf("sort %q rejected: %v", tc.sort, err)
			}
			if spec.ranked != tc.ranked {
				t.Fatalf("sort %q ranked = %v, want %v", tc.sort, spec.ranked, tc.ranked)
			}
			if spec.orderBy != tc.wantBy {
				t.Fatalf("sort %q orderBy = %q, want %q", tc.sort, spec.orderBy, tc.wantBy)
			}
			if !strings.Contains(spec.orderBy, ",r.id ") {
				t.Fatalf("sort %q has no id tie-breaker: %q", tc.sort, spec.orderBy)
			}
		})
	}
}

func TestExpenseSortRejectsUnknownValues(t *testing.T) {
	for _, value := range []string{"amountHigh", "due_desc", "sort"} {
		if _, err := expenseSort(value); err == nil {
			t.Fatalf("sort %q was accepted", value)
		}
	}
}
