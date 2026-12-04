package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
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

func (p expenseDiscrepancyPort) OpenChequeBouncedDiscrepancyTx(ctx context.Context, tx *sql.Tx, input expenses.ChequeBouncedDiscrepancyInput) (uuid.UUID, error) {
	detectedAt := input.DetectedAt.UTC()
	var dueOn *time.Time
	if input.DueOn != nil && !input.DueOn.IsZero() {
		d := input.DueOn.UTC()
		dueOn = &d
	}
	created, err := p.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:     input.SiteID,
		Kind:       discrepancies.KindChequeBounced,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "cheque", ID: input.ChequeID, Version: input.ChequeVersion}},
		Expected:   strconv.FormatInt(input.AmountMinor, 10),
		Actual:     "0",
		Unit:       input.Currency,
		DetectedAt: &detectedAt,
		DueOn:      dueOn,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (p expenseDiscrepancyPort) CloseBySourceTx(ctx context.Context, tx *sql.Tx, source, closingRef refs.Ref, actor, note string) (int, error) {
	return p.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}

func (p expenseDiscrepancyPort) ReconciliationDiscrepancyStatuses(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]expenses.ReconciliationDiscrepancyStatus, error) {
	raw, err := p.port.StatusesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]expenses.ReconciliationDiscrepancyStatus, len(raw))
	for id, st := range raw {
		out[id] = expenses.ReconciliationDiscrepancyStatus{
			Status:         string(st.Status),
			ResolutionKind: st.ResolutionKind,
		}
	}
	return out, nil
}

type salesDiscrepancyPort struct{ port discrepancies.Port }

// newSalesDiscrepancyPort adapts discrepancies.Port to sales.DiscrepancyWriter
// at the composition root, propagating any active *sql.Tx from ctx via
// database.TxFrom so internal/httpapi never imports database/sql (ADR-052).
func newSalesDiscrepancyPort(port discrepancies.Port) sales.DiscrepancyWriter {
	if port == nil {
		return nil
	}
	return salesDiscrepancyPort{port: port}
}

func (p salesDiscrepancyPort) OpenCashOverShortDiscrepancy(ctx context.Context, input sales.CashOverShortDiscrepancyInput) (uuid.UUID, error) {
	detectedAt := input.OccurredAt.UTC()
	siteID := input.SiteID
	openIn := discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindCashOverShort,
		SourceRefs:   []refs.Ref{{Module: "sales", Type: "day_close", ID: input.DayCloseID, Version: int64(input.Version)}},
		Expected:     strconv.FormatInt(input.ExpectedMinor, 10),
		Actual:       strconv.FormatInt(input.ActualMinor, 10),
		Difference:   strconv.FormatInt(input.OverShortMinor, 10),
		Unit:         input.Unit,
		DetectedAt:   &detectedAt,
		AssignedRole: "site_manager",
	}
	var (
		created discrepancies.Discrepancy
		err     error
	)
	if tx, ok := database.TxFrom(ctx); ok {
		created, err = p.port.OpenTx(ctx, tx, openIn)
	} else {
		created, err = p.port.Open(ctx, openIn)
	}
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (p salesDiscrepancyPort) CloseBySource(ctx context.Context, source, closingRef refs.Ref, actor, note string) (int, error) {
	if tx, ok := database.TxFrom(ctx); ok {
		return p.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
	}
	return p.port.CloseBySource(ctx, source, closingRef, actor, note)
}

func (p salesDiscrepancyPort) DiscrepanciesByDayClose(ctx context.Context, dayCloseIDs []uuid.UUID) ([]sales.DayCloseDiscrepancyRef, error) {
	raw, err := p.port.DiscrepanciesBySourceRecords(ctx, "sales", "day_close", dayCloseIDs)
	if err != nil {
		return nil, err
	}
	out := make([]sales.DayCloseDiscrepancyRef, len(raw))
	for i, r := range raw {
		out[i] = sales.DayCloseDiscrepancyRef{
			DiscrepancyID: r.DiscrepancyID,
			DayCloseID:    r.SourceRecordID,
			Version:       r.SourceVersion,
		}
	}
	return out, nil
}

type assetCountDiscrepancyPort struct{ port discrepancies.Port }

// newAssetCountDiscrepancyPort adapts discrepancies.Port to assets.CountDiscrepancies
// at the composition root (ADR-052). The source ref is the count line.
func newAssetCountDiscrepancyPort(port discrepancies.Port) assets.CountDiscrepancies {
	if port == nil {
		return nil
	}
	return assetCountDiscrepancyPort{port: port}
}

func (p assetCountDiscrepancyPort) OpenCountDiscrepancyTx(ctx context.Context, tx *sql.Tx, in assets.CountDiscrepancy) (uuid.UUID, error) {
	detectedAt := in.DetectedAt.UTC()
	siteID := in.SiteID
	created, err := p.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindAssetCountDifference,
		SourceRefs:   []refs.Ref{{Module: "assets", Type: "asset_count_line", ID: in.LineID, Version: 1}},
		Expected:     strconv.FormatInt(in.Expected, 10),
		Actual:       strconv.FormatInt(in.Actual, 10),
		Difference:   strconv.FormatInt(in.Actual-in.Expected, 10),
		Unit:         "unit",
		DetectedAt:   &detectedAt,
		AssignedRole: discrepancies.DefaultOwnerRole(discrepancies.KindAssetCountDifference),
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (p assetCountDiscrepancyPort) LineDiscrepancies(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	raw, err := p.port.DiscrepanciesBySourceRecords(ctx, "assets", "asset_count_line", lineIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]uuid.UUID, len(raw))
	for _, r := range raw {
		out[r.SourceRecordID] = r.DiscrepancyID
	}
	return out, nil
}

type assetCountResolutionApplier struct{ store assets.Store }

// newAssetCountResolutionApplier lets the assets module apply a corrected
// asset-count resolution inside the discrepancies transaction (ADR-052). Other
// discrepancy kinds pass through untouched.
func newAssetCountResolutionApplier(store assets.Store) discrepancies.ResolutionApplier {
	if store == nil {
		return nil
	}
	return assetCountResolutionApplier{store: store}
}

func (a assetCountResolutionApplier) ApplyResolutionTx(ctx context.Context, tx *sql.Tx, effect discrepancies.ResolutionEffect) error {
	d := effect.Discrepancy
	if d.Kind != discrepancies.KindAssetCountDifference {
		return nil
	}
	var lineID uuid.UUID
	found := false
	for _, ref := range d.SourceRefs {
		if ref.Module == "assets" && ref.Type == "asset_count_line" {
			lineID = ref.ID
			found = true
		}
	}
	if !found {
		return nil
	}
	err := a.store.ApplyCountResolutionTx(ctx, tx, assets.CountResolution{
		LineID:         lineID,
		ResolutionKind: effect.ResolutionKind,
		Note:           effect.Note,
		Actor:          effect.Actor,
	})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, assets.ErrCountResolutionForbidden):
		return fmt.Errorf("%w: assets.counts.manage on the count's site is required", discrepancies.ErrResolutionForbidden)
	case errors.Is(err, assets.ErrCountResolutionRefused), errors.Is(err, assets.ErrCountLineNotFound), errors.Is(err, assets.ErrNotFound):
		return fmt.Errorf("%w: %v", discrepancies.ErrResolutionRefused, err)
	default:
		return err
	}
}
