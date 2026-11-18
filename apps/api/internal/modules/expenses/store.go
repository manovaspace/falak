package expenses

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

// ExpenseCategory is one active expense category as the API returns it.
type ExpenseCategory struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	NameFA    string `json:"name_fa"`
	NameEN    string `json:"name_en"`
	SortOrder int    `json:"sort_order"`
}

// ExpenseListQuery is one page of the expense list. The HTTP layer builds the
// filter, rank, and order fragments from its query string; the store owns every
// statement that runs.
type ExpenseListQuery struct {
	Where    string
	Args     []any
	Order    string
	PageSize int
	Offset   int
}

// ExpenseInsert is a validated expense and its optional first payment. Both rows
// commit in one transaction, exactly as the create workflow always did.
type ExpenseInsert struct {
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
	InitialPayment   *ExpensePaymentInsert
	Extras           map[string]any
	Lines            []ExpenseLine
}

// ExpensePaymentInsert is the optional payment recorded with a new expense. It
// carries no idempotency key: a create-time payment is never retried alone.
type ExpensePaymentInsert struct {
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
}

// ExpenseUpdate is a validated metadata edit. SetDueOn distinguishes "leave the
// due date alone" from "clear it" (DueOn nil with SetDueOn true).
type ExpenseUpdate struct {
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
	Lines            []ExpenseLine
	SetLines         bool
}

// PaymentRecord is a validated payment the store records against one expense.
type PaymentRecord struct {
	ExpenseID        string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        *string
	Note             *string
	ActorSubject     string
	IdempotencyKey   string
}

// Store is everything the expenses module does with the database: categories,
// expense reads and writes, the payment ledger, and the CSV export. SQL and
// transaction boundaries live in the Postgres implementation, never in the
// HTTP handlers.
type Store interface {
	Categories(ctx context.Context) ([]ExpenseCategory, error)
	CategoryActive(ctx context.Context, id uuid.UUID) (bool, error)
	CategoryNames(ctx context.Context, id uuid.UUID) (nameFA, nameEN string, err error)

	CountExpenses(ctx context.Context, where string, args []any) (int, error)
	ListExpenses(ctx context.Context, query ExpenseListQuery) ([]Expense, error)
	Expense(ctx context.Context, id string) (Expense, *string, error)
	InsertExpense(ctx context.Context, insert ExpenseInsert) error
	// AdmitStorage refuses an upload of size bytes over the plan's storage limit
	// before the file is written (planlimits.Limits.Admit).
	AdmitStorage(ctx context.Context, size int64) error
	UpdateExpense(ctx context.Context, update ExpenseUpdate) error
	ExportExpenses(ctx context.Context, where string, args []any) (io.ReadCloser, error)

	RecordPayment(ctx context.Context, payment PaymentRecord) (Payment, error)
	VoidPayment(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error)

	// GetFieldConfig and SaveFieldConfig own the organization's optional
	// expense field allowlist and the expense-line capability (ADR-053).
	GetFieldConfig(ctx context.Context) (OrgFieldConfig, error)
	SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error)
}
