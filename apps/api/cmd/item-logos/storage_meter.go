package main

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
)

type storageMeter struct{}

func (storageMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, objectID string, delta int64, eventID string) error {
	return metering.RecordStorageEventTx(ctx, tx, orgID, objectID, eventID, delta)
}

func (storageMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, total int64, eventID string) error {
	return metering.SetStorageBaselineTx(ctx, tx, orgID, eventID, total)
}
