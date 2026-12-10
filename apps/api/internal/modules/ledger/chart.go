// Package ledger computes the hidden double-entry journal lines of one money
// record (ADR-088, milestone #460 slice 1, manovaspace/falak#833).
//
// The package is pure: no database, no HTTP, no clock. A posting is a
// deterministic function of its Record. The reviewed contract for every record
// type is docs/design/ledger-posting-table.md; change the rules there and here
// together.
package ledger

// Class is the top-level class of an account in the chart.
type Class string

const (
	ClassAsset     Class = "asset"
	ClassLiability Class = "liability"
	ClassEquity    Class = "equity"
	ClassIncome    Class = "income"
	ClassExpense   Class = "expense"
)

// Account is one معین of the chart. The code is 4 digits: the first two are the
// کل (general ledger) and the last two the معین (subsidiary). The first digit
// fixes the Class.
type Account struct {
	Code   string
	Class  Class
	NameFA string
	NameEN string
	// PartyDetail: a line on this account carries the record's counterparty
	// (PartyID). PersonDetail: it carries the record's PersonID. The personal
	// money account (2210) is the exception: its party is the account holder.
	PartyDetail  bool
	PersonDetail bool
	// PartyRequired and PersonRequired make a missing detail an error.
	PartyRequired  bool
	PersonRequired bool
}

// Account codes. The constants are the only place a code is written.
const (
	AccountCashBox         = "1101" // money kind cash_box, not the tip box
	AccountTipBox          = "1102" // money kind cash_box with TipBox set
	AccountPettyCash       = "1103" // money kind petty_cash
	AccountBank            = "1104" // money kind bank_account
	AccountBankCard        = "1105" // money kind bank_card
	AccountPOSSettlement   = "1106" // money kind pos_terminal
	AccountMarketSettle    = "1107" // money kind marketplace
	AccountReceivable      = "1201" // unpaid sales and other income with a party
	AccountFinancing       = "1210" // financing per party: loans, deposits, advances
	AccountFixedAssets     = "1301" // nature assets
	AccountPayable         = "2101" // unpaid bills with a party; payments of bills
	AccountTipsPayable     = "2201" // nature held_for_others
	AccountPersonalCurrent = "2210" // money kind personal: the business owes the holder
	AccountOwnerCurrent    = "3101" // nature owner (owners' current account)
	AccountOpeningEquity   = "3201" // opening entries
	AccountDiscrepancy     = "3301" // adjustment suspense
	AccountSales           = "4101" // nature sales
	AccountOtherIncome     = "4201" // nature other_income
	AccountCostOfSales     = "5101" // nature cost_of_sales
	AccountStaffCost       = "5201" // nature staff
	AccountOperating       = "5301" // nature operating
	AccountTaxes           = "5401" // nature tax
)

// chart is the seeded chart of accounts. A later slice seeds it from this table.
var chart = []Account{
	{Code: AccountCashBox, Class: ClassAsset, NameFA: "صندوق", NameEN: "Cash box"},
	{Code: AccountTipBox, Class: ClassAsset, NameFA: "صندوق انعام", NameEN: "Tip box"},
	{Code: AccountPettyCash, Class: ClassAsset, NameFA: "تنخواه گردان", NameEN: "Petty cash"},
	{Code: AccountBank, Class: ClassAsset, NameFA: "بانک", NameEN: "Bank account"},
	{Code: AccountBankCard, Class: ClassAsset, NameFA: "کارت بانکی", NameEN: "Bank card"},
	{Code: AccountPOSSettlement, Class: ClassAsset, NameFA: "تسویه‌حساب پوز", NameEN: "POS settlements"},
	{Code: AccountMarketSettle, Class: ClassAsset, NameFA: "تسویه‌حساب درگاه فروش", NameEN: "Marketplace settlements"},
	{Code: AccountReceivable, Class: ClassAsset, NameFA: "طلب از اشخاص", NameEN: "Receivables from parties", PartyDetail: true, PartyRequired: true},
	{Code: AccountFinancing, Class: ClassAsset, NameFA: "حساب جاری مالی اشخاص", NameEN: "Financing current account per party", PartyDetail: true, PartyRequired: true},
	{Code: AccountFixedAssets, Class: ClassAsset, NameFA: "اموال و تجهیزات", NameEN: "Fixed assets and equipment"},
	{Code: AccountPayable, Class: ClassLiability, NameFA: "پرداختنی به اشخاص", NameEN: "Payables to parties", PartyDetail: true, PartyRequired: true},
	{Code: AccountTipsPayable, Class: ClassLiability, NameFA: "امانی انعام", NameEN: "Tips held for staff", PersonDetail: true},
	{Code: AccountPersonalCurrent, Class: ClassLiability, NameFA: "حساب جاری دارندگان حساب شخصی", NameEN: "Current account of personal-account holders", PartyDetail: true, PartyRequired: true},
	{Code: AccountOwnerCurrent, Class: ClassEquity, NameFA: "حساب جاری شرکا", NameEN: "Owners' current account", PersonDetail: true, PersonRequired: true},
	{Code: AccountOpeningEquity, Class: ClassEquity, NameFA: "مانده اول دوره", NameEN: "Opening equity"},
	{Code: AccountDiscrepancy, Class: ClassEquity, NameFA: "تعدیل مغایرت", NameEN: "Discrepancy adjustment"},
	{Code: AccountSales, Class: ClassIncome, NameFA: "فروش", NameEN: "Sales"},
	{Code: AccountOtherIncome, Class: ClassIncome, NameFA: "سایر درآمدها", NameEN: "Other income"},
	{Code: AccountCostOfSales, Class: ClassExpense, NameFA: "بهای مواد و بسته‌بندی", NameEN: "Cost of sales"},
	{Code: AccountStaffCost, Class: ClassExpense, NameFA: "حقوق و دستمزد", NameEN: "Staff cost", PersonDetail: true},
	{Code: AccountOperating, Class: ClassExpense, NameFA: "هزینه‌های جاری", NameEN: "Operating expenses"},
	{Code: AccountTaxes, Class: ClassExpense, NameFA: "مالیات و عوارض", NameEN: "Taxes and levies"},
}

// Chart returns a copy of the chart of accounts in code order of the table.
func Chart() []Account {
	out := make([]Account, len(chart))
	copy(out, chart)
	return out
}

func lookupAccount(code string) (Account, bool) {
	for _, a := range chart {
		if a.Code == code {
			return a, true
		}
	}
	return Account{}, false
}

// Nature is the closed set of ten natures (ADR-079). Each nature maps to one
// account in natureRules; the direction of the entry sets the side.
type Nature string

const (
	NatureSales         Nature = "sales"
	NatureCostOfSales   Nature = "cost_of_sales"
	NatureStaff         Nature = "staff"
	NatureOperating     Nature = "operating"
	NatureOtherIncome   Nature = "other_income"
	NatureTax           Nature = "tax"
	NatureAssets        Nature = "assets"
	NatureOwner         Nature = "owner"
	NatureFinancing     Nature = "financing"
	NatureHeldForOthers Nature = "held_for_others"
)

// natureRule holds one nature's account and posting shape.
type natureRule struct {
	// Account is the single account of the nature (see the contract doc).
	Account string
	// Normal is the nature's normal direction (section 3 of the money model).
	Normal Direction
	// Billable: an entry with a party and no money account posts to the
	// payable (out) or receivable (in) account instead of money.
	Billable bool
	// BillOnOther: the same bill rule applies in the other direction (a refund
	// or credit note against the party, or an asset sale on credit).
	BillOnOther bool
	// OtherAllowed: the other direction has a meaning. When false the
	// other direction is an error, not a mirror.
	OtherAllowed bool
}

var natureRules = map[Nature]natureRule{
	NatureSales:         {Account: AccountSales, Normal: DirectionIn, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureOtherIncome:   {Account: AccountOtherIncome, Normal: DirectionIn, Billable: true, BillOnOther: true, OtherAllowed: false},
	NatureCostOfSales:   {Account: AccountCostOfSales, Normal: DirectionOut, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureStaff:         {Account: AccountStaffCost, Normal: DirectionOut, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureOperating:     {Account: AccountOperating, Normal: DirectionOut, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureTax:           {Account: AccountTaxes, Normal: DirectionOut, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureAssets:        {Account: AccountFixedAssets, Normal: DirectionOut, Billable: true, BillOnOther: true, OtherAllowed: true},
	NatureOwner:         {Account: AccountOwnerCurrent, Normal: DirectionOut, Billable: false, OtherAllowed: true},
	NatureFinancing:     {Account: AccountFinancing, Normal: DirectionOut, Billable: false, OtherAllowed: true},
	NatureHeldForOthers: {Account: AccountTipsPayable, Normal: DirectionIn, Billable: false, OtherAllowed: true},
}

// MoneyKind is the closed set of money account kinds (ADR-079 / expenses
// KindCashBox..KindPersonal). The tip box is cash_box with TipBox set.
type MoneyKind string

const (
	MoneyCashBox     MoneyKind = "cash_box"
	MoneyPettyCash   MoneyKind = "petty_cash"
	MoneyBankAccount MoneyKind = "bank_account"
	MoneyBankCard    MoneyKind = "bank_card"
	MoneyPOSTerminal MoneyKind = "pos_terminal"
	MoneyMarketplace MoneyKind = "marketplace"
	MoneyPersonal    MoneyKind = "personal"
)

// moneyAccountCodes maps each kind to its one account. cash_box with TipBox
// maps to AccountTipBox instead.
var moneyAccountCodes = map[MoneyKind]string{
	MoneyCashBox:     AccountCashBox,
	MoneyPettyCash:   AccountPettyCash,
	MoneyBankAccount: AccountBank,
	MoneyBankCard:    AccountBankCard,
	MoneyPOSTerminal: AccountPOSSettlement,
	MoneyMarketplace: AccountMarketSettle,
	MoneyPersonal:    AccountPersonalCurrent,
}

// Direction is the direction of an in or out record, or of a payment, opening
// or adjustment.
type Direction string

const (
	DirectionIn  Direction = "in"
	DirectionOut Direction = "out"
)

// EntryType is the type of a money entry (ADR-079 closed set).
type EntryType string

const (
	EntryIn         EntryType = "in"
	EntryOut        EntryType = "out"
	EntryTransfer   EntryType = "transfer"
	EntryOpening    EntryType = "opening"
	EntryAdjustment EntryType = "adjustment"
	EntryReversal   EntryType = "reversal"
)

// Side is the side of a journal line.
type Side string

const (
	SideDebit  Side = "debit"
	SideCredit Side = "credit"
)
