// Package store writes the journal of the ledger (ADR-088, manovaspace/falak#834).
// It takes a pure posting from the ledger package and writes the journal entry and
// its lines inside the caller's transaction. The package names only ledger tables;
// the expenses module builds the records and calls PostTx in its own transactions.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	// ErrNoOrganization is returned when the context carries no organization.
	ErrNoOrganization = errors.New("ledger store: organization required in context")
	// ErrSourceKey is returned when a record has no source type, source id or a
	// source version below 1. Every posting is keyed by its source.
	ErrSourceKey = errors.New("ledger store: record needs a source type, a source id and a source version of at least 1")
	// ErrOriginalNotPosted is returned when a reversal names an original whose
	// journal entry does not exist yet. The caller posts the original first, with
	// the business date it has.
	ErrOriginalNotPosted = errors.New("ledger store: reversal original is not posted")
	// ErrPeriodClosed is returned when a posting falls in a closed fiscal period
	// (ADR-088). Nothing is written. It is not a RefusedError: a user-facing write
	// fails with it rather than logging and going on, and a late correction posts
	// in the open period instead (see Record.CorrectsSource).
	ErrPeriodClosed = errors.New("ledger store: fiscal period is closed")
)

// RefusedError reports that the pure posting refused a record (an unknown account,
// a missing detail, a direction the nature does not have, and so on). Nothing was
// written. A refusal is not a database failure: a user-facing write logs it and
// goes on without the journal entry; the backfill lists it as a gap.
type RefusedError struct {
	Err error
}

func (e *RefusedError) Error() string { return e.Err.Error() }

func (e *RefusedError) Unwrap() error { return e.Err }

// Posted is the outcome of PostTx. Inserted is false when the record was already
// posted under the same source key: nothing was written.
type Posted struct {
	EntryID  uuid.UUID
	Inserted bool
}

// PostTx posts one record in the caller's transaction. The journal entry is keyed
// by the record's source (organization, source type, source id, source version).
// A second call with the same key writes nothing and returns the existing entry.
// The lines come from the pure posting function; an invalid or unbalanced record is
// an error and nothing is written. postedAt is the business date of the record.
//
// A reversal (record.Reverses set) must name an original that is already posted;
// its reverses_entry_id points at that entry. The reversal's own source key is
// used for the journal entry and is stripped before the pure posting runs, because
// the pure posting does not accept a source key on a reversal.
//
// A posting whose postedAt falls in a closed fiscal period of the organization is
// refused with ErrPeriodClosed before anything is written. The check runs after
// the idempotent lookup, so a record already posted is still returned, and after
// the pure posting, so a shape refusal stays a RefusedError.
//
// A record with CorrectsSource set is a late correction: its journal entry points
// at the original's entry through corrects_source_id.
func PostTx(ctx context.Context, tx *sql.Tx, r ledger.Record, postedAt time.Time) (Posted, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return Posted{}, ErrNoOrganization
	}
	if err := checkSourceKey(r); err != nil {
		return Posted{}, err
	}
	q := sqlcgen.New(tx)
	key := sqlcgen.FindJournalEntryBySourceParams{
		OrgID:         orgID,
		SourceType:    r.SourceType,
		SourceID:      r.SourceID,
		SourceVersion: int32(r.SourceVersion),
	}

	existing, err := q.FindJournalEntryBySource(ctx, key)
	if err == nil {
		return Posted{EntryID: existing, Inserted: false}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Posted{}, err
	}

	var reverses uuid.NullUUID
	if r.Reverses != nil {
		if err := checkSourceKey(*r.Reverses); err != nil {
			return Posted{}, fmt.Errorf("reversal original: %w", err)
		}
		originalID, err := q.FindJournalEntryBySource(ctx, sqlcgen.FindJournalEntryBySourceParams{
			OrgID:         orgID,
			SourceType:    r.Reverses.SourceType,
			SourceID:      r.Reverses.SourceID,
			SourceVersion: int32(r.Reverses.SourceVersion),
		})
		if errors.Is(err, sql.ErrNoRows) {
			return Posted{}, fmt.Errorf("%w: %s %s version %d", ErrOriginalNotPosted,
				r.Reverses.SourceType, r.Reverses.SourceID, r.Reverses.SourceVersion)
		}
		if err != nil {
			return Posted{}, err
		}
		reverses = uuid.NullUUID{UUID: originalID, Valid: true}
	}

	var corrects uuid.NullUUID
	if r.CorrectsSource != nil {
		if err := checkSourceKey(*r.CorrectsSource); err != nil {
			return Posted{}, fmt.Errorf("correction original: %w", err)
		}
		originalID, err := q.FindJournalEntryBySource(ctx, sqlcgen.FindJournalEntryBySourceParams{
			OrgID:         orgID,
			SourceType:    r.CorrectsSource.SourceType,
			SourceID:      r.CorrectsSource.SourceID,
			SourceVersion: int32(r.CorrectsSource.SourceVersion),
		})
		if errors.Is(err, sql.ErrNoRows) {
			return Posted{}, fmt.Errorf("%w: %s %s version %d", ErrOriginalNotPosted,
				r.CorrectsSource.SourceType, r.CorrectsSource.SourceID, r.CorrectsSource.SourceVersion)
		}
		if err != nil {
			return Posted{}, err
		}
		corrects = uuid.NullUUID{UUID: originalID, Valid: true}
	}

	// The pure posting sees the record without its source keys (see the doc).
	pure := r
	pure.SourceType = ""
	pure.SourceID = uuid.Nil
	pure.SourceVersion = 0
	pure.CorrectsSource = nil
	lines, err := ledger.Post(pure)
	if err != nil {
		return Posted{}, &RefusedError{Err: err}
	}

	closed, err := periodClosed(ctx, q, orgID, postedAt)
	if err != nil {
		return Posted{}, err
	}
	if closed {
		return Posted{}, ErrPeriodClosed
	}

	entryID := uuid.New()
	inserted, err := q.InsertJournalEntry(ctx, sqlcgen.InsertJournalEntryParams{
		ID:               entryID,
		OrgID:            orgID,
		SourceType:       r.SourceType,
		SourceID:         r.SourceID,
		SourceVersion:    int32(r.SourceVersion),
		ReversesEntryID:  reverses,
		PostedAt:         postedAt.UTC(),
		CorrectsSourceID: corrects,
	})
	if errors.Is(err, sql.ErrNoRows) {
		// Another writer posted the same key between the lookup and the insert.
		existing, findErr := q.FindJournalEntryBySource(ctx, key)
		if findErr != nil {
			return Posted{}, findErr
		}
		return Posted{EntryID: existing, Inserted: false}, nil
	}
	if err != nil {
		return Posted{}, err
	}

	for i, line := range lines {
		if err := q.InsertJournalLine(ctx, sqlcgen.InsertJournalLineParams{
			ID:             uuid.New(),
			OrgID:          orgID,
			EntryID:        inserted,
			LineNo:         int32(i + 1),
			AccountCode:    line.Account,
			Side:           string(line.Side),
			AmountMinor:    line.AmountMinor,
			SiteID:         nullUUID(line.SiteID),
			PartyID:        nullUUID(line.PartyID),
			PersonID:       nullUUID(line.PersonID),
			MoneyAccountID: nullUUID(line.MoneyAccountID),
		}); err != nil {
			return Posted{}, err
		}
	}
	return Posted{EntryID: inserted, Inserted: true}, nil
}

func checkSourceKey(r ledger.Record) error {
	if r.SourceType == "" || r.SourceID == uuid.Nil || r.SourceVersion < 1 {
		return ErrSourceKey
	}
	return nil
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}
