package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
)

var (
	errReceiptStorageUnavailable = errors.New("receipt storage is unavailable")
	errReceiptTitleTooLong       = errors.New("title must be at most 200 characters")
	errReceiptNotesTooLong       = errors.New("notes must be at most 10000 characters")
	errReceiptUpload             = errors.New("unable to store receipt file")
	errReceiptMetadata           = errors.New("unable to save receipt metadata")
)

// CreateReceiptInput carries the validated purchase fields and file bytes
// checked for size and content signature by the HTTP handler. Title, notes,
// and filename are normalized by the creation workflow before any upload.
type CreateReceiptInput struct {
	Title            string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         *string
	QuantityUnit     *string
	Notes            string
	PurchaseAt       time.Time
	UploaderSubject  string
	OriginalFilename string
	MediaType        string
	Contents         []byte
}

// ReceiptCreationApplication coordinates private file upload, metadata insert,
// and best-effort cleanup. Metadata-only updates and reads stay direct.
type ReceiptCreationApplication struct {
	db      *sql.DB
	objects storage.ObjectStore
}

func NewReceiptCreationApplication(db *sql.DB, objects storage.ObjectStore) *ReceiptCreationApplication {
	return &ReceiptCreationApplication{db: db, objects: objects}
}

// Create uses the caller's context for upload and persistence. An unsuccessful
// upload can still leave an object, so every upload attempt is cleaned up unless
// the metadata insert succeeds. Cleanup retains context values, ignores caller
// cancellation, and has its own five-second deadline.
func (a *ReceiptCreationApplication) Create(ctx context.Context, input CreateReceiptInput) (Receipt, error) {
	id := uuid.New()
	objectKey := "receipts/" + id.String()
	if a.objects == nil {
		return Receipt{}, errReceiptStorageUnavailable
	}
	uploaded := false
	persisted := false
	defer func() {
		if uploaded && !persisted {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = a.objects.Delete(cleanupCtx, objectKey)
		}
	}()
	title := optionalTrim(input.Title)
	if title != nil && len(*title) > 200 {
		return Receipt{}, errReceiptTitleTooLong
	}
	notes := optionalTrim(input.Notes)
	if notes != nil && len(*notes) > 10000 {
		return Receipt{}, errReceiptNotesTooLong
	}
	filename := cleanFilename(input.OriginalFilename)
	uploaded = true
	if err := a.objects.Put(ctx, objectKey, bytes.NewReader(input.Contents), int64(len(input.Contents)), input.MediaType); err != nil {
		return Receipt{}, errReceiptUpload
	}
	var created Receipt
	err := a.db.QueryRowContext(ctx, `INSERT INTO receipts(id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,object_key)
	VALUES($1,$2,$3,'IRR','toman',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	RETURNING id,title,category_id,currency_code,denomination_code,entered_amount::text,amount_minor_units::text,quantity::text,quantity_unit,notes,purchase_at,uploader_subject,original_filename,media_type,file_size,created_at`, id, title, input.CategoryID, input.EnteredAmount, input.AmountMinorUnits, input.Quantity, input.QuantityUnit, notes, input.PurchaseAt, input.UploaderSubject, filename, input.MediaType, len(input.Contents), objectKey).Scan(
		&created.ID, &created.Title, &created.CategoryID, &created.CurrencyCode, &created.Denomination, &created.EnteredAmount, &created.AmountMinorUnits, &created.Quantity, &created.QuantityUnit, &created.Notes, &created.PurchaseAt, &created.UploaderSubject, &created.OriginalFilename, &created.MediaType, &created.FileSize, &created.CreatedAt)
	if err != nil {
		return Receipt{}, errReceiptMetadata
	}
	persisted = true
	return created, nil
}
