package expenses

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const reconciliationAdjustmentTitle = "تعدیل تطبیق حساب"

func (s *PostgresStore) ReconcileMoneyAccount(ctx context.Context, input ReconcileMoneyAccountInput) (Reconciliation, error) {
	orgID := tenancy.MustOrg(ctx)
	reconciledAt := time.Now().UTC()
	if input.ReconciledAt != nil && !input.ReconciledAt.IsZero() {
		reconciledAt = input.ReconciledAt.UTC()
	}
	var reason *string
	if input.Reason != nil {
		trimmed := strings.TrimSpace(*input.Reason)
		if trimmed != "" {
			if utf8.RuneCountInString(trimmed) > 1000 {
				return Reconciliation{}, ErrReconciliationReasonTooLong
			}
			reason = &trimmed
		}
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Reconciliation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := s.queries.WithTx(tx)
	current, err := q.GetMoneyAccountForUpdate(ctx, sqlcgen.GetMoneyAccountForUpdateParams{
		OrgID: orgID,
		ID:    input.MoneyAccountID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Reconciliation{}, ErrMoneyAccountNotFound
	}
	if err != nil {
		return Reconciliation{}, err
	}
	if current.IsTipBox {
		return Reconciliation{}, ErrReconciliationTipBoxForbidden
	}

	movementsByAcc, err := listAccountsMovementsTx(ctx, tx, orgID, []uuid.UUID{input.MoneyAccountID})
	if err != nil {
		return Reconciliation{}, err
	}
	var upToCount []AccountMovement
	for _, m := range movementsByAcc[input.MoneyAccountID] {
		if !m.OccurredAt.After(reconciledAt) {
			upToCount = append(upToCount, m)
		}
	}
	systemBalanceMinor := DeriveBalance(0, upToCount)
	differenceMinor := input.CountedBalanceMinor - systemBalanceMinor

	recID := uuid.New()
	if input.ID != nil && *input.ID != uuid.Nil {
		recID = *input.ID
	}
	var (
		resultingEntryID uuid.NullUUID
		discrepancyID    uuid.NullUUID
	)
	if differenceMinor != 0 {
		if reason == nil {
			return Reconciliation{}, ErrReconciliationReasonRequired
		}
		if err := s.isPeriodClosed(ctx, orgID, reconciledAt); err != nil {
			return Reconciliation{}, err
		}

		adjDir := EntryTypeIn
		absDiff := differenceMinor
		if differenceMinor < 0 {
			adjDir = EntryTypeOut
			absDiff = -differenceMinor
		}
		minorStr := strconv.FormatInt(absDiff, 10)
		enteredAmount, err := fromMinorUnits(minorStr)
		if err != nil {
			return Reconciliation{}, err
		}

		entryID := uuid.New()
		if input.EntryID != nil && *input.EntryID != uuid.Nil {
			entryID = *input.EntryID
		}
		title := reconciliationAdjustmentTitle
		if err := sqlcgen.New(tx).InsertReconciliationAdjustmentExpense(ctx, sqlcgen.InsertReconciliationAdjustmentExpenseParams{
			ID:                  entryID,
			OrgID:               orgID,
			AdjustmentDirection: sql.NullString{String: string(adjDir), Valid: true},
			Title:               sql.NullString{String: title, Valid: true},
			Notes:               sql.NullString{String: *reason, Valid: true},
			CurrencyCode:        current.Currency,
			EnteredAmount:       sql.NullString{String: enteredAmount, Valid: true},
			AmountMinorUnits:    sql.NullString{String: minorStr, Valid: true},
			PurchaseAt:          sql.NullTime{Time: reconciledAt, Valid: true},
			AccountID:           uuid.NullUUID{UUID: input.MoneyAccountID, Valid: true},
			SiteID:              current.SiteID,
			SourceID:            uuid.NullUUID{UUID: recID, Valid: true},
			UploaderSubject:     normalizeAuditActor(input.ActorSubject),
		}); err != nil {
			return Reconciliation{}, err
		}
		if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", entryID, minorStr, reconciledAt, 1); err != nil {
			return Reconciliation{}, err
		}
		createdSnap, err := expenseSnapshotTx(ctx, tx, orgID, entryID)
		if err != nil {
			return Reconciliation{}, err
		}
		if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
			OrgID:           orgID,
			EntityID:        entryID,
			Action:          revisions.ActionCreated,
			Actor:           normalizeAuditActor(input.ActorSubject),
			After:           createdSnap,
			RecordUnchanged: true,
		}); err != nil {
			return Reconciliation{}, err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     orgID,
			ExpenseID: entryID,
			Action:    revisions.ActionCreated,
			Revision:  1,
			Actor:     normalizeAuditActor(input.ActorSubject),
			After:     createdSnap,
		}); err != nil {
			return Reconciliation{}, err
		}
		// A count or statement difference is an A1/A2 posting against 3301.
		if err := postLedgerEntryTx(ctx, tx, orgID, entryID); err != nil {
			return Reconciliation{}, err
		}
		resultingEntryID = uuid.NullUUID{UUID: entryID, Valid: true}

		if s.discrepancies != nil {
			discID, err := s.discrepancies.OpenReconciliationDiscrepancyTx(ctx, tx, ReconciliationDiscrepancyInput{
				ReconciliationID: recID,
				SiteID:           nullUUIDPtr(current.SiteID),
				ExpectedMinor:    systemBalanceMinor,
				ActualMinor:      input.CountedBalanceMinor,
				DifferenceMinor:  differenceMinor,
				Unit:             current.Currency,
				DetectedAt:       reconciledAt,
			})
			if err != nil {
				return Reconciliation{}, err
			}
			if discID != uuid.Nil {
				discrepancyID = uuid.NullUUID{UUID: discID, Valid: true}
			}
		}
	}

	row, err := q.InsertReconciliation(ctx, sqlcgen.InsertReconciliationParams{
		ID:                  recID,
		OrgID:               orgID,
		MoneyAccountID:      input.MoneyAccountID,
		CountedBalanceMinor: input.CountedBalanceMinor,
		SystemBalanceMinor:  systemBalanceMinor,
		DifferenceMinor:     differenceMinor,
		Reason:              nullableText(reason),
		ReconciledAt:        reconciledAt,
		ReconciledBySubject: normalizeAuditActor(input.ActorSubject),
		ResultingEntryID:    resultingEntryID,
		DiscrepancyID:       discrepancyID,
	})
	if err != nil {
		return Reconciliation{}, err
	}

	if err := q.UpdateMoneyAccountReconciled(ctx, sqlcgen.UpdateMoneyAccountReconciledParams{
		OrgID:                   orgID,
		ID:                      input.MoneyAccountID,
		LastReconciledAt:        sql.NullTime{Time: reconciledAt, Valid: true},
		LastReconciledDiffMinor: sql.NullInt64{Int64: differenceMinor, Valid: true},
	}); err != nil {
		return Reconciliation{}, err
	}

	if err := tx.Commit(); err != nil {
		return Reconciliation{}, err
	}

	items := []Reconciliation{reconciliationFromRow(row)}
	if err := s.applyReconciliationNames(ctx, items); err != nil {
		return Reconciliation{}, err
	}
	if err := s.applyReconciliationDiscrepancyStatuses(ctx, items); err != nil {
		return Reconciliation{}, err
	}
	return items[0], nil
}

func (s *PostgresStore) ListReconciliations(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]Reconciliation, int, error) {
	orgID := tenancy.MustOrg(ctx)
	if _, err := s.queries.GetMoneyAccount(ctx, sqlcgen.GetMoneyAccountParams{OrgID: orgID, ID: accountID}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, ErrMoneyAccountNotFound
		}
		return nil, 0, err
	}
	total, err := s.queries.CountReconciliationsByAccount(ctx, sqlcgen.CountReconciliationsByAccountParams{
		OrgID:          orgID,
		MoneyAccountID: accountID,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.queries.ListReconciliationsByAccount(ctx, sqlcgen.ListReconciliationsByAccountParams{
		OrgID:          orgID,
		MoneyAccountID: accountID,
		Limit:          int32(limit),
		Offset:         int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]Reconciliation, 0, len(rows))
	for _, r := range rows {
		items = append(items, reconciliationFromRow(r))
	}
	if err := s.applyReconciliationNames(ctx, items); err != nil {
		return nil, 0, err
	}
	if err := s.applyReconciliationDiscrepancyStatuses(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func (s *PostgresStore) applyReconciliationDiscrepancyStatuses(ctx context.Context, items []Reconciliation) error {
	if len(items) == 0 || s.discrepancies == nil {
		return nil
	}
	reader, ok := s.discrepancies.(DiscrepancyStatusReader)
	if !ok {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if it.DiscrepancyID == nil || *it.DiscrepancyID == "" {
			continue
		}
		if id, err := uuid.Parse(*it.DiscrepancyID); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	statuses, err := reader.ReconciliationDiscrepancyStatuses(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if items[i].DiscrepancyID == nil || *items[i].DiscrepancyID == "" {
			continue
		}
		id, err := uuid.Parse(*items[i].DiscrepancyID)
		if err != nil {
			continue
		}
		st, found := statuses[id]
		if !found {
			continue
		}
		statusCopy := st.Status
		items[i].DiscrepancyStatus = &statusCopy
		if st.ResolutionKind != nil {
			kindCopy := *st.ResolutionKind
			items[i].DiscrepancyResolutionKind = &kindCopy
		}
	}
	return nil
}

func (s *PostgresStore) applyReconciliationNames(ctx context.Context, items []Reconciliation) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	for _, it := range items {
		subjects = append(subjects, it.ReconciledBySubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].ReconciledByName = names[items[i].ReconciledBySubject]
	}
	return nil
}

func reconciliationFromRow(r sqlcgen.ExpensesReconciliation) Reconciliation {
	return Reconciliation{
		ID:                  r.ID.String(),
		MoneyAccountID:      r.MoneyAccountID.String(),
		CountedBalanceMinor: r.CountedBalanceMinor,
		SystemBalanceMinor:  r.SystemBalanceMinor,
		DifferenceMinor:     r.DifferenceMinor,
		Reason:              optionalStringPointer(r.Reason),
		ReconciledAt:        r.ReconciledAt.UTC(),
		ReconciledBySubject: r.ReconciledBySubject,
		ResultingEntryID:    optionalUUIDPointer(r.ResultingEntryID),
		DiscrepancyID:       optionalUUIDPointer(r.DiscrepancyID),
		CreatedAt:           r.CreatedAt.UTC(),
	}
}

func (s *PostgresStore) trySelfCloseReconciliationsForEntryTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	state Entry,
	version int64,
	actor string,
) error {
	if s.discrepancies == nil {
		return nil
	}
	if state.Type != EntryTypeTransfer && state.Type != EntryTypeOpening && state.Type != EntryTypeAdjustment {
		return nil
	}
	entryID, err := uuid.Parse(state.ID)
	if err != nil {
		return nil
	}
	ref := refs.Ref{Module: "finance", Type: "entry", ID: entryID, Version: version}
	if state.AccountID != nil {
		if accID, parseErr := uuid.Parse(*state.AccountID); parseErr == nil {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, accID, state.OccurredAt.UTC(), ref, actor); err != nil {
				return err
			}
		}
	}
	if state.ToMoneyAccountID != nil {
		if accID, parseErr := uuid.Parse(*state.ToMoneyAccountID); parseErr == nil {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, accID, state.OccurredAt.UTC(), ref, actor); err != nil {
				return err
			}
		}
	}
	return nil
}

// trySelfCloseReconciliationsTx checks whether movements recorded on accountID
// at occurredAt explain any prior reconciliation difference on that account,
// closing matching open reconciliation_difference discrepancies through the port.
func (s *PostgresStore) trySelfCloseReconciliationsTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID, accountID uuid.UUID,
	occurredAt time.Time,
	closingRef refs.Ref,
	actor string,
) error {
	if s.discrepancies == nil || accountID == uuid.Nil {
		return nil
	}
	candidates, err := sqlcgen.New(tx).ListCandidateReconciliationsForSelfClose(ctx, sqlcgen.ListCandidateReconciliationsForSelfCloseParams{
		OrgID:          orgID,
		MoneyAccountID: accountID,
		ReconciledAt:   occurredAt.UTC(),
	})
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		return nil
	}
	movementsByAcc, err := listAccountsMovementsTx(ctx, tx, orgID, []uuid.UUID{accountID})
	if err != nil {
		return err
	}
	movements := movementsByAcc[accountID]
	for _, c := range candidates {
		cutoff := c.ReconciledAt.UTC()
		var upTo []AccountMovement
		for _, m := range movements {
			if m.OccurredAt.After(cutoff) {
				continue
			}
			if c.ResultingEntryID.Valid && m.ID == c.ResultingEntryID.UUID {
				continue
			}
			upTo = append(upTo, m)
		}
		if DeriveBalance(0, upTo) == c.CountedBalanceMinor {
			source := refs.Ref{Module: "finance", Type: "reconciliation", ID: c.ID, Version: 1}
			if _, err := s.discrepancies.CloseBySourceTx(ctx, tx, source, closingRef, actor, "explained by recorded entry or payment"); err != nil {
				return err
			}
		}
	}
	return nil
}
