package expenses

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

// ExpenseCategory is one expense category as the API returns it.
type ExpenseCategory struct {
	ID                   string           `json:"id"`
	ParentID             *string          `json:"parent_id"`
	Depth                int              `json:"depth"`
	Nature               CategoryNature   `json:"nature"`
	NatureLocked         bool             `json:"nature_locked"`
	Slug                 string           `json:"slug"`
	NameFA               string           `json:"name_fa"`
	NameEN               string           `json:"name_en"`
	StandardCategoryCode *string          `json:"standard_category_code"`
	FieldToggles         CoreFieldToggles `json:"field_toggles"`
	SortOrder            int              `json:"sort_order"`
	IsActive             bool             `json:"is_active"`
}

// ExpenseCategoryInsert is a validated new category to create for an org.
type ExpenseCategoryInsert struct {
	ID                   string
	ParentID             *uuid.UUID
	Nature               *CategoryNature
	Slug                 string
	NameFA               string
	NameEN               string
	StandardCategoryCode *string
	FieldToggles         *CoreFieldToggles
	SortOrder            int
	Actor                string
}

// ExpenseCategoryUpdate is a partial update for an existing category.
// Set* flags distinguish "leave alone" from explicit updates or clears.
type ExpenseCategoryUpdate struct {
	ID                   uuid.UUID
	Actor                string
	NameFA               *string
	NameEN               *string
	Nature               *CategoryNature
	SetParentID          bool
	ParentID             *uuid.UUID
	SetStandardCode      bool
	StandardCategoryCode *string
	FieldToggles         *CoreFieldTogglesPatch
	SortOrder            *int
	SetActive            bool
	Active               bool
}

// ExpenseListFilter is the typed expense list filter. A nil pointer or a false
// flag leaves that filter out, so the zero value matches every posted expense.
type ExpenseListFilter struct {
	// Search is the LIKE-escaped search term; nil when the caller asked for no search.
	Search      *string
	Status      *string
	CategoryID  *uuid.UUID
	AccountID   *uuid.UUID
	ProviderID  *uuid.UUID
	SiteID      *uuid.UUID
	From        *time.Time
	To          *time.Time
	HidePayroll bool
	Scope       SiteScopeFilter
}

// ExpenseListPage is one page of the expense list: the filter, the sort key
// (empty means newest) and the page window.
type ExpenseListPage struct {
	Filter   ExpenseListFilter
	Sort     string
	PageSize int
	Offset   int
}

// SiteScopeFilter narrows list, draft, export, and summary queries to the
// caller's permitted sites. Restrict=false means organization-wide access.
// Restrict=true with an empty SiteIDs slice (and no Own sites) matches zero rows
// and strictly excludes organization-wide (NULL site_id) records.
type SiteScopeFilter struct {
	Restrict     bool
	SiteIDs      []uuid.UUID
	OwnAllSites  bool
	OwnSiteIDs   []uuid.UUID
	OwnerSubject string
}

// DraftListFilter narrows the open expense drafts returned to a caller.
type DraftListFilter struct {
	// EntryType is out (bill drafts, the default) or in (asset-sale drafts).
	EntryType  string
	AuthorOnly bool
	Author     string
	StaleOnly  bool
	SiteScope  SiteScopeFilter
	PageSize   int
	Offset     int
}

// DraftInsert is a partial or complete expense saved as a server-side draft.
type DraftInsert struct {
	ID               string
	Title            *string
	CategoryID       *string
	EnteredAmount    *string
	AmountMinorUnits *string
	Quantity         *string
	QuantityUnit     *string
	Notes            *string
	ReferenceNo      *string
	PurchaseAt       *time.Time
	DueOn            *time.Time
	AccountID        *string
	ProviderID       *string
	SiteID           *string
	PaidAmount       *string
	PaymentMethod    *string
	PaidAt           *time.Time
	PaidAll          bool
	Step             int
	UploaderSubject  string
	OriginalFilename *string
	MediaType        *string
	FileSize         *int64
	ObjectKey        *string
	SHA256           *string
	Extras           map[string]any
	Lines            []ExpenseLine
}

// DraftUpdate is a partial update to an open draft. Each Set* flag separates
// "leave alone" from "set or clear".
type DraftUpdate struct {
	ID               uuid.UUID
	Actor            string
	SetTitle         bool
	Title            *string
	SetCategoryID    bool
	CategoryID       *uuid.UUID
	SetAmount        bool
	EnteredAmount    *string
	AmountMinorUnits *string
	SetQuantity      bool
	Quantity         *string
	QuantityUnit     *string
	SetNotes         bool
	Notes            *string
	SetReferenceNo   bool
	ReferenceNo      *string
	SetPurchaseAt    bool
	PurchaseAt       *time.Time
	SetDueOn         bool
	DueOn            *time.Time
	SetAccount       bool
	AccountID        *uuid.UUID
	SetProviderID    bool
	ProviderID       *uuid.UUID
	SetSiteID        bool
	SiteID           *uuid.UUID
	SetPaidAmount    bool
	PaidAmount       *string
	SetPaymentMethod bool
	PaymentMethod    *string
	SetPaidAt        bool
	PaidAt           *time.Time
	SetPaidAll       bool
	PaidAll          bool
	SetStep          bool
	Step             int
	SetExtras        bool
	Extras           map[string]any
	SetLines         bool
	Lines            []ExpenseLine
	SetFile          bool
	OriginalFilename *string
	MediaType        *string
	FileSize         *int64
	ObjectKey        *string
	SHA256           *string
}

// DraftPost carries the fully validated fields that promote a draft to posted.
type DraftPost struct {
	ID               uuid.UUID
	Actor            string
	Title            *string
	CategoryID       uuid.UUID
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            *string
	ReferenceNo      *string
	PurchaseAt       time.Time
	DueOn            *time.Time
	AccountID        *uuid.UUID
	ProviderID       *uuid.UUID
	SiteID           *uuid.UUID
	InitialPayment   *ExpensePaymentInsert
	Extras           map[string]any
	Lines            []ExpenseLine
	SetFile          bool
	OriginalFilename *string
	MediaType        *string
	FileSize         *int64
	ObjectKey        *string
	SHA256           *string
	CreationKey      *string
	CreationHash     *string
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
	ReferenceNo      *string
	PurchaseAt       time.Time
	UploaderSubject  string
	OriginalFilename *string
	MediaType        *string
	FileSize         *int64
	ObjectKey        *string
	SHA256           *string
	DueOn            *time.Time
	InitialPayment   *ExpensePaymentInsert
	// AccountID, ProviderID and SiteID are canonical UUID text or nil. The HTTP
	// layer has already checked that each row is active/valid in the organization.
	AccountID  *string
	ProviderID *string
	SiteID     *string
	Extras     map[string]any
	Lines      []ExpenseLine
	// CreationKey and CreationHash are set together when the create carried an
	// idempotency key; both are nil otherwise. The store writes them in the
	// expense's transaction.
	CreationKey  *string
	CreationHash *string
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
	ID uuid.UUID
	// ExpectedVersion is the version the caller edited from. Nil skips the check.
	ExpectedVersion *int
	// Actor is the authenticated subject recorded on the revision the edit appends.
	Actor            string
	IsTransfer       bool
	Title            *string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            *string
	ReferenceNo      *string
	PurchaseAt       time.Time
	SetDueOn         bool
	DueOn            *time.Time
	// SetAccount, SetProviderID and SetSiteID distinguish "leave alone" from
	// "clear" (the field set with a nil value).
	SetAccount             bool
	AccountID              *uuid.UUID
	SetToAccount           bool
	ToMoneyAccountID       *uuid.UUID
	SetProviderID          bool
	ProviderID             *uuid.UUID
	SetSiteID              bool
	SiteID                 *uuid.UUID
	SetPeriodFrom          bool
	PeriodFrom             *time.Time
	SetPeriodTo            bool
	PeriodTo               *time.Time
	SetCounterpartyPartyID bool
	CounterpartyPartyID    *uuid.UUID
	SetPersonPartyID       bool
	PersonPartyID          *uuid.UUID
	SetAllocations         bool
	Allocations            []EntryAllocation
	Extras                 map[string]any
	SetExtras              bool
	Lines                  []ExpenseLine
	SetLines               bool
}

// RestoreInput asks the store to make a expense match an earlier revision. The
// caller loads the target snapshot and builds Edit from it after the same checks
// an edit gets; the store sets the expense, version and actor on Edit.
type RestoreInput struct {
	ExpenseID       uuid.UUID
	Revision        int
	ExpectedVersion *int
	Actor           string
	Edit            ExpenseUpdate
}

// VoidExpenseInput marks a posted expense as voided (terminal) and records
// its final voided revision.
type VoidExpenseInput struct {
	ID              uuid.UUID
	ExpectedVersion *int
	Actor           string
	Reason          *string
	// FromPayslip is true only when the payslip void path voids a payroll entry.
	FromPayslip bool
}

// PaymentRecord is a validated payment the store records against one expense.
type PaymentRecord struct {
	ExpenseID        string
	SiteID           *string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        *string
	Note             *string
	ActorSubject     string
	IdempotencyKey   string
	ChequeID         *string
}

// Store is everything the expenses module does with the database: categories,
// expense reads and writes, the payment ledger, and the CSV export. SQL and
// transaction boundaries live in the Postgres implementation, never in the
// HTTP handlers.
type Store interface {
	// Categories returns active categories. If includeInactive is true,
	// returns all categories (requires the caller to check expenses.categories.manage).
	Categories(ctx context.Context, includeInactive bool) ([]ExpenseCategory, error)
	Category(ctx context.Context, id uuid.UUID) (ExpenseCategory, error)
	CategoryActive(ctx context.Context, id uuid.UUID) (bool, error)
	CategoryNames(ctx context.Context, id uuid.UUID) (nameFA, nameEN string, err error)
	InsertExpenseCategory(ctx context.Context, insert ExpenseCategoryInsert) (ExpenseCategory, error)
	UpdateExpenseCategory(ctx context.Context, update ExpenseCategoryUpdate) (ExpenseCategory, error)

	CountExpenses(ctx context.Context, filter ExpenseListFilter) (int, error)
	ListExpenses(ctx context.Context, page ExpenseListPage) ([]Expense, error)
	Expense(ctx context.Context, id string) (Expense, *string, error)
	// ExpenseByCreationKey returns the expense created under an idempotency key in
	// the caller's organization and the creation hash stored with it. found is
	// false when no expense holds the key.
	ExpenseByCreationKey(ctx context.Context, key string) (expenseID, creationHash string, found bool, err error)
	InsertExpense(ctx context.Context, insert ExpenseInsert) error
	// AdmitStorage refuses an upload of size bytes over the plan's storage limit
	// before the file is written (planlimits.Limits.Admit).
	AdmitStorage(ctx context.Context, size int64) error
	UpdateExpense(ctx context.Context, update ExpenseUpdate) error
	VoidExpense(ctx context.Context, input VoidExpenseInput) error
	ExportExpenses(ctx context.Context, query ExpenseExportQuery) (io.ReadCloser, error)

	CountEntries(ctx context.Context, filter EntryListFilter) (int, error)
	ListEntries(ctx context.Context, filter EntryListFilter) ([]Entry, error)
	Entry(ctx context.Context, id string) (Entry, error)
	InsertEntry(ctx context.Context, insert EntryInsert) error
	InsertTransfer(ctx context.Context, insert TransferInsert) error
	UpdateEntry(ctx context.Context, update EntryUpdate) error
	VoidEntry(ctx context.Context, input VoidExpenseInput) error
	ListEntryCreditAllocations(ctx context.Context, entryID uuid.UUID) ([]CreditAllocation, error)
	CreateCreditAllocation(ctx context.Context, creditEntryID, targetEntryID uuid.UUID, amountMinorUnits int64, actor string) (CreditAllocation, error)
	ReplaceEntryInstallments(ctx context.Context, entryID uuid.UUID, inputs []EntryInstallmentInput) ([]EntryInstallment, error)
	ListPartyBalances(ctx context.Context, filter PartyBalanceFilter) ([]PartyBalance, string, error)
	// CorrectReceiveAllocations replaces the refused receive allocations of one line.
	CorrectReceiveAllocations(ctx context.Context, expenseID, lineID, itemID uuid.UUID, allocs []ReceiveAllocation, actor string) error
	// Receive first (#621): the unbilled receipts list, the receipts named for a
	// link, and the links of one bill line.
	UnbilledReceipts(ctx context.Context, filter UnbilledReceiptFilter) ([]UnbilledReceipt, error)
	ReceiptsByBatch(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]UnbilledReceipt, error)
	LinkReceipts(ctx context.Context, expenseID, lineID, itemID uuid.UUID, batchIDs []uuid.UUID, actor string) ([]ReceiptLink, error)
	UnlinkReceipt(ctx context.Context, expenseID, lineID, batchID uuid.UUID, actor string) error
	ActiveReceiptLinks(ctx context.Context, expenseID, lineID uuid.UUID) ([]ReceiptLink, error)
	ListAccountMovements(ctx context.Context, accountID uuid.UUID) (openingMinor int64, movements []AccountMovement, err error)
	ListCurrentAccountMovements(ctx context.Context, partyID *uuid.UUID, sites SiteScopeFilter) (map[uuid.UUID][]CurrentAccountRawMovement, error)

	ListDrafts(ctx context.Context, filter DraftListFilter) ([]ExpenseDraft, int, error)
	Draft(ctx context.Context, id string) (ExpenseDraft, *string, error)
	// DraftOrAssetSale loads a bill draft or an asset-sale draft; Draft loads bill drafts only.
	DraftOrAssetSale(ctx context.Context, id string) (ExpenseDraft, *string, error)
	InsertDraft(ctx context.Context, insert DraftInsert) error
	UpdateDraft(ctx context.Context, update DraftUpdate) (*string, error)
	PostDraft(ctx context.Context, post DraftPost) (*string, error)
	DeleteDraft(ctx context.Context, id uuid.UUID, actor string) ([]string, error)

	CountAttachments(ctx context.Context, ownerType string, ownerID uuid.UUID) (int, error)
	GetAttachment(ctx context.Context, ownerType string, ownerID, attachmentID uuid.UUID) (Attachment, error)
	AddAttachment(ctx context.Context, insert AttachmentInsert, draftOnly bool) (Attachment, error)
	UpdateAttachment(ctx context.Context, update AttachmentUpdate, draftOnly bool) (Attachment, error)
	RemoveAttachment(ctx context.Context, ownerType string, ownerID, attachmentID uuid.UUID, actor string, draftOnly bool) (*string, error)

	// ListRevisions returns one page of a expense's history, newest first, and
	// the total number of revisions. Revision returns one revision with its
	// snapshot. RestoreRevision applies an edit built from an older revision
	// and appends a restored revision when the expense changes.
	ListRevisions(ctx context.Context, expenseID string, limit, offset int) ([]Revision, int, error)
	Revision(ctx context.Context, expenseID string, revision int) (Revision, error)
	RestoreRevision(ctx context.Context, input RestoreInput) error

	RecordPayment(ctx context.Context, payment PaymentRecord) (Payment, error)
	VoidPayment(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error)

	// Finance payments and payment allocations (#494).
	ListOpenEntriesForCounterparty(ctx context.Context, direction string, counterpartyPartyID uuid.UUID, sites SiteScopeFilter) ([]OpenEntry, error)
	EntrySiteIDs(ctx context.Context, entryIDs []uuid.UUID) (map[uuid.UUID]*uuid.UUID, error)
	FinancePaymentByIdempotencyKey(ctx context.Context, key string) (FinancePayment, bool, error)
	CreateFinancePayment(ctx context.Context, input FinancePaymentCreateInput) (FinancePayment, error)
	AllocateFinancePayment(ctx context.Context, paymentID uuid.UUID, actor string, allocations []Allocation) (FinancePayment, error)
	VoidFinancePayment(ctx context.Context, paymentID uuid.UUID, actor, reason string) (FinancePayment, error)
	CountFinancePayments(ctx context.Context, filter FinancePaymentListFilter) (int, error)
	ListFinancePayments(ctx context.Context, filter FinancePaymentListFilter) ([]FinancePayment, error)
	GetFinancePayment(ctx context.Context, paymentID uuid.UUID) (FinancePayment, error)

	// GetFieldConfig and SaveFieldConfig own the organization's optional
	// expense field allowlist and the expense-line capability (ADR-053).
	GetFieldConfig(ctx context.Context) (OrgFieldConfig, error)
	SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error)

	// Accounts and providers are organization reference lists. Every
	// method is scoped to the organization in the context.
	Accounts(ctx context.Context, filter ReferenceListFilter) ([]Account, error)
	Account(ctx context.Context, id uuid.UUID) (Account, error)
	AccountSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (AccountDetail, error)
	InsertAccount(ctx context.Context, input AccountInput) (Account, error)
	UpdateAccount(ctx context.Context, id uuid.UUID, patch AccountPatch) (Account, error)

	// Money accounts evolve accounts with typed kinds, site scoping, party
	// ownership, immutability, and before/after audit logging.
	MoneyAccounts(ctx context.Context, filter MoneyAccountListFilter) ([]MoneyAccount, error)
	CountMoneyAccounts(ctx context.Context, filter MoneyAccountListFilter) (int, error)
	MoneyAccount(ctx context.Context, id uuid.UUID) (MoneyAccount, error)
	MoneyAccountExpenseSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (MoneyAccountExpenseSummary, error)
	InsertMoneyAccount(ctx context.Context, input MoneyAccountInput) (MoneyAccount, error)
	UpdateMoneyAccount(ctx context.Context, id uuid.UUID, patch MoneyAccountPatch) (MoneyAccount, error)
	ReconcileMoneyAccount(ctx context.Context, input ReconcileMoneyAccountInput) (Reconciliation, error)
	ListReconciliations(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]Reconciliation, int, error)

	Providers(ctx context.Context, filter ReferenceListFilter) ([]Provider, error)
	Provider(ctx context.Context, id uuid.UUID) (Provider, error)
	ProviderSummary(ctx context.Context, id uuid.UUID, sites SiteScopeFilter) (ProviderDetail, error)
	InsertProvider(ctx context.Context, input ProviderInput) (Provider, error)
	UpdateProvider(ctx context.Context, id uuid.UUID, patch ProviderPatch) (Provider, error)

	// Reference units, platform rate quotes, and entry/payment valuations (#497).
	ListReferenceUnits(ctx context.Context) ([]ValuationUnit, error)
	ListRateQuotes(ctx context.Context, filter RateQuoteFilter) ([]RateQuote, int, error)
	ListEntryValuations(ctx context.Context, entryID uuid.UUID) ([]ValuationHistoryItem, error)
	OverrideEntryValuation(ctx context.Context, input OverrideValuationInput) (Valuation, error)

	// Payment cheque register and append-only event lifecycle (M4 slice 1, #602).
	CreateCheque(ctx context.Context, input ChequeCreateInput) (Cheque, error)
	GetCheque(ctx context.Context, id uuid.UUID) (Cheque, error)
	CountCheques(ctx context.Context, filter ChequeListFilter) (int, error)
	ListCheques(ctx context.Context, filter ChequeListFilter) ([]Cheque, error)
	TransitionCheque(ctx context.Context, input ChequeTransitionInput) (Cheque, error)
	ReverseBounceCheque(ctx context.Context, input ChequeReverseBounceInput) (Cheque, error)
	UpdateChequeFollowUp(ctx context.Context, input ChequeFollowUpInput) (Cheque, error)
	UpdateChequeDraft(ctx context.Context, input ChequeDraftUpdateInput) (Cheque, error)
	ListChequeEvents(ctx context.Context, chequeID uuid.UUID) ([]ChequeEvent, error)
	ListIssuedDeliveredChequesForAccounts(ctx context.Context, accountIDs []uuid.UUID) (map[uuid.UUID][]DueChequeExposure, error)
	ListChequesForCalendar(ctx context.Context, filter ChequeCalendarFilter) (ChequeCalendarData, error)
	ListChequeReminderCandidates(ctx context.Context, filter ChequeRemindersFilter) (ChequeRemindersData, error)

	// Cheque books and drafted leaves (M4 slice 2, #603).
	CreateChequeBook(ctx context.Context, input ChequeBookCreateInput) (ChequeBook, error)
	GetChequeBook(ctx context.Context, id uuid.UUID) (ChequeBook, error)
	CountChequeBooks(ctx context.Context, filter ChequeBookListFilter) (int, error)
	ListChequeBooks(ctx context.Context, filter ChequeBookListFilter) ([]ChequeBook, error)
	TransitionChequeBookStatus(ctx context.Context, input ChequeBookTransitionInput) (ChequeBook, error)

	// Guarantee cheque register and append-only event lifecycle (M4 slice 5, #606).
	CreateGuarantee(ctx context.Context, input GuaranteeCreateInput) (Guarantee, error)
	GetGuarantee(ctx context.Context, id uuid.UUID) (Guarantee, error)
	CountGuarantees(ctx context.Context, filter GuaranteeListFilter) (int, error)
	ListGuarantees(ctx context.Context, filter GuaranteeListFilter) ([]Guarantee, error)
	TransitionGuarantee(ctx context.Context, input GuaranteeTransitionInput) (Guarantee, error)
}

// ErrExpenseCategoryNotFound reports a category that does not exist in the org.
// ErrExpenseCategoryConflict reports a duplicate slug within the org.
// ErrAccountNotFound and ErrProviderNotFound report a reference row that
// does not exist in the caller's organization. The HTTP layer maps both to 404.
var (
	ErrExpenseCategoryNotFound            = errors.New("expense category not found")
	ErrExpenseCategoryUnavailable         = errors.New("expense category is inactive")
	ErrExpenseCategoryConflict            = errors.New("expense category with this name already exists")
	ErrExpenseCategoryInvalidNature       = errors.New("invalid category nature")
	ErrExpenseCategoryNatureLocked        = errors.New("category nature is locked once referenced by an entry")
	ErrExpenseCategoryInvalidParent       = errors.New("invalid category parent")
	ErrExpenseCategoryMaxDepth            = errors.New("category depth cannot exceed 3 levels")
	ErrExpenseCategoryInvalidStandardCode = errors.New("unknown standard category code")
	ErrExpenseCategoryInvalidFieldToggles = errors.New("invalid category field toggles")
	ErrAccountNotFound                    = errors.New("account not found")
	ErrMoneyAccountNotFound               = errors.New("money account not found")
	ErrMoneyAccountInvalidKind            = errors.New("invalid money account kind")
	ErrMoneyAccountInvalidCurrency        = errors.New("invalid money account currency")
	ErrMoneyAccountKindLocked             = errors.New("money account kind is locked once referenced")
	ErrMoneyAccountCurrencyLocked         = errors.New("money account currency is locked once referenced")
	ErrMoneyAccountSiteRequired           = errors.New("site_id is required for this money account kind")
	ErrMoneyAccountHolderPartyRequired    = errors.New("holder_party_id is required for this money account kind")
	ErrMoneyAccountTipBoxInvalid          = errors.New("is_tip_box is only valid for cash_box accounts")
	ErrMoneyAccountTipBoxExists           = errors.New("an active tip box already exists for this site")
	ErrReconciliationTipBoxForbidden      = errors.New("tip-box accounts are reconciled only through day close")
	ErrReconciliationReasonRequired       = errors.New("reason is required when counted balance differs from system balance")
	ErrReconciliationReasonTooLong        = errors.New("reason must be at most 1000 characters")
	ErrProviderNotFound                   = errors.New("provider not found")
	// ErrProviderNameTaken reports a create, rename or reactivation that would
	// leave two active providers with the same normalised name in one
	// organization. The HTTP layer maps it to 409.
	ErrProviderNameTaken = errors.New("an active provider with this name already exists")
	// ErrExpenseVersionConflict reports an edit or restore that started from a
	// version the expense no longer has. The HTTP layer maps it to 409.
	ErrExpenseVersionConflict = errors.New("expense was changed since it was loaded")
	// ErrExpenseVoided reports an edit, restore, payment, or void attempted on
	// an expense whose terminal status is void. The HTTP layer maps it to 409.
	ErrExpenseVoided = errors.New("voided expense cannot be edited, restored, or modified")
	// ErrExpenseHasActivePayments reports an attempt to void an expense that
	// still has non-voided payments. The HTTP layer maps it to 409.
	ErrExpenseHasActivePayments = errors.New("expense has active payments; void them first")
	// ErrExpenseReceiveLinked reports a line replacement on a bill whose lines carry
	// receive allocations. The allocations are inventory facts; they change through
	// the receive allocation route. The HTTP layer maps it to 409.
	ErrExpenseReceiveLinked = errors.New("bill lines carry receive allocations; correct them through the receive allocation route")
	// ErrReceiveNotCorrectable reports a correction of a line whose allocations are
	// pending or recorded. Only refused allocations can be corrected.
	ErrReceiveNotCorrectable = errors.New("only refused receive allocations can be corrected")
	// ErrPeriodClosed reports a write against a closed fiscal period. The HTTP
	// layer maps it to 403 period_closed.
	ErrPeriodClosed = errors.New("fiscal period is closed")
	// ErrRevisionNotFound reports a revision number the expense does not have.
	ErrRevisionNotFound = errors.New("expense revision not found")
	// ErrAttachmentNotFound reports an attachment missing or soft-removed on the owner.
	ErrAttachmentNotFound = errors.New("attachment not found")
	// ErrAttachmentLimitReached reports an owner that already holds 20 active attachments.
	ErrAttachmentLimitReached = errors.New("attachment limit reached (maximum 20 per record)")
	// ErrAttachmentChecksumMismatch reports a client-supplied sha256 that differs from the file bytes.
	ErrAttachmentChecksumMismatch = errors.New("attachment sha256 checksum mismatch")
	// errExpenseCreationKeyTaken reports that a concurrent create committed the
	// same creation key first. The application looks that expense up.
	errExpenseCreationKeyTaken = errors.New("expense creation key is already used")
)

// Account is one organization account, a person's bank account, as the API
// returns it. An account belongs to exactly one holder: HolderSubject is set
// only when that holder has a system account.
type Account struct {
	ID            string    `json:"id"`
	HolderName    string    `json:"holder_name"`
	HolderSubject *string   `json:"holder_subject"`
	BankName      string    `json:"bank_name"`
	AccountRef    *string   `json:"account_ref"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Provider is one organization provider as the API returns it.
type Provider struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Phone       *string   `json:"phone"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ExpenseSummary is the expense total of one account or provider: every
// expense of the organization that names it, in every status. Amounts use the
// formats of the expense read model. Remaining is the total minus the paid
// amount, never below zero for each expense.
type ExpenseSummary struct {
	ExpenseCount           int    `json:"expense_count"`
	TotalEnteredAmount     string `json:"total_entered_amount"`
	TotalMinorUnits        string `json:"total_minor_units"`
	PaidEnteredAmount      string `json:"paid_entered_amount"`
	PaidMinorUnits         string `json:"paid_minor_units"`
	RemainingEnteredAmount string `json:"remaining_entered_amount"`
	RemainingMinorUnits    string `json:"remaining_minor_units"`
	UnpaidCount            int    `json:"unpaid_count"`
}

// AccountDetail is one account with its expense summary.
type AccountDetail struct {
	Account
	Summary ExpenseSummary `json:"summary"`
}

// ProviderDetail is one provider with its expense summary.
type ProviderDetail struct {
	Provider
	Summary ExpenseSummary `json:"summary"`
}

// ReferenceListFilter is the query shared by the account and provider
// lists. Search is the raw term; the store escapes and normalises it.
type ReferenceListFilter struct {
	IncludeInactive bool
	Search          string
}

// AccountInput creates an account. A nil or empty optional field is
// stored as NULL.
type AccountInput struct {
	HolderName    string
	HolderSubject *string
	BankName      string
	AccountRef    *string
	ActorSubject  string
}

// AccountPatch changes the fields that are set. A nil field keeps its
// stored value; an empty optional string clears it.
type AccountPatch struct {
	HolderName    *string
	HolderSubject *string
	BankName      *string
	AccountRef    *string
	IsActive      *bool
	ActorSubject  string
}

// MoneyAccountKind is the closed set of typed money account kinds (Money §7-8).
type MoneyAccountKind string

const (
	KindCashBox     MoneyAccountKind = "cash_box"
	KindPettyCash   MoneyAccountKind = "petty_cash"
	KindBankAccount MoneyAccountKind = "bank_account"
	KindBankCard    MoneyAccountKind = "bank_card"
	KindPOSTerminal MoneyAccountKind = "pos_terminal"
	KindMarketplace MoneyAccountKind = "marketplace"
	KindPersonal    MoneyAccountKind = "personal"
)

// MoneyAccountExpenseSummary summarizes posted out entries and their unpaid
// remainder for a typed money account within the caller's site scope.
type MoneyAccountExpenseSummary struct {
	TotalMinorUnits  int64 `json:"total_minor_units"`
	UnpaidMinorUnits int64 `json:"unpaid_minor_units"`
	OpenCount        int   `json:"open_count"`
}

// MoneyAccount is a typed finance money account with site scoping, holder party
// ownership, reconciliation metadata, and derived-balance readiness.
type MoneyAccount struct {
	ID                               string                      `json:"id"`
	Kind                             MoneyAccountKind            `json:"kind"`
	Label                            string                      `json:"label"`
	Notes                            *string                     `json:"notes"`
	SiteID                           *string                     `json:"site_id"`
	SiteName                         *string                     `json:"site_name"`
	HolderPartyID                    *string                     `json:"holder_party_id"`
	HolderPartyName                  *string                     `json:"holder_party_name"`
	Currency                         string                      `json:"currency"`
	BankCode                         *string                     `json:"bank_code"`
	BankName                         *string                     `json:"bank_name"`
	AccountNumber                    *string                     `json:"account_number"`
	IBAN                             *string                     `json:"iban"`
	CardNumber                       *string                     `json:"card_number"`
	IsTipBox                         bool                        `json:"is_tip_box"`
	IsPettyCash                      bool                        `json:"is_petty_cash"`
	LastReconciledAt                 *time.Time                  `json:"last_reconciled_at"`
	LastReconciledDiffMinor          *int64                      `json:"last_reconciled_diff_minor"`
	BalanceMinorUnits                int64                       `json:"balance_minor_units"`
	BalanceAfterDueChequesMinorUnits int64                       `json:"balance_after_due_cheques_minor_units"`
	ExpenseSummary                   *MoneyAccountExpenseSummary `json:"expense_summary,omitempty"`
	IsActive                         bool                        `json:"is_active"`
	CreatedAt                        time.Time                   `json:"created_at"`
	UpdatedAt                        time.Time                   `json:"updated_at"`
	AllowedActions                   []string                    `json:"allowed_actions"`
}

// DefaultStaleReconciledDays is the default threshold (decisions item 17) for
// surfacing unreconciled non-tip-box money accounts in the needs-attention strip.
const DefaultStaleReconciledDays = 7

// MoneyAccountListFilter narrows money accounts by site scope, kind, tip box,
// active flag, unreconciled staleness, sort order, and normalized search text.
type MoneyAccountListFilter struct {
	IncludeInactive   bool
	Search            string
	Kind              *MoneyAccountKind
	SiteID            *uuid.UUID
	IsTipBox          *bool
	IsPettyCash       *bool
	NotReconciledDays *int
	AsOf              *time.Time
	Sort              string
	SiteScope         SiteScopeFilter
}

// Reconciliation represents a counted-balance check against a money account.
type Reconciliation struct {
	ID                        string    `json:"id"`
	MoneyAccountID            string    `json:"money_account_id"`
	CountedBalanceMinor       int64     `json:"counted_balance_minor"`
	SystemBalanceMinor        int64     `json:"system_balance_minor"`
	DifferenceMinor           int64     `json:"difference_minor"`
	Reason                    *string   `json:"reason,omitempty"`
	ReconciledAt              time.Time `json:"reconciled_at"`
	ReconciledBySubject       string    `json:"reconciled_by_subject"`
	ReconciledByName          string    `json:"reconciled_by_name"`
	ResultingEntryID          *string   `json:"resulting_entry_id,omitempty"`
	DiscrepancyID             *string   `json:"discrepancy_id,omitempty"`
	DiscrepancyStatus         *string   `json:"discrepancy_status,omitempty"`
	DiscrepancyResolutionKind *string   `json:"discrepancy_resolution_kind,omitempty"`
	CreatedAt                 time.Time `json:"created_at"`
}

// ReconcileMoneyAccountInput records a counted balance on a money account.
type ReconcileMoneyAccountInput struct {
	ID                  *uuid.UUID
	EntryID             *uuid.UUID
	ReconciledAt        *time.Time
	MoneyAccountID      uuid.UUID
	CountedBalanceMinor int64
	Reason              *string
	ActorSubject        string
}

// MoneyAccountInput creates a typed money account.
type MoneyAccountInput struct {
	ID            *uuid.UUID
	Kind          MoneyAccountKind
	Label         string
	Notes         *string
	SiteID        *uuid.UUID
	HolderPartyID *uuid.UUID
	Currency      string
	BankCode      *string
	BankName      *string
	AccountNumber *string
	IBAN          *string
	CardNumber    *string
	IsTipBox      bool
	IsPettyCash   bool
	ActorSubject  string
}

// MoneyAccountPatch updates a money account. Set* flags distinguish leaving
// nullable UUIDs untouched from clearing them to NULL.
type MoneyAccountPatch struct {
	Kind             *MoneyAccountKind
	Label            *string
	Notes            *string
	SetSiteID        bool
	SiteID           *uuid.UUID
	SetHolderPartyID bool
	HolderPartyID    *uuid.UUID
	Currency         *string
	BankCode         *string
	BankName         *string
	AccountNumber    *string
	IBAN             *string
	CardNumber       *string
	IsTipBox         *bool
	IsPettyCash      *bool
	IsActive         *bool
	ActorSubject     string
}

// AccountMovementKind classifies one posted movement affecting a money account.
type AccountMovementKind string

const (
	MovementOpening          AccountMovementKind = "opening"
	MovementIn               AccountMovementKind = "in"
	MovementOut              AccountMovementKind = "out"
	MovementIncomingTransfer AccountMovementKind = "incoming_transfer"
	MovementOutgoingTransfer AccountMovementKind = "outgoing_transfer"
	MovementAdjustment       AccountMovementKind = "adjustment"
	MovementActivePayment    AccountMovementKind = "active_payment"
)

// AccountMovement represents a single movement record supplied by entries (#493)
// or payments (#494) for dynamic balance derivation.
type AccountMovement struct {
	ID                uuid.UUID
	Kind              AccountMovementKind
	AmountMinor       int64
	OccurredAt        time.Time
	EntryID           *uuid.UUID
	PaymentID         *uuid.UUID
	SiteID            *uuid.UUID
	FromAccountSiteID *uuid.UUID
	ToAccountSiteID   *uuid.UUID
	Title             *string
	IsDraft           bool
	IsVoid            bool
	UnclearedCheque   bool
}

// ProviderInput creates a provider. A nil or empty optional field is stored as
// NULL; IsActive defaults to true when the caller leaves it nil.
type ProviderInput struct {
	Name         string
	Description  *string
	Phone        *string
	IsActive     *bool
	ActorSubject string
}

// ProviderPatch changes the fields that are set, with the same rules as
// AccountPatch.
type ProviderPatch struct {
	Name         *string
	Description  *string
	Phone        *string
	IsActive     *bool
	ActorSubject string
}

// EntryPayment represents one payment allocated to an entry on GET /api/v1/entries/:id.
type EntryPayment struct {
	ID                     string       `json:"id"`
	MoneyAccountID         *string      `json:"money_account_id"`
	MoneyAccountLabel      *string      `json:"money_account_label,omitempty"`
	ChequeID               *string      `json:"cheque_id"`
	Direction              string       `json:"direction"`
	AllocatedMinorUnits    string       `json:"allocated_minor_units"`
	PaymentTotalMinorUnits string       `json:"payment_total_minor_units"`
	EnteredAmount          string       `json:"entered_amount"`
	PaidAt                 time.Time    `json:"paid_at"`
	RecordedAt             time.Time    `json:"recorded_at"`
	Method                 string       `json:"method"`
	Reference              *string      `json:"reference,omitempty"`
	Note                   *string      `json:"note,omitempty"`
	RecordedBySubject      string       `json:"recorded_by_subject"`
	RecordedByName         string       `json:"recorded_by_name"`
	VoidedAt               *time.Time   `json:"voided_at,omitempty"`
	VoidedBySubject        *string      `json:"voided_by_subject,omitempty"`
	VoidReason             *string      `json:"void_reason,omitempty"`
	Attachments            []Attachment `json:"attachments,omitzero"`
	Valuations             []Valuation  `json:"valuations"`
	AllowedActions         []string     `json:"allowed_actions"`

	siteID *string
}

// ImmediateEntryPaymentInput captures an atomic immediate payment created alongside an entry.
type ImmediateEntryPaymentInput struct {
	ID               uuid.UUID
	MoneyAccountID   uuid.UUID
	ChequeID         *uuid.UUID
	SiteID           *uuid.UUID
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        *string
	Note             *string
	IdempotencyKey   string
	RequestHash      string
	ActorSubject     string
}

// PaymentAllocationDetail is one entry allocation shown on a finance payment resource.
//
// A row the caller cannot read (Restricted) omits every entry detail: entry_type,
// entry_title, category_id, category_name_fa, category_name_en and
// entry_total_minor_units. The row keeps its id, entry_id, amount and created_at.
type PaymentAllocationDetail struct {
	ID                   string    `json:"id"`
	EntryID              string    `json:"entry_id"`
	EntryType            string    `json:"entry_type,omitempty"`
	EntryTitle           *string   `json:"entry_title,omitempty"`
	CategoryID           *string   `json:"category_id,omitempty"`
	CategoryNameFA       *string   `json:"category_name_fa,omitempty"`
	CategoryNameEN       *string   `json:"category_name_en,omitempty"`
	EntryTotalMinorUnits string    `json:"entry_total_minor_units,omitempty"`
	AmountMinorUnits     string    `json:"amount_minor_units"`
	CreatedAt            time.Time `json:"created_at"`
	Restricted           bool      `json:"restricted"`

	entrySiteLoaded   bool
	entrySiteID       *string
	entryOwnerSubject string
}

// FinancePayment is a first-class payment ledger record with allocations and derived totals.
type FinancePayment struct {
	ID                    string                    `json:"id"`
	Direction             string                    `json:"direction"`
	MoneyAccountID        *string                   `json:"money_account_id"`
	MoneyAccountLabel     *string                   `json:"money_account_label,omitempty"`
	ChequeID              *string                   `json:"cheque_id"`
	SiteID                *string                   `json:"site_id"`
	CounterpartyPartyID   *string                   `json:"counterparty_party_id"`
	CounterpartyName      *string                   `json:"counterparty_name,omitempty"`
	PaymentDetailID       *string                   `json:"payment_detail_id,omitempty"`
	EnteredAmount         string                    `json:"entered_amount"`
	AmountMinorUnits      string                    `json:"amount_minor_units"`
	AllocatedMinorUnits   string                    `json:"allocated_minor_units"`
	UnallocatedMinorUnits string                    `json:"unallocated_minor_units"`
	PaidAt                time.Time                 `json:"paid_at"`
	RecordedAt            time.Time                 `json:"recorded_at"`
	Method                string                    `json:"method"`
	Reference             *string                   `json:"reference,omitempty"`
	Note                  *string                   `json:"note,omitempty"`
	RecordedBySubject     string                    `json:"recorded_by_subject"`
	RecordedByName        string                    `json:"recorded_by_name"`
	VoidedAt              *time.Time                `json:"voided_at,omitempty"`
	VoidedBySubject       *string                   `json:"voided_by_subject,omitempty"`
	VoidReason            *string                   `json:"void_reason,omitempty"`
	Allocations           []PaymentAllocationDetail `json:"allocations"`
	Attachments           []Attachment              `json:"attachments,omitzero"`
	Valuations            []Valuation               `json:"valuations"`
	AllowedActions        []string                  `json:"allowed_actions"`
	RequestHash           string                    `json:"-"`
	// PayrollSourced is true when an allocation settles an entry People posted.
	PayrollSourced bool `json:"-"`
}

// FinancePaymentCreateInput captures validated input for recording a finance payment.
type FinancePaymentCreateInput struct {
	ID                  uuid.UUID
	Direction           string
	MoneyAccountID      *uuid.UUID
	ChequeID            *uuid.UUID
	SiteID              *uuid.UUID
	CounterpartyPartyID *uuid.UUID
	PaymentDetailID     *uuid.UUID
	EnteredAmount       string
	AmountMinorUnits    string
	PaidAt              time.Time
	Method              string
	Reference           *string
	Note                *string
	IdempotencyKey      string
	RequestHash         string
	ActorSubject        string
	Allocations         []Allocation
}

// FinancePaymentListFilter narrows finance payments for GET /api/v1/payments.
type FinancePaymentListFilter struct {
	Direction           *string
	CounterpartyPartyID *uuid.UUID
	MoneyAccountID      *uuid.UUID
	EntryID             *uuid.UUID
	Method              *string
	From                *time.Time
	To                  *time.Time
	UnallocatedOnly     bool
	IncludeVoided       bool
	// ExcludePayroll keeps payments that settle a payroll entry out of the result.
	ExcludePayroll bool
	SiteScope      SiteScopeFilter
	PageSize       int
	Offset         int
}
