package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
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

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/observability"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	orbit "github.com/manovaspace/orbit-observability"
)

const defaultMaxUpload = 10 << 20

type Handler struct {
	DB        *sql.DB
	Storage   storage.ObjectStore
	MaxUpload int64
	Auth      identity.Authenticator
}

type Receipt struct {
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

	// Derived from the payment ledger on every read; never stored on receipts.
	PaidEnteredAmount      string    `json:"paid_entered_amount"`
	PaidMinorUnits         string    `json:"paid_minor_units"`
	RemainingEnteredAmount string    `json:"remaining_entered_amount"`
	RemainingMinorUnits    string    `json:"remaining_minor_units"`
	Status                 string    `json:"status"`
	IsOverdue              bool      `json:"is_overdue"`
	Payments               []Payment `json:"payments,omitempty"`

	Quantity         *string   `json:"quantity,omitempty"`
	QuantityUnit     *string   `json:"quantity_unit,omitempty"`
	Notes            *string   `json:"notes,omitempty"`
	PurchaseAt       time.Time `json:"purchase_at"`
	UploaderSubject  string    `json:"uploader_subject"`
	UploaderName     string    `json:"uploader_name"`
	OriginalFilename *string   `json:"original_filename"`
	MediaType        *string   `json:"media_type"`
	FileSize         *int64    `json:"file_size"`
	CreatedAt        time.Time `json:"created_at"`
}

func (h Handler) RegisterRoutes(api fiber.Router) {
	api.Get("/receipt-categories", h.Auth.Middleware(identity.PermissionReceiptsRead), h.categories)
	api.Post("/receipts", h.Auth.Middleware(identity.PermissionReceiptsWrite), h.create)
	api.Get("/receipts", h.Auth.Middleware(identity.PermissionReceiptsRead), h.list)
	api.Get("/receipts/export.csv", h.Auth.Middleware(identity.PermissionReceiptsExport), h.exportCSV)
	// Payment routes precede the receipt-by-id routes so "payments" is never
	// read as a receipt id.
	api.Post("/receipts/:id/payments", h.Auth.Middleware(identity.PermissionReceiptsPaymentsRecord), h.recordPayment)
	api.Post("/receipts/:id/payments/:paymentId/void", h.Auth.Middleware(identity.PermissionReceiptsPaymentsRecord), h.voidPayment)
	api.Get("/receipts/:id/file", h.Auth.Middleware(identity.PermissionReceiptsRead), h.download)
	api.Get("/receipts/:id", h.Auth.Middleware(identity.PermissionReceiptsRead), h.get)
	api.Put("/receipts/:id", h.Auth.Middleware(identity.PermissionReceiptsWrite), h.update)
}

func (h Handler) categories(c *fiber.Ctx) error {
	rows, err := h.DB.QueryContext(c.UserContext(), `SELECT id,slug,name_fa,name_en,sort_order FROM receipt_categories WHERE is_active=true ORDER BY sort_order,slug`)
	if err != nil {
		return fiber.NewError(500, "unable to list receipt categories")
	}
	defer func() { _ = rows.Close() }()
	type category struct {
		ID        string `json:"id"`
		Slug      string `json:"slug"`
		NameFA    string `json:"name_fa"`
		NameEN    string `json:"name_en"`
		SortOrder int    `json:"sort_order"`
	}
	list := make([]category, 0)
	for rows.Next() {
		var item category
		if err := rows.Scan(&item.ID, &item.Slug, &item.NameFA, &item.NameEN, &item.SortOrder); err != nil {
			return fiber.NewError(500, "unable to list receipt categories")
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return fiber.NewError(500, "unable to list receipt categories")
	}
	return c.JSON(list)
}

// readReceiptFile reads the optional photo. A missing or unreadable form file
// means the receipt is recorded without one; malformed fields fail the checks
// in create.
func (h Handler) readReceiptFile(c *fiber.Ctx) (filename, mediaType string, contents []byte, err error) {
	fileHeader, formErr := c.FormFile("file")
	if formErr != nil || fileHeader == nil {
		return "", "", nil, nil
	}
	maxUpload := h.MaxUpload
	if maxUpload <= 0 {
		maxUpload = defaultMaxUpload
	}
	if fileHeader.Size <= 0 || fileHeader.Size > maxUpload {
		return "", "", nil, fiber.NewError(413, "receipt file exceeds the configured size limit")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", nil, fiber.NewError(400, "unable to read receipt file")
	}
	defer func() { _ = file.Close() }()
	contents, err = io.ReadAll(io.LimitReader(file, maxUpload+1))
	if err != nil {
		return "", "", nil, fiber.NewError(400, "unable to read receipt file")
	}
	if int64(len(contents)) > maxUpload {
		return "", "", nil, fiber.NewError(413, "receipt file exceeds the configured size limit")
	}
	mediaType = http.DetectContentType(contents[:min(512, len(contents))])
	if mediaType != "application/pdf" && mediaType != "image/jpeg" && mediaType != "image/png" {
		return "", "", nil, fiber.NewError(415, "receipt must be a PDF, JPEG, or PNG")
	}
	return fileHeader.Filename, mediaType, contents, nil
}

func (h Handler) create(c *fiber.Ctx) error {
	filename, mediaType, contents, err := h.readReceiptFile(c)
	if err != nil {
		return err
	}
	categoryID, err := uuid.Parse(strings.TrimSpace(c.FormValue("category_id")))
	if err != nil {
		return fiber.NewError(400, "valid category_id is required")
	}
	var active bool
	if err = h.DB.QueryRowContext(c.UserContext(), `SELECT is_active FROM receipt_categories WHERE id=$1`, categoryID).Scan(&active); err != nil || !active {
		return fiber.NewError(400, "receipt category is unavailable")
	}
	var categoryNameFA, categoryNameEN string
	if err = h.DB.QueryRowContext(c.UserContext(), `SELECT name_fa,name_en FROM receipt_categories WHERE id=$1`, categoryID).Scan(&categoryNameFA, &categoryNameEN); err != nil {
		return fiber.NewError(400, "receipt category is unavailable")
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
	created, err := NewReceiptCreationApplication(h.DB, h.Storage).Create(c.UserContext(), CreateReceiptInput{
		Title: c.FormValue("title"), CategoryID: categoryID.String(),
		EnteredAmount: amount, AmountMinorUnits: minorUnits,
		Quantity: quantity, QuantityUnit: quantityUnit, Notes: c.FormValue("notes"),
		PurchaseAt: purchaseAt, UploaderSubject: identity.Subject(c),
		OriginalFilename: filename, MediaType: mediaType, Contents: contents,
		DueOn: dueOn, InitialPayment: initialPayment,
	})
	if err != nil {
		switch err {
		case errReceiptStorageUnavailable, errReceiptUpload:
			return fiber.NewError(503, err.Error())
		case errReceiptTitleTooLong, errReceiptNotesTooLong, errReceiptDueOnInvalid, errReceiptPaymentInvalid, errReceiptPaymentExceedsTotal, errReceiptPaymentMethod:
			return fiber.NewError(400, err.Error())
		default:
			return fiber.NewError(500, "unable to save receipt metadata")
		}
	}
	created.CategoryNameFA, created.CategoryNameEN = categoryNameFA, categoryNameEN
	created.CurrencyLabel = "Rial"
	return c.Status(201).JSON(created)
}

// receiptPaidLateral derives the paid Rial total once per receipt so listing,
// counting, and status filtering share one definition.
const receiptPaidLateral = ` LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipt_payments p WHERE p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`

const receiptCountFrom = ` FROM receipts r JOIN receipt_categories c ON c.id=r.category_id` + receiptPaidLateral

const receiptSelect = `SELECT r.id,r.title,r.category_id,c.name_fa,c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,r.quantity::text,r.quantity_unit,r.notes,r.purchase_at,r.uploader_subject,COALESCE(up.display_name,''),r.original_filename,r.media_type,r.file_size,r.created_at,r.object_key,r.due_on::text,COALESCE(pay.paid,0)::text FROM receipts r JOIN receipt_categories c ON c.id=r.category_id LEFT JOIN fryto_access_subjects up ON up.subject_id=r.uploader_subject` + receiptPaidLateral

func scanReceipt(scanner interface{ Scan(...any) error }) (Receipt, *string, error) {
	var item Receipt
	var objectKey *string
	err := scanner.Scan(&item.ID, &item.Title, &item.CategoryID, &item.CategoryNameFA, &item.CategoryNameEN, &item.CurrencyCode, &item.Denomination, &item.EnteredAmount, &item.AmountMinorUnits, &item.Quantity, &item.QuantityUnit, &item.Notes, &item.PurchaseAt, &item.UploaderSubject, &item.UploaderName, &item.OriginalFilename, &item.MediaType, &item.FileSize, &item.CreatedAt, &objectKey, &item.DueOn, &item.PaidMinorUnits)
	item.CurrencyLabel = "Rial"
	return item, objectKey, err
}

func (h Handler) list(c *fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	where, args, rank, err := receiptFilters(c)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	// A search still ranks prefix, contains, and fuzzy hits ahead of the time
	// sorts; the value sorts order by the key the caller asked for.
	sort, err := receiptSort(c.Query("sort"))
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	order := " ORDER BY "
	if rank != "" && sort.ranked {
		order += rank + ","
	}
	order += sort.orderBy
	var total int
	if err := h.DB.QueryRowContext(c.UserContext(), `SELECT count(*)`+receiptCountFrom+where, args...).Scan(&total); err != nil {
		return fiber.NewError(500, "unable to count receipts")
	}
	queryArgs := append(append([]any{}, args...), page.PageSize, page.Offset())
	rows, err := h.DB.QueryContext(c.UserContext(), receiptSelect+where+order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return fiber.NewError(500, "unable to list receipts")
	}
	defer func() { _ = rows.Close() }()
	items := make([]Receipt, 0)
	today := todayTehran(time.Now())
	for rows.Next() {
		item, _, err := scanReceipt(rows)
		if err != nil {
			return fiber.NewError(500, "unable to list receipts")
		}
		deriveReceiptForDay(&item, today)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return fiber.NewError(500, "unable to list receipts")
	}
	return c.JSON(pagination.Result[Receipt]{Items: items, Page: page.Page, PageSize: page.PageSize, Total: total})
}

// receiptSortSpec is one accepted sort: the ORDER BY body and whether a search
// relevance rank stays ahead of it. Every order ends with r.id so a page never
// repeats or skips a row.
type receiptSortSpec struct {
	ranked  bool
	orderBy string
}

// receiptSorts is the API's sort contract. Time sorts keep the search rank in
// front; value sorts order by the requested key, because a caller sorting by
// amount means it.
var receiptSorts = map[string]receiptSortSpec{
	"newest":         {ranked: true, orderBy: "r.purchase_at DESC,r.created_at DESC,r.id DESC"},
	"oldest":         {ranked: true, orderBy: "r.purchase_at ASC,r.created_at ASC,r.id ASC"},
	"amount_desc":    {orderBy: "r.amount_minor_units DESC,r.id DESC"},
	"amount_asc":     {orderBy: "r.amount_minor_units ASC,r.id ASC"},
	"remaining_desc": {orderBy: "(r.amount_minor_units - pay.paid) DESC,r.id DESC"},
	"due_asc":        {orderBy: "r.due_on ASC NULLS LAST,r.id ASC"},
}

func receiptSort(value string) (receiptSortSpec, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "newest"
	}
	spec, ok := receiptSorts[value]
	if !ok {
		return receiptSortSpec{}, fmt.Errorf("sort must be newest, oldest, amount_desc, amount_asc, remaining_desc, or due_asc")
	}
	return spec, nil
}

// statusFilterOverdue is a list filter, never a stored receipt status: it is
// the overdue badge as a query predicate.
const statusFilterOverdue = "overdue"

// receiptStatusCondition returns the SQL predicate for one derived status and
// whether it binds the status value as the next $n argument. The ledger
// statuses reuse the deriveReceiptForDay rules; overdue reuses the badge rule,
// a due date before the current Tehran day with a remaining balance.
func receiptStatusCondition(status string, next int) (condition string, binds bool, err error) {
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

func receiptFilters(c *fiber.Ctx) (string, []any, string, error) {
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
		normalized := fmt.Sprintf("fryto_norm($%d)", len(args))
		starts := func(column string) string {
			return "fryto_norm(" + column + ") LIKE " + normalized + " || '%'"
		}
		contains := func(column string) string {
			return "fryto_norm(" + column + ") LIKE '%' || " + normalized + " || '%'"
		}
		fuzzy := func(column string) string {
			return "(fryto_norm(" + column + ") % " + normalized + " AND similarity(fryto_norm(" + column + "), " + normalized + ") > 0.3)"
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
		// deriveReceiptForDay; overdue is the badge rule as a predicate.
		condition, binds, err := receiptStatusCondition(value, len(args)+1)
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

func (h Handler) recordPayment(c *fiber.Ctx) error {
	var request struct {
		Amount         string     `json:"amount"`
		Method         string     `json:"method"`
		PaidAt         *time.Time `json:"paid_at"`
		Reference      string     `json:"reference"`
		Note           string     `json:"note"`
		IdempotencyKey string     `json:"idempotency_key"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(400, "invalid payment body")
	}
	var paidAt time.Time
	if request.PaidAt != nil {
		paidAt = request.PaidAt.UTC()
	}
	payment, err := NewPaymentApplication(h.DB).Record(c.UserContext(), RecordPaymentInput{
		ReceiptID:      c.Params("id"),
		EnteredAmount:  request.Amount,
		Method:         request.Method,
		PaidAt:         paidAt,
		Reference:      request.Reference,
		Note:           request.Note,
		ActorSubject:   identity.Subject(c),
		IdempotencyKey: request.IdempotencyKey,
	})
	if err != nil {
		return paymentError(err, "unable to save receipt payment")
	}
	return c.Status(201).JSON(payment)
}

func (h Handler) voidPayment(c *fiber.Ctx) error {
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(400, "invalid void body")
	}
	payment, err := NewPaymentApplication(h.DB).Void(c.UserContext(), c.Params("id"), c.Params("paymentId"), identity.Subject(c), request.Reason)
	if err != nil {
		return paymentError(err, "unable to void receipt payment")
	}
	return c.JSON(payment)
}

// paymentError maps receipt payment errors onto the HTTP envelope: a stale
// ledger is 409, a missing row is 404, and caller input is 400. The fallback
// names the operation so a database failure never reads as a payment failure.
func paymentError(err error, fallback string) error {
	var overpayment *OverpaymentError
	var belowPaid *TotalBelowPaidError
	switch {
	case errors.As(err, &overpayment), errors.As(err, &belowPaid):
		return fiber.NewError(409, err.Error())
	case errors.Is(err, ErrReceiptNotFound), errors.Is(err, ErrPaymentNotFound):
		return fiber.NewError(404, err.Error())
	case errors.Is(err, ErrPaymentAlreadyVoided), errors.Is(err, ErrIdempotencyKeyConflict):
		return fiber.NewError(409, err.Error())
	case errors.Is(err, errInvalidReceiptID), errors.Is(err, errInvalidPaymentID),
		errors.Is(err, errPaymentAmount), errors.Is(err, errPaymentMethod),
		errors.Is(err, errPaymentReference), errors.Is(err, errPaymentNote),
		errors.Is(err, errPaymentIdempotencyKey), errors.Is(err, errPaymentActor),
		errors.Is(err, errVoidReason):
		return fiber.NewError(400, err.Error())
	default:
		return fiber.NewError(500, fallback)
	}
}

func (h Handler) get(c *fiber.Ctx) error {
	item, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(item)
}

func (h Handler) find(c *fiber.Ctx) (Receipt, *string, error) {
	item, key, err := loadReceipt(c.UserContext(), h.DB, c.Params("id"))
	switch {
	case err == nil:
		return item, key, nil
	case errors.Is(err, errInvalidReceiptID):
		return Receipt{}, nil, fiber.NewError(400, "invalid receipt ID")
	case errors.Is(err, sql.ErrNoRows):
		return Receipt{}, nil, fiber.NewError(404, "receipt not found")
	default:
		return Receipt{}, nil, fiber.NewError(500, "unable to load receipt")
	}
}

func (h Handler) download(c *fiber.Ctx) error {
	item, key, err := h.find(c)
	if err != nil {
		return err
	}
	if key == nil {
		return fiber.NewError(404, "receipt has no file")
	}
	if h.Storage == nil {
		return fiber.NewError(503, "receipt storage is unavailable")
	}
	file, err := h.Storage.Get(c.UserContext(), *key)
	if err != nil {
		return fiber.NewError(503, "receipt file storage is unavailable")
	}
	// fasthttp owns and closes this ReadCloser after transmission.
	c.Set(fiber.HeaderContentType, *item.MediaType)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": *item.OriginalFilename}))
	return c.SendStream(observability.Stream(c.UserContext(), file))
}

func (h Handler) update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(400, "invalid receipt ID")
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
		DueOn json.RawMessage `json:"due_on"`
	}
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(400, "invalid receipt body")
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
		if err := h.DB.QueryRowContext(c.UserContext(), `SELECT is_active FROM receipt_categories WHERE id=$1`, parsedCategory).Scan(&active); err != nil || !active {
			return fiber.NewError(400, "receipt category is unavailable")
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
	var q any
	var u any
	if quantity != nil || unit != nil {
		if quantity == nil || unit == nil {
			return fiber.NewError(400, "quantity and quantity_unit must be provided together")
		}
		if !validQuantity(*quantity, *unit) {
			return fiber.NewError(400, "invalid quantity or unit")
		}
		q = *quantity
		u = *unit
	}
	var purchase any = current.PurchaseAt
	if request.PurchaseAt != nil {
		purchase = request.PurchaseAt.UTC()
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
	dueOnClause := ""
	var dueOn any
	if len(request.DueOn) > 0 {
		dueOnClause = ",due_on=$10"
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
				dueOn = parsed
			}
		}
	}
	// Lock the receipt so a payment cannot land between the paid sum and the
	// update. The lock also confirms the row still exists after the read above.
	tx, err := h.DB.BeginTx(c.UserContext(), nil)
	if err != nil {
		return fiber.NewError(500, "unable to update receipt")
	}
	defer func() { _ = tx.Rollback() }()
	var lockedTotal string
	// The stored total is not compared here: the guard is new total versus paid.
	// The locked read exists to serialize with payment inserts and to notice a
	// receipt deleted after the read above.
	if err := tx.QueryRowContext(c.UserContext(), `SELECT amount_minor_units::text FROM receipts WHERE id=$1 FOR UPDATE`, id).Scan(&lockedTotal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fiber.NewError(404, "receipt not found")
		}
		return fiber.NewError(500, "unable to update receipt")
	}
	var paidMinor string
	if err := tx.QueryRowContext(c.UserContext(), `SELECT COALESCE(SUM(amount_minor_units),0)::text FROM receipt_payments WHERE receipt_id=$1 AND voided_at IS NULL`, id).Scan(&paidMinor); err != nil {
		return fiber.NewError(500, "unable to update receipt")
	}
	if err := checkTotalCoversPaid(minor, paidMinor); err != nil {
		return paymentError(err, "unable to update receipt")
	}
	updateSQL := `UPDATE receipts SET title=$2,category_id=$3,entered_amount=$4,amount_minor_units=$5,quantity=$6,quantity_unit=$7,notes=$8,purchase_at=$9` + dueOnClause + `,updated_at=now() WHERE id=$1`
	args := []any{id, title, categoryID, amount, minor, q, u, notes, purchase}
	if dueOnClause != "" {
		args = append(args, dueOn)
	}
	if _, err := tx.ExecContext(c.UserContext(), updateSQL, args...); err != nil {
		return fiber.NewError(500, "unable to update receipt")
	}
	if err := tx.Commit(); err != nil {
		return fiber.NewError(500, "unable to update receipt")
	}
	updated, _, err := h.find(c)
	if err != nil {
		return err
	}
	return c.JSON(updated)
}

func (h Handler) exportCSV(c *fiber.Ctx) error {
	where, args, _, err := receiptFilters(c)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	rows, err := h.DB.QueryContext(c.UserContext(), `SELECT r.id,COALESCE(r.title,''),c.name_en,r.currency_code,r.denomination_code,r.entered_amount::text,r.amount_minor_units::text,COALESCE(r.quantity::text,''),COALESCE(r.quantity_unit,''),COALESCE(r.notes,''),r.purchase_at,r.uploader_subject,COALESCE(r.original_filename,''),COALESCE(r.due_on::text,''),COALESCE(pay.paid,0)::text FROM receipts r JOIN receipt_categories c ON c.id=r.category_id LEFT JOIN LATERAL (SELECT COALESCE(SUM(p.amount_minor_units),0) AS paid FROM receipt_payments p WHERE p.receipt_id=r.id AND p.voided_at IS NULL) pay ON TRUE`+where+` ORDER BY r.purchase_at DESC,r.id DESC`, args...)
	if err != nil {
		return fiber.NewError(500, "unable to export receipts")
	}
	c.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=receipts.csv")
	// Read one row at a time under socket backpressure. fasthttp closes the
	// reader (and DB rows) on completion or client disconnect. A read error
	// aborts chunked transmission, so a partial CSV cannot end successfully.
	return c.SendStream(observability.Stream(c.UserContext(), &receiptCSVStream{rows: rows, ctx: c.UserContext(), today: todayTehran(time.Now())}))
}

type receiptCSVStream struct {
	rows       *sql.Rows
	ctx        context.Context
	today      string
	buffer     bytes.Buffer
	headerSent bool
	complete   bool
	failed     bool
}

func (s *receiptCSVStream) Close() error {
	if !s.complete && !s.failed {
		_, _ = s.fail(io.ErrUnexpectedEOF)
	}
	err := s.rows.Close()
	if err != nil && !s.failed {
		_, _ = s.fail(err)
	}
	return err
}

func (s *receiptCSVStream) fail(err error) (int, error) {
	s.failed = true
	orbit.Logger().ErrorContext(s.ctx, "receipt CSV stream incomplete",
		"correlation_id", observability.RequestID(s.ctx), "error", err)
	return 0, fmt.Errorf("receipt CSV stream incomplete: %w", err)
}

func (s *receiptCSVStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if s.buffer.Len() > 0 {
		return s.buffer.Read(p)
	}
	var record []string
	if !s.headerSent {
		s.headerSent = true
		record = []string{"id", "title", "category", "currency", "denomination", "entered_amount", "amount_minor_units", "quantity", "quantity_unit", "notes", "purchase_at_utc", "uploader_subject", "filename", "due_on", "paid_toman", "remaining_toman", "status"}
	} else {
		if !s.rows.Next() {
			if err := s.rows.Err(); err != nil {
				return s.fail(err)
			}
			s.complete = true
			return 0, io.EOF
		}
		var id, title, category, currency, denomination, amount, minor, quantity, unit, notes, subject, filename, dueOn, paidMinor string
		var at time.Time
		if err := s.rows.Scan(&id, &title, &category, &currency, &denomination, &amount, &minor, &quantity, &unit, &notes, &at, &subject, &filename, &dueOn, &paidMinor); err != nil {
			return s.fail(err)
		}
		// One derivation path for list, get, and CSV: the receipt's totals come
		// from the same rules, not a second SQL expression.
		item := Receipt{AmountMinorUnits: minor, PaidMinorUnits: paidMinor}
		if dueOn != "" {
			item.DueOn = &dueOn
		}
		deriveReceiptForDay(&item, s.today)
		record = []string{id, title, category, currency, denomination, amount, minor, quantity, unit, notes, at.UTC().Format(time.RFC3339), subject, filename, dueOn, item.PaidEnteredAmount, item.RemainingEnteredAmount, item.Status}
		for i := range record {
			record[i] = spreadsheetSafe(record[i])
		}
	}
	w := csv.NewWriter(&s.buffer)
	if err := w.Write(record); err != nil {
		return s.fail(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return s.fail(err)
	}
	return s.buffer.Read(p)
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
		return "receipt"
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
