package expenses

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildChequeCalendarHandCalculatedFixture(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	accID := uuid.NewString()

	cal := BuildChequeCalendar(ChequeCalendarBuildInput{
		From:                     from,
		To:                       to,
		Currency:                 "IRR",
		MoneyAccountID:           &accID,
		CurrentBalanceMinorUnits: 100_000_000,
		PriorDeliveredIssued: []DueChequeExposure{
			// Prior delivered issued cheque due before from -> subtracted before day 1 (-10M => opening 90M)
			{Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-11-30", AmountMinorUnits: 10_000_000},
			// Prior cleared cheque -> ignored
			{Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusCleared, DueDate: "2026-11-29", AmountMinorUnits: 25_000_000},
			// Cheque inside range -> not prior
			{Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-12-01", AmountMinorUnits: 20_000_000},
		},
		Cheques: []Cheque{
			// Day 1 (2026-12-01): 1 delivered issued (20M), 1 drafted issued (5M, does not reduce balance), 1 received confirmed (12M)
			{ID: "c1", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-12-01", AmountMinorUnits: 20_000_000, Currency: "IRR"},
			{ID: "c2", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDrafted, DueDate: "2026-12-01", AmountMinorUnits: 5_000_000, Currency: "IRR"},
			{ID: "c3", Direction: ChequeDirectionReceived, Purpose: ChequePurposePayment, Status: ChequeStatusConfirmed, DueDate: "2026-12-01", AmountMinorUnits: 12_000_000, Currency: "IRR"},
			// Day 1 cancelled -> hidden from calendar
			{ID: "c4", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusCancelled, DueDate: "2026-12-01", AmountMinorUnits: 8_000_000, Currency: "IRR"},
			// Day 2 (2026-12-02): NO cheques at all
			// Day 3 (2026-12-03): 2 delivered issued (15M + 30M = 45M) + 1 cleared issued (9M, does not reduce balance)
			{ID: "c5", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-12-03", AmountMinorUnits: 15_000_000, Currency: "IRR"},
			{ID: "c6", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-12-03", AmountMinorUnits: 30_000_000, Currency: "IRR"},
			{ID: "c7", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusCleared, DueDate: "2026-12-03", AmountMinorUnits: 9_000_000, Currency: "IRR"},
			// Day 4 (2026-12-04): 1 delivered issued (40M) -> pushes balance negative (-15M)
			{ID: "c8", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, DueDate: "2026-12-04", AmountMinorUnits: 40_000_000, Currency: "IRR"},
		},
	})

	if cal.PriorDueIssuedMinorUnits != 10_000_000 {
		t.Fatalf("prior_due_issued_minor_units = %d, want 10000000", cal.PriorDueIssuedMinorUnits)
	}
	if cal.OpeningBalanceMinorUnits != 90_000_000 {
		t.Fatalf("opening_balance_minor_units = %d, want 90000000", cal.OpeningBalanceMinorUnits)
	}
	if len(cal.Days) != 4 {
		t.Fatalf("len(days) = %d, want 4", len(cal.Days))
	}

	wantDays := []struct {
		date      string
		issuedLen int
		recLen    int
		issuedDue int64
		recTotal  int64
		balAfter  int64
	}{
		{"2026-12-01", 2, 1, 20_000_000, 12_000_000, 70_000_000},
		{"2026-12-02", 0, 0, 0, 0, 70_000_000},
		{"2026-12-03", 3, 0, 45_000_000, 0, 25_000_000},
		{"2026-12-04", 1, 0, 40_000_000, 0, -15_000_000},
	}

	for i, want := range wantDays {
		got := cal.Days[i]
		if got.Date != want.date ||
			len(got.Issued) != want.issuedLen ||
			len(got.Received) != want.recLen ||
			got.IssuedDueMinorUnits != want.issuedDue ||
			got.ReceivedTotalMinorUnits != want.recTotal ||
			got.BalanceAfterIssuedChequesMinorUnits != want.balAfter {
			t.Fatalf("day[%d] = %+v, want %+v", i, got, want)
		}
	}
}

func TestChequeReminderPredicatesAndShortBalance(t *testing.T) {
	today := "2026-12-04"
	windowEnd := "2026-12-07"

	shortAcc := uuid.New()
	shortAccStr := shortAcc.String()
	okAcc := uuid.New()
	okAccStr := okAcc.String()

	candidates := []Cheque{
		// Qualifies: shortAcc total due = 30M + 25M = 55M > 40M balance
		{ID: "s1", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, MoneyAccountID: &shortAccStr, DueDate: "2026-12-05", AmountMinorUnits: 30_000_000, Currency: "IRR"},
		{ID: "s2", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, MoneyAccountID: &shortAccStr, DueDate: "2026-12-07", AmountMinorUnits: 25_000_000, Currency: "IRR"},
		// Outside 3-day window -> excluded
		{ID: "s3", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, MoneyAccountID: &shortAccStr, DueDate: "2026-12-08", AmountMinorUnits: 50_000_000, Currency: "IRR"},
		// Does not qualify: okAcc total due = 20M <= 50M balance
		{ID: "o1", Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, MoneyAccountID: &okAccStr, DueDate: "2026-12-05", AmountMinorUnits: 20_000_000, Currency: "IRR"},
	}

	short := BuildShortBalanceReminders(
		candidates,
		map[uuid.UUID]int64{shortAcc: 40_000_000, okAcc: 50_000_000},
		map[uuid.UUID]string{shortAcc: "IRR", okAcc: "IRR"},
		windowEnd,
	)
	if len(short) != 2 || short[0].Cheque.ID != "s1" || short[1].Cheque.ID != "s2" {
		t.Fatalf("short reminders = %+v, want s1 and s2", short)
	}
	if short[0].ShortfallMinorUnits != 15_000_000 || short[0].AccountTotalDueMinorUnits != 55_000_000 {
		t.Fatalf("short[0] math = %+v", short[0])
	}

	if !IsReceivedDueTodayUndeposited(Cheque{Direction: ChequeDirectionReceived, Purpose: ChequePurposePayment, Status: ChequeStatusReceived, DueDate: today}, today) {
		t.Fatalf("received due today must qualify")
	}
	if IsReceivedDueTodayUndeposited(Cheque{Direction: ChequeDirectionReceived, Purpose: ChequePurposePayment, Status: ChequeStatusDeposited, DueDate: today}, today) {
		t.Fatalf("deposited due today must not qualify")
	}

	now := time.Now().UTC()
	sayad := "1234567890123456"
	if !IsDeliveredUnregisteredSayad(Cheque{Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered}) {
		t.Fatalf("delivered without sayad must qualify")
	}
	if IsDeliveredUnregisteredSayad(Cheque{Direction: ChequeDirectionIssued, Purpose: ChequePurposePayment, Status: ChequeStatusDelivered, SayadID: &sayad, SayadRegisteredAt: &now}) {
		t.Fatalf("delivered registered in sayad must not qualify")
	}
}
