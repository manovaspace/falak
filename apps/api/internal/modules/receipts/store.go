package receipts

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

// ReceiptCategory is one active receipt category as the API returns it.
type ReceiptCategory struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	NameFA    string `json:"name_fa"`
	NameEN    string `json:"name_en"`
	SortOrder int    `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

// ReceiptCategoryInsert is a validated new category to create for an org.
type ReceiptCategoryInsert struct {
	ID        string
	Slug      string
	NameFA    string
	NameEN    string
	SortOrder int
}

// ReceiptCategoryUpdate is a partial update for an existing category.
// SetActive distinguishes "leave alone" from an explicit toggle.
type ReceiptCategoryUpdate struct {
	ID        uuid.UUID
	NameFA    *string
	NameEN    *string
	SetActive bool
	Active    bool
}

// ReceiptListQuery is one page of the receipt list. The HTTP layer builds the
// filter, rank, and order fragments from its query string; the store owns every
// statement that runs.
type ReceiptListQuery struct {
	Where    string
	Args     []any
	Order    string
	PageSize int
	Offset   int
}

// ReceiptInsert is a validated receipt and its optional first payment. Both rows
// commit in one transaction, exactly as the create workflow always did.
type ReceiptInsert struct {
	ID               string
	Title            *string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            *string
	PurchaseAt       time.Time
	UploaderSubject  string
	OriginalFilename *string
	MediaType        *string
	FileSize         *int64
	ObjectKey        *string
	DueOn            *time.Time
	InitialPayment   *ReceiptPaymentInsert
	// PayerAccountID and ReceiverID are canonical UUID text or nil. The HTTP
	// layer has already checked that each row is active and in the organization.
	PayerAccountID *string
	ReceiverID     *string
	Extras         map[string]any
	Lines          []ReceiptLine
	// CreationKey and CreationHash are set together when the create carried an
	// idempotency key; both are nil otherwise. The store writes them in the
	// receipt's transaction.
	CreationKey  *string
	CreationHash *string
}

// ReceiptPaymentInsert is the optional payment recorded with a new receipt. It
// carries no idempotency key: a create-time payment is never retried alone.
type ReceiptPaymentInsert struct {
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
}

// ReceiptUpdate is a validated metadata edit. SetDueOn distinguishes "leave the
// due date alone" from "clear it" (DueOn nil with SetDueOn true).
type ReceiptUpdate struct {
	ID uuid.UUID
	// ExpectedVersion is the version the caller edited from. Nil skips the check.
	ExpectedVersion *int
	// Actor is the authenticated subject recorded on the revision the edit appends.
	Actor            string
	Title            *string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            *string
	PurchaseAt       time.Time
	SetDueOn         bool
	DueOn            *time.Time
	// SetPayerAccount and SetReceiverID distinguish "leave alone" from "clear"
	// (the field set with a nil value).
	SetPayerAccount bool
	PayerAccountID  *uuid.UUID
	SetReceiverID   bool
	ReceiverID      *uuid.UUID
	Extras          map[string]any
	SetExtras       bool
	Lines           []ReceiptLine
	SetLines        bool
}

// RestoreInput asks the store to make a receipt match an earlier revision. The
// caller loads the target snapshot and builds Edit from it after the same checks
// an edit gets; the store sets the receipt, version and actor on Edit.
type RestoreInput struct {
	ReceiptID       uuid.UUID
	Revision        int
	ExpectedVersion *int
	Actor           string
	Edit            ReceiptUpdate
}

// PaymentRecord is a validated payment the store records against one receipt.
type PaymentRecord struct {
	ReceiptID        string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        *string
	Note             *string
	ActorSubject     string
	IdempotencyKey   string
}

// Store is everything the receipts module does with the database: categories,
// receipt reads and writes, the payment ledger, and the CSV export. SQL and
// transaction boundaries live in the Postgres implementation, never in the
// HTTP handlers.
type Store interface {
	// Categories returns active categories. If includeInactive is true,
	// returns all categories (requires the caller to check receipts.categories.manage).
	Categories(ctx context.Context, includeInactive bool) ([]ReceiptCategory, error)
	CategoryActive(ctx context.Context, id uuid.UUID) (bool, error)
	CategoryNames(ctx context.Context, id uuid.UUID) (nameFA, nameEN string, err error)
	InsertReceiptCategory(ctx context.Context, insert ReceiptCategoryInsert) (ReceiptCategory, error)
	UpdateReceiptCategory(ctx context.Context, update ReceiptCategoryUpdate) (ReceiptCategory, error)

	CountReceipts(ctx context.Context, where string, args []any) (int, error)
	ListReceipts(ctx context.Context, query ReceiptListQuery) ([]Receipt, error)
	Receipt(ctx context.Context, id string) (Receipt, *string, error)
	// ReceiptByCreationKey returns the receipt created under an idempotency key in
	// the caller's organization and the creation hash stored with it. found is
	// false when no receipt holds the key.
	ReceiptByCreationKey(ctx context.Context, key string) (receiptID, creationHash string, found bool, err error)
	InsertReceipt(ctx context.Context, insert ReceiptInsert) error
	// AdmitStorage refuses an upload of size bytes over the plan's storage limit
	// before the file is written (planlimits.Limits.Admit).
	AdmitStorage(ctx context.Context, size int64) error
	UpdateReceipt(ctx context.Context, update ReceiptUpdate) error
	ExportReceipts(ctx context.Context, where string, args []any) (io.ReadCloser, error)

	// ListRevisions returns one page of a receipt's history, newest first, and
	// the total number of revisions. Revision returns one revision with its
	// snapshot. RestoreRevision applies an edit built from an older revision
	// and appends a restored revision when the receipt changes.
	ListRevisions(ctx context.Context, receiptID string, limit, offset int) ([]Revision, int, error)
	Revision(ctx context.Context, receiptID string, revision int) (Revision, error)
	RestoreRevision(ctx context.Context, input RestoreInput) error

	RecordPayment(ctx context.Context, payment PaymentRecord) (Payment, error)
	VoidPayment(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error)

	// GetFieldConfig and SaveFieldConfig own the organization's optional
	// receipt field allowlist and the receipt-line capability (ADR-053).
	GetFieldConfig(ctx context.Context) (OrgFieldConfig, error)
	SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error)

	// Bank accounts and receivers are organization reference lists. Every
	// method is scoped to the organization in the context.
	BankAccounts(ctx context.Context, filter ReferenceListFilter) ([]BankAccount, error)
	BankAccount(ctx context.Context, id uuid.UUID) (BankAccount, error)
	InsertBankAccount(ctx context.Context, input BankAccountInput) (BankAccount, error)
	UpdateBankAccount(ctx context.Context, id uuid.UUID, patch BankAccountPatch) (BankAccount, error)

	Receivers(ctx context.Context, filter ReferenceListFilter) ([]Receiver, error)
	Receiver(ctx context.Context, id uuid.UUID) (Receiver, error)
	InsertReceiver(ctx context.Context, input ReceiverInput) (Receiver, error)
	UpdateReceiver(ctx context.Context, id uuid.UUID, patch ReceiverPatch) (Receiver, error)
}

// ErrReceiptCategoryNotFound reports a category that does not exist in the org.
// ErrReceiptCategoryConflict reports a duplicate slug within the org.
// ErrBankAccountNotFound and ErrReceiverNotFound report a reference row that
// does not exist in the caller's organization. The HTTP layer maps both to 404.
var (
	ErrReceiptCategoryNotFound = errors.New("receipt category not found")
	ErrReceiptCategoryConflict = errors.New("receipt category with this name already exists")
	ErrBankAccountNotFound     = errors.New("bank account not found")
	ErrReceiverNotFound        = errors.New("receiver not found")
	// ErrReceiptVersionConflict reports an edit or restore that started from a
	// version the receipt no longer has. The HTTP layer maps it to 409.
	ErrReceiptVersionConflict = errors.New("receipt was changed since it was loaded")
	// ErrRevisionNotFound reports a revision number the receipt does not have.
	ErrRevisionNotFound = errors.New("receipt revision not found")
	// errReceiptCreationKeyTaken reports that a concurrent create committed the
	// same creation key first. The application looks that receipt up.
	errReceiptCreationKeyTaken = errors.New("receipt creation key is already used")
)

// BankAccount is one organization bank account as the API returns it. A bank
// account belongs to exactly one holder: HolderSubject is set only when that
// holder has a system account.
type BankAccount struct {
	ID            string    `json:"id"`
	HolderName    string    `json:"holder_name"`
	HolderSubject *string   `json:"holder_subject"`
	BankName      string    `json:"bank_name"`
	AccountRef    *string   `json:"account_ref"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Receiver is one organization receiver as the API returns it.
type Receiver struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Phone       *string   `json:"phone"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ReferenceListFilter is the query shared by the bank account and receiver
// lists. Search is the raw term; the store escapes and normalises it.
type ReferenceListFilter struct {
	IncludeInactive bool
	Search          string
}

// BankAccountInput creates a bank account. A nil or empty optional field is
// stored as NULL.
type BankAccountInput struct {
	HolderName    string
	HolderSubject *string
	BankName      string
	AccountRef    *string
}

// BankAccountPatch changes the fields that are set. A nil field keeps its
// stored value; an empty optional string clears it.
type BankAccountPatch struct {
	HolderName    *string
	HolderSubject *string
	BankName      *string
	AccountRef    *string
	IsActive      *bool
}

// ReceiverInput creates a receiver. A nil or empty optional field is stored as
// NULL; IsActive defaults to true when the caller leaves it nil.
type ReceiverInput struct {
	Name        string
	Description *string
	Phone       *string
	IsActive    *bool
}

// ReceiverPatch changes the fields that are set, with the same rules as
// BankAccountPatch.
type ReceiverPatch struct {
	Name        *string
	Description *string
	Phone       *string
	IsActive    *bool
}
