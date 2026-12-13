package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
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

func isDraftStale(createdAt, now time.Time) bool {
	return now.Sub(createdAt) > draftStaleAge
}

// draftFromRow maps one GetDraftRow or ListDrafts row to a draft.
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
		ReferenceNo:      optionalStringPointer(row.ReferenceNo),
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
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	for i := range items {
		items[i].UploaderName = names[items[i].UploaderSubject]
	}
	return nil
}

// draftSiteScope is the draft list's site predicate reduced to the flags and CSV
// values the sqlc list and count queries take.
type draftSiteScope struct {
	restrict     bool
	siteIDsCSV   string
	ownerScope   bool
	ownerSubject string
	ownAllSites  bool
	ownSitesCSV  string
}

// draftListSiteScope maps the caller's site scope onto the draft list predicate.
// With an author filter the owner clause is not used: every own site drops the site
// condition, otherwise the merged site list applies. Without one, the site list
// applies and the owner clause admits the caller's own drafts.
func draftListSiteScope(filter DraftListFilter) draftSiteScope {
	sites := filter.SiteScope
	if !sites.Restrict {
		return draftSiteScope{}
	}
	if filter.AuthorOnly {
		if sites.OwnAllSites {
			return draftSiteScope{}
		}
		return draftSiteScope{restrict: true, siteIDsCSV: uuidListCSV(mergeUUIDSlices(sites.SiteIDs, sites.OwnSiteIDs))}
	}
	scope := draftSiteScope{restrict: true, siteIDsCSV: uuidListCSV(sites.SiteIDs)}
	if sites.OwnerSubject != "" && (sites.OwnAllSites || len(sites.OwnSiteIDs) > 0) {
		scope.ownerScope = true
		scope.ownerSubject = sites.OwnerSubject
		scope.ownAllSites = sites.OwnAllSites
		scope.ownSitesCSV = uuidListCSV(sites.OwnSiteIDs)
	}
	return scope
}

func (s *PostgresStore) ListDrafts(ctx context.Context, filter DraftListFilter) ([]ExpenseDraft, int, error) {
	orgID := tenancy.MustOrg(ctx)
	scope := draftListSiteScope(filter)
	// Bill drafts are the default list. An asset-sale draft is listed only on request,
	// so the bill draft list never offers one to be resumed as a bill.
	total, err := s.queries.CountDrafts(ctx, sqlcgen.CountDraftsParams{
		OrgID:         orgID,
		AssetSale:     filter.EntryType == EntryTypeIn,
		AuthorOnly:    filter.AuthorOnly,
		Author:        filter.Author,
		StaleOnly:     filter.StaleOnly,
		RestrictSites: scope.restrict,
		SiteIdsCsv:    scope.siteIDsCSV,
		OwnerScope:    scope.ownerScope,
		OwnerSubject:  scope.ownerSubject,
		OwnAllSites:   scope.ownAllSites,
		OwnSitesCsv:   scope.ownSitesCSV,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.queries.ListDrafts(ctx, sqlcgen.ListDraftsParams{
		OrgID:         orgID,
		AssetSale:     filter.EntryType == EntryTypeIn,
		AuthorOnly:    filter.AuthorOnly,
		Author:        filter.Author,
		StaleOnly:     filter.StaleOnly,
		RestrictSites: scope.restrict,
		SiteIdsCsv:    scope.siteIDsCSV,
		OwnerScope:    scope.ownerScope,
		OwnerSubject:  scope.ownerSubject,
		OwnAllSites:   scope.ownAllSites,
		OwnSitesCsv:   scope.ownSitesCSV,
		PageSize:      int64(filter.PageSize),
		PageOffset:    int64(filter.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	items := make([]ExpenseDraft, 0, len(rows))
	now := time.Now().UTC()
	for _, row := range rows {
		item, _, err := draftFromRow(sqlcgen.GetDraftRowRow(row), now)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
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
	return items, int(total), nil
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
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	counterpartyID, err := s.counterpartyForProvider(ctx, providerID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if insert.FileSize != nil && s.limits != nil && s.lifecycle == nil {
		if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, *insert.FileSize, StorageBytesUsage); err != nil {
			return err
		}
	}
	if err := s.insertDraftTx(ctx, tx, orgID, insert, EntryTypeOut, counterpartyID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// insertDraftTx writes one draft entry of type typ (out for a bill draft, in for an
// asset-sale draft) with its attachment and lines, inside the caller's transaction.
// A source makes the draft unique per asset (manovaspace/falak#624): a second insert
// for the same source writes nothing and reports no error.
func (s *PostgresStore) insertDraftTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, insert DraftInsert, typ string,
	counterpartyID uuid.NullUUID, source *assetDisposalSource) error {
	draftID, err := uuid.Parse(insert.ID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	categoryID, err := nullableUUID(insert.CategoryID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	accountID, err := nullableUUID(insert.AccountID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	providerID, err := nullableUUID(insert.ProviderID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	siteID, err := nullableUUID(insert.SiteID)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	extras, err := encodeExpenseExtras(insert.Extras)
	if err != nil {
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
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
		ReferenceNo:         nullString(insert.ReferenceNo),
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
		if isDuplicateReferenceNoError(err) {
			return ErrDuplicateReferenceNo
		}
		return err
	}
	if inserted == 0 {
		return nil
	}
	if insert.ObjectKey != nil && insert.OriginalFilename != nil && insert.MediaType != nil && insert.FileSize != nil {
		if _, err := s.insertAttachmentTx(ctx, tx, queries, orgID, AttachmentInsert{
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

	var extras json.RawMessage
	if update.SetExtras {
		var encodeErr error
		extras, encodeErr = encodeExpenseExtras(update.Extras)
		if encodeErr != nil {
			return nil, encodeErr
		}
	}
	if err := queries.UpdateDraftExpense(ctx, sqlcgen.UpdateDraftExpenseParams{
		OrgID:               orgID,
		ID:                  update.ID,
		SetTitle:            update.SetTitle,
		Title:               nullString(update.Title),
		SetCategoryID:       update.SetCategoryID,
		CategoryID:          nullUUIDFromPtr(update.CategoryID),
		SetAmount:           update.SetAmount,
		EnteredAmount:       nullString(update.EnteredAmount),
		AmountMinorUnits:    nullString(update.AmountMinorUnits),
		SetQuantity:         update.SetQuantity,
		Quantity:            nullString(update.Quantity),
		QuantityUnit:        nullString(update.QuantityUnit),
		SetNotes:            update.SetNotes,
		Notes:               nullString(update.Notes),
		SetReferenceNo:      update.SetReferenceNo,
		ReferenceNo:         nullString(update.ReferenceNo),
		SetPurchaseAt:       update.SetPurchaseAt,
		PurchaseAt:          nullTime(update.PurchaseAt),
		SetDueOn:            update.SetDueOn,
		DueOn:               nullTime(update.DueOn),
		SetAccount:          update.SetAccount,
		AccountID:           nullUUIDFromPtr(update.AccountID),
		SetProviderID:       update.SetProviderID,
		ProviderID:          nullUUIDFromPtr(update.ProviderID),
		CounterpartyPartyID: draftCounterparty,
		SetSiteID:           update.SetSiteID,
		SiteID:              nullUUIDFromPtr(update.SiteID),
		SetPaidAmount:       update.SetPaidAmount,
		PaidAmount:          nullString(update.PaidAmount),
		SetPaymentMethod:    update.SetPaymentMethod,
		PaymentMethod:       nullString(update.PaymentMethod),
		SetPaidAt:           update.SetPaidAt,
		PaidAt:              nullTime(update.PaidAt),
		SetPaidAll:          update.SetPaidAll,
		PaidAll:             update.PaidAll,
		SetStep:             update.SetStep,
		Step:                int64(update.Step),
		SetExtras:           update.SetExtras,
		Extras:              extras,
	}); err != nil {
		if isDuplicateReferenceNoError(err) {
			return nil, ErrDuplicateReferenceNo
		}
		return nil, err
	}
	if update.SetFile {
		if err := s.finishDraftFileTx(ctx, tx, queries, orgID, update.ID, draftActor(update.Actor, uploaderSubject), update.ObjectKey, update.OriginalFilename, update.MediaType, update.FileSize, update.SHA256); err != nil {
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
	if oldKey.Valid && s.lifecycle != nil {
		if err := s.lifecycle.RetireTx(ctx, tx, oldKey.String); err != nil {
			return sql.NullString{}, err
		}
	}
	if fileSize != nil && s.limits != nil && s.lifecycle == nil {
		if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, *fileSize, StorageBytesUsage); err != nil {
			return sql.NullString{}, err
		}
	}
	return oldKey, nil
}

func (s *PostgresStore) finishDraftFileTx(ctx context.Context, tx *sql.Tx, queries *sqlcgen.Queries, orgID, draftID uuid.UUID, actor string, objectKey, filename, mediaType *string, fileSize *int64, sha256Sum *string) error {
	if objectKey == nil || filename == nil || mediaType == nil || fileSize == nil {
		return nil
	}
	_, err := s.insertAttachmentTx(ctx, tx, queries, orgID, AttachmentInsert{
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
		ReferenceNo:         nullString(post.ReferenceNo),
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
		if isDuplicateReferenceNoError(err) {
			return nil, ErrDuplicateReferenceNo
		}
		if isUniqueViolation(err) {
			return nil, errExpenseCreationKeyTaken
		}
		return nil, err
	}
	if post.SetFile {
		if err := s.finishDraftFileTx(ctx, tx, queries, orgID, post.ID, draftActor(post.Actor, uploaderSubject), post.ObjectKey, post.OriginalFilename, post.MediaType, post.FileSize, post.SHA256); err != nil {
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
	if err := postLedgerEntryWithPaymentsTx(ctx, tx, orgID, post.ID); err != nil {
		return nil, err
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
		if isDuplicateReferenceNoError(err) {
			return nil, ErrDuplicateReferenceNo
		}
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
	if s.lifecycle != nil {
		for _, key := range deletedKeys {
			if err := s.lifecycle.RetireTx(ctx, tx, key); err != nil {
				return nil, err
			}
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
