package reports

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
)

// journalFixture is a small Fryto-shaped journal, written by hand so the expected
// totals are the arithmetic of the lines, not the output of the code under test.
type journalFixture struct {
	site, party, person, cash, bank, owner uuid.UUID
	entries                                []JournalEntry
}

func newJournalFixture() journalFixture {
	f := journalFixture{
		site:   uuid.New(),
		party:  uuid.New(),
		person: uuid.New(),
		cash:   uuid.New(),
		bank:   uuid.New(),
		owner:  uuid.New(),
	}
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	f.entries = []JournalEntry{
		// Sales in: 1000 into the cash box.
		f.entry(1, at, nil, line("1101", "debit", 1000, &f.cash, nil, nil, &f.site), line("4101", "credit", 1000, nil, nil, nil, &f.site)),
		// Sales refund out: 200 back from the cash box.
		f.entry(2, at, nil, line("4101", "debit", 200, nil, nil, nil, &f.site), line("1101", "credit", 200, &f.cash, nil, nil, &f.site)),
		// Operating out 300, then voided: the reversal and the original net to zero.
		f.entry(3, at, nil, line("5301", "debit", 300, nil, nil, nil, &f.site), line("1101", "credit", 300, &f.cash, nil, nil, &f.site)),
		f.entry(4, at, ptr(3), line("5301", "credit", 300, nil, nil, nil, &f.site), line("1101", "debit", 300, &f.cash, nil, nil, &f.site)),
		// Bill: cost of sales 400 on account with a supplier, nothing paid yet.
		f.entry(5, at, nil, line("5101", "debit", 400, nil, &f.party, nil, &f.site), line("2101", "credit", 400, nil, &f.party, nil, &f.site)),
		// Payment of that bill from the bank: a payment, not an entry in the P&L.
		f.entry(6, at, nil, line("2101", "debit", 400, nil, &f.party, nil, nil), line("1104", "credit", 400, &f.bank, nil, nil, nil)),
		// Transfer of 500 from the cash box to the bank: two money lines, no nature.
		f.entry(7, at, nil, line("1104", "debit", 500, &f.bank, nil, nil, nil), line("1101", "credit", 500, &f.cash, nil, nil, nil)),
		// Staff cost 250 paid from the cash box.
		f.entry(8, at, nil, line("5201", "debit", 250, nil, nil, &f.person, &f.site), line("1101", "credit", 250, &f.cash, nil, nil, &f.site)),
		// Owner contribution 100 into the bank.
		f.entry(9, at, nil, line("1104", "debit", 100, &f.bank, nil, nil, nil), line("3101", "credit", 100, nil, nil, &f.owner, nil)),
		// Opening balance 1000 into the cash box: no nature, one money line.
		f.entry(10, at, nil, line("1101", "debit", 1000, &f.cash, nil, nil, nil), line("3201", "credit", 1000, nil, nil, nil, nil)),
	}
	return f
}

func (f journalFixture) entry(n int, at time.Time, reverses *int, lines ...JournalLine) JournalEntry {
	e := JournalEntry{ID: uuid.NewSHA1(uuid.NameSpaceOID, []byte{byte(n)}), SourceType: "expense_entry", SourceID: uuid.NewSHA1(uuid.NameSpaceOID, []byte{byte(100 + n)}), SourceVersion: 1, PostedAt: at, Lines: lines}
	if reverses != nil {
		id := uuid.NewSHA1(uuid.NameSpaceOID, []byte{byte(*reverses)})
		e.ReversesEntryID = &id
	}
	return e
}

func line(code, side string, amount int64, money, party, person, site *uuid.UUID) JournalLine {
	return JournalLine{AccountCode: code, Side: side, AmountMinor: amount, SiteID: site, PartyID: party, PersonID: person, MoneyAccountID: money}
}

func ptr(n int) *int { return &n }

// moneyBalances sums the money lines of the journal per money account, the sum the
// SQL balance read performs. Reversed pairs net on their own, as they should.
func moneyBalances(journal []JournalEntry) []LedgerBalance {
	type key = uuid.UUID
	acc := map[key]*LedgerBalance{}
	for _, e := range journal {
		for _, l := range e.Lines {
			if l.MoneyAccountID == nil {
				continue
			}
			k := *l.MoneyAccountID
			if acc[k] == nil {
				kk := k
				acc[k] = &LedgerBalance{AccountCode: l.AccountCode, Key: &kk}
			}
			if l.Side == JournalSideDebit {
				acc[k].DebitMinor += l.AmountMinor
			} else {
				acc[k].CreditMinor += l.AmountMinor
			}
		}
	}
	out := make([]LedgerBalance, 0, len(acc))
	for _, b := range acc {
		out = append(out, *b)
	}
	return out
}

func TestEntriesFromJournalMapsNaturesAndSigns(t *testing.T) {
	f := newJournalFixture()
	entries, err := EntriesFromJournal(f.entries, nil)
	if err != nil {
		t.Fatalf("EntriesFromJournal() error = %v", err)
	}
	// Kept: sales in, sales refund, bill, transfer, staff, owner. Dropped: the voided
	// pair (3 and 4), the payment (6) and the opening (10).
	if len(entries) != 6 {
		t.Fatalf("len(entries) = %d, want 6: %+v", len(entries), entries)
	}
	want := []struct {
		typ    string
		nature string
		amount int64
	}{
		{EntryTypeIn, NatureSales, 1000},
		{EntryTypeOut, NatureSales, 200},
		{EntryTypeOut, NatureCostOfSales, 400},
		{EntryTypeTransfer, "", 500},
		{EntryTypeOut, NatureStaff, 250},
		{EntryTypeIn, NatureOwner, 100},
	}
	for i, w := range want {
		got := entries[i]
		if got.Type != w.typ || got.AmountMinorUnits != w.amount {
			t.Fatalf("entry %d = type %q amount %d, want %q %d", i, got.Type, got.AmountMinorUnits, w.typ, w.amount)
		}
		if w.nature != "" && (got.Nature == nil || *got.Nature != w.nature) {
			t.Fatalf("entry %d nature = %v, want %q", i, got.Nature, w.nature)
		}
	}
}

func TestEntriesFromJournalRejectsBrokenReversal(t *testing.T) {
	f := newJournalFixture()
	missing := uuid.New()
	broken := JournalEntry{ID: uuid.New(), SourceID: uuid.New(), SourceVersion: 1, ReversesEntryID: &missing}
	_, err := EntriesFromJournal(append(f.entries, broken), nil)
	if !errors.Is(err, ErrJournalInconsistent) {
		t.Fatalf("EntriesFromJournal(broken reversal) error = %v, want ErrJournalInconsistent", err)
	}
}

func TestJournalSumsMapToProfitAndLossTotals(t *testing.T) {
	f := newJournalFixture()
	entries, err := EntriesFromJournal(f.entries, nil)
	if err != nil {
		t.Fatalf("EntriesFromJournal() error = %v", err)
	}
	filter := ReportFilter{Unit: UnitIRR}
	report, err := ComputeProfitAndLoss(entries, filter, 0)
	if err != nil {
		t.Fatalf("ComputeProfitAndLoss() error = %v", err)
	}
	checks := map[string][2]string{
		"sales.gross":       {report.Sales.Gross, "1000"},
		"sales.refunds":     {report.Sales.Refunds, "200"},
		"sales.net":         {report.Sales.Net, "800"},
		"cost_of_sales":     {report.CostOfSales.Total, "400"},
		"staff":             {report.Staff.Total, "250"},
		"operating":         {report.Operating.Total, "0"},
		"outside.owner.in":  {report.OutsideProfit.Owner.In, "100"},
		"outside.transfers": {report.OutsideProfit.Transfers.Out, "500"},
		"net_profit":        {report.NetProfit, "150"},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestJournalBalancesMapToCashTotals(t *testing.T) {
	f := newJournalFixture()
	accounts := []MoneyAccountBalance{
		{AccountID: f.cash, Kind: "cash_box", Label: "Cash", IsActive: true, Currency: UnitIRR},
		{AccountID: f.bank, Kind: "bank_account", Label: "Bank", IsActive: true, Currency: UnitIRR},
	}
	withBalances := WithJournalBalances(accounts, moneyBalances(f.entries))
	report := ComputeCash(withBalances, nil, ReportFilter{})

	// Cash: +1000 sales, -200 refund, -300 operating, +300 void, -500 transfer,
	// -250 staff, +1000 opening.
	// Bank: -400 bill payment, +500 transfer, +100 owner contribution.
	balances := map[string]string{}
	for _, row := range report.Accounts {
		balances[row.Label] = row.BalanceMinorUnits
	}
	if balances["Cash"] != "1050" || balances["Bank"] != "200" {
		t.Fatalf("cash balances = %v, want Cash 1050 and Bank 200", balances)
	}
	if report.TotalBalanceMinor != "1250" {
		t.Fatalf("TotalBalanceMinor = %q, want 1250", report.TotalBalanceMinor)
	}
}

func TestReportSourceNormalizesUnknownValues(t *testing.T) {
	cases := map[string]string{
		"":         ReportSourceEntries,
		"entries":  ReportSourceEntries,
		"ledger":   ReportSourceLedger,
		" ledger ": ReportSourceLedger,
		"LEDGER":   ReportSourceEntries,
		"surprise": ReportSourceEntries,
	}
	for raw, want := range cases {
		if got := ReportSource(raw); got != want {
			t.Errorf("ReportSource(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestNatureAccountsCoverEveryReportNature(t *testing.T) {
	for _, nature := range reportNatures {
		code, ok := ledger.NatureAccount(ledger.Nature(nature))
		if !ok {
			t.Fatalf("nature %q has no account", nature)
		}
		if natureByAccount[code] != nature {
			t.Fatalf("natureByAccount[%s] = %q, want %q", code, natureByAccount[code], nature)
		}
	}
}

// stubLedger satisfies LedgerReader for the balance wrappers without a database.
type stubLedger struct{ balances []LedgerBalance }

func (s stubLedger) ReportSource(context.Context) (string, error)           { return ReportSourceLedger, nil }
func (s stubLedger) JournalEntries(context.Context) ([]JournalEntry, error) { return nil, nil }
func (s stubLedger) BalancesByAccount(context.Context, *time.Time) ([]LedgerBalance, error) {
	return s.balances, nil
}
func (s stubLedger) BalancesBySite(context.Context, *time.Time) ([]LedgerBalance, error) {
	return s.balances, nil
}
func (s stubLedger) BalancesByParty(context.Context, *time.Time) ([]LedgerBalance, error) {
	return s.balances, nil
}
func (s stubLedger) BalancesByMoneyAccount(context.Context, *time.Time) ([]LedgerBalance, error) {
	return s.balances, nil
}

func TestBalanceViewsAreReadOnlyWrappers(t *testing.T) {
	f := newJournalFixture()
	stub := stubLedger{balances: moneyBalances(f.entries)}
	rows, err := AccountBalances(context.Background(), stub, nil)
	if err != nil || len(rows) != len(stub.balances) {
		t.Fatalf("AccountBalances() = %d rows, err %v", len(rows), err)
	}
	if rows[0].NetMinor() != rows[0].DebitMinor-rows[0].CreditMinor {
		t.Fatalf("NetMinor() is not debit minus credit")
	}
}
