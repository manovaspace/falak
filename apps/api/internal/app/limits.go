package app

import (
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// PlanUsages maps every plan meter to the module that owns the rows it counts.
// The same counters back the write checks, so the plan route reports what the
// checks enforce.
func PlanUsages() planlimits.Usages {
	return planlimits.Usages{
		planlimits.MeterSeats:            identity.SeatsUsage,
		planlimits.MeterActiveItems:      inventory.ActiveItemsUsage,
		planlimits.MeterExpensesPerMonth: expenses.ExpensesThisMonthUsage,
		planlimits.MeterStorageBytes:     expenses.StorageBytesUsage,
	}
}
