package expenses

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
)

var (
	errExpenseStorageUnavailable  = errors.New("expense storage is unavailable")
	errExpenseTitleTooLong        = errors.New("title must be at most 200 characters")
	errExpenseNotesTooLong        = errors.New("notes must be at most 10000 characters")
	errExpenseUpload              = errors.New("unable to store expense file")
	errExpenseMetadata            = errors.New("unable to save expense metadata")
	errExpenseDueOnInvalid        = errors.New("due_on must be a calendar date (YYYY-MM-DD)")
	errExpensePaymentInvalid      = errors.New("paid_amount must be a positive whole Toman value")
	errExpensePaymentExceedsTotal = errors.New("paid_amount must not exceed the expense amount")
	errExpensePaymentMethod       = errors.New("payment_method must be cash, card, transfer, cheque, or other")
)

// CreatePaymentInput is the optional payment recorded with the expense. The
// minor units are Rial (10 per Toman) and are re-derived from EnteredAmount by
// the creation workflow. A create-time payment takes no idempotency key: it is
// not retried on its own.
type CreatePaymentInput struct {
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
}

// CreateExpenseInput carries the validated purchase fields and file bytes
// checked for size and content signature by the HTTP handler. Title, notes,
// and filename are normalized by the creation workflow before any upload.
type CreateExpenseInput struct {
	Title            string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            string
	PurchaseAt       time.Time
	UploaderSubject  string
	OriginalFilename string
	MediaType        string
	Contents         []byte
	DueOn            *string
	InitialPayment   *CreatePaymentInput
	Extras           map[string]any
	Lines            []ExpenseLine
}

// ExpenseCreationApplication coordinates private file upload, metadata insert,
// and best-effort cleanup. Metadata-only updates and reads stay direct.
type ExpenseCreationApplication struct {
	store   Store
	objects storage.ObjectStore
}

func NewExpenseCreationApplication(store Store, objects storage.ObjectStore) *ExpenseCreationApplication {
	return &ExpenseCreationApplication{store: store, objects: objects}
}

// Create uses the caller's context for upload and persistence. The photo is
// optional: without Contents the expense is stored with NULL file fields. An
// unsuccessful upload can still leave an object, so every upload attempt is
// cleaned up unless the transaction commits. Cleanup retains context values,
// ignores caller cancellation, and has its own five-second deadline. The
// response is reloaded after commit so it carries the derived payment state.
func (a *ExpenseCreationApplication) Create(ctx context.Context, input CreateExpenseInput) (Expense, error) {
	id := uuid.New()
	hasFile := len(input.Contents) > 0
	if hasFile && a.objects == nil {
		return Expense{}, errExpenseStorageUnavailable
	}
	objectKey := "expenses/" + id.String()
	uploaded := false
	persisted := false
	defer func() {
		if uploaded && !persisted {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = a.objects.Delete(cleanupCtx, objectKey)
		}
	}()
	title := optionalTrim(input.Title)
	if title != nil && len(*title) > 200 {
		return Expense{}, errExpenseTitleTooLong
	}
	notes := optionalTrim(input.Notes)
	if notes != nil && len(*notes) > 10000 {
		return Expense{}, errExpenseNotesTooLong
	}
	// The due date and the optional payment are validated before the upload so
	// a rejected request never leaves an object behind.
	var dueOn *time.Time
	if input.DueOn != nil {
		parsed, err := time.Parse("2006-01-02", *input.DueOn)
		if err != nil {
			return Expense{}, errExpenseDueOnInvalid
		}
		dueOn = &parsed
	}
	var initialPayment *ExpensePaymentInsert
	if input.InitialPayment != nil {
		payment := *input.InitialPayment
		payment.EnteredAmount = strings.TrimSpace(payment.EnteredAmount)
		paymentMinor, err := toMinorUnits(payment.EnteredAmount)
		if err != nil {
			return Expense{}, errExpensePaymentInvalid
		}
		if !validPaymentMethod(payment.Method) {
			return Expense{}, errExpensePaymentMethod
		}
		paid, paidOK := new(big.Int).SetString(paymentMinor, 10)
		total, totalOK := new(big.Int).SetString(strings.TrimSpace(input.AmountMinorUnits), 10)
		if !paidOK || !totalOK {
			return Expense{}, errExpenseMetadata
		}
		if paid.Cmp(total) > 0 {
			return Expense{}, errExpensePaymentExceedsTotal
		}
		payment.AmountMinorUnits = paymentMinor
		if payment.PaidAt.IsZero() {
			payment.PaidAt = input.PurchaseAt
		}
		initialPayment = &ExpensePaymentInsert{
			EnteredAmount:    payment.EnteredAmount,
			AmountMinorUnits: payment.AmountMinorUnits,
			Method:           payment.Method,
			PaidAt:           payment.PaidAt,
		}
	}
	var storedKey, filename, mediaType *string
	var fileSize *int64
	if hasFile {
		name := cleanFilename(input.OriginalFilename)
		size := int64(len(input.Contents))
		// The storage limit is checked before the object is written, so a
		// refused upload leaves nothing behind.
		if err := a.store.AdmitStorage(ctx, size); err != nil {
			return Expense{}, err
		}
		storedKey, filename, mediaType, fileSize = &objectKey, &name, &input.MediaType, &size
		uploaded = true
		if err := a.objects.Put(ctx, objectKey, bytes.NewReader(input.Contents), size, input.MediaType); err != nil {
			return Expense{}, errExpenseUpload
		}
	}
	if err := a.store.InsertExpense(ctx, ExpenseInsert{
		ID: id.String(), Title: title, CategoryID: input.CategoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: input.Quantity, QuantityUnit: input.QuantityUnit, Notes: notes,
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: filename, MediaType: mediaType, FileSize: fileSize,
		ObjectKey: storedKey, DueOn: dueOn, InitialPayment: initialPayment,
		Extras: input.Extras, Lines: input.Lines,
	}); err != nil {
		if errors.Is(err, planlimits.ErrLimitReached) {
			return Expense{}, err
		}
		return Expense{}, errExpenseMetadata
	}
	persisted = true
	// The committed row is the read model, so the response carries the derived
	// paid, remaining, status, overdue, due date, and payment ledger. A load
	// failure after commit is not cleaned up: the expense already exists.
	created, _, err := a.store.Expense(ctx, id.String())
	if err != nil {
		return Expense{}, errExpenseMetadata
	}
	return created, nil
}

func validPaymentMethod(method string) bool {
	switch method {
	case "cash", "card", "transfer", "cheque", "other":
		return true
	}
	return false
}
