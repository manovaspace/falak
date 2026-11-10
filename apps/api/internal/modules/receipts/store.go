package receipts

import (
	"context"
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
	Extras           map[string]any
	Lines            []ReceiptLine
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
	ID               uuid.UUID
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
	Extras           map[string]any
	SetExtras        bool
	Lines            []ReceiptLine
	SetLines         bool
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
	Categories(ctx context.Context) ([]ReceiptCategory, error)
	CategoryActive(ctx context.Context, id uuid.UUID) (bool, error)
	CategoryNames(ctx context.Context, id uuid.UUID) (nameFA, nameEN string, err error)

	CountReceipts(ctx context.Context, where string, args []any) (int, error)
	ListReceipts(ctx context.Context, query ReceiptListQuery) ([]Receipt, error)
	Receipt(ctx context.Context, id string) (Receipt, *string, error)
	InsertReceipt(ctx context.Context, insert ReceiptInsert) error
	// AdmitStorage refuses an upload of size bytes over the plan's storage limit
	// before the file is written (planlimits.Limits.Admit).
	AdmitStorage(ctx context.Context, size int64) error
	UpdateReceipt(ctx context.Context, update ReceiptUpdate) error
	ExportReceipts(ctx context.Context, where string, args []any) (io.ReadCloser, error)

	RecordPayment(ctx context.Context, payment PaymentRecord) (Payment, error)
	VoidPayment(ctx context.Context, receiptID, paymentID, actor, reason string) (Payment, error)

	// GetFieldConfig and SaveFieldConfig own the organization's optional
	// receipt field allowlist and the receipt-line capability (ADR-053).
	GetFieldConfig(ctx context.Context) (OrgFieldConfig, error)
	SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error)
}
