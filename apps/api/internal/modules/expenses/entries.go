package expenses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	EntryTypeIn         = "in"
	EntryTypeOut        = "out"
	EntryTypeTransfer   = "transfer"
	EntryTypeOpening    = "opening"
	EntryTypeAdjustment = "adjustment"
	EntryTypeReversal   = "reversal"
)

// EntryAllocation splits an entry or line across sites using basis points (sum = 10000).
type EntryAllocation struct {
	ID          string  `json:"id,omitempty"`
	SiteID      string  `json:"site_id"`
	SiteName    *string `json:"site_name,omitempty"`
	BasisPoints int     `json:"basis_points"`
}

// Entry is the unified money entry read model spanning in, out, transfer,
// opening, adjustment, and reversal records.
type Entry struct {
	ID                   string             `json:"id"`
	Type                 string             `json:"type"`
	AdjustmentDirection  *string            `json:"adjustment_direction,omitempty"`
	Title                *string            `json:"title"`
	CategoryID           *string            `json:"category_id"`
	CategoryNameFA       *string            `json:"category_name_fa,omitempty"`
	CategoryNameEN       *string            `json:"category_name_en,omitempty"`
	Nature               *CategoryNature    `json:"nature,omitempty"`
	CurrencyCode         string             `json:"currency_code"`
	CurrencyLabel        string             `json:"currency_label"`
	DenominationCode     string             `json:"denomination_code"`
	EnteredAmount        string             `json:"entered_amount"`
	AmountMinorUnits     string             `json:"amount_minor_units"`
	AmountRemainingUnits string             `json:"amount_remaining_units"`
	AmountPaidUnits      string             `json:"amount_paid_units"`
	Quantity             *string            `json:"quantity"`
	QuantityUnit         *string            `json:"quantity_unit"`
	Notes                *string            `json:"notes"`
	ReferenceNo          *string            `json:"reference_no"`
	OccurredAt           time.Time          `json:"occurred_at"`
	PurchaseAt           time.Time          `json:"purchase_at"`
	PeriodFrom           *string            `json:"period_from"`
	PeriodTo             *string            `json:"period_to"`
	DueOn                *string            `json:"due_on"`
	Status               string             `json:"status"`
	PaymentStatus        string             `json:"payment_status"`
	RecordStatus         string             `json:"record_status"`
	Version              int                `json:"version"`
	AccountID            *string            `json:"account_id"`
	AccountName          *string            `json:"account_name"`
	MoneyAccountID       *string            `json:"money_account_id"`
	MoneyAccountName     *string            `json:"money_account_name"`
	ToMoneyAccountID     *string            `json:"to_money_account_id"`
	ToMoneyAccountName   *string            `json:"to_money_account_name"`
	ProviderID           *string            `json:"provider_id"`
	ProviderName         *string            `json:"provider_name"`
	CounterpartyPartyID  *string            `json:"counterparty_party_id"`
	CounterpartyName     *string            `json:"counterparty_name"`
	PersonPartyID        *string            `json:"person_party_id"`
	PersonName           *string            `json:"person_name"`
	SiteID               *string            `json:"site_id"`
	SourceModule         *string            `json:"source_module,omitempty"`
	SourceType           *string            `json:"source_type,omitempty"`
	SourceID             *string            `json:"source_id,omitempty"`
	SourceVersion        *string            `json:"source_version,omitempty"`
	Extras               map[string]any     `json:"extras,omitempty"`
	Lines                []ExpenseLine      `json:"lines,omitempty"`
	Allocations          []EntryAllocation  `json:"allocations,omitempty"`
	Payments             []EntryPayment     `json:"payments,omitempty"`
	Installments         []EntryInstallment `json:"installments,omitempty"`
	RecordedBySubject    string             `json:"recorded_by_subject"`
	RecordedByName       string             `json:"recorded_by_name"`
	UploaderSubject      string             `json:"uploader_subject"`
	UploaderName         string             `json:"uploader_name"`
	OriginalFilename     *string            `json:"original_filename"`
	MediaType            *string            `json:"media_type"`
	FileSize             *int64             `json:"file_size"`
	Attachments          []Attachment       `json:"attachments,omitzero"`
	AttachmentCount      int                `json:"attachment_count"`
	HasReceipt           bool               `json:"has_receipt"`
	Valuations           []Valuation        `json:"valuations"`
	RecordedAt           time.Time          `json:"recorded_at"`
	CreatedAt            time.Time          `json:"created_at"`
	VoidedAt             *time.Time         `json:"voided_at,omitempty"`
	VoidedBySubject      *string            `json:"voided_by_subject,omitempty"`
	VoidReason           *string            `json:"void_reason,omitempty"`
	AllowedActions       []string           `json:"allowed_actions"`

	// PayableReductionMinorUnits is the received shortfall the payable subtracts from the total (#674). Never exposed.
	PayableReductionMinorUnits string `json:"-"`

	fromAccountSiteID *string
	toAccountSiteID   *string
}

// EntryInsert holds validated inputs to create an in/out entry.
type EntryInsert struct {
	ID                  uuid.UUID
	Type                string
	Title               *string
	CategoryID          uuid.UUID
	EnteredAmount       string
	AmountMinorUnits    string
	Quantity            *string
	QuantityUnit        *string
	Notes               *string
	ReferenceNo         *string
	OccurredAt          time.Time
	PeriodFrom          *time.Time
	PeriodTo            *time.Time
	DueOn               *time.Time
	AccountID           *uuid.UUID
	ProviderID          *uuid.UUID
	CounterpartyPartyID *uuid.UUID
	PersonPartyID       *uuid.UUID
	SiteID              *uuid.UUID
	UploaderSubject     string
	OriginalFilename    *string
	MediaType           *string
	FileSize            *int64
	ObjectKey           *string
	SHA256              *string
	AttachmentKind      string
	AttachmentCaption   *string
	Extras              map[string]any
	Lines               []ExpenseLine
	Allocations         []EntryAllocation
	Installments        []EntryInstallmentRowInput
	ImmediatePayment    *ImmediateEntryPaymentInput
	// Source is set when People posts the entry (payslip approval).
	Source *EntrySource
}

// TransferInsert holds validated inputs to create a transfer between two org money accounts.
type TransferInsert struct {
	ID               uuid.UUID
	Title            *string
	Notes            *string
	EnteredAmount    string
	AmountMinorUnits string
	OccurredAt       time.Time
	MoneyAccountID   uuid.UUID
	ToMoneyAccountID uuid.UUID
	UploaderSubject  string
	Extras           map[string]any
}

// EntryUpdate applies a versioned update to an existing posted entry.
type EntryUpdate struct {
	ID                  uuid.UUID
	ExpectedVersion     int
	Actor               string
	IsTransfer          bool
	Title               *string
	CategoryID          *uuid.UUID
	EnteredAmount       string
	AmountMinorUnits    string
	Quantity            *string
	QuantityUnit        *string
	Notes               *string
	SetReferenceNo      bool
	ReferenceNo         *string
	OccurredAt          time.Time
	SetPeriodFrom       bool
	PeriodFrom          *time.Time
	SetPeriodTo         bool
	PeriodTo            *time.Time
	SetDueOn            bool
	DueOn               *time.Time
	SetAccount          bool
	AccountID           *uuid.UUID
	SetToAccount        bool
	ToMoneyAccountID    *uuid.UUID
	SetProviderID       bool
	ProviderID          *uuid.UUID
	SetCounterparty     bool
	CounterpartyPartyID *uuid.UUID
	SetPerson           bool
	PersonPartyID       *uuid.UUID
	SetSiteID           bool
	SiteID              *uuid.UUID
	Extras              map[string]any
	SetExtras           bool
	Lines               []ExpenseLine
	SetLines            bool
	Allocations         []EntryAllocation
	SetAllocations      bool
	Installments        []EntryInstallmentRowInput
	SetInstallments     bool
}

func (h Handler) listEntries(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	filter, err := entryListFilterFromQuery(c)
	if err != nil {
		return err
	}
	if rawRole := strings.ToLower(strings.TrimSpace(c.Query("party_role"))); rawRole != "" {
		if roleReader, ok := h.Parties.(interface {
			PartyIDsByRole(context.Context, PartyRole) ([]uuid.UUID, error)
		}); ok {
			ids, err := roleReader.PartyIDsByRole(c.Context(), PartyRole(rawRole))
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to filter by party_role")
			}
			filter.PartyRoleIDs = ids
			filter.PartyRoleResolved = true
		}
	}
	filter.Scope = scope
	sortKey, err := expenseSortKey(c.Query("sort"))
	if err != nil {
		return err
	}
	filter.SortKey = sortKey
	filter.Ranked = filter.Search != nil && expenseSorts[sortKey].ranked
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()
	total, err := h.Store.CountEntries(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count entries")
	}
	items, err := h.Store.ListEntries(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list entries")
	}
	items = maskEntriesForCaller(c.Context(), h.populateEntriesAllowedActions(c.Context(), items))
	return c.JSON(pagination.Result[Entry]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

func (h Handler) findEntry(c fiber.Ctx) (Entry, error) {
	item, err := h.Store.Entry(c.Context(), c.Params("id"))
	switch {
	case err == nil:
		return item, nil
	case errors.Is(err, errInvalidExpenseID):
		return Entry{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	case errors.Is(err, ErrExpenseNotFound):
		return Entry{}, apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "entry not found")
	default:
		return Entry{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load entry")
	}
}

func requireEntryReadAccess(c fiber.Ctx, item Entry) error {
	if item.Type == EntryTypeTransfer {
		return requireTransferSitesAccess(c.Context(), item.fromAccountSiteID, item.toAccountSiteID, item.UploaderSubject, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	}
	return requireSiteEntryAccess(c.Context(), item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
}

func requireTransferSitesAccess(ctx context.Context, fromSiteID, toSiteID *string, ownerSubject string, fullPerm, ownPerm authorization.Permission) error {
	if hasSitePermission(ctx, fromSiteID, fullPerm) && hasSitePermission(ctx, toSiteID, fullPerm) {
		return nil
	}
	if identity.HasAuthorization(ctx) &&
		hasSiteAnyPermission(ctx, fromSiteID, fullPerm, ownPerm) &&
		hasSiteAnyPermission(ctx, toSiteID, fullPerm, ownPerm) {
		if ownerSubject == identity.ContextSubject(ctx) {
			return nil
		}
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "entry not found")
	}
	var scopes []authorization.Scope
	scopes = append(scopes, siteScopesForID(fromSiteID)...)
	scopes = append(scopes, siteScopesForID(toSiteID)...)
	return identity.ContextForbiddenAnyError(ctx, scopes, fullPerm, ownPerm)
}

func (h Handler) getEntry(c fiber.Ctx) error {
	item, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireEntryReadAccess(c, item); err != nil {
		return err
	}
	return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), item)))
}

type createEntryRequest struct {
	Type                string                   `json:"type"`
	Title               *string                  `json:"title"`
	CategoryID          string                   `json:"category_id"`
	Amount              string                   `json:"amount"`
	Quantity            *string                  `json:"quantity"`
	QuantityUnit        *string                  `json:"quantity_unit"`
	Notes               *string                  `json:"notes"`
	ReferenceNo         *string                  `json:"reference_no"`
	OccurredAt          *string                  `json:"occurred_at"`
	PeriodFrom          *string                  `json:"period_from"`
	PeriodTo            *string                  `json:"period_to"`
	DueOn               *string                  `json:"due_on"`
	AccountID           *string                  `json:"account_id"`
	MoneyAccountID      *string                  `json:"money_account_id"`
	ProviderID          *string                  `json:"provider_id"`
	CounterpartyPartyID *string                  `json:"counterparty_party_id"`
	PersonPartyID       *string                  `json:"person_party_id"`
	SiteID              *string                  `json:"site_id"`
	Extras              json.RawMessage          `json:"extras"`
	Lines               json.RawMessage          `json:"lines"`
	Allocations         json.RawMessage          `json:"allocations"`
	Installments        []EntryInstallmentInput  `json:"installments"`
	Payment             *immediatePaymentRequest `json:"payment"`
}

func (h Handler) parseCreateEntryPayload(c fiber.Ctx) (createEntryRequest, *parsedAttachmentUpload, error) {
	var request createEntryRequest
	if !isMultipartRequest(c) {
		if err := c.Bind().Body(&request); err != nil {
			return request, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid entry body")
		}
		return request, nil, nil
	}

	var attachment *parsedAttachmentUpload
	if fileHeader, formErr := c.FormFile("file"); formErr == nil && fileHeader != nil {
		upload, err := h.parseAttachmentUpload(c, AttachmentOwnerEntry)
		if err != nil {
			return request, nil, err
		}
		attachment = &upload
	}

	form, err := c.MultipartForm()
	if err != nil {
		return request, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid multipart form")
	}
	field := func(name string) (string, bool) {
		if form == nil {
			return "", false
		}
		vals, ok := form.Value[name]
		if !ok || len(vals) == 0 {
			return "", false
		}
		return vals[0], true
	}
	optStr := func(name string) *string {
		v, ok := field(name)
		if !ok {
			return nil
		}
		return &v
	}
	if v, ok := field("type"); ok {
		request.Type = v
	}
	if v, ok := field("category_id"); ok {
		request.CategoryID = v
	}
	if v, ok := field("amount"); ok {
		request.Amount = v
	}
	request.Title = optStr("title")
	request.Quantity = optStr("quantity")
	request.QuantityUnit = optStr("quantity_unit")
	request.Notes = optStr("notes")
	request.ReferenceNo = optStr("reference_no")
	request.OccurredAt = optStr("occurred_at")
	request.PeriodFrom = optStr("period_from")
	request.PeriodTo = optStr("period_to")
	request.DueOn = optStr("due_on")
	request.AccountID = optStr("account_id")
	request.MoneyAccountID = optStr("money_account_id")
	request.ProviderID = optStr("provider_id")
	request.CounterpartyPartyID = optStr("counterparty_party_id")
	request.PersonPartyID = optStr("person_party_id")
	request.SiteID = optStr("site_id")
	if v, ok := field("extras"); ok && strings.TrimSpace(v) != "" {
		request.Extras = json.RawMessage(v)
	}
	if v, ok := field("lines"); ok && strings.TrimSpace(v) != "" {
		request.Lines = json.RawMessage(v)
	}
	if v, ok := field("allocations"); ok && strings.TrimSpace(v) != "" {
		request.Allocations = json.RawMessage(v)
	}
	if v, ok := field("installments"); ok {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" && trimmed != "null" {
			var inst []EntryInstallmentInput
			if err := json.Unmarshal([]byte(trimmed), &inst); err != nil {
				return request, nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "invalid installments body")
			}
			request.Installments = inst
		}
	}
	if v, ok := field("payment"); ok {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" && trimmed != "null" {
			var pay immediatePaymentRequest
			if err := json.Unmarshal([]byte(trimmed), &pay); err != nil {
				return request, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment body")
			}
			request.Payment = &pay
		}
	}
	return request, attachment, nil
}

func (h Handler) createEntry(c fiber.Ctx) error {
	request, attachment, err := h.parseCreateEntryPayload(c)
	if err != nil {
		return err
	}
	in, err := h.prepareEntry(c, request, attachment != nil)
	if err != nil {
		return respondAmountLimit(c, err)
	}

	var (
		storedKey, origFilename, attMediaType, sha256Sum, attCaption *string
		fileSize                                                     *int64
		attKind                                                      string
	)
	if attachment != nil {
		key, cleanName, mType, size, uploadErr := h.uploadDraftFile(c.Context(), attachment.filename, attachment.mediaType, attachment.contents)
		if uploadErr != nil {
			return draftStoreError(c, uploadErr, "unable to check storage limit")
		}
		sum := attachment.sha256
		storedKey, origFilename, attMediaType, fileSize, sha256Sum = &key, &cleanName, &mType, &size, &sum
		attKind = attachment.kind
		attCaption = attachment.caption
	}
	persisted := false
	defer func() {
		if !persisted {
			h.deleteObjectBestEffort(c.Context(), storedKey)
		}
	}()

	in.OriginalFilename, in.MediaType, in.FileSize = origFilename, attMediaType, fileSize
	in.ObjectKey, in.SHA256 = storedKey, sha256Sum
	in.AttachmentKind, in.AttachmentCaption = attKind, attCaption
	entryID := in.ID
	if err := h.Store.InsertEntry(c.Context(), in); err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		return paymentError(err, "unable to save entry")
	}
	persisted = true
	created, err := h.Store.Entry(c.Context(), entryID.String())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load created entry")
	}
	return c.Status(fiber.StatusCreated).JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), created)))
}

func (h Handler) createTransfer(c fiber.Ctx) error {
	var request struct {
		MoneyAccountID   string          `json:"money_account_id"`
		ToMoneyAccountID string          `json:"to_money_account_id"`
		Amount           string          `json:"amount"`
		OccurredAt       *string         `json:"occurred_at"`
		Title            *string         `json:"title"`
		Notes            *string         `json:"notes"`
		CategoryID       *string         `json:"category_id"`
		ProviderID       *string         `json:"provider_id"`
		CounterpartyID   *string         `json:"counterparty_party_id"`
		PersonPartyID    *string         `json:"person_party_id"`
		SiteID           *string         `json:"site_id"`
		Extras           json.RawMessage `json:"extras"`
		Lines            json.RawMessage `json:"lines"`
		Allocations      json.RawMessage `json:"allocations"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid transfer body")
	}
	if hasNonEmptyString(request.CategoryID) || hasNonEmptyString(request.ProviderID) ||
		hasNonEmptyString(request.CounterpartyID) || hasNonEmptyString(request.PersonPartyID) ||
		hasNonEmptyString(request.SiteID) || hasJSONElements(request.Lines) || hasJSONElements(request.Allocations) {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "transfers cannot carry category, counterparty, person, site, lines, or allocations")
	}
	fromID, err := uuid.Parse(strings.TrimSpace(request.MoneyAccountID))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "valid money_account_id is required")
	}
	toID, err := uuid.Parse(strings.TrimSpace(request.ToMoneyAccountID))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "valid to_money_account_id is required")
	}
	if fromID == toID {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "money_account_id and to_money_account_id must be distinct accounts")
	}
	fromAcc, err := h.requireTransferAccount(c, fromID)
	if err != nil {
		return err
	}
	toAcc, err := h.requireTransferAccount(c, toID)
	if err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), fromAcc.SiteID, identity.PermFinanceTransfersRecord); err != nil {
		return err
	}
	if err := requireSitePermission(c.Context(), toAcc.SiteID, identity.PermFinanceTransfersRecord); err != nil {
		return err
	}
	minorUnits, err := toMinorUnits(strings.TrimSpace(request.Amount))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}
	occurredAt, err := parseEntryOccurredAtOptional(request.OccurredAt)
	if err != nil {
		return err
	}
	title := optionalTrim(derefString(request.Title))
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
	}
	notes := optionalTrim(derefString(request.Notes))
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
	}
	extras, err := decodeOptionalJSONObject(request.Extras)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
	}
	entryID := uuid.New()
	if err := h.Store.InsertTransfer(c.Context(), TransferInsert{
		ID:               entryID,
		Title:            title,
		Notes:            notes,
		EnteredAmount:    strings.TrimSpace(request.Amount),
		AmountMinorUnits: minorUnits,
		OccurredAt:       occurredAt,
		MoneyAccountID:   fromID,
		ToMoneyAccountID: toID,
		UploaderSubject:  identity.Subject(c),
		Extras:           extras,
	}); err != nil {
		return paymentError(err, "unable to record transfer")
	}
	created, err := h.Store.Entry(c.Context(), entryID.String())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load created transfer")
	}
	return c.Status(fiber.StatusCreated).JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), created)))
}

func (h Handler) updateEntry(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	var request struct {
		Type                *string         `json:"type"`
		Title               *string         `json:"title"`
		CategoryID          *string         `json:"category_id"`
		Amount              *string         `json:"amount"`
		Quantity            *string         `json:"quantity"`
		QuantityUnit        *string         `json:"quantity_unit"`
		Notes               *string         `json:"notes"`
		ReferenceNo         json.RawMessage `json:"reference_no"`
		OccurredAt          *string         `json:"occurred_at"`
		PeriodFrom          json.RawMessage `json:"period_from"`
		PeriodTo            json.RawMessage `json:"period_to"`
		DueOn               json.RawMessage `json:"due_on"`
		AccountID           json.RawMessage `json:"account_id"`
		MoneyAccountID      json.RawMessage `json:"money_account_id"`
		ToMoneyAccountID    json.RawMessage `json:"to_money_account_id"`
		ProviderID          json.RawMessage `json:"provider_id"`
		CounterpartyPartyID json.RawMessage `json:"counterparty_party_id"`
		PersonPartyID       json.RawMessage `json:"person_party_id"`
		SiteID              json.RawMessage `json:"site_id"`
		Extras              json.RawMessage `json:"extras"`
		Lines               json.RawMessage `json:"lines"`
		Allocations         json.RawMessage `json:"allocations"`
		Installments        json.RawMessage `json:"installments"`
		ExpectedVersion     *int            `json:"expected_version"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid entry body")
	}
	if request.ExpectedVersion == nil || *request.ExpectedVersion < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "expected_version is required and must be a positive integer")
	}
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	if request.Type != nil && strings.TrimSpace(*request.Type) != current.Type {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryTypeImmutable, "entry type cannot be changed after posting")
	}

	title := current.Title
	if request.Title != nil {
		title = optionalTrim(*request.Title)
	}
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
	}
	enteredAmount := current.EnteredAmount
	minorUnits := current.AmountMinorUnits
	if request.Amount != nil {
		enteredAmount = strings.TrimSpace(*request.Amount)
		minorUnits, err = toMinorUnits(enteredAmount)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
		}
	}
	notes := current.Notes
	if request.Notes != nil {
		notes = optionalTrim(*request.Notes)
	}
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
	}
	setReferenceNo := len(request.ReferenceNo) > 0
	var referenceNo *string
	if setReferenceNo {
		rawRef, refErr := optionalJSONString(request.ReferenceNo)
		if refErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidReferenceNo, "reference_no must be a string or null")
		}
		referenceNo, err = normalizeReferenceNo(&rawRef)
		if err != nil {
			return err
		}
	}
	setInstallments := len(request.Installments) > 0
	var installments []EntryInstallmentRowInput
	if setInstallments {
		trimmed := strings.TrimSpace(string(request.Installments))
		if trimmed != "null" {
			var instInputs []EntryInstallmentInput
			if err := json.Unmarshal(request.Installments, &instInputs); err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInstallmentsInvalid, "installments must be an array")
			}
			installments, err = validateInstallments(instInputs, minorUnits)
			if err != nil {
				return err
			}
		}
	}
	occurredAt := current.OccurredAt
	if request.OccurredAt != nil {
		occurredAt, err = parseEntryOccurredAtRequired(*request.OccurredAt)
		if err != nil {
			return err
		}
	}
	setExtras := len(request.Extras) > 0
	var extras map[string]any
	if setExtras {
		extras, err = decodeOptionalJSONObject(request.Extras)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
		}
	}

	if current.Type == EntryTypeTransfer {
		if err := requireTransferSitesAccess(c.Context(), current.fromAccountSiteID, current.toAccountSiteID, current.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
		if err := requireSitePermission(c.Context(), current.fromAccountSiteID, identity.PermFinanceTransfersRecord); err != nil {
			return err
		}
		if err := requireSitePermission(c.Context(), current.toAccountSiteID, identity.PermFinanceTransfersRecord); err != nil {
			return err
		}
		if request.CategoryID != nil || len(request.ProviderID) > 0 || len(request.CounterpartyPartyID) > 0 ||
			len(request.PersonPartyID) > 0 || len(request.SiteID) > 0 || len(request.Lines) > 0 || len(request.Allocations) > 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "transfers cannot carry category, counterparty, person, site, lines, or allocations")
		}
		fromAccStr := derefString(current.AccountID)
		setAccount := len(request.MoneyAccountID) > 0 || len(request.AccountID) > 0
		var newFromID *uuid.UUID
		if setAccount {
			raw := request.MoneyAccountID
			if len(raw) == 0 {
				raw = request.AccountID
			}
			sVal, err := optionalJSONString(raw)
			if err != nil || strings.TrimSpace(sVal) == "" {
				return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "money_account_id must be a valid UUID")
			}
			parsed, err := uuid.Parse(strings.TrimSpace(sVal))
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "money_account_id must be a valid UUID")
			}
			acc, err := h.requireTransferAccount(c, parsed)
			if err != nil {
				return err
			}
			if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceTransfersRecord); err != nil {
				return err
			}
			newFromID = &parsed
			fromAccStr = parsed.String()
		}
		toAccStr := derefString(current.ToMoneyAccountID)
		setToAccount := len(request.ToMoneyAccountID) > 0
		var newToID *uuid.UUID
		if setToAccount {
			sVal, err := optionalJSONString(request.ToMoneyAccountID)
			if err != nil || strings.TrimSpace(sVal) == "" {
				return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "to_money_account_id must be a valid UUID")
			}
			parsed, err := uuid.Parse(strings.TrimSpace(sVal))
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "to_money_account_id must be a valid UUID")
			}
			acc, err := h.requireTransferAccount(c, parsed)
			if err != nil {
				return err
			}
			if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceTransfersRecord); err != nil {
				return err
			}
			newToID = &parsed
			toAccStr = parsed.String()
		}
		if fromAccStr == toAccStr {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "money_account_id and to_money_account_id must be distinct accounts")
		}
		if err := h.Store.UpdateEntry(c.Context(), EntryUpdate{
			ID:               id,
			ExpectedVersion:  *request.ExpectedVersion,
			Actor:            identity.Subject(c),
			IsTransfer:       true,
			Title:            title,
			EnteredAmount:    enteredAmount,
			AmountMinorUnits: minorUnits,
			Notes:            notes,
			OccurredAt:       occurredAt,
			SetAccount:       setAccount,
			AccountID:        newFromID,
			SetToAccount:     setToAccount,
			ToMoneyAccountID: newToID,
			Extras:           extras,
			SetExtras:        setExtras,
		}); err != nil {
			return paymentError(err, "unable to update entry")
		}
		updated, err := h.findEntry(c)
		if err != nil {
			return err
		}
		return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), updated)))
	}

	// Standard in/out entry update.
	if err := requireSiteEntryAccess(c.Context(), current.SiteID, current.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	var catID *uuid.UUID
	var category ExpenseCategory
	if request.CategoryID != nil {
		parsedCat, err := uuid.Parse(strings.TrimSpace(*request.CategoryID))
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid category_id")
		}
		cat, err := h.Store.Category(c.Context(), parsedCat)
		if err != nil || !cat.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
		catID = &parsedCat
		category = cat
	} else if current.CategoryID != nil {
		parsedCat, err := uuid.Parse(*current.CategoryID)
		if err == nil {
			catID = &parsedCat
			if cat, catErr := h.Store.Category(c.Context(), parsedCat); catErr == nil {
				category = cat
			} else if !errors.Is(catErr, ErrExpenseCategoryNotFound) {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense category")
			}
		}
	}
	qty, unit, err := resolveUpdatedQuantity(current.Quantity, current.QuantityUnit, request.Quantity, request.QuantityUnit)
	if err != nil {
		return err
	}
	setPeriodFrom, periodFrom, setPeriodTo, periodTo, err := resolveUpdatedPeriod(current.PeriodFrom, current.PeriodTo, request.PeriodFrom, request.PeriodTo)
	if err != nil {
		return err
	}
	setDueOn := len(request.DueOn) > 0
	var dueOn *time.Time
	if setDueOn {
		raw, err := optionalJSONString(request.DueOn)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be YYYY-MM-DD or null")
		}
		if raw != "" {
			parsedDue, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be YYYY-MM-DD")
			}
			dueOn = &parsedDue
		}
	}
	setAccount := len(request.MoneyAccountID) > 0 || len(request.AccountID) > 0
	var accountID *uuid.UUID
	if setAccount {
		isMoneyAcc := len(request.MoneyAccountID) > 0
		rawMsg := request.MoneyAccountID
		if !isMoneyAcc {
			rawMsg = request.AccountID
		}
		raw, err := optionalJSONString(rawMsg)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "account_id must be a UUID or null")
		}
		if isMoneyAcc && strings.TrimSpace(raw) != "" {
			acc, accErr := h.lookupActiveMoneyAccount(c, raw)
			if accErr != nil {
				return accErr
			}
			parsedAcc, _ := uuid.Parse(acc.ID)
			accountID = &parsedAcc
		} else if accountID, err = h.activeAccount(c, raw); err != nil {
			return err
		}
		if err := h.requireAccountChange(c.Context(), current.AccountID, accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
	}
	setProvider, providerID, setCounterparty, counterpartyID, err := h.resolveUpdatedCounterparty(c, request.ProviderID, request.CounterpartyPartyID)
	if err != nil {
		return err
	}
	setPerson := len(request.PersonPartyID) > 0
	var personID *uuid.UUID
	if setPerson {
		raw, err := optionalJSONString(request.PersonPartyID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "person_party_id must be a UUID or null")
		}
		if raw != "" {
			personID, err = h.parseAndValidateParty(c.Context(), &raw, "invalid person_party_id")
			if err != nil {
				return err
			}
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
	setLines := len(request.Lines) > 0
	var lines []ExpenseLine
	if setLines {
		lines, err = h.parseAndValidateEntryLines(c, request.Lines)
		if err != nil {
			return err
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
	} else {
		lines = current.Lines
	}
	setAllocations := len(request.Allocations) > 0
	var allocs []EntryAllocation
	if setAllocations {
		allocs, err = h.parseAndValidateAllocations(c, request.Allocations)
		if err != nil {
			return err
		}
	} else {
		allocs = current.Allocations
	}
	effectiveSitePtr := current.SiteID
	if setSiteID {
		effectiveSitePtr = uuidText(siteID)
	}
	if effectiveSitePtr != nil && len(allocs) > 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "cannot combine site_id with entry-level allocations")
	}

	effectiveExtras := current.Extras
	if setExtras {
		effectiveExtras = extras
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, effectiveExtras, lines); err != nil {
		return expenseFieldError(err)
	}
	if category.ID != "" {
		effectiveCounterparty := (current.CounterpartyPartyID != nil && *current.CounterpartyPartyID != "") || (current.ProviderID != nil && *current.ProviderID != "")
		if setCounterparty && !setProvider {
			effectiveCounterparty = counterpartyID != nil
		} else if setProvider {
			effectiveCounterparty = providerID != nil || (setCounterparty && counterpartyID != nil)
		}
		effectivePerson := current.PersonPartyID != nil && *current.PersonPartyID != ""
		if setPerson {
			effectivePerson = personID != nil
		}
		effectivePeriodFrom := current.PeriodFrom != nil && *current.PeriodFrom != ""
		if setPeriodFrom {
			effectivePeriodFrom = periodFrom != nil
		}
		effectivePeriodTo := current.PeriodTo != nil && *current.PeriodTo != ""
		if setPeriodTo {
			effectivePeriodTo = periodTo != nil
		}
		if err := ValidateCategoryCoreFieldsUpdate(category.FieldToggles, CoreFieldPresence{
			Counterparty: effectiveCounterparty,
			Person:       effectivePerson,
			Site:         effectiveSitePtr != nil,
			ItemLines:    len(lines) > 0,
			Attachment:   current.AttachmentCount > 0,
			Period:       effectivePeriodFrom || effectivePeriodTo,
		}, CoreFieldPresence{
			Counterparty: (setCounterparty && counterpartyID != nil) || (setProvider && providerID != nil),
			Person:       setPerson && personID != nil,
			Site:         setSiteID && siteID != nil,
			ItemLines:    setLines && len(lines) > 0,
			Attachment:   false,
			Period:       (setPeriodFrom && periodFrom != nil) || (setPeriodTo && periodTo != nil),
		}); err != nil {
			return coreFieldToggleError(err)
		}
		if request.CategoryID != nil || setPerson || setCounterparty || setProvider {
			effPerson := parseUUIDPtr(current.PersonPartyID)
			if setPerson {
				effPerson = personID
			}
			effCounterparty := parseUUIDPtr(current.CounterpartyPartyID)
			if effCounterparty == nil {
				effCounterparty = parseUUIDPtr(current.ProviderID)
			}
			if setCounterparty || setProvider {
				effCounterparty = counterpartyID
			}
			if err := h.validateOwnerEntryParty(c.Context(), category.Nature, effPerson, effCounterparty); err != nil {
				return err
			}
		}
	}

	effectiveScopes := collectSiteScopes(parseUUIDPtr(effectiveSitePtr), allocs, lines)
	if !sameOptionalUUID(current.SiteID, effectiveSitePtr) && current.SiteID != nil && *current.SiteID != "" {
		effectiveScopes = append(effectiveScopes, identity.SiteScope(*current.SiteID))
	}
	if err := requireEntryWriteAmountLimitScopes(c.Context(), effectiveScopes, current.UploaderSubject, false, minorUnits); err != nil {
		return respondAmountLimit(c, err)
	}

	if err := h.Store.UpdateEntry(c.Context(), EntryUpdate{
		ID:                  id,
		ExpectedVersion:     *request.ExpectedVersion,
		Actor:               identity.Subject(c),
		Title:               title,
		CategoryID:          catID,
		EnteredAmount:       enteredAmount,
		AmountMinorUnits:    minorUnits,
		Quantity:            qty,
		QuantityUnit:        unit,
		Notes:               notes,
		SetReferenceNo:      setReferenceNo,
		ReferenceNo:         referenceNo,
		OccurredAt:          occurredAt,
		SetPeriodFrom:       setPeriodFrom,
		PeriodFrom:          periodFrom,
		SetPeriodTo:         setPeriodTo,
		PeriodTo:            periodTo,
		SetDueOn:            setDueOn,
		DueOn:               dueOn,
		SetAccount:          setAccount,
		AccountID:           accountID,
		SetProviderID:       setProvider,
		ProviderID:          providerID,
		SetCounterparty:     setCounterparty,
		CounterpartyPartyID: counterpartyID,
		SetPerson:           setPerson,
		PersonPartyID:       personID,
		SetSiteID:           setSiteID,
		SiteID:              siteID,
		Extras:              extras,
		SetExtras:           setExtras,
		Lines:               lines,
		SetLines:            setLines,
		Allocations:         allocs,
		SetAllocations:      setAllocations,
		Installments:        installments,
		SetInstallments:     setInstallments,
	}); err != nil {
		return paymentError(err, "unable to update entry")
	}
	updated, err := h.findEntry(c)
	if err != nil {
		return err
	}
	return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), updated)))
}

func (h Handler) voidEntry(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid entry ID")
	}
	var request struct {
		ExpectedVersion *int   `json:"expected_version"`
		Reason          string `json:"reason"`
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
	current, err := h.findEntry(c)
	if err != nil {
		return err
	}
	if err := requireVoidEntryPermissions(c.Context(), current); err != nil {
		return err
	}
	if current.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	if err := h.Store.VoidEntry(c.Context(), VoidExpenseInput{
		ID:              id,
		ExpectedVersion: request.ExpectedVersion,
		Actor:           identity.Subject(c),
		Reason:          reason,
	}); err != nil {
		return paymentError(err, "unable to void entry")
	}
	updated, err := h.findEntry(c)
	if err != nil {
		return err
	}
	return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), updated)))
}

func (h Handler) requireTransferAccount(c fiber.Ctx, id uuid.UUID) (MoneyAccount, error) {
	acc, err := h.Store.MoneyAccount(c.Context(), id)
	switch {
	case err == nil:
		if !acc.IsActive {
			return MoneyAccount{}, apierr.New(fiber.StatusBadRequest, apierr.EntryTransferInvalid, "transfer money account must be active")
		}
		return acc, nil
	case errors.Is(err, ErrMoneyAccountNotFound):
		return MoneyAccount{}, apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, "money account not found")
	default:
		return MoneyAccount{}, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify money account")
	}
}

func (h Handler) parseAndValidateAllocations(c fiber.Ctx, raw json.RawMessage) ([]EntryAllocation, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var items []EntryAllocation
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "allocations must be a JSON array")
	}
	if len(items) == 0 {
		return []EntryAllocation{}, nil
	}
	if err := h.validateAllocationSet(c, items); err != nil {
		return nil, err
	}
	return items, nil
}

func (h Handler) validateAllocationSet(c fiber.Ctx, items []EntryAllocation) error {
	if len(items) == 0 {
		return nil
	}
	sum := 0
	seen := make(map[uuid.UUID]struct{}, len(items))
	for _, alloc := range items {
		siteUUID, err := uuid.Parse(strings.TrimSpace(alloc.SiteID))
		if err != nil || siteUUID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "allocation site_id must be a UUID")
		}
		if _, dup := seen[siteUUID]; dup {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "allocation sites must be distinct")
		}
		seen[siteUUID] = struct{}{}
		if alloc.BasisPoints <= 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "allocation basis_points must be positive")
		}
		sum += alloc.BasisPoints
		siteStr := siteUUID.String()
		if err := requireSiteAnyPermission(c.Context(), &siteStr, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
		if err := h.validateSiteExists(c.Context(), &siteUUID); err != nil {
			return err
		}
	}
	if sum != 10000 {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, fmt.Sprintf("allocations must sum to 10000 basis points, got %d", sum))
	}
	return nil
}

func (h Handler) parseAndValidateEntryLines(c fiber.Ctx, raw json.RawMessage) ([]ExpenseLine, error) {
	lines, err := decodeLinesJSON(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidLines, "lines must be a JSON array")
	}
	for _, line := range lines {
		if line.CategoryID != nil && strings.TrimSpace(*line.CategoryID) != "" {
			catID, err := uuid.Parse(strings.TrimSpace(*line.CategoryID))
			if err != nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid line category_id")
			}
			cat, err := h.Store.Category(c.Context(), catID)
			if err != nil || !cat.IsActive {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "line category is unavailable")
			}
		}
		if line.SiteID != nil && strings.TrimSpace(*line.SiteID) != "" {
			if len(line.Allocations) > 0 {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "cannot combine line site_id with line allocations")
			}
			siteUUID, err := uuid.Parse(strings.TrimSpace(*line.SiteID))
			if err != nil || siteUUID == uuid.Nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid line site_id")
			}
			siteStr := siteUUID.String()
			if err := requireSiteAnyPermission(c.Context(), &siteStr, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
				return nil, err
			}
			if err := h.validateSiteExists(c.Context(), &siteUUID); err != nil {
				return nil, err
			}
		}
		if len(line.Allocations) > 0 {
			if err := h.validateAllocationSet(c, line.Allocations); err != nil {
				return nil, err
			}
		}
	}
	return lines, nil
}

func (h Handler) resolveEntryCounterparty(c fiber.Ctx, providerRaw, counterpartyRaw *string) (*uuid.UUID, *uuid.UUID, error) {
	var providerID *uuid.UUID
	if providerRaw != nil && strings.TrimSpace(*providerRaw) != "" {
		id, err := h.activeProvider(c, *providerRaw)
		if err != nil {
			return nil, nil, err
		}
		providerID = id
	}
	var counterpartyID *uuid.UUID
	if counterpartyRaw != nil && strings.TrimSpace(*counterpartyRaw) != "" {
		id, err := h.parseAndValidateParty(c.Context(), counterpartyRaw, "invalid counterparty_party_id")
		if err != nil {
			return nil, nil, err
		}
		counterpartyID = id
	}
	if providerID != nil && counterpartyID != nil && *providerID != *counterpartyID {
		return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "provider_id and counterparty_party_id cannot conflict")
	}
	if counterpartyID == nil && providerID != nil {
		cp := *providerID
		if h.Parties != nil {
			exists, err := h.Parties.PartyExists(c.Context(), cp)
			if err != nil {
				return nil, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party")
			}
			if exists {
				counterpartyID = &cp
			}
		}
	}
	// Mirror deprecated provider_id when counterparty_party_id matches a provider.
	if providerID == nil && counterpartyID != nil {
		if p, err := h.Store.Provider(c.Context(), *counterpartyID); err == nil && p.IsActive {
			id := *counterpartyID
			providerID = &id
		}
	}
	return providerID, counterpartyID, nil
}

func (h Handler) resolveUpdatedCounterparty(c fiber.Ctx, provRaw, cpRaw json.RawMessage) (setProv bool, provID *uuid.UUID, setCP bool, cpID *uuid.UUID, err error) {
	setProv = len(provRaw) > 0
	if setProv {
		raw, err := optionalJSONString(provRaw)
		if err != nil {
			return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidProviderID, "provider_id must be a UUID or null")
		}
		if provID, err = h.activeProvider(c, raw); err != nil {
			return false, nil, false, nil, err
		}
	}
	setCP = len(cpRaw) > 0
	if setCP {
		raw, err := optionalJSONString(cpRaw)
		if err != nil {
			return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "counterparty_party_id must be a UUID or null")
		}
		if raw != "" {
			cpID, err = h.parseAndValidateParty(c.Context(), &raw, "invalid counterparty_party_id")
			if err != nil {
				return false, nil, false, nil, err
			}
		}
	}
	if setProv && setCP && provID != nil && cpID != nil && *provID != *cpID {
		return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "provider_id and counterparty_party_id cannot conflict")
	}
	if setProv && !setCP {
		setCP = true
		if provID != nil && h.Parties != nil {
			exists, err := h.Parties.PartyExists(c.Context(), *provID)
			if err != nil {
				return false, nil, false, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party")
			}
			if exists {
				cp := *provID
				cpID = &cp
			}
		}
	}
	// Mirror or clear deprecated provider_id whenever counterparty_party_id changes.
	if setCP && !setProv {
		setProv = true
		provID = nil
		if cpID != nil {
			if p, err := h.Store.Provider(c.Context(), *cpID); err == nil && p.IsActive {
				id := *cpID
				provID = &id
			}
		}
	}
	return setProv, provID, setCP, cpID, nil
}

func (h Handler) parseAndValidateParty(ctx context.Context, raw *string, errMsg string) (*uuid.UUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil || id == uuid.Nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, errMsg)
	}
	if err := h.validatePartyExists(ctx, &id); err != nil {
		return nil, err
	}
	return &id, nil
}

func parseEntryOccurredAtOptional(raw *string) (time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return time.Now().UTC().Truncate(time.Microsecond), nil
	}
	return parseEntryOccurredAtRequired(*raw)
}

func parseEntryOccurredAtRequired(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := time.Parse(time.RFC3339Nano, trimmed)
	if err != nil {
		return time.Time{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "occurred_at must be an RFC 3339 instant with offset")
	}
	return parsed.UTC(), nil
}

func parseEntryPeriod(rawFrom, rawTo string) (*time.Time, *time.Time, error) {
	var fromPtr, toPtr *time.Time
	if strings.TrimSpace(rawFrom) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(rawFrom))
		if err != nil {
			return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_from must be YYYY-MM-DD")
		}
		fromPtr = &parsed
	}
	if strings.TrimSpace(rawTo) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(rawTo))
		if err != nil {
			return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_to must be YYYY-MM-DD")
		}
		toPtr = &parsed
	}
	if fromPtr != nil && toPtr != nil && toPtr.Before(*fromPtr) {
		return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_to cannot be before period_from")
	}
	return fromPtr, toPtr, nil
}

func resolveUpdatedPeriod(curFrom, curTo *string, rawFrom, rawTo json.RawMessage) (setFrom bool, fromPtr *time.Time, setTo bool, toPtr *time.Time, err error) {
	setFrom = len(rawFrom) > 0
	if setFrom {
		s, err := optionalJSONString(rawFrom)
		if err != nil {
			return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_from must be YYYY-MM-DD or null")
		}
		if s != "" {
			parsed, err := time.Parse("2006-01-02", s)
			if err != nil {
				return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_from must be YYYY-MM-DD")
			}
			fromPtr = &parsed
		}
	}
	setTo = len(rawTo) > 0
	if setTo {
		s, err := optionalJSONString(rawTo)
		if err != nil {
			return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_to must be YYYY-MM-DD or null")
		}
		if s != "" {
			parsed, err := time.Parse("2006-01-02", s)
			if err != nil {
				return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_to must be YYYY-MM-DD")
			}
			toPtr = &parsed
		}
	}
	effFrom := fromPtr
	if !setFrom && curFrom != nil {
		if parsed, parseErr := time.Parse("2006-01-02", *curFrom); parseErr == nil {
			effFrom = &parsed
		}
	}
	effTo := toPtr
	if !setTo && curTo != nil {
		if parsed, parseErr := time.Parse("2006-01-02", *curTo); parseErr == nil {
			effTo = &parsed
		}
	}
	if effFrom != nil && effTo != nil && effTo.Before(*effFrom) {
		return false, nil, false, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "period_to cannot be before period_from")
	}
	return setFrom, fromPtr, setTo, toPtr, nil
}

func validateEntryQuantity(qtyPtr, unitPtr *string) (*string, *string, error) {
	q := strings.TrimSpace(derefString(qtyPtr))
	u := strings.TrimSpace(derefString(unitPtr))
	if q == "" && u == "" {
		return nil, nil, nil
	}
	if !validQuantity(q, u) {
		return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity and a supported unit must be provided together")
	}
	return &q, &u, nil
}

func resolveUpdatedQuantity(curQty, curUnit, reqQty, reqUnit *string) (*string, *string, error) {
	if reqQty == nil && reqUnit == nil {
		return curQty, curUnit, nil
	}
	return validateEntryQuantity(reqQty, reqUnit)
}

func coalesceAccountID(moneyAcc, legacyAcc *string) (string, error) {
	m := strings.TrimSpace(derefString(moneyAcc))
	a := strings.TrimSpace(derefString(legacyAcc))
	if m != "" && a != "" && m != a {
		return "", apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "account_id and money_account_id cannot conflict")
	}
	if m != "" {
		return m, nil
	}
	return a, nil
}

func decodeOptionalJSONObject(raw json.RawMessage) (map[string]any, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal(trimmed, &out); err != nil || out == nil {
		return nil, errors.New("must be a JSON object")
	}
	return out, nil
}

// entryListFilterFromQuery builds the typed entry list filter from the query
// string. Validation runs in the order the list has always reported errors; the
// site scope and the sort key are set by the caller.
func entryListFilterFromQuery(c fiber.Ctx) (EntryListFilter, error) {
	filter := EntryListFilter{
		HidePayroll: payrollRowsHidden(c.Context()),
	}
	if value := strings.TrimSpace(c.Query("q")); value != "" {
		term, err := expenseSearchTerm(value)
		if err != nil {
			return EntryListFilter{}, err
		}
		filter.Search = &term
	}
	if value := strings.TrimSpace(c.Query("has_receipt")); value != "" {
		switch strings.ToLower(value) {
		case "true":
			hasReceipt := true
			filter.HasReceipt = &hasReceipt
		case "false":
			hasReceipt := false
			filter.HasReceipt = &hasReceipt
		default:
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "has_receipt must be true or false")
		}
	}
	if value := strings.TrimSpace(c.Query("type")); value != "" {
		switch value {
		case EntryTypeIn, EntryTypeOut, EntryTypeTransfer, EntryTypeOpening, EntryTypeAdjustment, EntryTypeReversal:
			filter.EntryType = &value
		default:
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.EntryTypeNotAllowed, "invalid entry type filter")
		}
	}
	if value := strings.TrimSpace(c.Query("nature")); value != "" {
		nature := CategoryNature(value)
		if !ValidNature(nature) {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidNature, "invalid nature filter")
		}
		natureValue := string(nature)
		filter.Nature = &natureValue
	}
	if value := strings.TrimSpace(c.Query("payment_status")); value != "" {
		parts := strings.Split(value, ",")
		valid := make([]string, 0, len(parts))
		for _, part := range parts {
			st := strings.TrimSpace(part)
			if st == "" {
				continue
			}
			if err := validateExpenseStatus(st); err != nil {
				return EntryListFilter{}, err
			}
			valid = append(valid, st)
		}
		if len(valid) == 0 {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "invalid payment_status filter")
		}
		joined := strings.Join(valid, ",")
		filter.PaymentStatus = &joined
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		if value == "posted" || value == "void" {
			filter.RecordStatus = &value
		} else {
			if err := validateExpenseStatus(value); err != nil {
				return EntryListFilter{}, err
			}
			filter.DerivedStatus = &value
			filter.DefaultPosted = true
		}
	} else {
		filter.DefaultPosted = true
	}
	if value := strings.TrimSpace(c.Query("category_id")); value != "" {
		categoryID, err := uuid.Parse(value)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "category_id must be a UUID")
		}
		filter.CategoryID = &categoryID
	}
	if accStr := firstNonEmptyQuery(c.Query("money_account_id"), c.Query("account_id")); accStr != "" {
		accID, err := uuid.Parse(accStr)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		filter.MoneyAccountID = &accID
	}
	if cpStr := strings.TrimSpace(c.Query("counterparty_party_id")); cpStr != "" {
		cpID, err := uuid.Parse(cpStr)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "counterparty_party_id must be a UUID")
		}
		filter.CounterpartyID = &cpID
	}
	if provStr := strings.TrimSpace(c.Query("provider_id")); provStr != "" {
		provID, err := uuid.Parse(provStr)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "provider_id must be a UUID")
		}
		filter.ProviderID = &provID
	}
	if personStr := strings.TrimSpace(c.Query("person_party_id")); personStr != "" {
		personID, err := uuid.Parse(personStr)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "person_party_id must be a UUID")
		}
		filter.PersonPartyID = &personID
	}
	if value := strings.TrimSpace(c.Query("site_id")); value != "" {
		siteID, err := uuid.Parse(value)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a UUID")
		}
		filter.SiteID = &siteID
	}
	if value := strings.TrimSpace(c.Query("source_module")); value != "" {
		filter.SourceModule = &value
	}
	if value := strings.TrimSpace(c.Query("from")); value != "" {
		from, err := parseFilterTime(value, false)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.From = &from
	}
	if value := strings.TrimSpace(c.Query("to")); value != "" {
		to, err := parseFilterTime(value, true)
		if err != nil {
			return EntryListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.To = &to
	}
	return filter, nil
}

func firstNonEmptyQuery(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func hasNonEmptyString(p *string) bool {
	return p != nil && strings.TrimSpace(*p) != ""
}

func hasJSONElements(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) && !bytes.Equal(trimmed, []byte("[]"))
}

// validateExpenseStatus rejects a derived status filter that is not one of the
// four the list knows.
func validateExpenseStatus(status string) error {
	switch status {
	case statusUnpaid, statusPartial, statusPaid, statusFilterOverdue:
		return nil
	}
	return apierr.New(fiber.StatusBadRequest, apierr.InvalidStatus, "status must be unpaid, partial, paid, or overdue")
}

// prepareEntry validates shared create and wizard posting input.
func (h Handler) prepareEntry(c fiber.Ctx, request createEntryRequest, hasAttachment bool) (EntryInsert, error) {
	entryType := strings.TrimSpace(request.Type)
	if entryType == EntryTypeTransfer {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.EntryUseTransfers, "transfers must be created via POST /api/v1/transfers")
	}
	if entryType != EntryTypeIn && entryType != EntryTypeOut {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.EntryTypeNotAllowed, "entry type must be in or out")
	}
	siteID, err := parseOptionalSiteID(derefString(request.SiteID))
	if err != nil {
		return EntryInsert{}, err
	}
	allocs, err := h.parseAndValidateAllocations(c, request.Allocations)
	if err != nil {
		return EntryInsert{}, err
	}
	if siteID != nil && len(allocs) > 0 {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.EntryAllocationInvalid, "cannot combine site_id with entry-level allocations")
	}
	if len(allocs) == 0 {
		if err := requireSiteAnyPermission(c.Context(), uuidText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return EntryInsert{}, err
		}
		if err := h.validateSiteExists(c.Context(), siteID); err != nil {
			return EntryInsert{}, err
		}
	}

	categoryID, err := uuid.Parse(strings.TrimSpace(request.CategoryID))
	if err != nil {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")
	}
	category, err := h.Store.Category(c.Context(), categoryID)
	if err != nil || !category.IsActive {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
	}
	minorUnits, err := toMinorUnits(strings.TrimSpace(request.Amount))
	if err != nil {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}
	title := optionalTrim(derefString(request.Title))
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
	}
	notes := optionalTrim(derefString(request.Notes))
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
	}
	referenceNo, err := normalizeReferenceNo(request.ReferenceNo)
	if err != nil {
		return EntryInsert{}, err
	}
	installments, err := validateInstallments(request.Installments, minorUnits)
	if err != nil {
		return EntryInsert{}, err
	}
	quantity, quantityUnit, err := validateEntryQuantity(request.Quantity, request.QuantityUnit)
	if err != nil {
		return EntryInsert{}, err
	}
	occurredAt, err := parseEntryOccurredAtOptional(request.OccurredAt)
	if err != nil {
		return EntryInsert{}, err
	}
	periodFrom, periodTo, err := parseEntryPeriod(derefString(request.PeriodFrom), derefString(request.PeriodTo))
	if err != nil {
		return EntryInsert{}, err
	}
	var dueOn *time.Time
	if rawDue := strings.TrimSpace(derefString(request.DueOn)); rawDue != "" {
		parsedDue, parseErr := time.Parse("2006-01-02", rawDue)
		if parseErr != nil {
			return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be YYYY-MM-DD")
		}
		dueOn = &parsedDue
	}

	rawAccount, err := coalesceAccountID(request.MoneyAccountID, request.AccountID)
	if err != nil {
		return EntryInsert{}, err
	}
	var accountID *uuid.UUID
	if request.MoneyAccountID != nil && strings.TrimSpace(*request.MoneyAccountID) != "" {
		acc, accErr := h.requireActiveMoneyAccountForEntry(c, *request.MoneyAccountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
		if accErr != nil {
			return EntryInsert{}, accErr
		}
		parsedAcc, _ := uuid.Parse(acc.ID)
		accountID = &parsedAcc
	} else {
		accountID, err = h.activeAccount(c, rawAccount)
		if err != nil {
			return EntryInsert{}, err
		}
		if err := h.requireAccountIDSiteAccess(c.Context(), accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return EntryInsert{}, err
		}
	}
	immediatePayment, err := h.parseImmediateEntryPayment(c, request.Payment, occurredAt, strings.TrimSpace(request.Amount), minorUnits)
	if err != nil {
		return EntryInsert{}, err
	}
	providerID, counterpartyID, err := h.resolveEntryCounterparty(c, request.ProviderID, request.CounterpartyPartyID)
	if err != nil {
		return EntryInsert{}, err
	}
	personID, err := h.parseAndValidateParty(c.Context(), request.PersonPartyID, "invalid person_party_id")
	if err != nil {
		return EntryInsert{}, err
	}
	extras, err := decodeOptionalJSONObject(request.Extras)
	if err != nil {
		return EntryInsert{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
	}
	lines, err := h.parseAndValidateEntryLines(c, request.Lines)
	if err != nil {
		return EntryInsert{}, err
	}
	if err := h.checkReceiveAllocations(c, entryType, lines); err != nil {
		return EntryInsert{}, err
	}
	if err := h.checkAssetLines(c, entryType, &categoryID, siteID, lines); err != nil {
		return EntryInsert{}, err
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
		return EntryInsert{}, expenseFieldError(err)
	}
	if err := ValidateCategoryCoreFields(category.FieldToggles, CoreFieldPresence{
		Counterparty: providerID != nil || counterpartyID != nil,
		Person:       personID != nil,
		Site:         siteID != nil,
		ItemLines:    len(lines) > 0,
		Attachment:   hasAttachment,
		Period:       periodFrom != nil || periodTo != nil,
	}); err != nil {
		return EntryInsert{}, coreFieldToggleError(err)
	}
	if err := h.validateOwnerEntryParty(c.Context(), category.Nature, personID, counterpartyID); err != nil {
		return EntryInsert{}, err
	}
	entryScopes := collectSiteScopes(siteID, allocs, lines)
	if err := requireEntryWriteAmountLimitScopes(c.Context(), entryScopes, "", true, minorUnits); err != nil {
		return EntryInsert{}, err
	}
	if immediatePayment != nil {
		if err := requireImmediatePaymentAmountLimit(c.Context(), uuidText(immediatePayment.SiteID), immediatePayment.AmountMinorUnits); err != nil {
			return EntryInsert{}, err
		}
	}

	return EntryInsert{
		ID:                  uuid.New(),
		Type:                entryType,
		Title:               title,
		CategoryID:          categoryID,
		EnteredAmount:       strings.TrimSpace(request.Amount),
		AmountMinorUnits:    minorUnits,
		Quantity:            quantity,
		QuantityUnit:        quantityUnit,
		Notes:               notes,
		ReferenceNo:         referenceNo,
		OccurredAt:          occurredAt,
		PeriodFrom:          periodFrom,
		PeriodTo:            periodTo,
		DueOn:               dueOn,
		AccountID:           accountID,
		ProviderID:          providerID,
		CounterpartyPartyID: counterpartyID,
		PersonPartyID:       personID,
		SiteID:              siteID,
		UploaderSubject:     identity.Subject(c),

		Extras:           extras,
		Lines:            lines,
		Allocations:      allocs,
		Installments:     installments,
		ImmediatePayment: immediatePayment,
	}, nil
}
