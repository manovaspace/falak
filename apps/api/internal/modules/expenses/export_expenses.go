package expenses

import (
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// ExpenseExportQuery is the filter the CSV export applies. The HTTP layer
// validates every value and builds the same filter the expense list uses, so
// the export rows match the list rows for the same query string.
type ExpenseExportQuery struct {
	// Search is the LIKE-escaped search term; nil applies no search.
	Search       *string
	LedgerStatus *string
	Overdue      bool
	CategoryID   *uuid.UUID
	AccountID    *uuid.UUID
	ProviderID   *uuid.UUID
	SiteID       *uuid.UUID
	PurchaseFrom *time.Time
	PurchaseTo   *time.Time
	// HidePayroll keeps payroll rows out for a reader without payroll read.
	HidePayroll bool
	// Scope is the caller's site visibility, already intersected with the export permission.
	Scope SiteScopeFilter
}

// params maps the filter onto the sqlc export query. The keyset cursor and
// batch size are filled in by the stream.
func (q ExpenseExportQuery) params(orgID uuid.UUID) sqlcgen.ListExpensesForExportParams {
	return sqlcgen.ListExpensesForExportParams{
		OrgID:         orgID,
		Search:        optionalTextArg(q.Search),
		LedgerStatus:  optionalTextArg(q.LedgerStatus),
		Overdue:       q.Overdue,
		CategoryID:    nullUUIDFromPtr(q.CategoryID),
		AccountID:     nullUUIDFromPtr(q.AccountID),
		ProviderID:    nullUUIDFromPtr(q.ProviderID),
		SiteID:        nullUUIDFromPtr(q.SiteID),
		PurchaseFrom:  nullTime(q.PurchaseFrom),
		PurchaseTo:    nullTime(q.PurchaseTo),
		HidePayroll:   q.HidePayroll,
		RestrictSites: q.Scope.Restrict,
		SiteIdsCsv:    uuidsCSV(q.Scope.SiteIDs),
		OwnerSubject:  optionalTextArg(nonEmptyPtr(q.Scope.OwnerSubject)),
		OwnAllSites:   q.Scope.OwnAllSites,
		OwnSiteIdsCsv: uuidsCSV(q.Scope.OwnSiteIDs),
		BatchSize:     int64(expenseExportBatchSize),
	}
}

// nonEmptyPtr returns nil for an empty string so the optional filter binds NULL.
func nonEmptyPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
