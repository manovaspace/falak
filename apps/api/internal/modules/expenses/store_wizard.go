package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type wizardRecord struct {
	ID                          uuid.UUID
	Status, Actor, CreationHash string
	State                       *WizardState
	Revision                    int64
	Discarded                   bool
}

type wizardPersistence interface {
	loadWizard(context.Context, uuid.UUID) (wizardRecord, error)
	createWizard(context.Context, uuid.UUID, string, *WizardState) error
	mutateWizard(context.Context, uuid.UUID, string, int64, uuid.UUID, string, string, func(context.Context, *sql.Tx, *sqlcgen.Queries, wizardRecord) error) (int64, error)
}

func (s *PostgresStore) loadWizard(ctx context.Context, id uuid.UUID) (wizardRecord, error) {
	row, err := s.queries.GetWizardDraft(ctx, sqlcgen.GetWizardDraftParams{OrgID: tenancy.MustOrg(ctx), ID: id})
	if err != nil {
		return wizardRecord{}, err
	}
	state, err := decodeWizardState(row.WizardState)
	return wizardRecord{ID: id, Status: row.RecordStatus, Actor: row.UploaderSubject, CreationHash: row.WizardCreationHash.String, State: state, Revision: row.DraftRevision, Discarded: row.WizardDiscardedAt.Valid}, err
}

func (s *PostgresStore) createWizard(ctx context.Context, id uuid.UUID, actor string, state *WizardState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	hash := wizardFingerprint(state)
	_, err = s.queries.CreateWizardDraft(ctx, sqlcgen.CreateWizardDraftParams{ID: id, OrgID: tenancy.MustOrg(ctx), Actor: actor, WizardState: raw, RequestHash: sql.NullString{String: hash, Valid: true}})
	if err != nil {
		return err
	}
	saved, err := s.loadWizard(ctx, id)
	if err != nil {
		return err
	}
	if saved.State == nil || saved.Status != "draft" || saved.Discarded || saved.Actor != actor || saved.CreationHash != hash {
		return ErrWizardReplayConflict
	}
	return nil
}

// mutateWizard serializes every mutation and checks replay before the revision.
func (s *PostgresStore) mutateWizard(ctx context.Context, id uuid.UUID, actor string, expected int64, op uuid.UUID, kind, hash string, apply func(context.Context, *sql.Tx, *sqlcgen.Queries, wizardRecord) error) (int64, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	row, err := q.LockWizardDraft(ctx, sqlcgen.LockWizardDraftParams{OrgID: org, ID: id})
	if err != nil {
		return 0, err
	}
	if row.UploaderSubject != actor {
		return 0, ErrExpenseNotFound
	}
	replay, err := q.GetWizardOperation(ctx, sqlcgen.GetWizardOperationParams{OrgID: org, DraftID: id, OperationID: op})
	if err == nil {
		if replay.Actor != actor || replay.RequestHash != hash || replay.OperationKind != kind {
			return 0, ErrWizardReplayConflict
		}
		return replay.ResultRevision, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.RecordStatus != "draft" || row.WizardDiscardedAt.Valid {
		return 0, ErrWizardConflict
	}
	if row.DraftRevision != expected {
		return 0, ErrWizardConflict
	}
	state, err := decodeWizardState(row.WizardState)
	if err != nil {
		return 0, err
	}
	record := wizardRecord{ID: id, Status: row.RecordStatus, Actor: actor, State: state, Revision: row.DraftRevision}
	if err = apply(ctx, tx, q, record); err != nil {
		return 0, err
	}
	revision, err := q.BumpWizardRevision(ctx, sqlcgen.BumpWizardRevisionParams{OrgID: org, ID: id})
	if err != nil {
		return 0, err
	}
	if err = q.InsertWizardOperation(ctx, sqlcgen.InsertWizardOperationParams{OrgID: org, DraftID: id, OperationID: op, Actor: actor, RequestHash: hash, ResultRevision: revision, OperationKind: kind}); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return revision, nil
}
