package people

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrVersionConflict means the document changed since the version the caller
// based its write on. Current is the version now stored (0 when none).
type ErrVersionConflict struct{ Current int64 }

func (e *ErrVersionConflict) Error() string {
	return fmt.Sprintf("people document is at version %d", e.Current)
}

// State is the stored document and its bookkeeping.
type State struct {
	Version   int64
	Data      json.RawMessage
	UpdatedBy string
	UpdatedAt time.Time
}

// Store persists the per-organization document. The organization comes from
// the context; row-level security enforces it a second time.
type Store struct {
	db      *sql.DB
	queries *sqlcgen.Queries
}

// NewStore builds the store over an open database.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, queries: sqlcgen.New(db)}
}

// Get returns the stored document, or ok=false when nothing was saved yet.
func (s *Store) Get(ctx context.Context) (State, bool, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return State{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	row, err := s.queries.WithTx(tx).GetPeopleState(ctx, tenancy.MustOrg(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, err
	}
	return State{Version: row.Version, Data: row.State, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt}, true, nil
}

// Put replaces the document. expected is the version the caller read: 0 creates
// the first document, any other value must equal the stored version. A stale
// write returns *ErrVersionConflict and changes nothing. The caller validates
// the document first.
func (s *Store) Put(ctx context.Context, expected int64, data []byte, actor string) (State, error) {
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return State{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	var version int64
	var updatedAt time.Time
	if expected == 0 {
		row, err := queries.InsertPeopleState(ctx, sqlcgen.InsertPeopleStateParams{OrgID: org, State: data, UpdatedBy: actor})
		if errors.Is(err, sql.ErrNoRows) {
			return State{}, conflict(ctx, queries)
		}
		if err != nil {
			return State{}, err
		}
		version, updatedAt = row.Version, row.UpdatedAt
	} else {
		row, err := queries.UpdatePeopleState(ctx, sqlcgen.UpdatePeopleStateParams{OrgID: org, State: data, UpdatedBy: actor, Version: expected})
		if errors.Is(err, sql.ErrNoRows) {
			return State{}, conflict(ctx, queries)
		}
		if err != nil {
			return State{}, err
		}
		version, updatedAt = row.Version, row.UpdatedAt
	}
	if err := tx.Commit(); err != nil {
		return State{}, err
	}
	return State{Version: version, Data: data, UpdatedBy: actor, UpdatedAt: updatedAt}, nil
}

// conflict reads the stored version after a refused write, in the same
// transaction, so the caller can show or refetch the current one.
func conflict(ctx context.Context, queries *sqlcgen.Queries) error {
	current, err := queries.GetPeopleState(ctx, tenancy.MustOrg(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return &ErrVersionConflict{Current: 0}
	}
	if err != nil {
		return err
	}
	return &ErrVersionConflict{Current: current.Version}
}
