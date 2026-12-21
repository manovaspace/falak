package expenses

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

const (
	AttachmentOwnerEntry                = "entry"
	AttachmentOwnerCheque               = "cheque"
	AttachmentOwnerPayment              = "payment"
	AttachmentKindReceipt               = "receipt"
	AttachmentKindOther                 = "other"
	AttachmentKindNonPaymentCertificate = "non_payment_certificate"
	AttachmentKindFrontPhoto            = "front_photo"
	AttachmentKindBackPhoto             = "back_photo"
	AttachmentKindSayadScreenshot       = "sayad_screenshot"
	MaxAttachmentsPerOwner              = 20
)

// Attachment is one file attached to an entry or draft. Object keys stay
// internal and are never exposed in JSON responses.
type Attachment struct {
	ID               string    `json:"id"`
	OwnerType        string    `json:"owner_type"`
	OwnerID          string    `json:"owner_id"`
	Kind             string    `json:"kind"`
	Caption          *string   `json:"caption"`
	OriginalFilename string    `json:"original_filename"`
	MediaType        string    `json:"media_type"`
	SizeBytes        int64     `json:"size_bytes"`
	SHA256           *string   `json:"sha256"`
	Position         int       `json:"position"`
	CreatedAt        time.Time `json:"created_at"`
	CreatedBySubject string    `json:"created_by_subject"`
	ObjectKey        string    `json:"-"`
	DraftRevision    int64     `json:"draft_revision,omitempty"`
}

// AttachmentInsert holds validated metadata for storing a new attachment row.
type AttachmentInsert struct {
	ID               uuid.UUID
	OwnerType        string
	OwnerID          uuid.UUID
	Kind             string
	Caption          *string
	ObjectKey        string
	OriginalFilename string
	MediaType        string
	SizeBytes        int64
	SHA256           *string
	Position         int
	CreatedBySubject string
}

// AttachmentUpdate applies a partial metadata patch to an active attachment.
type AttachmentUpdate struct {
	ID         uuid.UUID
	OwnerType  string
	OwnerID    uuid.UUID
	SetCaption bool
	Caption    *string
	Kind       *string
	Position   *int
}

type parsedAttachmentUpload struct {
	filename  string
	mediaType string
	contents  []byte
	sha256    string
	kind      string
	caption   *string
	position  int
}

func sha256Hex(contents []byte) string {
	sum := sha256.Sum256(contents)
	return hex.EncodeToString(sum[:])
}

func validAttachmentKindForOwner(ownerType, kind string) bool {
	if kind == AttachmentKindReceipt || kind == AttachmentKindOther {
		return true
	}
	if ownerType != AttachmentOwnerCheque {
		return false
	}
	switch kind {
	case AttachmentKindNonPaymentCertificate,
		AttachmentKindFrontPhoto,
		AttachmentKindBackPhoto,
		AttachmentKindSayadScreenshot:
		return true
	default:
		return false
	}
}

func invalidAttachmentKindError(ownerType string) error {
	if ownerType == AttachmentOwnerCheque {
		return apierr.New(
			fiber.StatusBadRequest,
			apierr.InvalidBody,
			"kind must be non_payment_certificate, front_photo, back_photo, sayad_screenshot, receipt, or other",
		)
	}
	return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "kind must be receipt or other")
}

func (h Handler) checkAttachmentAllowedForCategory(ctx context.Context, categoryID *string) error {
	if categoryID == nil || strings.TrimSpace(*categoryID) == "" {
		return nil
	}
	catUUID, err := uuid.Parse(strings.TrimSpace(*categoryID))
	if err != nil {
		return nil
	}
	cat, err := h.Store.Category(ctx, catUUID)
	if err != nil {
		return nil
	}
	return ValidateCategoryCoreFieldsUpdate(cat.FieldToggles, CoreFieldPresence{Attachment: true}, CoreFieldPresence{Attachment: true})
}

func (h Handler) parseAttachmentUpload(c fiber.Ctx, ownerType string) (parsedAttachmentUpload, error) {
	var out parsedAttachmentUpload
	fileHeader, formErr := c.FormFile("file")
	if formErr != nil || fileHeader == nil {
		return out, apierr.New(fiber.StatusBadRequest, apierr.FileRequired, "file is required")
	}
	filename, mediaType, contents, err := h.readExpenseFile(c)
	if err != nil {
		return out, err
	}
	if len(contents) == 0 {
		return out, apierr.New(fiber.StatusBadRequest, apierr.FileRequired, "file is required")
	}
	out.filename = cleanFilename(filename)
	out.mediaType = mediaType
	out.contents = contents
	out.sha256 = sha256Hex(contents)

	kind := strings.ToLower(strings.TrimSpace(c.FormValue("kind")))
	if kind == "" {
		if ownerType == AttachmentOwnerCheque {
			kind = AttachmentKindNonPaymentCertificate
		} else {
			kind = AttachmentKindReceipt
		}
	}
	if !validAttachmentKindForOwner(ownerType, kind) {
		return out, invalidAttachmentKindError(ownerType)
	}
	out.kind = kind

	caption := optionalTrim(c.FormValue("caption"))
	if caption != nil && utf8.RuneCountInString(*caption) > 500 {
		return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "caption must be at most 500 characters")
	}
	out.caption = caption

	if rawPos := strings.TrimSpace(c.FormValue("position")); rawPos != "" {
		pos, err := strconv.Atoi(rawPos)
		if err != nil {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "position must be an integer")
		}
		out.position = pos
	}
	return out, nil
}

type attachmentTarget struct {
	ownerType    string
	ownerID      uuid.UUID
	draftOnly    bool
	categoryID   *string
	recordStatus string
}

func (h Handler) authorizeEntryAttachment(c fiber.Ctx, write bool) (attachmentTarget, error) {
	item, err := h.findEntry(c)
	if err != nil {
		return attachmentTarget{}, err
	}
	if write {
		if err := refusePayrollEntryWrite(item); err != nil {
			return attachmentTarget{}, err
		}
		if err := requireEntryWriteAccess(c, item); err != nil {
			return attachmentTarget{}, err
		}
	} else {
		if err := refusePayrollEntryRead(c, item); err != nil {
			return attachmentTarget{}, err
		}
		if item.Type == EntryTypeTransfer && item.UploaderSubject == identity.Subject(c) && hasSitePermission(c.Context(), item.fromAccountSiteID, identity.PermFinanceTransfersRecord) && hasSitePermission(c.Context(), item.toAccountSiteID, identity.PermFinanceTransfersRecord) {
			// Both transfer accounts remain authorized.
		} else if err := requireEntryReadAccess(c, item); err != nil {
			return attachmentTarget{}, err
		}
	}
	id, _ := uuid.Parse(item.ID)
	return attachmentTarget{
		ownerType:    AttachmentOwnerEntry,
		ownerID:      id,
		draftOnly:    false,
		categoryID:   item.CategoryID,
		recordStatus: item.RecordStatus,
	}, nil
}

func (h Handler) authorizeDraftAttachment(c fiber.Ctx, write bool) (attachmentTarget, error) {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return attachmentTarget{}, err
		}
		if record.Discarded {
			return attachmentTarget{}, wizardError(ErrExpenseNotFound)
		}
		return attachmentTarget{ownerType: AttachmentOwnerEntry, ownerID: record.ID, draftOnly: true, recordStatus: record.Status}, nil
	}
	draft, _, err := h.findDraft(c)
	if err != nil {
		return attachmentTarget{}, err
	}
	fullPerm := identity.PermFinanceEntriesRead
	ownPerm := identity.PermFinanceEntriesReadOwn
	if write {
		fullPerm = identity.PermFinanceEntriesWrite
		ownPerm = identity.PermFinanceEntriesWriteOwn
	}
	if err := canAccessDraft(c.Context(), draft.UploaderSubject, draft.SiteID, fullPerm, ownPerm); err != nil {
		return attachmentTarget{}, err
	}
	id, _ := uuid.Parse(draft.ID)
	return attachmentTarget{
		ownerType:    AttachmentOwnerEntry,
		ownerID:      id,
		draftOnly:    true,
		categoryID:   draft.CategoryID,
		recordStatus: draft.RecordStatus,
	}, nil
}

func (h Handler) authorizeChequeAttachment(c fiber.Ctx, write bool) (attachmentTarget, error) {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return attachmentTarget{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return attachmentTarget{}, chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return attachmentTarget{}, chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if write {
		if !hasSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesWrite) &&
			!hasSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesSettle) {
			return attachmentTarget{}, requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesWrite)
		}
	} else {
		if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesRead); err != nil {
			return attachmentTarget{}, err
		}
	}
	return attachmentTarget{
		ownerType: AttachmentOwnerCheque,
		ownerID:   id,
	}, nil
}

func requireEntryWriteAccess(c fiber.Ctx, item Entry) error {
	if item.Type == EntryTypeTransfer {
		if err := requireSitePermission(c.Context(), item.fromAccountSiteID, identity.PermFinanceTransfersRecord); err != nil {
			return err
		}
		return requireSitePermission(c.Context(), item.toAccountSiteID, identity.PermFinanceTransfersRecord)
	}
	return requireSiteEntryAccess(c.Context(), item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
}

func (h Handler) addEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleAddAttachment(c, target)
}

func (h Handler) updateEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleUpdateAttachment(c, target)
}

func (h Handler) deleteEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleDeleteAttachment(c, target)
}

func (h Handler) downloadEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, false)
	if err != nil {
		return err
	}
	return h.handleDownloadAttachment(c, target)
}

func (h Handler) addDraftAttachment(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.addWizardAttachment(c, record)
	}
	target, err := h.authorizeDraftAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleAddAttachment(c, target)
}

func (h Handler) updateDraftAttachment(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.updateWizardAttachment(c, record)
	}
	target, err := h.authorizeDraftAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleUpdateAttachment(c, target)
}

func (h Handler) deleteDraftAttachment(c fiber.Ctx) error {
	if record, ok, err := h.maybeWizard(c); ok || err != nil {
		if err != nil {
			return err
		}
		return h.deleteWizardAttachment(c, record)
	}
	target, err := h.authorizeDraftAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleDeleteAttachment(c, target)
}

func (h Handler) downloadDraftAttachment(c fiber.Ctx) error {
	target, err := h.authorizeDraftAttachment(c, false)
	if err != nil {
		return err
	}
	return h.handleDownloadAttachment(c, target)
}

func (h Handler) addChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleAddAttachment(c, target)
}

func (h Handler) updateChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleUpdateAttachment(c, target)
}

func (h Handler) deleteChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleDeleteAttachment(c, target)
}

func (h Handler) authorizePaymentAttachment(c fiber.Ctx, write bool) (attachmentTarget, error) {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return attachmentTarget{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, errInvalidPaymentID.Error())
	}
	p, err := h.Store.GetFinancePayment(c.Context(), id)
	if err != nil {
		return attachmentTarget{}, paymentError(err, "unable to load payment")
	}
	if write {
		if p.PayrollSourced {
			return attachmentTarget{}, apierr.New(fiber.StatusForbidden, apierr.Forbidden, "payroll payments are managed from payroll")
		}
		if p.VoidedAt != nil {
			return attachmentTarget{}, apierr.New(fiber.StatusConflict, apierr.PaymentAlreadyVoided, ErrPaymentAlreadyVoided.Error())
		}
		if err := requireSitePermission(c.Context(), p.SiteID, identity.PermFinancePaymentsRecord); err != nil {
			return attachmentTarget{}, err
		}
		if reader, ok := h.Store.(periodClosedReader); ok {
			if closed, closedErr := reader.IsPeriodClosed(c.Context(), p.PaidAt); closedErr == nil && closed {
				return attachmentTarget{}, apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, ErrPeriodClosed.Error())
			}
		}
		for _, alloc := range p.Allocations {
			if err := requireSitePermission(c.Context(), alloc.entrySiteID, identity.PermFinancePaymentsRecord); err != nil {
				return attachmentTarget{}, err
			}
		}
	} else {
		if p.PayrollSourced && payrollRowsHidden(c.Context()) {
			return attachmentTarget{}, apierr.New(fiber.StatusForbidden, apierr.Forbidden, "payroll permission required")
		}
		if err := requireSitePermission(c.Context(), p.SiteID, identity.PermFinanceEntriesRead); err != nil {
			return attachmentTarget{}, err
		}
	}
	return attachmentTarget{
		ownerType: AttachmentOwnerPayment,
		ownerID:   id,
	}, nil
}

func (h Handler) addPaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleAddAttachment(c, target)
}

func (h Handler) updatePaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleUpdateAttachment(c, target)
}

func (h Handler) deletePaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleDeleteAttachment(c, target)
}

func (h Handler) downloadPaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, false)
	if err != nil {
		return err
	}
	return h.handleDownloadAttachment(c, target)
}

func (h Handler) downloadChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, false)
	if err != nil {
		return err
	}
	return h.handleDownloadAttachment(c, target)
}

func (h Handler) handleAddAttachment(c fiber.Ctx, target attachmentTarget) error {
	if target.ownerType == AttachmentOwnerEntry {
		if !target.draftOnly && target.recordStatus == "void" {
			return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
		}
		if err := h.checkAttachmentAllowedForCategory(c.Context(), target.categoryID); err != nil {
			return coreFieldToggleError(err)
		}
	}
	if h.Storage == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseStorageUnavailable.Error())
	}
	var err error
	operation, attachmentID := strings.TrimSpace(c.FormValue("operation_id")), uuid.Nil
	if raw := strings.TrimSpace(c.FormValue("attachment_id")); raw != "" {
		attachmentID, err = uuid.Parse(raw)
		if err != nil || attachmentID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "attachment_id must be a UUID")
		}
	}
	stable := operation != "" || attachmentID != uuid.Nil
	if stable {
		if operation != "" {
			parsed, parseErr := uuid.Parse(operation)
			if parseErr != nil || parsed == uuid.Nil {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "operation_id must be a UUID")
			}
			operation = parsed.String()
		} else {
			operation = attachmentID.String()
		}
		scope := target.ownerType + ":" + target.ownerID.String() + ":" + identity.Subject(c)
		operation = "finance:attachment:" + sha256Hex([]byte(scope+":"+operation))
		if attachmentID == uuid.Nil {
			attachmentID = uuid.NewSHA1(target.ownerID, []byte(operation))
		}
		c.SetContext(withFinanceUploadIdentity(c.Context(), operation, attachmentID, ""))
	}
	upload, err := h.parseAttachmentUpload(c, target.ownerType)
	if err != nil {
		return err
	}
	if stable {
		fingerprint := sha256Hex([]byte(attachmentID.String() + "\x00" + upload.kind + "\x00" + textOrEmpty(upload.caption) + "\x00" + strconv.Itoa(upload.position)))
		c.SetContext(withFinanceUploadIdentity(c.Context(), operation, attachmentID, fingerprint))
	}
	count, err := h.Store.CountAttachments(c.Context(), target.ownerType, target.ownerID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check attachment count")
	}
	if count >= MaxAttachmentsPerOwner && !stable {
		return apierr.New(fiber.StatusConflict, apierr.AttachmentLimitReached, ErrAttachmentLimitReached.Error())
	}
	objectKey, name, mediaType, size, uploadErr := h.uploadDraftFile(c.Context(), upload.filename, upload.mediaType, upload.contents)
	if uploadErr != nil {
		return draftStoreError(c, uploadErr, "unable to store attachment")
	}
	upload.filename, upload.mediaType = name, mediaType
	persisted := false
	defer func() {
		if !persisted {
			h.deleteObjectBestEffort(c.Context(), &objectKey)
		}
	}()

	sum := storedFinanceChecksum(c.Context(), objectKey, upload.contents)
	created, err := h.Store.AddAttachment(c.Context(), AttachmentInsert{
		ID:               uuid.New(),
		OwnerType:        target.ownerType,
		OwnerID:          target.ownerID,
		Kind:             upload.kind,
		Caption:          upload.caption,
		ObjectKey:        objectKey,
		OriginalFilename: upload.filename,
		MediaType:        upload.mediaType,
		SizeBytes:        size,
		SHA256:           &sum,
		Position:         upload.position,
		CreatedBySubject: identity.Subject(c),
	}, target.draftOnly)
	if err != nil {
		if errors.Is(err, storageobjects.ErrConflict) || errors.Is(err, storageobjects.ErrState) {
			return managedUploadError(err)
		}
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		if target.ownerType == AttachmentOwnerCheque {
			return chequeStoreError(err, "unable to save attachment")
		}
		return paymentError(err, "unable to save attachment")
	}
	persisted = true
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) handleUpdateAttachment(c fiber.Ctx, target attachmentTarget) error {
	if target.ownerType == AttachmentOwnerEntry && !target.draftOnly && target.recordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	attID, err := uuid.Parse(c.Params("attachmentId"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid attachment ID")
	}
	var req struct {
		Caption  json.RawMessage `json:"caption"`
		Kind     json.RawMessage `json:"kind"`
		Position json.RawMessage `json:"position"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid attachment update body")
	}
	update := AttachmentUpdate{
		ID:        attID,
		OwnerType: target.ownerType,
		OwnerID:   target.ownerID,
	}
	if len(req.Caption) > 0 {
		update.SetCaption = true
		val, err := optionalJSONString(req.Caption)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "caption must be a string or null")
		}
		trimmed := optionalTrim(val)
		if trimmed != nil && utf8.RuneCountInString(*trimmed) > 500 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "caption must be at most 500 characters")
		}
		update.Caption = trimmed
	}
	if len(req.Kind) > 0 {
		var kind string
		if err := json.Unmarshal(req.Kind, &kind); err != nil {
			return invalidAttachmentKindError(target.ownerType)
		}
		kind = strings.ToLower(strings.TrimSpace(kind))
		if !validAttachmentKindForOwner(target.ownerType, kind) {
			return invalidAttachmentKindError(target.ownerType)
		}
		update.Kind = &kind
	}
	if len(req.Position) > 0 {
		trimmedPos := bytes.TrimSpace(req.Position)
		if bytes.Equal(trimmedPos, []byte("null")) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "position must be an integer")
		}
		var pos int
		if err := json.Unmarshal(trimmedPos, &pos); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "position must be an integer")
		}
		update.Position = &pos
	}
	updated, err := h.Store.UpdateAttachment(c.Context(), update, target.draftOnly)
	if err != nil {
		if target.ownerType == AttachmentOwnerCheque {
			return chequeStoreError(err, "unable to update attachment")
		}
		return paymentError(err, "unable to update attachment")
	}
	return c.JSON(updated)
}

func (h Handler) handleDeleteAttachment(c fiber.Ctx, target attachmentTarget) error {
	if target.ownerType == AttachmentOwnerEntry && !target.draftOnly && target.recordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	attID, err := uuid.Parse(c.Params("attachmentId"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid attachment ID")
	}
	deletedKey, err := h.Store.RemoveAttachment(c.Context(), target.ownerType, target.ownerID, attID, identity.Subject(c), target.draftOnly)
	if err != nil {
		if target.ownerType == AttachmentOwnerCheque {
			return chequeStoreError(err, "unable to remove attachment")
		}
		return paymentError(err, "unable to remove attachment")
	}
	if target.draftOnly {
		h.deleteObjectBestEffort(c.Context(), deletedKey)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h Handler) handleDownloadAttachment(c fiber.Ctx, target attachmentTarget) error {
	attID, err := uuid.Parse(c.Params("attachmentId"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid attachment ID")
	}
	att, err := h.Store.GetAttachment(c.Context(), target.ownerType, target.ownerID, attID)
	if err != nil {
		if target.ownerType == AttachmentOwnerCheque {
			return chequeStoreError(err, "unable to load attachment")
		}
		return paymentError(err, "unable to load attachment")
	}
	if h.Storage == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseStorageUnavailable.Error())
	}
	file, err := h.Storage.Get(c.Context(), att.ObjectKey)
	if err != nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "expense file storage is unavailable")
	}
	c.Set(fiber.HeaderContentType, att.MediaType)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": att.OriginalFilename}))
	return c.SendStream(observability.Stream(c.Context(), file))
}
