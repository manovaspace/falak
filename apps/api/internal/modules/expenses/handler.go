package expenses

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
)

const defaultMaxUpload = 10 << 20

type Handler struct {
	Store     Store
	Storage   storage.ObjectStore
	Items     ItemPort
	MaxUpload int64
	Auth      identity.Authenticator
}

type Expense struct {
	ID               string  `json:"id"`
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

	// Derived from the payment ledger on every read; never stored on expenses.
	PaidEnteredAmount      string    `json:"paid_entered_amount"`
	PaidMinorUnits         string    `json:"paid_minor_units"`
	RemainingEnteredAmount string    `json:"remaining_entered_amount"`
	RemainingMinorUnits    string    `json:"remaining_minor_units"`
	Status                 string    `json:"status"`
	IsOverdue              bool      `json:"is_overdue"`
	Payments               []Payment `json:"payments,omitempty"`

	Quantity         *string        `json:"quantity,omitempty"`
	QuantityUnit     *string        `json:"quantity_unit,omitempty"`
	Notes            *string        `json:"notes,omitempty"`
	Extras           map[string]any `json:"extras,omitempty"`
	Lines            []ExpenseLine  `json:"lines,omitempty"`
	PurchaseAt       time.Time      `json:"purchase_at"`
	UploaderSubject  string         `json:"uploader_subject"`
	UploaderName     string         `json:"uploader_name"`
	OriginalFilename *string        `json:"original_filename"`
	MediaType        *string        `json:"media_type"`
	FileSize         *int64         `json:"file_size"`
	CreatedAt        time.Time      `json:"created_at"`
}

// ExpenseLine is one relational line item on an expense. The table exists for
// every organization; the capability flag only changes whether writes accept
// lines (ADR-053).
type ExpenseLine struct {
	ID          string         `json:"id"`
	ExpenseID   string         `json:"expense_id,omitempty"`
	ItemID      *string        `json:"item_id,omitempty"`
	Description string         `json:"description"`
	Quantity    float64        `json:"quantity"`
	UnitPrice   float64        `json:"unit_price"`
	TotalPrice  float64        `json:"total_price"`
	Extras      map[string]any `json:"extras,omitempty"`
}

func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Get("/expense-categories", h.Auth.Middleware(identity.PermissionExpensesRead), h.categories)
	api.Post("/expenses", h.Auth.Middleware(identity.PermissionExpensesWrite), h.create)
	api.Get("/expenses", h.Auth.Middleware(identity.PermissionExpensesRead), h.list)
	// Field configuration precedes the expense-by-id routes so "field-config"
	// is never read as an expense id.
	api.Get("/expenses/field-config", h.Auth.Middleware(identity.PermissionExpensesRead), h.getFieldConfig)
	api.Put("/expenses/field-config", h.Auth.Middleware(identity.PermissionExpensesWrite), h.saveFieldConfig)
	api.Get("/expenses/export.csv", h.Auth.Middleware(identity.PermissionExpensesExport), h.exportCSV)
	// Payment routes precede the expense-by-id routes so "payments" is never
	// read as an expense id.
	api.Post("/expenses/:id/payments", h.Auth.Middleware(identity.PermissionExpensesPaymentsRecord), h.recordPayment)
	api.Post("/expenses/:id/payments/:paymentId/void", h.Auth.Middleware(identity.PermissionExpensesPaymentsRecord), h.voidPayment)
	api.Get("/expenses/:id/file", h.Auth.Middleware(identity.PermissionExpensesRead), h.download)
	api.Get("/expenses/:id", h.Auth.Middleware(identity.PermissionExpensesRead), h.get)
	api.Put("/expenses/:id", h.Auth.Middleware(identity.PermissionExpensesWrite), h.update)
}

func (h Handler) categories(c fiber.Ctx) error {
	list, err := h.Store.Categories(c.Context())
	if err != nil {
		return fiber.NewError(500, "unable to list expense categories")
	}
	return c.JSON(list)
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
		return "", "", nil, fiber.NewError(413, "expense file exceeds the configured size limit")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", nil, fiber.NewError(400, "unable to read expense file")
	}
	defer func() { _ = file.Close() }()
	contents, err = io.ReadAll(io.LimitReader(file, maxUpload+1))
	if err != nil {
		return "", "", nil, fiber.NewError(400, "unable to read expense file")
	}
	if int64(len(contents)) > maxUpload {
		return "", "", nil, fiber.NewError(413, "expense file exceeds the configured size limit")
	}
	mediaType = http.DetectContentType(contents[:min(512, len(contents))])
	if mediaType != "application/pdf" && mediaType != "image/jpeg" && mediaType != "image/png" {
		return "", "", nil, fiber.NewError(415, "expense must be a PDF, JPEG, or PNG")
	}
	return fileHeader.Filename, mediaType, contents, nil
}

func (h Handler) create(c fiber.Ctx) error {
	filename, mediaType, contents, err := h.readExpenseFile(c)
	if err != nil {
		return err
	}
	categoryID, err := uuid.Parse(strings.TrimSpace(c.FormValue("category_id")))
	if err != nil {
		return fiber.NewError(400, "valid category_id is required")
	}
	var active bool
	if active, err = h.Store.CategoryActive(c.Context(), categoryID); err != nil || !active {
		return fiber.NewError(400, "expense category is unavailable")
	}
	categoryNameFA, categoryNameEN, err := h.Store.CategoryNames(c.Context(), categoryID)
	if err != nil {
		return fiber.NewError(400, "expense category is unavailable")
	}
	amount := strings.TrimSpace(c.FormValue("amount"))
	minorUnits, err := toMinorUnits(amount)
	if err != nil {
		return fiber.NewError(400, "amount must be a positive whole Toman value")
	}
	var quantity *string
	var quantityUnit *string
	quantityText := strings.TrimSpace(c.FormValue("quantity"))
	unit := strings.TrimSpace(c.FormValue("quantity_unit"))
	if quantityText != "" || unit != "" {
		if !validQuantity(quantityText, unit) {
			return fiber.NewError(400, "quantity and a supported unit must be provided together")
		}
		quantity = &quantityText
		quantityUnit = &unit
	}
	purchaseAt := time.Now().UTC()
	if value := strings.TrimSpace(c.FormValue("purchase_at")); value != "" {
		purchaseAt, err = time.Parse(time.RFC3339, value)
		if err != nil {
			return fiber.NewError(400, "purchase_at must be an ISO-8601 instant")
		}
		purchaseAt = purchaseAt.UTC()
	}
	var dueOn *string
	if value := strings.TrimSpace(c.FormValue("due_on")); value != "" {
		dueOn = &value
	}
	// No paid_amount means no payment, whatever payment_method or paid_at say.
	var initialPayment *CreatePaymentInput
	if paidAmount := strings.TrimSpace(c.FormValue("paid_amount")); paidAmount != "" {
		paidMinor, err := toMinorUnits(paidAmount)
		if err != nil {
			return fiber.NewError(400, "paid_amount must be a positive whole Toman value")
		}
		method := strings.ToLower(strings.TrimSpace(c.FormValue("payment_method")))
		if method == "" {
			method = "cash"
		}
		paidAt := purchaseAt
		if value := strings.TrimSpace(c.FormValue("paid_at")); value != "" {
			paidAt, err = time.Parse(time.RFC3339, value)
			if err != nil {
				return fiber.NewError(400, "paid_at must be an ISO-8601 instant")
			}
			paidAt = paidAt.UTC()
		}
		initialPayment = &CreatePaymentInput{EnteredAmount: paidAmount, AmountMinorUnits: paidMinor, Method: method, PaidAt: paidAt}
	}
	extras, err := decodeExtrasForm(c.FormValue("extras"))
	if err != nil {
		return fiber.NewError(400, "extras must be a JSON object")
	}
	lines, err := decodeLinesForm(c.FormValue("lines"))
	if err != nil {
		return fiber.NewError(400, "lines must be a JSON array")
	}
	if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
		return expenseFieldError(err)
	}
	created, err := NewExpenseCreationApplication(h.Store, h.Storage).Create(c.Context(), CreateExpenseInput{
		Title: c.FormValue("title"), CategoryID: categoryID.String(),
		EnteredAmount: amount, AmountMinorUnits: minorUnits,
		Quantity: quantity, QuantityUnit: quantityUnit, Notes: c.FormValue("notes"),
		PurchaseAt: purchaseAt, UploaderSubject: identity.Subject(c),
		OriginalFilename: filename, MediaType: mediaType, Contents: contents,
		DueOn: dueOn, InitialPayment: initialPayment, Extras: extras, Lines: lines,
	})
	if err != nil {
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		switch err {
		case errExpenseStorageUnavailable, errExpenseUpload:
			return fiber.NewError(503, err.Error())
		case errExpenseTitleTooLong, errExpenseNotesTooLong, errExpenseDueOnInvalid, errExpensePaymentInvalid, errExpensePaymentExceedsTotal, errExpensePaymentMethod:
			return fiber.NewError(400, err.Error())
		default:
			return fiber.NewError(500, "unable to save expense metadata")
		}
	}
	created.CategoryNameFA, created.CategoryNameEN = categoryNameFA, categoryNameEN
	created.CurrencyLabel = "Rial"
	return c.Status(201).JSON(created)
}

func (h Handler) list(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	where, args, rank, err := expenseFilters(c)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	// A search still ranks prefix, contains, and fuzzy hits ahead of the time
	// sorts; the value sorts order by the key the caller asked for.
	sort, err := expenseSort(c.Query("sort"))
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	order := " ORDER BY "
	if rank != "" && sort.ranked {
		order += rank + ","
	}
	order += sort.orderBy
	total, err := h.Store.CountExpenses(c.Context(), where, args)
	if err != nil {
		return fiber.NewError(500, "unable to count expenses")
	}
	items, err := h.Store.ListExpenses(c.Context(), ExpenseListQuery{
		Where: where, Args: args, Order: order,
		PageSize: page.PageSize, Offset: page.Offset(),
	})
	if err != nil {
		return fiber.NewError(500, "unable to list expenses")
	}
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
	"remaining_desc": {orderBy: "(r.amount_minor_units - pay.paid) DESC,r.id DESC"},
	"due_asc":        {orderBy: "r.due_on ASC NULLS LAST,r.id ASC"},
}

func expenseSort(value string) (expenseSortSpec, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "newest"
	}
	spec, ok := expenseSorts[value]
	if !ok {
		return expenseSortSpec{}, fmt.Errorf("sort must be newest, oldest, amount_desc, amount_asc, remaining_desc, or due_asc")
	}
	return spec, nil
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
		return fmt.Sprintf(`(CASE WHEN pay.paid = 0 THEN 'unpaid' WHEN pay.paid >= r.amount_minor_units THEN 'paid' ELSE 'partial' END) = $%d`, next), true, nil
	case statusFilterOverdue:
		return `(r.due_on IS NOT NULL AND r.due_on < (now() AT TIME ZONE 'Asia/Tehran')::date AND pay.paid < r.amount_minor_units)`, false, nil
	default:
		return "", false, fmt.Errorf("status must be unpaid, partial, paid, or overdue")
	}
}

func likeEscaped(value string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value)
}

func expenseFilters(c fiber.Ctx) (string, []any, string, error) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 6)
	rank := ""
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if value := strings.TrimSpace(c.Query("q")); value != "" {
		if len(value) > 200 {
			return "", nil, "", fmt.Errorf("q must be at most 200 characters")
		}
		// Escape LIKE metacharacters before the database normalises the term, so
		// a literal % or _ in the search stays literal.
		args = append(args, likeEscaped(value))
		normalized := fmt.Sprintf("search_norm($%d)", len(args))
		starts := func(column string) string {
			return "search_norm(" + column + ") LIKE " + normalized + " || '%'"
		}
		contains := func(column string) string {
			return "search_norm(" + column + ") LIKE '%' || " + normalized + " || '%'"
		}
		fuzzy := func(column string) string {
			return "(search_norm(" + column + ") % " + normalized + " AND similarity(search_norm(" + column + "), " + normalized + ") > 0.3)"
		}
		conditions = append(conditions, "("+starts("r.title")+" OR "+starts("r.notes")+" OR "+starts("r.original_filename")+
			" OR "+contains("r.title")+" OR "+contains("r.notes")+" OR "+contains("r.original_filename")+
			" OR "+fuzzy("r.title")+" OR "+fuzzy("r.notes")+" OR "+fuzzy("r.original_filename")+")")
		// Prefix beats contains, which beats a fuzzy hit; ties fall through to
		// the purchase date in the list query.
		rank = "CASE WHEN " + starts("r.title") + " OR " + starts("r.notes") + " OR " + starts("r.original_filename") +
			" THEN 0 WHEN " + contains("r.title") + " OR " + contains("r.notes") + " OR " + contains("r.original_filename") +
			" THEN 1 ELSE 2 END"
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
			return "", nil, "", fmt.Errorf("category_id must be a UUID")
		}
		add(`r.category_id=$%d`, categoryID)
	}
	if value := strings.TrimSpace(c.Query("from")); value != "" {
		from, err := parseFilterTime(value, false)
		if err != nil {
			return "", nil, "", fmt.Errorf("from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		add(`r.purchase_at >= $%d`, from)
	}
	if value := strings.TrimSpace(c.Query("to")); value != "" {
		to, err := parseFilterTime(value, true)
		if err != nil {
			return "", nil, "", fmt.Errorf("to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		add(`r.purchase_at < $%d`, to)
	}
	if len(conditions) == 0 {
		return "", args, rank, nil
	}
	return " WHERE " + strings.Join(conditions, " AND "), args, rank, nil
}

func parseFilterTime(value string, endOfDay bool) (time.Time, error) {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return time.Time{}, err
	}
	if date, err := time.ParseInLocation("2006-01-02", value, location); err == nil {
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
	var request struct {
		Amount         string     `json:"amount"`
		Method         string     `json:"method"`
		PaidAt         *time.Time `json:"paid_at"`
		Reference      string     `json:"reference"`
		Note           string     `json:"note"`
		IdempotencyKey string     `json:"idempotency_key"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "invalid payment body")
	}
	var paidAt time.Time
	if request.PaidAt != nil {
		paidAt = request.PaidAt.UTC()
	}
	payment, err := NewPaymentApplication(h.Store).Record(c.Context(), RecordPaymentInput{
		ExpenseID:      c.Params("id"),
		EnteredAmount:  request.Amount,
		Method:         request.Method,
		PaidAt:         paidAt,
		Reference:      request.Reference,
		Note:           request.Note,
		ActorSubject:   identity.Subject(c),
		IdempotencyKey: request.IdempotencyKey,
	})
	if err != nil {
		return paymentError(err, "unable to save expense payment")
	}
	return c.Status(201).JSON(payment)
}

func (h Handler) voidPayment(c fiber.Ctx) error {
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "invalid void body")
	}
	payment, err := NewPaymentApplication(h.Store).Void(c.Context(), c.Params("id"), c.Params("paymentId"), identity.Subject(c), request.Reason)
	if err != nil {
		return paymentError(err, "unable to void expense payment")
	}
	return c.JSON(payment)
}

// paymentError maps expense payment errors onto the HTTP envelope: a stale
// ledger is 409, a missing row is 404, and caller input is 400. The fallback
// names the operation so a database failure never reads as a payment failure.
func paymentError(err error, fallback string) error {
	var overpayment *OverpaymentError
	var belowPaid *TotalBelowPaidError
	switch {
	case errors.As(err, &overpayment), errors.As(err, &belowPaid):
		return fiber.NewError(409, err.Error())
	case errors.Is(err, ErrExpenseNotFound), errors.Is(err, ErrPaymentNotFound):
		return fiber.NewError(404, err.Error())
	case errors.Is(err, ErrPaymentAlreadyVoided), errors.Is(err, ErrIdempotencyKeyConflict):
		return fiber.NewError(409, err.Error())
	case errors.Is(err, errInvalidExpenseID), errors.Is(err, errInvalidPaymentID),
		errors.Is(err, errPaymentAmount), errors.Is(err, errPaymentMethod),
		errors.Is(err, errPaymentReference), errors.Is(err, errPaymentNote),
		errors.Is(err, errPaymentIdempotencyKey), errors.Is(err, errPaymentActor),
		errors.Is(err, errVoidReason):
		return fiber.NewError(400, err.Error())
	default:
		return fiber.NewError(500, fallback)
	}
}

func (h Handler) get(c fiber.Ctx) error {
	item, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(item)
}

func (h Handler) find(c fiber.Ctx) (Expense, *string, error) {
	item, key, err := h.Store.Expense(c.Context(), c.Params("id"))
	switch {
	case err == nil:
		return item, key, nil
	case errors.Is(err, errInvalidExpenseID):
		return Expense{}, nil, fiber.NewError(400, "invalid expense ID")
	case errors.Is(err, ErrExpenseNotFound):
		return Expense{}, nil, fiber.NewError(404, "expense not found")
	default:
		return Expense{}, nil, fiber.NewError(500, "unable to load expense")
	}
}

func (h Handler) download(c fiber.Ctx) error {
	item, key, err := h.find(c)
	if err != nil {
		return err
	}
	if key == nil {
		return fiber.NewError(404, "expense has no file")
	}
	if h.Storage == nil {
		return fiber.NewError(503, "expense storage is unavailable")
	}
	file, err := h.Storage.Get(c.Context(), *key)
	if err != nil {
		return fiber.NewError(503, "expense file storage is unavailable")
	}
	// fasthttp owns and closes this ReadCloser after transmission.
	c.Set(fiber.HeaderContentType, *item.MediaType)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": *item.OriginalFilename}))
	return c.SendStream(observability.Stream(c.Context(), file))
}

func (h Handler) update(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(400, "invalid expense ID")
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
	}
	if err := c.Bind().Body(&request); err != nil {
		return fiber.NewError(400, "invalid expense body")
	}
	current, _, err := h.find(c)
	if err != nil {
		return err
	}
	title := current.Title
	if request.Title != nil {
		title = optionalTrim(*request.Title)
	}
	if title != nil && len(*title) > 200 {
		return fiber.NewError(400, "title must be at most 200 characters")
	}
	categoryID := current.CategoryID
	if request.CategoryID != nil {
		parsedCategory, err := uuid.Parse(*request.CategoryID)
		if err != nil {
			return fiber.NewError(400, "invalid category_id")
		}
		var active bool
		if active, err = h.Store.CategoryActive(c.Context(), parsedCategory); err != nil || !active {
			return fiber.NewError(400, "expense category is unavailable")
		}
		categoryID = parsedCategory.String()
	}
	amount := current.EnteredAmount
	if request.Amount != nil {
		amount = strings.TrimSpace(*request.Amount)
	}
	minor, err := toMinorUnits(amount)
	if err != nil {
		return fiber.NewError(400, "amount must be a positive whole Toman value")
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
			return fiber.NewError(400, "quantity and quantity_unit must be provided together")
		}
		if !validQuantity(*quantity, *unit) {
			return fiber.NewError(400, "invalid quantity or unit")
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
	if notes != nil && len(*notes) > 10000 {
		return fiber.NewError(400, "notes must be at most 10000 characters")
	}
	// due_on is three-state: a valid date sets it, null or an empty string clears
	// it, and an absent field keeps it. RawMessage preserves that distinction.
	setDueOn := len(request.DueOn) > 0
	var dueOn *time.Time
	if setDueOn {
		if raw := bytes.TrimSpace(request.DueOn); !bytes.Equal(raw, []byte("null")) {
			var value string
			if err := json.Unmarshal(raw, &value); err != nil {
				return fiber.NewError(400, "due_on must be a calendar date (YYYY-MM-DD) or null")
			}
			if value = strings.TrimSpace(value); value != "" {
				parsed, err := time.Parse("2006-01-02", value)
				if err != nil {
					return fiber.NewError(400, "due_on must be a calendar date (YYYY-MM-DD) or null")
				}
				dueOn = &parsed
			}
		}
	}
	setExtras := len(request.Extras) > 0
	extras := current.Extras
	if setExtras {
		if extras, err = decodeExtrasJSON(request.Extras); err != nil {
			return fiber.NewError(400, "extras must be a JSON object")
		}
	}
	setLines := len(request.Lines) > 0
	lines := current.Lines
	if setLines {
		if lines, err = decodeLinesJSON(request.Lines); err != nil {
			return fiber.NewError(400, "lines must be a JSON array")
		}
	}
	if setExtras || setLines {
		if err := validateExpenseFields(c.Context(), h.Store, h.Items, extras, lines); err != nil {
			return expenseFieldError(err)
		}
	}
	err = h.Store.UpdateExpense(c.Context(), ExpenseUpdate{
		ID: id, Title: title, CategoryID: categoryID,
		EnteredAmount: amount, AmountMinorUnits: minor,
		Quantity: quantity, QuantityUnit: unit, Notes: notes, PurchaseAt: purchaseAt,
		SetDueOn: setDueOn, DueOn: dueOn,
		SetExtras: setExtras, Extras: extras,
		SetLines: setLines, Lines: lines,
	})
	switch {
	case err == nil:
	case errors.Is(err, ErrExpenseNotFound):
		return fiber.NewError(404, "expense not found")
	case errors.Is(err, errPaymentAmount):
		return paymentError(err, "unable to update expense")
	default:
		var belowPaid *TotalBelowPaidError
		if errors.As(err, &belowPaid) {
			return paymentError(err, "unable to update expense")
		}
		return fiber.NewError(500, "unable to update expense")
	}
	updated, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(updated)
}

func (h Handler) exportCSV(c fiber.Ctx) error {
	where, args, _, err := expenseFilters(c)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	stream, err := h.Store.ExportExpenses(c.Context(), where, args)
	if err != nil {
		return fiber.NewError(500, "unable to export expenses")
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
		return fiber.NewError(500, "unable to load expense field configuration")
	}
	return c.JSON(config)
}

func (h Handler) saveFieldConfig(c fiber.Ctx) error {
	var config OrgFieldConfig
	if err := c.Bind().Body(&config); err != nil {
		return fiber.NewError(400, "invalid field configuration body")
	}
	saved, err := h.Store.SaveFieldConfig(c.Context(), config)
	if err != nil {
		if errors.Is(err, errExpenseLineInvalid) {
			return fiber.NewError(400, err.Error())
		}
		return fiber.NewError(500, "unable to save expense field configuration")
	}
	return c.JSON(saved)
}

// expenseFieldError maps field validation onto the HTTP envelope: caller input
// is 400, while a failed configuration read is a server error.
func expenseFieldError(err error) error {
	if errors.Is(err, errExpenseFieldConfig) {
		return fiber.NewError(500, "unable to load expense field configuration")
	}
	return fiber.NewError(400, err.Error())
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
