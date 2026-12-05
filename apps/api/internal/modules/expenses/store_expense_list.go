package expenses

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// expenseDefaultSort is the order a list without a sort key takes.
const expenseDefaultSort = "newest"

// countParams maps the filter onto the count query. The list query takes the
// same filter values, so listParams copies these fields across.
func (f ExpenseListFilter) countParams(orgID uuid.UUID) sqlcgen.CountExpenseListParams {
	restrict, allowedSitesCSV := siteScopeQueryArgs(f.Scope)
	_, ownSitesCSV := siteScopeQueryArgs(SiteScopeFilter{Restrict: true, SiteIDs: f.Scope.OwnSiteIDs})
	// The own-records predicate applies only to a scoped caller with an owner
	// subject and either all sites or some own sites, as applyExpenseSiteScope did.
	ownActive := f.Scope.Restrict && f.Scope.OwnerSubject != "" && (f.Scope.OwnAllSites || len(f.Scope.OwnSiteIDs) > 0)
	return sqlcgen.CountExpenseListParams{
		OrgID:           orgID,
		Search:          nullTextFromPtr(f.Search),
		Status:          nullTextFromPtr(f.Status),
		CategoryID:      nullUUIDFromPtr(f.CategoryID),
		AccountID:       nullUUIDFromPtr(f.AccountID),
		ProviderID:      nullUUIDFromPtr(f.ProviderID),
		SiteID:          nullUUIDFromPtr(f.SiteID),
		PurchaseFrom:    nullTime(f.From),
		PurchaseTo:      nullTime(f.To),
		HidePayroll:     f.HidePayroll,
		RestrictSites:   restrict,
		AllowedSitesCsv: allowedSitesCSV,
		OwnActive:       ownActive,
		OwnSubject:      f.Scope.OwnerSubject,
		OwnAllSites:     f.Scope.OwnAllSites,
		OwnSitesCsv:     ownSitesCSV,
	}
}

// listParams maps the filter, sort key and page window onto the list query.
func (f ExpenseListFilter) listParams(orgID uuid.UUID, sortKey string, pageSize, offset int) sqlcgen.ListExpenseListParams {
	count := f.countParams(orgID)
	return sqlcgen.ListExpenseListParams{
		OrgID:           count.OrgID,
		Search:          count.Search,
		Status:          count.Status,
		CategoryID:      count.CategoryID,
		AccountID:       count.AccountID,
		ProviderID:      count.ProviderID,
		SiteID:          count.SiteID,
		PurchaseFrom:    count.PurchaseFrom,
		PurchaseTo:      count.PurchaseTo,
		HidePayroll:     count.HidePayroll,
		RestrictSites:   count.RestrictSites,
		AllowedSitesCsv: count.AllowedSitesCsv,
		OwnActive:       count.OwnActive,
		OwnSubject:      count.OwnSubject,
		OwnAllSites:     count.OwnAllSites,
		OwnSitesCsv:     count.OwnSitesCsv,
		SortKey:         sortKey,
		PageOffset:      int32(offset),
		PageSize:        int32(pageSize),
	}
}

// nullTextFromPtr maps an optional text filter to its nullable SQL value.
func nullTextFromPtr(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

// expenseFromListRow maps one list row onto the read model. Each nullable
// column keeps the NULL handling the list has always given it: a NULL title,
// notes or void reason stays nil, and an empty account name or due date is
// absent.
func expenseFromListRow(row sqlcgen.ListExpenseListRow) (Expense, error) {
	extras, err := decodeExpenseExtras(row.Extras)
	if err != nil {
		return Expense{}, err
	}
	item := Expense{
		ID:                         row.ID.String(),
		Title:                      optionalStringPointer(row.Title),
		CategoryID:                 row.CategoryID.UUID.String(),
		CategoryNameFA:             row.NameFa,
		CategoryNameEN:             row.NameEn,
		CurrencyCode:               row.CurrencyCode,
		CurrencyLabel:              "Rial",
		Denomination:               row.DenominationCode,
		EnteredAmount:              row.EnteredAmount,
		AmountMinorUnits:           row.AmountMinorUnits,
		DueOn:                      optionalNonEmptyString(row.DueOn),
		AccountID:                  optionalUUIDPointer(row.AccountID),
		AccountName:                optionalNonEmptyString(row.AccountName),
		ProviderID:                 optionalUUIDPointer(row.ProviderID),
		ProviderName:               optionalStringPointer(row.ProviderName),
		SiteID:                     optionalUUIDPointer(row.SiteID),
		PaidMinorUnits:             row.PaidMinorUnits,
		PayableReductionMinorUnits: row.PayableReductionMinorUnits,
		Quantity:                   optionalNonEmptyString(row.Quantity),
		QuantityUnit:               optionalStringPointer(row.QuantityUnit),
		Notes:                      optionalStringPointer(row.Notes),
		Extras:                     extras,
		UploaderSubject:            row.UploaderSubject,
		OriginalFilename:           optionalStringPointer(row.FirstFilename),
		MediaType:                  optionalStringPointer(row.FirstMediaType),
		FileSize:                   optionalInt64Pointer(row.FirstSizeBytes),
		AttachmentCount:            int(row.AttachmentCount),
		HasReceipt:                 row.HasReceipt,
		CreatedAt:                  row.CreatedAt.UTC(),
		Version:                    int(row.Version),
		RecordStatus:               row.RecordStatus,
		VoidedBySubject:            optionalStringPointer(row.VoidedBySubject),
		VoidReason:                 optionalStringPointer(row.VoidReason),
		sourceModule:               row.SourceModule,
	}
	if row.PurchaseAt.Valid {
		item.PurchaseAt = row.PurchaseAt.Time.UTC()
	}
	if row.VoidedAt.Valid {
		voidedAt := row.VoidedAt.Time.UTC()
		item.VoidedAt = &voidedAt
	}
	return item, nil
}
