package expenses

import (
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const presignUploadTTL = 5 * time.Minute

type presignAttachmentUploadInput struct {
	Filename     string  `json:"filename"`
	MediaType    string  `json:"media_type"`
	SizeBytes    int64   `json:"size_bytes"`
	SHA256       string  `json:"sha256"`
	Kind         string  `json:"kind"`
	Caption      *string `json:"caption"`
	Position     int     `json:"position"`
	OperationID  string  `json:"operation_id"`
	AttachmentID string  `json:"attachment_id"`
}

type presignAttachmentUploadResponse struct {
	UploadID     string            `json:"upload_id"`
	AttemptToken string            `json:"attempt_token"`
	ObjectKey    string            `json:"object_key"`
	PutURL       string            `json:"put_url"`
	Headers      map[string]string `json:"headers"`
	ExpiresAt    time.Time         `json:"expires_at"`
}

type completeAttachmentUploadInput struct {
	UploadID     string  `json:"upload_id"`
	AttemptToken string  `json:"attempt_token"`
	Kind         string  `json:"kind"`
	Caption      *string `json:"caption"`
	Position     int     `json:"position"`
}

func (h Handler) presignEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handlePresignAttachmentUpload(c, target)
}

func (h Handler) completeEntryAttachment(c fiber.Ctx) error {
	target, err := h.authorizeEntryAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleCompleteAttachmentUpload(c, target)
}

func (h Handler) presignDraftAttachment(c fiber.Ctx) error {
	target, err := h.authorizeDraftAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handlePresignAttachmentUpload(c, target)
}

func (h Handler) completeDraftAttachment(c fiber.Ctx) error {
	target, err := h.authorizeDraftAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleCompleteAttachmentUpload(c, target)
}

func (h Handler) presignChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handlePresignAttachmentUpload(c, target)
}

func (h Handler) completeChequeAttachment(c fiber.Ctx) error {
	target, err := h.authorizeChequeAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleCompleteAttachmentUpload(c, target)
}

func (h Handler) presignPaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handlePresignAttachmentUpload(c, target)
}

func (h Handler) completePaymentAttachment(c fiber.Ctx) error {
	target, err := h.authorizePaymentAttachment(c, true)
	if err != nil {
		return err
	}
	return h.handleCompleteAttachmentUpload(c, target)
}

func isValidSHA256Hex(v string) bool {
	if len(v) != 64 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}

func normalizePresignAttachmentMetadata(ownerType, rawKind string, rawCaption *string) (string, *string, error) {
	kind := strings.ToLower(strings.TrimSpace(rawKind))
	if kind == "" {
		if ownerType == AttachmentOwnerCheque {
			kind = AttachmentKindNonPaymentCertificate
		} else {
			kind = AttachmentKindReceipt
		}
	}
	if !validAttachmentKindForOwner(ownerType, kind) {
		return "", nil, invalidAttachmentKindError(ownerType)
	}
	var caption *string
	if rawCaption != nil {
		caption = optionalTrim(*rawCaption)
		if caption != nil && utf8.RuneCountInString(*caption) > 500 {
			return "", nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "caption must be at most 500 characters")
		}
	}
	return kind, caption, nil
}

func presignOwnerFingerprint(target attachmentTarget, subject string, attachmentID uuid.UUID, kind string, caption *string, position int) string {
	return sha256Hex([]byte(
		target.ownerType + "\x00" +
			target.ownerID.String() + "\x00" +
			subject + "\x00" +
			attachmentID.String() + "\x00" +
			kind + "\x00" +
			textOrEmpty(caption) + "\x00" +
			strconv.Itoa(position),
	))
}

func (h Handler) handlePresignAttachmentUpload(c fiber.Ctx, target attachmentTarget) error {
	if target.ownerType == AttachmentOwnerEntry {
		if !target.draftOnly && target.recordStatus == "void" {
			return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
		}
		if err := h.checkAttachmentAllowedForCategory(c.Context(), target.categoryID); err != nil {
			return coreFieldToggleError(err)
		}
	}
	if h.Storage == nil || h.ObjectLifecycle == nil {
		return apierr.New(fiber.StatusNotImplemented, apierr.ServiceUnavailable, "direct presigned upload is unavailable")
	}

	var in presignAttachmentUploadInput
	if err := c.Bind().Body(&in); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	mediaType := strings.ToLower(strings.TrimSpace(in.MediaType))
	if mediaType != "image/jpeg" && mediaType != "image/png" && mediaType != "application/pdf" {
		return apierr.New(fiber.StatusUnsupportedMediaType, apierr.UnsupportedFileType, "expense must be a PDF, JPEG, or PNG")
	}
	maxUpload := h.MaxUpload
	if maxUpload <= 0 {
		maxUpload = defaultMaxUpload
	}
	if in.SizeBytes <= 0 || in.SizeBytes > maxUpload {
		return apierr.New(fiber.StatusRequestEntityTooLarge, apierr.FileTooLarge, "expense file exceeds the configured size limit")
	}
	shaHex := strings.ToLower(strings.TrimSpace(in.SHA256))
	if !isValidSHA256Hex(shaHex) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "sha256 must be a 64-character hex digest")
	}
	kind, caption, err := normalizePresignAttachmentMetadata(target.ownerType, in.Kind, in.Caption)
	if err != nil {
		return err
	}

	count, err := h.Store.CountAttachments(c.Context(), target.ownerType, target.ownerID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check attachment count")
	}
	if count >= MaxAttachmentsPerOwner {
		return apierr.New(fiber.StatusConflict, apierr.AttachmentLimitReached, ErrAttachmentLimitReached.Error())
	}

	attachmentID := uuid.New()
	if raw := strings.TrimSpace(in.AttachmentID); raw != "" {
		parsed, parseErr := uuid.Parse(raw)
		if parseErr != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "attachment_id must be a UUID")
		}
		attachmentID = parsed
	}
	operation := "finance:presign:" + attachmentID.String()
	if rawOp := strings.TrimSpace(in.OperationID); rawOp != "" {
		parsedOp, parseErr := uuid.Parse(rawOp)
		if parseErr != nil || parsedOp == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "operation_id must be a UUID")
		}
		scope := target.ownerType + ":" + target.ownerID.String() + ":" + identity.Subject(c)
		operation = "finance:attachment:" + sha256Hex([]byte(scope+":"+parsedOp.String()))
		if strings.TrimSpace(in.AttachmentID) == "" {
			attachmentID = uuid.NewSHA1(target.ownerID, []byte(operation))
		}
	}

	fingerprint := presignOwnerFingerprint(target, identity.Subject(c), attachmentID, kind, caption, in.Position)
	ticket, err := h.ObjectLifecycle.Reserve(c.Context(), storageobjects.Upload{
		OperationID:      operation,
		InputFingerprint: fingerprint,
		SourceModule:     "expenses",
		ResourceType:     "attachment",
		ResourceID:       attachmentID.String(),
		Filename:         cleanFilename(in.Filename),
		MediaType:        mediaType,
		SizeBytes:        in.SizeBytes,
		SHA256:           shaHex,
	})
	if err != nil {
		return managedUploadError(err)
	}

	putURL, err := h.ObjectLifecycle.PresignPut(c.Context(), ticket, presignUploadTTL)
	if err != nil {
		abandonManaged(c.Context(), h.ObjectLifecycle, ticket)
		if errors.Is(err, storageobjects.ErrInvalid) {
			return apierr.New(fiber.StatusNotImplemented, apierr.ServiceUnavailable, "direct presigned upload is unavailable")
		}
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseUpload.Error())
	}

	return c.Status(fiber.StatusOK).JSON(presignAttachmentUploadResponse{
		UploadID:     ticket.ID.String(),
		AttemptToken: ticket.AttemptToken.String(),
		ObjectKey:    ticket.ObjectKey,
		PutURL:       putURL,
		Headers:      map[string]string{"Content-Type": mediaType},
		ExpiresAt:    time.Now().UTC().Add(presignUploadTTL),
	})
}

func (h Handler) handleCompleteAttachmentUpload(c fiber.Ctx, target attachmentTarget) error {
	if target.ownerType == AttachmentOwnerEntry {
		if !target.draftOnly && target.recordStatus == "void" {
			return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
		}
		if err := h.checkAttachmentAllowedForCategory(c.Context(), target.categoryID); err != nil {
			return coreFieldToggleError(err)
		}
	}
	if h.Storage == nil || h.ObjectLifecycle == nil {
		return apierr.New(fiber.StatusNotImplemented, apierr.ServiceUnavailable, "direct presigned upload is unavailable")
	}

	var in completeAttachmentUploadInput
	if err := c.Bind().Body(&in); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	uploadID, err := uuid.Parse(strings.TrimSpace(in.UploadID))
	if err != nil || uploadID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "upload_id must be a UUID")
	}
	attemptToken, err := uuid.Parse(strings.TrimSpace(in.AttemptToken))
	if err != nil || attemptToken == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "attempt_token must be a UUID")
	}
	kind, caption, err := normalizePresignAttachmentMetadata(target.ownerType, in.Kind, in.Caption)
	if err != nil {
		return err
	}

	ticket, err := h.ObjectLifecycle.LookupTicket(c.Context(), uploadID, attemptToken)
	if err != nil {
		if errors.Is(err, storageobjects.ErrNotFound) {
			return apierr.New(fiber.StatusNotFound, apierr.AttachmentNotFound, "upload ticket not found")
		}
		if errors.Is(err, storageobjects.ErrConflict) {
			return apierr.New(fiber.StatusConflict, apierr.Conflict, "upload token mismatch")
		}
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load upload ticket")
	}

	attachmentID, err := uuid.Parse(ticket.Upload.ResourceID)
	if err != nil || ticket.Upload.SourceModule != "expenses" || ticket.Upload.ResourceType != "attachment" {
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "upload ticket does not belong to this attachment")
	}
	expectedFingerprint := presignOwnerFingerprint(target, identity.Subject(c), attachmentID, kind, caption, in.Position)
	if ticket.Upload.InputFingerprint != expectedFingerprint {
		return apierr.New(fiber.StatusConflict, apierr.Conflict, "upload ticket does not match this target")
	}

	if err := h.ObjectLifecycle.CompletePresigned(c.Context(), ticket); err != nil {
		if errors.Is(err, storageobjects.ErrInvalid) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFile, "uploaded object failed size, type, or checksum verification")
		}
		if errors.Is(err, storageobjects.ErrNotFound) {
			return apierr.New(fiber.StatusBadRequest, apierr.FileRequired, "uploaded object was not found in storage")
		}
		return managedUploadError(err)
	}

	sum := ticket.Upload.SHA256
	created, err := h.Store.AddAttachment(c.Context(), AttachmentInsert{
		ID:               attachmentID,
		OwnerType:        target.ownerType,
		OwnerID:          target.ownerID,
		Kind:             kind,
		Caption:          caption,
		ObjectKey:        ticket.ObjectKey,
		OriginalFilename: ticket.Upload.Filename,
		MediaType:        ticket.Upload.MediaType,
		SizeBytes:        ticket.Upload.SizeBytes,
		SHA256:           &sum,
		Position:         in.Position,
		CreatedBySubject: identity.Subject(c),
	}, target.draftOnly)
	if err != nil {
		abandonManaged(c.Context(), h.ObjectLifecycle, ticket)
		if target.ownerType == AttachmentOwnerCheque {
			return chequeStoreError(err, "unable to save attachment")
		}
		return paymentError(err, "unable to save attachment")
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}
