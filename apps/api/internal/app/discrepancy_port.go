package app

import (
	"context"
	"database/sql"
	"strconv"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

type expenseDiscrepancyPort struct{ port discrepancies.Port }

// newExpenseDiscrepancyPort adapts discrepancies.Port to expenses.DiscrepancyWriter
// at the composition root without importing database/sql in httpapi (ADR-052, ADR-084).
func newExpenseDiscrepancyPort(port discrepancies.Port) expenses.DiscrepancyWriter {
	if port == nil {
		return nil
	}
	return expenseDiscrepancyPort{port: port}
}

func (p expenseDiscrepancyPort) OpenReconciliationDiscrepancyTx(ctx context.Context, tx *sql.Tx, input expenses.ReconciliationDiscrepancyInput) (uuid.UUID, error) {
	detectedAt := input.DetectedAt.UTC()
	created, err := p.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:     input.SiteID,
		Kind:       discrepancies.KindReconciliationDifference,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "reconciliation", ID: input.ReconciliationID, Version: 1}},
		Expected:   strconv.FormatInt(input.ExpectedMinor, 10),
		Actual:     strconv.FormatInt(input.ActualMinor, 10),
		Difference: strconv.FormatInt(input.DifferenceMinor, 10),
		Unit:       input.Unit,
		DetectedAt: &detectedAt,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (p expenseDiscrepancyPort) CloseBySourceTx(ctx context.Context, tx *sql.Tx, source, closingRef refs.Ref, actor, note string) (int, error) {
	return p.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}
