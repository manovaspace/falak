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

const entryReferenceJoins = ` LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` +
	` LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id` +
	` LEFT JOIN expenses.accounts pta ON pta.org_id=r.org_id AND pta.id=r.to_money_account_id` +
	` LEFT JOIN expenses.providers rc ON rc.org_id=r.org_id AND rc.id=r.provider_id`

const entryCountFrom = ` FROM expenses.expenses r` + entryReferenceJoins + expensePaidLateral

const entrySelect = `SELECT r.id,r.type,r.adjustment_direction,r.title,r.category_id::text,c.name_fa,c.name_en,c.nature,` +
	`r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,` +
	`r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.period_from::text,r.period_to::text,` +
	`r.due_on::text,COALESCE(pay.paid,0)::text,r.extras,` +
	`r.account_id::text,COALESCE(NULLIF(btrim(pa.label),''), CASE WHEN NULLIF(btrim(pa.holder_name),'') IS NOT NULL AND NULLIF(btrim(pa.bank_name),'') IS NOT NULL THEN pa.holder_name||' — '||pa.bank_name END),` +
	`r.to_money_account_id::text,COALESCE(NULLIF(btrim(pta.label),''), CASE WHEN NULLIF(btrim(pta.holder_name),'') IS NOT NULL AND NULLIF(btrim(pta.bank_name),'') IS NOT NULL THEN pta.holder_name||' — '||pta.bank_name END),` +
	`r.provider_id::text,rc.name,r.counterparty_party_id::text,r.person_party_id::text,` +
	`r.version,r.record_status,r.site_id::text,r.source_module,r.source_type,r.source_id,r.source_version,` +
	`r.uploader_subject,att.first_filename,att.first_media_type,att.first_size_bytes,r.created_at,` +
	`r.voided_at,r.voided_by_subject,r.void_reason,pa.site_id::text,pta.site_id::text,att.attachment_count,att.has_receipt,r.payable_reduction_minor_units::text` +
	` FROM expenses.expenses r` + entryReferenceJoins + expensePaidLateral + attachmentSummaryLateral

func scopeEntryWhere(where string, args []any, orgID uuid.UUID) (string, []any) {
	args = append(append([]any{}, args...), orgID)
	condition := fmt.Sprintf("r.org_id=$%d AND r.record_status IN ('posted','void')", len(args))
	if where == "" {
		return " WHERE " + condition, args
	}
	return where + " AND " + condition, args
}

// applyEntryVisibilityScope enforces site scope + .own across both regular
// entries and inter-account transfers.
// Non-transfers exclude r.site_id IS NULL (org overhead) for site-scoped callers.
// Transfers require BOTH from-account and to-account sites to be permitted.
func applyEntryVisibilityScope(where string, args []any, scope SiteScopeFilter) (string, []any) {
	if !scope.Restrict {
		return where, args
	}
	nextArgs := append([]any{}, args...)
	fullIDs := scope.SiteIDs
	if fullIDs == nil {
		fullIDs = []uuid.UUID{}
	}
	nextArgs = append(nextArgs, fullIDs)
	fullPos := strconv.Itoa(len(nextArgs))

	nonTransfer := "(r.type <> 'transfer' AND r.site_id = ANY($" + fullPos + "::uuid[]))"
	transferCond := "(r.type = 'transfer' AND pa.site_id = ANY($" + fullPos + "::uuid[]) AND pta.site_id = ANY($" + fullPos + "::uuid[]))"

	var parts []string
	parts = append(parts, nonTransfer, transferCond)
	if scope.OwnerSubject != "" && (scope.OwnAllSites || len(scope.OwnSiteIDs) > 0) {
		nextArgs = append(nextArgs, scope.OwnerSubject)
		subjPos := strconv.Itoa(len(nextArgs))
		if scope.OwnAllSites {
			parts = append(parts, "r.uploader_subject = $"+subjPos)
		} else {
			merged := mergeUUIDSlices(scope.SiteIDs, scope.OwnSiteIDs)
			nextArgs = append(nextArgs, merged)
			ownPos := strconv.Itoa(len(nextArgs))
			parts = append(parts,
				"(r.type <> 'transfer' AND r.site_id = ANY($"+ownPos+"::uuid[]) AND r.uploader_subject = $"+subjPos+")",
				"(r.type = 'transfer' AND pa.site_id = ANY($"+ownPos+"::uuid[]) AND pta.site_id = ANY($"+ownPos+"::uuid[]) AND r.uploader_subject = $"+subjPos+")",
			)
		}
	}
	condition := "(" + strings.Join(parts, " OR ") + ")"
	if where == "" {
		return " WHERE " + condition, nextArgs
	}
	return where + " AND " + condition, nextArgs
}

func (s *PostgresStore) CountEntries(ctx context.Context, where string, args []any) (int, error) {
	where, args = scopeEntryWhere(where, args, tenancy.MustOrg(ctx))
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+entryCountFrom+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListEntries(ctx context.Context, query ExpenseListQuery) ([]Entry, error) {
	where, args := scopeEntryWhere(query.Where, query.Args, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, entrySelect+where+query.Order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]Entry, 0)
	today := todayTehran(time.Now())
	for rows.Next() {
		item, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		deriveEntry(&item, today)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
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
		return err
	}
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
		if _, err := insertAttachmentTx(ctx, queries, orgID, AttachmentInsert{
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
	return nil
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
	return tx.Commit()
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
	args := []any{update.ID, update.Title, update.EnteredAmount, update.AmountMinorUnits, nullString(update.Quantity), nullString(update.QuantityUnit), nullString(update.Notes), update.OccurredAt.UTC()}
	sets := []string{
		"title=$2", "entered_amount=$3", "amount_minor_units=$4",
		"quantity=$5", "quantity_unit=$6", "notes=$7", "purchase_at=$8",
	}
	addSet := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s=$%d", col, len(args)))
	}
	if !update.IsTransfer && update.CategoryID != nil {
		addSet("category_id", *update.CategoryID)
	}
	if update.SetPeriodFrom {
		addSet("period_from", nullTime(update.PeriodFrom))
	}
	if update.SetPeriodTo {
		addSet("period_to", nullTime(update.PeriodTo))
	}
	if update.SetDueOn {
		addSet("due_on", nullTime(update.DueOn))
	}
	if update.SetAccount {
		addSet("account_id", optionalUUIDArg(update.AccountID))
	}
	if update.SetToAccount {
		addSet("to_money_account_id", optionalUUIDArg(update.ToMoneyAccountID))
	}
	if update.SetProviderID {
		addSet("provider_id", optionalUUIDArg(update.ProviderID))
	}
	if update.SetCounterparty {
		addSet("counterparty_party_id", optionalUUIDArg(update.CounterpartyPartyID))
	}
	if update.SetPerson {
		addSet("person_party_id", optionalUUIDArg(update.PersonPartyID))
	}
	if update.SetSiteID {
		addSet("site_id", optionalUUIDArg(update.SiteID))
	}
	if update.SetExtras {
		extras, err := encodeExpenseExtras(update.Extras)
		if err != nil {
			return err
		}
		addSet("extras", extras)
	}
	args = append(args, orgID)
	orgPos := len(args)
	updateSQL := fmt.Sprintf("UPDATE expenses.expenses SET %s,updated_at=now() WHERE id=$1 AND org_id=$%d", strings.Join(sets, ","), orgPos)
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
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
// follows the sqlc types; the derived fields match scanEntry for the same row.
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

// moneyAccountLabel mirrors moneyAccountDisplayExpr: the trimmed label, or the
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

func scanEntry(scanner interface{ Scan(...any) error }) (Entry, error) {
	var (
		item            Entry
		adjDirection    sql.NullString
		title           sql.NullString
		categoryID      sql.NullString
		catFA, catEN    sql.NullString
		catNature       sql.NullString
		quantity        sql.NullString
		unit            sql.NullString
		notes           sql.NullString
		periodFrom      sql.NullString
		periodTo        sql.NullString
		dueOn           sql.NullString
		extras          []byte
		accountID       sql.NullString
		accountName     sql.NullString
		toAccountID     sql.NullString
		toAccountName   sql.NullString
		providerID      sql.NullString
		providerName    sql.NullString
		counterpartyID  sql.NullString
		personID        sql.NullString
		siteID          sql.NullString
		sourceModule    sql.NullString
		sourceType      sql.NullString
		sourceID        sql.NullString
		sourceVersion   sql.NullString
		origFilename    sql.NullString
		mediaType       sql.NullString
		fileSize        sql.NullInt64
		voidedAt        sql.NullTime
		voidedBySubject sql.NullString
		voidReason      sql.NullString
		fromAccSiteID   sql.NullString
		toAccSiteID     sql.NullString
	)
	if err := scanner.Scan(
		&item.ID, &item.Type, &adjDirection, &title, &categoryID, &catFA, &catEN, &catNature,
		&item.CurrencyCode, &item.DenominationCode, &item.EnteredAmount, &item.AmountMinorUnits,
		&quantity, &unit, &notes, &item.OccurredAt, &periodFrom, &periodTo,
		&dueOn, &item.AmountPaidUnits, &extras,
		&accountID, &accountName, &toAccountID, &toAccountName,
		&providerID, &providerName, &counterpartyID, &personID,
		&item.Version, &item.RecordStatus, &siteID, &sourceModule, &sourceType, &sourceID, &sourceVersion,
		&item.UploaderSubject, &origFilename, &mediaType, &fileSize, &item.CreatedAt,
		&voidedAt, &voidedBySubject, &voidReason, &fromAccSiteID, &toAccSiteID, &item.AttachmentCount, &item.HasReceipt,
		&item.PayableReductionMinorUnits,
	); err != nil {
		return Entry{}, err
	}
	item.AdjustmentDirection = nullStrPtr(adjDirection)
	item.Title = nullStrPtr(title)
	item.CategoryID = nullStrPtr(categoryID)
	item.CategoryNameFA = nullStrPtr(catFA)
	item.CategoryNameEN = nullStrPtr(catEN)
	if catNature.Valid {
		n := CategoryNature(catNature.String)
		item.Nature = &n
	}
	item.Quantity = nullStrPtr(quantity)
	item.QuantityUnit = nullStrPtr(unit)
	item.Notes = nullStrPtr(notes)
	item.PeriodFrom = nullStrPtr(periodFrom)
	item.PeriodTo = nullStrPtr(periodTo)
	item.DueOn = nullStrPtr(dueOn)
	decodedExtras, err := decodeExpenseExtras(extras)
	if err != nil {
		return Entry{}, err
	}
	item.Extras = decodedExtras
	item.AccountID = nullStrPtr(accountID)
	item.AccountName = nullStrPtr(accountName)
	item.ToMoneyAccountID = nullStrPtr(toAccountID)
	item.ToMoneyAccountName = nullStrPtr(toAccountName)
	item.ProviderID = nullStrPtr(providerID)
	item.ProviderName = nullStrPtr(providerName)
	item.CounterpartyPartyID = nullStrPtr(counterpartyID)
	item.PersonPartyID = nullStrPtr(personID)
	item.SiteID = nullStrPtr(siteID)
	item.SourceModule = nullStrPtr(sourceModule)
	item.SourceType = nullStrPtr(sourceType)
	item.SourceID = nullStrPtr(sourceID)
	item.SourceVersion = nullStrPtr(sourceVersion)
	item.OriginalFilename = nullStrPtr(origFilename)
	item.MediaType = nullStrPtr(mediaType)
	if fileSize.Valid {
		sz := fileSize.Int64
		item.FileSize = &sz
	}
	if voidedAt.Valid {
		vt := voidedAt.Time.UTC()
		item.VoidedAt = &vt
	}
	item.VoidedBySubject = nullStrPtr(voidedBySubject)
	item.VoidReason = nullStrPtr(voidReason)
	item.fromAccountSiteID = nullStrPtr(fromAccSiteID)
	item.toAccountSiteID = nullStrPtr(toAccSiteID)
	return item, nil
}

const moneyAccountDisplayExpr = `COALESCE(NULLIF(btrim(ma.label),''), CASE WHEN NULLIF(btrim(ma.holder_name),'') IS NOT NULL AND NULLIF(btrim(ma.bank_name),'') IS NOT NULL THEN ma.holder_name||' — '||ma.bank_name END)`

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
	for _, row := range rows {
		items = append(items, entryPaymentFromRow(row))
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
