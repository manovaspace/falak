package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/observability"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
	orbit "github.com/manovaspace/orbit-observability"
)

// PostgresStore is the Store implementation. Every SQL statement, transaction,
// and row lock the receipts module uses lives in this file.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	identity Identity
}

func NewPostgresStore(db *sql.DB, identityClient Identity) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db), identity: identityClient}
}

// receiptPaidLateral derives the paid Rial total once per receipt so listing,
// counting, and status filtering share one definition.
const receiptPaidLateral = ` LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipts.receipt_payments p WHERE p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`

const receiptCountFrom = ` FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.id=r.category_id` + receiptPaidLateral

// Display names are resolved through the identity port, never by joining
// identity tables. The empty string keeps the column positions stable.
const receiptSelect = `SELECT r.id,r.title,r.category_id,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.uploader_subject,''::text,r.original_filename,r.media_type,r.file_size,r.created_at,r.object_key,r.due_on::text,COALESCE(pay.paid,0)::text FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.id=r.category_id` + receiptPaidLateral

const paymentSelect = `SELECT p.id,p.receipt_id,p.entered_amount::text,p.amount_minor_units::text,p.paid_at,p.recorded_at,p.method,p.reference,p.note,p.recorded_by_subject,''::text,p.voided_at,p.voided_by_subject,p.void_reason FROM receipts.receipt_payments p`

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

func (s *PostgresStore) Categories(ctx context.Context) ([]ReceiptCategory, error) {
	rows, err := s.queries.ListReceiptCategories(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]ReceiptCategory, 0, len(rows))
	for _, row := range rows {
		list = append(list, ReceiptCategory{
			ID: row.ID.String(), Slug: row.Slug, NameFA: row.NameFa, NameEN: row.NameEn, SortOrder: int(row.SortOrder),
		})
	}
	return list, nil
}

func (s *PostgresStore) CategoryActive(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.queries.ReceiptCategoryActive(ctx, id)
}

func (s *PostgresStore) CategoryNames(ctx context.Context, id uuid.UUID) (string, string, error) {
	row, err := s.queries.ReceiptCategoryNames(ctx, id)
	if err != nil {
		return "", "", err
	}
	return row.NameFa, row.NameEn, nil
}

func (s *PostgresStore) CountReceipts(ctx context.Context, where string, args []any) (int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+receiptCountFrom+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListReceipts(ctx context.Context, query ReceiptListQuery) ([]Receipt, error) {
	queryArgs := append(append([]any{}, query.Args...), query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, receiptSelect+query.Where+query.Order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(query.Args)+1, len(query.Args)+2), queryArgs...)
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

func (s *PostgresStore) InsertReceipt(ctx context.Context, input ReceiptInsert) error {
	// The receipt and its optional first payment commit together. A create-time
	// payment has no idempotency key: NULL is the absence of one, not a value.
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
	queries := s.queries.WithTx(tx)
	if err := queries.InsertReceipt(ctx, sqlcgen.InsertReceiptParams{
		ID: receiptID, Title: nullString(input.Title), CategoryID: categoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: nullString(input.Quantity), QuantityUnit: nullString(input.QuantityUnit), Notes: nullString(input.Notes),
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: nullString(input.OriginalFilename), MediaType: nullString(input.MediaType),
		FileSize: nullInt64(input.FileSize), ObjectKey: nullString(input.ObjectKey), DueOn: nullTime(input.DueOn),
	}); err != nil {
		return err
	}
	if input.InitialPayment != nil {
		if err := queries.InsertInitialPayment(ctx, sqlcgen.InsertInitialPaymentParams{
			ID: uuid.New(), ReceiptID: receiptID,
			EnteredAmount: input.InitialPayment.EnteredAmount, AmountMinorUnits: input.InitialPayment.AmountMinorUnits,
			PaidAt: input.InitialPayment.PaidAt.UTC(), Method: input.InitialPayment.Method,
			RecordedBySubject: input.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *PostgresStore) UpdateReceipt(ctx context.Context, update ReceiptUpdate) error {
	// Lock the receipt so a payment cannot land between the paid sum and the
	// update. The lock also confirms the row still exists after the handler's
	// read.
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var lockedTotal string
	// The stored total is not compared here: the guard is new total versus paid.
	// The locked read exists to serialize with payment inserts and to notice a
	// receipt deleted after the read above.
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM receipts.receipts WHERE id=$1 FOR UPDATE`, update.ID).Scan(&lockedTotal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrReceiptNotFound
		}
		return err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipts.receipt_payments WHERE receipt_id=$1 AND voided_at IS NULL`, update.ID).Scan(&paidMinor); err != nil {
		return err
	}
	if err := checkTotalCoversPaid(update.AmountMinorUnits, paidMinor); err != nil {
		return err
	}
	dueOnClause := ""
	if update.SetDueOn {
		dueOnClause = ",due_on=$10"
	}
	updateSQL := `UPDATE receipts.receipts SET title=$2,category_id=$3,entered_amount=$4,amount_minor_units=$5,quantity=$6,quantity_unit=$7,notes=$8,purchase_at=$9` + dueOnClause + `,updated_at=now() WHERE id=$1`
	var quantity, unit any
	if update.Quantity != nil {
		quantity = *update.Quantity
	}
	if update.QuantityUnit != nil {
		unit = *update.QuantityUnit
	}
	args := []any{update.ID, update.Title, update.CategoryID, update.EnteredAmount, update.AmountMinorUnits, quantity, unit, update.Notes, update.PurchaseAt}
	if update.SetDueOn {
		var dueOn any
		if update.DueOn != nil {
			dueOn = *update.DueOn
		}
		args = append(args, dueOn)
	}
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
		return err
	}
	return tx.Commit()
}

// ExportReceipts opens the filtered export cursor. The returned stream reads
// one row at a time under socket backpressure and aborts chunked transmission
// on a read error, so a partial CSV cannot end successfully.
func (s *PostgresStore) ExportReceipts(ctx context.Context, where string, args []any) (io.ReadCloser, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,COALESCE(r.title,''),c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,COALESCE(r.quantity::text,''),COALESCE(r.quantity_unit,''),COALESCE(r.notes,''),r.purchase_at,r.uploader_subject,COALESCE(r.original_filename,''),COALESCE(r.due_on::text,''),COALESCE(pay.paid,0)::text FROM receipts.receipts r JOIN receipts.receipt_categories c ON c.id=r.category_id LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipts.receipt_payments p WHERE p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`+where+` ORDER BY r.purchase_at DESC,r.id DESC`, args...)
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
	if in.IdempotencyKey != "" {
		existing, err := paymentForReceipt(ctx, s.db, in.IdempotencyKey, in.ReceiptID)
		if err == nil {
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
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM receipts.receipts WHERE id=$1 FOR UPDATE`, in.ReceiptID).Scan(&totalMinor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrReceiptNotFound
		}
		return Payment{}, err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipts.receipt_payments WHERE receipt_id=$1 AND voided_at IS NULL`, in.ReceiptID).Scan(&paidMinor); err != nil {
		return Payment{}, err
	}
	var overpayment *OverpaymentError
	if err := checkPaymentFits(totalMinor, paidMinor, in.AmountMinorUnits); err != nil {
		// The pre-check can miss a concurrent duplicate that committed while this
		// request waited for the lock. Resolve the key against the locked state
		// before reporting an overpayment.
		if errors.As(err, &overpayment) && in.IdempotencyKey != "" {
			existing, keyErr := paymentForReceipt(ctx, tx, in.IdempotencyKey, in.ReceiptID)
			if keyErr == nil {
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
	err = tx.QueryRowContext(ctx, `INSERT INTO receipts.receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`,
		uuid.NewString(), in.ReceiptID, in.EnteredAmount, in.AmountMinorUnits, in.PaidAt, in.Method, in.Reference, in.Note, in.ActorSubject, nullableKey(in.IdempotencyKey)).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) && in.IdempotencyKey != "" {
		// A concurrent request with the same key won the insert. Return its row
		// when it belongs to this receipt; a key owned by another receipt is a
		// conflict, never a cross-receipt response.
		existing, findErr := paymentForReceipt(ctx, tx, in.IdempotencyKey, in.ReceiptID)
		if findErr != nil {
			return Payment{}, findErr
		}
		if err := tx.Commit(); err != nil {
			return Payment{}, err
		}
		return s.paymentWithName(ctx, existing)
	}
	if err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}
	return s.payment(ctx, insertedID)
}

// VoidPayment marks one payment as voided. Voiding only lowers the paid total,
// so it needs no receipt lock; the append-only trigger allows exactly one void
// per row.
func (s *PostgresStore) VoidPayment(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error) {
	var voidedID string
	err := s.db.QueryRowContext(ctx, `UPDATE receipts.receipt_payments SET voided_at=now(),voided_by_subject=$3,void_reason=$4 WHERE id=$1 AND receipt_id=$2 AND voided_at IS NULL RETURNING id`,
		paymentID, receiptID, actor, reason).Scan(&voidedID)
	if errors.Is(err, sql.ErrNoRows) {
		var alreadyVoided *time.Time
		err := s.db.QueryRowContext(ctx, `SELECT voided_at FROM receipts.receipt_payments WHERE id=$1 AND receipt_id=$2`, paymentID, receiptID).Scan(&alreadyVoided)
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
	return s.payment(ctx, voidedID)
}

func (s *PostgresStore) payment(ctx context.Context, id string) (Payment, error) {
	payment, err := scanPayment(s.db.QueryRowContext(ctx, paymentSelect+` WHERE p.id=$1`, id))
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
	err := scanner.Scan(&item.ID, &item.Title, &item.CategoryID, &item.CategoryNameFA, &item.CategoryNameEN, &item.CurrencyCode, &item.Denomination, &item.EnteredAmount, &item.AmountMinorUnits, &item.Quantity, &item.QuantityUnit, &item.Notes, &item.PurchaseAt, &item.UploaderSubject, &item.UploaderName, &item.OriginalFilename, &item.MediaType, &item.FileSize, &item.CreatedAt, &objectKey, &item.DueOn, &item.PaidMinorUnits)
	item.CurrencyLabel = "Rial"
	return item, objectKey, err
}

// loadReceipt is the full read model: derived amounts plus the payment ledger,
// oldest payment first. It returns the storage object key alongside the
// receipt, and sql.ErrNoRows when the receipt does not exist.
func loadReceipt(ctx context.Context, db *sql.DB, id string) (Receipt, *string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Receipt{}, nil, errInvalidReceiptID
	}
	item, key, err := scanReceipt(db.QueryRowContext(ctx, receiptSelect+` WHERE r.id=$1`, id))
	if err != nil {
		return Receipt{}, nil, err
	}
	deriveReceipt(&item, time.Now())
	payments, err := loadPayments(ctx, db, item.ID)
	if err != nil {
		return Receipt{}, nil, err
	}
	item.Payments = payments
	return item, key, nil
}

func loadPayments(ctx context.Context, db *sql.DB, receiptID string) ([]Payment, error) {
	rows, err := db.QueryContext(ctx, paymentSelect+` WHERE p.receipt_id=$1 ORDER BY p.paid_at,p.recorded_at,p.id`, receiptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	payments := make([]Payment, 0)
	for rows.Next() {
		var payment Payment
		if err := rows.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason); err != nil {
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
func findByKey(ctx context.Context, queryer paymentQueryer, key string) (Payment, error) {
	return scanPayment(queryer.QueryRowContext(ctx, paymentSelect+` WHERE p.idempotency_key=$1`, key))
}

// paymentForReceipt resolves an idempotency key for this receipt. A key owned by
// another receipt is a conflict: returning that row under this receipt's path
// would leak a payment across receipts.
func paymentForReceipt(ctx context.Context, queryer paymentQueryer, key, receiptID string) (Payment, error) {
	payment, err := findByKey(ctx, queryer, key)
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

// scanPayment reads exactly the columns selected by paymentSelect.
func scanPayment(scanner interface{ Scan(...any) error }) (Payment, error) {
	var payment Payment
	err := scanner.Scan(&payment.ID, &payment.ReceiptID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason)
	return payment, err
}

// nullableKey stores no idempotency key as NULL: NULL is the absence of a key,
// and a unique index does not collide on NULLs.
func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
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
