package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func (h Handler) addWizardAttachment(c fiber.Ctx, record wizardRecord) error {
	upload, err := h.parseAttachmentUpload(c, AttachmentOwnerEntry)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(c.FormValue("attachment_id"))
	if err != nil || id == uuid.Nil {
		return apierr.New(400, apierr.InvalidID, "attachment_id UUID is required")
	}
	rev, err := strconv.ParseInt(c.FormValue("expected_revision"), 10, 64)
	if err != nil {
		return apierr.New(400, apierr.InvalidBody, "expected_revision is required")
	}
	expected, op, err := wizardOperation(&rev, c.FormValue("operation_id"))
	if err != nil {
		return err
	}
	hash := wizardFingerprint([]any{id.String(), upload.sha256, upload.filename, upload.mediaType, upload.kind, derefString(upload.caption), upload.position})
	store := h.Store.(*PostgresStore)
	var (
		objectKey string
		name      = upload.filename
		mediaType = upload.mediaType
		size      = int64(len(upload.contents))
		sum       = upload.sha256
		wrote     bool
	)
	if store.lifecycle != nil {
		c.SetContext(withFinanceUploadIdentity(c.Context(), "finance-wizard:"+id.String(), id, hash))
		var uploadErr error
		objectKey, name, mediaType, size, uploadErr = h.uploadDraftFile(c.Context(), upload.filename, upload.mediaType, upload.contents)
		if uploadErr != nil {
			return draftStoreError(c, uploadErr, "unable to store attachment")
		}
		sum = storedFinanceChecksum(c.Context(), objectKey, upload.contents)
	} else {
		objectKey = "receipts/" + uuid.NewString()
	}
	revision, err := store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, op, "upload", hash, func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		if wizardFingerprint(record.State) != wizardFingerprint(locked.State) {
			return ErrWizardConflict
		}
		prior, err := q.GetWizardUpload(ctx, sqlcgen.GetWizardUploadParams{OrgID: tenancy.MustOrg(ctx), OwnerID: record.ID, ID: id})
		if err == nil {
			if prior.WizardUploadHash.String != hash || prior.RemovedAt.Valid {
				return ErrWizardReplayConflict
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		count, err := q.CountActiveAttachmentsByOwner(ctx, sqlcgen.CountActiveAttachmentsByOwnerParams{OrgID: tenancy.MustOrg(ctx), OwnerType: AttachmentOwnerEntry, OwnerID: record.ID})
		if err != nil {
			return err
		}
		if count >= MaxAttachmentsPerOwner {
			return ErrAttachmentLimitReached
		}
		if store.lifecycle == nil {
			if h.Storage == nil {
				return apierr.New(503, apierr.ServiceUnavailable, "attachment storage unavailable")
			}
			if store.limits != nil {
				if err = store.limits.AdmitTx(ctx, tx, tenancy.MustOrg(ctx), planlimits.MeterStorageBytes, size, StorageBytesUsage); err != nil {
					return err
				}
			}
			if err = h.Storage.Put(ctx, objectKey, bytes.NewReader(upload.contents), size, mediaType); err != nil {
				return apierr.New(503, apierr.ServiceUnavailable, "attachment upload failed")
			}
			wrote = true
		}
		_, err = store.insertAttachmentTx(ctx, tx, q, tenancy.MustOrg(ctx), AttachmentInsert{ID: id, OwnerType: AttachmentOwnerEntry, OwnerID: record.ID, Kind: upload.kind, Caption: upload.caption, ObjectKey: objectKey, OriginalFilename: name, MediaType: mediaType, SizeBytes: size, SHA256: &sum, Position: upload.position, CreatedBySubject: identity.Subject(c)})
		if err != nil {
			return err
		}
		return q.SetWizardUploadHash(ctx, sqlcgen.SetWizardUploadHashParams{OrgID: tenancy.MustOrg(ctx), ID: id, RequestHash: sql.NullString{String: hash, Valid: true}})
	})
	if err != nil {
		// A failed commit can still have reached PostgreSQL. Keep uncertain objects.
		if wrote {
			prior, lookupErr := store.queries.GetWizardUpload(c.Context(), sqlcgen.GetWizardUploadParams{OrgID: tenancy.MustOrg(c.Context()), OwnerID: record.ID, ID: id})
			if errors.Is(lookupErr, sql.ErrNoRows) || lookupErr == nil && prior.ObjectKey != objectKey {
				h.deleteObjectBestEffort(c.Context(), &objectKey)
			}
		}
		if errors.Is(err, storageobjects.ErrConflict) || errors.Is(err, storageobjects.ErrState) {
			return managedUploadError(err)
		}
		var limit *planlimits.LimitError
		if errors.As(err, &limit) {
			return c.Status(fiber.StatusForbidden).JSON(limit.ResponseBody())
		}
		return wizardError(err)
	}
	attachment, err := h.Store.GetAttachment(c.Context(), AttachmentOwnerEntry, record.ID, id)
	if err != nil {
		return wizardError(err)
	}
	attachment.DraftRevision = revision
	return c.Status(fiber.StatusCreated).JSON(attachment)
}

type wizardAttachmentPatch struct {
	ExpectedRevision *int64          `json:"expected_revision"`
	OperationID      string          `json:"operation_id"`
	Kind             *string         `json:"kind"`
	Caption          json.RawMessage `json:"caption"`
	Position         *int            `json:"position"`
}

func (h Handler) updateWizardAttachment(c fiber.Ctx, record wizardRecord) error {
	id, err := uuid.Parse(c.Params("attachmentId"))
	if err != nil {
		return apierr.New(400, apierr.InvalidID, "invalid attachment ID")
	}
	var req wizardAttachmentPatch
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&req); err != nil {
		return apierr.New(400, apierr.InvalidBody, "invalid attachment update")
	}
	expected, op, err := wizardOperation(req.ExpectedRevision, req.OperationID)
	if err != nil {
		return err
	}
	if req.Kind != nil && *req.Kind != AttachmentKindReceipt && *req.Kind != AttachmentKindOther {
		return invalidAttachmentKindError(AttachmentOwnerEntry)
	}
	update := AttachmentUpdate{ID: id, OwnerID: record.ID, OwnerType: AttachmentOwnerEntry, Kind: req.Kind, Position: req.Position, SetCaption: len(req.Caption) > 0}
	if update.SetCaption {
		caption, err := optionalJSONString(req.Caption)
		if err != nil || utf8.RuneCountInString(strings.TrimSpace(caption)) > 500 {
			return apierr.New(400, apierr.InvalidBody, "invalid attachment caption")
		}
		update.Caption = optionalTrim(caption)
	}
	store := h.Store.(*PostgresStore)
	revision, err := store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, op, "attachment-update", wizardFingerprint([]any{id, req}), func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		if wizardFingerprint(record.State) != wizardFingerprint(locked.State) {
			return ErrWizardConflict
		}
		_, err := updateAttachmentTx(ctx, q, tenancy.MustOrg(ctx), update)
		return err
	})
	if err != nil {
		return wizardError(err)
	}
	att, err := h.Store.GetAttachment(c.Context(), AttachmentOwnerEntry, record.ID, id)
	if err != nil {
		return wizardError(err)
	}
	att.DraftRevision = revision
	return c.JSON(att)
}
func (h Handler) deleteWizardAttachment(c fiber.Ctx, record wizardRecord) error {
	id, err := uuid.Parse(c.Params("attachmentId"))
	if err != nil {
		return apierr.New(400, apierr.InvalidID, "invalid attachment ID")
	}
	expected, op, err := wizardOperation(expectedRevisionQuery(c), c.Query("operation_id"))
	if err != nil {
		return err
	}
	store := h.Store.(*PostgresStore)
	revision, err := store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, op, "attachment-delete", wizardFingerprint([]any{id, expected}), func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		if wizardFingerprint(record.State) != wizardFingerprint(locked.State) {
			return ErrWizardConflict
		}
		count, err := q.SoftRemoveAttachment(ctx, sqlcgen.SoftRemoveAttachmentParams{OrgID: tenancy.MustOrg(ctx), OwnerType: AttachmentOwnerEntry, OwnerID: record.ID, ID: id, RemovedBySubject: sql.NullString{String: identity.Subject(c), Valid: true}})
		if err != nil {
			return err
		}
		if count == 0 {
			return ErrAttachmentNotFound
		}
		return nil
	})
	if err != nil {
		return wizardError(err)
	}
	return c.JSON(fiber.Map{"draft_revision": revision})
}
