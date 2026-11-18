package expenses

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
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-message-bus"
	orbit "github.com/manovaspace/orbit-observability"
)

// PostgresStore is the Store implementation. Every SQL statement, transaction,
// and row lock the expenses module uses lives in this file.
type PostgresStore struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	identity Identity
	// limits refuses an expense or a stored file the plan has no room for. nil
	// admits every write; the production wiring always sets it (WithLimits).
	limits planlimits.Limits
}

func NewPostgresStore(db *sql.DB, identityClient Identity) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db), identity: identityClient}
}

// WithLimits sets the plan limit port the expense writes check. It returns the
// store so the wiring reads in one expression.
func (s *PostgresStore) WithLimits(limits planlimits.Limits) *PostgresStore {
	s.limits = limits
	return s
}

// expensePaidLateral derives the paid Rial total once per expense so listing,
// counting, and status filtering share one definition. The payment rows are
// correlated to the expense's organization, so a ledger row cannot contribute
// to another organization's expense.
const expensePaidLateral = ` LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM expenses.expense_payments p WHERE p.org_id=r.org_id AND p.expense_id=r.id AND p.voided_at IS NULL) pay ON TRUE`

const expenseCountFrom = ` FROM expenses.expenses r JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expensePaidLateral

// Display names are resolved through the identity port, never by joining
// identity tables. The empty string keeps the column positions stable.
const expenseSelect = `SELECT r.id,r.title,r.category_id,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.uploader_subject,''::text,r.original_filename,r.media_type,r.file_size,r.created_at,r.object_key,r.due_on::text,COALESCE(pay.paid,0)::text,r.extras FROM expenses.expenses r JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id` + expensePaidLateral

const paymentSelect = `SELECT p.id,p.expense_id,p.entered_amount::text,p.amount_minor_units::text,p.paid_at,p.recorded_at,p.method,p.reference,p.note,p.recorded_by_subject,''::text,p.voided_at,p.voided_by_subject,p.void_reason FROM expenses.expense_payments p`

// scopeExpenseWhere appends the organization from the request context to a
// filter fragment built by the HTTP layer. The caller's argument slice is not
// reused, so its placeholder numbering stays intact. Expense filters are
// written against the r alias used by the count, list, and export queries.
func scopeExpenseWhere(where string, args []any, orgID uuid.UUID) (string, []any) {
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

func (s *PostgresStore) applyExpenseNames(ctx context.Context, items []Expense) error {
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

func (s *PostgresStore) Categories(ctx context.Context) ([]ExpenseCategory, error) {
	rows, err := s.queries.ListExpenseCategories(ctx, nullableOrg(tenancy.MustOrg(ctx)))
	if err != nil {
		return nil, err
	}
	list := make([]ExpenseCategory, 0, len(rows))
	for _, row := range rows {
		list = append(list, ExpenseCategory{
			ID: row.ID.String(), Slug: row.Slug, NameFA: row.NameFa, NameEN: row.NameEn, SortOrder: int(row.SortOrder),
		})
	}
	return list, nil
}

func (s *PostgresStore) CategoryActive(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.queries.ExpenseCategoryActive(ctx, sqlcgen.ExpenseCategoryActiveParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
}

func (s *PostgresStore) CategoryNames(ctx context.Context, id uuid.UUID) (string, string, error) {
	row, err := s.queries.ExpenseCategoryNames(ctx, sqlcgen.ExpenseCategoryNamesParams{OrgID: nullableOrg(tenancy.MustOrg(ctx)), ID: id})
	if err != nil {
		return "", "", err
	}
	return row.NameFa, row.NameEn, nil
}

func (s *PostgresStore) CountExpenses(ctx context.Context, where string, args []any) (int, error) {
	where, args = scopeExpenseWhere(where, args, tenancy.MustOrg(ctx))
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*)`+expenseCountFrom+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *PostgresStore) ListExpenses(ctx context.Context, query ExpenseListQuery) ([]Expense, error) {
	where, args := scopeExpenseWhere(query.Where, query.Args, tenancy.MustOrg(ctx))
	queryArgs := append(append([]any{}, args...), query.PageSize, query.Offset)
	rows, err := s.db.QueryContext(ctx, expenseSelect+where+query.Order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]Expense, 0)
	today := todayTehran(time.Now())
	for rows.Next() {
		item, _, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		deriveExpenseForDay(&item, today)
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
	if err := s.applyExpenseNames(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

// Expense returns the full read model and returns ErrExpenseNotFound when the
// row is missing, so the HTTP layer keeps mapping a missing expense to 404.
func (s *PostgresStore) Expense(ctx context.Context, id string) (Expense, *string, error) {
	item, key, err := loadExpense(ctx, s.db, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Expense{}, nil, ErrExpenseNotFound
	}
	if err != nil {
		return Expense{}, nil, err
	}
	items := []Expense{item}
	if err := s.applyExpenseNames(ctx, items); err != nil {
		return Expense{}, nil, err
	}
	item = items[0]
	if err := s.applyPaymentNames(ctx, item.Payments); err != nil {
		return Expense{}, nil, err
	}
	return item, key, nil
}

func (s *PostgresStore) InsertExpense(ctx context.Context, input ExpenseInsert) error {
	// The expense and its optional first payment commit together. A create-time
	// payment has no idempotency key: NULL is the absence of one, not a value.
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	expenseID, err := uuid.Parse(input.ID)
	if err != nil {
		return err
	}
	categoryID, err := uuid.Parse(input.CategoryID)
	if err != nil {
		return err
	}
	extras, err := encodeExpenseExtras(input.Extras)
	if err != nil {
		return err
	}
	// The plan check runs before the write and counts under the subscription
	// lock, so the expense and the file it stores are admitted or refused together.
	if err := s.admitExpenseTx(ctx, tx, orgID, input.FileSize); err != nil {
		return err
	}
	queries := s.queries.WithTx(tx)
	if err := queries.InsertExpense(ctx, sqlcgen.InsertExpenseParams{
		ID: expenseID, OrgID: nullableOrg(orgID), Title: nullString(input.Title), CategoryID: categoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: nullString(input.Quantity), QuantityUnit: nullString(input.QuantityUnit), Notes: nullString(input.Notes),
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: nullString(input.OriginalFilename), MediaType: nullString(input.MediaType),
		FileSize: nullInt64(input.FileSize), ObjectKey: nullString(input.ObjectKey), DueOn: nullTime(input.DueOn),
		Extras: extras,
	}); err != nil {
		return err
	}
	if input.InitialPayment != nil {
		if err := queries.InsertInitialPayment(ctx, sqlcgen.InsertInitialPaymentParams{
			ID: uuid.New(), OrgID: nullableOrg(orgID), ExpenseID: expenseID,
			EnteredAmount: input.InitialPayment.EnteredAmount, AmountMinorUnits: input.InitialPayment.AmountMinorUnits,
			PaidAt: input.InitialPayment.PaidAt.UTC(), Method: input.InitialPayment.Method,
			RecordedBySubject: input.UploaderSubject,
		}); err != nil {
			return err
		}
	}
	if err := replaceExpenseLines(ctx, queries, orgID, expenseID, input.Lines); err != nil {
		return err
	}
	expensePayload := metering.ExpensesCreatedPayload{
		OrgID:     orgID.String(),
		ExpenseID: input.ID,
		Delta:     1,
	}
	if err := metering.RecordUsageTx(ctx, tx, orgID, metering.MeterExpenses, 1, uuid.NewString(), metering.SubjectExpensesCreated, expensePayload); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) UpdateExpense(ctx context.Context, update ExpenseUpdate) error {
	// Lock the expense so a payment cannot land between the paid sum and the
	// update. The lock also confirms the row still exists after the handler's
	// read.
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var lockedTotal string
	// The stored total is not compared here: the guard is new total versus paid.
	// The locked read exists to serialize with payment inserts and to notice a
	// expense deleted after the read above. It is scoped to the caller's
	// organization, so another organization's id reads as missing.
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, update.ID).Scan(&lockedTotal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExpenseNotFound
		}
		return err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM expenses.expense_payments WHERE org_id=$1 AND expense_id=$2 AND voided_at IS NULL`, orgID, update.ID).Scan(&paidMinor); err != nil {
		return err
	}
	if err := checkTotalCoversPaid(update.AmountMinorUnits, paidMinor); err != nil {
		return err
	}
	var quantity, unit any
	if update.Quantity != nil {
		quantity = *update.Quantity
	}
	if update.QuantityUnit != nil {
		unit = *update.QuantityUnit
	}
	args := []any{update.ID, update.Title, update.CategoryID, update.EnteredAmount, update.AmountMinorUnits, quantity, unit, update.Notes, update.PurchaseAt}
	dueOnClause := ""
	if update.SetDueOn {
		var dueOn any
		if update.DueOn != nil {
			dueOn = *update.DueOn
		}
		args = append(args, dueOn)
		dueOnClause = fmt.Sprintf(",due_on=$%d", len(args))
	}
	args = append(args, orgID)
	updateSQL := `UPDATE expenses.expenses SET title=$2,category_id=$3,entered_amount=$4,amount_minor_units=$5,quantity=$6,quantity_unit=$7,notes=$8,purchase_at=$9` + dueOnClause + `,updated_at=now() WHERE id=$1 AND org_id=` + fmt.Sprintf("$%d", len(args))
	if _, err := tx.ExecContext(ctx, updateSQL, args...); err != nil {
		return err
	}
	if update.SetExtras {
		extras, err := encodeExpenseExtras(update.Extras)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE expenses.expenses SET extras=$3,updated_at=now() WHERE id=$1 AND org_id=$2`, update.ID, orgID, extras); err != nil {
			return err
		}
	}
	if update.SetLines {
		if err := replaceExpenseLines(ctx, s.queries.WithTx(tx), orgID, update.ID, update.Lines); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ExportExpenses opens the filtered export cursor. The returned stream reads
// one row at a time under socket backpressure and aborts chunked transmission
// on a read error, so a partial CSV cannot end successfully.
func (s *PostgresStore) ExportExpenses(ctx context.Context, where string, args []any) (io.ReadCloser, error) {
	where, args = scopeExpenseWhere(where, args, tenancy.MustOrg(ctx))
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,COALESCE(r.title,''),c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,COALESCE(r.quantity::text,''),COALESCE(r.quantity_unit,''),COALESCE(r.notes,''),r.purchase_at,r.uploader_subject,COALESCE(r.original_filename,''),COALESCE(r.due_on::text,''),COALESCE(pay.paid,0)::text FROM expenses.expenses r JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM expenses.expense_payments p WHERE p.org_id=r.org_id AND p.expense_id=r.id AND p.voided_at IS NULL) pay ON TRUE`+where+` ORDER BY r.purchase_at DESC,r.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	return &expenseCSVStream{rows: rows, ctx: ctx, today: todayTehran(time.Now())}, nil
}

// RecordPayment adds a payment to the expense ledger.
//
// The idempotency key is resolved before the balance check so a retried request
// returns the payment that already succeeded even when the expense is now full.
// A key owned by another expense is a conflict, never a replay. Otherwise the
// expense row is locked, the voided-excluded sum is read, and the insert commits
// only when the sum still fits under the total; the balance check repeats the
// key lookup inside the lock so a duplicate that waited while the first request
// committed still returns that payment instead of an overpayment. Concurrent
// callers therefore serialize on the expense row and cannot overpay it.
func (s *PostgresStore) RecordPayment(ctx context.Context, in PaymentRecord) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	if in.IdempotencyKey != "" {
		existing, err := paymentForExpense(ctx, s.db, orgID, in.IdempotencyKey, in.ExpenseID)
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
	if err := tx.QueryRowContext(ctx, `SELECT amount_minor_units::text FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`, orgID, in.ExpenseID).Scan(&totalMinor); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Payment{}, ErrExpenseNotFound
		}
		return Payment{}, err
	}
	var paidMinor string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM expenses.expense_payments WHERE org_id=$1 AND expense_id=$2 AND voided_at IS NULL`, orgID, in.ExpenseID).Scan(&paidMinor); err != nil {
		return Payment{}, err
	}
	var overpayment *OverpaymentError
	if err := checkPaymentFits(totalMinor, paidMinor, in.AmountMinorUnits); err != nil {
		// The pre-check can miss a concurrent duplicate that committed while this
		// request waited for the lock. Resolve the key against the locked state
		// before reporting an overpayment.
		if errors.As(err, &overpayment) && in.IdempotencyKey != "" {
			existing, keyErr := paymentForExpense(ctx, tx, orgID, in.IdempotencyKey, in.ExpenseID)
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
	err = tx.QueryRowContext(ctx, `INSERT INTO expenses.expense_payments(id,org_id,expense_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,idempotency_key)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (org_id, idempotency_key) DO NOTHING RETURNING id`,
		uuid.NewString(), orgID, in.ExpenseID, in.EnteredAmount, in.AmountMinorUnits, in.PaidAt, in.Method, in.Reference, in.Note, in.ActorSubject, nullableKey(in.IdempotencyKey)).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) && in.IdempotencyKey != "" {
		// A concurrent request with the same key won the insert. Return its row
		// when it belongs to this expense; a key owned by another expense is a
		// conflict, never a cross-expense response. The lookup is scoped to the
		// organization, so a key held by another organization is a conflict
		// without reading that organization's payment.
		existing, findErr := paymentForExpense(ctx, tx, orgID, in.IdempotencyKey, in.ExpenseID)
		if errors.Is(findErr, sql.ErrNoRows) {
			return Payment{}, ErrIdempotencyKeyConflict
		}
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
	payment := Payment{
		ID:                insertedID,
		ExpenseID:         in.ExpenseID,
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

// Payment lifecycle subjects from ADR-048. `expenses.payment.recorded` and
// `expenses.payment.voided` are withdrawn and must not be published: an expense
// is not a payment.
const (
	PaymentCreatedSubject   = "payments.payment.created"
	PaymentSucceededSubject = "payments.payment.succeeded"
	PaymentFailedSubject    = "payments.payment.failed"
	PaymentRefundedSubject  = "payments.payment.refunded"

	paymentEventSource  = "falak"
	paymentEventVersion = "1"
	// paymentCurrency is the only currency the expenses ledger records.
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
// records confirmed expenses, so a recorded payment has already succeeded.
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

// VoidPayment marks one payment as voided. Voiding only lowers the paid total,
// so it needs no expense lock; the append-only trigger allows exactly one void
// per row. Both the update and the already-voided probe are scoped to the
// caller's organization.
func (s *PostgresStore) VoidPayment(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error) {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// The update returns the fields the event needs, so the transaction never
	// reads through s.db while it holds a connection. Reading outside the
	// transaction here would deadlock a single-connection pool.
	var (
		voidedID    string
		amountMinor string
	)
	err = tx.QueryRowContext(ctx, `UPDATE expenses.expense_payments SET voided_at=now(),voided_by_subject=$4,void_reason=$5 WHERE org_id=$1 AND id=$2 AND expense_id=$3 AND voided_at IS NULL RETURNING id,amount_minor_units`,
		orgID, paymentID, expenseID, actor, reason).Scan(&voidedID, &amountMinor)
	if errors.Is(err, sql.ErrNoRows) {
		var alreadyVoided *time.Time
		err := tx.QueryRowContext(ctx, `SELECT voided_at FROM expenses.expense_payments WHERE org_id=$1 AND id=$2 AND expense_id=$3`, orgID, paymentID, expenseID).Scan(&alreadyVoided)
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

func scanExpense(scanner interface{ Scan(...any) error }) (Expense, *string, error) {
	var item Expense
	var objectKey *string
	var extras json.RawMessage
	err := scanner.Scan(&item.ID, &item.Title, &item.CategoryID, &item.CategoryNameFA, &item.CategoryNameEN, &item.CurrencyCode, &item.Denomination, &item.EnteredAmount, &item.AmountMinorUnits, &item.Quantity, &item.QuantityUnit, &item.Notes, &item.PurchaseAt, &item.UploaderSubject, &item.UploaderName, &item.OriginalFilename, &item.MediaType, &item.FileSize, &item.CreatedAt, &objectKey, &item.DueOn, &item.PaidMinorUnits, &extras)
	if err != nil {
		return item, objectKey, err
	}
	item.Extras, err = decodeExpenseExtras(extras)
	item.CurrencyLabel = "Rial"
	return item, objectKey, err
}

// loadExpense is the full read model: derived amounts plus the payment ledger,
// oldest payment first. It returns the storage object key alongside the
// expense, and sql.ErrNoRows when the expense does not exist in the caller's
// organization.
func loadExpense(ctx context.Context, db *sql.DB, id string) (Expense, *string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Expense{}, nil, errInvalidExpenseID
	}
	orgID := tenancy.MustOrg(ctx)
	item, key, err := scanExpense(db.QueryRowContext(ctx, expenseSelect+` WHERE r.org_id=$1 AND r.id=$2`, orgID, id))
	if err != nil {
		return Expense{}, nil, err
	}
	deriveExpense(&item, time.Now())
	payments, err := loadPayments(ctx, db, item.ID)
	if err != nil {
		return Expense{}, nil, err
	}
	item.Payments = payments
	lines, err := loadExpenseLines(ctx, db, item.ID)
	if err != nil {
		return Expense{}, nil, err
	}
	item.Lines = lines
	return item, key, nil
}

func loadPayments(ctx context.Context, db *sql.DB, expenseID string) ([]Payment, error) {
	rows, err := db.QueryContext(ctx, paymentSelect+` WHERE p.org_id=$1 AND p.expense_id=$2 ORDER BY p.paid_at,p.recorded_at,p.id`, tenancy.MustOrg(ctx), expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	payments := make([]Payment, 0)
	for rows.Next() {
		var payment Payment
		if err := rows.Scan(&payment.ID, &payment.ExpenseID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason); err != nil {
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

// paymentForExpense resolves an idempotency key for this expense. A key owned by
// another expense is a conflict: returning that row under this expense's path
// would leak a payment across expenses. The lookup is scoped to the caller's
// organization, so a key held by another organization is invisible here.
func paymentForExpense(ctx context.Context, queryer paymentQueryer, orgID uuid.UUID, key, expenseID string) (Payment, error) {
	payment, err := findByKey(ctx, queryer, orgID, key)
	if err != nil {
		return Payment{}, err
	}
	if payment.ExpenseID != expenseID {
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
	err := scanner.Scan(&payment.ID, &payment.ExpenseID, &payment.EnteredAmount, &payment.AmountMinorUnits, &payment.PaidAt, &payment.RecordedAt, &payment.Method, &payment.Reference, &payment.Note, &payment.RecordedBySubject, &payment.RecordedByName, &payment.VoidedAt, &payment.VoidedBySubject, &payment.VoidReason)
	return payment, err
}

// nullableOrg adapts the resolved organization to the now NOT NULL org_id
// column. The name is kept so the call sites read the same across the expand
// and contract steps.
func nullableOrg(orgID uuid.UUID) uuid.UUID {
	return orgID
}

// loadExpenseLines reads the relational line items for one expense. The table
// exists for every organization; an empty result is normal (ADR-053).
func loadExpenseLines(ctx context.Context, db *sql.DB, expenseID string) ([]ExpenseLine, error) {
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, err
	}
	rows, err := sqlcgen.New(db).ListExpenseLines(ctx, sqlcgen.ListExpenseLinesParams{
		OrgID: tenancy.MustOrg(ctx), ExpenseID: id,
	})
	if err != nil {
		return nil, err
	}
	lines := make([]ExpenseLine, 0, len(rows))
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
		extras, err := decodeExpenseExtras(row.Extras)
		if err != nil {
			return nil, err
		}
		line := ExpenseLine{
			ID: row.ID.String(), ExpenseID: row.ExpenseID.String(), Description: row.Description,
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

// replaceExpenseLines writes the complete line set for an expense inside the
// caller's transaction.
func replaceExpenseLines(ctx context.Context, queries *sqlcgen.Queries, orgID, expenseID uuid.UUID, lines []ExpenseLine) error {
	if err := queries.DeleteExpenseLines(ctx, sqlcgen.DeleteExpenseLinesParams{OrgID: orgID, ExpenseID: expenseID}); err != nil {
		return err
	}
	for _, line := range lines {
		var itemID uuid.NullUUID
		if line.ItemID != nil && *line.ItemID != "" {
			parsed, err := uuid.Parse(*line.ItemID)
			if err != nil {
				return fmt.Errorf("expense line item_id must be a UUID: %w", err)
			}
			itemID = uuid.NullUUID{UUID: parsed, Valid: true}
		}
		extras, err := encodeExpenseExtras(line.Extras)
		if err != nil {
			return err
		}
		lineID := line.ID
		if lineID == "" {
			lineID = uuid.NewString()
		}
		id, err := uuid.Parse(lineID)
		if err != nil {
			return fmt.Errorf("expense line id must be a UUID: %w", err)
		}
		total := line.TotalPrice
		if total == 0 && line.Quantity != 0 && line.UnitPrice != 0 {
			total = line.Quantity * line.UnitPrice
		}
		if err := queries.InsertExpenseLine(ctx, sqlcgen.InsertExpenseLineParams{
			ID: id, OrgID: orgID, ExpenseID: expenseID, ItemID: itemID,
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

func encodeExpenseExtras(extras map[string]any) (json.RawMessage, error) {
	if extras == nil {
		return json.RawMessage(`{}`), nil
	}
	encoded, err := json.Marshal(extras)
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

func decodeExpenseExtras(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var extras map[string]any
	if err := json.Unmarshal(raw, &extras); err != nil {
		return nil, fmt.Errorf("decode expense extras: %w", err)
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

type expenseCSVStream struct {
	rows       *sql.Rows
	ctx        context.Context
	today      string
	buffer     bytes.Buffer
	headerSent bool
	complete   bool
	failed     bool
}

func (s *expenseCSVStream) Close() error {
	if !s.complete && !s.failed {
		_, _ = s.fail(io.ErrUnexpectedEOF)
	}
	err := s.rows.Close()
	if err != nil && !s.failed {
		_, _ = s.fail(err)
	}
	return err
}

func (s *expenseCSVStream) fail(err error) (int, error) {
	s.failed = true
	orbit.Logger().ErrorContext(s.ctx, "expense CSV stream incomplete",
		"correlation_id", observability.RequestID(s.ctx), "error", err)
	return 0, fmt.Errorf("expense CSV stream incomplete: %w", err)
}

func (s *expenseCSVStream) Read(p []byte) (int, error) {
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
		// One derivation path for list, get, and CSV: the expense's totals come
		// from the same rules, not a second SQL expression.
		item := Expense{AmountMinorUnits: minor, PaidMinorUnits: paidMinor}
		if dueOn != "" {
			item.DueOn = &dueOn
		}
		deriveExpenseForDay(&item, s.today)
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
