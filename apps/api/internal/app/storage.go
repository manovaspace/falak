package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// storageMeter connects lifecycle transactions to the metering owner.
type storageMeter struct{}

func (storageMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, objectID string, delta int64, eventID string) error {
	return metering.RecordStorageEventTx(ctx, tx, orgID, objectID, eventID, delta)
}

func (storageMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, total int64, eventID string) error {
	return metering.SetStorageBaselineTx(ctx, tx, orgID, eventID, total)
}

type storageOrgLister interface {
	ListOrgIDs(context.Context) ([]uuid.UUID, error)
}

type storageCleaner interface {
	ListObjects(context.Context, uuid.UUID, int32) ([]storageobjects.Object, error)
	Recover(context.Context, storageobjects.Ticket, time.Duration) (bool, error)
	ProcessDeletes(context.Context, int) (int, error)
}

// runStorageCleanup stops provider calls and tenant traversal when ctx is canceled.
func runStorageCleanup(ctx context.Context, orgs storageOrgLister, cleaner storageCleaner, interval time.Duration, logger *slog.Logger) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := storageCleanupPass(ctx, orgs, cleaner); err != nil && ctx.Err() == nil {
			logger.Warn("storage cleanup did not complete", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func storageCleanupPass(ctx context.Context, orgs storageOrgLister, cleaner storageCleaner) error {
	listCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	ids, err := orgs.ListOrgIDs(listCtx)
	cancel()
	if err != nil {
		return err
	}
	var failures error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}
		if id == uuid.Nil {
			continue
		}
		tenantCtx, cancel := context.WithTimeout(tenancy.WithOrg(ctx, id), 30*time.Second)
		failures = errors.Join(failures, storageCleanupTenant(tenantCtx, cleaner))
		cancel()
	}
	return failures
}

func storageCleanupTenant(ctx context.Context, cleaner storageCleaner) error {
	var failures error
	for after := uuid.Nil; ; {
		objects, err := cleaner.ListObjects(ctx, after, 100)
		if err != nil {
			return errors.Join(failures, err)
		}
		for _, object := range objects {
			if err := ctx.Err(); err != nil {
				return errors.Join(failures, err)
			}
			switch object.Ticket.State {
			case "reserved", "uploaded", "uploading":
				_, err := cleaner.Recover(ctx, object.Ticket, time.Hour)
				failures = errors.Join(failures, err)
			}
		}
		if len(objects) < 100 {
			break
		}
		next := objects[len(objects)-1].Ticket.ID
		if next == uuid.Nil || next.String() <= after.String() {
			return errors.Join(failures, errors.New("storage cleanup received an invalid object cursor"))
		}
		after = next
	}
	_, err := cleaner.ProcessDeletes(ctx, 100)
	return errors.Join(failures, err)
}
