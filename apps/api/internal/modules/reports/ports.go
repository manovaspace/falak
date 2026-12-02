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
