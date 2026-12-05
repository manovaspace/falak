package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// FinanceEntryFilter narrows entries fetched through FinanceReader.
type FinanceEntryFilter struct {
	From *time.Time
	To   *time.Time
}

// FinanceReader provides cross-module read access to finance entries, money
// account balances, and configured valuation units without querying expenses
// tables directly (ADR-052).
type FinanceReader interface {
	ListReportEntries(ctx context.Context, filter FinanceEntryFilter) ([]EntryRecord, error)
	ListMoneyAccountBalances(ctx context.Context, at *time.Time) ([]MoneyAccountBalance, error)
	ListValuationUnits(ctx context.Context) ([]ValuationUnit, error)
}

// SalesDayCloseFilter narrows day-close summary queries through SalesReader.
type SalesDayCloseFilter struct {
	From      *time.Time
	To        *time.Time
	SiteID    *uuid.UUID
	SiteScope SiteScopeFilter
}

// SalesReader provides optional cross-module read access to sales day closes
// and channels without querying sales tables directly (ADR-052).
type SalesReader interface {
	SummarizeDayCloses(ctx context.Context, filter SalesDayCloseFilter) (*SalesDayCloseSummary, error)
}

// StructureReader resolves site labels without querying structure tables
// directly (ADR-052).
type StructureReader interface {
	ListSites(ctx context.Context) ([]SiteInfo, error)
}

// LedgerReader reads the posted journal (ledger.journal_entries and
// ledger.journal_lines) and the report source flag through the ledger module
// (ADR-052). The reports never name the ledger tables.
type LedgerReader interface {
	// ReportSource returns the stored flag value (ReportSource normalizes it).
	ReportSource(ctx context.Context) (string, error)
	// JournalEntries returns every posted entry of the organization in posting order.
	JournalEntries(ctx context.Context) ([]JournalEntry, error)
	// BalancesByAccount, BalancesBySite, BalancesByParty and BalancesByMoneyAccount
	// sum the lines posted at or before at (all lines when at is nil).
	BalancesByAccount(ctx context.Context, at *time.Time) ([]LedgerBalance, error)
	BalancesBySite(ctx context.Context, at *time.Time) ([]LedgerBalance, error)
	BalancesByParty(ctx context.Context, at *time.Time) ([]LedgerBalance, error)
	BalancesByMoneyAccount(ctx context.Context, at *time.Time) ([]LedgerBalance, error)
}
