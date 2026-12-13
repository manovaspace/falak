// Package storageobjects owns organization object capacity and durable cleanup.
package storageobjects

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	ErrInvalid       = errors.New("invalid storage operation")
	ErrUninitialized = errors.New("organization storage is not initialized")
	ErrConflict      = errors.New("storage operation input conflicts")
	ErrNotFound      = errors.New("storage object not found")
	ErrInProgress    = errors.New("storage upload is in progress")
	ErrState         = errors.New("storage object state does not permit this operation")
	ErrQuarantined   = errors.New("storage upload completion is uncertain")
)

// Upload separates original request identity from stored object metadata.
type Upload struct {
	OperationID       string
	InputFingerprint  string
	SourceModule      string
	ResourceType      string
	ResourceID        string
	Filename          string
	MediaType         string
	SHA256            string
	NormalizerVersion string
	SizeBytes         int64
}

// Reference identifies the resource that retains an object.
type Reference struct {
	SourceModule string
	ResourceType string
	ResourceID   string
}

// Ticket identifies one immutable object and its single upload attempt.
// A replay returns the original metadata even after a normalizer upgrade.
type Ticket struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	ObjectKey    string
	AttemptToken uuid.UUID
	Upload       Upload
	State        string
	// Created is false for a replay. A replay cannot abandon another request's ticket.
	Created bool
}

// MeterWriter applies deltas and baselines inside the lifecycle transaction.
// The implementation must deduplicate eventID within that transaction.
type MeterWriter interface {
	RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, objectID string, delta int64, eventID string) error
	SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, total int64, eventID string) error
}

// Service coordinates database state and provider calls through explicit ports.
type Service struct {
	db      *sql.DB
	objects storage.ObjectStore
	limits  planlimits.Limits
	meter   MeterWriter
}

func New(db *sql.DB, objects storage.ObjectStore, limits planlimits.Limits) *Service {
	return &Service{db: db, objects: objects, limits: limits}
}

// WithMeter configures the writer before the service accepts concurrent calls.
func (s *Service) WithMeter(writer MeterWriter) *Service {
	s.meter = writer
	return s
}

func org(ctx context.Context) (uuid.UUID, error) {
	id, ok := tenancy.OrgFrom(ctx)
	if !ok || id == uuid.Nil {
		return uuid.Nil, tenancy.ErrOrgRequired
	}
	return id, nil
}

func digestValid(v string) bool {
	if len(v) != 64 || strings.ToLower(v) != v {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}

func textValid(v string, max int) bool {
	return utf8.ValidString(v) && strings.TrimSpace(v) != "" && utf8.RuneCountInString(v) <= max && !strings.ContainsRune(v, 0)
}

func validate(in Upload) error {
	if !textValid(in.OperationID, 200) || !digestValid(in.InputFingerprint) ||
		!textValid(in.SourceModule, 80) || !textValid(in.ResourceType, 80) || !textValid(in.ResourceID, 200) ||
		!textValid(in.Filename, 255) || !textValid(in.MediaType, 100) || !digestValid(in.SHA256) ||
		!utf8.ValidString(in.NormalizerVersion) || utf8.RuneCountInString(in.NormalizerVersion) > 80 || strings.ContainsRune(in.NormalizerVersion, 0) ||
		in.SizeBytes <= 0 || in.SizeBytes == math.MaxInt64 {
		return ErrInvalid
	}
	return nil
}

func ticket(row sqlcgen.StorageobjectsObject) Ticket {
	return Ticket{ID: row.ID, OrgID: row.OrgID, ObjectKey: row.ObjectKey, AttemptToken: row.AttemptToken, State: row.State,
		Upload: Upload{OperationID: row.OperationID, InputFingerprint: row.InputFingerprint, SourceModule: row.SourceModule,
			ResourceType: row.ResourceType, ResourceID: row.ResourceID, Filename: row.Filename, MediaType: row.MediaType,
			SizeBytes: row.SizeBytes, SHA256: row.Sha256, NormalizerVersion: row.NormalizerVersion}}
}

func reference(row sqlcgen.StorageobjectsObject) Reference {
	return Reference{SourceModule: row.SourceModule, ResourceType: row.ResourceType, ResourceID: row.ResourceID}
}

func sameTicket(row sqlcgen.StorageobjectsObject, t Ticket) bool {
	return row.ID == t.ID && row.OrgID == t.OrgID && row.ObjectKey == t.ObjectKey && row.AttemptToken == t.AttemptToken && ticket(row).Upload == t.Upload
}

func (s *Service) transaction(ctx context.Context, fn func(*sql.Tx, *sqlcgen.Queries) error) error {
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx, sqlcgen.New(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

// Initialized reports whether legacy inventory and its baseline committed.
func (s *Service) Initialized(ctx context.Context) (bool, error) {
	id, err := org(ctx)
	if err != nil {
		return false, err
	}
	return InitializedUsage(ctx, s.db, id)
}

// InitializedUsage reads initialization through the caller's tenant transaction.
func InitializedUsage(ctx context.Context, q planlimits.Querier, id uuid.UUID) (bool, error) {
	if err := usageOrg(ctx, id); err != nil {
		return false, err
	}
	dbtx, ok := q.(sqlcgen.DBTX)
	if !ok {
		return false, ErrInvalid
	}
	account, err := sqlcgen.New(dbtx).GetStorageAccount(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return account.BackfillVersion > 0, err
}

// Reserve serializes capacity checks before any provider upload.
func (s *Service) Reserve(ctx context.Context, in Upload) (Ticket, error) {
	id, err := org(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if err := validate(in); err != nil {
		return Ticket{}, err
	}
	var out Ticket
	err = s.transaction(ctx, func(tx *sql.Tx, q *sqlcgen.Queries) error {
		account, err := q.LockStorageAccount(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUninitialized
		}
		if err != nil {
			return err
		}
		if account.BackfillVersion == 0 {
			return ErrUninitialized
		}
		prior, err := q.GetStorageOperation(ctx, sqlcgen.GetStorageOperationParams{OrgID: id, OperationID: in.OperationID})
		if err == nil {
			if prior.InputFingerprint != in.InputFingerprint || reference(prior) != (Reference{in.SourceModule, in.ResourceType, in.ResourceID}) {
				return ErrConflict
			}
			out = ticket(prior)
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		current, err := q.StorageCapacityUsage(ctx, id)
		if err != nil {
			return err
		}
		if current > math.MaxInt64-in.SizeBytes {
			return ErrInvalid
		}
		if s.limits != nil {
			if err := s.limits.AdmitTx(ctx, tx, id, planlimits.MeterStorageBytes, in.SizeBytes, CapacityUsage); err != nil {
				return err
			}
		}
		objectID := uuid.New()
		row, err := q.InsertStorageObject(ctx, insertParams(id, objectID, "objects/"+id.String()+"/"+objectID.String(), in, "reserved", false))
		out = ticket(row)
		out.Created = err == nil
		return err
	})
	return out, err
}

func insertParams(orgID, id uuid.UUID, key string, in Upload, state string, retained bool) sqlcgen.InsertStorageObjectParams {
	return sqlcgen.InsertStorageObjectParams{ID: id, OrgID: orgID, ObjectKey: key, OperationID: in.OperationID,
		InputFingerprint: in.InputFingerprint, SourceModule: in.SourceModule, ResourceType: in.ResourceType,
		ResourceID: in.ResourceID, Filename: in.Filename, MediaType: in.MediaType, SizeBytes: in.SizeBytes,
		Sha256: in.SHA256, NormalizerVersion: in.NormalizerVersion, State: state, Retained: retained, AttemptToken: uuid.New()}
}

func lockTicket(ctx context.Context, q *sqlcgen.Queries, t Ticket) (sqlcgen.StorageobjectsObject, error) {
	id, err := org(ctx)
	if err != nil {
		return sqlcgen.StorageobjectsObject{}, err
	}
	if id != t.OrgID || t.ID == uuid.Nil {
		return sqlcgen.StorageobjectsObject{}, ErrNotFound
	}
	row, err := q.LockStorageObject(ctx, sqlcgen.LockStorageObjectParams{OrgID: id, ID: t.ID})
	if errors.Is(err, sql.ErrNoRows) {
		return row, ErrNotFound
	}
	if err != nil {
		return row, err
	}
	if !sameTicket(row, t) {
		return row, ErrConflict
	}
	return row, nil
}

// Upload performs at most one PUT for a ticket. A failed PUT remains charged.
func (s *Service) Upload(ctx context.Context, t Ticket, body io.Reader) error {
	if s.objects == nil || body == nil || validate(t.Upload) != nil {
		return ErrInvalid
	}
	// S3 checksum middleware and retries require the original seekable reader.
	// Verify the payload before acquiring the upload claim or calling S3.
	reader, ok := body.(io.ReadSeeker)
	if !ok {
		return ErrInvalid
	}
	start, err := reader.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	hash := sha256.New()
	count, readErr := io.Copy(hash, io.LimitReader(reader, t.Upload.SizeBytes+1))
	_, seekErr := reader.Seek(start, io.SeekStart)
	if readErr != nil || seekErr != nil {
		return errors.Join(readErr, seekErr)
	}
	if count != t.Upload.SizeBytes || hex.EncodeToString(hash.Sum(nil)) != t.Upload.SHA256 {
		return ErrInvalid
	}
	perform := false
	err = s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		row, err := lockTicket(ctx, q, t)
		if err != nil {
			return err
		}
		switch row.State {
		case "uploaded", "retained":
			return nil
		case "uploading":
			return ErrInProgress
		case "quarantined":
			return ErrQuarantined
		case "reserved":
			n, err := q.StartStorageUpload(ctx, sqlcgen.StartStorageUploadParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			perform = n == 1
			return err
		default:
			return ErrState
		}
	})
	if err != nil || !perform {
		return err
	}

	putErr := s.objects.Put(ctx, t.ObjectKey, reader, t.Upload.SizeBytes, t.Upload.MediaType)
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if putErr != nil {
		stateErr := s.transaction(finishCtx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
			_, err := q.QuarantineStorageUpload(finishCtx, sqlcgen.QuarantineStorageUploadParams{OrgID: t.OrgID, ID: t.ID, AttemptToken: t.AttemptToken})
			return err
		})
		return errors.Join(ErrQuarantined, putErr, stateErr)
	}
	return s.transaction(finishCtx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		n, err := q.FinishStorageUpload(finishCtx, sqlcgen.FinishStorageUploadParams{OrgID: t.OrgID, ID: t.ID, AttemptToken: t.AttemptToken})
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrQuarantined
		}
		return nil
	})
}

// PresignPut issues a pre-signed PUT URL for a reserved ticket when the underlying store supports presigning.
func (s *Service) PresignPut(ctx context.Context, t Ticket, ttl time.Duration) (string, error) {
	presigner, ok := s.objects.(storage.Presigner)
	if !ok || s.objects == nil {
		return "", ErrInvalid
	}
	if t.State != "reserved" || validate(t.Upload) != nil {
		return "", ErrState
	}
	return presigner.PresignPut(ctx, t.ObjectKey, t.Upload.MediaType, t.Upload.SizeBytes, ttl)
}

// LookupTicket resolves a reserved/uploaded ticket by ID and attempt token within the caller's organization.
func (s *Service) LookupTicket(ctx context.Context, id, attemptToken uuid.UUID) (Ticket, error) {
	orgID, err := org(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if id == uuid.Nil || attemptToken == uuid.Nil {
		return Ticket{}, ErrInvalid
	}
	var out Ticket
	err = s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		row, err := q.LockStorageObject(ctx, sqlcgen.LockStorageObjectParams{OrgID: orgID, ID: id})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.AttemptToken != attemptToken {
			return ErrConflict
		}
		out = ticket(row)
		return nil
	})
	return out, err
}

// CompletePresigned verifies an object uploaded directly to object storage and transitions reserved -> uploaded.
func (s *Service) CompletePresigned(ctx context.Context, t Ticket) error {
	if s.objects == nil || validate(t.Upload) != nil {
		return ErrInvalid
	}
	perform := false
	err := s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		row, err := lockTicket(ctx, q, t)
		if err != nil {
			return err
		}
		switch row.State {
		case "uploaded", "retained":
			return nil
		case "uploading":
			return ErrInProgress
		case "quarantined":
			return ErrQuarantined
		case "reserved":
			n, err := q.StartStorageUpload(ctx, sqlcgen.StartStorageUploadParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			perform = n == 1
			return err
		default:
			return ErrState
		}
	})
	if err != nil || !perform {
		return err
	}

	verifyErr := s.verifyUploadedObject(ctx, t)
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if verifyErr != nil {
		stateErr := s.transaction(finishCtx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
			if errors.Is(verifyErr, ErrInvalid) || errors.Is(verifyErr, ErrNotFound) {
				return q.RetireStorageObject(finishCtx, sqlcgen.RetireStorageObjectParams{OrgID: t.OrgID, ID: t.ID})
			}
			_, err := q.QuarantineStorageUpload(finishCtx, sqlcgen.QuarantineStorageUploadParams{OrgID: t.OrgID, ID: t.ID, AttemptToken: t.AttemptToken})
			return err
		})
		return errors.Join(verifyErr, stateErr)
	}
	return s.transaction(finishCtx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		n, err := q.FinishStorageUpload(finishCtx, sqlcgen.FinishStorageUploadParams{OrgID: t.OrgID, ID: t.ID, AttemptToken: t.AttemptToken})
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrQuarantined
		}
		return nil
	})
}

func (s *Service) verifyUploadedObject(ctx context.Context, t Ticket) error {
	if inspector, ok := s.objects.(storage.Inspector); ok {
		info, err := inspector.Head(ctx, t.ObjectKey)
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}
		if info.SizeBytes != t.Upload.SizeBytes {
			return ErrInvalid
		}
	}
	body, err := s.objects.Get(ctx, t.ObjectKey)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	defer func() { _ = body.Close() }()

	head := make([]byte, 512)
	nHead, readHeadErr := io.ReadFull(body, head)
	if readHeadErr != nil && !errors.Is(readHeadErr, io.EOF) && !errors.Is(readHeadErr, io.ErrUnexpectedEOF) {
		return readHeadErr
	}
	head = head[:nHead]
	if nHead == 0 || http.DetectContentType(head) != t.Upload.MediaType {
		return ErrInvalid
	}

	hash := sha256.New()
	_, _ = hash.Write(head)
	rest, copyErr := io.Copy(hash, io.LimitReader(body, t.Upload.SizeBytes-int64(nHead)+1))
	if copyErr != nil {
		return copyErr
	}
	total := int64(nHead) + rest
	if total != t.Upload.SizeBytes || hex.EncodeToString(hash.Sum(nil)) != t.Upload.SHA256 {
		return ErrInvalid
	}
	return nil
}

// RetainTx attaches the uploaded object inside the owner's metadata transaction.
func (s *Service) RetainTx(ctx context.Context, tx *sql.Tx, t Ticket, ref Reference) error {
	if tx == nil {
		return ErrInvalid
	}
	q := sqlcgen.New(tx)
	row, err := lockTicket(ctx, q, t)
	if err != nil {
		return err
	}
	if reference(row) != ref {
		return ErrConflict
	}
	if row.State == "retained" {
		return nil
	}
	if row.State != "uploaded" {
		return ErrState
	}
	if err := q.RetainStorageObject(ctx, sqlcgen.RetainStorageObjectParams{OrgID: row.OrgID, ID: row.ID}); err != nil {
		return err
	}
	return s.delta(ctx, tx, row, row.SizeBytes, "retained")
}

// RetireTx preserves the charge until durable deletion succeeds.
func (s *Service) RetireTx(ctx context.Context, tx *sql.Tx, key string) error {
	if tx == nil {
		return ErrInvalid
	}
	id, err := org(ctx)
	if err != nil {
		return err
	}
	q := sqlcgen.New(tx)
	row, err := q.LockStorageObjectByKey(ctx, sqlcgen.LockStorageObjectByKeyParams{OrgID: id, ObjectKey: key})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	switch row.State {
	case "deleted", "pending_delete":
		return nil
	case "uploaded", "retained":
		return q.RetireStorageObject(ctx, sqlcgen.RetireStorageObjectParams{OrgID: id, ID: row.ID})
	default:
		return ErrState
	}
}

// Abandon never deletes a retained object or releases an uncertain upload.
func (s *Service) Abandon(ctx context.Context, t Ticket) error {
	if !t.Created {
		return nil
	}
	return s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		row, err := lockTicket(ctx, q, t)
		if err != nil {
			return err
		}
		switch row.State {
		case "reserved":
			_, err := q.CancelStorageReservation(ctx, sqlcgen.CancelStorageReservationParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			return err
		case "uploaded":
			return q.RetireStorageObject(ctx, sqlcgen.RetireStorageObjectParams{OrgID: row.OrgID, ID: row.ID})
		case "uploading":
			_, err := q.QuarantineStorageUpload(ctx, sqlcgen.QuarantineStorageUploadParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			return err
		default:
			return nil
		}
	})
}

func (s *Service) delta(ctx context.Context, tx *sql.Tx, row sqlcgen.StorageobjectsObject, amount int64, action string) error {
	if s.meter == nil {
		return nil
	}
	return s.meter.RecordStorageDeltaTx(ctx, tx, row.OrgID, row.ID.String(), amount, "storage:"+row.ID.String()+":"+action)
}

// ProcessDeletes processes at most limit objects for the context's organization.
// It returns confirmed deletions and preserves failed work for a later retry.
func (s *Service) ProcessDeletes(ctx context.Context, limit int) (int, error) {
	id, err := org(ctx)
	if err != nil {
		return 0, err
	}
	if limit < 1 || limit > 1000 || s.objects == nil {
		return 0, ErrInvalid
	}
	completed := 0
	var failures error
	for range limit {
		var row sqlcgen.StorageobjectsObject
		err := s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
			var err error
			row, err = q.ClaimStorageDeletion(ctx, sqlcgen.ClaimStorageDeletionParams{OrgID: id, Claim: uuid.New()})
			return err
		})
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return completed, errors.Join(failures, err)
		}
		deleteErr := s.objects.Delete(ctx, row.ObjectKey)
		ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		if deleteErr != nil && !errors.Is(deleteErr, storage.ErrNotFound) {
			ackErr := s.transaction(ackCtx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
				return q.FailStorageDeletion(ackCtx, sqlcgen.FailStorageDeletionParams{OrgID: id, ID: row.ID, DeleteClaim: row.DeleteClaim})
			})
			failures = errors.Join(failures, deleteErr, ackErr)
			cancel()
			continue
		}
		ackErr := s.transaction(ackCtx, func(tx *sql.Tx, q *sqlcgen.Queries) error {
			current, err := q.LockStorageObject(ackCtx, sqlcgen.LockStorageObjectParams{OrgID: id, ID: row.ID})
			if err != nil {
				return err
			}
			if current.State != "pending_delete" || current.DeleteClaim != row.DeleteClaim {
				return ErrState
			}
			if err := q.CompleteStorageDeletion(ackCtx, sqlcgen.CompleteStorageDeletionParams{OrgID: id, ID: row.ID}); err != nil {
				return err
			}
			if current.Retained {
				return s.delta(ackCtx, tx, current, -current.SizeBytes, "deleted")
			}
			return nil
		})
		cancel()
		if ackErr != nil {
			failures = errors.Join(failures, ackErr)
		} else {
			completed++
		}
	}
	return completed, failures
}

// ImportTx imports inspected legacy metadata without uploading or changing bytes.
// The caller must stop old writers and resolve inventory blockers first.
func (s *Service) ImportTx(ctx context.Context, tx *sql.Tx, key string, in Upload) (Ticket, error) {
	id, err := org(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if tx == nil || !textValid(key, 1024) {
		return Ticket{}, ErrInvalid
	}
	if err := validate(in); err != nil {
		return Ticket{}, err
	}
	q := sqlcgen.New(tx)
	if err := q.EnsureStorageAccount(ctx, id); err != nil {
		return Ticket{}, err
	}
	account, err := q.LockStorageAccount(ctx, id)
	if err != nil {
		return Ticket{}, err
	}
	prior, err := q.LockStorageObjectByKey(ctx, sqlcgen.LockStorageObjectByKeyParams{OrgID: id, ObjectKey: key})
	if err == nil {
		if ticket(prior).Upload != in || !prior.Retained || prior.State != "retained" {
			return Ticket{}, ErrConflict
		}
		return ticket(prior), nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Ticket{}, err
	}
	if account.BackfillVersion != 0 {
		return Ticket{}, ErrState
	}
	current, err := q.StorageCapacityUsage(ctx, id)
	if err != nil {
		return Ticket{}, err
	}
	if current > math.MaxInt64-in.SizeBytes {
		return Ticket{}, ErrInvalid
	}
	row, err := q.InsertStorageObject(ctx, insertParams(id, uuid.New(), key, in, "retained", true))
	return ticket(row), err
}

// InitializeTx commits an imported baseline or initializes a proven empty tenant.
// Call it after all ImportTx operations in the same transaction.
func (s *Service) InitializeTx(ctx context.Context, tx *sql.Tx, version int32) error {
	id, err := org(ctx)
	if err != nil {
		return err
	}
	if tx == nil || version < 1 {
		return ErrInvalid
	}
	q := sqlcgen.New(tx)
	if err := q.EnsureStorageAccount(ctx, id); err != nil {
		return err
	}
	account, err := q.LockStorageAccount(ctx, id)
	if err != nil {
		return err
	}
	if account.BackfillVersion == version {
		return nil
	}
	if account.BackfillVersion > version {
		return ErrConflict
	}
	total, err := q.StorageRetainedUsage(ctx, id)
	if err != nil {
		return err
	}
	if s.meter != nil {
		if err := s.meter.SetStorageBaselineTx(ctx, tx, id, total, fmt.Sprintf("storage:baseline:%s:%d", id, version)); err != nil {
			return err
		}
	}
	return q.InitializeStorageAccount(ctx, sqlcgen.InitializeStorageAccountParams{OrgID: id, BackfillVersion: version})
}

// Usage counts retained bytes until their deletion acknowledgement commits.
func Usage(ctx context.Context, q planlimits.Querier, id uuid.UUID) (int64, error) {
	if err := usageOrg(ctx, id); err != nil {
		return 0, err
	}
	dbtx, ok := q.(sqlcgen.DBTX)
	if !ok {
		return 0, ErrInvalid
	}
	return sqlcgen.New(dbtx).StorageRetainedUsage(ctx, id)
}

// CapacityUsage includes unresolved uploads and reservations.
func CapacityUsage(ctx context.Context, q planlimits.Querier, id uuid.UUID) (int64, error) {
	if err := usageOrg(ctx, id); err != nil {
		return 0, err
	}
	dbtx, ok := q.(sqlcgen.DBTX)
	if !ok {
		return 0, ErrInvalid
	}
	return sqlcgen.New(dbtx).StorageCapacityUsage(ctx, id)
}

func usageOrg(ctx context.Context, id uuid.UUID) error {
	current, err := org(ctx)
	if err != nil {
		return err
	}
	if current != id {
		return ErrNotFound
	}
	return nil
}
