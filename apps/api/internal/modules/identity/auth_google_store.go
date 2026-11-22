package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// Google sign-in purposes stored with a hand-off state.
const (
	ssoPurposeSignIn = "sign_in"
	ssoPurposeInvite = "invite"
	ssoPurposeLink   = "link"
)

// SSOState is one stored Google hand-off. StateHash is the SHA-256 hex of the
// gateway state; the raw state, the invitation token and the code are never
// held here.
type SSOState struct {
	StateHash string
	Slug      string
	Purpose   string
	ReturnTo  string
	OrgID     *uuid.UUID
	ExpiresAt time.Time
}

// SSOStore holds the Google hand-off states. Rows have no tenant column and no
// row-level security; the state hash is the key.
type SSOStore interface {
	// Put stores one state and deletes the expired rows first.
	Put(ctx context.Context, state SSOState) error
	// Get returns the state when it exists and has not expired. ok is false for
	// an unknown or expired state.
	Get(ctx context.Context, stateHash string) (state SSOState, ok bool, err error)
	// Delete removes one state. A missing row is not an error.
	Delete(ctx context.Context, stateHash string) error
}

// PostgresSSOStore is the SSOStore backed by identity.sso_states.
type PostgresSSOStore struct {
	queries *sqlcgen.Queries
}

// NewPostgresSSOStore returns the store on the database handle.
func NewPostgresSSOStore(db *sql.DB) *PostgresSSOStore {
	return &PostgresSSOStore{queries: sqlcgen.New(db)}
}

// Put deletes the expired states and inserts the new one.
func (s *PostgresSSOStore) Put(ctx context.Context, state SSOState) error {
	if err := s.queries.DeleteExpiredSSOStates(ctx); err != nil {
		return err
	}
	return s.queries.InsertSSOState(ctx, sqlcgen.InsertSSOStateParams{
		StateHash: state.StateHash,
		Slug:      state.Slug,
		Purpose:   state.Purpose,
		ReturnTo:  state.ReturnTo,
		OrgID:     nullUUID(state.OrgID),
		ExpiresAt: state.ExpiresAt,
	})
}

// Get reads one live state.
func (s *PostgresSSOStore) Get(ctx context.Context, stateHash string) (SSOState, bool, error) {
	row, err := s.queries.GetLiveSSOState(ctx, stateHash)
	if errors.Is(err, sql.ErrNoRows) {
		return SSOState{}, false, nil
	}
	if err != nil {
		return SSOState{}, false, err
	}
	state := SSOState{
		StateHash: row.StateHash, Slug: row.Slug, Purpose: row.Purpose,
		ReturnTo: row.ReturnTo, ExpiresAt: row.ExpiresAt,
	}
	if row.OrgID.Valid {
		orgID := row.OrgID.UUID
		state.OrgID = &orgID
	}
	return state, true, nil
}

// Delete removes one state.
func (s *PostgresSSOStore) Delete(ctx context.Context, stateHash string) error {
	return s.queries.DeleteSSOState(ctx, stateHash)
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}
