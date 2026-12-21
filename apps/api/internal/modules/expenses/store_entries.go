package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func (s *PostgresStore) CountEntries(ctx context.Context, filter EntryListFilter) (int, error) {
	total, err := s.queries.CountEntryList(ctx, filter.countParams(tenancy.MustOrg(ctx)))
	if err != nil {
		return 0, err
	}
	return int(total), nil
}

func (s *PostgresStore) ListEntries(ctx context.Context, filter EntryListFilter) ([]Entry, error) {
	rows, err := s.queries.ListEntryList(ctx, filter.listParams(tenancy.MustOrg(ctx)))
	if err != nil {
		return nil, err
	}
	items := make([]Entry, 0, len(rows))
	today := todayTehran(time.Now())
	for _, row := range rows {
		item, err := entryFromListRow(row)
		if err != nil {
			return nil, err
		}
		deriveEntry(&item, today)
		items = append(items, item)
	}
	orgID := tenancy.MustOrg(ctx)
	for i := range items {
		if err := populateEntryDetails(ctx, s.db, orgID, &items[i]); err != nil {
			return nil, err
		}
	}
	if err := s.applyEntryNames(ctx, items); err != nil {
		return nil, err
	}
	if len(items) > 0 {
		entryIDs := make([]uuid.UUID, 0, len(items))
		for _, it := range items {
			if parsed, parseErr := uuid.Parse(it.ID); parseErr == nil {
				entryIDs = append(entryIDs, parsed)
			}
		}
		valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "entry", entryIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			vals := valsMap[items[i].ID]
			if vals == nil {
				vals = []Valuation{}
			}
			items[i].Valuations = vals
		}
	}
	return items, nil
}

func (s *PostgresStore) Entry(ctx context.Context, id string) (Entry, error) {
	entryID, err := uuid.Parse(id)
	if err != nil {
		return Entry{}, errInvalidExpenseID
	}
	orgID := tenancy.MustOrg(ctx)
	item, err := loadEntryRow(ctx, s.db, orgID, entryID)
	if err != nil {
		return Entry{}, err
	}
	deriveEntry(&item, todayTehran(time.Now()))
	if err := populateEntryDetails(ctx, s.db, orgID, &item); err != nil {
		return Entry{}, err
	}
	payments, err := loadEntryPayments(ctx, s.db, orgID, entryID)
	if err != nil {
		return Entry{}, err
	}
	item.Payments = payments
	installments, err := loadEntryInstallmentsTx(ctx, s.db, orgID, entryID, item.AmountPaidUnits, todayTehran(time.Now()))
	if err != nil {
		return Entry{}, err
	}
	item.Installments = installments
	attachments, err := loadOwnerAttachments(ctx, s.db, orgID, item.ID)
	if err != nil {
		return Entry{}, err
	}
	item.Attachments = attachments
	items := []Entry{item}
	if err := s.applyEntryNames(ctx, items); err != nil {
		return Entry{}, err
	}
	item = items[0]
	if err := s.applyEntryPaymentNames(ctx, item.Payments); err != nil {
		return Entry{}, err
	}
	if entryUUID, parseErr := uuid.Parse(item.ID); parseErr == nil {
		valsMap, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "entry", []uuid.UUID{entryUUID})
		if err != nil {
			return Entry{}, err
		}
		item.Valuations = valsMap[item.ID]
	}
	if item.Valuations == nil {
		item.Valuations = []Valuation{}
	}
	if len(item.Payments) > 0 {
		payIDs := make([]uuid.UUID, 0, len(item.Payments))
		for _, p := range item.Payments {
			if parsed, parseErr := uuid.Parse(p.ID); parseErr == nil {
				payIDs = append(payIDs, parsed)
			}
		}
		payVals, err := s.loadCurrentValuationsMap(ctx, s.db, orgID, "payment", payIDs)
		if err != nil {
			return Entry{}, err
		}
		for i := range item.Payments {
			vals := payVals[item.Payments[i].ID]
			if vals == nil {
				vals = []Valuation{}
			}
			item.Payments[i].Valuations = vals
		}
	}
	return item, nil
}

func (s *PostgresStore) InsertEntry(ctx context.Context, in EntryInsert) error {
	orgID := tenancy.MustOrg(ctx)
	var counterpartyArg any
	if in.CounterpartyPartyID != nil {
		counterpartyArg = *in.CounterpartyPartyID
		if in.ProviderID == nil {
			if p, pErr := s.Provider(ctx, *in.CounterpartyPartyID); pErr == nil && p.IsActive {
				id := *in.CounterpartyPartyID
				in.ProviderID = &id
			} else if pErr != nil && !errors.Is(pErr, ErrProviderNotFound) {
				return pErr
			}
		}
	} else if in.ProviderID != nil {
		cp, cpErr := s.counterpartyForProvider(ctx, uuid.NullUUID{UUID: *in.ProviderID, Valid: true})
		if cpErr != nil {
			return cpErr
		}
		if cp.Valid {
			counterpartyArg = cp.UUID
		}
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.insertEntryTx(ctx, tx, orgID, in, counterpartyArg); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, in.ID, nil, nil, in.UploaderSubject)
	return nil
}

// insertEntryTx writes one posted entry with its lines, attachments, payment
// and revision inside the caller's transaction. The People payslip port uses it
// to post a salary entry in the same transaction as the payslip change.
func (s *PostgresStore) insertEntryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, in EntryInsert, counterpartyArg any) error {

	if err := s.isPeriodClosed(ctx, orgID, in.OccurredAt); err != nil {
		return err
	}
	if err := s.admitExpenseTx(ctx, tx, orgID, in.FileSize); err != nil {
		return err
	}
	extras, err := encodeExpenseExtras(in.Extras)
	if err != nil {
		return err
	}
	queries := sqlcgen.New(tx)
	sourceModule, sourceType, sourceID, sourceVersion := entrySourceParams(in.Source)
	if err := queries.InsertEntryRecord(ctx, sqlcgen.InsertEntryRecordParams{
		ID:                  in.ID,
		OrgID:               orgID,
		Type:                in.Type,
		Title:               nullString(in.Title),
		CategoryID:          uuid.NullUUID{UUID: in.CategoryID, Valid: true},
		EnteredAmount:       sql.NullString{String: in.EnteredAmount, Valid: true},
		AmountMinorUnits:    sql.NullString{String: in.AmountMinorUnits, Valid: true},
		Quantity:            nullString(in.Quantity),
		QuantityUnit:        nullString(in.QuantityUnit),
		Notes:               nullString(in.Notes),
		ReferenceNo:         nullString(in.ReferenceNo),
		PurchaseAt:          sql.NullTime{Time: in.OccurredAt.UTC(), Valid: true},
		PeriodFrom:          nullTime(in.PeriodFrom),
		PeriodTo:            nullTime(in.PeriodTo),
		DueOn:               nullTime(in.DueOn),
		Extras:              extras,
		AccountID:           nullUUIDFromPtr(in.AccountID),
		ProviderID:          nullUUIDFromPtr(in.ProviderID),
		CounterpartyPartyID: counterpartyNullUUID(counterpartyArg),
		PersonPartyID:       nullUUIDFromPtr(in.PersonPartyID),
		SiteID:              nullUUIDFromPtr(in.SiteID),
		UploaderSubject:     in.UploaderSubject,
		SourceModule:        sourceModule,
		SourceType:          sourceType,
		SourceID:            sourceID,
		SourceVersion:       sourceVersion,
	}); err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	return s.finalizeEntryTx(ctx, tx, orgID, in, counterpartyArg)
}

func (s *PostgresStore) finalizeEntryTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, in EntryInsert, counterpartyArg any) error {
	queries := sqlcgen.New(tx)
	// Line ids are assigned here, before the rows exist, so the receive
	// allocations and the posted event name the same lines the store writes.
	for i := range in.Lines {
		if in.Lines[i].ID == "" {
			in.Lines[i].ID = uuid.NewString()
		}
	}
	if in.ObjectKey != nil && in.OriginalFilename != nil && in.MediaType != nil && in.FileSize != nil {
		attKind := in.AttachmentKind
		if attKind == "" {
			attKind = AttachmentKindReceipt
		}
		if _, err := s.insertAttachmentTx(ctx, tx, queries, orgID, AttachmentInsert{
			ID:               uuid.New(),
			OwnerType:        AttachmentOwnerEntry,
			OwnerID:          in.ID,
			Kind:             attKind,
			Caption:          in.AttachmentCaption,
			ObjectKey:        *in.ObjectKey,
			OriginalFilename: *in.OriginalFilename,
			MediaType:        *in.MediaType,
			SizeBytes:        *in.FileSize,
			SHA256:           in.SHA256,
			Position:         0,
			CreatedBySubject: in.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	if err := replaceExpenseLines(ctx, queries, orgID, in.ID, in.Lines); err != nil {
		return err
	}
	if err := insertReceiveAllocationsTx(ctx, tx, orgID, in.ID, in.UploaderSubject, in.Lines); err != nil {
		return err
	}
	var seller *uuid.UUID
	if id, ok := counterpartyArg.(uuid.UUID); ok {
		seller = &id
	}
	entryCategory := in.CategoryID
	entrySite := in.SiteID
	if err := insertAssetLineEventsTx(ctx, tx, orgID, in.ID, in.UploaderSubject, in.OccurredAt, "IRR",
		seller, &entryCategory, entrySite, in.AmountMinorUnits, in.Lines); err != nil {
		return err
	}
	if err := replaceEntryLevelAllocations(ctx, queries, orgID, in.ID, in.Allocations); err != nil {
		return err
	}
	if len(in.Installments) > 0 {
		if _, err := replaceEntryInstallmentsTx(ctx, queries, orgID, in.ID, in.Installments); err != nil {
			return err
		}
	}
	if in.ImmediatePayment != nil {
		if err := s.insertImmediateEntryPaymentTx(ctx, tx, orgID, in.ID, in.Type, counterpartyArg, *in.ImmediatePayment); err != nil {
			return err
		}
		if in.ImmediatePayment.ChequeID == nil {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, in.ImmediatePayment.MoneyAccountID, in.ImmediatePayment.PaidAt.UTC(), refs.Ref{
				Module: "finance", Type: "entry", ID: in.ID, Version: 1,
			}, in.UploaderSubject); err != nil {
				return err
			}
		}
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", in.ID, in.AmountMinorUnits, in.OccurredAt, 1); err != nil {
		return err
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, in.ID)
	if err != nil {
		return err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        in.ID,
		Action:          revisions.ActionCreated,
		Actor:           in.UploaderSubject,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return err
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: in.ID,
		Action:    revisions.ActionCreated,
		Revision:  1,
		Actor:     in.UploaderSubject,
		After:     created,
	}); err != nil {
		return err
	}
	return postLedgerEntryWithPaymentsTx(ctx, tx, orgID, in.ID)
}

func (s *PostgresStore) InsertTransfer(ctx context.Context, in TransferInsert) error {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := s.isPeriodClosed(ctx, orgID, in.OccurredAt); err != nil {
		return err
	}
	if err := s.admitExpenseTx(ctx, tx, orgID, nil); err != nil {
		return err
	}
	extras, err := encodeExpenseExtras(in.Extras)
	if err != nil {
		return err
	}
	if err := sqlcgen.New(tx).InsertTransferRecord(ctx, sqlcgen.InsertTransferRecordParams{
		ID:               in.ID,
		OrgID:            orgID,
		Title:            nullString(in.Title),
		Notes:            nullString(in.Notes),
		EnteredAmount:    sql.NullString{String: in.EnteredAmount, Valid: true},
		AmountMinorUnits: sql.NullString{String: in.AmountMinorUnits, Valid: true},
		PurchaseAt:       sql.NullTime{Time: in.OccurredAt.UTC(), Valid: true},
		Extras:           extras,
		AccountID:        uuid.NullUUID{UUID: in.MoneyAccountID, Valid: true},
		ToMoneyAccountID: uuid.NullUUID{UUID: in.ToMoneyAccountID, Valid: true},
		UploaderSubject:  in.UploaderSubject,
	}); err != nil {
		return err
	}
	if err := s.finalizeTransferTx(ctx, tx, orgID, in); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) finalizeTransferTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, in TransferInsert) error {
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", in.ID, in.AmountMinorUnits, in.OccurredAt, 1); err != nil {
		return err
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, in.ID)
	if err != nil {
		return err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        in.ID,
		Action:          revisions.ActionCreated,
		Actor:           in.UploaderSubject,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return err
	}
	if err := s.repostTx(ctx, tx, LedgerRepostEvent{
		OrgID:     orgID,
		ExpenseID: in.ID,
		Action:    revisions.ActionCreated,
		Revision:  1,
		Actor:     in.UploaderSubject,
		After:     created,
	}); err != nil {
		return err
	}
	transferRef := refs.Ref{Module: "finance", Type: "entry", ID: in.ID, Version: 1}
	if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, in.MoneyAccountID, in.OccurredAt.UTC(), transferRef, in.UploaderSubject); err != nil {
		return err
	}
	if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, in.ToMoneyAccountID, in.OccurredAt.UTC(), transferRef, in.UploaderSubject); err != nil {
		return err
	}
	if err := postLedgerEntryTx(ctx, tx, orgID, in.ID); err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) UpdateEntry(ctx context.Context, update EntryUpdate) error {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	locked, err := expenseRecorder.Lock(ctx, tx, orgID, update.ID, &update.ExpectedVersion)
	if err != nil {
		return mapRecorderError(err)
	}
	paidMinor, err := sqlcgen.New(tx).SumEntryAllocatedMinor(ctx, sqlcgen.SumEntryAllocatedMinorParams{
		OrgID:   orgID,
		EntryID: update.ID,
	})
	if err != nil {
		return err
	}
	if err := checkTotalCoversPaid(update.AmountMinorUnits, paidMinor); err != nil {
		return err
	}
	beforeState, err := loadEntryStateTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return err
	}
	journalPrev, err := loadLedgerBefore(ctx, tx, orgID, update.ID)
	if err != nil {
		return err
	}
	if err := s.isPeriodClosed(ctx, orgID, beforeState.OccurredAt); err != nil {
		return err
	}
	if !update.OccurredAt.Equal(beforeState.OccurredAt) {
		if err := s.isPeriodClosed(ctx, orgID, update.OccurredAt); err != nil {
			return err
		}
	}
	before, err := snapshotOfEntry(beforeState).asMap()
	if err != nil {
		return err
	}
	params, err := entryUpdateFields(orgID, update)
	if err != nil {
		return err
	}
	if err := sqlcgen.New(tx).UpdateEntryFields(ctx, params); err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	queries := sqlcgen.New(tx)
	var droppedLines []uuid.UUID
	if update.SetLines {
		linked, err := receiveLinkedTx(ctx, tx, orgID, update.ID)
		if err != nil {
			return err
		}
		if linked {
			return ErrExpenseReceiveLinked
		}
		droppedLines, err = replaceExpenseLinesTracked(ctx, queries, orgID, update.ID, update.Lines)
		if err != nil {
			return err
		}
	}
	if update.SetAllocations {
		if err := replaceEntryLevelAllocations(ctx, queries, orgID, update.ID, update.Allocations); err != nil {
			return err
		}
	}
	if update.SetInstallments {
		if _, err := replaceEntryInstallmentsTx(ctx, queries, orgID, update.ID, update.Installments); err != nil {
			return err
		}
	}
	after, err := expenseSnapshotTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return err
	}
	var revDetails map[string]any
	amountChanged := !minorUnitsEqual(beforeState.AmountMinorUnits, update.AmountMinorUnits)
	occurredAtChanged := !beforeState.OccurredAt.Equal(update.OccurredAt)
	if amountChanged || occurredAtChanged {
		beforeVals, afterVals, valErr := s.supersedeAndSnapshotEntryValuationsTx(ctx, tx, orgID, update.ID, update.AmountMinorUnits, update.OccurredAt, locked.Version+1)
		if valErr != nil {
			return valErr
		}
		revDetails = map[string]any{
			"valuations_before": valuationRevisionDetails(beforeVals),
			"valuations_after":  valuationRevisionDetails(afterVals),
		}
	}
	result, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        update.ID,
		ExpectedVersion: &update.ExpectedVersion,
		Action:          revisions.ActionUpdated,
		Actor:           update.Actor,
		Details:         revDetails,
		Before:          before,
		After:           after,
	})
	if err != nil {
		return mapRecorderError(err)
	}
	if result.Changed {
		if err := resyncLedgerEntryTx(ctx, tx, orgID, update.ID, journalPrev, time.Now().UTC()); err != nil {
			return err
		}
		if err := s.repostTx(ctx, tx, LedgerRepostEvent{
			OrgID:     orgID,
			ExpenseID: update.ID,
			Action:    revisions.ActionUpdated,
			Revision:  result.Version,
			Actor:     update.Actor,
			Before:    before,
			After:     after,
		}); err != nil {
			return err
		}
		if err := s.trySelfCloseReconciliationsForEntryTx(ctx, tx, orgID, beforeState, int64(result.Version), update.Actor); err != nil {
			return err
		}
		if afterState, loadErr := loadEntryStateTx(ctx, tx, orgID, update.ID); loadErr == nil {
			if err := s.trySelfCloseReconciliationsForEntryTx(ctx, tx, orgID, afterState, int64(result.Version), update.Actor); err != nil {
				return err
			}
		} else {
			return loadErr
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// A changed unit price moves the price variance of a bill line (Money doc §15.1).
	s.ReconcileBillLinesAfterCommit(ctx, orgID, update.ID, nil, nil, update.Actor)
	s.dismissRemovedBillLinesAfterCommit(ctx, orgID, droppedLines, update.Actor)
	return nil
}

// entryUpdateFields maps an entry edit onto the UpdateEntryFields parameters. A
// set flag false keeps the stored value; a set flag with a nil value clears it.
// A category is written only for a non-transfer edit that sends one.
func entryUpdateFields(orgID uuid.UUID, update EntryUpdate) (sqlcgen.UpdateEntryFieldsParams, error) {
	params := sqlcgen.UpdateEntryFieldsParams{
		OrgID:               orgID,
		ID:                  update.ID,
		Title:               nullString(update.Title),
		EnteredAmount:       update.EnteredAmount,
		AmountMinorUnits:    update.AmountMinorUnits,
		Quantity:            nullString(update.Quantity),
		QuantityUnit:        nullString(update.QuantityUnit),
		Notes:               nullString(update.Notes),
		SetReferenceNo:      update.SetReferenceNo,
		ReferenceNo:         nullString(update.ReferenceNo),
		PurchaseAt:          update.OccurredAt.UTC(),
		SetPeriodFrom:       update.SetPeriodFrom,
		PeriodFrom:          nullTime(update.PeriodFrom),
		SetPeriodTo:         update.SetPeriodTo,
		PeriodTo:            nullTime(update.PeriodTo),
		SetDueOn:            update.SetDueOn,
		DueOn:               nullTime(update.DueOn),
		SetAccount:          update.SetAccount,
		AccountID:           nullUUIDFromPtr(update.AccountID),
		SetToAccount:        update.SetToAccount,
		ToMoneyAccountID:    nullUUIDFromPtr(update.ToMoneyAccountID),
		SetProviderID:       update.SetProviderID,
		ProviderID:          nullUUIDFromPtr(update.ProviderID),
		SetCounterparty:     update.SetCounterparty,
		CounterpartyPartyID: nullUUIDFromPtr(update.CounterpartyPartyID),
		SetPerson:           update.SetPerson,
		PersonPartyID:       nullUUIDFromPtr(update.PersonPartyID),
		SetSiteID:           update.SetSiteID,
		SiteID:              nullUUIDFromPtr(update.SiteID),
		SetExtras:           update.SetExtras,
	}
	if !update.IsTransfer && update.CategoryID != nil {
		params.SetCategory = true
		params.CategoryID = uuid.NullUUID{UUID: *update.CategoryID, Valid: true}
	}
	if update.SetExtras {
		extras, err := encodeExpenseExtras(update.Extras)
		if err != nil {
			return params, err
		}
		params.Extras = extras
	}
	return params, nil
}

func (s *PostgresStore) VoidEntry(ctx context.Context, input VoidExpenseInput) error {
	return s.voidRecord(ctx, input, false)
}

func (s *PostgresStore) ListAccountMovements(ctx context.Context, accountID uuid.UUID) (int64, []AccountMovement, error) {
	orgID := tenancy.MustOrg(ctx)
	exists, err := s.queries.MoneyAccountExists(ctx, sqlcgen.MoneyAccountExistsParams{OrgID: orgID, ID: accountID})
	if err != nil {
		return 0, nil, err
	}
	if !exists {
		return 0, nil, ErrMoneyAccountNotFound
	}
	byID, err := s.ListAccountsMovements(ctx, []uuid.UUID{accountID})
	if err != nil {
		return 0, nil, err
	}
	return 0, byID[accountID], nil
}

// ListAccountsMovements batch-loads non-voided posted entry and payment movements
// affecting any of accountIDs within the organization.
// ListAccountsMovements returns every movement. Balances, reconciliations, cheque
// reminders and offboarding need the true totals; rows are masked at the serializer.
func (s *PostgresStore) ListAccountsMovements(ctx context.Context, accountIDs []uuid.UUID) (map[uuid.UUID][]AccountMovement, error) {
	return listAccountsMovementsTx(ctx, s.db, tenancy.MustOrg(ctx), accountIDs)
}

func listAccountsMovementsTx(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, accountIDs []uuid.UUID) (map[uuid.UUID][]AccountMovement, error) {
	result := make(map[uuid.UUID][]AccountMovement, len(accountIDs))
	if len(accountIDs) == 0 {
		return result, nil
	}
	csvIDs := make([]string, 0, len(accountIDs))
	wanted := make(map[uuid.UUID]struct{}, len(accountIDs))
	for _, id := range accountIDs {
		wanted[id] = struct{}{}
		csvIDs = append(csvIDs, id.String())
	}
	rows, err := sqlcgen.New(db).ListAccountsMovements(ctx, sqlcgen.ListAccountsMovementsParams{
		OrgID:         orgID,
		AccountIdsCsv: strings.Join(csvIDs, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		var occurredAt time.Time
		if row.OccurredAt.Valid {
			occurredAt = row.OccurredAt.Time.UTC()
		}
		var entryIDPtr *uuid.UUID
		if row.RefEntryID != uuid.Nil {
			v := row.RefEntryID
			entryIDPtr = &v
		}
		titlePtr := optionalTrim(row.Title)
		switch row.Source {
		case "payment":
			if !row.AccountID.Valid {
				continue
			}
			kind := MovementActivePayment
			if row.Type == EntryTypeIn {
				kind = MovementIn
			}
			payID := row.ID
			result[row.AccountID.UUID] = append(result[row.AccountID.UUID], AccountMovement{
				ID:              row.ID,
				Kind:            kind,
				AmountMinor:     row.AmountMinor,
				OccurredAt:      occurredAt,
				EntryID:         entryIDPtr,
				PaymentID:       &payID,
				SiteID:          nullUUIDPtr(row.SiteID),
				Title:           titlePtr,
				UnclearedCheque: row.UnclearedCheque,
			})
		case "entry":
			fromSite := nullUUIDPtr(row.FromAccountSiteID)
			toSite := nullUUIDPtr(row.ToAccountSiteID)
			entrySite := nullUUIDPtr(row.SiteID)
			switch row.Type {
			case EntryTypeTransfer:
				if row.AccountID.Valid {
					if _, ok := wanted[row.AccountID.UUID]; ok {
						result[row.AccountID.UUID] = append(result[row.AccountID.UUID], AccountMovement{
							ID:                row.ID,
							Kind:              MovementOutgoingTransfer,
							AmountMinor:       row.AmountMinor,
							OccurredAt:        occurredAt,
							EntryID:           entryIDPtr,
							SiteID:            entrySite,
							FromAccountSiteID: fromSite,
							ToAccountSiteID:   toSite,
							Title:             titlePtr,
						})
					}
				}
				if row.ToMoneyAccountID.Valid {
					if _, ok := wanted[row.ToMoneyAccountID.UUID]; ok {
						result[row.ToMoneyAccountID.UUID] = append(result[row.ToMoneyAccountID.UUID], AccountMovement{
							ID:                row.ID,
							Kind:              MovementIncomingTransfer,
							AmountMinor:       row.AmountMinor,
							OccurredAt:        occurredAt,
							EntryID:           entryIDPtr,
							SiteID:            entrySite,
							FromAccountSiteID: fromSite,
							ToAccountSiteID:   toSite,
							Title:             titlePtr,
						})
					}
				}
			case EntryTypeOpening:
				if row.AccountID.Valid {
					result[row.AccountID.UUID] = append(result[row.AccountID.UUID], AccountMovement{
						ID:                row.ID,
						Kind:              MovementOpening,
						AmountMinor:       row.AmountMinor,
						OccurredAt:        occurredAt,
						EntryID:           entryIDPtr,
						SiteID:            entrySite,
						FromAccountSiteID: fromSite,
						Title:             titlePtr,
					})
				}
			case EntryTypeAdjustment:
				if row.AccountID.Valid {
					result[row.AccountID.UUID] = append(result[row.AccountID.UUID], AccountMovement{
						ID:                row.ID,
						Kind:              MovementAdjustment,
						AmountMinor:       row.AmountMinor,
						OccurredAt:        occurredAt,
						EntryID:           entryIDPtr,
						SiteID:            entrySite,
						FromAccountSiteID: fromSite,
						Title:             titlePtr,
					})
				}
			}
		}
	}
	return result, nil
}

// ListCurrentAccountMovements loads Term A (personal money account movements)
// and Term B (owner/financing allocated payment movements) scoped by sites.
func (s *PostgresStore) ListCurrentAccountMovements(ctx context.Context, partyID *uuid.UUID, sites SiteScopeFilter) (map[uuid.UUID][]CurrentAccountRawMovement, error) {
	orgID := tenancy.MustOrg(ctx)
	var partyParam uuid.NullUUID
	if partyID != nil {
		partyParam = uuid.NullUUID{UUID: *partyID, Valid: true}
	}

	allowedSites := make(map[uuid.UUID]struct{}, len(sites.SiteIDs))
	if sites.Restrict {
		for _, id := range sites.SiteIDs {
			allowedSites[id] = struct{}{}
		}
	}
	siteAllowed := func(siteID *uuid.UUID) bool {
		if !sites.Restrict {
			return true
		}
		if siteID == nil {
			return false
		}
		_, ok := allowedSites[*siteID]
		return ok
	}

	out := make(map[uuid.UUID][]CurrentAccountRawMovement)

	// Term A: personal money accounts held by party (reuses ListAccountsMovements).
	personalAccounts, err := s.queries.ListPersonalMoneyAccounts(ctx, sqlcgen.ListPersonalMoneyAccountsParams{
		OrgID:   orgID,
		PartyID: partyParam,
	})
	if err != nil {
		return nil, err
	}
	if len(personalAccounts) > 0 {
		accountIDs := make([]uuid.UUID, 0, len(personalAccounts))
		holderByAccount := make(map[uuid.UUID]uuid.UUID, len(personalAccounts))
		for _, acc := range personalAccounts {
			if !acc.HolderPartyID.Valid {
				continue
			}
			accountIDs = append(accountIDs, acc.ID)
			holderByAccount[acc.ID] = acc.HolderPartyID.UUID
		}
		movementsByAcc, err := s.ListAccountsMovements(ctx, accountIDs)
		if err != nil {
			return nil, err
		}
		for accID, movements := range movementsByAcc {
			holderID := holderByAccount[accID]
			for _, m := range movements {
				raw, ok := mapTermAAccountMovement(accID, m)
				if !ok || !siteAllowed(raw.SiteID) {
					continue
				}
				out[holderID] = append(out[holderID], raw)
			}
		}
	}

	// Term B: non-voided payment allocations on posted owner/financing entries,
	// excluding payments from the same party's personal account.
	entryMovements, err := s.queries.ListCurrentAccountEntryMovements(ctx, sqlcgen.ListCurrentAccountEntryMovementsParams{
		OrgID:   orgID,
		PartyID: partyParam,
	})
	if err != nil {
		return nil, err
	}
	for _, row := range entryMovements {
		siteID := nullUUIDPtr(row.SiteID)
		if !siteAllowed(siteID) {
			continue
		}
		kind := MovementOwnerOrFinancingOut
		if row.EntryType == EntryTypeIn {
			kind = MovementOwnerOrFinancingIn
		}
		eID := row.EntryID
		pID := row.PaymentID
		out[row.PartyID] = append(out[row.PartyID], CurrentAccountRawMovement{
			SortID:         row.AllocationID,
			OccurredAt:     row.OccurredAt.UTC(),
			Kind:           kind,
			AmountMinor:    row.AmountMinor,
			EntryID:        &eID,
			PaymentID:      &pID,
			MoneyAccountID: nullUUIDPtr(row.MoneyAccountID),
			SiteID:         siteID,
			Title:          optionalTrim(row.Title),
		})
	}

	// Entry access is loaded once for every row that names an entry, so Term A
	// rows (entry, opening and adjustment) follow the entry's own site, not the
	// account's site, when their titles are restricted.
	if err := s.attachCurrentAccountEntryAccess(ctx, orgID, out); err != nil {
		return nil, err
	}

	if payrollRowsHidden(ctx) {
		return s.hideCurrentAccountPayroll(ctx, orgID, out)
	}
	return out, nil
}

// attachCurrentAccountEntryAccess loads the site and uploader of every entry named
// by a current-account movement and sets Entry on those movements.
func (s *PostgresStore) attachCurrentAccountEntryAccess(ctx context.Context, orgID uuid.UUID, byParty map[uuid.UUID][]CurrentAccountRawMovement) error {
	seen := make(map[uuid.UUID]struct{})
	entryIDs := make([]uuid.UUID, 0)
	for _, movements := range byParty {
		for _, m := range movements {
			if m.EntryID == nil {
				continue
			}
			if _, ok := seen[*m.EntryID]; ok {
				continue
			}
			seen[*m.EntryID] = struct{}{}
			entryIDs = append(entryIDs, *m.EntryID)
		}
	}
	refs, err := s.allocatedEntryAccess(ctx, orgID, entryIDs)
	if err != nil {
		return err
	}
	attachEntryRefs(byParty, refs)
	return nil
}

// allocatedEntryAccess loads the site and uploader of each entry that a payment
// allocation names, so the handler can apply the entry read rule to its title.
func (s *PostgresStore) allocatedEntryAccess(ctx context.Context, orgID uuid.UUID, entryIDs []uuid.UUID) (map[uuid.UUID]allocatedEntryRef, error) {
	out := make(map[uuid.UUID]allocatedEntryRef, len(entryIDs))
	if len(entryIDs) == 0 {
		return out, nil
	}
	csvIDs := make([]string, 0, len(entryIDs))
	for _, id := range entryIDs {
		csvIDs = append(csvIDs, id.String())
	}
	rows, err := s.queries.ListEntryAccessByIDs(ctx, sqlcgen.ListEntryAccessByIDsParams{
		OrgID:       orgID,
		EntryIdsCsv: strings.Join(csvIDs, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = allocatedEntryRef{SiteID: nullUUIDPtr(row.SiteID), OwnerSubject: row.UploaderSubject}
	}
	return out, nil
}

func nullUUIDPtr(v uuid.NullUUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	u := v.UUID
	return &u
}

// counterpartyNullUUID maps the counterparty argument (nil or uuid.UUID) to a nullable UUID.
func counterpartyNullUUID(arg any) uuid.NullUUID {
	if id, ok := arg.(uuid.UUID); ok {
		return uuid.NullUUID{UUID: id, Valid: true}
	}
	return uuid.NullUUID{}
}

func loadEntryStateTx(ctx context.Context, tx *sql.Tx, orgID, entryID uuid.UUID) (Entry, error) {
	item, err := loadEntryRow(ctx, tx, orgID, entryID)
	if err != nil {
		return Entry{}, err
	}
	if err := populateEntryDetails(ctx, tx, orgID, &item); err != nil {
		return Entry{}, err
	}
	return item, nil
}

// loadEntryRow reads one posted or voided entry row without its lines,
// payments, attachments or valuations.
func loadEntryRow(ctx context.Context, db sqlcgen.DBTX, orgID, entryID uuid.UUID) (Entry, error) {
	row, err := sqlcgen.New(db).GetEntry(ctx, sqlcgen.GetEntryParams{OrgID: orgID, EntryID: entryID})
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, ErrExpenseNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	return entryFromGetRow(row)
}

// entryFromGetRow maps the static GetEntry row to an Entry. Column nullability
// follows the sqlc types; the derived fields match entryFromListRow for the same row.
func entryFromGetRow(row sqlcgen.GetEntryRow) (Entry, error) {
	extras, err := decodeExpenseExtras(row.Extras)
	if err != nil {
		return Entry{}, err
	}
	item := Entry{
		ID:                         row.ID.String(),
		Type:                       row.Type,
		AdjustmentDirection:        nullStrPtr(row.AdjustmentDirection),
		Title:                      nullStrPtr(row.Title),
		CategoryID:                 uuidStringPtr(row.CategoryID),
		CategoryNameFA:             nullStrPtr(row.NameFa),
		CategoryNameEN:             nullStrPtr(row.NameEn),
		CurrencyCode:               row.CurrencyCode,
		DenominationCode:           row.DenominationCode,
		EnteredAmount:              row.EnteredAmount.String,
		AmountMinorUnits:           row.AmountMinorUnits.String,
		Quantity:                   nullStrPtr(row.Quantity),
		QuantityUnit:               nullStrPtr(row.QuantityUnit),
		Notes:                      nullStrPtr(row.Notes),
		ReferenceNo:                nullStrPtr(row.ReferenceNo),
		OccurredAt:                 row.PurchaseAt.Time,
		PeriodFrom:                 dateStringPtr(row.PeriodFrom),
		PeriodTo:                   dateStringPtr(row.PeriodTo),
		DueOn:                      dateStringPtr(row.DueOn),
		AmountPaidUnits:            row.AmountPaidMinorUnits,
		Extras:                     extras,
		AccountID:                  uuidStringPtr(row.AccountID),
		AccountName:                moneyAccountLabel(row.AccountLabel, row.AccountHolderName, row.AccountBankName),
		ToMoneyAccountID:           uuidStringPtr(row.ToMoneyAccountID),
		ToMoneyAccountName:         moneyAccountLabel(row.ToAccountLabel, row.ToAccountHolderName, row.ToAccountBankName),
		ProviderID:                 uuidStringPtr(row.ProviderID),
		ProviderName:               nullStrPtr(row.ProviderName),
		CounterpartyPartyID:        uuidStringPtr(row.CounterpartyPartyID),
		PersonPartyID:              uuidStringPtr(row.PersonPartyID),
		Version:                    int(row.Version),
		RecordStatus:               row.RecordStatus,
		SiteID:                     uuidStringPtr(row.SiteID),
		SourceModule:               nullStrPtr(row.SourceModule),
		SourceType:                 nullStrPtr(row.SourceType),
		SourceID:                   uuidStringPtr(row.SourceID),
		UploaderSubject:            row.UploaderSubject,
		OriginalFilename:           nullStrPtr(row.FirstFilename),
		MediaType:                  nullStrPtr(row.FirstMediaType),
		CreatedAt:                  row.CreatedAt,
		VoidedBySubject:            nullStrPtr(row.VoidedBySubject),
		VoidReason:                 nullStrPtr(row.VoidReason),
		AttachmentCount:            int(row.AttachmentCount),
		HasReceipt:                 row.HasReceipt,
		PayableReductionMinorUnits: strconv.FormatInt(row.PayableReductionMinorUnits, 10),
		fromAccountSiteID:          uuidStringPtr(row.FromAccountSiteID),
		toAccountSiteID:            uuidStringPtr(row.ToAccountSiteID),
	}
	if row.SourceVersion.Valid {
		v := strconv.Itoa(int(row.SourceVersion.Int32))
		item.SourceVersion = &v
	}
	if row.FirstSizeBytes.Valid {
		size := row.FirstSizeBytes.Int64
		item.FileSize = &size
	}
	if row.VoidedAt.Valid {
		voidedAt := row.VoidedAt.Time.UTC()
		item.VoidedAt = &voidedAt
	}
	if row.Nature.Valid {
		nature := CategoryNature(row.Nature.String)
		item.Nature = &nature
	}
	return item, nil
}

// moneyAccountLabel is the display label of a money account: the trimmed label, or the
// holder and bank joined when both are set and the label is empty.
func moneyAccountLabel(label, holder, bank sql.NullString) *string {
	if label.Valid {
		if trimmed := strings.Trim(label.String, " "); trimmed != "" {
			return &trimmed
		}
	}
	if holder.Valid && bank.Valid && strings.Trim(holder.String, " ") != "" && strings.Trim(bank.String, " ") != "" {
		name := holder.String + " — " + bank.String
		return &name
	}
	return nil
}

func uuidStringPtr(v uuid.NullUUID) *string {
	if !v.Valid {
		return nil
	}
	s := v.UUID.String()
	return &s
}

// dateStringPtr renders a date column as YYYY-MM-DD, the form the entry
// JSON has always used.
func dateStringPtr(v sql.NullTime) *string {
	if !v.Valid {
		return nil
	}
	s := v.Time.Format(time.DateOnly)
	return &s
}

func populateEntryDetails(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, item *Entry) error {
	lines, err := loadExpenseLines(ctx, db, item.ID)
	if err != nil {
		return err
	}
	item.Lines = lines
	if entryUUID, err := uuid.Parse(item.ID); err == nil {
		byLine, err := loadReceiveAllocations(ctx, db, orgID, entryUUID)
		if err != nil {
			return err
		}
		for i := range item.Lines {
			item.Lines[i].ReceiveAllocations = byLine[item.Lines[i].ID]
		}
	}
	entryUUID, err := uuid.Parse(item.ID)
	if err != nil {
		return err
	}
	rows, err := sqlcgen.New(db).ListEntryAllocations(ctx, sqlcgen.ListEntryAllocationsParams{
		OrgID:   orgID,
		EntryID: entryUUID,
	})
	if err != nil {
		return err
	}
	var entryAllocs []EntryAllocation
	for _, a := range rows {
		if a.LineID.Valid {
			continue
		}
		entryAllocs = append(entryAllocs, EntryAllocation{
			ID:          a.ID.String(),
			SiteID:      a.SiteID.String(),
			BasisPoints: int(a.BasisPoints),
		})
	}
	item.Allocations = entryAllocs
	return nil
}

func replaceEntryLevelAllocations(ctx context.Context, queries *sqlcgen.Queries, orgID, entryID uuid.UUID, allocs []EntryAllocation) error {
	if err := queries.DeleteEntryLevelAllocations(ctx, sqlcgen.DeleteEntryLevelAllocationsParams{
		OrgID: orgID, EntryID: entryID,
	}); err != nil {
		return err
	}
	for _, alloc := range allocs {
		siteID, err := uuid.Parse(strings.TrimSpace(alloc.SiteID))
		if err != nil {
			return fmt.Errorf("allocation site_id must be a UUID: %w", err)
		}
		allocID := uuid.New()
		if strings.TrimSpace(alloc.ID) != "" {
			if parsed, parseErr := uuid.Parse(alloc.ID); parseErr == nil {
				allocID = parsed
			}
		}
		if err := queries.InsertEntryAllocation(ctx, sqlcgen.InsertEntryAllocationParams{
			ID: allocID, OrgID: orgID, EntryID: entryID,
			LineID: uuid.NullUUID{}, SiteID: siteID, BasisPoints: int32(alloc.BasisPoints),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *PostgresStore) applyEntryNames(ctx context.Context, items []Entry) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	partyIDs := make([]uuid.UUID, 0, len(items)*2)
	for _, item := range items {
		subjects = append(subjects, item.UploaderSubject)
		if item.CounterpartyPartyID != nil {
			if id, err := uuid.Parse(*item.CounterpartyPartyID); err == nil {
				partyIDs = append(partyIDs, id)
			}
		}
		if item.PersonPartyID != nil {
			if id, err := uuid.Parse(*item.PersonPartyID); err == nil {
				partyIDs = append(partyIDs, id)
			}
		}
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	partyNames := map[uuid.UUID]string{}
	if s.partyReader != nil && len(partyIDs) > 0 {
		partyNames, err = s.partyReader.PartyNames(ctx, partyIDs)
		if err != nil {
			return err
		}
	}
	for i := range items {
		items[i].UploaderName = names[items[i].UploaderSubject]
		items[i].RecordedBySubject = items[i].UploaderSubject
		items[i].RecordedByName = items[i].UploaderName
		if items[i].CounterpartyPartyID != nil {
			if id, err := uuid.Parse(*items[i].CounterpartyPartyID); err == nil {
				if name, ok := partyNames[id]; ok {
					items[i].CounterpartyName = &name
				}
			}
		}
		if items[i].CounterpartyName == nil && items[i].ProviderName != nil {
			cpName := *items[i].ProviderName
			items[i].CounterpartyName = &cpName
		}
		if items[i].PersonPartyID != nil {
			if id, err := uuid.Parse(*items[i].PersonPartyID); err == nil {
				if name, ok := partyNames[id]; ok {
					items[i].PersonName = &name
				}
			}
		}
	}
	return nil
}

func deriveEntry(item *Entry, today string) {
	item.CurrencyLabel = "Rial"
	item.OccurredAt = item.OccurredAt.UTC()
	item.PurchaseAt = item.OccurredAt
	item.RecordedAt = item.CreatedAt.UTC()
	item.CreatedAt = item.RecordedAt
	item.Status = item.RecordStatus
	item.MoneyAccountID = item.AccountID
	item.MoneyAccountName = item.AccountName
	item.RecordedBySubject = item.UploaderSubject

	tmp := Expense{
		AmountMinorUnits:           item.AmountMinorUnits,
		PaidMinorUnits:             item.AmountPaidUnits,
		DueOn:                      item.DueOn,
		PayableReductionMinorUnits: item.PayableReductionMinorUnits,
	}
	deriveExpenseForDay(&tmp, today)
	item.AmountPaidUnits = tmp.PaidMinorUnits
	item.AmountRemainingUnits = tmp.RemainingMinorUnits
	item.PaymentStatus = tmp.Status
}

func nullStrPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func (s *PostgresStore) insertImmediateEntryPaymentTx(
	ctx context.Context,
	tx *sql.Tx,
	orgID uuid.UUID,
	entryID uuid.UUID,
	direction string,
	counterpartyArg any,
	in ImmediateEntryPaymentInput,
) error {
	if err := s.isPeriodClosed(ctx, orgID, in.PaidAt); err != nil {
		return err
	}
	if in.ChequeID != nil && in.Method != PaymentMethodCheque {
		return ErrChequePaymentRequiresChequeMethod
	}
	effectiveAccountID := in.MoneyAccountID
	effectiveSiteID := in.SiteID
	if in.ChequeID != nil {
		amountMinor, parseErr := strconv.ParseInt(strings.TrimSpace(in.AmountMinorUnits), 10, 64)
		if parseErr != nil || amountMinor <= 0 {
			return errPaymentAmount
		}
		accPtr, chequeSiteID, _, chErr := validateAndLockChequeForPaymentTx(
			ctx, sqlcgen.New(tx), orgID, *in.ChequeID, direction, &in.MoneyAccountID, amountMinor,
		)
		if chErr != nil {
			return chErr
		}
		if accPtr != nil {
			effectiveAccountID = *accPtr
		}
		if effectiveSiteID == nil && chequeSiteID != nil {
			effectiveSiteID = chequeSiteID
		}
	}
	paymentID := in.ID
	if paymentID == uuid.Nil {
		paymentID = uuid.New()
	}
	idemKey := strings.TrimSpace(in.IdempotencyKey)
	if idemKey == "" {
		idemKey = paymentID.String()
	}
	reqHash := strings.TrimSpace(in.RequestHash)
	if reqHash == "" {
		reqHash = financePaymentRequestHashWithCheque(direction, effectiveAccountID.String(), in.AmountMinorUnits, in.Method, "", "", entryID.String()+":"+in.AmountMinorUnits, derefUUIDString(in.ChequeID))
	}
	queries := sqlcgen.New(tx)
	err := queries.InsertEntryPayment(ctx, sqlcgen.InsertEntryPaymentParams{
		ID:                  paymentID,
		OrgID:               orgID,
		Direction:           direction,
		MoneyAccountID:      uuid.NullUUID{UUID: effectiveAccountID, Valid: true},
		ChequeID:            nullUUIDFromPtr(in.ChequeID),
		CounterpartyPartyID: counterpartyNullUUID(counterpartyArg),
		SiteID:              nullUUIDFromPtr(effectiveSiteID),
		EnteredAmount:       in.EnteredAmount,
		AmountMinorUnits:    in.AmountMinorUnits,
		PaidAt:              in.PaidAt.UTC(),
		Method:              in.Method,
		Reference:           nullString(in.Reference),
		Note:                nullString(in.Note),
		RecordedBySubject:   in.ActorSubject,
		IdempotencyKey:      nullString(&idemKey),
		RequestHash:         nullString(&reqHash),
	})
	if err != nil {
		if isChequePaymentUniqueViolation(err) {
			return ErrChequeAlreadyLinkedToPayment
		}
		if isUniqueViolation(err) {
			return ErrIdempotencyKeyConflict
		}
		return err
	}
	if err := queries.InsertEntryPaymentAllocation(ctx, sqlcgen.InsertEntryPaymentAllocationParams{
		ID:                uuid.New(),
		OrgID:             orgID,
		PaymentID:         paymentID,
		EntryID:           entryID,
		AmountMinorUnits:  in.AmountMinorUnits,
		RecordedBySubject: in.ActorSubject,
	}); err != nil {
		return err
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "payment", paymentID, in.AmountMinorUnits, in.PaidAt.UTC(), 1); err != nil {
		return err
	}
	evPayment := Payment{
		ID:                paymentID.String(),
		ExpenseID:         entryID.String(),
		EnteredAmount:     in.EnteredAmount,
		AmountMinorUnits:  in.AmountMinorUnits,
		PaidAt:            in.PaidAt.UTC(),
		Method:            in.Method,
		Reference:         in.Reference,
		RecordedBySubject: in.ActorSubject,
	}
	return emitPaymentCreatedOutboxTx(ctx, tx, orgID, evPayment)
}

func emitPaymentCreatedOutboxTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, p Payment) error {
	created, err := paymentCreatedEvent(orgID, p)
	if err != nil {
		return err
	}
	succeeded, err := paymentSucceededEvent(orgID, p)
	if err != nil {
		return err
	}
	if err := outbox.Insert(ctx, tx, PaymentCreatedSubject, created); err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, PaymentSucceededSubject, succeeded)
}

func loadEntryPayments(ctx context.Context, db sqlcgen.DBTX, orgID, entryID uuid.UUID) ([]EntryPayment, error) {
	rows, err := sqlcgen.New(db).ListEntryPayments(ctx, sqlcgen.ListEntryPaymentsParams{OrgID: orgID, EntryID: entryID})
	if err != nil {
		return nil, err
	}
	var items []EntryPayment
	paymentIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		items = append(items, entryPaymentFromRow(row))
		paymentIDs = append(paymentIDs, row.ID)
	}
	if len(paymentIDs) > 0 {
		attsMap, err := loadAttachmentsMapByOwnerType(ctx, db, orgID, AttachmentOwnerPayment, paymentIDs)
		if err != nil {
			return nil, err
		}
		for i := range items {
			if atts := attsMap[items[i].ID]; len(atts) > 0 {
				items[i].Attachments = atts
			}
		}
	}
	return items, nil
}

func entryPaymentFromRow(row sqlcgen.ListEntryPaymentsRow) EntryPayment {
	p := EntryPayment{
		ID:                     row.ID.String(),
		MoneyAccountID:         uuidStringPtr(row.MoneyAccountID),
		MoneyAccountLabel:      moneyAccountLabel(row.MoneyAccountLabel, row.MoneyAccountHolderName, row.MoneyAccountBankName),
		ChequeID:               uuidStringPtr(row.ChequeID),
		Direction:              row.Direction,
		AllocatedMinorUnits:    row.AllocatedMinorUnits,
		PaymentTotalMinorUnits: row.PaymentTotalMinorUnits,
		EnteredAmount:          row.EnteredAmount,
		PaidAt:                 row.PaidAt.UTC(),
		RecordedAt:             row.RecordedAt.UTC(),
		Method:                 row.Method,
		Reference:              nullStrPtr(row.Reference),
		Note:                   nullStrPtr(row.Note),
		RecordedBySubject:      row.RecordedBySubject,
		VoidedBySubject:        nullStrPtr(row.VoidedBySubject),
		VoidReason:             nullStrPtr(row.VoidReason),
		siteID:                 uuidStringPtr(row.SiteID),
	}
	if row.VoidedAt.Valid {
		voidedAt := row.VoidedAt.Time.UTC()
		p.VoidedAt = &voidedAt
	}
	return p
}

func (s *PostgresStore) applyEntryPaymentNames(ctx context.Context, items []EntryPayment) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	for _, p := range items {
		subjects = append(subjects, p.RecordedBySubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].RecordedByName = names[items[i].RecordedBySubject]
	}
	return nil
}
