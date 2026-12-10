package ledger

import "github.com/google/uuid"

func mustID(s string) *uuid.UUID {
	id := uuid.MustParse(s)
	return &id
}

var (
	site     = mustID("11111111-1111-4111-8111-111111111111")
	supplier = mustID("22222222-2222-4222-8222-222222222222")
	customer = mustID("33333333-3333-4333-8333-333333333333")
	employee = mustID("44444444-4444-4444-8444-444444444444")
	owner    = mustID("55555555-5555-4555-8555-555555555555")
	holder   = mustID("66666666-6666-4666-8666-666666666666")
	cash     = mustID("a0000000-0000-4000-8000-000000000001")
	bank     = mustID("a0000000-0000-4000-8000-000000000002")
	tipBox   = mustID("a0000000-0000-4000-8000-000000000003")
	petty    = mustID("a0000000-0000-4000-8000-000000000004")
	card     = mustID("a0000000-0000-4000-8000-000000000005")
	pos      = mustID("a0000000-0000-4000-8000-000000000006")
	market   = mustID("a0000000-0000-4000-8000-000000000007")
	personal = mustID("a0000000-0000-4000-8000-000000000008")
	thousand = int64(1000)
)

// line builds an expected journal line with the site set.
func line(side Side, code string, amt int64, party, person, money *uuid.UUID) Line {
	return Line{Side: side, Account: code, AmountMinor: amt, SiteID: site, PartyID: party, PersonID: person, MoneyAccountID: money}
}

type postCase struct {
	name string
	rec  Record
	want []Line
}

// validCases covers every record type and direction. Each row lists the expected
// debit and credit lines.
var validCases = []postCase{
	// Out entries of the cost natures. A party makes a bill against payable.
	{"out cost_of_sales bill with party", Record{EntryType: EntryOut, Nature: NatureCostOfSales, AmountMinor: thousand, PartyID: supplier, SiteID: site},
		[]Line{line(SideDebit, "5101", thousand, nil, nil, nil), line(SideCredit, "2101", thousand, supplier, nil, nil)}},
	{"out cost_of_sales cash box without party", Record{EntryType: EntryOut, Nature: NatureCostOfSales, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "5101", thousand, nil, nil, nil), line(SideCredit, "1101", thousand, nil, nil, cash)}},
	{"out operating bank account", Record{EntryType: EntryOut, Nature: NatureOperating, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "5301", thousand, nil, nil, nil), line(SideCredit, "1104", thousand, nil, nil, bank)}},
	{"out operating petty cash", Record{EntryType: EntryOut, Nature: NatureOperating, AmountMinor: thousand, MoneyKind: MoneyPettyCash, MoneyAccountID: petty, SiteID: site},
		[]Line{line(SideDebit, "5301", thousand, nil, nil, nil), line(SideCredit, "1103", thousand, nil, nil, petty)}},
	{"out tax paid from pos settlement", Record{EntryType: EntryOut, Nature: NatureTax, AmountMinor: thousand, MoneyKind: MoneyPOSTerminal, MoneyAccountID: pos, SiteID: site},
		[]Line{line(SideDebit, "5401", thousand, nil, nil, nil), line(SideCredit, "1106", thousand, nil, nil, pos)}},
	{"out staff payslip bill (person and party)", Record{EntryType: EntryOut, Nature: NatureStaff, AmountMinor: thousand, PartyID: employee, PersonID: employee, SiteID: site},
		[]Line{line(SideDebit, "5201", thousand, nil, employee, nil), line(SideCredit, "2101", thousand, employee, nil, nil)}},
	{"out personal account expense without party", Record{EntryType: EntryOut, Nature: NatureOperating, AmountMinor: thousand, MoneyKind: MoneyPersonal, MoneyAccountID: personal, MoneyHolderID: holder, SiteID: site},
		[]Line{line(SideDebit, "5301", thousand, nil, nil, nil), line(SideCredit, "2210", thousand, holder, nil, personal)}},

	// In and out of the cost natures in the other direction is a refund.
	{"in cost_of_sales refund against party", Record{EntryType: EntryIn, Nature: NatureCostOfSales, AmountMinor: thousand, PartyID: supplier, SiteID: site},
		[]Line{line(SideDebit, "2101", thousand, supplier, nil, nil), line(SideCredit, "5101", thousand, nil, nil, nil)}},
	{"in cost_of_sales refund into cash box", Record{EntryType: EntryIn, Nature: NatureCostOfSales, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "5101", thousand, nil, nil, nil)}},

	// In sales and other income. A party makes a receivable.
	{"in sales cash box without party", Record{EntryType: EntryIn, Nature: NatureSales, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "4101", thousand, nil, nil, nil)}},
	{"in sales unpaid with party is a receivable", Record{EntryType: EntryIn, Nature: NatureSales, AmountMinor: thousand, PartyID: customer, SiteID: site},
		[]Line{line(SideDebit, "1201", thousand, customer, nil, nil), line(SideCredit, "4101", thousand, nil, nil, nil)}},
	{"out sales refund against party", Record{EntryType: EntryOut, Nature: NatureSales, AmountMinor: thousand, PartyID: customer, SiteID: site},
		[]Line{line(SideDebit, "4101", thousand, nil, nil, nil), line(SideCredit, "1201", thousand, customer, nil, nil)}},
	{"in sales pos settlement", Record{EntryType: EntryIn, Nature: NatureSales, AmountMinor: thousand, MoneyKind: MoneyPOSTerminal, MoneyAccountID: pos, SiteID: site},
		[]Line{line(SideDebit, "1106", thousand, nil, nil, pos), line(SideCredit, "4101", thousand, nil, nil, nil)}},
	{"in sales marketplace settlement", Record{EntryType: EntryIn, Nature: NatureSales, AmountMinor: thousand, MoneyKind: MoneyMarketplace, MoneyAccountID: market, SiteID: site},
		[]Line{line(SideDebit, "1107", thousand, nil, nil, market), line(SideCredit, "4101", thousand, nil, nil, nil)}},
	{"in sales food variant into tip box", Record{EntryType: EntryIn, Nature: NatureSales, AmountMinor: thousand, MoneyKind: MoneyCashBox, TipBox: true, MoneyAccountID: tipBox, SiteID: site},
		[]Line{line(SideDebit, "1102", thousand, nil, nil, tipBox), line(SideCredit, "4101", thousand, nil, nil, nil)}},
	{"in other_income bank account", Record{EntryType: EntryIn, Nature: NatureOtherIncome, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "1104", thousand, nil, nil, bank), line(SideCredit, "4201", thousand, nil, nil, nil)}},

	// Assets: buy (out) and sale (in).
	{"out assets bought from bank account", Record{EntryType: EntryOut, Nature: NatureAssets, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "1301", thousand, nil, nil, nil), line(SideCredit, "1104", thousand, nil, nil, bank)}},
	{"out assets bought on bill with party", Record{EntryType: EntryOut, Nature: NatureAssets, AmountMinor: thousand, PartyID: supplier, SiteID: site},
		[]Line{line(SideDebit, "1301", thousand, nil, nil, nil), line(SideCredit, "2101", thousand, supplier, nil, nil)}},
	{"in assets sale into cash box", Record{EntryType: EntryIn, Nature: NatureAssets, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "1301", thousand, nil, nil, nil)}},
	{"in assets sale on credit with party is a receivable", Record{EntryType: EntryIn, Nature: NatureAssets, AmountMinor: thousand, PartyID: customer, SiteID: site},
		[]Line{line(SideDebit, "1201", thousand, customer, nil, nil), line(SideCredit, "1301", thousand, nil, nil, nil)}},

	// Owner: withdrawal (out) and contribution (in), one owners' current account.
	{"out owner withdrawal", Record{EntryType: EntryOut, Nature: NatureOwner, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, PersonID: owner, SiteID: site},
		[]Line{line(SideDebit, "3101", thousand, nil, owner, nil), line(SideCredit, "1104", thousand, nil, nil, bank)}},
	{"in owner contribution", Record{EntryType: EntryIn, Nature: NatureOwner, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, PersonID: owner, SiteID: site},
		[]Line{line(SideDebit, "1104", thousand, nil, nil, bank), line(SideCredit, "3101", thousand, nil, owner, nil)}},

	// Financing: advance or loan (out) and repayment or borrowing (in), per party.
	{"out financing advance to employee", Record{EntryType: EntryOut, Nature: NatureFinancing, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, PartyID: employee, SiteID: site},
		[]Line{line(SideDebit, "1210", thousand, employee, nil, nil), line(SideCredit, "1101", thousand, nil, nil, cash)}},
	{"in financing repayment from employee", Record{EntryType: EntryIn, Nature: NatureFinancing, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, PartyID: employee, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "1210", thousand, employee, nil, nil)}},
	{"in financing advance settlement through payslip (no money)", Record{EntryType: EntryIn, Nature: NatureFinancing, AmountMinor: thousand, PartyID: employee, SiteID: site},
		[]Line{line(SideDebit, "2101", thousand, employee, nil, nil), line(SideCredit, "1210", thousand, employee, nil, nil)}},

	// Held for others: tips received (in) and paid out (out).
	{"out held_for_others tip payout from tip box", Record{EntryType: EntryOut, Nature: NatureHeldForOthers, AmountMinor: thousand, MoneyKind: MoneyCashBox, TipBox: true, MoneyAccountID: tipBox, PersonID: employee, SiteID: site},
		[]Line{line(SideDebit, "2201", thousand, nil, employee, nil), line(SideCredit, "1102", thousand, nil, nil, tipBox)}},
	{"in held_for_others shared tip into tip box", Record{EntryType: EntryIn, Nature: NatureHeldForOthers, AmountMinor: thousand, MoneyKind: MoneyCashBox, TipBox: true, MoneyAccountID: tipBox, SiteID: site},
		[]Line{line(SideDebit, "1102", thousand, nil, nil, tipBox), line(SideCredit, "2201", thousand, nil, nil, nil)}},
	{"in held_for_others tip on card for a person", Record{EntryType: EntryIn, Nature: NatureHeldForOthers, AmountMinor: thousand, MoneyKind: MoneyBankCard, MoneyAccountID: card, PersonID: employee, SiteID: site},
		[]Line{line(SideDebit, "1105", thousand, nil, nil, card), line(SideCredit, "2201", thousand, nil, employee, nil)}},

	// Payments of bills.
	{"payment out pays a payable from bank", Record{Payment: true, Direction: DirectionOut, AmountMinor: thousand, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "2101", thousand, supplier, nil, nil), line(SideCredit, "1104", thousand, nil, nil, bank)}},
	{"payment in receives a receivable into cash", Record{Payment: true, Direction: DirectionIn, AmountMinor: thousand, PartyID: customer, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "1201", thousand, customer, nil, nil)}},
	{"payment out from a personal account", Record{Payment: true, Direction: DirectionOut, AmountMinor: thousand, PartyID: supplier, MoneyKind: MoneyPersonal, MoneyAccountID: personal, MoneyHolderID: holder, SiteID: site},
		[]Line{line(SideDebit, "2101", thousand, supplier, nil, nil), line(SideCredit, "2210", thousand, holder, nil, personal)}},

	// Transfers: debit the receiving account, credit the sending account.
	{"transfer from a personal account to cash box: the holder is the party", Record{EntryType: EntryTransfer, AmountMinor: thousand, MoneyKind: MoneyPersonal, MoneyHolderID: holder, MoneyAccountID: personal, ToMoneyKind: MoneyCashBox, ToMoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "2210", thousand, holder, nil, personal)}},
	{"transfer from cash box into a personal account: the holder is the party", Record{EntryType: EntryTransfer, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, ToMoneyKind: MoneyPersonal, ToMoneyHolderID: holder, ToMoneyAccountID: personal, SiteID: site},
		[]Line{line(SideDebit, "2210", thousand, holder, nil, personal), line(SideCredit, "1101", thousand, nil, nil, cash)}},
	{"transfer cash box to bank", Record{EntryType: EntryTransfer, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, ToMoneyKind: MoneyBankAccount, ToMoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "1104", thousand, nil, nil, bank), line(SideCredit, "1101", thousand, nil, nil, cash)}},
	{"transfer tip box to cash box", Record{EntryType: EntryTransfer, AmountMinor: thousand, MoneyKind: MoneyCashBox, TipBox: true, MoneyAccountID: tipBox, ToMoneyKind: MoneyCashBox, ToMoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "1102", thousand, nil, nil, tipBox)}},

	// Opening balances and adjustments against equity.
	{"opening in a bank account", Record{EntryType: EntryOpening, Direction: DirectionIn, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "1104", thousand, nil, nil, bank), line(SideCredit, "3201", thousand, nil, nil, nil)}},
	{"opening out (overdraft) of a bank account", Record{EntryType: EntryOpening, Direction: DirectionOut, AmountMinor: thousand, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, SiteID: site},
		[]Line{line(SideDebit, "3201", thousand, nil, nil, nil), line(SideCredit, "1104", thousand, nil, nil, bank)}},
	{"adjustment in cash box after count", Record{EntryType: EntryAdjustment, Direction: DirectionIn, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "1101", thousand, nil, nil, cash), line(SideCredit, "3301", thousand, nil, nil, nil)}},
	{"adjustment out of cash box after count", Record{EntryType: EntryAdjustment, Direction: DirectionOut, AmountMinor: thousand, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site},
		[]Line{line(SideDebit, "3301", thousand, nil, nil, nil), line(SideCredit, "1101", thousand, nil, nil, cash)}},
}
