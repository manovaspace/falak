package reports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
)

// Report sources (the tenant flag reports.source, ADR-088 milestone #460 slice 4).
// The entry-based path is the default. The ledger path reads the same report
// shapes from the posted journal: amounts, natures, sites, sides, money-account
// balances and the reversal pairing come from journal lines; category, recorder,
// person name, site allocations and valuation snapshots come from the entries port.
const (
	ReportSourceEntries = "entries"
	ReportSourceLedger  = "ledger"
)

// ErrJournalInconsistent reports a journal the ledger path cannot read: a
// reversal naming a missing entry, a transfer whose two sides differ, or an
// entry with two nature lines.
var ErrJournalInconsistent = errors.New("reports: ledger journal is inconsistent")

// JournalSideDebit and JournalSideCredit are the values of JournalLine.Side.
const (
	JournalSideDebit  = "debit"
	JournalSideCredit = "credit"
)

// JournalLine is one line of a posted journal entry (ledger.journal_lines).
type JournalLine struct {
	AccountCode    string
	Side           string
	AmountMinor    int64
	SiteID         *uuid.UUID
	PartyID        *uuid.UUID
	PersonID       *uuid.UUID
	MoneyAccountID *uuid.UUID
}

// JournalEntry is one posted journal entry with its lines. A reversal names the
// entry it reverses; the reports pair the two and drop both.
type JournalEntry struct {
	ID              uuid.UUID
	SourceType      string
	SourceID        uuid.UUID
	SourceVersion   int
	ReversesEntryID *uuid.UUID
	PostedAt        time.Time
	Lines           []JournalLine
}

// LedgerBalance is the debit and credit sum of the lines of one account, grouped
// by Key (the site, party or money account; nil when grouped by account only).
type LedgerBalance struct {
	AccountCode string
	Key         *uuid.UUID
	DebitMinor  int64
	CreditMinor int64
}

// NetMinor is debit minus credit: positive for a debit balance, negative for a
// credit balance. Money accounts read as in minus out.
func (b LedgerBalance) NetMinor() int64 {
	return b.DebitMinor - b.CreditMinor
}

// reportNatures is the closed nature set (ADR-079) in the order of the chart.
var reportNatures = []string{
	NatureSales,
	NatureOtherIncome,
	NatureCostOfSales,
	NatureStaff,
	NatureOperating,
	NatureTax,
	NatureAssets,
	NatureOwner,
	NatureFinancing,
	NatureHeldForOthers,
}

// natureByAccount maps each nature account of the chart to its nature.
var natureByAccount = buildNatureByAccount()

func buildNatureByAccount() map[string]string {
	out := make(map[string]string, len(reportNatures))
	for _, nature := range reportNatures {
		if code, ok := ledger.NatureAccount(ledger.Nature(nature)); ok {
			out[code] = nature
		}
	}
	return out
}

// EntriesFromJournal turns the posted journal into the entry read model that
// ComputeProfitAndLoss and ComputeTotals consume.
//
// A reversal and the entry it reverses are both dropped: together they are zero,
// and so is a superseded version with its reversal or a voided entry, which the
// entries path never lists. Entries without a nature account and without a
// transfer shape (payments, openings, adjustments) are not part of the P&L or the
// totals and are skipped. Every other entry becomes one EntryRecord: an entry is
// "in" when its nature line is a credit and "out" when it is a debit, and a
// transfer is a pair of money lines with no nature line.
//
// meta supplies what the journal does not carry (category, recorder, person name,
// site allocations, valuation snapshots, and a transfer's money-account sites),
// keyed by the entry id. An entry without metadata is kept with those fields empty.
func EntriesFromJournal(journal []JournalEntry, meta map[uuid.UUID]EntryRecord) ([]EntryRecord, error) {
	present := make(map[uuid.UUID]bool, len(journal))
	for _, e := range journal {
		present[e.ID] = true
	}
	netted := make(map[uuid.UUID]bool)
	for _, e := range journal {
		if e.ReversesEntryID == nil {
			continue
		}
		if !present[*e.ReversesEntryID] {
			return nil, fmt.Errorf("%w: reversal %s names missing entry %s", ErrJournalInconsistent, e.ID, *e.ReversesEntryID)
		}
		netted[e.ID] = true
		netted[*e.ReversesEntryID] = true
	}

	out := make([]EntryRecord, 0, len(journal))
	for _, e := range journal {
		if netted[e.ID] {
			continue
		}
		rec, ok, err := entryFromJournal(e, meta)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, rec)
		}
	}
	return out, nil
}

func entryFromJournal(e JournalEntry, meta map[uuid.UUID]EntryRecord) (EntryRecord, bool, error) {
	var (
		natureLine *JournalLine
		nature     string
		moneyLines []*JournalLine
	)
	for i := range e.Lines {
		line := &e.Lines[i]
		if line.MoneyAccountID != nil {
			moneyLines = append(moneyLines, line)
		}
		if n, ok := natureByAccount[line.AccountCode]; ok {
			if natureLine != nil {
				return EntryRecord{}, false, fmt.Errorf("%w: entry %s has two nature lines", ErrJournalInconsistent, e.ID)
			}
			natureLine = line
			nature = n
		}
	}

	var rec EntryRecord
	switch {
	case natureLine != nil:
		typ, err := sideEntryType(natureLine.Side)
		if err != nil {
			return EntryRecord{}, false, fmt.Errorf("entry %s: %w", e.ID, err)
		}
		natureValue := nature
		amount := natureLine.AmountMinor
		// A bill journals its payable: the billed total less the received shortfall
		// (manovaspace/falak#693, D14). The reports keep the billed total the entries path
		// reads (#674: the bill total stays as billed), so a bill takes its amount from the
		// entry read model when that carries it. A bill has no money line.
		if m, ok := meta[e.SourceID]; ok && len(moneyLines) == 0 {
			amount = m.AmountMinorUnits
		}
		rec = EntryRecord{
			ID:               e.SourceID,
			Type:             typ,
			Nature:           &natureValue,
			AmountMinorUnits: amount,
			OccurredAt:       e.PostedAt,
			SiteID:           natureLine.SiteID,
			PersonPartyID:    natureLine.PersonID,
		}
	case len(moneyLines) == 2:
		credit, debit := moneyLines[0], moneyLines[1]
		if credit.Side == JournalSideDebit {
			credit, debit = debit, credit
		}
		if credit.Side != JournalSideCredit || debit.Side != JournalSideDebit || credit.AmountMinor != debit.AmountMinor {
			return EntryRecord{}, false, fmt.Errorf("%w: transfer %s sides or amounts differ", ErrJournalInconsistent, e.ID)
		}
		rec = EntryRecord{
			ID:                e.SourceID,
			Type:              EntryTypeTransfer,
			AmountMinorUnits:  debit.AmountMinor,
			OccurredAt:        e.PostedAt,
			FromAccountSiteID: credit.SiteID,
			ToAccountSiteID:   debit.SiteID,
		}
	default:
		return EntryRecord{}, false, nil
	}

	if m, ok := meta[e.SourceID]; ok {
		rec.CategoryID = m.CategoryID
		rec.CategorySlug = m.CategorySlug
		rec.CategoryNameFA = m.CategoryNameFA
		rec.CategoryNameEN = m.CategoryNameEN
		rec.StandardCode = m.StandardCode
		if rec.PersonPartyID == nil {
			rec.PersonPartyID = m.PersonPartyID
		}
		rec.Allocations = m.Allocations
		rec.Valuations = m.Valuations
		rec.PersonName = m.PersonName
		rec.CounterpartyPartyID = m.CounterpartyPartyID
		rec.CounterpartyName = m.CounterpartyName
		rec.ProviderID = m.ProviderID
		rec.PartyRoles = m.PartyRoles
		rec.PaymentStatus = m.PaymentStatus
		rec.SourceModule = m.SourceModule
		rec.Extras = m.Extras
		rec.RecordedBySubject = m.RecordedBySubject
		rec.RecordedByName = m.RecordedByName
		if rec.Type == EntryTypeTransfer {
			rec.FromAccountSiteID = m.FromAccountSiteID
			rec.ToAccountSiteID = m.ToAccountSiteID
		}
	}
	return rec, true, nil
}

func sideEntryType(side string) (string, error) {
	switch side {
	case JournalSideCredit:
		return EntryTypeIn, nil
	case JournalSideDebit:
		return EntryTypeOut, nil
	default:
		return "", fmt.Errorf("%w: unknown side %q", ErrJournalInconsistent, side)
	}
}

// WithJournalBalances sets the balance of each money account from the journal:
// the net of its money lines (debit minus credit). A money account with no
// journal line reads zero. The labels, kinds, sites and reconciliation fields
// stay as the entries port returned them.
func WithJournalBalances(accounts []MoneyAccountBalance, balances []LedgerBalance) []MoneyAccountBalance {
	net := make(map[uuid.UUID]int64, len(balances))
	for _, b := range balances {
		if b.Key == nil {
			continue
		}
		net[*b.Key] += b.NetMinor()
	}
	out := make([]MoneyAccountBalance, len(accounts))
	copy(out, accounts)
	for i := range out {
		out[i].BalanceMinorUnits = net[out[i].AccountID]
	}
	return out
}

// ReportSource normalizes a stored flag value. Anything other than "ledger",
// including an empty value, reads as the entry-based path.
func ReportSource(raw string) string {
	if strings.TrimSpace(raw) == ReportSourceLedger {
		return ReportSourceLedger
	}
	return ReportSourceEntries
}

// AccountBalances is the read-only balance of every account in the journal.
func AccountBalances(ctx context.Context, r LedgerReader, at *time.Time) ([]LedgerBalance, error) {
	return r.BalancesByAccount(ctx, at)
}

// SiteBalances is the read-only balance of every account per site.
func SiteBalances(ctx context.Context, r LedgerReader, at *time.Time) ([]LedgerBalance, error) {
	return r.BalancesBySite(ctx, at)
}

// PartyBalances is the read-only balance of every account per party.
func PartyBalances(ctx context.Context, r LedgerReader, at *time.Time) ([]LedgerBalance, error) {
	return r.BalancesByParty(ctx, at)
}
