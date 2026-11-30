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
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const draftStaleAge = 30 * 24 * time.Hour

const draftSelect = `SELECT r.id,r.record_status,r.title,r.category_id::text,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.due_on::text,r.account_id::text,CASE WHEN NULLIF(btrim(pa.holder_name),'') IS NOT NULL AND NULLIF(btrim(pa.bank_name),'') IS NOT NULL THEN pa.holder_name||' — '||pa.bank_name ELSE NULLIF(btrim(pa.label),'') END,r.provider_id::text,rc.name,r.site_id::text,r.draft_paid_amount::text,r.draft_payment_method,r.draft_paid_at,r.draft_paid_all,r.draft_step,r.uploader_subject,''::text,r.original_filename,r.media_type,r.file_size,r.object_key,r.extras,r.created_at,r.updated_at FROM expenses.expenses r LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expenseReferenceJoins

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
		&extras, &item.CreatedAt, &item.UpdatedAt,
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
	conditions := []string{"r.org_id=$1", "r.record_status='draft'", "r.type='out'"}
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
	for i := range items {
		lines, err := loadExpenseLines(ctx, s.db, items[i].ID)
		if err != nil {
			return nil, 0, err
		}
		items[i].Lines = lines
	}
	if err := s.applyDraftNames(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *PostgresStore) Draft(ctx context.Context, id string) (ExpenseDraft, *string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return ExpenseDraft{}, nil, errInvalidExpenseID
	}
	orgID := tenancy.MustOrg(ctx)
	item, key, err := scanDraft(s.db.QueryRowContext(ctx, draftSelect+` WHERE r.org_id=$1 AND r.id=$2 AND r.record_status='draft' AND r.type='out'`, orgID, id), time.Now().UTC())
	if err == sql.ErrNoRows {
		return ExpenseDraft{}, nil, ErrExpenseNotFound
	}
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	lines, err := loadExpenseLines(ctx, s.db, item.ID)
	if err != nil {
		return ExpenseDraft{}, nil, err
	}
	item.Lines = lines
	items := []ExpenseDraft{item}
	if err := s.applyDraftNames(ctx, items); err != nil {
		return ExpenseDraft{}, nil, err
	}
	return items[0], key, nil
}

func (s *PostgresStore) InsertDraft(ctx context.Context, insert DraftInsert) error {
	orgID := tenancy.MustOrg(ctx)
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
	_, err = tx.ExecContext(ctx, `INSERT INTO expenses.expenses(
		id, org_id, type, record_status, posted_at, title, category_id, currency_code, denomination_code,
		entered_amount, amount_minor_units, quantity, quantity_unit, notes, purchase_at, due_on,
		account_id, provider_id, counterparty_party_id, site_id, draft_paid_amount, draft_payment_method, draft_paid_at, draft_paid_all, draft_step,
		uploader_subject, original_filename, media_type, file_size, object_key, extras
	) VALUES (
		$1, $2, 'out', 'draft', NULL, $3, $4, 'IRR', 'toman',
		$5, $6, $7, $8, $9, $10, $11,
		$12, $13, $14, $15, $16, $17, $18, $19, $20,
		$21, $22, $23, $24, $25, $26
	)`,
		draftID, orgID, nullString(insert.Title), categoryID,
		nullString(insert.EnteredAmount), nullString(insert.AmountMinorUnits),
		nullString(insert.Quantity), nullString(insert.QuantityUnit),
		nullString(insert.Notes), nullTime(insert.PurchaseAt), nullTime(insert.DueOn),
		accountID, providerID, counterpartyID, siteID,
		nullString(insert.PaidAmount), nullString(insert.PaymentMethod), nullTime(insert.PaidAt),
		insert.PaidAll, insert.Step,
		insert.UploaderSubject, nullString(insert.OriginalFilename), nullString(insert.MediaType),
		nullInt64(insert.FileSize), nullString(insert.ObjectKey), extras,
	)
	if err != nil {
		return err
	}
	if len(insert.Lines) > 0 {
		if err := replaceExpenseLines(ctx, sqlcgen.New(tx), orgID, draftID, insert.Lines); err != nil {
			return err
		}
	}
	return tx.Commit()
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

	var oldKey sql.NullString
	var oldSize sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT object_key, file_size FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out' FOR UPDATE`, orgID, update.ID).Scan(&oldKey, &oldSize); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrExpenseNotFound
		}
		return nil, err
	}
	if update.SetFile && update.FileSize != nil && s.limits != nil {
		delta := *update.FileSize - oldSize.Int64
		if delta > 0 {
			if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, delta, StorageBytesUsage); err != nil {
				return nil, err
			}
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
	if update.SetFile {
		addSet("original_filename", nullString(update.OriginalFilename))
		addSet("media_type", nullString(update.MediaType))
		addSet("file_size", nullInt64(update.FileSize))
		addSet("object_key", nullString(update.ObjectKey))
	}
	sets = append(sets, "updated_at=now()")
	sqlStmt := `UPDATE expenses.expenses SET ` + strings.Join(sets, ",") + ` WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out'`
	if _, err := tx.ExecContext(ctx, sqlStmt, args...); err != nil {
		return nil, err
	}
	if update.SetLines {
		if err := replaceExpenseLines(ctx, sqlcgen.New(tx), orgID, update.ID, update.Lines); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if update.SetFile && oldKey.Valid {
		if update.ObjectKey == nil || *update.ObjectKey != oldKey.String {
			prev := oldKey.String
			return &prev, nil
		}
	}
	return nil, nil
}

func (s *PostgresStore) PostDraft(ctx context.Context, post DraftPost) error {
	orgID := tenancy.MustOrg(ctx)
	extras, err := encodeExpenseExtras(post.Extras)
	if err != nil {
		return err
	}
	var provNull uuid.NullUUID
	if post.ProviderID != nil {
		provNull = uuid.NullUUID{UUID: *post.ProviderID, Valid: true}
	}
	counterparty, err := s.counterpartyForProvider(ctx, provNull)
	if err != nil {
		return err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var recordStatus, entryType string
	if err := tx.QueryRowContext(ctx, `SELECT record_status, type FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, post.ID).Scan(&recordStatus, &entryType); err != nil {
		if err == sql.ErrNoRows {
			return ErrExpenseNotFound
		}
		return err
	}
	if recordStatus != "draft" || entryType != "out" {
		return ErrExpenseNotFound
	}
	if err := s.isPeriodClosed(ctx, orgID, post.PurchaseAt); err != nil {
		return err
	}
	if err := s.admitExpenseTx(ctx, tx, orgID, nil); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE expenses.expenses SET
		record_status='posted',
		posted_at=now(),
		version=1,
		title=$3,
		category_id=$4,
		entered_amount=$5,
		amount_minor_units=$6,
		quantity=$7,
		quantity_unit=$8,
		notes=$9,
		purchase_at=$10,
		due_on=$11,
		account_id=$12,
		provider_id=$13,
		counterparty_party_id=$14,
		site_id=$15,
		extras=$16,
		creation_key=$17,
		creation_hash=$18,
		draft_paid_amount=NULL,
		draft_payment_method=NULL,
		draft_paid_at=NULL,
		draft_paid_all=false,
		draft_step=0,
		updated_at=now()
	WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out'`,
		orgID, post.ID, nullString(post.Title), post.CategoryID,
		post.EnteredAmount, post.AmountMinorUnits,
		nullString(post.Quantity), nullString(post.QuantityUnit),
		nullString(post.Notes), post.PurchaseAt, nullTime(post.DueOn),
		optionalUUIDArg(post.AccountID), optionalUUIDArg(post.ProviderID), counterparty, optionalUUIDArg(post.SiteID),
		extras, nullString(post.CreationKey), nullString(post.CreationHash),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return errExpenseCreationKeyTaken
		}
		return err
	}
	queries := s.queries.WithTx(tx)
	if err := replaceExpenseLines(ctx, queries, orgID, post.ID, post.Lines); err != nil {
		return err
	}
	if post.InitialPayment != nil {
		var paymentSite uuid.NullUUID
		if post.SiteID != nil {
			paymentSite = uuid.NullUUID{UUID: *post.SiteID, Valid: true}
		}
		if err := queries.InsertInitialPayment(ctx, sqlcgen.InsertInitialPaymentParams{
			ID: uuid.New(), OrgID: nullableOrg(orgID), ExpenseID: post.ID,
			EnteredAmount: post.InitialPayment.EnteredAmount, AmountMinorUnits: post.InitialPayment.AmountMinorUnits,
			PaidAt: post.InitialPayment.PaidAt.UTC(), Method: post.InitialPayment.Method,
			RecordedBySubject: post.Actor, SiteID: paymentSite,
		}); err != nil {
			return err
		}
	}
	created, err := expenseSnapshotTx(ctx, tx, orgID, post.ID)
	if err != nil {
		return err
	}
	if _, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        post.ID,
		Action:          revisions.ActionCreated,
		Actor:           post.Actor,
		After:           created,
		RecordUnchanged: true,
	}); err != nil {
		return mapRecorderError(err)
	}
	expensePayload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: post.ID.String(),
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterExpenses, 1, uuid.NewString(), metering.SubjectExpensesCreated, expensePayload); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) DeleteDraft(ctx context.Context, id uuid.UUID, actor string) (*string, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		title, categoryID, enteredAmount, originalFilename, objectKey sql.NullString
		uploaderSubject                                               string
		createdAt, updatedAt                                          time.Time
	)
	err = tx.QueryRowContext(ctx, `SELECT title, category_id::text, entered_amount::text, uploader_subject, original_filename, object_key, created_at, updated_at FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out' FOR UPDATE`, orgID, id).Scan(
		&title, &categoryID, &enteredAmount, &uploaderSubject, &originalFilename, &objectKey, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrExpenseNotFound
	}
	if err != nil {
		return nil, err
	}
	before := map[string]any{
		"id":                id.String(),
		"uploader_subject":  uploaderSubject,
		"created_at":        createdAt.UTC().Format(time.RFC3339Nano),
		"updated_at":        updatedAt.UTC().Format(time.RFC3339Nano),
		"title":             optionalStringPointer(title),
		"category_id":       optionalStringPointer(categoryID),
		"entered_amount":    optionalStringPointer(enteredAmount),
		"original_filename": optionalStringPointer(originalFilename),
	}
	beforeJSON, err := json.Marshal(before)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.expense_audit(org_id, actor_subject, action, target_type, target_id, before) VALUES($1, $2, 'draft.deleted', 'expense_draft', $3, $4::jsonb)`,
		orgID, actor, id, string(beforeJSON),
	); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM expenses.expenses WHERE org_id=$1 AND id=$2 AND record_status='draft' AND type='out'`, orgID, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return optionalStringPointer(objectKey), nil
}
