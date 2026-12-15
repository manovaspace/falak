package expenses

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// EntryListFilter is the typed entry list filter. Nil pointers and false flags
// leave a clause out. Scope carries the caller's site scope; the sort key and
// page window are set by the HTTP layer.
type EntryListFilter struct {
	Scope       SiteScopeFilter
	HidePayroll bool
	// Search is the LIKE-escaped search term; nil when the caller asked for no search.
	Search *string
	// HasReceipt, when set, keeps only entries with (true) or without (false) a receipt.
	HasReceipt *bool
	EntryType  *string
	Nature     *string
	// PaymentStatus and DerivedStatus each hold unpaid, partial, paid or overdue.
	PaymentStatus *string
	DerivedStatus *string
	// DefaultPosted keeps posted rows only; it is set when the caller gave no status.
	DefaultPosted bool
	// RecordStatus is posted or void when the caller asked for one of them.
	RecordStatus      *string
	CategoryID        *uuid.UUID
	MoneyAccountID    *uuid.UUID
	CounterpartyID    *uuid.UUID
	ProviderID        *uuid.UUID
	PersonPartyID     *uuid.UUID
	SiteID            *uuid.UUID
	SourceModule      *string
	PartyRoleIDs      []uuid.UUID
	PartyRoleResolved bool
	From              *time.Time
	To                *time.Time
	// Ranked puts the search relevance rank ahead of the sort key.
	Ranked   bool
	SortKey  string
	Offset   int
	PageSize int
}

// countParams maps the filter onto the entry count query.
func (f EntryListFilter) countParams(orgID uuid.UUID) sqlcgen.CountEntryListParams {
	restrict, allowedSitesCSV := siteScopeQueryArgs(f.Scope)
	// The own-records clause applies only to a scoped caller with an owner
	// subject and either all sites or some own sites, as applyEntryVisibilityScope did.
	ownActive := f.Scope.Restrict && f.Scope.OwnerSubject != "" && (f.Scope.OwnAllSites || len(f.Scope.OwnSiteIDs) > 0)
	ownSitesCSV := ""
	if ownActive && !f.Scope.OwnAllSites {
		ownSitesCSV = uuidCSV(mergeUUIDSlices(f.Scope.SiteIDs, f.Scope.OwnSiteIDs))
	}
	return sqlcgen.CountEntryListParams{
		OrgID:               orgID,
		ExcludePayroll:      f.HidePayroll,
		Search:              nullTextFromPtr(f.Search),
		HasReceipt:          nullBoolFromPtr(f.HasReceipt),
		EntryType:           nullTextFromPtr(f.EntryType),
		Nature:              nullTextFromPtr(f.Nature),
		PaymentStatus:       nullTextFromPtr(f.PaymentStatus),
		DerivedStatus:       nullTextFromPtr(f.DerivedStatus),
		DefaultPosted:       f.DefaultPosted,
		RecordStatus:        nullTextFromPtr(f.RecordStatus),
		CategoryID:          nullUUIDFromPtr(f.CategoryID),
		MoneyAccountID:      nullUUIDFromPtr(f.MoneyAccountID),
		CounterpartyPartyID: nullUUIDFromPtr(f.CounterpartyID),
		ProviderID:          nullUUIDFromPtr(f.ProviderID),
		PersonPartyID:       nullUUIDFromPtr(f.PersonPartyID),
		SiteID:              nullUUIDFromPtr(f.SiteID),
		SourceModule:        nullTextFromPtr(f.SourceModule),
		FilterPartyRole:     f.PartyRoleResolved,
		PartyRoleIdsCsv:     uuidCSV(f.PartyRoleIDs),
		PurchasedFrom:       nullTime(f.From),
		PurchasedBefore:     nullTime(f.To),
		RestrictSites:       restrict,
		SiteIdsCsv:          allowedSitesCSV,
		OwnSubject:          ownSubject(ownActive, f.Scope.OwnerSubject),
		OwnAllSites:         f.Scope.OwnAllSites,
		OwnSiteIdsCsv:       ownSitesCSV,
	}
}

// listParams maps the filter, sort key and page window onto the entry list query.
func (f EntryListFilter) listParams(orgID uuid.UUID) sqlcgen.ListEntryListParams {
	count := f.countParams(orgID)
	return sqlcgen.ListEntryListParams{
		OrgID:               count.OrgID,
		ExcludePayroll:      count.ExcludePayroll,
		Search:              count.Search,
		HasReceipt:          count.HasReceipt,
		EntryType:           count.EntryType,
		Nature:              count.Nature,
		PaymentStatus:       count.PaymentStatus,
		DerivedStatus:       count.DerivedStatus,
		DefaultPosted:       count.DefaultPosted,
		RecordStatus:        count.RecordStatus,
		CategoryID:          count.CategoryID,
		MoneyAccountID:      count.MoneyAccountID,
		CounterpartyPartyID: count.CounterpartyPartyID,
		ProviderID:          count.ProviderID,
		PersonPartyID:       count.PersonPartyID,
		SiteID:              count.SiteID,
		SourceModule:        count.SourceModule,
		FilterPartyRole:     count.FilterPartyRole,
		PartyRoleIdsCsv:     count.PartyRoleIdsCsv,
		PurchasedFrom:       count.PurchasedFrom,
		PurchasedBefore:     count.PurchasedBefore,
		RestrictSites:       count.RestrictSites,
		SiteIdsCsv:          count.SiteIdsCsv,
		OwnSubject:          count.OwnSubject,
		OwnAllSites:         count.OwnAllSites,
		OwnSiteIdsCsv:       count.OwnSiteIdsCsv,
		Ranked:              f.Ranked,
		SortKey:             f.SortKey,
		PageOffset:          int64(f.Offset),
		PageSize:            int64(f.PageSize),
	}
}

func ownSubject(active bool, subject string) sql.NullString {
	if !active {
		return sql.NullString{}
	}
	return sql.NullString{String: subject, Valid: true}
}

func nullBoolFromPtr(value *bool) sql.NullBool {
	if value == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *value, Valid: true}
}

// uuidCSV joins ids as the comma separated text the SQL side splits back into an array.
func uuidCSV(ids []uuid.UUID) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.String())
	}
	return strings.Join(parts, ",")
}

// entryFromListRow maps one list row onto the entry read model. It mirrors
// entryFromGetRow, so a row reads the same whether it came from the list or
// from a single entry.
func entryFromListRow(row sqlcgen.ListEntryListRow) (Entry, error) {
	extras, err := decodeExpenseExtras(row.Extras)
	if err != nil {
		return Entry{}, err
	}
	item := Entry{
		ID:                         row.ID.String(),
		Type:                       row.Type,
		AdjustmentDirection:        nullStrPtr(row.AdjustmentDirection),
		Title:                      nullStrPtr(row.Title),
		CategoryID:                 uuidStringPtr(row.CategoryID),
		CategoryNameFA:             nullStrPtr(row.NameFa),
		CategoryNameEN:             nullStrPtr(row.NameEn),
		CurrencyCode:               row.CurrencyCode,
		DenominationCode:           row.DenominationCode,
		EnteredAmount:              row.EnteredAmount.String,
		AmountMinorUnits:           row.AmountMinorUnits.String,
		Quantity:                   nullStrPtr(row.Quantity),
		QuantityUnit:               nullStrPtr(row.QuantityUnit),
		Notes:                      nullStrPtr(row.Notes),
		ReferenceNo:                nullStrPtr(row.ReferenceNo),
		OccurredAt:                 row.PurchaseAt.Time,
		PeriodFrom:                 dateStringPtr(row.PeriodFrom),
		PeriodTo:                   dateStringPtr(row.PeriodTo),
		DueOn:                      dateStringPtr(row.DueOn),
		AmountPaidUnits:            row.AmountPaidMinorUnits,
		Extras:                     extras,
		AccountID:                  uuidStringPtr(row.AccountID),
		AccountName:                moneyAccountLabel(row.AccountLabel, row.AccountHolderName, row.AccountBankName),
		ToMoneyAccountID:           uuidStringPtr(row.ToMoneyAccountID),
		ToMoneyAccountName:         moneyAccountLabel(row.ToAccountLabel, row.ToAccountHolderName, row.ToAccountBankName),
		ProviderID:                 uuidStringPtr(row.ProviderID),
		ProviderName:               nullStrPtr(row.ProviderName),
		CounterpartyPartyID:        uuidStringPtr(row.CounterpartyPartyID),
		PersonPartyID:              uuidStringPtr(row.PersonPartyID),
		Version:                    int(row.Version),
		RecordStatus:               row.RecordStatus,
		SiteID:                     uuidStringPtr(row.SiteID),
		SourceModule:               nullStrPtr(row.SourceModule),
		SourceType:                 nullStrPtr(row.SourceType),
		SourceID:                   uuidStringPtr(row.SourceID),
		UploaderSubject:            row.UploaderSubject,
		OriginalFilename:           nullStrPtr(row.FirstFilename),
		MediaType:                  nullStrPtr(row.FirstMediaType),
		CreatedAt:                  row.CreatedAt,
		VoidedBySubject:            nullStrPtr(row.VoidedBySubject),
		VoidReason:                 nullStrPtr(row.VoidReason),
		AttachmentCount:            int(row.AttachmentCount),
		HasReceipt:                 row.HasReceipt,
		PayableReductionMinorUnits: strconv.FormatInt(row.PayableReductionMinorUnits, 10),
		fromAccountSiteID:          uuidStringPtr(row.FromAccountSiteID),
		toAccountSiteID:            uuidStringPtr(row.ToAccountSiteID),
	}
	if row.SourceVersion.Valid {
		v := strconv.Itoa(int(row.SourceVersion.Int32))
		item.SourceVersion = &v
	}
	if row.FirstSizeBytes.Valid {
		size := row.FirstSizeBytes.Int64
		item.FileSize = &size
	}
	if row.VoidedAt.Valid {
		voidedAt := row.VoidedAt.Time.UTC()
		item.VoidedAt = &voidedAt
	}
	if row.Nature.Valid {
		nature := CategoryNature(row.Nature.String)
		item.Nature = &nature
	}
	return item, nil
}
