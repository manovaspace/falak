package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const draftStaleAge = 30 * 24 * time.Hour

const draftSelect = `SELECT r.id,r.record_status,r.title,r.category_id::text,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.due_on::text,r.account_id::text,CASE WHEN NULLIF(btrim(pa.holder_name),'') IS NOT NULL AND NULLIF(btrim(pa.bank_name),'') IS NOT NULL THEN pa.holder_name||' — '||pa.bank_name ELSE NULLIF(btrim(pa.label),'') END,r.provider_id::text,rc.name,r.site_id::text,r.draft_paid_amount::text,r.draft_payment_method,r.draft_paid_at,r.draft_paid_all,r.draft_step,r.uploader_subject,''::text,att.first_filename,att.first_media_type,att.first_size_bytes,att.first_object_key,r.extras,r.created_at,r.updated_at,att.attachment_count,att.has_receipt,COALESCE(r.source_module,''),r.type FROM expenses.expenses r LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expenseReferenceJoins + attachmentSummaryLateral

func isDraftStale(createdAt, now time.Time) bool {
	return now.Sub(createdAt) > draftStaleAge
}

func scanDraft(scanner interface{ Scan(...any) error }, now time.Time) (ExpenseDraft, *string, error) {
	var item ExpenseDraft
	var (
		categoryID, categoryFA, categoryEN     sql.NullString
		enteredAmount, amountMinor             sql.NullString
		quantity, quantityUnit                 sql.NullString
		purchaseAt, paidAt                     sql.NullTime
		dueOn                                  sql.NullString
		accountID, accountName                 sql.NullString
		providerID, providerName               sql.NullString
		siteID                                 sql.NullString
		paidAmount, paymentMethod              sql.NullString
		originalFilename, mediaType, objectKey sql.NullString
		fileSize                               sql.NullInt64
		extras                                 json.RawMessage
	)
	err := scanner.Scan(
		&item.ID, &item.RecordStatus, &item.Title,
		&categoryID, &categoryFA, &categoryEN,
		&item.CurrencyCode, &item.Denomination,
		&enteredAmount, &amountMinor,
		&quantity, &quantityUnit, &item.Notes, &purchaseAt, &dueOn,
		&accountID, &accountName, &providerID, &providerName, &siteID,
		&paidAmount, &paymentMethod, &paidAt, &item.PaidAll, &item.Step,
		&item.UploaderSubject, &item.UploaderName,
		&originalFilename, &mediaType, &fileSize, &objectKey,
		&extras, &item.CreatedAt, &item.UpdatedAt, &item.AttachmentCount, &item.HasReceipt, &item.sourceModule, &item.Type,
	)
	if err != nil {
		return item, nil, err
	}
	item.CategoryID = optionalStringPointer(categoryID)
	item.CategoryNameFA = optionalStringPointer(categoryFA)
	item.CategoryNameEN = optionalStringPointer(categoryEN)
	if enteredAmount.Valid {
		trimmed := trimToman(enteredAmount.String)
		item.EnteredAmount = &trimmed
	}
	item.AmountMinorUnits = optionalStringPointer(amountMinor)
	if quantity.Valid {
		trimmed := trimToman(quantity.String)
		item.Quantity = &trimmed
	}
	item.QuantityUnit = optionalStringPointer(quantityUnit)
	if purchaseAt.Valid {
		t := purchaseAt.Time.UTC()
		item.PurchaseAt = &t
	}
	item.DueOn = optionalStringPointer(dueOn)
	item.AccountID = optionalStringPointer(accountID)
	item.AccountName = optionalStringPointer(accountName)
	item.ProviderID = optionalStringPointer(providerID)
	item.ProviderName = optionalStringPointer(providerName)
	item.SiteID = optionalStringPointer(siteID)
	if paidAmount.Valid {
		trimmed := trimToman(paidAmount.String)
		item.PaidAmount = &trimmed
	}
	item.PaymentMethod = optionalStringPointer(paymentMethod)
	if paidAt.Valid {
		t := paidAt.Time.UTC()
		item.PaidAt = &t
	}
	item.OriginalFilename = optionalStringPointer(originalFilename)
	item.MediaType = optionalStringPointer(mediaType)
	if fileSize.Valid {
		size := fileSize.Int64
		item.FileSize = &size
	}
	item.Extras, err = decodeExpenseExtras(extras)
	if err != nil {
		return item, nil, err
	}
	item.CurrencyLabel = "Rial"
	stale := isDraftStale(item.CreatedAt, now)
	item.Stale = stale
	item.IsOlderThan30Days = stale
	return item, optionalStringPointer(objectKey), nil
}

// draftFromRow maps one GetDraftRow result to a draft, with the same normalisation as scanDraft.
func draftFromRow(row sqlcgen.GetDraftRowRow, now time.Time) (ExpenseDraft, *string, error) {
	item := ExpenseDraft{
		ID:               row.ID.String(),
		Type:             row.Type,
		RecordStatus:     row.RecordStatus,
		Title:            optionalStringPointer(row.Title),
		CategoryID:       optionalUUIDPointer(row.CategoryID),
		CategoryNameFA:   optionalStringPointer(row.NameFa),
		CategoryNameEN:   optionalStringPointer(row.NameEn),
		CurrencyCode:     row.CurrencyCode,
		CurrencyLabel:    "Rial",
		Denomination:     row.DenominationCode,
		AmountMinorUnits: optionalStringPointer(row.AmountMinorUnits),
		QuantityUnit:     optionalStringPointer(row.QuantityUnit),
		Notes:            optionalStringPointer(row.Notes),
		AccountID:        optionalUUIDPointer(row.AccountID),
		AccountName:      draftAccountName(row.HolderName, row.BankName, row.Label),
		ProviderID:       optionalUUIDPointer(row.ProviderID),
		ProviderName:     optionalStringPointer(row.ProviderName),
		SiteID:           optionalUUIDPointer(row.SiteID),
		PaymentMethod:    optionalStringPointer(row.DraftPaymentMethod),
		PaidAll:          row.DraftPaidAll,
		Step:             int(row.DraftStep),
		UploaderSubject:  row.UploaderSubject,
		UploaderName:     row.UploaderName,
		AttachmentCount:  int(row.AttachmentCount),
		HasReceipt:       row.HasReceipt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
		sourceModule:     row.SourceModule,
	}
	if row.EnteredAmount.Valid {
		trimmed := trimToman(row.EnteredAmount.String)
		item.EnteredAmount = &trimmed
	}
	if row.Quantity.Valid {
		trimmed := trimToman(row.Quantity.String)
		item.Quantity = &trimmed
	}
	if row.DueOn.Valid {
		due := row.DueOn.Time.Format(time.DateOnly)
		item.DueOn = &due
	}
	if row.PurchaseAt.Valid {
		t := row.PurchaseAt.Time.UTC()
		item.PurchaseAt = &t
	}
	if row.DraftPaidAmount.Valid {
		trimmed := trimToman(row.DraftPaidAmount.String)
		item.PaidAmount = &trimmed
	}
	if row.DraftPaidAt.Valid {
		t := row.DraftPaidAt.Time.UTC()
		item.PaidAt = &t
	}
	// The first-attachment columns are only meaningful when an active attachment exists.
	var objectKey *string
	if row.AttachmentCount > 0 {
		filename, mediaType, size, key := row.FirstFilename, row.FirstMediaType, row.FirstSizeBytes, row.FirstObjectKey
		item.OriginalFilename = &filename
		item.MediaType = &mediaType
		item.FileSize = &size
		objectKey = &key
	}
	extras, err := decodeExpenseExtras(row.Extras)
	if err != nil {
		return item, nil, err
	}
	item.Extras = extras
	stale := isDraftStale(item.CreatedAt, now)
	item.Stale = stale
	item.IsOlderThan30Days = stale
	return item, objectKey, nil
}

// draftAccountName builds the account label the way the list query did: "holder — bank"
// when both names are set, otherwise the trimmed label.
func draftAccountName(holder, bank, label sql.NullString) *string {
	if holder.Valid && bank.Valid && strings.Trim(holder.String, " ") != "" && strings.Trim(bank.String, " ") != "" {
		name := holder.String + " — " + bank.String
		return &name
	}
	if label.Valid {
		if trimmed := strings.Trim(label.String, " "); trimmed != "" {
			return &trimmed
		}
	}
	return nil
}

func (s *PostgresStore) applyDraftNames(ctx context.Context, items []ExpenseDraft) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		subjects = append(subjects, item.UploaderSubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].UploaderName = names[items[i].UploaderSubject]
	}
	return nil
}

func (s *PostgresStore) ListDrafts(ctx context.Context, filter DraftListFilter) ([]ExpenseDraft, int, error) {
	orgID := tenancy.MustOrg(ctx)
	// Bill drafts are the default list. An asset-sale draft is listed only on request,
	// so the bill draft list never offers one to be resumed as a bill.
	entryCond := "r.type='out'"
	if filter.EntryType == EntryTypeIn {
		entryCond = "(r.type='in' AND r.source_type='asset_disposal')"
	}
	conditions := []string{"r.org_id=$1", "r.record_status='draft'", entryCond}
	args := []any{orgID}
	if filter.AuthorOnly {
		args = append(args, filter.Author)
		conditions = append(conditions, fmt.Sprintf("r.uploader_subject=$%d", len(args)))
	}
	if filter.StaleOnly {
		conditions = append(conditions, "r.created_at < now() - interval '30 days'")
	}
	if filter.SiteScope.Restrict {
		if filter.AuthorOnly {
			if !filter.SiteScope.OwnAllSites {
				merged := mergeUUIDSlices(filter.SiteScope.SiteIDs, filter.SiteScope.OwnSiteIDs)
				args = append(args, merged)
				conditions = append(conditions, fmt.Sprintf("r.site_id = ANY($%d::uuid[])", len(args)))
			}
		} else {
			fullIDs := filter.SiteScope.SiteIDs
			if fullIDs == nil {
				fullIDs = []uuid.UUID{}
			}
			args = append(args, fullIDs)
			cond := fmt.Sprintf("r.site_id = ANY($%d::uuid[])", len(args))
			if filter.SiteScope.OwnerSubject != "" && (filter.SiteScope.OwnAllSites || len(filter.SiteScope.OwnSiteIDs) > 0) {
				args = append(args, filter.SiteScope.OwnerSubject)
				subjPos := len(args)
				if filter.SiteScope.OwnAllSites {
					cond = fmt.Sprintf("(%s OR r.uploader_subject=$%d)", cond, subjPos)
				} else {
					args = append(args, filter.SiteScope.OwnSiteIDs)
					cond = fmt.Sprintf("(%s OR (r.site_id = ANY($%d::uuid[]) AND r.uploader_subject=$%d))", cond, len(args), subjPos)
				}
			}
			conditions = append(conditions, cond)
		}
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses r`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), filter.PageSize, filter.Offset)
	querySQL := draftSelect + where + fmt.Sprintf(" ORDER BY r.updated_at DESC, r.created_at DESC, r.id DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := s.db.QueryContext(ctx, querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]ExpenseDraft, 0)
	now := time.Now().UTC()
	for rows.Next() {
		item, _, err := scanDraft(rows, now)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	draftIDs := make([]uuid.UUID, 0, len(items))
	for i := range items {
		lines, err := loadExpenseLines(ctx, s.db, items[i].ID)
		if err != nil {
			return nil, 0, err
		}
		items[i].Lines = lines
		if parsed, parseErr := uuid.Parse(items[i].ID); parseErr == nil {
			draftIDs = append(draftIDs, parsed)
		}
	}
	attMap, err := loadAttachmentsMap(ctx, s.db, orgID, draftIDs)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		atts := attMap[items[i].ID]
		if atts == nil {
			atts = []Attachment{}
		}
		items[i].Attachments = atts
	}
	if err := s.applyDraftNames(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *PostgresStore) Draft(ctx context.Context, id string) (ExpenseDraft, *string, error) {
	return s.loadDraft(ctx, id, false)
}

// DraftOrAssetSale loads a bill draft or an asset-sale draft (type in, source asset_disposal).
func (s *PostgresStore) DraftOrAssetSale(ctx context.Context, id string) (ExpenseDraft, *string, error) {
	return s.loadDraft(ctx, id, true)
}

func (s *PostgresStore) loadDraft(ctx context.Context, id string, includeAssetSale bool) (ExpenseDraft, *string, error) {
	draftID, err := uuid.Parse(id)
	if err != nil {
		return ExpenseDraft{}, nil, errInvalidExpenseID
	}
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.GetDraftRow(ctx, sqlcgen.GetDraftRowParams{OrgID: orgID, ID: draftID, IncludeAssetSale: includeAssetSale})
	if err == sql.ErrNoRows {
		return ExpenseDraft{}, nil, ErrExpenseNotFound
	}
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	item, key, err := draftFromRow(row, time.Now().UTC())
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	lines, err := loadExpenseLines(ctx, s.db, item.ID)
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	item.Lines = lines
	atts, err := loadOwnerAttachments(ctx, s.db, orgID, item.ID)
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	item.Attachments = atts
	items := []ExpenseDraft{item}
	if err := s.applyDraftNames(ctx, items); err != nil {
		return ExpenseDraft{}, nil, err
	}
	return items[0], key, nil
}

func (s *PostgresStore) InsertDraft(ctx context.Context, insert DraftInsert) error {
	orgID := tenancy.MustOrg(ctx)
	providerID, err := nullableUUID(insert.ProviderID)
	if err != nil {
		return err
	}
	counterpartyID, err := s.counterpartyForProvider(ctx, providerID)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if insert.FileSize != nil && s.limits != nil {
		if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, *insert.FileSize, StorageBytesUsage); err != nil {
			return err
		}
	}
	if err := insertDraftTx(ctx, tx, orgID, insert, EntryTypeOut, counterpartyID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// insertDraftTx writes one draft entry of type typ (out for a bill draft, in for an
// asset-sale draft) with its attachment and lines, inside the caller's transaction.
// A source makes the draft unique per asset (manovaspace/falak#624): a second insert
// for the same source writes nothing and reports no error.
func insertDraftTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, insert DraftInsert, typ string,
	counterpartyID uuid.NullUUID, source *assetDisposalSource) error {
	draftID, err := uuid.Parse(insert.ID)
	if err != nil {
		return err
	}
	categoryID, err := nullableUUID(insert.CategoryID)
	if err != nil {
		return err
	}
	accountID, err := nullableUUID(insert.AccountID)
	if err != nil {
		return err
	}
	providerID, err := nullableUUID(insert.ProviderID)
	if err != nil {
		return err
	}
	siteID, err := nullableUUID(insert.SiteID)
	if err != nil {
		return err
	}
	extras, err := encodeExpenseExtras(insert.Extras)
	if err != nil {
		return err
	}
	// Only an asset-sale draft carries a source; the conflict clause keeps a replayed
	// disposal event from creating a second draft for the same asset.
	var sourceModule, sourceType sql.NullString
	var sourceID uuid.NullUUID
	var sourceVersion sql.NullInt32
	if source != nil {
		sourceModule = sql.NullString{String: "assets", Valid: true}
		sourceType = sql.NullString{String: "asset_disposal", Valid: true}
		sourceID = uuid.NullUUID{UUID: source.AssetID, Valid: true}
		sourceVersion = sql.NullInt32{Int32: 1, Valid: true}
	}
	queries := sqlcgen.New(tx)
	inserted, err := queries.InsertDraftExpense(ctx, sqlcgen.InsertDraftExpenseParams{
		ID:                  draftID,
		OrgID:               orgID,
		Type:                typ,
		Title:               nullString(insert.Title),
		CategoryID:          categoryID,
		EnteredAmount:       nullString(insert.EnteredAmount),
		AmountMinorUnits:    nullString(insert.AmountMinorUnits),
		Quantity:            nullString(insert.Quantity),
		QuantityUnit:        nullString(insert.QuantityUnit),
		Notes:               nullString(insert.Notes),
		PurchaseAt:          nullTime(insert.PurchaseAt),
		DueOn:               nullTime(insert.DueOn),
		AccountID:           accountID,
		ProviderID:          providerID,
		CounterpartyPartyID: counterpartyID,
		SiteID:              siteID,
		PaidAmount:          nullString(insert.PaidAmount),
		PaymentMethod:       nullString(insert.PaymentMethod),
		PaidAt:              nullTime(insert.PaidAt),
		PaidAll:             insert.PaidAll,
		Step:                int16(insert.Step),
		UploaderSubject:     insert.UploaderSubject,
		Extras:              extras,
		SourceModule:        sourceModule,
		SourceType:          sourceType,
		SourceID:            sourceID,
		SourceVersion:       sourceVersion,
	})
	if err != nil {
		return err
	}
	if inserted == 0 {
		return nil
	}
	if insert.ObjectKey != nil && insert.OriginalFilename != nil && insert.MediaType != nil && insert.FileSize != nil {
		if _, err := insertAttachmentTx(ctx, queries, orgID, AttachmentInsert{
			ID:               uuid.New(),
			OwnerType:        AttachmentOwnerEntry,
			OwnerID:          draftID,
			Kind:             AttachmentKindReceipt,
			ObjectKey:        *insert.ObjectKey,
			OriginalFilename: *insert.OriginalFilename,
			MediaType:        *insert.MediaType,
			SizeBytes:        *insert.FileSize,
			SHA256:           insert.SHA256,
			Position:         0,
			CreatedBySubject: insert.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	if len(insert.Lines) > 0 {
		if err := replaceExpenseLines(ctx, queries, orgID, draftID, insert.Lines); err != nil {
			return err
		}
	}
	return nil
}

func (s *PostgresStore) UpdateDraft(ctx context.Context, update DraftUpdate) (*string, error) {
	orgID := tenancy.MustOrg(ctx)
	var draftCounterparty uuid.NullUUID
	if update.SetProviderID && update.ProviderID != nil {
		var cpErr error
		draftCounterparty, cpErr = s.counterpartyForProvider(ctx, uuid.NullUUID{UUID: *update.ProviderID, Valid: true})
		if cpErr != nil {
			return nil, cpErr
		}
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := sqlcgen.New(tx)
	uploaderSubject, err := queries.LockDraftUploader(ctx, sqlcgen.LockDraftUploaderParams{OrgID: orgID, ID: update.ID})
	if err == sql.ErrNoRows {
		return nil, ErrExpenseNotFound
	}
	if err != nil {
		return nil, err
	}

	var oldKey sql.NullString
	if update.SetFile {
		var fileErr error
		oldKey, fileErr = s.prepareDraftFileTx(ctx, tx, orgID, update.ID, update.FileSize)
		if fileErr != nil {
			return nil, fileErr
		}
	}

	sets := make([]string, 0, 16)
	args := []any{orgID, update.ID}
	addSet := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s=$%d", col, len(args)))
	}
	if update.SetTitle {
		addSet("title", nullString(update.Title))
	}
	if update.SetCategoryID {
		addSet("category_id", optionalUUIDArg(update.CategoryID))
	}
	if update.SetAmount {
		addSet("entered_amount", nullString(update.EnteredAmount))
		addSet("amount_minor_units", nullString(update.AmountMinorUnits))
	}
	if update.SetQuantity {
		addSet("quantity", nullString(update.Quantity))
		addSet("quantity_unit", nullString(update.QuantityUnit))
	}
	if update.SetNotes {
		addSet("notes", nullString(update.Notes))
	}
	if update.SetPurchaseAt {
		addSet("purchase_at", nullTime(update.PurchaseAt))
	}
	if update.SetDueOn {
		addSet("due_on", nullTime(update.DueOn))
	}
	if update.SetAccount {
		addSet("account_id", optionalUUIDArg(update.AccountID))
	}
	if update.SetProviderID {
		addSet("provider_id", optionalUUIDArg(update.ProviderID))
		addSet("counterparty_party_id", draftCounterparty)
	}
	if update.SetSiteID {
		addSet("site_id", optionalUUIDArg(update.SiteID))
	}
	if update.SetPaidAmount {
		addSet("draft_paid_amount", nullString(update.PaidAmount))
	}
	if update.SetPaymentMethod {
		addSet("draft_payment_method", nullString(update.PaymentMethod))
	}
	if update.SetPaidAt {
		addSet("draft_paid_at", nullTime(update.PaidAt))
	}
	if update.SetPaidAll {
		addSet("draft_paid_all", update.PaidAll)
	}
	if update.SetStep {
		addSet("draft_step", update.Step)
	}
	if update.SetExtras {
		extras, err := encodeExpenseExtras(update.Extras)
		if err != nil {
			return nil, err
		}
		addSet("extras", extras)
	}
	sets = append(sets, "updated_at=now()")
	sqlStmt := `UPDATE expenses.expenses SET ` + strings.Join(sets, ",") + ` WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out'`
	if _, err := tx.ExecContext(ctx, sqlStmt, args...); err != nil {
		return nil, err
	}
	if update.SetFile {
		if err := finishDraftFileTx(ctx, queries, orgID, update.ID, draftActor(update.Actor, uploaderSubject), update.ObjectKey, update.OriginalFilename, update.MediaType, update.FileSize, update.SHA256); err != nil {
			return nil, err
		}
	}
	if update.SetLines {
		if err := replaceExpenseLines(ctx, queries, orgID, update.ID, update.Lines); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return replacedObjectKey(update.SetFile, oldKey, update.ObjectKey), nil
}

func draftActor(actor, fallback string) string {
	trimmed := strings.TrimSpace(actor)
	if trimmed != "" {
		return trimmed
	}
	return fallback
}

func (s *PostgresStore) prepareDraftFileTx(ctx context.Context, tx *sql.Tx, orgID, draftID uuid.UUID, fileSize *int64) (sql.NullString, error) {
	oldKey, _, err := deleteFirstDraftAttachmentTx(ctx, tx, orgID, draftID)
	if err != nil {
		return sql.NullString{}, err
	}
	if fileSize != nil && s.limits != nil {
		if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, *fileSize, StorageBytesUsage); err != nil {
			return sql.NullString{}, err
		}
	}
	return oldKey, nil
}

func finishDraftFileTx(ctx context.Context, queries *sqlcgen.Queries, orgID, draftID uuid.UUID, actor string, objectKey, filename, mediaType *string, fileSize *int64, sha256Sum *string) error {
	if objectKey == nil || filename == nil || mediaType == nil || fileSize == nil {
		return nil
	}
	_, err := insertAttachmentTx(ctx, queries, orgID, AttachmentInsert{
		ID:               uuid.New(),
		OwnerType:        AttachmentOwnerEntry,
		OwnerID:          draftID,
		Kind:             AttachmentKindReceipt,
		ObjectKey:        *objectKey,
		OriginalFilename: *filename,
		MediaType:        *mediaType,
		SizeBytes:        *fileSize,
		SHA256:           sha256Sum,
		Position:         0,
		CreatedBySubject: actor,
	})
	return err
}

func replacedObjectKey(setFile bool, oldKey sql.NullString, newKey *string) *string {
	if !setFile || !oldKey.Valid {
		return nil
	}
	if newKey != nil && *newKey == oldKey.String {
		return nil
	}
	prev := oldKey.String
	return &prev
}

func (s *PostgresStore) PostDraft(ctx context.Context, post DraftPost) (*string, error) {
	orgID := tenancy.MustOrg(ctx)
	extras, err := encodeExpenseExtras(post.Extras)
	if err != nil {
		return nil, err
	}
	var provNull uuid.NullUUID
	if post.ProviderID != nil {
		provNull = uuid.NullUUID{UUID: *post.ProviderID, Valid: true}
	}
	counterparty, err := s.counterpartyForProvider(ctx, provNull)
	if err != nil {
		return nil, err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	locked, err := queries.LockPostableExpense(ctx, sqlcgen.LockPostableExpenseParams{OrgID: orgID, ID: post.ID})
	if err == sql.ErrNoRows {
		return nil, ErrExpenseNotFound
	}
	if err != nil {
		return nil, err
	}
	recordStatus, entryType, uploaderSubject, sourceType := locked.RecordStatus, locked.Type, locked.UploaderSubject, locked.SourceType
	// An asset-sale draft is the one in entry a person may confirm (manovaspace/falak#624);
	// every other draft is an out bill.
	assetSale := entryType == EntryTypeIn && sourceType == "asset_disposal"
	if recordStatus != "draft" || (entryType != EntryTypeOut && !assetSale) {
		return nil, ErrExpenseNotFound
	}
	if err := s.isPeriodClosed(ctx, orgID, post.PurchaseAt); err != nil {
		return nil, err
	}
	var oldKey sql.NullString
	if post.SetFile {
		var fileErr error
		oldKey, fileErr = s.prepareDraftFileTx(ctx, tx, orgID, post.ID, post.FileSize)
		if fileErr != nil {
			return nil, fileErr
		}
	}
	if err := s.admitExpenseTx(ctx, tx, orgID, nil); err != nil {
		return nil, err
	}
	err = queries.PostDraftExpense(ctx, sqlcgen.PostDraftExpenseParams{
		OrgID:               orgID,
		ID:                  post.ID,
		Title:               nullString(post.Title),
		CategoryID:          uuid.NullUUID{UUID: post.CategoryID, Valid: true},
		EnteredAmount:       sql.NullString{String: post.EnteredAmount, Valid: true},
		AmountMinorUnits:    sql.NullString{String: post.AmountMinorUnits, Valid: true},
		Quantity:            nullString(post.Quantity),
		QuantityUnit:        nullString(post.QuantityUnit),
		Notes:               nullString(post.Notes),
		PurchaseAt:          sql.NullTime{Time: post.PurchaseAt, Valid: true},
		DueOn:               nullTime(post.DueOn),
		AccountID:           nullUUIDFromPtr(post.AccountID),
		ProviderID:          nullUUIDFromPtr(post.ProviderID),
		CounterpartyPartyID: counterparty,
		SiteID:              nullUUIDFromPtr(post.SiteID),
		Extras:              extras,
		CreationKey:         nullString(post.CreationKey),
		CreationHash:        nullString(post.CreationHash),
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, errExpenseCreationKeyTaken
		}
		return nil, err
	}
	if post.SetFile {
		if err := finishDraftFileTx(ctx, queries, orgID, post.ID, draftActor(post.Actor, uploaderSubject), post.ObjectKey, post.OriginalFilename, post.MediaType, post.FileSize, post.SHA256); err != nil {
			return nil, err
		}
	}
	postLines := post.Lines
	if assetSale {
		// An asset sale never registers or links assets: its lines carry no flags.
		postLines = make([]ExpenseLine, len(post.Lines))
		copy(postLines, post.Lines)
		for i := range postLines {
			postLines[i].RegisterAsAsset = nil
			postLines[i].AssetID = nil
		}
	}
	if err := replaceExpenseLines(ctx, queries, orgID, post.ID, postLines); err != nil {
		return nil, err
	}
	if !assetSale {
		var seller *uuid.UUID
		if counterparty.Valid {
			seller = &counterparty.UUID
		}
		if err := insertAssetLineEventsTx(ctx, tx, orgID, post.ID, post.Actor, post.PurchaseAt, "IRR",
			seller, &post.CategoryID, post.SiteID, post.AmountMinorUnits, post.Lines); err != nil {
			return nil, err
		}
	}
	if post.InitialPayment != nil {
		// An asset sale is money in; every other draft is an out bill (money out).
		direction := EntryTypeOut
		if assetSale {
			direction = EntryTypeIn
		}
		if err := s.insertLegacyInitialPaymentTx(
			ctx, tx, orgID, post.ID, nullUUIDFromPtr(post.SiteID), nullUUIDFromPtr(post.AccountID), counterparty,
			post.Actor, post.InitialPayment.EnteredAmount, post.InitialPayment.AmountMinorUnits,
			post.InitialPayment.PaidAt.UTC(), post.InitialPayment.Method, direction,
		); err != nil {
			return nil, err
		}
		if post.AccountID != nil {
			if err := s.trySelfCloseReconciliationsTx(ctx, tx, orgID, *post.AccountID, post.InitialPayment.PaidAt.UTC(), refs.Ref{
				Module: "finance", Type: "entry", ID: post.ID, Version: 1,
			}, post.Actor); err != nil {
				return nil, err
			}
		}
	}
	if _, err := s.snapshotRecordValuationsTx(ctx, tx, orgID, "entry", post.ID, post.AmountMinorUnits, post.PurchaseAt, 1); err != nil {
		return nil, err
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, post.ID)
	if err != nil {
		return nil, err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        post.ID,
		Action:          revisions.ActionCreated,
		Actor:           post.Actor,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return nil, mapRecorderError(err)
	}
	expensePayload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: post.ID.String(),
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterExpenses, 1, uuid.NewString(), metering.SubjectExpensesCreated, expensePayload); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return replacedObjectKey(post.SetFile, oldKey, post.ObjectKey), nil
}

func (s *PostgresStore) DeleteDraft(ctx context.Context, id uuid.UUID, actor string) ([]string, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := sqlcgen.New(tx)
	locked, err := queries.LockDeletableDraft(ctx, sqlcgen.LockDeletableDraftParams{OrgID: orgID, ID: id})
	if err == sql.ErrNoRows {
		return nil, ErrExpenseNotFound
	}
	if err != nil {
		return nil, err
	}
	// The first filename is informational in the audit record, so a missing one is not an error.
	var originalFilename *string
	if filename, filenameErr := queries.GetDraftFirstFilename(ctx, sqlcgen.GetDraftFirstFilenameParams{OrgID: orgID, OwnerID: id}); filenameErr == nil {
		originalFilename = &filename
	}

	deletedKeys, err := queries.ListAttachmentObjectKeysByOwner(ctx, sqlcgen.ListAttachmentObjectKeysByOwnerParams{
		OrgID:     orgID,
		OwnerType: AttachmentOwnerEntry,
		OwnerID:   id,
	})
	if err != nil {
		return nil, err
	}
	before := map[string]any{
		"id":                id.String(),
		"uploader_subject":  locked.UploaderSubject,
		"created_at":        locked.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at":        locked.UpdatedAt.UTC().Format(time.RFC3339Nano),
		"title":             optionalStringPointer(locked.Title),
		"category_id":       optionalUUIDPointer(locked.CategoryID),
		"entered_amount":    optionalStringPointer(locked.EnteredAmount),
		"original_filename": originalFilename,
	}
	beforeJSON, err := json.Marshal(before)
	if err != nil {
		return nil, err
	}
	if err := queries.InsertDraftDeletedAudit(ctx, sqlcgen.InsertDraftDeletedAuditParams{
		OrgID:        orgID,
		ActorSubject: actor,
		TargetID:     id,
		Before:       beforeJSON,
	}); err != nil {
		return nil, err
	}
	// A deleted asset-sale draft leaves a tombstone, so a replayed disposal event for the
	// same asset cannot create the draft again (the unique disposal key no longer guards it).
	if locked.SourceType == "asset_disposal" && locked.SourceID.Valid {
		if err := queries.InsertAssetDisposalTombstone(ctx, sqlcgen.InsertAssetDisposalTombstoneParams{
			OrgID:     orgID,
			SourceID:  locked.SourceID.UUID,
			DeletedBy: actor,
		}); err != nil {
			return nil, err
		}
	}
	if err := queries.DeleteDraftExpense(ctx, sqlcgen.DeleteDraftExpenseParams{OrgID: orgID, ID: id}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return deletedKeys, nil
}
