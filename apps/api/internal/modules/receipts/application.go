package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
)

var (
	errReceiptStorageUnavailable  = errors.New("receipt storage is unavailable")
	errReceiptTitleTooLong        = errors.New("title must be at most 200 characters")
	errReceiptNotesTooLong        = errors.New("notes must be at most 10000 characters")
	errReceiptUpload              = errors.New("unable to store receipt file")
	errReceiptMetadata            = errors.New("unable to save receipt metadata")
	errReceiptDueOnInvalid        = errors.New("due_on must be a calendar date (YYYY-MM-DD)")
	errReceiptPaymentInvalid      = errors.New("paid_amount must be a positive whole Toman value")
	errReceiptPaymentExceedsTotal = errors.New("paid_amount must not exceed the receipt amount")
	errReceiptPaymentMethod       = errors.New("payment_method must be cash, card, transfer, cheque, or other")
)

// CreatePaymentInput is the optional payment recorded with the receipt. The
// minor units are Rial (10 per Toman) and are re-derived from EnteredAmount by
// the creation workflow. A create-time payment takes no idempotency key: it is
// not retried on its own.
type CreatePaymentInput struct {
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
}

// CreateReceiptInput carries the validated purchase fields and file bytes
// checked for size and content signature by the HTTP handler. Title, notes,
// and filename are normalized by the creation workflow before any upload.
type CreateReceiptInput struct {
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
}

// ReceiptCreationApplication coordinates private file upload, metadata insert,
// and best-effort cleanup. Metadata-only updates and reads stay direct.
type ReceiptCreationApplication struct {
	db      *sql.DB
	objects storage.ObjectStore
}

func NewReceiptCreationApplication(db *sql.DB, objects storage.ObjectStore) *ReceiptCreationApplication {
	return &ReceiptCreationApplication{db: db, objects: objects}
}

// Create uses the caller's context for upload and persistence. The photo is
// optional: without Contents the receipt is stored with NULL file fields. An
// unsuccessful upload can still leave an object, so every upload attempt is
// cleaned up unless the transaction commits. Cleanup retains context values,
// ignores caller cancellation, and has its own five-second deadline. The
// response is reloaded after commit so it carries the derived payment state.
func (a *ReceiptCreationApplication) Create(ctx context.Context, input CreateReceiptInput) (Receipt, error) {
	id := uuid.New()
	hasFile := len(input.Contents) > 0
	if hasFile && a.objects == nil {
		return Receipt{}, errReceiptStorageUnavailable
	}
	objectKey := "receipts/" + id.String()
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
		return Receipt{}, errReceiptTitleTooLong
	}
	notes := optionalTrim(input.Notes)
	if notes != nil && len(*notes) > 10000 {
		return Receipt{}, errReceiptNotesTooLong
	}
	// The due date and the optional payment are validated before the upload so
	// a rejected request never leaves an object behind.
	var dueOn any
	if input.DueOn != nil {
		parsed, err := time.Parse("2006-01-02", *input.DueOn)
		if err != nil {
			return Receipt{}, errReceiptDueOnInvalid
		}
		dueOn = parsed
	}
	var initialPayment *CreatePaymentInput
	if input.InitialPayment != nil {
		payment := *input.InitialPayment
		payment.EnteredAmount = strings.TrimSpace(payment.EnteredAmount)
		paymentMinor, err := toMinorUnits(payment.EnteredAmount)
		if err != nil {
			return Receipt{}, errReceiptPaymentInvalid
		}
		if !validPaymentMethod(payment.Method) {
			return Receipt{}, errReceiptPaymentMethod
		}
		paid, paidOK := new(big.Int).SetString(paymentMinor, 10)
		total, totalOK := new(big.Int).SetString(strings.TrimSpace(input.AmountMinorUnits), 10)
		if !paidOK || !totalOK {
			return Receipt{}, errReceiptMetadata
		}
		if paid.Cmp(total) > 0 {
			return Receipt{}, errReceiptPaymentExceedsTotal
		}
		payment.AmountMinorUnits = paymentMinor
		if payment.PaidAt.IsZero() {
			payment.PaidAt = input.PurchaseAt
		}
		initialPayment = &payment
	}
	var storedKey, filename, mediaType *string
	var fileSize *int64
	if hasFile {
		name := cleanFilename(input.OriginalFilename)
		size := int64(len(input.Contents))
		storedKey, filename, mediaType, fileSize = &objectKey, &name, &input.MediaType, &size
		uploaded = true
		if err := a.objects.Put(ctx, objectKey, bytes.NewReader(input.Contents), size, input.MediaType); err != nil {
			return Receipt{}, errReceiptUpload
		}
	}
	// The receipt and its optional first payment commit together. A create-time
	// payment has no idempotency key: NULL is the absence of one, not a value.
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return Receipt{}, errReceiptMetadata
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, `INSERT INTO receipts(id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key,due_on)
	VALUES($1,$2,$3,'IRR','toman',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`, id, title, input.CategoryID, input.EnteredAmount, input.AmountMinorUnits, input.Quantity, input.QuantityUnit, notes, input.PurchaseAt, input.UploaderSubject, filename, mediaType, fileSize, storedKey, dueOn)
	if err != nil {
		return Receipt{}, errReceiptMetadata
	}
	if initialPayment != nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
	VALUES($1,$2,$3,$4,$5,$6,$7,NULL)`, uuid.New(), id, initialPayment.EnteredAmount, initialPayment.AmountMinorUnits, initialPayment.PaidAt.UTC(), initialPayment.Method, input.UploaderSubject)
		if err != nil {
			return Receipt{}, errReceiptMetadata
		}
	}
	if err := tx.Commit(); err != nil {
		return Receipt{}, errReceiptMetadata
	}
	persisted = true
	// The committed row is the read model, so the response carries the derived
	// paid, remaining, status, overdue, due date, and payment ledger. A load
	// failure after commit is not cleaned up: the receipt already exists.
	created, _, err := loadReceipt(ctx, a.db, id.String())
	if err != nil {
		return Receipt{}, errReceiptMetadata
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
