package expenses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const defaultMaxUpload = 10 << 20

type Handler struct {
	Store           Store
	Storage         storage.ObjectStore
	ObjectLifecycle ObjectLifecycle
	Items           ItemPort
	Receive         ReceivePort
	// Assets is the read-only assets port for asset lines (manovaspace/falak#624).
	Assets  AssetPort
	Sites   SiteReader
	Parties PartyReader
	// Describer resolves cross-module receipt summaries for the link routes (ADR-082).
	Describer refs.Describer
	MaxUpload int64
	Auth      identity.Authenticator
}

type Expense struct {
	ID string `json:"id"`
	// Version is the revision number of the expense's latest revision. An edit
	// sends it back as expected_version so a stale edit is refused (409).
	Version          int     `json:"version"`
	RecordStatus     string  `json:"record_status"`
	Title            *string `json:"title,omitempty"`
	CategoryID       string  `json:"category_id"`
	CategoryNameFA   string  `json:"category_name_fa"`
	CategoryNameEN   string  `json:"category_name_en"`
	CurrencyCode     string  `json:"currency_code"`
	CurrencyLabel    string  `json:"currency_label"`
	Denomination     string  `json:"denomination"`
	EnteredAmount    string  `json:"entered_amount"`
	AmountMinorUnits string  `json:"amount_minor_units"`
	DueOn            *string `json:"due_on"`
	// AccountID, ProviderID and SiteID are null when the expense names none.
	// Account and provider names are resolved in the same query as the row.
	AccountID    *string `json:"account_id"`
	AccountName  *string `json:"account_name"`
	ProviderID   *string `json:"provider_id"`
	ProviderName *string `json:"provider_name"`
	SiteID       *string `json:"site_id"`

	// Derived from the payment ledger on every read; never stored on expenses.
	PaidEnteredAmount      string    `json:"paid_entered_amount"`
	PaidMinorUnits         string    `json:"paid_minor_units"`
	RemainingEnteredAmount string    `json:"remaining_entered_amount"`
	RemainingMinorUnits    string    `json:"remaining_minor_units"`
	Status                 string    `json:"status"`
	IsOverdue              bool      `json:"is_overdue"`
	Payments               []Payment `json:"payments,omitempty"`

	// PayableReductionMinorUnits is the part of the total that the received shortfall
	// removes from what is owed (#674). It is stored on the expense and never shown alone.
	PayableReductionMinorUnits string `json:"-"`

	Quantity                 *string        `json:"quantity,omitempty"`
	QuantityUnit             *string        `json:"quantity_unit,omitempty"`
	Notes                    *string        `json:"notes,omitempty"`
	Extras                   map[string]any `json:"extras,omitempty"`
	Lines                    []ExpenseLine  `json:"lines,omitempty"`
	PurchaseAt               time.Time      `json:"purchase_at"`
	UploaderSubject          string         `json:"uploader_subject"`
	UploaderName             string         `json:"uploader_name"`
	OriginalFilename         *string        `json:"original_filename"`
	MediaType                *string        `json:"media_type"`
	FileSize                 *int64         `json:"file_size"`
	Attachments              []Attachment   `json:"attachments,omitzero"`
	AttachmentCount          int            `json:"attachment_count"`
	HasReceipt               bool           `json:"has_receipt"`
	Valuations               []Valuation    `json:"valuations"`
	CreatedAt                time.Time      `json:"created_at"`
	VoidedAt                 *time.Time     `json:"voided_at,omitempty"`
	VoidedBySubject          *string        `json:"voided_by_subject,omitempty"`
	VoidReason               *string        `json:"void_reason,omitempty"`
	AllowedActions           []string       `json:"allowed_actions"`
	sourceModule             string
	hasEntryLevelAllocations bool
}

// ExpenseLine is one relational line item on an entry or expense. The table
// exists for every organization; the capability flag only changes whether writes
// accept lines (ADR-053).
type ExpenseLine struct {
	ID           string            `json:"id"`
	ExpenseID    string            `json:"expense_id,omitempty"`
	ItemID       *string           `json:"item_id,omitempty"`
	CategoryID   *string           `json:"category_id,omitempty"`
	SiteID       *string           `json:"site_id,omitempty"`
	Description  string            `json:"description"`
	Quantity     float64           `json:"quantity"`
	SupplierUnit *string           `json:"supplier_unit,omitempty"`
	UnitPrice    float64           `json:"unit_price"`
	TotalPrice   float64           `json:"total_price"`
	Extras       map[string]any    `json:"extras,omitempty"`
	Allocations  []EntryAllocation `json:"allocations,omitempty"`
	// ReceiveAllocations put quantities of this line into locations when the goods
	// arrive (bill-first purchase, ADR-082). Status fields are read-only.
	ReceiveAllocations []ReceiveAllocation `json:"receive_allocations,omitempty"`
	// RegisterAsAsset asks for draft assets from this line (manovaspace/falak#624).
	// nil means the server decides from the category nature; the stored value is
	// always set on responses. AssetSplit is per_unit or group, and AssetID names an
	// existing asset that this line repairs or improves.
	RegisterAsAsset *bool   `json:"register_as_asset,omitempty"`
	AssetSplit      string  `json:"asset_split,omitempty"`
	AssetID         *string `json:"asset_id,omitempty"`
}

func (h Handler) RegisterRoutes(api fiber.Router) {
	read := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	listRead := h.Auth.MiddlewareAnyScopedAcrossSites(expenseQuerySiteScopes, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	write := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
	unbilledRead := h.Auth.MiddlewareAnyScopedAcrossSites(expenseQuerySiteScopes, identity.PermFinanceEntriesRead)
	voidEntry := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesVoid)
	transferWrite := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceTransfersRecord)
	wizardWrite := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn, identity.PermFinanceTransfersRecord)
	wizardRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn, identity.PermFinanceTransfersRecord)
	exportCSV := h.Auth.MiddlewareAnyScopedAcrossSites(expenseQuerySiteScopes, identity.PermFinanceEntriesExport)
	pay := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinancePaymentsRecord)
	voidPay := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinancePaymentsVoid)
	paymentsRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead)
	historyRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceHistoryRead)
	historyRestore := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceHistoryRestore)
	overrideRate := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceRatesOverride)

	// Reference units feed the report unit switch, so reports.read may read them too.
	referenceUnitsRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn, identity.PermReportsRead)
	api.Get("/reference-units", referenceUnitsRead, h.listReferenceUnits)
	api.Get("/rate-quotes", read, h.listRateQuotes)

	api.Get("/entries", listRead, h.listEntries)
	api.Post("/entries", write, h.createEntry)
	api.Post("/entries/:id/attachments", wizardWrite, h.addEntryAttachment)
	api.Post("/entries/:id/attachments/upload-url", wizardWrite, h.presignEntryAttachment)
	api.Post("/entries/:id/attachments/complete", wizardWrite, h.completeEntryAttachment)
	api.Patch("/entries/:id/attachments/:attachmentId", wizardWrite, h.updateEntryAttachment)
	api.Delete("/entries/:id/attachments/:attachmentId", wizardWrite, h.deleteEntryAttachment)
	api.Get("/entries/:id/attachments/:attachmentId/file", wizardRead, h.downloadEntryAttachment)
	api.Get("/entries/:id/valuations", read, h.listEntryValuations)
	api.Put("/entries/:id/lines/:lineId/receive-allocations", write, h.correctReceiveAllocations)
	api.Get("/entries/:id/lines/:lineId/receipt-links", read, h.listReceiptLinks)
	api.Post("/entries/:id/lines/:lineId/receipt-links", write, h.linkReceipts)
	api.Delete("/entries/:id/lines/:lineId/receipt-links/:batchId", write, h.unlinkReceipt)
	api.Get("/unbilled-receipts", unbilledRead, h.listUnbilledReceipts)
	api.Put("/entries/:id/valuations/:unit", overrideRate, h.overrideEntryValuation)
	api.Get("/entries/:id/revisions", historyRead, h.listEntryRevisions)
	api.Get("/entries/:id/revisions/:revision", historyRead, h.getEntryRevision)
	api.Post("/entries/:id/revisions/:revision/restore", historyRestore, h.restoreEntryRevision)
	creditAllocWrite := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinancePaymentsRecord, identity.PermFinanceEntriesWrite)
	api.Get("/entries/:id/credit-allocations", read, h.listEntryCreditAllocations)
	api.Post("/entries/:id/credit-allocations", creditAllocWrite, h.createEntryCreditAllocation)
	api.Put("/entries/:id/installments", write, h.putEntryInstallments)
	api.Get("/entries/:id", read, h.getEntry)
	api.Put("/entries/:id", write, h.updateEntry)
	api.Patch("/entries/:id", write, h.updateEntry)
	api.Post("/entries/:id/void", voidEntry, h.voidEntry)
	api.Post("/transfers", transferWrite, h.createTransfer)

	api.Post("/payments/spread", pay, h.spreadFinancePayment)
	api.Get("/payments", paymentsRead, h.listFinancePayments)
	api.Post("/payments", pay, h.recordFinancePayment)
	api.Get("/payments/:id", paymentsRead, h.getFinancePayment)
	api.Post("/payments/:id/allocations", pay, h.allocateFinancePayment)
	api.Post("/payments/:id/void", voidPay, h.voidFinancePayment)
	api.Post("/payments/:id/attachments", pay, h.addPaymentAttachment)
	api.Post("/payments/:id/attachments/upload-url", pay, h.presignPaymentAttachment)
	api.Post("/payments/:id/attachments/complete", pay, h.completePaymentAttachment)
	api.Patch("/payments/:id/attachments/:attachmentId", pay, h.updatePaymentAttachment)
	api.Delete("/payments/:id/attachments/:attachmentId", pay, h.deletePaymentAttachment)
	api.Get("/payments/:id/attachments/:attachmentId/file", paymentsRead, h.downloadPaymentAttachment)

	categoriesRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceCategoriesRead, identity.PermFinanceCategoriesManage)
	api.Get("/expense-categories", categoriesRead, h.categories)
	api.Get("/expense-categories/:id", categoriesRead, h.getCategory)
	api.Post("/expense-categories", h.Auth.Middleware(identity.PermFinanceCategoriesManage), h.createCategory)
	api.Patch("/expense-categories/:id", h.Auth.Middleware(identity.PermFinanceCategoriesManage), h.updateCategory)
	api.Post("/expenses", write, h.create)
	api.Get("/expenses", listRead, h.list)
	// Field configuration and drafts precede the expense-by-id routes so
	// "field-config" and "drafts" are never read as an expense id.
	api.Get("/expenses/field-config", read, h.getFieldConfig)
	api.Put("/expenses/field-config", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.saveFieldConfig)
	api.Get("/expenses/export.csv", exportCSV, h.exportCSV)
	api.Get("/expenses/party-balances", listRead, h.listPartyBalances)
	api.Get("/expenses/spend-by-party", read, h.spendByParty)
	api.Post("/expenses/drafts", wizardWrite, h.createDraft)
	api.Get("/expenses/drafts", wizardRead, h.listDrafts)
	api.Post("/expenses/drafts/:id/attachments", wizardWrite, h.addDraftAttachment)
	api.Post("/expenses/drafts/:id/attachments/upload-url", wizardWrite, h.presignDraftAttachment)
	api.Post("/expenses/drafts/:id/attachments/complete", wizardWrite, h.completeDraftAttachment)
	api.Patch("/expenses/drafts/:id/attachments/:attachmentId", wizardWrite, h.updateDraftAttachment)
	api.Delete("/expenses/drafts/:id/attachments/:attachmentId", wizardWrite, h.deleteDraftAttachment)
	api.Get("/expenses/drafts/:id/attachments/:attachmentId/file", wizardRead, h.downloadDraftAttachment)
	api.Get("/expenses/drafts/:id/file", wizardRead, h.downloadDraftFile)
	api.Get("/expenses/drafts/:id", wizardRead, h.getDraft)
	api.Put("/expenses/drafts/:id", wizardWrite, h.updateDraft)
	api.Post("/expenses/drafts/:id/post", wizardWrite, h.postDraft)
	api.Delete("/expenses/drafts/:id", wizardWrite, h.deleteDraft)
	// Payment routes precede the expense-by-id routes so "payments" is never
	// read as an expense id.
	api.Post("/expenses/:id/payments", pay, h.recordPayment)
	api.Post("/expenses/:id/payments/:paymentId/void", voidPay, h.voidPayment)
	// Revision routes precede the expense-by-id routes for the same reason.
	api.Get("/expenses/:id/revisions", historyRead, h.listRevisions)
	api.Get("/expenses/:id/revisions/:revision", historyRead, h.getRevision)
	api.Post("/expenses/:id/revisions/:revision/restore", historyRestore, h.restoreRevision)
	api.Post("/expenses/:id/void", voidEntry, h.voidExpense)
	api.Get("/expenses/:id/file", read, h.download)
	api.Get("/expenses/:id", read, h.get)
	api.Put("/expenses/:id", write, h.update)
	// Accounts and providers are reference lists for expenses (00043, renamed in 00051).
	api.Get("/accounts", read, h.listAccounts)
	api.Post("/accounts", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.createAccount)
	api.Get("/accounts/:id", read, h.getAccount)
	api.Patch("/accounts/:id", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.updateAccount)

	// Typed money accounts with site scoping and finance.accounts.* permissions.
	moneyAccountsRead := h.Auth.MiddlewareAnyScopedAcrossSites(moneyAccountQuerySiteScopes, identity.PermFinanceAccountsRead)
	moneyAccountReadOne := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceAccountsRead)
	moneyAccountManage := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceAccountsManage)
	moneyAccountReconcile := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceAccountsReconcile)
	api.Get("/money-accounts", moneyAccountsRead, h.listMoneyAccounts)
	api.Post("/money-accounts", moneyAccountManage, h.createMoneyAccount)
	api.Get("/money-accounts/:id", moneyAccountReadOne, h.getMoneyAccount)
	api.Patch("/money-accounts/:id", moneyAccountManage, h.updateMoneyAccount)
	api.Post("/money-accounts/:id/reconciliations", moneyAccountReconcile, h.createReconciliation)
	api.Get("/money-accounts/:id/reconciliations", moneyAccountReadOne, h.listReconciliations)
	api.Post("/finance/money-accounts/:id/reconciliations", moneyAccountReconcile, h.createReconciliation)
	api.Get("/finance/money-accounts/:id/reconciliations", moneyAccountReadOne, h.listReconciliations)

	// Derived current accounts («حساب جاری») per person/party.
	currentAccountsRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceEntriesRead)
	api.Get("/current-accounts", currentAccountsRead, h.listCurrentAccounts)
	api.Get("/current-accounts/:partyId", currentAccountsRead, h.getCurrentAccount)

	// Payment cheque register and lifecycle events (M4 slice 1, #602; slice 4, #605).
	chequesRead := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceChequesRead)
	chequesWrite := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceChequesWrite)
	chequesSettle := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceChequesSettle)
	chequesAttachmentWrite := h.Auth.MiddlewareAnyScopedAcrossSites(nil,
		identity.PermFinanceChequesWrite,
		identity.PermFinanceChequesSettle,
	)
	chequesTransition := h.Auth.MiddlewareAnyScopedAcrossSites(nil,
		identity.PermFinanceChequesWrite,
		identity.PermFinanceChequesSettle,
		identity.PermFinanceChequesCancel,
	)
	api.Post("/cheques", chequesWrite, h.createCheque)
	api.Get("/cheques", chequesRead, h.listCheques)
	chequesCalendarRead := h.Auth.MiddlewareAnyScopedAcrossSites(expenseQuerySiteScopes, identity.PermFinanceChequesRead)
	api.Get("/cheques/calendar", chequesCalendarRead, h.getChequeCalendar)
	api.Get("/cheques/reminders", chequesCalendarRead, h.getChequeReminders)
	api.Get("/cheques/summary", chequesRead, h.getChequeSummary)
	api.Get("/cheques/:id", chequesRead, h.getCheque)
	api.Patch("/cheques/:id", chequesWrite, h.updateChequeDraft)
	api.Post("/cheques/:id/transitions", chequesTransition, h.transitionCheque)
	api.Post("/cheques/:id/reverse-bounce", chequesSettle, h.reverseBounceCheque)
	api.Patch("/cheques/:id/follow-up", chequesAttachmentWrite, h.updateChequeFollowUp)
	api.Post("/cheques/:id/attachments", chequesAttachmentWrite, h.addChequeAttachment)
	api.Post("/cheques/:id/attachments/upload-url", chequesAttachmentWrite, h.presignChequeAttachment)
	api.Post("/cheques/:id/attachments/complete", chequesAttachmentWrite, h.completeChequeAttachment)
	api.Patch("/cheques/:id/attachments/:attachmentId", chequesAttachmentWrite, h.updateChequeAttachment)
	api.Delete("/cheques/:id/attachments/:attachmentId", chequesAttachmentWrite, h.deleteChequeAttachment)
	api.Get("/cheques/:id/attachments/:attachmentId/file", chequesRead, h.downloadChequeAttachment)
	api.Get("/cheques/:id/events", chequesRead, h.listChequeEvents)

	// Cheque books and drafted leaves (M4 slice 2, #603).
	chequeBooksManage := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceChequeBooksManage)
	api.Post("/cheque-books", chequeBooksManage, h.createChequeBook)
	api.Get("/cheque-books", chequesRead, h.listChequeBooks)
	api.Get("/cheque-books/:id", chequesRead, h.getChequeBook)
	api.Post("/cheque-books/:id/finish", chequeBooksManage, h.finishChequeBook)
	api.Post("/cheque-books/:id/cancel", chequeBooksManage, h.cancelChequeBook)

	// Guarantee cheque register (M4 slice 5, #606).
	guaranteesManage := h.Auth.MiddlewareAnyScopedAcrossSites(nil, identity.PermFinanceGuaranteesManage)
	api.Post("/guarantees", guaranteesManage, h.createGuarantee)
	api.Get("/guarantees", guaranteesManage, h.listGuarantees)
	api.Get("/guarantees/:id", guaranteesManage, h.getGuarantee)
	api.Post("/guarantees/:id/transitions", guaranteesManage, h.transitionGuarantee)
	api.Get("/providers", read, h.listProviders)
	api.Post("/providers", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.createProvider)
	api.Get("/providers/:id", read, h.getProvider)
	api.Patch("/providers/:id", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.updateProvider)

	// Deprecated: remove after the web release that uses /accounts and /providers.
	api.Get("/bank-accounts", read, h.listAccounts)
	api.Post("/bank-accounts", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.createAccount)
	api.Patch("/bank-accounts/:id", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.updateAccount)
	// Deprecated: remove after the web release that uses /accounts and /providers.
	api.Get("/receivers", read, h.listProviders)
	api.Post("/receivers", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.createProvider)
	api.Patch("/receivers/:id", h.Auth.Middleware(identity.PermFinanceEntriesWrite), h.updateProvider)
}

// readExpenseFile reads the optional photo. A missing or unreadable form file
// means the expense is recorded without one; malformed fields fail the checks
// in create.
func (h Handler) readExpenseFile(c fiber.Ctx) (filename, mediaType string, contents []byte, err error) {
	fileHeader, formErr := c.FormFile("file")
	if formErr != nil || fileHeader == nil {
		return "", "", nil, nil
	}
	maxUpload := h.MaxUpload
	if maxUpload <= 0 {
		maxUpload = defaultMaxUpload
	}
	if fileHeader.Size <= 0 || fileHeader.Size > maxUpload {
		return "", "", nil, apierr.New(fiber.StatusRequestEntityTooLarge, apierr.FileTooLarge, "expense file exceeds the configured size limit")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFile, "unable to read expense file")
	}
	defer func() { _ = file.Close() }()
	contents, err = io.ReadAll(io.LimitReader(file, maxUpload+1))
	if err != nil {
		return "", "", nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidFile, "unable to read expense file")
	}
	if int64(len(contents)) > maxUpload {
		return "", "", nil, apierr.New(fiber.StatusRequestEntityTooLarge, apierr.FileTooLarge, "expense file exceeds the configured size limit")
	}
	mediaType = http.DetectContentType(contents[:min(512, len(contents))])
	if mediaType != "application/pdf" && mediaType != "image/jpeg" && mediaType != "image/png" {
		return "", "", nil, apierr.New(fiber.StatusUnsupportedMediaType, apierr.UnsupportedFileType, "expense must be a PDF, JPEG, or PNG")
	}
	if sent := strings.TrimSpace(c.FormValue("sha256")); sent != "" && !strings.EqualFold(sent, sha256Hex(contents)) {
		return "", "", nil, apierr.New(fiber.StatusBadRequest, apierr.AttachmentChecksumMismatch, ErrAttachmentChecksumMismatch.Error())
	}
	c.Locals("finance.raw.filename", fileHeader.Filename)
	c.Locals("finance.raw.mediaType", mediaType)
	c.Locals("finance.raw.contents", contents)
	ctx := context.WithValue(c.Context(), rawFileContextKey{}, rawFileIdentity{filename: fileHeader.Filename, mediaType: mediaType, checksum: sha256Hex(contents)})
	if _, ok := ctx.Value(financeUploadStateKey{}).(*financeUploadState); !ok {
		ctx = context.WithValue(ctx, financeUploadStateKey{}, &financeUploadState{tickets: make(map[string]storageobjects.Ticket)})
	}
	c.SetContext(ctx)
	if stored, replay, err := replayFinanceFile(c.Context(), h.ObjectLifecycle); err != nil {
		return "", "", nil, err
	} else if replay {
		// Keep incoming bytes for raw request hashing. uploadManaged uses the
		// stored ticket metadata and never writes these bytes again.
		return stored.Filename, stored.MediaType, contents, nil
	}
	normalized, err := normalizeFile(c.Context(), fileHeader.Filename, contents, maxUpload)
	if err != nil {
		return "", "", nil, err
	}
	return normalized.Filename, normalized.MediaType, normalized.Contents, nil
}

func (h Handler) create(c fiber.Ctx) error {
	if key := strings.TrimSpace(c.FormValue("idempotency_key")); key != "" {
		operation := "finance:create:" + sha256Hex([]byte(key))
		c.SetContext(withFinanceUploadIdentity(c.Context(), operation, uuid.NewSHA1(tenancy.MustOrg(c.Context()), []byte(operation)), ""))
	}
	filename, mediaType, contents, err := h.readExpenseFile(c)
	if err != nil {
		return err
	}
	siteID, err := parseOptionalSiteID(c.FormValue("site_id"))
	if err != nil {
		return err
	}
	if err := requireSiteAnyPermission(c.Context(), uuidText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}
	categoryID, err := uuid.Parse(strings.TrimSpace(c.FormValue("category_id")))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")
	}
	category, err := h.Store.Category(c.Context(), categoryID)
	if err != nil || !category.IsActive {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
	}
	categoryNameFA, categoryNameEN := category.NameFA, category.NameEN
	amount := strings.TrimSpace(c.FormValue("amount"))
	minorUnits, err := toMinorUnits(amount)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}
	var quantity *string
	var quantityUnit *string
	quantityText := strings.TrimSpace(c.FormValue("quantity"))
	unit := strings.TrimSpace(c.FormValue("quantity_unit"))
	if quantityText != "" || unit != "" {
		if !validQuantity(quantityText, unit) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity and a supported unit must be provided together")
		}
		quantity = &quantityText
		quantityUnit = &unit
	}
	// requestedPurchaseAt is the purchase_at the client sent, captured before the
	// server-time default below; only a sent value enters the idempotency hash.
	var requestedPurchaseAt *time.Time
	purchaseAt := time.Now().UTC()
	if value := strings.TrimSpace(c.FormValue("purchase_at")); value != "" {
		purchaseAt, err = time.Parse(time.RFC3339, value)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "purchase_at must be an ISO-8601 instant")
		}
		purchaseAt = purchaseAt.UTC()
		sentPurchaseAt := purchaseAt
		requestedPurchaseAt = &sentPurchaseAt
	}
	var dueOn *string
	if value := strings.TrimSpace(c.FormValue("due_on")); value != "" {
		dueOn = &value
	}
	// No paid_amount means no payment, whatever payment_method or paid_at say.
	// A paid_amount of zero is the same as no payment; any other value is a
	// recorded payment and needs a account below.
	var initialPayment *CreatePaymentInput
	if paidAmount := strings.TrimSpace(c.FormValue("paid_amount")); paidAmount != "" && !isZeroAmount(paidAmount) {
		paidMinor, err := toMinorUnits(paidAmount)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "paid_amount must be a positive whole Toman value")
		}
		method := strings.ToLower(strings.TrimSpace(c.FormValue("payment_method")))
		if method == "" {
			method = "cash"
		}
		// requestedPaidAt is the paid_at the client sent, captured before the
		// purchase_at default below; only a sent value enters the idempotency hash.
		var requestedPaidAt *time.Time
		paidAt := purchaseAt
		if value := strings.TrimSpace(c.FormValue("paid_at")); value != "" {
			paidAt, err = time.Parse(time.RFC3339, value)
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "paid_at must be an ISO-8601 instant")
			}
			paidAt = paidAt.UTC()
			sentPaidAt := paidAt
			requestedPaidAt = &sentPaidAt
		}
		initialPayment = &CreatePaymentInput{EnteredAmount: paidAmount, AmountMinorUnits: paidMinor, Method: method, PaidAt: paidAt, RequestedPaidAt: requestedPaidAt}
	}
	accountID, err := h.activeAccount(c, c.FormValue("account_id"))
	if err != nil {
		return err
	}
	if err := h.requireAccountIDSiteAccess(c.Context(), accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	providerID, err := h.activeProvider(c, c.FormValue("provider_id"))
	if err != nil {
		return err
	}
	extras, err := decodeExtrasForm(c.FormValue("extras"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
	}
	lines, err := decodeLinesForm(c.FormValue("lines"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidLines, "lines must be a JSON array")
	}
	if err := h.checkAssetLines(c, EntryTypeOut, &categoryID, siteID, lines); err != nil {
		return err
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
		return expenseFieldError(err)
	}
	if err := ValidateCategoryCoreFields(category.FieldToggles, CoreFieldPresence{
		Counterparty: providerID != nil,
		Site:         siteID != nil,
		ItemLines:    len(lines) > 0,
		Attachment:   len(contents) > 0,
	}); err != nil {
		return coreFieldToggleError(err)
	}
	if err := h.validateOwnerEntryParty(c.Context(), category.Nature, nil, providerID); err != nil {
		return err
	}
	if err := requireEntryWriteAmountLimit(c.Context(), uuidText(siteID), "", true, minorUnits); err != nil {
		return respondAmountLimit(c, err)
	}
	if initialPayment != nil {
		if err := requireImmediatePaymentAmountLimit(c.Context(), uuidText(siteID), initialPayment.AmountMinorUnits); err != nil {
			return respondAmountLimit(c, err)
		}
	}
	rawContents, _ := c.Locals("finance.raw.contents").([]byte)
	rawFilename, _ := c.Locals("finance.raw.filename").(string)
	rawMediaType, _ := c.Locals("finance.raw.mediaType").(string)
	created, err := NewExpenseCreationApplication(h.Store, h.Storage).WithObjectLifecycle(h.ObjectLifecycle).Create(c.Context(), CreateExpenseInput{
		RawContents: rawContents, RawFilename: rawFilename, RawMediaType: rawMediaType,
		Title: c.FormValue("title"), CategoryID: categoryID.String(),
		EnteredAmount: amount, AmountMinorUnits: minorUnits,
		Quantity: quantity, QuantityUnit: quantityUnit, Notes: c.FormValue("notes"),
		PurchaseAt: purchaseAt, UploaderSubject: identity.Subject(c),
		OriginalFilename: filename, MediaType: mediaType, Contents: contents,
		DueOn: dueOn, InitialPayment: initialPayment, RequestedPurchaseAt: requestedPurchaseAt,
		AccountID: uuidText(accountID), ProviderID: uuidText(providerID),
		SiteID: uuidText(siteID),
		Extras: extras, Lines: lines,
		IdempotencyKey: c.FormValue("idempotency_key"),
	})
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		var responseError *apierr.Failure
		if errors.As(err, &responseError) {
			return err
		}
		switch err {
		case errExpenseStorageUnavailable, errExpenseUpload:
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, err.Error())
		case errExpenseTitleTooLong:
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, err.Error())
		case errExpenseNotesTooLong:
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, err.Error())
		case errExpenseDueOnInvalid:
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, err.Error())
		case errExpensePaymentInvalid:
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, err.Error())
		case errExpensePaymentExceedsTotal:
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentExceedsExpenseTotal, err.Error())
		case errExpensePaymentMethod:
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, err.Error())
		case errExpenseAccountRequired:
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, err.Error())
		case errPaymentIdempotencyKey:
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, err.Error())
		case ErrIdempotencyKeyConflict:
			return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, err.Error())
		case ErrPeriodClosed:
			return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, err.Error())
		default:
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save expense metadata")
		}
	}
	created.CategoryNameFA, created.CategoryNameEN = categoryNameFA, categoryNameEN
	created.CurrencyLabel = "Rial"
	return c.Status(201).JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), created)))
}

func (h Handler) list(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	filter, err := expenseListFilterFromQuery(c)
	if err != nil {
		return err
	}
	filter.Scope = scope
	sortKey, err := expenseSortKey(c.Query("sort"))
	if err != nil {
		return err
	}
	total, err := h.Store.CountExpenses(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count expenses")
	}
	items, err := h.Store.ListExpenses(c.Context(), ExpenseListPage{
		Filter: filter, Sort: sortKey,
		PageSize: page.PageSize, Offset: page.Offset(),
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list expenses")
	}
	items = maskExpensesForCaller(c.Context(), h.populateExpensesAllowedActions(c.Context(), items))
	return c.JSON(pagination.Result[Expense]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

// expenseSortSpec is one accepted sort: the ORDER BY body and whether a search
// relevance rank stays ahead of it. Every order ends with r.id so a page never
// repeats or skips a row.
type expenseSortSpec struct {
	ranked  bool
	orderBy string
}

// expenseSorts is the API's sort contract. Time sorts keep the search rank in
// front; value sorts order by the requested key, because a caller sorting by
// amount means it.
var expenseSorts = map[string]expenseSortSpec{
	"newest":         {ranked: true, orderBy: "r.purchase_at DESC,r.created_at DESC,r.id DESC"},
	"oldest":         {ranked: true, orderBy: "r.purchase_at ASC,r.created_at ASC,r.id ASC"},
	"amount_desc":    {orderBy: "r.amount_minor_units DESC,r.id DESC"},
	"amount_asc":     {orderBy: "r.amount_minor_units ASC,r.id ASC"},
	"remaining_desc": {orderBy: "(r.amount_minor_units - r.payable_reduction_minor_units - pay.paid) DESC,r.id DESC"},
	"due_asc":        {orderBy: "r.due_on ASC NULLS LAST,r.id ASC"},
}

// expenseSortKey returns the accepted sort key for a raw sort value; an empty
// value takes the default order.
func expenseSortKey(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return expenseDefaultSort, nil
	}
	if _, ok := expenseSorts[value]; !ok {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "sort must be newest, oldest, amount_desc, amount_asc, remaining_desc, or due_asc")
	}
	return value, nil
}

func expenseSort(value string) (expenseSortSpec, error) {
	key, err := expenseSortKey(value)
	if err != nil {
		return expenseSortSpec{}, err
	}
	return expenseSorts[key], nil
}

// statusFilterOverdue is a list filter, never a stored expense status: it is
// the overdue badge as a query predicate.
const statusFilterOverdue = "overdue"

// expenseStatusCondition returns the SQL predicate for one derived status and
// whether it binds the status value as the next $n argument. The ledger
// statuses reuse the deriveExpenseForDay rules; overdue reuses the badge rule,
// a due date before the current Tehran day with a remaining balance.
func expenseStatusCondition(status string, next int) (condition string, binds bool, err error) {
	switch status {
	case statusUnpaid, statusPartial, statusPaid:
		return fmt.Sprintf(`(CASE WHEN pay.paid = 0 AND (r.amount_minor_units - r.payable_reduction_minor_units) > 0 THEN 'unpaid' WHEN pay.paid >= (r.amount_minor_units - r.payable_reduction_minor_units) THEN 'paid' ELSE 'partial' END) = $%d`, next), true, nil
	case statusFilterOverdue:
		return `(r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < (r.amount_minor_units - r.payable_reduction_minor_units))`, false, nil
	default:
		return "", false, apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be unpaid, partial, paid, or overdue")
	}
}

func likeEscaped(value string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value)
}

// expenseSearchTerm bounds a trimmed search term and escapes its LIKE
// metacharacters before the database normalises it, so a literal % or _ stays
// literal.
func expenseSearchTerm(value string) (string, error) {
	if len(value) > 200 {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "q must be at most 200 characters")
	}
	return likeEscaped(value), nil
}

func buildExpenseSearchFilter(value string, args []any) (string, []any, string, error) {
	term, err := expenseSearchTerm(value)
	if err != nil {
		return "", nil, "", err
	}
	nextArgs := append(append([]any{}, args...), term)
	normalized := fmt.Sprintf("search_norm($%d)", len(nextArgs))
	starts := func(column string) string {
		return "search_norm(" + column + ") LIKE " + normalized + " || '%'"
	}
	contains := func(column string) string {
		return "search_norm(" + column + ") LIKE '%' || " + normalized + " || '%'"
	}
	fuzzy := func(column string) string {
		return "(search_norm(" + column + ") % " + normalized + " AND similarity(search_norm(" + column + "), " + normalized + ") > 0.3)"
	}
	attMatch := func(pred func(string) string) string {
		return "EXISTS (SELECT 1 FROM expenses.attachments att_q WHERE att_q.org_id=r.org_id AND att_q.owner_type='entry' AND att_q.owner_id=r.id AND att_q.removed_at IS NULL AND (" +
			pred("att_q.original_filename") + " OR " + pred("att_q.caption") + "))"
	}
	condition := "(" + starts("r.title") + " OR " + starts("r.notes") + " OR " + attMatch(starts) +
		" OR " + contains("r.title") + " OR " + contains("r.notes") + " OR " + attMatch(contains) +
		" OR " + fuzzy("r.title") + " OR " + fuzzy("r.notes") + " OR " + attMatch(fuzzy) + ")"
	// Prefix beats contains, which beats a fuzzy hit; ties fall through to
	// the purchase date in the list query.
	rank := "CASE WHEN " + starts("r.title") + " OR " + starts("r.notes") + " OR " + attMatch(starts) +
		" THEN 0 WHEN " + contains("r.title") + " OR " + contains("r.notes") + " OR " + attMatch(contains) +
		" THEN 1 ELSE 2 END"
	return condition, nextArgs, rank, nil
}

// expenseListFilterFromQuery builds the typed list filter from query params.
// Site scope is applied by the caller after this returns.
func expenseListFilterFromQuery(c fiber.Ctx) (ExpenseListFilter, error) {
	filter := ExpenseListFilter{
		HidePayroll: payrollRowsHidden(c.Context()),
	}
	if value := strings.TrimSpace(c.Query("q")); value != "" {
		term, err := expenseSearchTerm(value)
		if err != nil {
			return ExpenseListFilter{}, err
		}
		filter.Search = &term
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		switch value {
		case statusUnpaid, statusPartial, statusPaid, statusFilterOverdue:
			filter.Status = &value
		default:
			return ExpenseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be unpaid, partial, paid, or overdue")
		}
	}
	parseID := func(name string, code apierr.Code) (*uuid.UUID, error) {
		value := strings.TrimSpace(c.Query(name))
		if value == "" {
			return nil, nil
		}
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, code, name+" must be a UUID")
		}
		return &id, nil
	}
	var err error
	if filter.CategoryID, err = parseID("category_id", apierr.InvalidID); err != nil {
		return ExpenseListFilter{}, err
	}
	if filter.AccountID, err = parseID("account_id", apierr.InvalidFilter); err != nil {
		return ExpenseListFilter{}, err
	}
	if filter.ProviderID, err = parseID("provider_id", apierr.InvalidFilter); err != nil {
		return ExpenseListFilter{}, err
	}
	if filter.SiteID, err = parseID("site_id", apierr.InvalidFilter); err != nil {
		return ExpenseListFilter{}, err
	}
	if value := strings.TrimSpace(c.Query("from")); value != "" {
		from, err := parseFilterTime(value, false)
		if err != nil {
			return ExpenseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.From = &from
	}
	if value := strings.TrimSpace(c.Query("to")); value != "" {
		to, err := parseFilterTime(value, true)
		if err != nil {
			return ExpenseListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.To = &to
	}
	return filter, nil
}

func expenseFilters(c fiber.Ctx) (string, []any, string, error) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 6)
	rank := ""
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if payrollRowsHidden(c.Context()) {
		conditions = append(conditions, payrollExcludedCondition)
	}
	if value := strings.TrimSpace(c.Query("q")); value != "" {
		cond, nextArgs, searchRank, err := buildExpenseSearchFilter(value, args)
		if err != nil {
			return "", nil, "", err
		}
		args = nextArgs
		conditions = append(conditions, cond)
		rank = searchRank
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		// Status is derived from the ledger with the same rules as
		// deriveExpenseForDay; overdue is the badge rule as a predicate.
		condition, binds, err := expenseStatusCondition(value, len(args)+1)
		if err != nil {
			return "", nil, "", err
		}
		if binds {
			args = append(args, value)
		}
		conditions = append(conditions, condition)
	}
	if value := strings.TrimSpace(c.Query("category_id")); value != "" {
		categoryID, err := uuid.Parse(value)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "category_id must be a UUID")
		}
		add(`r.category_id=$%d`, categoryID)
	}
	if value := strings.TrimSpace(c.Query("account_id")); value != "" {
		accountID, err := uuid.Parse(value)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "account_id must be a UUID")
		}
		add(`r.account_id=$%d`, accountID)
	}
	if value := strings.TrimSpace(c.Query("provider_id")); value != "" {
		providerID, err := uuid.Parse(value)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "provider_id must be a UUID")
		}
		add(`COALESCE(r.counterparty_party_id, r.provider_id)=$%d`, providerID)
	}
	if value := strings.TrimSpace(c.Query("site_id")); value != "" {
		siteID, err := uuid.Parse(value)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a UUID")
		}
		add(`r.site_id=$%d`, siteID)
	}
	if value := strings.TrimSpace(c.Query("from")); value != "" {
		from, err := parseFilterTime(value, false)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		add(`r.purchase_at >= $%d`, from)
	}
	if value := strings.TrimSpace(c.Query("to")); value != "" {
		to, err := parseFilterTime(value, true)
		if err != nil {
			return "", nil, "", apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		add(`r.purchase_at < $%d`, to)
	}
	if len(conditions) == 0 {
		return "", args, rank, nil
	}
	return " WHERE " + strings.Join(conditions, " AND "), args, rank, nil
}

func parseFilterTime(value string, endOfDay bool) (time.Time, error) {
	if date, err := time.ParseInLocation("2006-01-02", value, jalali.Tehran); err == nil {
		if endOfDay {
			return date.AddDate(0, 0, 1), nil
		}
		return date, nil
	}
	instant, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return instant, nil
}

func (h Handler) recordPayment(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	var request struct {
		Amount         string          `json:"amount"`
		Method         string          `json:"method"`
		PaidAt         *time.Time      `json:"paid_at"`
		Reference      string          `json:"reference"`
		Note           string          `json:"note"`
		IdempotencyKey string          `json:"idempotency_key"`
		SiteID         json.RawMessage `json:"site_id"`
		ChequeID       *string         `json:"cheque_id"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment body")
	}
	chequeID, err := parsePaymentChequeID(request.ChequeID, strings.ToLower(strings.TrimSpace(request.Method)), "cheque_id")
	if err != nil {
		return err
	}
	var chequeIDText *string
	if chequeID != nil {
		text := chequeID.String()
		chequeIDText = &text
	}
	expense, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), expense.SiteID, identity.PermFinancePaymentsRecord); err != nil {
		return err
	}
	paymentSiteID := expense.SiteID
	if len(request.SiteID) > 0 {
		raw, err := optionalJSONString(request.SiteID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID or null")
		}
		parsed, err := parseOptionalSiteID(raw)
		if err != nil {
			return err
		}
		if parsed != nil {
			if err := requireSitePermission(c.Context(), uuidText(parsed), identity.PermFinancePaymentsRecord); err != nil {
				return err
			}
			if err := h.validateSiteExists(c.Context(), parsed); err != nil {
				return err
			}
			paymentSiteID = uuidText(parsed)
		}
	}
	var paidAt time.Time
	if request.PaidAt != nil {
		paidAt = request.PaidAt.UTC()
	}
	if paymentMinor, parseErr := toMinorUnits(strings.TrimSpace(request.Amount)); parseErr == nil {
		if err := requireAmountLimit(c.Context(), paymentSiteID, identity.PermFinancePaymentsRecord, paymentMinor); err != nil {
			return respondAmountLimit(c, err)
		}
	}
	payment, err := NewPaymentApplication(h.Store).Record(c.Context(), RecordPaymentInput{
		ExpenseID:      c.Params("id"),
		SiteID:         paymentSiteID,
		EnteredAmount:  request.Amount,
		Method:         request.Method,
		PaidAt:         paidAt,
		Reference:      request.Reference,
		Note:           request.Note,
		ActorSubject:   identity.Subject(c),
		IdempotencyKey: request.IdempotencyKey,
		ChequeID:       chequeIDText,
	})
	if errors.Is(err, ErrChequeAlreadyLinkedToPayment) {
		return apierr.New(fiber.StatusConflict, apierr.ChequeAlreadyLinkedToPayment, err.Error())
	}
	if err != nil {
		return paymentError(err, "unable to save expense payment")
	}
	return c.Status(201).JSON(h.populatePaymentAllowedActions(c.Context(), expense.SiteID, expense.RecordStatus, payment))
}

func (h Handler) voidPayment(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid void body")
	}
	expense, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), expense.SiteID, identity.PermFinancePaymentsVoid); err != nil {
		return err
	}
	if paymentUUID, parseErr := uuid.Parse(strings.TrimSpace(c.Params("paymentId"))); parseErr == nil {
		for _, p := range expense.Payments {
			if canonicalUUID(p.ID) == paymentUUID.String() && !sameOptionalUUID(p.SiteID, expense.SiteID) {
				if err := requireSitePermission(c.Context(), p.SiteID, identity.PermFinancePaymentsVoid); err != nil {
					return err
				}
			}
		}
	}
	payment, err := NewPaymentApplication(h.Store).Void(c.Context(), c.Params("id"), c.Params("paymentId"), identity.Subject(c), request.Reason)
	if err != nil {
		return paymentError(err, "unable to void expense payment")
	}
	return c.JSON(h.populatePaymentAllowedActions(c.Context(), expense.SiteID, expense.RecordStatus, payment))
}

// paymentError maps expense payment errors onto the HTTP envelope: a stale
// ledger is 409, a missing row is 404, and caller input is 400. The fallback
// names the operation so a database failure never reads as a payment failure.
func paymentError(err error, fallback string) error {
	var overpayment *OverpaymentError
	var belowPaid *TotalBelowPaidError
	switch {
	case errors.Is(err, ErrPayrollEntryManaged):
		return apierr.New(fiber.StatusConflict, apierr.PayrollEntryManaged, err.Error())
	case errors.As(err, &overpayment):
		return apierr.New(fiber.StatusConflict, apierr.PaymentExceedsRemaining, err.Error())
	case errors.As(err, &belowPaid):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseTotalBelowPaid, err.Error())
	case errors.Is(err, ErrExpenseNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, err.Error())
	case errors.Is(err, ErrExpenseVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVersionConflict, err.Error())
	case errors.Is(err, ErrDuplicateReferenceNo):
		return apierr.New(fiber.StatusConflict, apierr.DuplicateReferenceNo, err.Error())
	case errors.Is(err, ErrPayrollEntryManaged):
		return apierr.New(fiber.StatusConflict, apierr.PayrollEntryManaged, err.Error())
	case errors.Is(err, ErrExpenseVoided):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, err.Error())
	case errors.Is(err, ErrExpenseHasActivePayments):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseHasActivePayments, err.Error())
	case errors.Is(err, ErrExpenseReceiveLinked):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseReceiveLinked, err.Error())
	case errors.Is(err, ErrReceiveNotCorrectable):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseReceiveNotCorrectable, err.Error())
	case errors.Is(err, ErrPeriodClosed):
		return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, err.Error())
	case errors.Is(err, ErrRevisionNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseRevisionNotFound, err.Error())
	case errors.Is(err, ErrAttachmentNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AttachmentNotFound, err.Error())
	case errors.Is(err, ErrAttachmentLimitReached):
		return apierr.New(fiber.StatusConflict, apierr.AttachmentLimitReached, err.Error())
	case errors.Is(err, ErrAttachmentChecksumMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.AttachmentChecksumMismatch, err.Error())
	case errors.Is(err, errExpenseAccountRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, err.Error())
	case errors.Is(err, ErrPaymentNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.PaymentNotFound, err.Error())
	case errors.Is(err, ErrPaymentAlreadyVoided):
		return apierr.New(fiber.StatusConflict, apierr.PaymentAlreadyVoided, err.Error())
	case errors.Is(err, ErrPaymentHasOtherAllocations):
		return apierr.New(fiber.StatusConflict, apierr.PaymentHasOtherAllocations, err.Error())
	case errors.Is(err, ErrAllocationExceedsEntryRemaining), errors.Is(err, ErrAllocationExceedsPaymentAmount):
		return apierr.New(fiber.StatusConflict, apierr.PaymentExceedsRemaining, err.Error())
	case errors.Is(err, ErrAllocationEntryNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, err.Error())
	case errors.Is(err, ErrAllocationEntryNotPosted):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, err.Error())
	case errors.Is(err, ErrAllocationAmountInvalid),
		errors.Is(err, ErrAllocationDuplicateEntry),
		errors.Is(err, ErrAllocationDirectionMismatch),
		errors.Is(err, ErrAllocationCounterpartyMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAllocationInvalid, err.Error())
	case errors.Is(err, ErrPrepaymentRequiresCounterparty):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentPrepaymentRequiresCounterparty, err.Error())
	case errors.Is(err, ErrPaymentDetailInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDetail, err.Error())
	case errors.Is(err, ErrPaymentDirectionInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDirection, err.Error())
	case errors.Is(err, ErrPaymentClosedMethodInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, err.Error())
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, err.Error())
	case errors.Is(err, ErrMoneyAccountInactive):
		return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, err.Error())
	case errors.Is(err, ErrChequeNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ChequeNotFound, err.Error())
	case errors.Is(err, ErrChequeInvalidPurpose):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidPurpose, err.Error())
	case errors.Is(err, ErrChequePaymentRequiresChequeMethod):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, err.Error())
	case errors.Is(err, ErrChequePaymentDirectionMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDirection, err.Error())
	case errors.Is(err, ErrChequePaymentAmountMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, err.Error())
	case errors.Is(err, ErrChequePaymentAccountMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrChequePaymentNotAllowed):
		return apierr.New(fiber.StatusConflict, apierr.ChequeInvalidTransition, err.Error())
	case errors.Is(err, ErrChequeAlreadyLinkedToPayment):
		return apierr.New(fiber.StatusConflict, apierr.Conflict, err.Error())
	case errors.Is(err, ErrIdempotencyKeyConflict):
		return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, err.Error())
	case errors.Is(err, errInvalidExpenseID):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, err.Error())
	case errors.Is(err, errInvalidPaymentID):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, err.Error())
	case errors.Is(err, errPaymentAmount):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, err.Error())
	case errors.Is(err, errPaymentMethod):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, err.Error())
	case errors.Is(err, errPaymentReference):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidReference, err.Error())
	case errors.Is(err, errPaymentNote):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidNote, err.Error())
	case errors.Is(err, errPaymentIdempotencyKey):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, err.Error())
	case errors.Is(err, errPaymentActor):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentActorRequired, err.Error())
	case errors.Is(err, errVoidReason):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
	}
}

func (h Handler) get(c fiber.Ctx) error {
	item, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err != nil {
		return err
	}
	return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), item)))
}

func (h Handler) find(c fiber.Ctx) (Expense, *string, error) {
	item, key, err := h.Store.Expense(c.Context(), c.Params("id"))
	switch {
	case err == nil:
		return item, key, nil
	case errors.Is(err, errInvalidExpenseID):
		return Expense{}, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid expense ID")
	case errors.Is(err, ErrExpenseNotFound):
		return Expense{}, nil, apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "expense not found")
	default:
		return Expense{}, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense")
	}
}

func (h Handler) download(c fiber.Ctx) error {
	item, key, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err != nil {
		return err
	}
	if isPayrollExpense(item) && !canUnmaskPayroll(c.Context()) {
		return identity.ContextForbiddenError(c.Context(), identity.PermPeoplePayrollRead)
	}
	if key == nil {
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseFileNotFound, "expense has no file")
	}
	if h.Storage == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "expense storage is unavailable")
	}
	file, err := h.Storage.Get(c.Context(), *key)
	if err != nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "expense file storage is unavailable")
	}
	// fasthttp owns and closes this ReadCloser after transmission.
	c.Set(fiber.HeaderContentType, *item.MediaType)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": *item.OriginalFilename}))
	return c.SendStream(observability.Stream(c.Context(), file))
}

func (h Handler) update(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid expense ID")
	}
	var request struct {
		Title        *string    `json:"title"`
		CategoryID   *string    `json:"category_id"`
		Amount       *string    `json:"amount"`
		Quantity     *string    `json:"quantity"`
		QuantityUnit *string    `json:"quantity_unit"`
		Notes        *string    `json:"notes"`
		PurchaseAt   *time.Time `json:"purchase_at"`
		// RawMessage keeps absent, null, and a string distinct.
		DueOn  json.RawMessage `json:"due_on"`
		Extras json.RawMessage `json:"extras"`
		Lines  json.RawMessage `json:"lines"`
		// account_id, provider_id, and site_id are three-state like due_on: absent
		// keeps the stored reference, null or "" clears it, a UUID sets it.
		AccountID  json.RawMessage `json:"account_id"`
		ProviderID json.RawMessage `json:"provider_id"`
		SiteID     json.RawMessage `json:"site_id"`
		// expected_version is optional. When sent, the edit applies only if the
		// expense is still at that version.
		ExpectedVersion *int `json:"expected_version"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid expense body")
	}
	if err := checkExpectedVersion(request.ExpectedVersion); err != nil {
		return err
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSiteEntryAccess(c.Context(), current.SiteID, current.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	title := current.Title
	if request.Title != nil {
		title = optionalTrim(*request.Title)
	}
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
	}
	categoryID := current.CategoryID
	var category ExpenseCategory
	if request.CategoryID != nil {
		parsedCategory, err := uuid.Parse(*request.CategoryID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid category_id")
		}
		cat, err := h.Store.Category(c.Context(), parsedCategory)
		if err != nil || !cat.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
		category = cat
		categoryID = parsedCategory.String()
	} else {
		parsedCurrent, parseErr := uuid.Parse(current.CategoryID)
		if parseErr == nil {
			if cat, catErr := h.Store.Category(c.Context(), parsedCurrent); catErr == nil {
				category = cat
			} else {
				category.FieldToggles = DefaultCoreFieldToggles()
			}
		} else {
			category.FieldToggles = DefaultCoreFieldToggles()
		}
	}
	amount := current.EnteredAmount
	if request.Amount != nil {
		amount = strings.TrimSpace(*request.Amount)
	}
	minor, err := toMinorUnits(amount)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}
	quantity := current.Quantity
	if request.Quantity != nil {
		quantity = optionalTrim(*request.Quantity)
	}
	unit := current.QuantityUnit
	if request.QuantityUnit != nil {
		unit = optionalTrim(*request.QuantityUnit)
	}
	if quantity != nil || unit != nil {
		if quantity == nil || unit == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity and quantity_unit must be provided together")
		}
		if !validQuantity(*quantity, *unit) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "invalid quantity or unit")
		}
	}
	purchaseAt := current.PurchaseAt
	if request.PurchaseAt != nil {
		purchaseAt = request.PurchaseAt.UTC()
	}
	notes := current.Notes
	if request.Notes != nil {
		notes = optionalTrim(*request.Notes)
	}
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
	}
	// due_on is three-state: a valid date sets it, null or an empty string clears
	// it, and an absent field keeps it. RawMessage preserves that distinction.
	setDueOn := len(request.DueOn) > 0
	var dueOn *time.Time
	if setDueOn {
		if raw := bytes.TrimSpace(request.DueOn); !bytes.Equal(raw, []byte("null")) {
			var value string
			if err := json.Unmarshal(raw, &value); err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be a calendar date (YYYY-MM-DD) or null")
			}
			if value = strings.TrimSpace(value); value != "" {
				parsed, err := time.Parse("2006-01-02", value)
				if err != nil {
					return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be a calendar date (YYYY-MM-DD) or null")
				}
				dueOn = &parsed
			}
		}
	}
	setExtras := len(request.Extras) > 0
	extras := current.Extras
	if setExtras {
		if extras, err = decodeExtrasJSON(request.Extras); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
		}
	}
	setLines := len(request.Lines) > 0
	lines := current.Lines
	if setLines {
		if lines, err = decodeLinesJSON(request.Lines); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidLines, "lines must be a JSON array")
		}
		if err := rejectReceiveAllocationsOutsideCreate(lines); err != nil {
			return err
		}
		if err := rejectAssetLinesOutsideCreate(lines); err != nil {
			return err
		}
		if err := rejectAssetLineReplacement(current.Lines); err != nil {
			return err
		}
	}
	if setExtras || setLines {
		if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
			return expenseFieldError(err)
		}
	}
	setAccount := len(request.AccountID) > 0
	var accountID *uuid.UUID
	if setAccount {
		raw, err := optionalJSONString(request.AccountID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "account_id must be a UUID or null")
		}
		if accountID, err = h.activeAccount(c, raw); err != nil {
			return err
		}
		if err := h.requireAccountChange(c.Context(), current.AccountID, accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
		// Clearing the account is refused while the expense has recorded payments.
		if accountID == nil && isPositiveMinor(current.PaidMinorUnits) {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, errExpenseAccountRequired.Error())
		}
	}
	setProvider := len(request.ProviderID) > 0
	var providerID *uuid.UUID
	if setProvider {
		raw, err := optionalJSONString(request.ProviderID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidProviderID, "provider_id must be a UUID or null")
		}
		if providerID, err = h.activeProvider(c, raw); err != nil {
			return err
		}
	}
	setSiteID := len(request.SiteID) > 0
	var siteID *uuid.UUID
	if setSiteID {
		raw, err := optionalJSONString(request.SiteID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID or null")
		}
		siteID, err = parseOptionalSiteID(raw)
		if err != nil {
			return err
		}
		if !sameOptionalUUID(current.SiteID, uuidText(siteID)) {
			if err := requireSiteAnyPermission(c.Context(), uuidText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
				return err
			}
		}
		if err := h.validateSiteExists(c.Context(), siteID); err != nil {
			return err
		}
	}
	if setSiteID && siteID != nil && current.hasEntryLevelAllocations {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "cannot combine site_id with entry-level allocations")
	}
	effectiveProvider := current.ProviderID != nil && *current.ProviderID != ""
	if setProvider {
		effectiveProvider = providerID != nil
	}
	effectiveSite := current.SiteID != nil && *current.SiteID != ""
	if setSiteID {
		effectiveSite = siteID != nil
	}
	after := CoreFieldPresence{
		Counterparty: effectiveProvider,
		Site:         effectiveSite,
		ItemLines:    len(lines) > 0,
		Attachment:   current.AttachmentCount > 0,
	}
	set := CoreFieldPresence{
		Counterparty: setProvider && providerID != nil,
		Site:         setSiteID && siteID != nil,
		ItemLines:    setLines && len(lines) > 0,
		Attachment:   false,
	}
	if err := ValidateCategoryCoreFieldsUpdate(category.FieldToggles, after, set); err != nil {
		return coreFieldToggleError(err)
	}
	if category.Nature == NatureOwner && (request.CategoryID != nil || setProvider) {
		var effPerson, effCounterparty *uuid.UUID
		if entryRow, entryErr := h.Store.Entry(c.Context(), id.String()); entryErr == nil {
			effPerson = parseUUIDPtr(entryRow.PersonPartyID)
			effCounterparty = parseUUIDPtr(entryRow.CounterpartyPartyID)
		}
		if effCounterparty == nil {
			effCounterparty = parseUUIDPtr(current.ProviderID)
		}
		if setProvider {
			effCounterparty = providerID
		}
		if err := h.validateOwnerEntryParty(c.Context(), category.Nature, effPerson, effCounterparty); err != nil {
			return err
		}
	}
	effectiveSitePtr := current.SiteID
	if setSiteID {
		effectiveSitePtr = uuidText(siteID)
	}
	if err := requireEntryWriteAmountLimit(c.Context(), effectiveSitePtr, current.UploaderSubject, false, minor); err != nil {
		return respondAmountLimit(c, err)
	}
	if !sameOptionalUUID(current.SiteID, effectiveSitePtr) {
		if err := requireEntryWriteAmountLimit(c.Context(), current.SiteID, current.UploaderSubject, false, minor); err != nil {
			return respondAmountLimit(c, err)
		}
	}
	err = h.Store.UpdateExpense(c.Context(), ExpenseUpdate{
		ID: id, ExpectedVersion: request.ExpectedVersion, Actor: identity.Subject(c),
		Title: title, CategoryID: categoryID,
		EnteredAmount: amount, AmountMinorUnits: minor,
		Quantity: quantity, QuantityUnit: unit, Notes: notes, PurchaseAt: purchaseAt,
		SetDueOn: setDueOn, DueOn: dueOn,
		SetAccount: setAccount, AccountID: accountID,
		SetProviderID: setProvider, ProviderID: providerID,
		SetSiteID: setSiteID, SiteID: siteID,
		SetExtras: setExtras, Extras: extras,
		SetLines: setLines, Lines: lines,
	})
	if err != nil {
		return paymentError(err, "unable to update expense")
	}
	updated, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), updated)))
}

func (h Handler) voidExpense(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid expense ID")
	}
	var request struct {
		Reason          string `json:"reason"`
		ExpectedVersion *int   `json:"expected_version"`
	}
	if len(bytes.TrimSpace(c.Body())) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid void body")
		}
	}
	if err := checkExpectedVersion(request.ExpectedVersion); err != nil {
		return err
	}
	reason := optionalTrim(request.Reason)
	if reason != nil {
		if length := utf8.RuneCountInString(*reason); length < 3 || length > 200 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, errVoidReason.Error())
		}
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermFinanceEntriesVoid); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	if err := h.Store.VoidExpense(c.Context(), VoidExpenseInput{
		ID:              id,
		ExpectedVersion: request.ExpectedVersion,
		Actor:           identity.Subject(c),
		Reason:          reason,
	}); err != nil {
		return paymentError(err, "unable to void expense")
	}
	updated, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), updated)))
}

// expenseExportQuery reads the export filters from the same query parameters
// the expense list accepts, with the same validation and error responses.
func expenseExportQuery(c fiber.Ctx, scope SiteScopeFilter) (ExpenseExportQuery, error) {
	query := ExpenseExportQuery{Scope: scope, HidePayroll: payrollRowsHidden(c.Context())}
	if value := strings.TrimSpace(c.Query("q")); value != "" {
		if len(value) > 200 {
			return ExpenseExportQuery{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "q must be at most 200 characters")
		}
		search := likeEscaped(value)
		query.Search = &search
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		switch value {
		case statusUnpaid, statusPartial, statusPaid:
			query.LedgerStatus = &value
		case statusFilterOverdue:
			query.Overdue = true
		default:
			return ExpenseExportQuery{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be unpaid, partial, paid, or overdue")
		}
	}
	var err error
	if query.CategoryID, err = exportUUIDParam(c, "category_id", apierr.InvalidID); err != nil {
		return ExpenseExportQuery{}, err
	}
	if query.AccountID, err = exportUUIDParam(c, "account_id", apierr.InvalidFilter); err != nil {
		return ExpenseExportQuery{}, err
	}
	if query.ProviderID, err = exportUUIDParam(c, "provider_id", apierr.InvalidFilter); err != nil {
		return ExpenseExportQuery{}, err
	}
	if query.SiteID, err = exportUUIDParam(c, "site_id", apierr.InvalidFilter); err != nil {
		return ExpenseExportQuery{}, err
	}
	if value := strings.TrimSpace(c.Query("from")); value != "" {
		from, err := parseFilterTime(value, false)
		if err != nil {
			return ExpenseExportQuery{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		query.PurchaseFrom = &from
	}
	if value := strings.TrimSpace(c.Query("to")); value != "" {
		to, err := parseFilterTime(value, true)
		if err != nil {
			return ExpenseExportQuery{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		query.PurchaseTo = &to
	}
	return query, nil
}

// exportUUIDParam reads an optional UUID query parameter; nil when it is absent.
func exportUUIDParam(c fiber.Ctx, key string, code apierr.Code) (*uuid.UUID, error) {
	value := strings.TrimSpace(c.Query(key))
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, code, key+" must be a UUID")
	}
	return &id, nil
}

func (h Handler) exportCSV(c fiber.Ctx) error {
	exportScope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesExport)
	if err != nil {
		return err
	}
	readScope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	query, err := expenseExportQuery(c, intersectExportAndReadScope(exportScope, readScope))
	if err != nil {
		return err
	}
	stream, err := h.Store.ExportExpenses(c.Context(), query)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to export expenses")
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=expenses.csv")
	// Read one row at a time under socket backpressure. fasthttp closes the
	// reader (and DB rows) on completion or client disconnect. A read error
	// aborts chunked transmission, so a partial CSV cannot end successfully.
	return c.SendStream(observability.Stream(c.Context(), stream))
}

func (h Handler) getFieldConfig(c fiber.Ctx) error {
	config, err := h.Store.GetFieldConfig(c.Context())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense field configuration")
	}
	return c.JSON(config)
}

func (h Handler) saveFieldConfig(c fiber.Ctx) error {
	var config OrgFieldConfig
	if err := c.Bind().Body(&config); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid field configuration body")
	}
	saved, err := h.Store.SaveFieldConfig(c.Context(), config)
	if err != nil {
		if errors.Is(err, errExpenseLineInvalid) {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseFieldConfigInvalid, err.Error())
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to save expense field configuration")
	}
	return c.JSON(saved)
}

// expenseFieldError maps field validation onto the HTTP envelope: caller input
// is 400, while a failed configuration read is a server error.
func expenseFieldError(err error) error {
	var unknown *fieldconfig.UnknownFieldError
	var missing *fieldconfig.MissingFieldError
	var invalidType *fieldconfig.InvalidFieldTypeError
	switch {
	case errors.Is(err, errExpenseFieldConfig):
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense field configuration")
	case errors.As(err, &unknown):
		return apierr.New(fiber.StatusBadRequest, apierr.UnknownOptionalField, err.Error())
	case errors.As(err, &missing):
		return apierr.New(fiber.StatusBadRequest, apierr.OptionalFieldRequired, err.Error())
	case errors.As(err, &invalidType):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidOptionalField, err.Error())
	case errors.Is(err, errExpenseLinesDisabled):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseLinesDisabled, err.Error())
	case errors.Is(err, errExpenseLineInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseLineInvalid, err.Error())
	case errors.Is(err, errExpenseLineItem):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseLineItemUnavailable, err.Error())
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
}

func decodeExtrasForm(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var extras map[string]any
	if err := json.Unmarshal([]byte(raw), &extras); err != nil {
		return nil, err
	}
	return extras, nil
}

func decodeExtrasJSON(raw json.RawMessage) (map[string]any, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]any{}, nil
	}
	var extras map[string]any
	if err := json.Unmarshal(trimmed, &extras); err != nil {
		return nil, err
	}
	if extras == nil {
		extras = map[string]any{}
	}
	return extras, nil
}

func decodeLinesForm(raw string) ([]ExpenseLine, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var lines []ExpenseLine
	if err := json.Unmarshal([]byte(raw), &lines); err != nil {
		return nil, err
	}
	return lines, nil
}

func decodeLinesJSON(raw json.RawMessage) ([]ExpenseLine, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var lines []ExpenseLine
	if err := json.Unmarshal(trimmed, &lines); err != nil {
		return nil, err
	}
	return lines, nil
}

func toMinorUnits(value string) (string, error) {
	if !validDecimal(value, 16, 8) {
		return "", fmt.Errorf("invalid amount")
	}
	rat, ok := new(big.Rat).SetString(value)
	if !ok || rat.Sign() <= 0 {
		return "", fmt.Errorf("invalid amount")
	}
	rat.Mul(rat, big.NewRat(10, 1))
	if !rat.IsInt() {
		return "", fmt.Errorf("fractional rial")
	}
	return rat.Num().String(), nil
}

// isZeroAmount reports whether value is a well-formed decimal equal to zero.
// toMinorUnits rejects zero (a payment must be positive); paid_amount treats it
// as no payment instead.
func isZeroAmount(value string) bool {
	if !validDecimal(value, 16, 8) {
		return false
	}
	rat, ok := new(big.Rat).SetString(value)
	return ok && rat.Sign() == 0
}

// isPositiveMinor reports whether a Rial decimal string is greater than zero.
func isPositiveMinor(value string) bool {
	amount, ok := new(big.Int).SetString(strings.TrimSpace(value), 10)
	return ok && amount.Sign() > 0
}

// optionalJSONString reads a JSON string or null. null reads as the empty
// string, which callers treat as "clear".
func optionalJSONString(raw json.RawMessage) (string, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

// uuidText returns the canonical text of an optional id, or nil.
func uuidText(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	value := id.String()
	return &value
}

// activeAccount parses an optional account_id and checks that the account
// exists, is an active bank account, and belongs to the caller's organization.
// Its site is checked by the caller with requireAccountIDSiteAccess or
// requireAccountChange. A blank value means no account and returns nil
// without a store call.
func (h Handler) activeAccount(c fiber.Ctx, raw string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "invalid account_id")
	}
	account, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil || !account.IsActive || (account.Kind != KindBankAccount && account.Kind != KindBankCard) {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "account account is unavailable")
	}
	return &id, nil
}

// activeProvider is activeAccount for provider_id.
func (h Handler) activeProvider(c fiber.Ctx, raw string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidProviderID, "invalid provider_id")
	}
	provider, err := h.Store.Provider(c.Context(), id)
	if err != nil || !provider.IsActive {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ProviderUnavailable, "provider is unavailable")
	}
	return &id, nil
}

func validDecimal(value string, maxIntegerDigits, maxFractionDigits int) bool {
	if value == "" {
		return false
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || len(parts[0]) == 0 || len(parts[0]) > maxIntegerDigits {
		return false
	}
	for _, digit := range parts[0] {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	if len(parts) == 2 {
		if len(parts[1]) == 0 || len(parts[1]) > maxFractionDigits {
			return false
		}
		for _, digit := range parts[1] {
			if digit < '0' || digit > '9' {
				return false
			}
		}
	}
	return true
}
func validUnit(unit string) bool {
	switch unit {
	case "kg", "g", "l", "ml", "count", "pack":
		return true
	}
	return false
}

func validQuantity(value, unit string) bool {
	quantity, ok := new(big.Rat).SetString(value)
	return ok && quantity.Sign() > 0 && validDecimal(value, 14, 6) && validUnit(unit)
}

func optionalTrim(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func cleanFilename(value string) string {
	value = filepath.Base(strings.ReplaceAll(value, "\\", "/"))
	value = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, value))
	if value == "" || value == "." {
		return "expense"
	}
	runes := []rune(value)
	if len(runes) > 255 {
		value = string(runes[len(runes)-255:])
	}
	return value
}

func spreadsheetSafe(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

// checkExpectedVersion refuses an expected_version that cannot be a version.
func checkExpectedVersion(value *int) error {
	if value != nil && *value < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "expected_version must be a positive integer")
	}
	return nil
}

// revisionError maps the history errors onto the HTTP envelope; every other
// error goes through paymentError, which already names the expense and version
// failures a restore can meet.
func revisionError(err error, fallback string) error {
	if errors.Is(err, ErrRevisionNotFound) {
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseRevisionNotFound, err.Error())
	}
	return paymentError(err, fallback)
}

// revisionNumber reads the :revision path parameter, which is a positive integer.
func revisionNumber(c fiber.Ctx) (int, error) {
	value, err := strconv.Atoi(c.Params("revision"))
	if err != nil || value < 1 {
		return 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid revision number")
	}
	return value, nil
}

// listRevisions returns one page of a expense's version history, newest first.
func (h Handler) listRevisions(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid expense ID")
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermFinanceHistoryRead); err != nil {
		return err
	}
	return h.respondRevisionList(c, id, isPayrollExpense(current))
}

// listEntryRevisions returns one page of an entry's version history, newest first.
func (h Handler) listEntryRevisions(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireEntryHistoryPermission(c.Context(), current, identity.PermFinanceHistoryRead); err != nil {
		return err
	}
	return h.respondRevisionList(c, id, isPayrollEntry(current))
}

func (h Handler) respondRevisionList(c fiber.Ctx, id uuid.UUID, payrollDoc bool) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	items, total, err := h.Store.ListRevisions(c.Context(), id.String(), page.PageSize, page.Offset())
	if err != nil {
		return revisionError(err, "unable to load expense history")
	}
	for i := range items {
		items[i] = maskRevisionForCaller(c.Context(), items[i], payrollDoc)
	}
	return c.JSON(pagination.Result[Revision]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

// getRevision returns one revision with its details and snapshot.
func (h Handler) getRevision(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid expense ID")
	}
	revision, err := revisionNumber(c)
	if err != nil {
		return err
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermFinanceHistoryRead); err != nil {
		return err
	}
	return h.respondRevisionDetail(c, id, revision, isPayrollExpense(current))
}

// getEntryRevision returns one entry revision with its details and snapshot.
func (h Handler) getEntryRevision(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	revision, err := revisionNumber(c)
	if err != nil {
		return err
	}
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireEntryHistoryPermission(c.Context(), current, identity.PermFinanceHistoryRead); err != nil {
		return err
	}
	return h.respondRevisionDetail(c, id, revision, isPayrollEntry(current))
}

func (h Handler) respondRevisionDetail(c fiber.Ctx, id uuid.UUID, revision int, payrollDoc bool) error {
	item, err := h.Store.Revision(c.Context(), id.String(), revision)
	if err != nil {
		return revisionError(err, "unable to load expense revision")
	}
	return c.JSON(maskRevisionForCaller(c.Context(), item, payrollDoc))
}

func parseRestoreInput(c fiber.Ctx, invalidIDMsg string) (uuid.UUID, int, *int, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, 0, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, invalidIDMsg)
	}
	revision, err := revisionNumber(c)
	if err != nil {
		return uuid.Nil, 0, nil, err
	}
	var request struct {
		ExpectedVersion *int `json:"expected_version"`
	}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return uuid.Nil, 0, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid restore body")
		}
	}
	if err := checkExpectedVersion(request.ExpectedVersion); err != nil {
		return uuid.Nil, 0, nil, err
	}
	return id, revision, request.ExpectedVersion, nil
}

func (h Handler) buildRestoreEdit(c fiber.Ctx, id uuid.UUID, revision int) (ExpenseUpdate, error) {
	target, err := h.Store.Revision(c.Context(), id.String(), revision)
	if err != nil {
		return ExpenseUpdate{}, revisionError(err, "unable to load expense revision")
	}
	snapshot, err := snapshotFromMap(target.Snapshot)
	if err != nil {
		return ExpenseUpdate{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to restore expense revision")
	}
	edit, err := updateFromSnapshot(snapshot)
	if err != nil {
		return ExpenseUpdate{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to restore expense revision")
	}
	if !edit.IsTransfer {
		if _, hasCounterparty := target.Snapshot["counterparty_party_id"]; !hasCounterparty && edit.ProviderID != nil {
			edit.SetCounterpartyPartyID = false
		}
	}
	return edit, nil
}

// restoreRevision makes the expense match an earlier revision. The restored
// values pass the same checks an edit gets, then the store applies them under
// the expense lock. The response is the expense after the restore.
func (h Handler) restoreRevision(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, revision, expectedVersion, err := parseRestoreInput(c, "invalid expense ID")
	if err != nil {
		return err
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermFinanceHistoryRestore); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	edit, err := h.buildRestoreEdit(c, id, revision)
	if err != nil {
		return err
	}
	if !sameOptionalUUID(current.SiteID, uuidText(edit.SiteID)) {
		if err := requireSitePermission(c.Context(), uuidText(edit.SiteID), identity.PermFinanceHistoryRestore); err != nil {
			return err
		}
		if err := h.validateSiteExists(c.Context(), edit.SiteID); err != nil {
			return err
		}
	}
	if err := h.checkRestoredEdit(c, edit, current); err != nil {
		return err
	}
	err = h.Store.RestoreRevision(c.Context(), RestoreInput{
		ExpenseID: id, Revision: revision, ExpectedVersion: expectedVersion,
		Actor: identity.Subject(c), Edit: edit,
	})
	if err != nil {
		return revisionError(err, "unable to restore expense revision")
	}
	updated, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), updated)))
}

// restoreEntryRevision makes an entry (out, in, or transfer) match an earlier
// revision and returns the updated Entry read model.
func (h Handler) restoreEntryRevision(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, revision, expectedVersion, err := parseRestoreInput(c, "invalid entry ID")
	if err != nil {
		return err
	}
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireEntryHistoryPermission(c.Context(), current, identity.PermFinanceHistoryRestore); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	if current.Type != EntryTypeOut && current.Type != EntryTypeIn && current.Type != EntryTypeTransfer {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTypeNotAllowed, "entry type cannot be restored")
	}
	edit, err := h.buildRestoreEdit(c, id, revision)
	if err != nil {
		return err
	}
	if !edit.IsTransfer {
		if edit.SiteID != nil && len(edit.Allocations) > 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "cannot combine site_id with entry-level allocations")
		}
		if !sameOptionalUUID(current.SiteID, uuidText(edit.SiteID)) {
			if err := requireSitePermission(c.Context(), uuidText(edit.SiteID), identity.PermFinanceHistoryRestore); err != nil {
				return err
			}
			if err := h.validateSiteExists(c.Context(), edit.SiteID); err != nil {
				return err
			}
		}
		for _, alloc := range edit.Allocations {
			siteUUID, parseErr := uuid.Parse(strings.TrimSpace(alloc.SiteID))
			if parseErr != nil || siteUUID == uuid.Nil {
				return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "allocation site_id must be a UUID")
			}
			siteStr := siteUUID.String()
			if err := requireSitePermission(c.Context(), &siteStr, identity.PermFinanceHistoryRestore); err != nil {
				return err
			}
			if err := h.validateSiteExists(c.Context(), &siteUUID); err != nil {
				return err
			}
		}
	}
	if err := h.checkRestoredEntryEdit(c, edit, current); err != nil {
		return err
	}
	err = h.Store.RestoreRevision(c.Context(), RestoreInput{
		ExpenseID: id, Revision: revision, ExpectedVersion: expectedVersion,
		Actor: identity.Subject(c), Edit: edit,
	})
	if err != nil {
		return revisionError(err, "unable to restore entry revision")
	}
	updated, err := h.findEntry(c)
	if err != nil {
		return err
	}
	return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), updated)))
}

// checkRestoredEntryEdit applies the restored-edit checks for entries of any
// restorable type (out, in, or transfer).
func (h Handler) checkRestoredEntryEdit(c fiber.Ctx, edit ExpenseUpdate, current Entry) error {
	if edit.IsTransfer {
		if edit.AccountID == nil || edit.ToMoneyAccountID == nil || *edit.AccountID == *edit.ToMoneyAccountID {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "money_account_id and to_money_account_id must be distinct active accounts")
		}
		curFrom := canonicalOptionalUUID(current.AccountID)
		if curFrom == nil || *curFrom != edit.AccountID.String() {
			acc, err := h.requireTransferAccount(c, *edit.AccountID)
			if err != nil {
				return err
			}
			if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceHistoryRestore); err != nil {
				return err
			}
		}
		curTo := canonicalOptionalUUID(current.ToMoneyAccountID)
		if curTo == nil || *curTo != edit.ToMoneyAccountID.String() {
			acc, err := h.requireTransferAccount(c, *edit.ToMoneyAccountID)
			if err != nil {
				return err
			}
			if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceHistoryRestore); err != nil {
				return err
			}
		}
		if err := validateExpenseFields(c.Context(), h.Store, h.Items, edit.Extras, nil); err != nil {
			return expenseFieldError(err)
		}
		return nil
	}

	categoryID, err := uuid.Parse(edit.CategoryID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid category_id")
	}
	currentCat := canonicalOptionalUUID(current.CategoryID)
	if currentCat == nil || categoryID.String() != *currentCat {
		if active, err := h.Store.CategoryActive(c.Context(), categoryID); err != nil || !active {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
	}
	currentAccount := canonicalOptionalUUID(current.AccountID)
	if edit.AccountID != nil && (currentAccount == nil || *currentAccount != edit.AccountID.String()) {
		if _, err := h.requireActiveMoneyAccountForEntry(c, edit.AccountID.String(), identity.PermFinanceHistoryRestore); err != nil {
			return err
		}
	}
	currentProvider := canonicalOptionalUUID(current.ProviderID)
	if edit.ProviderID != nil && (currentProvider == nil || *currentProvider != edit.ProviderID.String()) {
		if _, err := h.activeProvider(c, edit.ProviderID.String()); err != nil {
			return err
		}
	}
	currentCP := canonicalOptionalUUID(current.CounterpartyPartyID)
	if edit.CounterpartyPartyID != nil && (currentCP == nil || *currentCP != edit.CounterpartyPartyID.String()) {
		if err := h.validatePartyExists(c.Context(), edit.CounterpartyPartyID); err != nil {
			return err
		}
	}
	currentPerson := canonicalOptionalUUID(current.PersonPartyID)
	if edit.PersonPartyID != nil && (currentPerson == nil || *currentPerson != edit.PersonPartyID.String()) {
		if err := h.validatePartyExists(c.Context(), edit.PersonPartyID); err != nil {
			return err
		}
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, edit.Extras, edit.Lines); err != nil {
		return expenseFieldError(err)
	}
	if cat, catErr := h.Store.Category(c.Context(), categoryID); catErr == nil && cat.Nature == NatureOwner {
		effPerson := edit.PersonPartyID
		effCounterparty := edit.CounterpartyPartyID
		if effCounterparty == nil {
			effCounterparty = edit.ProviderID
		}
		if err := h.validateOwnerEntryParty(c.Context(), cat.Nature, effPerson, effCounterparty); err != nil {
			return err
		}
	}
	return nil
}

// checkRestoredEdit applies to a restored snapshot the checks an ordinary edit
// gets: the category, account and provider must still be active, a expense with
// recorded payments keeps a account, and extras and lines pass the field rules.
func (h Handler) checkRestoredEdit(c fiber.Ctx, edit ExpenseUpdate, current Expense) error {
	categoryID, err := uuid.Parse(edit.CategoryID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid category_id")
	}
	// A reference the expense already points at stays valid even when it was
	// deactivated since; only a reference the restore brings back must be active.
	if categoryID.String() != canonicalUUID(current.CategoryID) {
		if active, err := h.Store.CategoryActive(c.Context(), categoryID); err != nil || !active {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
	}
	currentAccount := canonicalOptionalUUID(current.AccountID)
	currentProvider := canonicalOptionalUUID(current.ProviderID)
	if edit.AccountID != nil {
		if currentAccount == nil || *currentAccount != edit.AccountID.String() {
			if _, err := h.activeAccount(c, edit.AccountID.String()); err != nil {
				return err
			}
			if err := h.requireAccountIDSiteAccess(c.Context(), edit.AccountID, identity.PermFinanceHistoryRestore); err != nil {
				return err
			}
		}
	} else if isPositiveMinor(current.PaidMinorUnits) {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, errExpenseAccountRequired.Error())
	}
	if edit.ProviderID != nil && (currentProvider == nil || *currentProvider != edit.ProviderID.String()) {
		if _, err := h.activeProvider(c, edit.ProviderID.String()); err != nil {
			return err
		}
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, edit.Extras, edit.Lines); err != nil {
		return expenseFieldError(err)
	}
	if cat, catErr := h.Store.Category(c.Context(), categoryID); catErr == nil && cat.Nature == NatureOwner {
		effPerson := edit.PersonPartyID
		effCounterparty := edit.CounterpartyPartyID
		if effCounterparty == nil {
			effCounterparty = edit.ProviderID
		}
		if err := h.validateOwnerEntryParty(c.Context(), cat.Nature, effPerson, effCounterparty); err != nil {
			return err
		}
	}
	return nil
}
