package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/receiptimage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// ObjectLifecycle owns capacity, immutable uploads, and durable deletion.
type ObjectLifecycle interface {
	Reserve(context.Context, storageobjects.Upload) (storageobjects.Ticket, error)
	Upload(context.Context, storageobjects.Ticket, io.Reader) error
	PresignPut(context.Context, storageobjects.Ticket, time.Duration) (string, error)
	LookupTicket(context.Context, uuid.UUID, uuid.UUID) (storageobjects.Ticket, error)
	CompletePresigned(context.Context, storageobjects.Ticket) error
	Lookup(context.Context, string) (storageobjects.Object, error)
	LookupTx(context.Context, *sql.Tx, string) (storageobjects.Object, error)
	RetainTx(context.Context, *sql.Tx, storageobjects.Ticket, storageobjects.Reference) error
	RetireTx(context.Context, *sql.Tx, string) error
	Abandon(context.Context, storageobjects.Ticket) error
}

func (s *PostgresStore) WithObjectLifecycle(lifecycle ObjectLifecycle) *PostgresStore {
	s.lifecycle = lifecycle
	return s
}

func normalizationError(err error) error {
	switch {
	case errors.Is(err, receiptimage.ErrTooLarge):
		return apierr.New(fiber.StatusRequestEntityTooLarge, apierr.FileTooLarge, "expense file exceeds processing limits")
	case errors.Is(err, receiptimage.ErrBusy):
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "image processing is busy")
	default:
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidFile, "invalid expense image")
	}
}

func normalizeFile(ctx context.Context, filename string, contents []byte, maxBytes int64) (receiptimage.Result, error) {
	out, err := receiptimage.Normalize(ctx, cleanFilename(filename), contents, maxBytes)
	if err != nil {
		return out, normalizationError(err)
	}
	return out, nil
}

type rawFileIdentity struct {
	filename, mediaType, checksum string
}
type rawFileContextKey struct{}

// financeUploadIdentity keeps retry identity separate from encoded output.
// Stable operations retain their uploaded object until retention or recovery fences them.
type financeUploadIdentity struct {
	operationID  string
	attachmentID uuid.UUID
	fingerprint  string
}
type financeUploadIdentityKey struct{}

type financeUploadState struct {
	tickets map[string]storageobjects.Ticket
}
type financeUploadStateKey struct{}

func withFinanceUploadIdentity(ctx context.Context, operation string, attachmentID uuid.UUID, fingerprint string) context.Context {
	return context.WithValue(ctx, financeUploadIdentityKey{}, financeUploadIdentity{operation, attachmentID, fingerprint})
}

func managedUploadError(err error) error {
	switch {
	case errors.Is(err, storageobjects.ErrConflict), errors.Is(err, storageobjects.ErrState):
		return apierr.New(fiber.StatusConflict, apierr.PaymentIdempotencyKeyConflict, "storage operation input conflicts")
	case errors.Is(err, storageobjects.ErrUninitialized), errors.Is(err, storageobjects.ErrInProgress), errors.Is(err, storageobjects.ErrQuarantined):
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseStorageUnavailable.Error())
	default:
		return err
	}
}

// financeOperationLookup is optional so isolated storage adapters remain usable.
type financeOperationLookup interface {
	LookupOperation(context.Context, string) (storageobjects.Object, error)
}

// replayFinanceFile avoids decoding bytes whose immutable representation exists.
// Reserve still validates the complete fingerprint before any reference is written.
func replayFinanceFile(ctx context.Context, lifecycle ObjectLifecycle) (receiptimage.Result, bool, error) {
	identity, stable := ctx.Value(financeUploadIdentityKey{}).(financeUploadIdentity)
	lookup, available := lifecycle.(financeOperationLookup)
	if !stable || !available {
		return receiptimage.Result{}, false, nil
	}
	obj, err := lookup.LookupOperation(ctx, identity.operationID)
	if errors.Is(err, storageobjects.ErrNotFound) {
		return receiptimage.Result{}, false, nil
	}
	if err != nil {
		return receiptimage.Result{}, false, managedUploadError(err)
	}
	switch obj.Ticket.State {
	case "uploaded", "retained":
		rememberFinanceUpload(ctx, obj.Ticket)
		return receiptimage.Result{Filename: obj.Ticket.Upload.Filename, MediaType: obj.Ticket.Upload.MediaType, SHA256: obj.Ticket.Upload.SHA256}, true, nil
	case "uploading", "quarantined":
		return receiptimage.Result{}, false, managedUploadError(storageobjects.ErrInProgress)
	case "reserved":
		return receiptimage.Result{}, false, nil
	default:
		return receiptimage.Result{}, false, managedUploadError(storageobjects.ErrState)
	}
}

func rememberFinanceUpload(ctx context.Context, ticket storageobjects.Ticket) {
	if state, ok := ctx.Value(financeUploadStateKey{}).(*financeUploadState); ok {
		state.tickets[ticket.ObjectKey] = ticket
	}
}

func storedFinanceChecksum(ctx context.Context, key string, contents []byte) string {
	if state, ok := ctx.Value(financeUploadStateKey{}).(*financeUploadState); ok {
		if ticket, found := state.tickets[key]; found {
			return ticket.Upload.SHA256
		}
	}
	return sha256Hex(contents)
}

func uploadManaged(ctx context.Context, lifecycle ObjectLifecycle, filename string, contents []byte, maxBytes int64) (storageobjects.Ticket, receiptimage.Result, error) {
	out := receiptimage.Result{Filename: cleanFilename(filename), MediaType: "", Contents: contents, SHA256: sha256Hex(contents)}
	out.MediaType = http.DetectContentType(contents[:min(512, len(contents))])
	if maxBytes > 0 && int64(len(contents)) > maxBytes {
		return storageobjects.Ticket{}, out, normalizationError(receiptimage.ErrTooLarge)
	}
	raw := rawFileIdentity{filename: filename, mediaType: out.MediaType, checksum: out.SHA256}
	if original, ok := ctx.Value(rawFileContextKey{}).(rawFileIdentity); ok {
		raw = original
	}
	id := uuid.New()
	identity, stable := ctx.Value(financeUploadIdentityKey{}).(financeUploadIdentity)
	operation := "finance:" + id.String()
	fingerprint := sha256Hex([]byte(raw.filename + "\x00" + raw.mediaType + "\x00" + raw.checksum))
	if stable {
		operation = identity.operationID
		id = identity.attachmentID
		fingerprint = sha256Hex([]byte(fingerprint + "\x00" + identity.fingerprint))
	}
	ticket, err := lifecycle.Reserve(ctx, storageobjects.Upload{
		OperationID: operation, InputFingerprint: fingerprint,
		SourceModule: "expenses", ResourceType: "attachment", ResourceID: id.String(),
		Filename: out.Filename, MediaType: out.MediaType, SizeBytes: int64(len(out.Contents)), SHA256: out.SHA256,
		NormalizerVersion: receiptimage.Version,
	})
	if err != nil {
		return ticket, out, managedUploadError(err)
	}
	// A previous normalization policy can produce different bytes. Do not feed
	// new bytes to Upload when the immutable object already exists.
	if ticket.State != "uploaded" && ticket.State != "retained" {
		if ticket.Upload.SHA256 != out.SHA256 || ticket.Upload.SizeBytes != int64(len(out.Contents)) || ticket.Upload.MediaType != out.MediaType {
			return ticket, out, managedUploadError(storageobjects.ErrConflict)
		}
		if err := lifecycle.Upload(ctx, ticket, bytes.NewReader(out.Contents)); err != nil {
			if !stable {
				abandonManaged(ctx, lifecycle, ticket)
			}
			mapped := managedUploadError(err)
			var failure *apierr.Failure
			if !errors.As(mapped, &failure) {
				mapped = apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, errExpenseUpload.Error())
			}
			return ticket, out, mapped
		}
	}
	rememberFinanceUpload(ctx, ticket)
	if out.SHA256 != ticket.Upload.SHA256 || int64(len(out.Contents)) != ticket.Upload.SizeBytes {
		// The caller must use ticket metadata for an older stored representation.
		out.Contents = nil
	}
	out.Filename, out.MediaType, out.SHA256 = ticket.Upload.Filename, ticket.Upload.MediaType, ticket.Upload.SHA256
	return ticket, out, nil
}

func abandonManaged(ctx context.Context, lifecycle ObjectLifecycle, ticket storageobjects.Ticket) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = lifecycle.Abandon(cleanup, ticket)
}

// retainAttachmentTx checks the registry metadata before linking its immutable key.
func (s *PostgresStore) insertAttachmentTx(ctx context.Context, tx *sql.Tx, queries *sqlcgen.Queries, orgID uuid.UUID, in AttachmentInsert) (Attachment, error) {
	if s.lifecycle != nil {
		obj, err := s.lifecycle.LookupTx(ctx, tx, in.ObjectKey)
		if err != nil {
			return Attachment{}, err
		}
		t := obj.Ticket
		attachmentID, err := uuid.Parse(t.Upload.ResourceID)
		if err != nil {
			return Attachment{}, storageobjects.ErrConflict
		}
		in.ID = attachmentID
		if t.Upload.SourceModule != "expenses" || t.Upload.ResourceType != "attachment" ||
			t.Upload.Filename != in.OriginalFilename || t.Upload.MediaType != in.MediaType ||
			t.Upload.SizeBytes != in.SizeBytes || in.SHA256 == nil || !strings.EqualFold(t.Upload.SHA256, *in.SHA256) {
			return Attachment{}, storageobjects.ErrConflict
		}
		if t.State == "retained" {
			row, err := queries.GetAttachment(ctx, sqlcgen.GetAttachmentParams{OrgID: orgID, OwnerType: in.OwnerType, OwnerID: in.OwnerID, ID: attachmentID})
			if errors.Is(err, sql.ErrNoRows) {
				return Attachment{}, storageobjects.ErrConflict
			}
			if err != nil {
				return Attachment{}, err
			}
			if row.ObjectKey != in.ObjectKey || row.CreatedBySubject != in.CreatedBySubject {
				return Attachment{}, storageobjects.ErrConflict
			}
			return attachmentFromSQLCRow(row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption, row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes, row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject), nil
		}
		if err := s.lifecycle.RetainTx(ctx, tx, t, storageobjects.Reference{SourceModule: t.Upload.SourceModule, ResourceType: t.Upload.ResourceType, ResourceID: t.Upload.ResourceID}); err != nil {
			return Attachment{}, err
		}
	}
	return insertAttachmentTx(ctx, queries, orgID, in)
}
