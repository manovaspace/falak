package reports

import (
	"time"

	"github.com/google/uuid"
)

// Closed entry types and category natures mirrored at the reports boundary.
const (
	EntryTypeIn       = "in"
	EntryTypeOut      = "out"
	EntryTypeTransfer = "transfer"
	EntryTypeReversal = "reversal"

	NatureSales         = "sales"
	NatureCostOfSales   = "cost_of_sales"
	NatureStaff         = "staff"
	NatureOperating     = "operating"
	NatureOtherIncome   = "other_income"
	NatureTax           = "tax"
	NatureAssets        = "assets"
	NatureOwner         = "owner"
	NatureFinancing     = "financing"
	NatureHeldForOthers = "held_for_others"

	UnitIRR   = "IRR"
	UnitTOMAN = "TOMAN"

	GroupBySite          = "site"
	GroupByCategory      = "category"
	GroupByRecorder      = "recorder"
	GroupByNature        = "nature"
	GroupByParty         = "party"
	GroupByMonth         = "month"
	GroupByPaymentStatus = "payment_status"
)

// ProfitAndLossSection identifies the fixed section of the P&L report (Money doc §3).
type ProfitAndLossSection string

const (
	SectionSales         ProfitAndLossSection = "sales"
	SectionSalesRefunds  ProfitAndLossSection = "sales_refunds"
	SectionCostOfSales   ProfitAndLossSection = "cost_of_sales"
	SectionStaff         ProfitAndLossSection = "staff"
	SectionOperating     ProfitAndLossSection = "operating"
	SectionOtherIncome   ProfitAndLossSection = "other_income"
	SectionTax           ProfitAndLossSection = "tax"
	SectionOutsideProfit ProfitAndLossSection = "outside_profit"
)

// NatureSectionMapping describes how one entry (type + nature) maps into the fixed P&L report.
type NatureSectionMapping struct {
	Section       ProfitAndLossSection
	AffectsProfit bool
	// SignInSection is +1 or -1 relative to the section's positive total.
	// For outside-profit sections, +1 represents inflow ("in") and -1 outflow ("out").
	SignInSection int
	// ProfitSign is +1 if it increases net profit, -1 if it decreases net profit, 0 if outside profit.
	ProfitSign int
}

// EntryValuation is one stored reference-unit valuation snapshot for a finance entry.
type EntryValuation struct {
	UnitCode         string
	EquivalentAmount *string
	IsStale          bool
	Missing          bool
}

// EntryAllocation is a basis-point site split on a finance entry.
type EntryAllocation struct {
	SiteID      uuid.UUID
	BasisPoints int
}

// EntryRecord is the narrow posted-entry read model supplied by FinanceReader.
type EntryRecord struct {
	ID                  uuid.UUID
	Type                string
	ReversesEntryType   *string
	CategoryID          *uuid.UUID
	CategorySlug        string
	CategoryNameFA      string
	CategoryNameEN      string
	StandardCode        string
	Nature              *string
	AmountMinorUnits    int64
	OccurredAt          time.Time
	SiteID              *uuid.UUID
	FromAccountSiteID   *uuid.UUID
	ToAccountSiteID     *uuid.UUID
	Allocations         []EntryAllocation
	PersonPartyID       *uuid.UUID
	PersonName          string
	CounterpartyPartyID *uuid.UUID
	CounterpartyName    string
	ProviderID          *uuid.UUID
	PartyRoles          []string
	PaymentStatus       string
	SourceModule        *string
	Extras              map[string]any
	RecordedBySubject   string
	RecordedByName      string
	Valuations          []EntryValuation
}

// MoneyAccountBalance is the narrow money-account + balance read model supplied by FinanceReader.
type MoneyAccountBalance struct {
	AccountID               uuid.UUID  `json:"account_id"`
	Kind                    string     `json:"kind"`
	Label                   string     `json:"label"`
	SiteID                  *uuid.UUID `json:"site_id,omitempty"`
	Currency                string     `json:"currency"`
	IsTipBox                bool       `json:"is_tip_box"`
	IsActive                bool       `json:"is_active"`
	BalanceMinorUnits       int64      `json:"balance_minor_units"`
	LastReconciledAt        *time.Time `json:"last_reconciled_at,omitempty"`
	LastReconciledDiffMinor *int64     `json:"last_reconciled_diff_minor,omitempty"`
}

// ValuationUnit describes a configured reference unit.
type ValuationUnit struct {
	Code     string
	Name     string
	Kind     string
	Decimals int
}

// SiteInfo describes an organization site from structure.
type SiteInfo struct {
	ID     uuid.UUID
	Name   string
	Active bool
}

// DayCloseChannelTotal summarizes closed day-close revenue per sales channel.
type DayCloseChannelTotal struct {
	ChannelID   *string `json:"channel_id,omitempty"`
	ChannelName string  `json:"channel_name"`
	ChannelKind string  `json:"channel_kind"`
	AmountMinor int64   `json:"amount_minor"`
	OrderCount  int64   `json:"order_count"`
}

// SalesDayCloseSummary provides optional sales-module day-close metadata for P&L.
type SalesDayCloseSummary struct {
	ClosedCount    int                    `json:"closed_count"`
	OpenCount      int                    `json:"open_count"`
	OpenTotalMinor string                 `json:"open_total_minor"`
	ByChannel      []DayCloseChannelTotal `json:"by_channel"`
}

// SiteScopeFilter restricts report computations to the caller's permitted sites.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// ReportFilter carries common time, site, unit, and permission controls.
type ReportFilter struct {
	From           *time.Time
	To             *time.Time
	At             *time.Time
	SiteID         *uuid.UUID
	Unit           string
	EntryType      string
	Nature         string
	CategoryID     *uuid.UUID
	PartyRole      string
	SortBy         string
	Limit          int
	SiteScope      SiteScopeFilter
	CanReadPayroll bool
}

// ProfitAndLossReport is the JSON response for GET /api/v1/reports/profit-and-loss.
type ProfitAndLossReport struct {
	Unit              string                 `json:"unit"`
	Decimals          int                    `json:"decimals"`
	From              *string                `json:"from,omitempty"`
	To                *string                `json:"to,omitempty"`
	SiteID            *string                `json:"site_id,omitempty"`
	Sales             PLSalesSection         `json:"sales"`
	CostOfSales       PLSection              `json:"cost_of_sales"`
	GrossProfit       string                 `json:"gross_profit"`
	FoodCostPercent   *string                `json:"food_cost_percent"`
	Staff             PLStaffSection         `json:"staff"`
	Operating         PLSection              `json:"operating"`
	OperatingProfit   string                 `json:"operating_profit"`
	LaborCostPercent  *string                `json:"labor_cost_percent"`
	OtherIncome       PLSection              `json:"other_income"`
	Tax               PLSection              `json:"tax"`
	NetProfit         string                 `json:"net_profit"`
	OutsideProfit     PLOutsideProfitSection `json:"outside_profit"`
	ValuationWarnings ValuationWarnings      `json:"valuation_warnings"`
	SalesSummary      *SalesDayCloseSummary  `json:"sales_summary,omitempty"`
}

// PLSalesSection holds gross sales, sales refunds, and net sales.
type PLSalesSection struct {
	Gross        string          `json:"gross"`
	Refunds      string          `json:"refunds"`
	Net          string          `json:"net"`
	EntryCount   int             `json:"entry_count"`
	StaleCount   int             `json:"stale_count"`
	MissingCount int             `json:"missing_count"`
	Rows         []PLCategoryRow `json:"rows"`
	RefundRows   []PLCategoryRow `json:"refund_rows,omitempty"`
}

// PLSection holds one P&L section total and its tenant category rows.
type PLSection struct {
	Total        string          `json:"total"`
	EntryCount   int             `json:"entry_count"`
	StaleCount   int             `json:"stale_count"`
	MissingCount int             `json:"missing_count"`
	Rows         []PLCategoryRow `json:"rows"`
}

// PLStaffSection holds staff labor costs and optional unmasked per-person rows.
type PLStaffSection struct {
	Total         string          `json:"total"`
	EntryCount    int             `json:"entry_count"`
	StaleCount    int             `json:"stale_count"`
	MissingCount  int             `json:"missing_count"`
	PayrollMasked bool            `json:"payroll_masked"`
	MaskedCount   int             `json:"masked_count"`
	Rows          []PLCategoryRow `json:"rows"`
	ByPerson      []PLPersonRow   `json:"by_person,omitempty"`
}

// PLCategoryRow is one tenant category row inside a P&L section.
type PLCategoryRow struct {
	CategoryID     string `json:"category_id"`
	CategorySlug   string `json:"category_slug"`
	CategoryNameFA string `json:"category_name_fa"`
	CategoryNameEN string `json:"category_name_en"`
	Amount         string `json:"amount"`
	EntryCount     int    `json:"entry_count"`
	Masked         bool   `json:"masked,omitempty"`
	MaskedCount    int    `json:"masked_count,omitempty"`
	StaleCount     int    `json:"stale_count"`
	MissingCount   int    `json:"missing_count"`
}

// PLPersonRow is one per-person breakdown row inside Staff (only when caller holds people.payroll.read).
type PLPersonRow struct {
	PersonPartyID string `json:"person_party_id"`
	PersonName    string `json:"person_name"`
	Amount        string `json:"amount"`
	EntryCount    int    `json:"entry_count"`
	StaleCount    int    `json:"stale_count"`
	MissingCount  int    `json:"missing_count"`
}

// PLOutsideProfitSection summarizes cash flows outside profit (assets, owner, financing, held_for_others, transfers).
type PLOutsideProfitSection struct {
	Assets        PLFlowBucket `json:"assets"`
	Owner         PLFlowBucket `json:"owner"`
	Financing     PLFlowBucket `json:"financing"`
	HeldForOthers PLFlowBucket `json:"held_for_others"`
	Transfers     PLFlowBucket `json:"transfers"`
}

// PLFlowBucket summarizes inflows, outflows, and net for an outside-profit nature or transfers.
type PLFlowBucket struct {
	In           string          `json:"in"`
	Out          string          `json:"out"`
	Net          string          `json:"net"`
	EntryCount   int             `json:"entry_count"`
	StaleCount   int             `json:"stale_count"`
	MissingCount int             `json:"missing_count"`
	Rows         []PLCategoryRow `json:"rows,omitempty"`
}

// ValuationWarnings reports stale and missing valuation counts for the active unit.
type ValuationWarnings struct {
	Unit            string `json:"unit"`
	StaleCount      int    `json:"stale_count"`
	MissingCount    int    `json:"missing_count"`
	MissingIRRMinor string `json:"missing_irr_minor"`
}

// CashReport is the JSON response for GET /api/v1/reports/cash.
type CashReport struct {
	At                *string          `json:"at,omitempty"`
	SiteID            *string          `json:"site_id,omitempty"`
	Currency          string           `json:"currency"`
	TotalBalanceMinor string           `json:"total_balance_minor"`
	Accounts          []CashAccountRow `json:"accounts"`
}

// CashAccountRow is one money account balance row in GET /api/v1/reports/cash.
type CashAccountRow struct {
	AccountID               string     `json:"account_id"`
	Kind                    string     `json:"kind"`
	Label                   string     `json:"label"`
	SiteID                  *string    `json:"site_id,omitempty"`
	SiteName                *string    `json:"site_name,omitempty"`
	Currency                string     `json:"currency"`
	IsTipBox                bool       `json:"is_tip_box"`
	IsActive                bool       `json:"is_active"`
	BalanceMinorUnits       string     `json:"balance_minor_units"`
	LastReconciledAt        *time.Time `json:"last_reconciled_at,omitempty"`
	LastReconciledDiffMinor *int64     `json:"last_reconciled_diff_minor,omitempty"`
}

// TotalsReport is the JSON response for GET /api/v1/reports/totals.
type TotalsReport struct {
	GroupBy           string            `json:"group_by"`
	Unit              string            `json:"unit"`
	Decimals          int               `json:"decimals"`
	From              *string           `json:"from,omitempty"`
	To                *string           `json:"to,omitempty"`
	SiteID            *string           `json:"site_id,omitempty"`
	Groups            []TotalsGroupRow  `json:"groups"`
	TotalIn           string            `json:"total_in"`
	TotalOut          string            `json:"total_out"`
	TotalNet          string            `json:"total_net"`
	EntryCount        int               `json:"entry_count"`
	ValuationWarnings ValuationWarnings `json:"valuation_warnings"`
}

// TotalsGroupRow is one grouped bucket in GET /api/v1/reports/totals.
type TotalsGroupRow struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	LabelFA      *string  `json:"label_fa,omitempty"`
	LabelEN      *string  `json:"label_en,omitempty"`
	Nature       *string  `json:"nature,omitempty"`
	PartyRoles   []string `json:"party_roles,omitempty"`
	InAmount     string   `json:"in_amount"`
	OutAmount    string   `json:"out_amount"`
	NetAmount    string   `json:"net_amount"`
	Amount       string   `json:"amount"`
	EntryCount   int      `json:"entry_count"`
	Masked       bool     `json:"masked,omitempty"`
	MaskedCount  int      `json:"masked_count,omitempty"`
	StaleCount   int      `json:"stale_count"`
	MissingCount int      `json:"missing_count"`
}
