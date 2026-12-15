package expenses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"mime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

// ExpenseDraft is one saved server-side expense draft. Unlike posted expenses,
// fields like category_id, entered_amount, and purchase_at may be null while
// the draft is incomplete, and it never affects balances, reports, or exports.
type ExpenseDraft struct {
	ID            string       `json:"id"`
	WizardState   *WizardState `json:"wizard_state,omitempty"`
	DraftRevision int64        `json:"draft_revision"`
	// Type is out for a bill draft and in for an asset-sale draft (manovaspace/falak#624).
	Type              string         `json:"type"`
	RecordStatus      string         `json:"record_status"`
	Title             *string        `json:"title,omitempty"`
	CategoryID        *string        `json:"category_id"`
	CategoryNameFA    *string        `json:"category_name_fa"`
	CategoryNameEN    *string        `json:"category_name_en"`
	CurrencyCode      string         `json:"currency_code"`
	CurrencyLabel     string         `json:"currency_label"`
	Denomination      string         `json:"denomination"`
	EnteredAmount     *string        `json:"entered_amount"`
	AmountMinorUnits  *string        `json:"amount_minor_units"`
	DueOn             *string        `json:"due_on"`
	AccountID         *string        `json:"account_id"`
	AccountName       *string        `json:"account_name"`
	ProviderID        *string        `json:"provider_id"`
	ProviderName      *string        `json:"provider_name"`
	SiteID            *string        `json:"site_id"`
	PaidAmount        *string        `json:"paid_amount,omitempty"`
	PaymentMethod     *string        `json:"payment_method,omitempty"`
	PaidAt            *time.Time     `json:"paid_at,omitempty"`
	PaidAll           bool           `json:"paid_all"`
	Step              int            `json:"step"`
	Quantity          *string        `json:"quantity,omitempty"`
	QuantityUnit      *string        `json:"quantity_unit,omitempty"`
	Notes             *string        `json:"notes,omitempty"`
	ReferenceNo       *string        `json:"reference_no,omitempty"`
	Extras            map[string]any `json:"extras,omitempty"`
	Lines             []ExpenseLine  `json:"lines,omitempty"`
	PurchaseAt        *time.Time     `json:"purchase_at"`
	UploaderSubject   string         `json:"uploader_subject"`
	UploaderName      string         `json:"uploader_name"`
	OriginalFilename  *string        `json:"original_filename"`
	MediaType         *string        `json:"media_type"`
	FileSize          *int64         `json:"file_size"`
	Attachments       []Attachment   `json:"attachments"`
	AttachmentCount   int            `json:"attachment_count"`
	HasReceipt        bool           `json:"has_receipt"`
	Stale             bool           `json:"stale"`
	IsOlderThan30Days bool           `json:"is_older_than_30_days"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	AllowedActions    []string       `json:"allowed_actions"`
	sourceModule      string
}

// draftJSONRequest captures both absent and explicit-null fields when a draft
// create, update, or post payload arrives as JSON.
type draftJSONRequest struct {
	Title          json.RawMessage `json:"title"`
	CategoryID     json.RawMessage `json:"category_id"`
	Amount         json.RawMessage `json:"amount"`
	Quantity       json.RawMessage `json:"quantity"`
	QuantityUnit   json.RawMessage `json:"quantity_unit"`
	Notes          json.RawMessage `json:"notes"`
	ReferenceNo    json.RawMessage `json:"reference_no"`
	PurchaseAt     json.RawMessage `json:"purchase_at"`
	DueOn          json.RawMessage `json:"due_on"`
	AccountID      json.RawMessage `json:"account_id"`
	ProviderID     json.RawMessage `json:"provider_id"`
	SiteID         json.RawMessage `json:"site_id"`
	PaidAmount     json.RawMessage `json:"paid_amount"`
	PaymentMethod  json.RawMessage `json:"payment_method"`
	PaidAt         json.RawMessage `json:"paid_at"`
	PaidAll        *bool           `json:"paid_all"`
	Step           *int            `json:"step"`
	Extras         json.RawMessage `json:"extras"`
	Lines          json.RawMessage `json:"lines"`
	RemoveFile     *bool           `json:"remove_file"`
	IdempotencyKey *string         `json:"idempotency_key"`
}

// parsedDraftPatch holds the normalized three-state fields parsed from either
// JSON or multipart/form-data.
type parsedDraftPatch struct {
	hasTitle         bool
	title            *string
	hasCategoryID    bool
	categoryID       *uuid.UUID
	hasAmount        bool
	enteredAmount    *string
	amountMinorUnits *string
	hasQuantity      bool
	quantity         *string
	hasQuantityUnit  bool
	quantityUnit     *string
	hasNotes         bool
	notes            *string
	hasReferenceNo   bool
	referenceNo      *string
	hasPurchaseAt    bool
	purchaseAt       *time.Time
	hasDueOn         bool
	dueOn            *time.Time
	hasAccountID     bool
	accountID        *uuid.UUID
	hasProviderID    bool
	providerID       *uuid.UUID
	hasSiteID        bool
	siteID           *uuid.UUID
	hasPaidAmount    bool
	paidAmount       *string
	hasPaymentMethod bool
	paymentMethod    *string
	hasPaidAt        bool
	paidAt           *time.Time
	hasPaidAll       bool
	paidAll          bool
	hasStep          bool
	step             int
	hasExtras        bool
	extras           map[string]any
	hasLines         bool
	lines            []ExpenseLine
	removeFile       bool
	filename         string
	mediaType        string
	contents         []byte
	idempotencyKey   string
}

func isMultipartRequest(c fiber.Ctx) bool {
	ct := strings.ToLower(strings.TrimSpace(c.Get(fiber.HeaderContentType)))
	return strings.HasPrefix(ct, fiber.MIMEMultipartForm)
}

func (h Handler) parseDraftPatch(c fiber.Ctx) (parsedDraftPatch, error) {
	if isMultipartRequest(c) {
		return h.parseDraftMultipart(c)
	}
	return h.parseDraftJSON(c)
}

func (h Handler) parseDraftMultipart(c fiber.Ctx) (parsedDraftPatch, error) {
	var out parsedDraftPatch
	filename, mediaType, contents, err := h.readExpenseFile(c)
	if err != nil {
		return out, err
	}
	out.filename, out.mediaType, out.contents = filename, mediaType, contents

	form, err := c.MultipartForm()
	if err != nil {
		return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid multipart form")
	}
	hasField := func(name string) (string, bool) {
		if form == nil {
			return "", false
		}
		vals, ok := form.Value[name]
		if !ok || len(vals) == 0 {
			return "", false
		}
		return vals[0], true
	}
	if raw, ok := hasField("title"); ok {
		out.hasTitle = true
		out.title = optionalTrim(raw)
		if out.title != nil && utf8.RuneCountInString(*out.title) > 200 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
		}
	}
	if raw, ok := hasField("notes"); ok {
		out.hasNotes = true
		out.notes = optionalTrim(raw)
		if out.notes != nil && utf8.RuneCountInString(*out.notes) > 10000 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
		}
	}
	if raw, ok := hasField("reference_no"); ok {
		out.hasReferenceNo = true
		ref, refErr := normalizeReferenceNo(&raw)
		if refErr != nil {
			return out, refErr
		}
		out.referenceNo = ref
	}
	if raw, ok := hasField("category_id"); ok {
		out.hasCategoryID = true
		id, err := h.activeDraftCategory(c.Context(), strings.TrimSpace(raw))
		if err != nil {
			return out, err
		}
		out.categoryID = id
	}
	if raw, ok := hasField("amount"); ok {
		out.hasAmount = true
		entered, minor, err := parseDraftAmount(strings.TrimSpace(raw))
		if err != nil {
			return out, err
		}
		out.enteredAmount, out.amountMinorUnits = entered, minor
	}
	if raw, ok := hasField("quantity"); ok {
		out.hasQuantity = true
		out.quantity = optionalTrim(raw)
	}
	if raw, ok := hasField("quantity_unit"); ok {
		out.hasQuantityUnit = true
		out.quantityUnit = optionalTrim(raw)
	}
	if raw, ok := hasField("purchase_at"); ok {
		out.hasPurchaseAt = true
		t, err := parseOptionalRFC3339(strings.TrimSpace(raw), "purchase_at must be an ISO-8601 instant")
		if err != nil {
			return out, err
		}
		out.purchaseAt = t
	}
	if raw, ok := hasField("due_on"); ok {
		out.hasDueOn = true
		d, err := parseOptionalDueOn(strings.TrimSpace(raw))
		if err != nil {
			return out, err
		}
		out.dueOn = d
	}
	if raw, ok := hasField("account_id"); ok {
		out.hasAccountID = true
		id, err := h.activeAccount(c, raw)
		if err != nil {
			return out, err
		}
		out.accountID = id
	}
	if raw, ok := hasField("provider_id"); ok {
		out.hasProviderID = true
		id, err := h.activeProvider(c, raw)
		if err != nil {
			return out, err
		}
		out.providerID = id
	}
	if raw, ok := hasField("site_id"); ok {
		out.hasSiteID = true
		id, err := parseOptionalSiteID(raw)
		if err != nil {
			return out, err
		}
		out.siteID = id
	}
	if raw, ok := hasField("paid_amount"); ok {
		out.hasPaidAmount = true
		paid, _, err := parseDraftAmount(strings.TrimSpace(raw))
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "paid_amount must be a positive whole Toman value")
		}
		out.paidAmount = paid
	}
	if raw, ok := hasField("payment_method"); ok {
		out.hasPaymentMethod = true
		method := strings.ToLower(strings.TrimSpace(raw))
		if method != "" {
			if !validPaymentMethod(method) {
				return out, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, errExpensePaymentMethod.Error())
			}
			out.paymentMethod = &method
		}
	}
	if raw, ok := hasField("paid_at"); ok {
		out.hasPaidAt = true
		t, err := parseOptionalRFC3339(strings.TrimSpace(raw), "paid_at must be an ISO-8601 instant")
		if err != nil {
			return out, err
		}
		out.paidAt = t
	}
	if raw, ok := hasField("paid_all"); ok {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			parsed, err := strconv.ParseBool(trimmed)
			if err != nil {
				return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "paid_all must be a boolean")
			}
			out.hasPaidAll = true
			out.paidAll = parsed
		}
	}
	if raw, ok := hasField("step"); ok {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			step, err := strconv.Atoi(trimmed)
			if err != nil || (step != 0 && step != 1) {
				return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "step must be 0 or 1")
			}
			out.hasStep = true
			out.step = step
		}
	}
	if raw, ok := hasField("extras"); ok {
		out.hasExtras = true
		extras, err := decodeExtrasForm(raw)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
		}
		out.extras = extras
	}
	if raw, ok := hasField("lines"); ok {
		out.hasLines = true
		lines, err := decodeLinesForm(raw)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidLines, "lines must be a JSON array")
		}
		out.lines = lines
	}
	if raw, ok := hasField("remove_file"); ok {
		out.removeFile = strings.EqualFold(strings.TrimSpace(raw), "true")
	}
	if raw, ok := hasField("idempotency_key"); ok {
		out.idempotencyKey = strings.TrimSpace(raw)
	}
	return out, nil
}

func (h Handler) parseDraftJSON(c fiber.Ctx) (parsedDraftPatch, error) {
	var out parsedDraftPatch
	if len(bytes.TrimSpace(c.Body())) == 0 {
		return out, nil
	}
	var req draftJSONRequest
	if err := c.Bind().Body(&req); err != nil {
		return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid draft body")
	}
	if len(req.Title) > 0 {
		out.hasTitle = true
		val, err := optionalJSONString(req.Title)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be a string or null")
		}
		out.title = optionalTrim(val)
		if out.title != nil && utf8.RuneCountInString(*out.title) > 200 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
		}
	}
	if len(req.Notes) > 0 {
		out.hasNotes = true
		val, err := optionalJSONString(req.Notes)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be a string or null")
		}
		out.notes = optionalTrim(val)
		if out.notes != nil && utf8.RuneCountInString(*out.notes) > 10000 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
		}
	}
	if len(req.ReferenceNo) > 0 {
		out.hasReferenceNo = true
		val, err := optionalJSONString(req.ReferenceNo)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidReferenceNo, "reference_no must be a string or null")
		}
		ref, refErr := normalizeReferenceNo(&val)
		if refErr != nil {
			return out, refErr
		}
		out.referenceNo = ref
	}
	if len(req.CategoryID) > 0 {
		out.hasCategoryID = true
		val, err := optionalJSONString(req.CategoryID)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "category_id must be a UUID or null")
		}
		id, err := h.activeDraftCategory(c.Context(), val)
		if err != nil {
			return out, err
		}
		out.categoryID = id
	}
	if len(req.Amount) > 0 {
		out.hasAmount = true
		val, err := optionalJSONString(req.Amount)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
		}
		entered, minor, err := parseDraftAmount(val)
		if err != nil {
			return out, err
		}
		out.enteredAmount, out.amountMinorUnits = entered, minor
	}
	if len(req.Quantity) > 0 {
		out.hasQuantity = true
		val, err := optionalJSONString(req.Quantity)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity must be a string or null")
		}
		out.quantity = optionalTrim(val)
	}
	if len(req.QuantityUnit) > 0 {
		out.hasQuantityUnit = true
		val, err := optionalJSONString(req.QuantityUnit)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity_unit must be a string or null")
		}
		out.quantityUnit = optionalTrim(val)
	}
	if len(req.PurchaseAt) > 0 {
		out.hasPurchaseAt = true
		val, err := optionalJSONString(req.PurchaseAt)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "purchase_at must be an ISO-8601 instant")
		}
		t, err := parseOptionalRFC3339(val, "purchase_at must be an ISO-8601 instant")
		if err != nil {
			return out, err
		}
		out.purchaseAt = t
	}
	if len(req.DueOn) > 0 {
		out.hasDueOn = true
		val, err := optionalJSONString(req.DueOn)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be a calendar date (YYYY-MM-DD) or null")
		}
		d, err := parseOptionalDueOn(val)
		if err != nil {
			return out, err
		}
		out.dueOn = d
	}
	if len(req.AccountID) > 0 {
		out.hasAccountID = true
		val, err := optionalJSONString(req.AccountID)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "account_id must be a UUID or null")
		}
		id, err := h.activeAccount(c, val)
		if err != nil {
			return out, err
		}
		out.accountID = id
	}
	if len(req.ProviderID) > 0 {
		out.hasProviderID = true
		val, err := optionalJSONString(req.ProviderID)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidProviderID, "provider_id must be a UUID or null")
		}
		id, err := h.activeProvider(c, val)
		if err != nil {
			return out, err
		}
		out.providerID = id
	}
	if len(req.SiteID) > 0 {
		out.hasSiteID = true
		val, err := optionalJSONString(req.SiteID)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID or null")
		}
		id, err := parseOptionalSiteID(val)
		if err != nil {
			return out, err
		}
		out.siteID = id
	}
	if len(req.PaidAmount) > 0 {
		out.hasPaidAmount = true
		val, err := optionalJSONString(req.PaidAmount)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "paid_amount must be a positive whole Toman value")
		}
		paid, _, err := parseDraftAmount(val)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "paid_amount must be a positive whole Toman value")
		}
		out.paidAmount = paid
	}
	if len(req.PaymentMethod) > 0 {
		out.hasPaymentMethod = true
		val, err := optionalJSONString(req.PaymentMethod)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, errExpensePaymentMethod.Error())
		}
		method := strings.ToLower(strings.TrimSpace(val))
		if method != "" {
			if !validPaymentMethod(method) {
				return out, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, errExpensePaymentMethod.Error())
			}
			out.paymentMethod = &method
		}
	}
	if len(req.PaidAt) > 0 {
		out.hasPaidAt = true
		val, err := optionalJSONString(req.PaidAt)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "paid_at must be an ISO-8601 instant")
		}
		t, err := parseOptionalRFC3339(val, "paid_at must be an ISO-8601 instant")
		if err != nil {
			return out, err
		}
		out.paidAt = t
	}
	if req.PaidAll != nil {
		out.hasPaidAll = true
		out.paidAll = *req.PaidAll
	}
	if req.Step != nil {
		if *req.Step != 0 && *req.Step != 1 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "step must be 0 or 1")
		}
		out.hasStep = true
		out.step = *req.Step
	}
	if len(req.Extras) > 0 {
		out.hasExtras = true
		extras, err := decodeExtrasJSON(req.Extras)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidExtras, "extras must be a JSON object")
		}
		out.extras = extras
	}
	if len(req.Lines) > 0 {
		out.hasLines = true
		lines, err := decodeLinesJSON(req.Lines)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidLines, "lines must be a JSON array")
		}
		if err := rejectReceiveAllocationsOutsideCreate(lines); err != nil {
			return out, err
		}
		out.lines = lines
	}
	if req.RemoveFile != nil && *req.RemoveFile {
		out.removeFile = true
	}
	if req.IdempotencyKey != nil {
		out.idempotencyKey = strings.TrimSpace(*req.IdempotencyKey)
	}
	return out, nil
}

func (h Handler) activeDraftCategory(ctx context.Context, raw string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidCategoryID, "invalid category_id")
	}
	active, err := h.Store.CategoryActive(ctx, id)
	if err != nil || !active {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
	}
	return &id, nil
}

func parseDraftAmount(raw string) (*string, *string, error) {
	if raw == "" || isZeroAmount(raw) {
		return nil, nil, nil
	}
	minor, err := toMinorUnits(raw)
	if err != nil {
		return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}
	return &raw, &minor, nil
}

func parseOptionalRFC3339(raw, msg string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, msg)
	}
	utc := parsed.UTC()
	return &utc, nil
}

func parseOptionalDueOn(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_on must be a calendar date (YYYY-MM-DD) or null")
	}
	return &parsed, nil
}

func validateDraftQuantityPair(qty, unit *string) error {
	if qty == nil && unit == nil {
		return nil
	}
	if qty == nil || unit == nil || !validQuantity(*qty, *unit) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidQuantity, "quantity and a supported unit must be provided together")
	}
	return nil
}

func (h Handler) uploadDraftFile(ctx context.Context, filename, mediaType string, contents []byte) (key string, cleanName string, mType string, size int64, err error) {
	if h.Storage == nil {
		return "", "", "", 0, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseStorageUnavailable.Error())
	}
	size = int64(len(contents))
	if h.ObjectLifecycle != nil {
		ticket, out, uploadErr := uploadManaged(ctx, h.ObjectLifecycle, filename, contents, h.MaxUpload)
		if uploadErr != nil {
			return "", "", "", 0, uploadErr
		}
		return ticket.ObjectKey, out.Filename, out.MediaType, ticket.Upload.SizeBytes, nil
	}
	if err := h.Store.AdmitStorage(ctx, size); err != nil {
		return "", "", "", 0, err
	}
	key = "receipts/" + uuid.NewString()
	cleanName = cleanFilename(filename)
	mType = mediaType
	if err := h.Storage.Put(ctx, key, bytes.NewReader(contents), size, mType); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = h.Storage.Delete(cleanupCtx, key)
		return "", "", "", 0, apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseUpload.Error())
	}
	return key, cleanName, mType, size, nil
}

func draftStoreError(c fiber.Ctx, err error, fallback string) error {
	var failure *apierr.Failure
	if errors.As(err, &failure) {
		return err
	}
	var limit *planlimits.LimitError
	if errors.As(err, &limit) {
		return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
	}
	return paymentError(err, fallback)
}

func (h Handler) deleteObjectBestEffort(ctx context.Context, key *string) {
	if key == nil || *key == "" || h.Storage == nil {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if h.ObjectLifecycle != nil {
		if _, stable := ctx.Value(financeUploadIdentityKey{}).(financeUploadIdentity); stable {
			return
		}
		if state, ok := ctx.Value(financeUploadStateKey{}).(*financeUploadState); ok {
			if ticket, found := state.tickets[*key]; found {
				_ = h.ObjectLifecycle.Abandon(cleanupCtx, ticket)
			}
		}
		return
	}
	_ = h.Storage.Delete(cleanupCtx, *key)
}

func hasTopLevelJSONField(body []byte, field string) bool {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return false
	}
	_, ok := fields[field]
	return ok
}

func (h Handler) createDraft(c fiber.Ctx) error {
	if !isMultipartRequest(c) && hasTopLevelJSONField(c.Body(), "wizard_state") {
		return h.createWizardDraft(c)
	}
	patch, err := h.parseDraftPatch(c)
	if err != nil {
		return err
	}
	if patch.hasLines {
		if err := clearDraftAssetFlags(patch.lines); err != nil {
			return err
		}
	}
	if err := requireSiteAnyPermission(c.Context(), uuidText(patch.siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), patch.siteID); err != nil {
		return err
	}
	if err := h.requireAccountIDSiteAccess(c.Context(), patch.accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if err := validateDraftQuantityPair(patch.quantity, patch.quantityUnit); err != nil {
		return err
	}
	if patch.hasExtras || patch.hasLines {
		if err := validateExpenseFields(c.Context(), h.Store, h.Items, patch.extras, patch.lines); err != nil {
			return expenseFieldError(err)
		}
	}

	var storedKey, filename, mediaType, sha256Sum *string
	var fileSize *int64
	if len(patch.contents) > 0 {
		if err := h.checkAttachmentAllowedForCategory(c.Context(), uuidText(patch.categoryID)); err != nil {
			return coreFieldToggleError(err)
		}
		key, name, mType, size, uploadErr := h.uploadDraftFile(c.Context(), patch.filename, patch.mediaType, patch.contents)
		if uploadErr != nil {
			return draftStoreError(c, uploadErr, "unable to check storage limit")
		}
		sum := storedFinanceChecksum(c.Context(), key, patch.contents)
		storedKey, filename, mediaType, fileSize, sha256Sum = &key, &name, &mType, &size, &sum
	}
	persisted := false
	defer func() {
		if !persisted {
			h.deleteObjectBestEffort(c.Context(), storedKey)
		}
	}()

	draftID := uuid.NewString()
	if err := h.Store.InsertDraft(c.Context(), DraftInsert{
		ID:               draftID,
		Title:            patch.title,
		CategoryID:       uuidText(patch.categoryID),
		EnteredAmount:    patch.enteredAmount,
		AmountMinorUnits: patch.amountMinorUnits,
		Quantity:         patch.quantity,
		QuantityUnit:     patch.quantityUnit,
		Notes:            patch.notes,
		ReferenceNo:      patch.referenceNo,
		PurchaseAt:       patch.purchaseAt,
		DueOn:            patch.dueOn,
		AccountID:        uuidText(patch.accountID),
		ProviderID:       uuidText(patch.providerID),
		SiteID:           uuidText(patch.siteID),
		PaidAmount:       patch.paidAmount,
		PaymentMethod:    patch.paymentMethod,
		PaidAt:           patch.paidAt,
		PaidAll:          patch.paidAll,
		Step:             patch.step,
		UploaderSubject:  identity.Subject(c),
		OriginalFilename: filename,
		MediaType:        mediaType,
		FileSize:         fileSize,
		ObjectKey:        storedKey,
		SHA256:           sha256Sum,
		Extras:           patch.extras,
		Lines:            patch.lines,
	}); err != nil {
		return draftStoreError(c, err, "unable to save expense draft")
	}
	persisted = true
	created, _, err := h.Store.Draft(c.Context(), draftID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense draft")
	}
	return c.Status(fiber.StatusCreated).JSON(maskDraftForCaller(c.Context(), h.populateDraftAllowedActions(c.Context(), created)))
}

func (h Handler) listDrafts(c fiber.Ctx) error {
	if c.Query("wizard") == "true" {
		return h.listWizardDrafts(c)
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	// type selects the drafts: out (bill drafts, the default) or in (asset-sale drafts).
	entryType := EntryTypeOut
	switch strings.TrimSpace(c.Query("type")) {
	case "", EntryTypeOut:
	case EntryTypeIn:
		entryType = EntryTypeIn
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "type must be out or in")
	}
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		siteID, err := uuid.Parse(rawSite)
		if err != nil || siteID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID")
		}
		if scope.Restrict && !containsUUID(scope.SiteIDs, siteID) {
			return apierr.New(fiber.StatusForbidden, apierr.Forbidden, "site is outside caller scope")
		}
		scope = SiteScopeFilter{Restrict: true, SiteIDs: []uuid.UUID{siteID}}
	}
	mine := strings.EqualFold(strings.TrimSpace(c.Query("mine")), "true")
	staleOnly := strings.EqualFold(strings.TrimSpace(c.Query("stale")), "true")
	authorOnly := mine
	if !identity.HasAuthorization(c.Context()) {
		authorOnly = true
	} else if scope.Restrict && len(scope.SiteIDs) == 0 {
		authorOnly = true
	}
	items, total, err := h.Store.ListDrafts(c.Context(), DraftListFilter{
		EntryType:  entryType,
		AuthorOnly: authorOnly,
		Author:     identity.Subject(c),
		StaleOnly:  staleOnly,
		SiteScope:  scope,
		PageSize:   page.PageSize,
		Offset:     page.Offset(),
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list expense drafts")
	}
	items = maskDraftsForCaller(c.Context(), h.populateDraftsAllowedActions(c.Context(), items))
	return c.JSON(pagination.Result[ExpenseDraft]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

// findDraft loads a bill draft. PUT and the attachment routes use it, so an
// asset-sale draft answers 404 there.
func (h Handler) findDraft(c fiber.Ctx) (ExpenseDraft, *string, error) {
	return h.findDraftWith(c, h.Store.Draft)
}

// findDecisionDraft loads a bill draft or an asset-sale draft: the routes that read,
// confirm or delete a draft accept both (manovaspace/falak#624).
func (h Handler) findDecisionDraft(c fiber.Ctx) (ExpenseDraft, *string, error) {
	return h.findDraftWith(c, h.Store.DraftOrAssetSale)
}

func (h Handler) findDraftWith(c fiber.Ctx, load func(context.Context, string) (ExpenseDraft, *string, error)) (ExpenseDraft, *string, error) {
	item, key, err := load(c.Context(), c.Params("id"))
	switch {
	case err == nil:
		return item, key, nil
	case errors.Is(err, errInvalidExpenseID):
		return ExpenseDraft{}, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid draft ID")
	case errors.Is(err, ErrExpenseNotFound):
		return ExpenseDraft{}, nil, apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "expense draft not found")
	default:
		return ExpenseDraft{}, nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense draft")
	}
}

func (h Handler) getDraft(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.respondWizard(c, record)
	}
	draft, _, err := h.findDecisionDraft(c)
	if err != nil {
		return err
	}
	if err := canAccessDraft(c.Context(), draft.UploaderSubject, draft.SiteID, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err != nil {
		return err
	}
	return c.JSON(maskDraftForCaller(c.Context(), h.populateDraftAllowedActions(c.Context(), draft)))
}

func (h Handler) downloadDraftFile(c fiber.Ctx) error {
	if _, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return apierr.New(400, apierr.InvalidBody, "use the attachment file route for wizard drafts")
	}
	draft, key, err := h.findDraft(c)
	if err != nil {
		return err
	}
	if err := canAccessDraft(c.Context(), draft.UploaderSubject, draft.SiteID, identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn); err != nil {
		return err
	}
	if key == nil {
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseFileNotFound, "expense draft has no file")
	}
	if h.Storage == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseStorageUnavailable.Error())
	}
	file, err := h.Storage.Get(c.Context(), *key)
	if err != nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "expense file storage is unavailable")
	}
	c.Set(fiber.HeaderContentType, *draft.MediaType)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": *draft.OriginalFilename}))
	return c.SendStream(observability.Stream(c.Context(), file))
}

func (h Handler) updateDraft(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.updateWizardDraft(c, record)
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid draft ID")
	}
	existing, _, err := h.findDraft(c)
	if err != nil {
		return err
	}
	if err := canAccessDraft(c.Context(), existing.UploaderSubject, existing.SiteID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	patch, err := h.parseDraftPatch(c)
	if err != nil {
		return err
	}
	if patch.hasLines {
		if err := clearDraftAssetFlags(patch.lines); err != nil {
			return err
		}
	}
	if patch.hasSiteID {
		if !sameOptionalUUID(existing.SiteID, uuidText(patch.siteID)) {
			if err := requireSiteAnyPermission(c.Context(), uuidText(patch.siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
				return err
			}
		}
		if err := h.validateSiteExists(c.Context(), patch.siteID); err != nil {
			return err
		}
	}
	if patch.hasAccountID {
		if err := h.requireAccountChange(c.Context(), existing.AccountID, patch.accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
	}

	qty := existing.Quantity
	if patch.hasQuantity {
		qty = patch.quantity
	}
	unit := existing.QuantityUnit
	if patch.hasQuantityUnit {
		unit = patch.quantityUnit
	}
	if patch.hasQuantity || patch.hasQuantityUnit {
		if err := validateDraftQuantityPair(qty, unit); err != nil {
			return err
		}
	}
	extras := existing.Extras
	if patch.hasExtras {
		extras = patch.extras
	}
	lines := existing.Lines
	if patch.hasLines {
		lines = patch.lines
	}
	if patch.hasExtras || patch.hasLines {
		if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
			return expenseFieldError(err)
		}
	}

	update := DraftUpdate{
		ID:               id,
		Actor:            identity.Subject(c),
		SetTitle:         patch.hasTitle,
		Title:            patch.title,
		SetCategoryID:    patch.hasCategoryID,
		CategoryID:       patch.categoryID,
		SetAmount:        patch.hasAmount,
		EnteredAmount:    patch.enteredAmount,
		AmountMinorUnits: patch.amountMinorUnits,
		SetQuantity:      patch.hasQuantity || patch.hasQuantityUnit,
		Quantity:         qty,
		QuantityUnit:     unit,
		SetNotes:         patch.hasNotes,
		Notes:            patch.notes,
		SetReferenceNo:   patch.hasReferenceNo,
		ReferenceNo:      patch.referenceNo,
		SetPurchaseAt:    patch.hasPurchaseAt,
		PurchaseAt:       patch.purchaseAt,
		SetDueOn:         patch.hasDueOn,
		DueOn:            patch.dueOn,
		SetAccount:       patch.hasAccountID,
		AccountID:        patch.accountID,
		SetProviderID:    patch.hasProviderID,
		ProviderID:       patch.providerID,
		SetSiteID:        patch.hasSiteID,
		SiteID:           patch.siteID,
		SetPaidAmount:    patch.hasPaidAmount,
		PaidAmount:       patch.paidAmount,
		SetPaymentMethod: patch.hasPaymentMethod,
		PaymentMethod:    patch.paymentMethod,
		SetPaidAt:        patch.hasPaidAt,
		PaidAt:           patch.paidAt,
		SetPaidAll:       patch.hasPaidAll,
		PaidAll:          patch.paidAll,
		SetStep:          patch.hasStep,
		Step:             patch.step,
		SetExtras:        patch.hasExtras,
		Extras:           extras,
		SetLines:         patch.hasLines,
		Lines:            lines,
	}

	var newKey *string
	if len(patch.contents) > 0 {
		effectiveCategoryID := existing.CategoryID
		if patch.hasCategoryID {
			effectiveCategoryID = uuidText(patch.categoryID)
		}
		if err := h.checkAttachmentAllowedForCategory(c.Context(), effectiveCategoryID); err != nil {
			return coreFieldToggleError(err)
		}
		key, name, mType, size, uploadErr := h.uploadDraftFile(c.Context(), patch.filename, patch.mediaType, patch.contents)
		if uploadErr != nil {
			return draftStoreError(c, uploadErr, "unable to check storage limit")
		}
		sum := storedFinanceChecksum(c.Context(), key, patch.contents)
		newKey = &key
		update.SetFile = true
		update.ObjectKey = newKey
		update.OriginalFilename = &name
		update.MediaType = &mType
		update.FileSize = &size
		update.SHA256 = &sum
	} else if patch.removeFile {
		update.SetFile = true
	}

	persisted := false
	defer func() {
		if !persisted {
			h.deleteObjectBestEffort(c.Context(), newKey)
		}
	}()

	oldKey, err := h.Store.UpdateDraft(c.Context(), update)
	if err != nil {
		return draftStoreError(c, err, "unable to update expense draft")
	}
	persisted = true
	h.deleteObjectBestEffort(c.Context(), oldKey)

	updated, _, err := h.findDraft(c)
	if err != nil {
		return err
	}
	return c.JSON(maskDraftForCaller(c.Context(), h.populateDraftAllowedActions(c.Context(), updated)))
}

func (h Handler) postDraft(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.postWizardDraft(c, record)
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid draft ID")
	}
	patch, err := h.parseDraftPatch(c)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(patch.idempotencyKey) > 64 {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, errPaymentIdempotencyKey.Error())
	}

	existing, _, err := h.Store.DraftOrAssetSale(c.Context(), id.String())
	if errors.Is(err, ErrExpenseNotFound) {
		if patch.idempotencyKey != "" {
			if storedID, storedHash, found, lookupErr := h.Store.ExpenseByCreationKey(c.Context(), patch.idempotencyKey); lookupErr == nil && found {
				if storedID != id.String() || (storedHash != "" && storedHash != draftPostRequestHash(id.String(), patch.idempotencyKey, patch)) {
					return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, ErrIdempotencyKeyConflict.Error())
				}
				replayed, _, loadErr := h.Store.Expense(c.Context(), storedID)
				if loadErr == nil {
					if err := requireSiteEntryAccess(c.Context(), replayed.SiteID, replayed.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
						return err
					}
					return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), replayed)))
				}
			}
		}
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseNotFound, "expense draft not found")
	}
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load expense draft")
	}
	if err := canAccessDraft(c.Context(), existing.UploaderSubject, existing.SiteID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	// Merge optional post overrides with stored draft fields, then run the exact
	// posted expense validation rules.
	title := existing.Title
	if patch.hasTitle {
		title = patch.title
	}
	if title != nil && utf8.RuneCountInString(*title) > 200 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidTitle, "title must be at most 200 characters")
	}
	notes := existing.Notes
	if patch.hasNotes {
		notes = patch.notes
	}
	if notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidNotes, "notes must be at most 10000 characters")
	}
	referenceNo := existing.ReferenceNo
	if patch.hasReferenceNo {
		referenceNo = patch.referenceNo
	}
	if referenceNo != nil && utf8.RuneCountInString(*referenceNo) > maxReferenceNoLen {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidReferenceNo, "reference_no must be at most 120 characters")
	}

	var categoryID uuid.UUID
	var category ExpenseCategory
	if patch.hasCategoryID {
		if patch.categoryID == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")
		}
		cat, catErr := h.Store.Category(c.Context(), *patch.categoryID)
		if catErr != nil || !cat.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
		category = cat
		categoryID = *patch.categoryID
	} else if existing.CategoryID != nil {
		parsedCat, parseErr := uuid.Parse(*existing.CategoryID)
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")
		}
		cat, catErr := h.Store.Category(c.Context(), parsedCat)
		if catErr != nil || !cat.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "expense category is unavailable")
		}
		category = cat
		categoryID = parsedCat
	} else {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryIDRequired, "valid category_id is required")
	}

	// An asset-sale draft posts as an in entry: its category must be one an incoming
	// entry may carry, and no asset line is checked or registered.
	assetSale := existing.Type == EntryTypeIn
	if assetSale && !assetSaleCategoryNatures[category.Nature] {
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryUnavailable, "category is not valid for an asset sale")
	}

	var enteredAmount string
	if patch.hasAmount {
		if patch.enteredAmount != nil {
			enteredAmount = *patch.enteredAmount
		}
	} else if existing.EnteredAmount != nil {
		enteredAmount = *existing.EnteredAmount
	}
	minorUnits, err := toMinorUnits(enteredAmount)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount must be a positive whole Toman value")
	}

	qty := existing.Quantity
	if patch.hasQuantity {
		qty = patch.quantity
	}
	unit := existing.QuantityUnit
	if patch.hasQuantityUnit {
		unit = patch.quantityUnit
	}
	if err := validateDraftQuantityPair(qty, unit); err != nil {
		return err
	}

	purchaseAt := time.Now().UTC()
	if patch.hasPurchaseAt {
		if patch.purchaseAt != nil {
			purchaseAt = *patch.purchaseAt
		}
	} else if existing.PurchaseAt != nil {
		purchaseAt = existing.PurchaseAt.UTC()
	}

	var dueOn *time.Time
	if patch.hasDueOn {
		dueOn = patch.dueOn
	} else if existing.DueOn != nil && *existing.DueOn != "" {
		parsed, err := time.Parse("2006-01-02", *existing.DueOn)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, errExpenseDueOnInvalid.Error())
		}
		dueOn = &parsed
	}

	var accountID *uuid.UUID
	if patch.hasAccountID {
		accountID = patch.accountID
	} else if existing.AccountID != nil {
		accountID, err = h.activeAccount(c, *existing.AccountID)
		if err != nil {
			return err
		}
	}
	// Posting a draft uses its account, so the account's site applies whether
	// or not this request changes it.
	if err := h.requireAccountIDSiteAccess(c.Context(), accountID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}

	var providerID *uuid.UUID
	if patch.hasProviderID {
		providerID = patch.providerID
	} else if existing.ProviderID != nil {
		providerID, err = h.activeProvider(c, *existing.ProviderID)
		if err != nil {
			return err
		}
	}

	var siteID *uuid.UUID
	if patch.hasSiteID {
		siteID = patch.siteID
	} else if existing.SiteID != nil {
		siteID, err = parseOptionalSiteID(*existing.SiteID)
		if err != nil {
			return err
		}
	}
	if !sameOptionalUUID(existing.SiteID, uuidText(siteID)) {
		if err := requireSiteAnyPermission(c.Context(), uuidText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
			return err
		}
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}

	extras := existing.Extras
	if patch.hasExtras {
		extras = patch.extras
	}
	lines := existing.Lines
	if patch.hasLines {
		lines = patch.lines
	} else {
		// A stored draft line carries no asset decision (the flag is cleared on save),
		// so posting decides it from the default.
		for i := range lines {
			lines[i].RegisterAsAsset = nil
		}
	}
	if assetSale {
		if err := refuseAssetSaleLines(lines); err != nil {
			return err
		}
	} else if err := h.checkAssetLines(c, EntryTypeOut, &categoryID, siteID, lines); err != nil {
		return err
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
		return expenseFieldError(err)
	}
	remainingAttachments := existing.AttachmentCount
	if patch.removeFile && len(patch.contents) == 0 && remainingAttachments > 0 {
		remainingAttachments--
	}
	hasAttachment := remainingAttachments > 0 || len(patch.contents) > 0
	if err := ValidateCategoryCoreFields(category.FieldToggles, CoreFieldPresence{
		Counterparty: providerID != nil,
		Site:         siteID != nil,
		ItemLines:    len(lines) > 0,
		Attachment:   hasAttachment,
	}); err != nil {
		return coreFieldToggleError(err)
	}
	if err := h.validateOwnerEntryParty(c.Context(), category.Nature, nil, providerID); err != nil {
		return err
	}

	paidAmount := existing.PaidAmount
	if patch.hasPaidAmount {
		paidAmount = patch.paidAmount
	}
	paymentMethod := existing.PaymentMethod
	if patch.hasPaymentMethod {
		paymentMethod = patch.paymentMethod
	}
	paidAt := existing.PaidAt
	if patch.hasPaidAt {
		paidAt = patch.paidAt
	}

	var initialPayment *ExpensePaymentInsert
	if paidAmount != nil && strings.TrimSpace(*paidAmount) != "" && !isZeroAmount(strings.TrimSpace(*paidAmount)) {
		if accountID == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, errExpenseAccountRequired.Error())
		}
		paidText := strings.TrimSpace(*paidAmount)
		paidMinor, err := toMinorUnits(paidText)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, errExpensePaymentInvalid.Error())
		}
		method := "cash"
		if paymentMethod != nil && strings.TrimSpace(*paymentMethod) != "" {
			method = strings.ToLower(strings.TrimSpace(*paymentMethod))
		}
		if !validPaymentMethod(method) {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, errExpensePaymentMethod.Error())
		}
		paidBig, paidOK := new(big.Int).SetString(paidMinor, 10)
		totalBig, totalOK := new(big.Int).SetString(minorUnits, 10)
		if !paidOK || !totalOK || paidBig.Cmp(totalBig) > 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentExceedsExpenseTotal, errExpensePaymentExceedsTotal.Error())
		}
		resolvedPaidAt := purchaseAt
		if paidAt != nil && !paidAt.IsZero() {
			resolvedPaidAt = paidAt.UTC()
		}
		initialPayment = &ExpensePaymentInsert{
			EnteredAmount:    paidText,
			AmountMinorUnits: paidMinor,
			Method:           method,
			PaidAt:           resolvedPaidAt,
		}
	}
	if err := requireEntryWriteAmountLimit(c.Context(), uuidText(siteID), existing.UploaderSubject, false, minorUnits); err != nil {
		return respondAmountLimit(c, err)
	}
	if initialPayment != nil {
		if err := requireImmediatePaymentAmountLimit(c.Context(), uuidText(siteID), initialPayment.AmountMinorUnits); err != nil {
			return respondAmountLimit(c, err)
		}
	}

	var creationKey, creationHash *string
	if patch.idempotencyKey != "" {
		k := patch.idempotencyKey
		hVal := draftPostRequestHash(id.String(), k, patch)
		creationKey, creationHash = &k, &hVal
	}

	var (
		newKey, filename, mediaType, sha256Sum *string
		fileSize                               *int64
		setFile                                bool
	)
	if len(patch.contents) > 0 {
		key, name, mType, size, uploadErr := h.uploadDraftFile(c.Context(), patch.filename, patch.mediaType, patch.contents)
		if uploadErr != nil {
			return draftStoreError(c, uploadErr, "unable to check storage limit")
		}
		sum := storedFinanceChecksum(c.Context(), key, patch.contents)
		newKey, filename, mediaType, fileSize, sha256Sum = &key, &name, &mType, &size, &sum
		setFile = true
	} else if patch.removeFile {
		setFile = true
	}
	persisted := false
	defer func() {
		if !persisted {
			h.deleteObjectBestEffort(c.Context(), newKey)
		}
	}()

	oldKey, err := h.Store.PostDraft(c.Context(), DraftPost{
		ID:               id,
		Actor:            identity.Subject(c),
		Title:            title,
		CategoryID:       categoryID,
		EnteredAmount:    enteredAmount,
		AmountMinorUnits: minorUnits,
		Quantity:         qty,
		QuantityUnit:     unit,
		Notes:            notes,
		ReferenceNo:      referenceNo,
		PurchaseAt:       purchaseAt,
		DueOn:            dueOn,
		AccountID:        accountID,
		ProviderID:       providerID,
		SiteID:           siteID,
		InitialPayment:   initialPayment,
		Extras:           extras,
		Lines:            lines,
		SetFile:          setFile,
		OriginalFilename: filename,
		MediaType:        mediaType,
		FileSize:         fileSize,
		ObjectKey:        newKey,
		SHA256:           sha256Sum,
		CreationKey:      creationKey,
		CreationHash:     creationHash,
	})
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		if errors.Is(err, errExpenseCreationKeyTaken) {
			return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, ErrIdempotencyKeyConflict.Error())
		}
		return paymentError(err, "unable to post expense draft")
	}
	persisted = true
	h.deleteObjectBestEffort(c.Context(), oldKey)

	if assetSale {
		// An in entry is read through the entries view, as POST /entries answers it.
		entry, err := h.Store.Entry(c.Context(), id.String())
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load posted entry")
		}
		return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), entry)))
	}
	posted, _, err := h.Store.Expense(c.Context(), id.String())
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load posted expense")
	}
	return c.JSON(maskExpenseForCaller(c.Context(), h.populateExpenseAllowedActions(c.Context(), posted)))
}

func (h Handler) deleteDraft(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.deleteWizardDraft(c, record)
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid draft ID")
	}
	existing, _, err := h.findDecisionDraft(c)
	if err != nil {
		return err
	}
	if err := canAccessDraft(c.Context(), existing.UploaderSubject, existing.SiteID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	deletedKeys, err := h.Store.DeleteDraft(c.Context(), id, identity.Subject(c))
	if err != nil {
		return paymentError(err, "unable to delete expense draft")
	}
	for i := range deletedKeys {
		h.deleteObjectBestEffort(c.Context(), &deletedKeys[i])
	}
	return c.SendStatus(fiber.StatusNoContent)
}
