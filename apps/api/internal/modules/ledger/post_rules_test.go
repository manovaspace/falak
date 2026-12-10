package ledger

import (
	"errors"
	"reflect"
	"testing"
)

// TestDeterministicBalancedPostings posts every valid case twice, checks the
// lines against the table, and checks they balance.
func TestDeterministicBalancedPostings(t *testing.T) {
	for _, c := range validCases {
		t.Run(c.name, func(t *testing.T) {
			first, err := Post(c.rec)
			if err != nil {
				t.Fatalf("Post: %v", err)
			}
			if !reflect.DeepEqual(first, c.want) {
				t.Fatalf("lines mismatch\n got: %+v\nwant: %+v", first, c.want)
			}
			if err := CheckBalanced(first); err != nil {
				t.Fatalf("CheckBalanced: %v", err)
			}
			second, err := Post(c.rec)
			if err != nil || !reflect.DeepEqual(first, second) {
				t.Fatalf("posting is not deterministic: %v", err)
			}
		})
	}
}

// TestReversalMirrorsOriginal: a reversal gives the original's lines with debit
// and credit swapped, and reversing a reversal gives the original again.
func TestReversalMirrorsOriginal(t *testing.T) {
	for _, c := range validCases {
		t.Run(c.name, func(t *testing.T) {
			orig := c.rec
			rev := Record{EntryType: EntryReversal, Reverses: &orig}
			got, err := Post(rev)
			if err != nil {
				t.Fatalf("Post reversal: %v", err)
			}
			if !reflect.DeepEqual(got, mirror(c.want)) {
				t.Fatalf("reversal is not the mirror\n got: %+v\nwant: %+v", got, mirror(c.want))
			}
			if err := CheckBalanced(got); err != nil {
				t.Fatalf("reversal unbalanced: %v", err)
			}
			back := Record{EntryType: EntryReversal, Reverses: &rev}
			again, err := Post(back)
			if err != nil || !reflect.DeepEqual(again, c.want) {
				t.Fatalf("reversal of reversal is not the original: %v\n got: %+v", err, again)
			}
		})
	}
}

// TestPostRejectsInvalidRecords: an invalid record is an error, never a skip.
func TestPostRejectsInvalidRecords(t *testing.T) {
	bankRec := func(r Record) Record {
		r.SiteID = site
		r.AmountMinor = thousand
		return r
	}
	original := validCases[0].rec
	tests := []struct {
		name string
		rec  Record
		want error
	}{
		{"zero amount", Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site, AmountMinor: 0}, ErrAmountNotPositive},
		{"negative amount", Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyCashBox, MoneyAccountID: cash, SiteID: site, AmountMinor: -5}, ErrAmountNotPositive},
		{"unknown entry type", bankRec(Record{EntryType: "refund", Nature: NatureSales, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrUnknownEntryType},
		{"unknown nature", bankRec(Record{EntryType: EntryOut, Nature: "bogus", MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrUnknownNature},
		{"unknown money kind", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: "crypto", MoneyAccountID: cash}), ErrUnknownMoneyKind},
		{"entry without nature", bankRec(Record{EntryType: EntryOut, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrNatureRequired},
		{"direction disagrees with entry type", bankRec(Record{EntryType: EntryIn, Direction: DirectionOut, Nature: NatureSales, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrDirectionMismatch},
		{"other_income has no out direction", bankRec(Record{EntryType: EntryOut, Nature: NatureOtherIncome, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrDirectionNotDefined},
		{"money-moving entry without money account", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating}), ErrMoneyAccountRequired},
		{"money kind without account id", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyBankAccount}), ErrMoneyAccountIDRequired},
		{"bill with party also carries money", bankRec(Record{EntryType: EntryOut, Nature: NatureCostOfSales, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrMoneyOnBill},
		{"asset sale on credit with party also carries money", bankRec(Record{EntryType: EntryIn, Nature: NatureAssets, PartyID: customer, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrMoneyOnBill},
		{"tip box on a bank account", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyBankAccount, TipBox: true, MoneyAccountID: bank}), ErrTipBoxKind},
		{"personal account without holder", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyPersonal, MoneyAccountID: personal}), ErrHolderRequired},
		{"holder on a bank account", bankRec(Record{EntryType: EntryOut, Nature: NatureOperating, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, MoneyHolderID: holder}), ErrHolderNotAllowed},
		{"financing without party", bankRec(Record{EntryType: EntryOut, Nature: NatureFinancing, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrDetailMissing},
		{"owner without person", bankRec(Record{EntryType: EntryOut, Nature: NatureOwner, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrDetailMissing},
		{"owner with a party that no line carries", bankRec(Record{EntryType: EntryOut, Nature: NatureOwner, MoneyKind: MoneyCashBox, MoneyAccountID: cash, PersonID: owner, PartyID: customer}), ErrFieldNotAllowed},
		{"entry with transfer fields", bankRec(Record{EntryType: EntryIn, Nature: NatureSales, MoneyKind: MoneyCashBox, MoneyAccountID: cash, ToMoneyKind: MoneyBankAccount}), ErrFieldNotAllowed},
		{"payment without party", bankRec(Record{Payment: true, Direction: DirectionOut, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrPartyRequired},
		{"payment with an entry type", bankRec(Record{Payment: true, EntryType: EntryOut, Direction: DirectionOut, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrPaymentEntryType},
		{"payment with a nature", bankRec(Record{Payment: true, Direction: DirectionOut, Nature: NatureOperating, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrFieldNotAllowed},
		{"payment without direction", bankRec(Record{Payment: true, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrDirectionRequired},
		{"payment with unknown direction", bankRec(Record{Payment: true, Direction: "sideways", PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrUnknownDirection},
		{"transfer to the same account", bankRec(Record{EntryType: EntryTransfer, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, ToMoneyKind: MoneyBankAccount, ToMoneyAccountID: bank}), ErrTransferSameAccount},
		{"transfer without receiving account", bankRec(Record{EntryType: EntryTransfer, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrMoneyAccountRequired},
		{"transfer with a nature", bankRec(Record{EntryType: EntryTransfer, Nature: NatureOperating, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, ToMoneyKind: MoneyCashBox, ToMoneyAccountID: cash}), ErrFieldNotAllowed},
		{"transfer with a party", bankRec(Record{EntryType: EntryTransfer, PartyID: supplier, MoneyKind: MoneyBankAccount, MoneyAccountID: bank, ToMoneyKind: MoneyCashBox, ToMoneyAccountID: cash}), ErrFieldNotAllowed},
		{"transfer into a personal account without holder", bankRec(Record{EntryType: EntryTransfer, MoneyKind: MoneyCashBox, MoneyAccountID: cash, ToMoneyKind: MoneyPersonal, ToMoneyAccountID: personal}), ErrHolderRequired},
		{"transfer out of a personal account without holder", bankRec(Record{EntryType: EntryTransfer, MoneyKind: MoneyPersonal, MoneyAccountID: personal, ToMoneyKind: MoneyCashBox, ToMoneyAccountID: cash}), ErrHolderRequired},
		{"opening without direction", bankRec(Record{EntryType: EntryOpening, MoneyKind: MoneyBankAccount, MoneyAccountID: bank}), ErrDirectionRequired},
		{"adjustment with a nature", bankRec(Record{EntryType: EntryAdjustment, Direction: DirectionIn, Nature: NatureSales, MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrFieldNotAllowed},
		{"reversal without original", Record{EntryType: EntryReversal}, ErrReversalRecord},
		{"reversal with extra fields", Record{EntryType: EntryReversal, Reverses: &original, AmountMinor: thousand}, ErrReversalFields},
		{"unknown record kind", bankRec(Record{EntryType: "bogus", MoneyKind: MoneyCashBox, MoneyAccountID: cash}), ErrUnknownEntryType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Post(tt.rec)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Post error = %v, want %v (lines %+v)", err, tt.want, got)
			}
			if got != nil {
				t.Fatalf("Post returned lines with an error: %+v", got)
			}
		})
	}
}

// TestCheckBalancedRejectsUnbalanced: the balance check is the guard against
// unbalanced input. It is tested with hand-built lines, because Post builds two
// lines and balances them by construction.
func TestCheckBalancedRejectsUnbalanced(t *testing.T) {
	tests := []struct {
		name  string
		lines []Line
		want  error
	}{
		{"debit exceeds credit", []Line{{Side: SideDebit, Account: "1101", AmountMinor: 100}, {Side: SideCredit, Account: "4101", AmountMinor: 90}}, ErrUnbalanced},
		{"single line", []Line{{Side: SideDebit, Account: "1101", AmountMinor: 100}}, ErrUnbalanced},
		{"no lines", nil, ErrUnbalanced},
		{"zero amount line", []Line{{Side: SideDebit, Account: "1101", AmountMinor: 0}, {Side: SideCredit, Account: "4101", AmountMinor: 0}}, ErrLineInvalid},
		{"unknown side", []Line{{Side: "both", Account: "1101", AmountMinor: 100}, {Side: SideCredit, Account: "4101", AmountMinor: 100}}, ErrLineInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckBalanced(tt.lines); !errors.Is(err, tt.want) {
				t.Fatalf("CheckBalanced error = %v, want %v", err, tt.want)
			}
		})
	}
	balanced := []Line{
		{Side: SideDebit, Account: "1101", AmountMinor: 100},
		{Side: SideCredit, Account: "4101", AmountMinor: 60},
		{Side: SideCredit, Account: "2101", AmountMinor: 40},
	}
	if err := CheckBalanced(balanced); err != nil {
		t.Fatalf("balanced lines rejected: %v", err)
	}
}
