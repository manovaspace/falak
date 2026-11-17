package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-message-bus"
	orbit "github.com/manovaspace/orbit-observability"
)

// PostgresStore is the Store implementation. Every SQL statement, transaction,
// and row lock the receipts module uses lives in this file.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	identity Identity
	// limits refuses a receipt or a stored file the plan has no room for. nil
	// admits every write; the production wiring always sets it (WithLimits).
	limits planlimits.Limits
}

func NewPostgresStore(db *sql.DB, identityClient Identity) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db), identity: identityClient}
}

// WithLimits sets the plan limit port the receipt writes check. It returns the
// store so the wiring reads in one expression.
func (s *PostgresStore) WithLimits(limits planlimits.Limits) *PostgresStore {
	s.limits = limits
	return s
}

// receiptPaidLateral derives the paid Rial total once per receipt so listing,
// counting, and status filtering share one definition. The payment rows are
// correlated to the receipt's organization, so a ledger row cannot contribute
// to another organization's receipt.
const receiptPaidLateral = ` LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipts.receipt_payments p WHERE p.org_id=r.org_id AND p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`

const receiptCountFrom = ` FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + receiptPaidLateral

// Display names are resolved through the identity port, never by joining
// identity tables. The empty string keeps the column positions stable.
// receiptReferenceJoins resolves the payer account and receiver names. Both
// joins match on (org_id, id), so a row from another organization never names
// a receipt. A receipt with no payer or receiver gets NULL names.
const receiptReferenceJoins = ` LEFT JOIN receipts.bank_accounts pa ON pa.org_id=r.org_id AND pa.id=r.payer_account_id LEFT JOIN receipts.receivers rc ON rc.org_id=r.org_id AND rc.id=r.receiver_id`

const receiptSelect = `SELECT r.id,r.title,r.category_id,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.uploader_subject,''::text,r.original_filename,r.media_type,r.file_size,r.created_at,r.object_key,r.due_on::text,COALESCE(pay.paid,0)::text,r.extras,r.payer_account_id::text,pa.holder_name||' — '||pa.bank_name,r.receiver_id::text,rc.name,r.version FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + receiptReferenceJoins + receiptPaidLateral

const paymentSelect = `SELECT p.id,p.receipt_id,p.entered_amount::text,p.amount_minor_units::text,p.paid_at,p.recorded_at,p.method,p.reference,p.note,p.recorded_by_subject,''::text,p.voided_at,p.voided_by_subject,p.void_reason,COALESCE(p.request_hash,'')::text FROM receipts.receipt_payments p`

// scopeReceiptWhere appends the organization from the request context to a
// filter fragment built by the HTTP layer. The caller's argument slice is not
// reused, so its placeholder numbering stays intact. Receipt filters are
// written against the r alias used by the count, list, and export queries.
func scopeReceiptWhere(where string, args []any, orgID uuid.UUID) (string, []any) {
	args = append(append([]any{}, args...), orgID)
	condition := fmt.Sprintf("r.org_id=$%d", len(args))
	if where == "" {
		return " WHERE " + condition, args
	}
	return where + " AND " + condition, args
}

// displayNames resolves each subject once for a page of rows. A nil port keeps
// the empty names (unit tests that only exercise amount rules).
func (s *PostgresStore) displayNames(ctx context.Context, subjects []string) (map[string]string, error) {
	if s.identity == nil {
		return map[string]string{}, nil
	}
	return s.identity.DisplayNames(ctx, subjects)
}

func (s *PostgresStore) applyReceiptNames(ctx context.Context, items []Receipt) error {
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

func (s *PostgresStore) applyPaymentNames(ctx context.Context, payments []Payment) error {
	subjects := make([]string, 0, len(payments))
	for _, payment := range payments {
		subjects = append(subjects, payment.RecordedBySubject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range payments {
		payments[i].RecordedByName = names[payments[i].RecordedBySubject]
	}
	return nil
}

func (s *PostgresStore) Categories(ctx context.Context, includeInactive bool) ([]ReceiptCategory, error) {
	org := nullableOrg(tenancy.MustOrg(ctx))
	if includeInactive {
		rows, err := s.queries.ListAllReceiptCategories(ctx, org)
		if err != nil {
			return nil, err
		}
		list := make([]ReceiptCategory, 0, len(rows))
		for _, row := range rows {
			list = append(list, ReceiptCategory{
				ID:        row.ID.String(),
				Slug:      row.Slug,
				NameFA:    row.NameFa,
				NameEN:    row.NameEn,
				SortOrder: int(row.SortOrder),
				IsActive:  row.IsActive,
			})
		}
		return list, nil
	}

	rows, err := s.queries.ListReceiptCategories(ctx, org)
	if err != nil {
		return nil, err
	}
	list := make([]ReceiptCategory, 0, len(rows))
	for _, row := range rows {
		list = append(list, ReceiptCategory{
			ID:        row.ID.String(),
			Slug:      row.Slug,
			NameFA:    row.NameFa,
			NameEN:    row.NameEn,
			SortOrder: int(row.SortOrder),
			IsActive:  true,
		})
	}
	return list, nil
}

func (s *PostgresStore) CategoryActive(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.queries.ReceiptCategoryActive(ctx, sqlcgen.ReceiptCategoryActiveParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
}

func (s *PostgresStore) CategoryNames(ctx context.Context, id uuid.UUID) (string, string, error) {
	row, err := s.queries.ReceiptCategoryNames(ctx, sqlcgen.ReceiptCategoryNamesParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
	if err != nil {
		return "", "", err
	}
	return row.NameFa, row.NameEn, nil
}

func (s *PostgresStore) InsertReceiptCategory(ctx context.Context, insert ReceiptCategoryInsert) (ReceiptCategory, error) {
	org := tenancy.MustOrg(ctx)
	var id uuid.UUID
	var err error
	if insert.ID == "" {
		id = uuid.New()
	} else {
		id, err = uuid.Parse(insert.ID)
		if err != nil {
			return ReceiptCategory{}, err
		}
	}
	maxOrder, err := s.queries.MaxReceiptCategorySortOrder(ctx, nullableOrg(org))
	if err != nil {
		return ReceiptCategory{}, err
	}
	sortOrder := maxOrder + 1
	if insert.SortOrder > 0 {
		sortOrder = int32(insert.SortOrder)
	}
	row, err := s.queries.InsertReceiptCategory(ctx, sqlcgen.InsertReceiptCategoryParams{
		ID:        id,
		OrgID:     nullableOrg(org),
		Slug:      insert.Slug,
		NameFa:    insert.NameFA,
		NameEn:    insert.NameEN,
		SortOrder: sortOrder,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ReceiptCategory{}, ErrReceiptCategoryConflict
		}
		return ReceiptCategory{}, err
	}
	return ReceiptCategory{
		ID:        row.ID.String(),
		Slug:      row.Slug,
		NameFA:    row.NameFa,
		NameEN:    row.NameEn,
		SortOrder: int(row.SortOrder),
		IsActive:  row.IsActive,
	}, nil
}

func (s *PostgresStore) UpdateReceiptCategory(ctx context.Context, update ReceiptCategoryUpdate) (ReceiptCategory, error) {
	org := tenancy.MustOrg(ctx)
	if update.SetActive {
		if err := s.queries.SetReceiptCategoryActive(ctx, sqlcgen.SetReceiptCategoryActiveParams{
			ID:       update.ID,
			OrgID:    nullableOrg(org),
			IsActive: update.Active,
		}); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ReceiptCategory{}, ErrReceiptCategoryNotFound
			}
			return ReceiptCategory{}, err
		}
	}
	row, err := s.queries.UpdateReceiptCategoryNames(ctx, sqlcgen.UpdateReceiptCategoryNamesParams{
		ID:     update.ID,
		OrgID:  nullableOrg(org),
		NameFa: nullString(update.NameFA),
		NameEn: nullString(update.NameEN),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ReceiptCategory{}, ErrReceiptCategoryNotFound
		}
		if isUniqueViolation(err) {
			return ReceiptCategory{}, ErrReceiptCategoryConflict
		}
		return ReceiptCategory{}, err
	}
	return ReceiptCategory{
		ID:        row.ID.String(),
		Slug:      row.Slug,
		NameFA:    row.NameFa,
		NameEN:    row.NameEn,
		SortOrder: int(row.SortOrder),
		IsActive:  row.IsActive,
	}, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *PostgresStore) CountReceipts(ctx context.Context, where string, args []any) (int, error) {
	where, args = scopeReceiptWhere(where, args, tenancy.MustOrg(ctx))
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+receiptCountFrom+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListReceipts(ctx context.Context, query ReceiptListQuery) ([]Receipt, error) {
	where, args := scopeReceiptWhere(query.Where, query.Args, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, receiptSelect+where+query.Order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]Receipt, 0)
	today := todayTehran(time.Now())
	for rows.Next() {
		item, _, err := scanReceipt(rows)
		if err != nil {
			return nil, err
		}
		deriveReceiptForDay(&item, today)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the connection before resolving names: the identity port may use
	// the same pool, including a one-connection test pool.
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := s.applyReceiptNames(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

// Receipt returns the full read model and returns ErrReceiptNotFound when the
// row is missing, so the HTTP layer keeps mapping a missing receipt to 404.
func (s *PostgresStore) Receipt(ctx context.Context, id string) (Receipt, *string, error) {
	item, key, err := loadReceipt(ctx, s.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Receipt{}, nil, ErrReceiptNotFound
	}
	if err != nil {
		return Receipt{}, nil, err
	}
	items := []Receipt{item}
	if err := s.applyReceiptNames(ctx, items); err != nil {
		return Receipt{}, nil, err
	}
	item = items[0]
	if err := s.applyPaymentNames(ctx, item.Payments); err != nil {
		return Receipt{}, nil, err
	}
	return item, key, nil
}

// ReceiptByCreationKey resolves a create's idempotency key inside the caller's
// organization. The lookup is scoped by org_id, so another organization's key
// is never visible here.
func (s *PostgresStore) ReceiptByCreationKey(ctx context.Context, key string) (string, string, bool, error) {
	var receiptID, creationHash string
	err := s.db.QueryRowContext(ctx, `SELECT id::text,COALESCE(creation_hash,'') FROM receipts.receipts WHERE org_id=$1 AND creation_key=$2`, tenancy.MustOrg(ctx), key).Scan(&receiptID, &creationHash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return receiptID, creationHash, true, nil
}

func (s *PostgresStore) InsertReceipt(ctx context.Context, input ReceiptInsert) error {
	// The receipt and its optional first payment commit together. A create-time
	// payment has no idempotency key: NULL is the absence of one, not a value.
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	receiptID, err := uuid.Parse(input.ID)
	if err != nil {
		return err
	}
	categoryID, err := uuid.Parse(input.CategoryID)
	if err != nil {
		return err
	}
	payerAccountID, err := nullableUUID(input.PayerAccountID)
	if err != nil {
		return err
	}
	receiverID, err := nullableUUID(input.ReceiverID)
	if err != nil {
		return err
	}
	extras, err := encodeReceiptExtras(input.Extras)
	if err != nil {
		return err
	}
	// The plan check runs before the write and counts under the subscription
	// lock, so the receipt and the file it stores are admitted or refused together.
	if err := s.admitReceiptTx(ctx, tx, orgID, input.FileSize); err != nil {
		return err
	}
	queries := s.queries.WithTx(tx)
	if err := queries.InsertReceipt(ctx, sqlcgen.InsertReceiptParams{
		ID: receiptID, OrgID: nullableOrg(orgID), Title: nullString(input.Title), CategoryID: categoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: nullString(input.Quantity), QuantityUnit: nullString(input.QuantityUnit), Notes: nullString(input.Notes),
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: nullString(input.OriginalFilename), MediaType: nullString(input.MediaType),
		FileSize: nullInt64(input.FileSize), ObjectKey: nullString(input.ObjectKey), DueOn: nullTime(input.DueOn),
		Extras: extras, PayerAccountID: payerAccountID, ReceiverID: receiverID,
	}); err != nil {
		return err
	}
	// The creation key is written in the same transaction as the receipt. The
	// unique index on (org_id, creation_key) rejects a concurrent create with the
	// same key, which then rolls back with its own receipt and usage row.
	if input.CreationKey != nil && input.CreationHash != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE receipts.receipts SET creation_key=$3,creation_hash=$4 WHERE org_id=$1 AND id=$2`, orgID, receiptID, *input.CreationKey, *input.CreationHash); err != nil {
			if isUniqueViolation(err) {
				return errReceiptCreationKeyTaken
			}
			return err
		}
	}
	if input.InitialPayment != nil {
		if err := queries.InsertInitialPayment(ctx, sqlcgen.InsertInitialPaymentParams{
			ID: uuid.New(), OrgID: nullableOrg(orgID), ReceiptID: receiptID,
			EnteredAmount: input.InitialPayment.EnteredAmount, AmountMinorUnits: input.InitialPayment.AmountMinorUnits,
			PaidAt: input.InitialPayment.PaidAt.UTC(), Method: input.InitialPayment.Method,
			RecordedBySubject: input.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	if err := replaceReceiptLines(ctx, queries, orgID, receiptID, input.Lines); err != nil {
		return err
	}
	// Revision 1 is the receipt as created; the version column defaults to 1.
	created, err := receiptSnapshotTx(ctx, tx, orgID, receiptID)
	if err != nil {
		return err
	}
	if err := insertRevision(ctx, tx, orgID, receiptID, revisionRow{
		Revision: 1, Action: revisions.ActionCreated, Actor: input.UploaderSubject, Snapshot: created,
	}); err != nil {
		return err
	}
	receiptPayload := metering.ReceiptsCreatedPayload{
		OrgID:     orgID.String(),
		ReceiptID: input.ID,
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterReceipts, 1, uuid.NewString(), metering.SubjectReceiptsCreated, receiptPayload); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) UpdateReceipt(ctx context.Context, update ReceiptUpdate) error {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := applyReceiptUpdate(ctx, tx, orgID, update, revisionEntry{
		Action: revisions.ActionUpdated, Actor: update.Actor,
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// applyReceiptUpdate writes one edit inside tx. It locks the receipt, refuses a
// stale expected version and a total below the paid sum, writes the edit, and
// appends a revision when the stored state changed. It reports whether a
// revision was appended: an edit that changes nothing appends none and leaves
// the version where it was.
func applyReceiptUpdate(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, update ReceiptUpdate, entry revisionEntry) (bool, error) {
	// The lock serializes edits and payments on this receipt: a payment cannot
	// land between the paid sum and the update, and two edits cannot both pass
	// the version check. It also confirms the row exists after the handler's read.
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM receipts.receipts WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, update.ID).Scan(&version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrReceiptNotFound
		}
		return false, err
	}
	if update.ExpectedVersion != nil && *update.ExpectedVersion != version {
		return false, ErrReceiptVersionConflict
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipts.receipt_payments WHERE org_id=$1 AND receipt_id=$2 AND voided_at IS NULL`, orgID, update.ID).Scan(&paidMinor); err != nil {
		return false, err
	}
	if err := checkTotalCoversPaid(update.AmountMinorUnits, paidMinor); err != nil {
		return false, err
	}
	before, err := receiptSnapshotTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return false, err
	}
	if err := writeReceiptUpdate(ctx, tx, orgID, update); err != nil {
		return false, err
	}
	after, err := receiptSnapshotTx(ctx, tx, orgID, update.ID)
	if err != nil {
		return false, err
	}
	changes := revisions.Diff(before, after)
	if len(changes) == 0 {
		return false, nil
	}
	entry.Changes = changes
	entry.Snapshot = after
	if _, err := appendRevision(ctx, tx, orgID, update.ID, before, entry); err != nil {
		return false, err
	}
	return true, nil
}

// writeReceiptUpdate writes the receipt's edited columns, extras and lines
// inside the caller's transaction, which already holds the receipt lock.
func writeReceiptUpdate(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, update ReceiptUpdate) error {
	var quantity, unit any
	if update.Quantity != nil {
		quantity = *update.Quantity
	}
	if update.QuantityUnit != nil {
		unit = *update.QuantityUnit
	}
	args := []any{update.ID, update.Title, update.CategoryID, update.EnteredAmount, update.AmountMinorUnits, quantity, unit, update.Notes, update.PurchaseAt}
	optionalSetClause := ""
	if update.SetDueOn {
		var dueOn any
		if update.DueOn != nil {
			dueOn = *update.DueOn
		}
		args = append(args, dueOn)
		optionalSetClause = fmt.Sprintf(",due_on=$%d", len(args))
	}
	if update.SetPayerAccount {
		args = append(args, optionalUUIDArg(update.PayerAccountID))
		optionalSetClause += fmt.Sprintf(",payer_account_id=$%d", len(args))
	}
	if update.SetReceiverID {
		args = append(args, optionalUUIDArg(update.ReceiverID))
		optionalSetClause += fmt.Sprintf(",receiver_id=$%d", len(args))
	}
	args = append(args, orgID)
	updateSQL := `UPDATE receipts.receipts SET title=$2,category_id=$3,entered_amount=$4,amount_minor_units=$5,quantity=$6,quantity_unit=$7,notes=$8,purchase_at=$9` + optionalSetClause + `,updated_at=now() WHERE id=$1 AND org_id=` + fmt.Sprintf("$%d", len(args))
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
		return err
	}
	if update.SetExtras {
		extras, err := encodeReceiptExtras(update.Extras)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts.receipts SET extras=$3,updated_at=now() WHERE id=$1 AND org_id=$2`, update.ID, orgID, extras); err != nil {
			return err
		}
	}
	if update.SetLines {
		if err := replaceReceiptLines(ctx, sqlcgen.New(tx), orgID, update.ID, update.Lines); err != nil {
			return err
		}
	}
	return nil
}

// ExportReceipts opens the filtered export cursor. The returned stream reads
// one row at a time under socket backpressure and aborts chunked transmission
// on a read error, so a partial CSV cannot end successfully.
func (s *PostgresStore) ExportReceipts(ctx context.Context, where string, args []any) (io.ReadCloser, error) {
	where, args = scopeReceiptWhere(where, args, tenancy.MustOrg(ctx))
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,COALESCE(r.title,''),c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,COALESCE(r.quantity::text,''),COALESCE(r.quantity_unit,''),COALESCE(r.notes,''),r.purchase_at,r.uploader_subject,COALESCE(r.original_filename,''),COALESCE(r.due_on::text,''),COALESCE(pay.paid,0)::text FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.org_id=r.org_id AND c.id=r.category_id LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipts.receipt_payments p WHERE p.org_id=r.org_id AND p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`+where+` ORDER BY r.purchase_at DESC,r.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	return &receiptCSVStream{rows: rows, ctx: ctx, today: todayTehran(time.Now())}, nil
}

// RecordPayment adds a payment to the receipt ledger.
//
// The idempotency key is resolved before the balance check so a retried request
// returns the payment that already succeeded even when the receipt is now full.
// A key owned by another receipt is a conflict, never a replay. Otherwise the
// receipt row is locked, the voided-excluded sum is read, and the insert commits
// only when the sum still fits under the total; the balance check repeats the
// key lookup inside the lock so a duplicate that waited while the first request
// committed still returns that payment instead of an overpayment. Concurrent
// callers therefore serialize on the receipt row and cannot overpay it.
func (s *PostgresStore) RecordPayment(ctx context.Context, in PaymentRecord) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	requestHash := paymentRequestHash(in.ReceiptID, in.EnteredAmount, in.AmountMinorUnits, in.Method)
	if in.IdempotencyKey != "" {
		existing, err := paymentForReceipt(ctx, s.db, orgID, in.IdempotencyKey, in.ReceiptID)
		if err == nil {
			if err := checkReplayHash(existing, requestHash); err != nil {
				return Payment{}, err
			}
			return s.paymentWithName(ctx, existing)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Payment{}, err
		}
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var totalMinor string
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM receipts.receipts WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, in.ReceiptID).Scan(&totalMinor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrReceiptNotFound
		}
		return Payment{}, err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipts.receipt_payments WHERE org_id=$1 AND receipt_id=$2 AND voided_at IS NULL`, orgID, in.ReceiptID).Scan(&paidMinor); err != nil {
		return Payment{}, err
	}
	var overpayment *OverpaymentError
	if err := checkPaymentFits(totalMinor, paidMinor, in.AmountMinorUnits); err != nil {
		// The pre-check can miss a concurrent duplicate that committed while this
		// request waited for the lock. Resolve the key against the locked state
		// before reporting an overpayment.
		if errors.As(err, &overpayment) && in.IdempotencyKey != "" {
			existing, keyErr := paymentForReceipt(ctx, tx, orgID, in.IdempotencyKey, in.ReceiptID)
			if keyErr == nil {
				if hashErr := checkReplayHash(existing, requestHash); hashErr != nil {
					return Payment{}, hashErr
				}
				if commitErr := tx.Commit(); commitErr != nil {
					return Payment{}, commitErr
				}
				return s.paymentWithName(ctx, existing)
			}
			if !errors.Is(keyErr, sql.ErrNoRows) {
				return Payment{}, keyErr
			}
		}
		return Payment{}, err
	}

	var insertedID string
	err = tx.QueryRowContext(ctx, `INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,idempotency_key,request_hash)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (org_id, idempotency_key) DO NOTHING RETURNING id`,
		uuid.NewString(), orgID, in.ReceiptID, in.EnteredAmount, in.AmountMinorUnits, in.PaidAt, in.Method, in.Reference, in.Note, in.ActorSubject, nullableKey(in.IdempotencyKey), requestHash).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) && in.IdempotencyKey != "" {
		// A concurrent request with the same key won the insert. Return its row
		// when it belongs to this receipt; a key owned by another receipt is a
		// conflict, never a cross-receipt response. The lookup is scoped to the
		// organization, so a key held by another organization is a conflict
		// without reading that organization's payment.
		existing, findErr := paymentForReceipt(ctx, tx, orgID, in.IdempotencyKey, in.ReceiptID)
		if errors.Is(findErr, sql.ErrNoRows) {
			return Payment{}, ErrIdempotencyKeyConflict
		}
		if findErr != nil {
			return Payment{}, findErr
		}
		if err := checkReplayHash(existing, requestHash); err != nil {
			return Payment{}, err
		}
		if err := tx.Commit(); err != nil {
			return Payment{}, err
		}
		return s.paymentWithName(ctx, existing)
	}
	if err != nil {
		return Payment{}, err
	}
	// The payment is not part of the editable snapshot, so the snapshot is
	// unchanged; the revision records the payment in its details and bumps the version.
	receiptUUID, err := uuid.Parse(in.ReceiptID)
	if err != nil {
		return Payment{}, errInvalidReceiptID
	}
	snapshot, err := receiptSnapshotTx(ctx, tx, orgID, receiptUUID)
	if err != nil {
		return Payment{}, err
	}
	if _, err := appendRevision(ctx, tx, orgID, receiptUUID, snapshot, revisionEntry{
		Action: revisions.ActionPaymentRecorded, Actor: in.ActorSubject, Snapshot: snapshot,
		Details: map[string]any{"payment_id": insertedID, "entered_amount": in.EnteredAmount, "amount_minor_units": in.AmountMinorUnits, "method": in.Method},
	}); err != nil {
		return Payment{}, err
	}
	payment := Payment{
		ID:                insertedID,
		ReceiptID:         in.ReceiptID,
		EnteredAmount:     in.EnteredAmount,
		AmountMinorUnits:  in.AmountMinorUnits,
		PaidAt:            in.PaidAt,
		Method:            in.Method,
		Reference:         in.Reference,
		RecordedBySubject: in.ActorSubject,
	}
	created, err := paymentCreatedEvent(orgID, payment)
	if err != nil {
		return Payment{}, err
	}
	succeeded, err := paymentSucceededEvent(orgID, payment)
	if err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentCreatedSubject, created); err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentSucceededSubject, succeeded); err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return s.payment(ctx, insertedID)
}

// Payment lifecycle subjects from ADR-048. `receipts.payment.recorded` and
// `receipts.payment.voided` are withdrawn and must not be published: a receipt
// is not a payment.
const (
	PaymentCreatedSubject   = "payments.payment.created"
	PaymentSucceededSubject = "payments.payment.succeeded"
	PaymentFailedSubject    = "payments.payment.failed"
	PaymentRefundedSubject  = "payments.payment.refunded"

	paymentEventSource  = "falak"
	paymentEventVersion = "1"
	// paymentCurrency is the only currency the receipts ledger records.
	paymentCurrency = "IRR"
)

// The payload types are the complete version 1 contract. A key is added only
// by the contract's versioning rule, never silently.
type (
	paymentCreatedPayload struct {
		PaymentID string `json:"payment_id"`
		OrgID     string `json:"org_id"`
		Amount    string `json:"amount"`
		Currency  string `json:"currency"`
		Method    string `json:"method"`
	}
	paymentSucceededPayload struct {
		PaymentID   string    `json:"payment_id"`
		OrgID       string    `json:"org_id"`
		ProviderRef string    `json:"provider_ref"`
		PaidAt      time.Time `json:"paid_at"`
	}
	paymentFailedPayload struct {
		PaymentID  string `json:"payment_id"`
		OrgID      string `json:"org_id"`
		ReasonCode string `json:"reason_code"`
	}
	paymentRefundedPayload struct {
		PaymentID string `json:"payment_id"`
		OrgID     string `json:"org_id"`
		RefundID  string `json:"refund_id"`
		Amount    string `json:"amount"`
	}
)

// paymentCreatedEvent is the fact that the payment row exists.
func paymentCreatedEvent(orgID uuid.UUID, payment Payment) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentCreatedSubject, payment.ID, paymentCreatedPayload{
		PaymentID: payment.ID,
		OrgID:     orgID.String(),
		Amount:    payment.AmountMinorUnits,
		Currency:  paymentCurrency,
		Method:    payment.Method,
	})
}

// paymentSucceededEvent is the fact that the payment was confirmed. Falak
// records confirmed receipts, so a recorded payment has already succeeded.
func paymentSucceededEvent(orgID uuid.UUID, payment Payment) (messagebus.Envelope, error) {
	var providerRef string
	if payment.Reference != nil {
		providerRef = *payment.Reference
	}
	return paymentEnvelope(PaymentSucceededSubject, payment.ID, paymentSucceededPayload{
		PaymentID:   payment.ID,
		OrgID:       orgID.String(),
		ProviderRef: providerRef,
		PaidAt:      payment.PaidAt.UTC(),
	})
}

// paymentFailedEvent reports a declined or timed-out payment. No Falak path
// records a failure yet; the constructor keeps the lifecycle contract complete.
func paymentFailedEvent(orgID uuid.UUID, paymentID, reasonCode string) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentFailedSubject, paymentID, paymentFailedPayload{
		PaymentID:  paymentID,
		OrgID:      orgID.String(),
		ReasonCode: reasonCode,
	})
}

// paymentRefundedEvent reports a settled refund. Voiding a payment refunds its
// full amount, and the refund id is the voided payment's own id.
func paymentRefundedEvent(orgID uuid.UUID, paymentID, refundID, amount string) (messagebus.Envelope, error) {
	return paymentEnvelope(PaymentRefundedSubject, paymentID, paymentRefundedPayload{
		PaymentID: paymentID,
		OrgID:     orgID.String(),
		RefundID:  refundID,
		Amount:    amount,
	})
}

// paymentEnvelope assembles the ADR-048 envelope. The payment id is the
// correlation id so every event for one payment shares an ordering key, and
// the idempotency key stays stable across redelivery and re-emission.
func paymentEnvelope(subject, paymentID string, payload any) (messagebus.Envelope, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return messagebus.Envelope{}, err
	}
	env, err := messagebus.NewEnvelope(subject, data, paymentEventSource, paymentEventVersion)
	if err != nil {
		return messagebus.Envelope{}, err
	}
	env.CorrelationID = paymentID
	env.Metadata["idempotency_key"] = paymentID + ":" + subject
	return env, nil
}

// VoidPayment marks one payment as voided and appends a payment_voided revision.
// The receipt row is locked first so the version bump serializes with edits and
// other payments; the append-only trigger allows exactly one void per row. The
// update and the already-voided probe are scoped to the caller's organization.
func (s *PostgresStore) VoidPayment(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	receiptUUID, err := uuid.Parse(receiptID)
	if err != nil {
		return Payment{}, errInvalidReceiptID
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var lockedVersion int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM receipts.receipts WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, receiptUUID).Scan(&lockedVersion); err != nil {
		// A payment on a missing receipt reads as a missing payment, as it always has.
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrPaymentNotFound
		}
		return Payment{}, err
	}

	// The update returns the fields the event needs, so the transaction never
	// reads through s.db while it holds a connection. Reading outside the
	// transaction here would deadlock a single-connection pool.
	var (
		voidedID    string
		amountMinor string
	)
	err = tx.QueryRowContext(ctx, `UPDATE receipts.receipt_payments SET voided_at=now(),voided_by_subject=$4,void_reason=$5 WHERE org_id=$1 AND id=$2 AND receipt_id=$3 AND voided_at IS NULL RETURNING id,amount_minor_units`,
		orgID, paymentID, receiptID, actor, reason).Scan(&voidedID, &amountMinor)
	if errors.Is(err, sql.ErrNoRows) {
		var alreadyVoided *time.Time
		err := tx.QueryRowContext(ctx, `SELECT voided_at FROM receipts.receipt_payments WHERE org_id=$1 AND id=$2 AND receipt_id=$3`, orgID, paymentID, receiptID).Scan(&alreadyVoided)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return Payment{}, ErrPaymentNotFound
		case err != nil:
			return Payment{}, err
		default:
			return Payment{}, ErrPaymentAlreadyVoided
		}
	}
	if err != nil {
		return Payment{}, err
	}
	snapshot, err := receiptSnapshotTx(ctx, tx, orgID, receiptUUID)
	if err != nil {
		return Payment{}, err
	}
	if _, err := appendRevision(ctx, tx, orgID, receiptUUID, snapshot, revisionEntry{
		Action: revisions.ActionPaymentVoided, Actor: actor, Snapshot: snapshot,
		Details: map[string]any{"payment_id": voidedID, "amount_minor_units": amountMinor, "reason": reason},
	}); err != nil {
		return Payment{}, err
	}
	refunded, err := paymentRefundedEvent(orgID, voidedID, voidedID, amountMinor)
	if err != nil {
		return Payment{}, err
	}
	if err := outbox.Insert(ctx, tx, PaymentRefundedSubject, refunded); err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return s.payment(ctx, voidedID)
}

func (s *PostgresStore) payment(ctx context.Context, id string) (Payment, error) {
	payment, err := scanPayment(s.db.QueryRowContext(ctx, paymentSelect+` WHERE p.org_id=$1 AND p.id=$2`, tenancy.MustOrg(ctx), id))
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrPaymentNotFound
	}
	if err != nil {
		return Payment{}, err
	}
	return s.paymentWithName(ctx, payment)
}

// paymentWithName resolves the recorder's display name through the identity
// port. Callers must not hold a transaction: the port may use the same pool.
func (s *PostgresStore) paymentWithName(ctx context.Context, payment Payment) (Payment, error) {
	names, err := s.displayNames(ctx, []string{payment.RecordedBySubject})
	if err != nil {
		return Payment{}, err
	}
	payment.RecordedByName = names[payment.RecordedBySubject]
	return payment, nil
}

func scanReceipt(scanner interface{ Scan(...any) error }) (Receipt, *string, error) {
	var item Receipt
	var objectKey *string
	var extras json.RawMessage
	var payerID, payerName, receiverID, receiverName sql.NullString
	err := scanner.Scan(&item.ID, &item.Title, &item.CategoryID, &item.CategoryNameFA, &item.CategoryNameEN, &item.CurrencyCode, &item.Denomination, &item.EnteredAmount, &item.AmountMinorUnits, &item.Quantity, &item.QuantityUnit, &item.Notes, &item.PurchaseAt, &item.UploaderSubject, &item.UploaderName, &item.OriginalFilename, &item.MediaType, &item.FileSize, &item.CreatedAt, &objectKey, &item.DueOn, &item.PaidMinorUnits, &extras, &payerID, &payerName, &receiverID, &receiverName, &item.Version)
	if err != nil {
		return item, objectKey, err
	}
	item.PayerAccountID = optionalStringPointer(payerID)
	item.PayerAccountName = optionalStringPointer(payerName)
	item.ReceiverID = optionalStringPointer(receiverID)
	item.ReceiverName = optionalStringPointer(receiverName)
	item.Extras, err = decodeReceiptExtras(extras)
	item.CurrencyLabel = "Rial"
	return item, objectKey, err
}

// loadReceipt is the full read model: derived amounts plus the payment ledger,
// oldest payment first. It returns the storage object key alongside the
// receipt, and sql.ErrNoRows when the receipt does not exist in the caller's
// organization.
func loadReceipt(ctx context.Context, db *sql.DB, id string) (Receipt, *string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Receipt{}, nil, errInvalidReceiptID
	}
	orgID := tenancy.MustOrg(ctx)
	item, key, err := scanReceipt(db.QueryRowContext(ctx, receiptSelect+` WHERE r.org_id=$1 AND r.id=$2`, orgID, id))
	if err != nil {
		return Receipt{}, nil, err
	}
	deriveReceipt(&item, time.Now())
	payments, err := loadPayments(ctx, db, item.ID)
	if err != nil {
		return Receipt{}, nil, err
	}
	item.Payments = payments
	lines, err := loadReceiptLines(ctx, db, item.ID)
	if err != nil {
		return Receipt{}, nil, err
	}
	item.Lines = lines
	return item, key, nil
}

func loadPayments(ctx context.Context, db *sql.DB, receiptID string) ([]Payment, error) {
	rows, err := db.QueryContext(ctx, paymentSelect+` WHERE p.org_id=$1 AND p.receipt_id=$2 ORDER BY p.paid_at,p.recorded_at,p.id`, tenancy.MustOrg(ctx), receiptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	payments := make([]Payment, 0)
	for rows.Next() {
		var payment Payment
		if err := rows.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason, &payment.RequestHash); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return payments, nil
}

// findByKey works on both the pool and a transaction so a losing insert can
// read the winner's committed row before committing its own empty transaction.
func findByKey(ctx context.Context, queryer paymentQueryer, orgID uuid.UUID, key string) (Payment, error) {
	return scanPayment(queryer.QueryRowContext(ctx, paymentSelect+` WHERE p.org_id=$1 AND p.idempotency_key=$2`, orgID, key))
}

// paymentForReceipt resolves an idempotency key for this receipt. A key owned by
// another receipt is a conflict: returning that row under this receipt's path
// would leak a payment across receipts. The lookup is scoped to the caller's
// organization, so a key held by another organization is invisible here.
func paymentForReceipt(ctx context.Context, queryer paymentQueryer, orgID uuid.UUID, key, receiptID string) (Payment, error) {
	payment, err := findByKey(ctx, queryer, orgID, key)
	if err != nil {
		return Payment{}, err
	}
	if payment.ReceiptID != receiptID {
		return Payment{}, ErrIdempotencyKeyConflict
	}
	return payment, nil
}

// paymentQueryer is the subset of *sql.DB and *sql.Tx the idempotency lookups
// need, so the same read works before and inside the recording transaction.
type paymentQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// checkReplayHash refuses a replay whose key was used for a different payment.
// A stored payment with no request hash predates the idempotency columns and
// keeps the replay it always had.
func checkReplayHash(existing Payment, requestHash string) error {
	if existing.RequestHash != "" && existing.RequestHash != requestHash {
		return ErrIdempotencyKeyConflict
	}
	return nil
}

// scanPayment reads exactly the columns selected by paymentSelect.
func scanPayment(scanner interface{ Scan(...any) error }) (Payment, error) {
	var payment Payment
	err := scanner.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason, &payment.RequestHash)
	return payment, err
}

// nullableOrg adapts the resolved organization to the now NOT NULL org_id
// column. The name is kept so the call sites read the same across the expand
// and contract steps.
func nullableOrg(orgID uuid.UUID) uuid.UUID {
	return orgID
}

// loadReceiptLines reads the relational line items for one receipt. The table
// exists for every organization; an empty result is normal (ADR-053).
func loadReceiptLines(ctx context.Context, db sqlcgen.DBTX, receiptID string) ([]ReceiptLine, error) {
	id, err := uuid.Parse(receiptID)
	if err != nil {
		return nil, err
	}
	rows, err := sqlcgen.New(db).ListReceiptLines(ctx, sqlcgen.ListReceiptLinesParams{
		OrgID: tenancy.MustOrg(ctx), ReceiptID: id,
	})
	if err != nil {
		return nil, err
	}
	lines := make([]ReceiptLine, 0, len(rows))
	for _, row := range rows {
		quantity, err := strconv.ParseFloat(row.Quantity, 64)
		if err != nil {
			return nil, err
		}
		unitPrice, err := strconv.ParseFloat(row.UnitPrice, 64)
		if err != nil {
			return nil, err
		}
		totalPrice, err := strconv.ParseFloat(row.TotalPrice, 64)
		if err != nil {
			return nil, err
		}
		extras, err := decodeReceiptExtras(row.Extras)
		if err != nil {
			return nil, err
		}
		line := ReceiptLine{
			ID: row.ID.String(), ReceiptID: row.ReceiptID.String(), Description: row.Description,
			Quantity: quantity, UnitPrice: unitPrice, TotalPrice: totalPrice, Extras: extras,
		}
		if row.ItemID.Valid {
			itemID := row.ItemID.UUID.String()
			line.ItemID = &itemID
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// replaceReceiptLines writes the complete line set for a receipt inside the
// caller's transaction.
func replaceReceiptLines(ctx context.Context, queries *sqlcgen.Queries, orgID, receiptID uuid.UUID, lines []ReceiptLine) error {
	if err := queries.DeleteReceiptLines(ctx, sqlcgen.DeleteReceiptLinesParams{OrgID: orgID, ReceiptID: receiptID}); err != nil {
		return err
	}
	for _, line := range lines {
		var itemID uuid.NullUUID
		if line.ItemID != nil && *line.ItemID != "" {
			parsed, err := uuid.Parse(*line.ItemID)
			if err != nil {
				return fmt.Errorf("receipt line item_id must be a UUID: %w", err)
			}
			itemID = uuid.NullUUID{UUID: parsed, Valid: true}
		}
		extras, err := encodeReceiptExtras(line.Extras)
		if err != nil {
			return err
		}
		lineID := line.ID
		if lineID == "" {
			lineID = uuid.NewString()
		}
		id, err := uuid.Parse(lineID)
		if err != nil {
			return fmt.Errorf("receipt line id must be a UUID: %w", err)
		}
		total := line.TotalPrice
		if total == 0 && line.Quantity != 0 && line.UnitPrice != 0 {
			total = line.Quantity * line.UnitPrice
		}
		if err := queries.InsertReceiptLine(ctx, sqlcgen.InsertReceiptLineParams{
			ID: id, OrgID: orgID, ReceiptID: receiptID, ItemID: itemID,
			Description: line.Description,
			Quantity:    formatNumeric(line.Quantity),
			UnitPrice:   formatNumeric(line.UnitPrice),
			TotalPrice:  formatNumeric(total),
			Extras:      extras,
		}); err != nil {
			return err
		}
	}
	return nil
}

func encodeReceiptExtras(extras map[string]any) (json.RawMessage, error) {
	if extras == nil {
		return json.RawMessage(`{}`), nil
	}
	encoded, err := json.Marshal(extras)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

func decodeReceiptExtras(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var extras map[string]any
	if err := json.Unmarshal(raw, &extras); err != nil {
		return nil, fmt.Errorf("decode receipt extras: %w", err)
	}
	if extras == nil {
		extras = map[string]any{}
	}
	return extras, nil
}

func formatNumeric(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// nullableKey stores no idempotency key as NULL: NULL is the absence of a key,
// and a unique index does not collide on NULLs.
func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

// nullableUUID maps an absent or empty optional id to NULL and parses any other
// value. The HTTP layer validates ids before the store sees them.
func nullableUUID(value *string) (uuid.NullUUID, error) {
	if value == nil || *value == "" {
		return uuid.NullUUID{}, nil
	}
	parsed, err := uuid.Parse(*value)
	if err != nil {
		return uuid.NullUUID{}, err
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}, nil
}

// optionalUUIDArg is the SQL argument for a nullable uuid column: nil binds NULL.
func optionalUUIDArg(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return value.String()
}

func nullInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func nullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}

func nullableKey(key string) any {
	if key == "" {
		return nil
	}
	return key
}

type receiptCSVStream struct {
	rows       *sql.Rows
	ctx        context.Context
	today      string
	buffer     bytes.Buffer
	headerSent bool
	complete   bool
	failed     bool
}

func (s *receiptCSVStream) Close() error {
	if !s.complete && !s.failed {
		_, _ = s.fail(io.ErrUnexpectedEOF)
	}
	err := s.rows.Close()
	if err != nil && !s.failed {
		_, _ = s.fail(err)
	}
	return err
}

func (s *receiptCSVStream) fail(err error) (int, error) {
	s.failed = true
	orbit.Logger().ErrorContext(s.ctx, "receipt CSV stream incomplete",
		"correlation_id", observability.RequestID(s.ctx), "error", err)
	return 0, fmt.Errorf("receipt CSV stream incomplete: %w", err)
}

func (s *receiptCSVStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if s.buffer.Len() > 0 {
		return s.buffer.Read(p)
	}
	var record []string
	if !s.headerSent {
		s.headerSent = true
		record = []string{"id", "title", "category", "currency", "denomination", "entered_amount", "amount_minor_units", "quantity", "quantity_unit", "notes", "purchase_at_utc", "uploader_subject", "filename", "due_on", "paid_toman", "remaining_toman", "status"}
	} else {
		if !s.rows.Next() {
			if err := s.rows.Err(); err != nil {
				return s.fail(err)
			}
			s.complete = true
			return 0, io.EOF
		}
		var id, title, category, currency, denomination, amount, minor, quantity, unit, notes, subject, filename, dueOn, paidMinor string
		var at time.Time
		if err := s.rows.Scan(&id, &title, &category, &currency, &denomination, &amount, &minor, &quantity, &unit, &notes, &at, &subject, &filename, &dueOn, &paidMinor); err != nil {
			return s.fail(err)
		}
		// One derivation path for list, get, and CSV: the receipt's totals come
		// from the same rules, not a second SQL expression.
		item := Receipt{AmountMinorUnits: minor, PaidMinorUnits: paidMinor}
		if dueOn != "" {
			item.DueOn = &dueOn
		}
		deriveReceiptForDay(&item, s.today)
		record = []string{id, title, category, currency, denomination, amount, minor, quantity, unit, notes, at.UTC().Format(time.RFC3339), subject, filename, dueOn, item.PaidEnteredAmount, item.RemainingEnteredAmount, item.Status}
		for i := range record {
			record[i] = spreadsheetSafe(record[i])
		}
	}
	w := csv.NewWriter(&s.buffer)
	if err := w.Write(record); err != nil {
		return s.fail(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return s.fail(err)
	}
	return s.buffer.Read(p)
}

// nullableText maps a nil or blank optional value to NULL. The HTTP layer
// trims values first, so a blank string means the caller cleared the field.
func nullableText(value *string) sql.NullString {
	if value == nil || strings.TrimSpace(*value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(*value), Valid: true}
}

func optionalStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func bankAccountFromColumns(id uuid.UUID, holder string, subject sql.NullString, bank string, ref sql.NullString, active bool, created, updated time.Time) BankAccount {
	return BankAccount{
		ID: id.String(), HolderName: holder, HolderSubject: optionalStringPointer(subject),
		BankName: bank, AccountRef: optionalStringPointer(ref), IsActive: active,
		CreatedAt: created, UpdatedAt: updated,
	}
}

func receiverFromColumns(id uuid.UUID, name string, description, phone sql.NullString, active bool, created, updated time.Time) Receiver {
	return Receiver{
		ID: id.String(), Name: name, Description: optionalStringPointer(description),
		Phone: optionalStringPointer(phone), IsActive: active, CreatedAt: created, UpdatedAt: updated,
	}
}

func (s *PostgresStore) BankAccounts(ctx context.Context, filter ReferenceListFilter) ([]BankAccount, error) {
	rows, err := s.queries.ListBankAccounts(ctx, sqlcgen.ListBankAccountsParams{
		OrgID: tenancy.MustOrg(ctx), IncludeInactive: filter.IncludeInactive, Search: likeEscaped(filter.Search),
	})
	if err != nil {
		return nil, err
	}
	list := make([]BankAccount, 0, len(rows))
	for _, row := range rows {
		list = append(list, bankAccountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt))
	}
	return list, nil
}

func (s *PostgresStore) BankAccount(ctx context.Context, id uuid.UUID) (BankAccount, error) {
	row, err := s.queries.GetBankAccount(ctx, sqlcgen.GetBankAccountParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return BankAccount{}, ErrBankAccountNotFound
	}
	if err != nil {
		return BankAccount{}, err
	}
	return bankAccountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

func (s *PostgresStore) InsertBankAccount(ctx context.Context, input BankAccountInput) (BankAccount, error) {
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return BankAccount{}, err
	}
	defer func() { _ = tx.Rollback() }()
	row, err := s.queries.WithTx(tx).InsertBankAccount(ctx, sqlcgen.InsertBankAccountParams{
		ID: uuid.New(), OrgID: tenancy.MustOrg(ctx), HolderName: input.HolderName,
		HolderSubject: nullableText(input.HolderSubject), BankName: input.BankName,
		AccountRef: nullableText(input.AccountRef), IsActive: true,
	})
	if err != nil {
		return BankAccount{}, err
	}
	if err := tx.Commit(); err != nil {
		return BankAccount{}, err
	}
	return bankAccountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

// UpdateBankAccount reads the row under a lock, applies the set fields, and
// writes the whole row back, so two partial updates cannot drop each other's
// fields.
func (s *PostgresStore) UpdateBankAccount(ctx context.Context, id uuid.UUID, patch BankAccountPatch) (BankAccount, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return BankAccount{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)
	current, err := queries.GetBankAccountForUpdate(ctx, sqlcgen.GetBankAccountForUpdateParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return BankAccount{}, ErrBankAccountNotFound
	}
	if err != nil {
		return BankAccount{}, err
	}
	params := sqlcgen.UpdateBankAccountParams{
		OrgID: orgID, ID: id, HolderName: current.HolderName, HolderSubject: current.HolderSubject,
		BankName: current.BankName, AccountRef: current.AccountRef, IsActive: current.IsActive,
	}
	if patch.HolderName != nil {
		params.HolderName = *patch.HolderName
	}
	if patch.HolderSubject != nil {
		params.HolderSubject = nullableText(patch.HolderSubject)
	}
	if patch.BankName != nil {
		params.BankName = *patch.BankName
	}
	if patch.AccountRef != nil {
		params.AccountRef = nullableText(patch.AccountRef)
	}
	if patch.IsActive != nil {
		params.IsActive = *patch.IsActive
	}
	row, err := queries.UpdateBankAccount(ctx, params)
	if err != nil {
		return BankAccount{}, err
	}
	if err := tx.Commit(); err != nil {
		return BankAccount{}, err
	}
	return bankAccountFromColumns(row.ID, row.HolderName, row.HolderSubject, row.BankName, row.AccountRef, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

func (s *PostgresStore) Receivers(ctx context.Context, filter ReferenceListFilter) ([]Receiver, error) {
	rows, err := s.queries.ListReceivers(ctx, sqlcgen.ListReceiversParams{
		OrgID: tenancy.MustOrg(ctx), IncludeInactive: filter.IncludeInactive, Search: likeEscaped(filter.Search),
	})
	if err != nil {
		return nil, err
	}
	list := make([]Receiver, 0, len(rows))
	for _, row := range rows {
		list = append(list, receiverFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt))
	}
	return list, nil
}

func (s *PostgresStore) Receiver(ctx context.Context, id uuid.UUID) (Receiver, error) {
	row, err := s.queries.GetReceiver(ctx, sqlcgen.GetReceiverParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Receiver{}, ErrReceiverNotFound
	}
	if err != nil {
		return Receiver{}, err
	}
	return receiverFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

func (s *PostgresStore) InsertReceiver(ctx context.Context, input ReceiverInput) (Receiver, error) {
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Receiver{}, err
	}
	defer func() { _ = tx.Rollback() }()
	row, err := s.queries.WithTx(tx).InsertReceiver(ctx, sqlcgen.InsertReceiverParams{
		ID: uuid.New(), OrgID: tenancy.MustOrg(ctx), Name: input.Name,
		Description: nullableText(input.Description), Phone: nullableText(input.Phone), IsActive: isActive,
	})
	if err != nil {
		return Receiver{}, err
	}
	if err := tx.Commit(); err != nil {
		return Receiver{}, err
	}
	return receiverFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}

// UpdateReceiver follows UpdateBankAccount: lock, merge the set fields, write
// the whole row.
func (s *PostgresStore) UpdateReceiver(ctx context.Context, id uuid.UUID, patch ReceiverPatch) (Receiver, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Receiver{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)
	current, err := queries.GetReceiverForUpdate(ctx, sqlcgen.GetReceiverForUpdateParams{OrgID: orgID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Receiver{}, ErrReceiverNotFound
	}
	if err != nil {
		return Receiver{}, err
	}
	params := sqlcgen.UpdateReceiverParams{
		OrgID: orgID, ID: id, Name: current.Name, Description: current.Description,
		Phone: current.Phone, IsActive: current.IsActive,
	}
	if patch.Name != nil {
		params.Name = *patch.Name
	}
	if patch.Description != nil {
		params.Description = nullableText(patch.Description)
	}
	if patch.Phone != nil {
		params.Phone = nullableText(patch.Phone)
	}
	if patch.IsActive != nil {
		params.IsActive = *patch.IsActive
	}
	row, err := queries.UpdateReceiver(ctx, params)
	if err != nil {
		return Receiver{}, err
	}
	if err := tx.Commit(); err != nil {
		return Receiver{}, err
	}
	return receiverFromColumns(row.ID, row.Name, row.Description, row.Phone, row.IsActive, row.CreatedAt, row.UpdatedAt), nil
}
