package storageobjects

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// Object is the tenant-scoped recovery view of a registry record.
// A quarantined or uploading object always keeps its capacity charge.
type Object struct {
	Ticket         Ticket
	Retained       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeleteAfter    time.Time
	DeleteAttempts int32
	DeleteClaim    uuid.NullUUID
}

func object(row sqlcgen.StorageobjectsObject) Object {
	return Object{Ticket: ticket(row), Retained: row.Retained, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		DeleteAfter: row.DeleteAfter, DeleteAttempts: row.DeleteAttempts, DeleteClaim: row.DeleteClaim}
}

// Lookup returns a known object without acquiring a mutation lock.
func (s *Service) Lookup(ctx context.Context, key string) (Object, error) {
	return lookup(ctx, sqlcgen.New(s.db), key)
}

// LookupOperation returns the request organization's object for an operation ID.
func (s *Service) LookupOperation(ctx context.Context, operationID string) (Object, error) {
	id, err := org(ctx)
	if err != nil {
		return Object{}, err
	}
	if !textValid(operationID, 200) {
		return Object{}, ErrInvalid
	}
	row, err := sqlcgen.New(s.db).GetStorageOperation(ctx, sqlcgen.GetStorageOperationParams{OrgID: id, OperationID: operationID})
	if errors.Is(err, sql.ErrNoRows) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, err
	}
	return object(row), nil
}

// LookupTx reads object metadata through the caller's tenant transaction.
func (s *Service) LookupTx(ctx context.Context, tx *sql.Tx, key string) (Object, error) {
	if tx == nil {
		return Object{}, ErrInvalid
	}
	return lookup(ctx, sqlcgen.New(tx), key)
}

func lookup(ctx context.Context, queries *sqlcgen.Queries, key string) (Object, error) {
	id, err := org(ctx)
	if err != nil {
		return Object{}, err
	}
	row, err := queries.LookupStorageObject(ctx, sqlcgen.LookupStorageObjectParams{OrgID: id, ObjectKey: key})
	if errors.Is(err, sql.ErrNoRows) {
		return Object{}, ErrNotFound
	}
	return object(row), err
}

// ListObjects returns a page ordered by object UUID. Pass uuid.Nil initially.
// Use the final object's ID as afterID for the next page.
func (s *Service) ListObjects(ctx context.Context, afterID uuid.UUID, limit int32) ([]Object, error) {
	id, err := org(ctx)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 1000 {
		return nil, ErrInvalid
	}
	rows, err := sqlcgen.New(s.db).ListStorageObjects(ctx, sqlcgen.ListStorageObjectsParams{OrgID: id, AfterID: afterID, PageSize: limit})
	if err != nil {
		return nil, err
	}
	out := make([]Object, 0, len(rows))
	for _, row := range rows {
		out = append(out, object(row))
	}
	return out, nil
}

// Recover fences stale unfinished work under the object lock.
// It never frees uploading or quarantined capacity. minimumAge must be at least one hour.
// Uploaded objects enter cleanup only when RetainTx did not retain them first.
func (s *Service) Recover(ctx context.Context, t Ticket, minimumAge time.Duration) (bool, error) {
	if minimumAge < time.Hour {
		return false, ErrInvalid
	}
	changed := false
	err := s.transaction(ctx, func(_ *sql.Tx, q *sqlcgen.Queries) error {
		row, err := lockTicket(ctx, q, t)
		if err != nil {
			return err
		}
		if time.Since(row.UpdatedAt) < minimumAge {
			return nil
		}
		switch row.State {
		case "reserved":
			n, err := q.CancelStorageReservation(ctx, sqlcgen.CancelStorageReservationParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			changed = n == 1
			return err
		case "uploaded":
			if err := q.RetireStorageObject(ctx, sqlcgen.RetireStorageObjectParams{OrgID: row.OrgID, ID: row.ID}); err != nil {
				return err
			}
			changed = true
			return nil
		case "uploading":
			n, err := q.QuarantineStorageUpload(ctx, sqlcgen.QuarantineStorageUploadParams{OrgID: row.OrgID, ID: row.ID, AttemptToken: row.AttemptToken})
			changed = n == 1
			return err
		default:
			return nil
		}
	})
	return changed && err == nil, err
}
