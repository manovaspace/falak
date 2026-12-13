package expenses

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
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
	errExpenseAccountRequired     = errors.New("account account is required when a payment is recorded")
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
	// RequestedPaidAt is the paid_at the client sent, nil when it sent none. Only
	// this value enters the creation hash; PaidAt holds the defaulted instant.
	RequestedPaidAt *time.Time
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
	// RequestedPurchaseAt is the purchase_at the client sent, nil when it sent
	// none. Only this value enters the creation hash; PurchaseAt holds the
	// defaulted server time.
	RequestedPurchaseAt *time.Time
	UploaderSubject     string
	OriginalFilename    string
	MediaType           string
	Contents            []byte
	RawContents         []byte
	RawFilename         string
	RawMediaType        string
	DueOn               *string
	InitialPayment      *CreatePaymentInput
	// AccountID, ProviderID and SiteID are canonical UUID text or nil; the HTTP
	// layer has already checked that each row is active/valid in the organization.
	AccountID  *string
	ProviderID *string
	SiteID     *string
	Extras     map[string]any
	Lines      []ExpenseLine
	// IdempotencyKey is optional. Trimmed, at most 64 characters. A key makes a
	// replayed create return the expense it made when the body is the same, and
	// refuses a different body with ErrIdempotencyKeyConflict. Empty means none.
	IdempotencyKey string
}

// ExpenseCreationApplication coordinates private file upload, metadata insert,
// and best-effort cleanup. Metadata-only updates and reads stay direct.
type ExpenseCreationApplication struct {
	store     Store
	objects   storage.ObjectStore
	lifecycle ObjectLifecycle
}

func NewExpenseCreationApplication(store Store, objects storage.ObjectStore) *ExpenseCreationApplication {
	return &ExpenseCreationApplication{store: store, objects: objects}
}

func (a *ExpenseCreationApplication) WithObjectLifecycle(lifecycle ObjectLifecycle) *ExpenseCreationApplication {
	a.lifecycle = lifecycle
	return a
}

// Create uses the caller's context for upload and persistence. The photo is
// optional. Stable operations preserve uploaded bytes for metadata retries.
// Other failed attempts schedule cleanup with a five-second deadline. Cleanup
// retains context values and ignores caller cancellation. A successful commit
// reloads the expense so the response includes the derived payment state.
func (a *ExpenseCreationApplication) Create(ctx context.Context, input CreateExpenseInput) (Expense, error) {
	id := uuid.New()
	hasFile := len(input.Contents) > 0
	if hasFile && a.objects == nil {
		return Expense{}, errExpenseStorageUnavailable
	}
	// The "receipts/" prefix predates the rename: objects already stored under
	// it stay reachable without a copy.
	objectKey := "receipts/" + id.String()
	uploaded := false
	persisted := false
	var managedTicket storageobjects.Ticket
	stableUpload := false
	defer func() {
		if uploaded && !persisted {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if a.lifecycle != nil {
				if !stableUpload {
					_ = a.lifecycle.Abandon(cleanupCtx, managedTicket)
				}
			} else {
				_ = a.objects.Delete(cleanupCtx, objectKey)
			}
		}
	}()
	title := optionalTrim(input.Title)
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return Expense{}, errExpenseTitleTooLong
	}
	notes := optionalTrim(input.Notes)
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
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
		// A recorded payment must name the account that paid it.
		if input.AccountID == nil {
			return Expense{}, errExpenseAccountRequired
		}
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
	// An idempotency key makes a retried create return the expense it made. The
	// key and the request hash are checked before the upload, so a replay writes
	// no object, row, usage or outbox event.
	key := strings.TrimSpace(input.IdempotencyKey)
	if utf8.RuneCountInString(key) > 64 {
		return Expense{}, errPaymentIdempotencyKey
	}
	var requestHash string
	if key != "" {
		hash, err := createRequestHash(input, hasFile, title, notes, initialPayment)
		if err != nil {
			return Expense{}, errExpenseMetadata
		}
		requestHash = hash
		storedID, storedHash, found, err := a.store.ExpenseByCreationKey(ctx, key)
		if err != nil {
			return Expense{}, errExpenseMetadata
		}
		if found {
			return a.replayCreate(ctx, storedID, storedHash, requestHash)
		}
	}
	var creationKey, creationHash *string
	if key != "" {
		creationKey, creationHash = &key, &requestHash
	}
	var storedKey, filename, mediaType, sha256Sum *string
	var fileSize *int64
	if hasFile {
		name := cleanFilename(input.OriginalFilename)
		size := int64(len(input.Contents))
		sum := sha256Hex(input.Contents)
		// The storage limit is checked before the object is written, so a
		// refused upload leaves nothing behind.
		if a.lifecycle != nil {
			uploadCtx := ctx
			if key != "" {
				operation := "finance:create:" + sha256Hex([]byte(key))
				attachmentID := uuid.NewSHA1(tenancy.MustOrg(ctx), []byte(operation))
				uploadCtx = withFinanceUploadIdentity(ctx, operation, attachmentID, requestHash)
				stableUpload = true
			}
			if input.RawContents != nil {
				uploadCtx = context.WithValue(uploadCtx, rawFileContextKey{}, rawFileIdentity{input.RawFilename, input.RawMediaType, sha256Hex(input.RawContents)})
			}
			ticket, _, err := uploadManaged(uploadCtx, a.lifecycle, name, input.Contents, 0)
			if err != nil {
				return Expense{}, err
			}
			managedTicket = ticket
			objectKey = ticket.ObjectKey
			name, input.MediaType, size, sum = ticket.Upload.Filename, ticket.Upload.MediaType, ticket.Upload.SizeBytes, ticket.Upload.SHA256
			uploaded = true
		} else {
			if err := a.store.AdmitStorage(ctx, size); err != nil {
				return Expense{}, err
			}
			uploaded = true
			if err := a.objects.Put(ctx, objectKey, bytes.NewReader(input.Contents), size, input.MediaType); err != nil {
				return Expense{}, errExpenseUpload
			}
		}
		storedKey, filename, mediaType, fileSize, sha256Sum = &objectKey, &name, &input.MediaType, &size, &sum
	}
	if err := a.store.InsertExpense(ctx, ExpenseInsert{
		ID: id.String(), Title: title, CategoryID: input.CategoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: input.Quantity, QuantityUnit: input.QuantityUnit, Notes: notes,
		PurchaseAt: input.PurchaseAt, UploaderSubject: input.UploaderSubject,
		OriginalFilename: filename, MediaType: mediaType, FileSize: fileSize,
		ObjectKey: storedKey, SHA256: sha256Sum, DueOn: dueOn, InitialPayment: initialPayment,
		AccountID: input.AccountID, ProviderID: input.ProviderID, SiteID: input.SiteID,
		Extras: input.Extras, Lines: input.Lines,
		CreationKey: creationKey, CreationHash: creationHash,
	}); err != nil {
		if errors.Is(err, errExpenseCreationKeyTaken) || stableUpload {
			// A concurrent request can retain the shared object before this insert.
			// Return its committed expense before applying admission errors again.
			storedID, storedHash, found, lookupErr := a.store.ExpenseByCreationKey(ctx, key)
			if lookupErr == nil && found {
				return a.replayCreate(ctx, storedID, storedHash, requestHash)
			}
			if lookupErr != nil {
				return Expense{}, errExpenseMetadata
			}
		}
		if errors.Is(err, planlimits.ErrLimitReached) || errors.Is(err, ErrPeriodClosed) {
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

// replayCreate answers a create whose key is already held. The same body returns
// the stored expense; a different body is refused and nothing is written.
func (a *ExpenseCreationApplication) replayCreate(ctx context.Context, expenseID, storedHash, requestHash string) (Expense, error) {
	if storedHash != requestHash {
		return Expense{}, ErrIdempotencyKeyConflict
	}
	expense, _, err := a.store.Expense(ctx, expenseID)
	if err != nil {
		return Expense{}, errExpenseMetadata
	}
	return expense, nil
}

// createRequestHash hashes the create body as a replay must repeat it: the
// normalized text, the purchase_at and paid_at the client sent (never the
// server defaults), the file digest and name, the initial payment, extras and
// lines. The file fields are hashed only when a file is sent.
func createRequestHash(input CreateExpenseInput, hasFile bool, title, notes *string, payment *ExpensePaymentInsert) (string, error) {
	extras, err := canonicalJSON(input.Extras)
	if err != nil {
		return "", err
	}
	lines, err := canonicalJSON(input.Lines)
	if err != nil {
		return "", err
	}
	fields := expenseHashFields{
		Title: textOrEmpty(title), CategoryID: input.CategoryID,
		EnteredAmount: input.EnteredAmount, AmountMinorUnits: input.AmountMinorUnits,
		Quantity: textOrEmpty(input.Quantity), QuantityUnit: textOrEmpty(input.QuantityUnit),
		Notes: textOrEmpty(notes), PurchaseAt: optionalHashTime(input.RequestedPurchaseAt), DueOn: textOrEmpty(input.DueOn),
		AccountID: textOrEmpty(input.AccountID), ProviderID: textOrEmpty(input.ProviderID),
		SiteID: textOrEmpty(input.SiteID),
		Extras: extras, Lines: lines,
	}
	if hasFile {
		contents, filename, mediaType := input.Contents, input.OriginalFilename, input.MediaType
		if input.RawContents != nil {
			contents, filename, mediaType = input.RawContents, input.RawFilename, input.RawMediaType
		}
		fields.FileDigest = fileDigest(contents)
		fields.OriginalFilename = cleanFilename(filename)
		fields.MediaType = mediaType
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
	return expenseRequestHash(fields), nil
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
