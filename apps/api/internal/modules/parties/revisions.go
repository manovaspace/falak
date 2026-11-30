package parties

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func newPartyRecorder() *revisions.Recorder {
	recorder, err := revisions.NewRecorder(revisions.Config{
		EntityTable:         "parties.parties",
		RevisionTable:       "parties.party_revisions",
		EntityIDColumn:      "party_id",
		BaselineActorColumn: "created_by_subject",
	})
	if err != nil {
		panic(err)
	}
	return recorder
}

func partySnapshot(p Party) map[string]any {
	snap := map[string]any{
		"id":           p.ID.String(),
		"kind":         string(p.Kind),
		"display_name": p.DisplayName,
		"is_active":    p.IsActive,
	}
	setOptSnap(snap, "first_name", p.FirstName)
	setOptSnap(snap, "last_name", p.LastName)
	setOptSnap(snap, "national_code", p.NationalCode)
	setOptSnap(snap, "legal_name", p.LegalName)
	setOptSnap(snap, "national_id", p.NationalID)
	setOptSnap(snap, "economic_code", p.EconomicCode)
	setOptSnap(snap, "mobile", p.Mobile)
	setOptSnap(snap, "email", p.Email)
	setOptSnap(snap, "description", p.Description)
	setOptSnap(snap, "user_subject", p.UserSubject)
	if len(p.Extras) > 0 {
		snap["extras"] = p.Extras
	} else {
		snap["extras"] = map[string]any{}
	}
	return snap
}

func setOptSnap(m map[string]any, key string, val *string) {
	if val != nil && strings.TrimSpace(*val) != "" {
		m[key] = *val
	} else {
		m[key] = nil
	}
}

func (s *PostgresStore) ListRevisions(ctx context.Context, partyID uuid.UUID) ([]Revision, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	party, err := loadPartyTx(ctx, tx, org, partyID)
	if err != nil {
		return nil, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT revision, parent_revision, restored_from, action, actor_subject, created_at, changes, details
		FROM parties.party_revisions
		WHERE org_id = $1 AND party_id = $2
		ORDER BY revision ASC`, org, partyID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var items []Revision
	for rows.Next() {
		item, err := scanPartyRevisionSummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		items = []Revision{{
			Revision:  1,
			Action:    revisions.ActionCreated,
			Actor:     RevisionActor{},
			CreatedAt: party.CreatedAt,
			Changes:   []revisions.Change{},
		}}
	}
	return items, nil
}

func (s *PostgresStore) GetRevision(ctx context.Context, partyID uuid.UUID, revision int) (Revision, error) {
	if revision < 1 {
		return Revision{}, ErrRevisionNotFound
	}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Revision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	party, err := loadPartyTx(ctx, tx, org, partyID)
	if err != nil {
		return Revision{}, err
	}

	row := tx.QueryRowContext(ctx, `
		SELECT revision, parent_revision, restored_from, action, actor_subject, created_at, changes, details, snapshot
		FROM parties.party_revisions
		WHERE org_id = $1 AND party_id = $2 AND revision = $3`, org, partyID, revision)
	item, err := scanPartyRevisionDetail(row)
	if errors.Is(err, sql.ErrNoRows) {
		if revision == 1 {
			var count int
			if cErr := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM parties.party_revisions WHERE org_id = $1 AND party_id = $2`, org, partyID).Scan(&count); cErr != nil {
				return Revision{}, cErr
			}
			if count == 0 {
				return Revision{
					Revision:  1,
					Action:    revisions.ActionCreated,
					Actor:     RevisionActor{},
					CreatedAt: party.CreatedAt,
					Changes:   []revisions.Change{},
					Snapshot:  partySnapshot(party),
				}, nil
			}
		}
		return Revision{}, ErrRevisionNotFound
	}
	if err != nil {
		return Revision{}, err
	}
	return item, nil
}

func scanPartyRevisionSummary(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details); err != nil {
		return Revision{}, err
	}
	return decodePartyRevisionColumns(item, parent, restored, changes, details)
}

func scanPartyRevisionDetail(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details, snapshotRaw []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details, &snapshotRaw); err != nil {
		return Revision{}, err
	}
	item, err := decodePartyRevisionColumns(item, parent, restored, changes, details)
	if err != nil {
		return Revision{}, err
	}
	item.Snapshot, err = decodeJSONObject(snapshotRaw)
	if err != nil {
		return Revision{}, err
	}
	return item, nil
}

func decodePartyRevisionColumns(item Revision, parent, restored sql.NullInt64, changes, details []byte) (Revision, error) {
	if parent.Valid {
		v := int(parent.Int64)
		item.ParentRevision = &v
	}
	if restored.Valid {
		v := int(restored.Int64)
		item.RestoredFrom = &v
	}
	item.Changes = []revisions.Change{}
	if len(changes) > 0 {
		if err := json.Unmarshal(changes, &item.Changes); err != nil {
			return Revision{}, err
		}
	}
	if item.Changes == nil {
		item.Changes = []revisions.Change{}
	}
	if len(details) > 0 {
		decoded, err := decodeJSONObject(details)
		if err != nil {
			return Revision{}, err
		}
		item.Details = decoded
	}
	return item, nil
}

func decodeJSONObject(raw []byte) (map[string]any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// recordPartyCreatedTx inserts revision 1 for a newly created party inside tx.
func (s *PostgresStore) recordPartyCreatedTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, p Party, actor string) error {
	_, err := s.recorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        p.ID,
		Action:          revisions.ActionCreated,
		Actor:           actor,
		After:           partySnapshot(p),
		RecordUnchanged: true,
	})
	return err
}

// recordPartyUpdatedTx records an updated revision inside tx, optionally enforcing expectedVersion.
func (s *PostgresStore) recordPartyUpdatedTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, expectedVersion *int, actor string, before, after Party, details map[string]any, force bool) (int, error) {
	res, err := s.recorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        after.ID,
		ExpectedVersion: expectedVersion,
		Action:          revisions.ActionUpdated,
		Actor:           actor,
		Before:          partySnapshot(before),
		After:           partySnapshot(after),
		Details:         details,
		RecordUnchanged: force,
	})
	if err != nil {
		return 0, err
	}
	return res.Version, nil
}

// unused time import guard
var _ = time.Time{}
