package people

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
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
	// Links maps each employee id to its party and engagement. Get and Put fill it
	// in the same transaction as the document.
	Links map[string]EmployeeLink
}

// Store persists the per-organization document. The organization comes from
// the context; row-level security enforces it a second time.
type Store struct {
	db              *sql.DB
	queries         *sqlcgen.Queries
	parties         PartyPort
	finance         FinanceLedger
	payslipRecorder *revisions.Recorder
}

// ErrPartiesNotWired means the store was built without the party directory
// port. A save would leave employees without parties, so it is refused.
var ErrPartiesNotWired = errors.New("people store has no party directory port")

// NewStore builds the store over an open database. Call WithParties before
// saving: every save keeps each employee's party in step with the document.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, queries: sqlcgen.New(db), payslipRecorder: newPayslipRecorder()}
}

// WithParties sets the party directory port that saves write through.
func (s *Store) WithParties(port PartyPort) *Store {
	s.parties = port
	return s
}

// Get returns the stored document, or ok=false when nothing was saved yet.
func (s *Store) Get(ctx context.Context) (State, bool, error) {
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return State{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	org := tenancy.MustOrg(ctx)
	row, err := s.queries.WithTx(tx).GetPeopleState(ctx, org)
	if errors.Is(err, sql.ErrNoRows) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, err
	}
	rows, err := s.queries.WithTx(tx).ListEmployeePartyLinks(ctx, org)
	if err != nil {
		return State{}, false, err
	}
	links := make(map[string]EmployeeLink, len(rows))
	for _, link := range rows {
		links[link.EmployeeID] = EmployeeLink{EmployeeID: link.EmployeeID, PartyID: link.PartyID, EngagementID: link.EngagementID}
	}
	return State{Version: row.Version, Data: row.State, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt, Links: links}, true, nil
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
	links, err := s.syncParties(ctx, tx, queries, data, actor)
	if err != nil {
		return State{}, err
	}
	if err := tx.Commit(); err != nil {
		return State{}, err
	}
	return State{Version: version, Data: data, UpdatedBy: actor, UpdatedAt: updatedAt, Links: links}, nil
}

// syncParties brings every employee's party and engagement in line with the
// saved document, inside the save transaction. Employees removed from the
// document are retired and their links deleted first, so an account subject
// they held can move to an employee who now holds it. Employees are then
// created or updated, and their links stored. It returns the links that hold
// after the save.
func (s *Store) syncParties(ctx context.Context, tx *sql.Tx, queries *sqlcgen.Queries, data []byte, actor string) (map[string]EmployeeLink, error) {
	if s.parties == nil {
		return nil, ErrPartiesNotWired
	}
	profiles, err := EmployeeProfiles(data)
	if err != nil {
		return nil, err
	}
	org := tenancy.MustOrg(ctx)
	rows, err := queries.ListEmployeePartyLinks(ctx, org)
	if err != nil {
		return nil, err
	}
	links := make(map[string]EmployeeLink, len(rows))
	for _, row := range rows {
		links[row.EmployeeID] = EmployeeLink{EmployeeID: row.EmployeeID, PartyID: row.PartyID, EngagementID: row.EngagementID}
	}
	present := make(map[string]struct{}, len(profiles))
	for _, profile := range profiles {
		present[profile.ID] = struct{}{}
	}
	removed := make([]string, 0)
	for id := range links {
		if _, ok := present[id]; !ok {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	for _, id := range removed {
		if err := s.parties.DeactivateEmployee(ctx, tx, links[id], actor); err != nil {
			return nil, err
		}
		// The id left the document, so its link goes. The party stays in the
		// directory and keeps its subject; a new id can take that party.
		if err := queries.DeleteEmployeeParty(ctx, sqlcgen.DeleteEmployeePartyParams{OrgID: org, EmployeeID: id}); err != nil {
			return nil, err
		}
		delete(links, id)
	}
	for _, profile := range profiles {
		var stored *EmployeeLink
		if link, ok := links[profile.ID]; ok {
			stored = &link
		}
		link, err := s.parties.SyncEmployee(ctx, tx, EmployeeParty{Link: stored, Profile: profile, ActorSubject: actor})
		if err != nil {
			return nil, err
		}
		links[profile.ID] = link
		if stored != nil && *stored == link {
			continue
		}
		if err := queries.UpsertEmployeeParty(ctx, sqlcgen.UpsertEmployeePartyParams{
			OrgID: org, EmployeeID: link.EmployeeID, PartyID: link.PartyID, EngagementID: link.EngagementID,
		}); err != nil {
			return nil, err
		}
	}
	return links, nil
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
