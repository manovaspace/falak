package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ReportReader reads the posted journal, its balances and the report source flag
// for the reports module (ADR-088 milestone #460 slice 4). Reports reach the
// journal only through this reader; they never name the ledger tables.
type ReportReader struct {
	db *sql.DB
}

// NewReportReader returns the report reader on db.
func NewReportReader(db *sql.DB) *ReportReader {
	return &ReportReader{db: db}
}

// ReportSource returns the stored report source flag of the context organization.
// An organization without a row reads the entry-based path.
func (r *ReportReader) ReportSource(ctx context.Context) (string, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return "", ErrNoOrganization
	}
	tx, err := database.BeginTx(ctx, r.db, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	raw, err := sqlcgen.New(tx).GetLedgerReportSource(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return reports.ReportSourceEntries, nil
	}
	if err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return raw, nil
}

// JournalEntries returns every posted entry of the context organization in
// posting order, with its lines in line order.
func (r *ReportReader) JournalEntries(ctx context.Context) ([]reports.JournalEntry, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, ErrNoOrganization
	}
	tx, err := database.BeginTx(ctx, r.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := sqlcgen.New(tx).ListJournalLinesForReports(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	out := make([]reports.JournalEntry, 0)
	for _, row := range rows {
		if len(out) == 0 || out[len(out)-1].ID != row.EntryID {
			entry := reports.JournalEntry{
				ID:            row.EntryID,
				SourceType:    row.SourceType,
				SourceID:      row.SourceID,
				SourceVersion: int(row.SourceVersion),
				PostedAt:      row.PostedAt,
			}
			if row.ReversesEntryID.Valid {
				id := row.ReversesEntryID.UUID
				entry.ReversesEntryID = &id
			}
			out = append(out, entry)
		}
		last := &out[len(out)-1]
		last.Lines = append(last.Lines, reports.JournalLine{
			AccountCode:    row.AccountCode,
			Side:           row.Side,
			AmountMinor:    row.AmountMinor,
			SiteID:         optionalNullUUID(row.SiteID),
			PartyID:        optionalNullUUID(row.PartyID),
			PersonID:       optionalNullUUID(row.PersonID),
			MoneyAccountID: optionalNullUUID(row.MoneyAccountID),
		})
	}
	return out, nil
}

// BalancesByAccount sums the lines of each account posted at or before at.
func (r *ReportReader) BalancesByAccount(ctx context.Context, at *time.Time) ([]reports.LedgerBalance, error) {
	return r.balances(ctx, at, func(q *sqlcgen.Queries, orgID uuid.UUID, atArg sql.NullTime) ([]reports.LedgerBalance, error) {
		rows, err := q.LedgerBalancesByAccount(ctx, sqlcgen.LedgerBalancesByAccountParams{OrgID: orgID, At: atArg})
		if err != nil {
			return nil, err
		}
		out := make([]reports.LedgerBalance, len(rows))
		for i, row := range rows {
			out[i] = reports.LedgerBalance{AccountCode: row.AccountCode, DebitMinor: row.DebitMinor, CreditMinor: row.CreditMinor}
		}
		return out, nil
	})
}

// BalancesBySite sums the lines of each account per site.
func (r *ReportReader) BalancesBySite(ctx context.Context, at *time.Time) ([]reports.LedgerBalance, error) {
	return r.balances(ctx, at, func(q *sqlcgen.Queries, orgID uuid.UUID, atArg sql.NullTime) ([]reports.LedgerBalance, error) {
		rows, err := q.LedgerBalancesByAccountSite(ctx, sqlcgen.LedgerBalancesByAccountSiteParams{OrgID: orgID, At: atArg})
		if err != nil {
			return nil, err
		}
		out := make([]reports.LedgerBalance, len(rows))
		for i, row := range rows {
			out[i] = reports.LedgerBalance{AccountCode: row.AccountCode, Key: optionalNullUUID(row.KeyID), DebitMinor: row.DebitMinor, CreditMinor: row.CreditMinor}
		}
		return out, nil
	})
}

// BalancesByParty sums the lines of each account per party.
func (r *ReportReader) BalancesByParty(ctx context.Context, at *time.Time) ([]reports.LedgerBalance, error) {
	return r.balances(ctx, at, func(q *sqlcgen.Queries, orgID uuid.UUID, atArg sql.NullTime) ([]reports.LedgerBalance, error) {
		rows, err := q.LedgerBalancesByAccountParty(ctx, sqlcgen.LedgerBalancesByAccountPartyParams{OrgID: orgID, At: atArg})
		if err != nil {
			return nil, err
		}
		out := make([]reports.LedgerBalance, len(rows))
		for i, row := range rows {
			out[i] = reports.LedgerBalance{AccountCode: row.AccountCode, Key: optionalNullUUID(row.KeyID), DebitMinor: row.DebitMinor, CreditMinor: row.CreditMinor}
		}
		return out, nil
	})
}

// BalancesByMoneyAccount sums the money lines of each money account.
func (r *ReportReader) BalancesByMoneyAccount(ctx context.Context, at *time.Time) ([]reports.LedgerBalance, error) {
	return r.balances(ctx, at, func(q *sqlcgen.Queries, orgID uuid.UUID, atArg sql.NullTime) ([]reports.LedgerBalance, error) {
		rows, err := q.LedgerBalancesByMoneyAccount(ctx, sqlcgen.LedgerBalancesByMoneyAccountParams{OrgID: orgID, At: atArg})
		if err != nil {
			return nil, err
		}
		out := make([]reports.LedgerBalance, len(rows))
		for i, row := range rows {
			out[i] = reports.LedgerBalance{AccountCode: row.AccountCode, Key: optionalNullUUID(row.KeyID), DebitMinor: row.DebitMinor, CreditMinor: row.CreditMinor}
		}
		return out, nil
	})
}

func (r *ReportReader) balances(ctx context.Context, at *time.Time, read func(*sqlcgen.Queries, uuid.UUID, sql.NullTime) ([]reports.LedgerBalance, error)) ([]reports.LedgerBalance, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, ErrNoOrganization
	}
	tx, err := database.BeginTx(ctx, r.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	atArg := sql.NullTime{}
	if at != nil {
		atArg = sql.NullTime{Time: at.UTC(), Valid: true}
	}
	out, err := read(sqlcgen.New(tx), orgID, atArg)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func optionalNullUUID(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := id.UUID
	return &v
}
