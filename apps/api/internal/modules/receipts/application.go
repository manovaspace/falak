package receipts

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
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
	errReceiptPayerRequired       = errors.New("payer account is required when a payment is recorded")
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
	// RequestedPaidAt is the paid_at the client sent, nil when it sent none. Only
	// this value enters the creation hash; PaidAt holds the defaulted instant.
	RequestedPaidAt *time.Time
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
	// RequestedPurchaseAt is the purchase_at the client sent, nil when it sent
	// none. Only this value enters the creation hash; PurchaseAt holds the
	// defaulted server time.
	RequestedPurchaseAt *time.Time
	UploaderSubject     string
	OriginalFilename    string
	MediaType           string
	Contents            []byte
	DueOn               *string
	InitialPayment      *CreatePaymentInput
	// PayerAccountID and ReceiverID are canonical UUID text or nil; the HTTP
	// layer has already checked that each row is active and in the organization.
	PayerAccountID *string
	ReceiverID     *string
	Extras         map[string]any
	Lines          []ReceiptLine
	// IdempotencyKey is optional. Trimmed, at most 64 characters. A key makes a
	// replayed create return the receipt it made when the body is the same, and
	// refuses a different body with ErrIdempotencyKeyConflict. Empty means none.
	IdempotencyKey string
}

// ReceiptCreationApplication coordinates private file upload, metadata insert,
// and best-effort cleanup. Metadata-only updates and reads stay direct.
type ReceiptCreationApplication struct {
	store   Store
	objects storage.ObjectStore
}

func NewReceiptCreationApplication(store Store, objects storage.ObjectStore) *ReceiptCreationApplication {
	return &ReceiptCreationApplication{store: store, objects: objects}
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
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return Receipt{}, errReceiptTitleTooLong
	}
	notes := optionalTrim(input.Notes)
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return Receipt{}, errReceiptNotesTooLong
	}
	// The due date and the optional payment are validated before the upload so
	// a rejected request never leaves an object behind.
	var dueOn *time.Time
	if input.DueOn != nil {
		parsed, err := time.Parse("2006-01-02", *input.DueOn)
		if err != nil {
			return Receipt{}, errReceiptDueOnInvalid
		}
		dueOn = &parsed
	}
	var initialPayment *ReceiptPaymentInsert
	if input.InitialPayment != nil {
		// A recorded payment must name the bank account that paid it.
		if input.PayerAccountID == nil {
			return Receipt{}, errReceiptPayerRequired
		}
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
		initialPayment = &ReceiptPaymentInsert{
			EnteredAmount:    payment.EnteredAmount,
			AmountMinorUnits: payment.AmountMinorUnits,
			Method:           payment.Method,
			PaidAt:           payment.PaidAt,
		}
	}
	// An idempotency key makes a retried create return the receipt it made. The
	// key and the request hash are checked before the upload, so a replay writes
	// no object, row, usage or outbox event.
	key := strings.TrimSpace(input.IdempotencyKey)
	if utf8.RuneCountInString(key) > 64 {
		return Receipt{}, errPaymentIdempotencyKey
	}
	var requestHash string
	if key != "" {
		hash, err := createRequestHash(input, hasFile, title, notes, initialPayment)
		if err != nil {
			return Receipt{}, errReceiptMetadata
		}
		requestHash = hash
		storedID, storedHash, found, err := a.store.ReceiptByCreationKey(ctx, key)
		if err != nil {
			return Receipt{}, errReceiptMetadata
		}
		if found {
			return a.replayCreate(ctx, storedID, storedHash, requestHash)
		}
	}
	var creationKey, creationHash *string
	if key != "" {
		creationKey, creationHash = &key, &requestHash
	}
	var storedKey, filename, mediaType *string
	var fileSize *int64
	if hasFile {
		name := cleanFilename(input.OriginalFilename)
		size := int64(len(input.Contents))
		// The storage limit is checked before the object is written, so a
		// refused upload leaves nothing behind.
		if err := a.store.AdmitStorage(ctx, size); err != nil {
			return Receipt{}, err
		}
		storedKey, filename, mediaType, fileSize = &objectKey, &name, &input.MediaType, &size
		uploaded = true
		if err := a.objects.Put(ctx, objectKey, bytes.NewReader(input.Contents), size, input.MediaType); err != nil {
			return Receipt{}, errReceiptUpload
		}
	}
	if err := a.store.InsertReceipt(ctx, ReceiptInsert{
		ID: id.String(), Title: title, CategoryID: input.CategoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: input.Quantity, QuantityUnit: input.QuantityUnit, Notes: notes,
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: filename, MediaType: mediaType, FileSize: fileSize,
		ObjectKey: storedKey, DueOn: dueOn, InitialPayment: initialPayment,
		PayerAccountID: input.PayerAccountID, ReceiverID: input.ReceiverID,
		Extras: input.Extras, Lines: input.Lines,
		CreationKey: creationKey, CreationHash: creationHash,
	}); err != nil {
		if errors.Is(err, planlimits.ErrLimitReached) {
			return Receipt{}, err
		}
		if errors.Is(err, errReceiptCreationKeyTaken) {
			// A concurrent create with this key committed first. The deferred cleanup
			// deletes this request's object; its key is unique to this request, so
			// the winner's object is not touched.
			storedID, storedHash, found, lookupErr := a.store.ReceiptByCreationKey(ctx, key)
			if lookupErr != nil || !found {
				return Receipt{}, errReceiptMetadata
			}
			return a.replayCreate(ctx, storedID, storedHash, requestHash)
		}
		return Receipt{}, errReceiptMetadata
	}
	persisted = true
	// The committed row is the read model, so the response carries the derived
	// paid, remaining, status, overdue, due date, and payment ledger. A load
	// failure after commit is not cleaned up: the receipt already exists.
	created, _, err := a.store.Receipt(ctx, id.String())
	if err != nil {
		return Receipt{}, errReceiptMetadata
	}
	return created, nil
}

// replayCreate answers a create whose key is already held. The same body returns
// the stored receipt; a different body is refused and nothing is written.
func (a *ReceiptCreationApplication) replayCreate(ctx context.Context, receiptID, storedHash, requestHash string) (Receipt, error) {
	if storedHash != requestHash {
		return Receipt{}, ErrIdempotencyKeyConflict
	}
	receipt, _, err := a.store.Receipt(ctx, receiptID)
	if err != nil {
		return Receipt{}, errReceiptMetadata
	}
	return receipt, nil
}

// createRequestHash hashes the create body as a replay must repeat it: the
// normalized text, the purchase_at and paid_at the client sent (never the
// server defaults), the file digest and name, the initial payment, extras and
// lines. The file fields are hashed only when a file is sent.
func createRequestHash(input CreateReceiptInput, hasFile bool, title, notes *string, payment *ReceiptPaymentInsert) (string, error) {
	extras, err := canonicalJSON(input.Extras)
	if err != nil {
		return "", err
	}
	lines, err := canonicalJSON(input.Lines)
	if err != nil {
		return "", err
	}
	fields := receiptHashFields{
		Title: textOrEmpty(title), CategoryID: input.CategoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: textOrEmpty(input.Quantity), QuantityUnit: textOrEmpty(input.QuantityUnit),
		Notes: textOrEmpty(notes), PurchaseAt: optionalHashTime(input.RequestedPurchaseAt), DueOn: textOrEmpty(input.DueOn),
		PayerAccountID: textOrEmpty(input.PayerAccountID), ReceiverID: textOrEmpty(input.ReceiverID),
		Extras: extras, Lines: lines,
	}
	if hasFile {
		fields.FileDigest = fileDigest(input.Contents)
		fields.OriginalFilename = cleanFilename(input.OriginalFilename)
		fields.MediaType = input.MediaType
	}
	if payment != nil {
		fields.HasPayment = true
		fields.PaymentEnteredAmount = payment.EnteredAmount
		fields.PaymentAmountMinorUnits = payment.AmountMinorUnits
		fields.PaymentMethod = payment.Method
		if input.InitialPayment != nil {
			fields.PaymentPaidAt = optionalHashTime(input.InitialPayment.RequestedPaidAt)
		}
	}
	return receiptRequestHash(fields), nil
}

// textOrEmpty reads an optional text field; an absent field hashes as "".
func textOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func validPaymentMethod(method string) bool {
	switch method {
	case "cash", "card", "transfer", "cheque", "other":
		return true
	}
	return false
}
