package app

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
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
		planlimits.MeterStorageBytes:     storageUsage,
	}
}

// storageUsage preserves legacy reads until reconciliation initializes the registry.
func storageUsage(ctx context.Context, q planlimits.Querier, orgID uuid.UUID) (int64, error) {
	initialized, err := storageobjects.InitializedUsage(ctx, q, orgID)
	if err != nil {
		return 0, err
	}
	if initialized {
		return storageobjects.Usage(ctx, q, orgID)
	}
	return expenses.StorageBytesUsage(ctx, q, orgID)
}
