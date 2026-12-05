package expenses

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func seedCalendarFundingEntry(t *testing.T, h *chequesHarness, accountID uuid.UUID, siteID *uuid.UUID, amountToman string) {
	t.Helper()
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	suffix := uuid.NewString()[:8]
	inNature := NatureOtherIncome
	inCat, err := h.store.InsertExpenseCategory(orgCtx, ExpenseCategoryInsert{
		ID:     uuid.NewString(),
		Nature: &inNature,
		Slug:   "cal-in-" + suffix,
		NameFA: "درآمد تقویم " + suffix,
		NameEN: "Calendar Income " + suffix,
		Actor:  "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	siteField := ""
	if siteID != nil {
		siteField = fmt.Sprintf(`"site_id":%q,`, *siteID)
	}
	res := h.req(t, "chq-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":%q,"counterparty_party_id":%q,%s"occurred_at":"2026-12-01T08:00:00Z","payment":{"money_account_id":%q,"method":"bank_transfer"}}`,
		inCat.ID, amountToman, h.partyDrawerID, siteField, accountID,
	))
	_ = decodeChequeJSON[Expense](t, res, http.StatusCreated)
}

func createAndDeliverIssuedCheque(t *testing.T, h *chequesHarness, who string, accountID uuid.UUID, serial, sayad, issueDate, dueDate string, amountMinor int64) Cheque {
	t.Helper()
	created := decodeChequeJSON[Cheque](t, h.req(t, who, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":%q,"bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":%d,"issue_date":%q,"due_date":%q}`,
		serial, accountID, h.partyPayeeID, amountMinor, issueDate, dueDate,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, who, http.MethodPost, "/api/v1/cheques/"+created.ID+"/transitions",
		fmt.Sprintf(`{"kind":"register","sayad_id":%q}`, sayad)), http.StatusOK)
	return decodeChequeJSON[Cheque](t, h.req(t, who, http.MethodPost, "/api/v1/cheques/"+created.ID+"/transitions",
		`{"kind":"deliver"}`), http.StatusOK)
}

func TestChequeCalendarHandCalculatedFixtureAndValidation(t *testing.T) {
	h := setupGuaranteesHarness(t)

	// Fund siteABank with 100,000,000 IRR minor units (10,000,000 Toman).
	seedCalendarFundingEntry(t, h, h.siteABankID, &h.siteA, "10000000")

	// Prior delivered issued cheque due before from (2026-12-09) -> -10,000,000 => opening 90,000,000.
	_ = createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-PRIOR", "1111000011110001", "2026-12-01", "2026-12-09", 10_000_000)

	// Day 1 (2026-12-10): delivered issued 20M, drafted issued 5M (no balance deduction), received confirmed 12M.
	cDay1Del := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-D1-DEL", "1111000011110002", "2026-12-01", "2026-12-10", 20_000_000)
	cDay1Draft := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"CAL-D1-DFT","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":5000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.partyPayeeID,
	)), http.StatusCreated)
	cDay1Rec := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","serial":"CAL-D1-REC","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":12000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.partyDrawerID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+cDay1Rec.ID+"/transitions",
		`{"kind":"confirm","sayad_id":"1111000011110003"}`), http.StatusOK)

	// Cancelled cheque on Day 1 must be excluded from calendar.
	cDay1Cancelled := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"CAL-D1-CAN","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":8000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+cDay1Cancelled.ID+"/transitions",
		`{"kind":"cancel","reason":"voided leaf"}`), http.StatusOK)

	// Day 2 (2026-12-11): NO payment cheques! Add a guarantee cheque due 2026-12-11 to verify guarantees never pollute the calendar.
	_ = decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"issued","party_id":%q,"reason":"contract","expected_return_on":"2026-12-11","issue_date":"2026-12-01","due_date":"2026-12-11","serial":"CAL-GUAR","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":99000000}`,
		h.partyPayeeID, h.siteABankID,
	)), http.StatusCreated)

	// Day 3 (2026-12-12): two delivered issued (15M + 30M = 45M) + one cleared issued (9M, already subtracted from current_balance).
	cDay3A := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-D3-A", "1111000011110004", "2026-12-01", "2026-12-12", 15_000_000)
	cDay3B := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-D3-B", "1111000011110005", "2026-12-01", "2026-12-12", 30_000_000)
	cDay3Cleared := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-D3-CLR", "1111000011110006", "2026-12-01", "2026-12-12", 9_000_000)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+cDay3Cleared.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-02T10:00:00Z"}`), http.StatusOK)

	// Day 4 (2026-12-13): delivered issued 40M -> pushes running balance to -15,000,000.
	cDay4 := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "CAL-D4", "1111000011110007", "2026-12-01", "2026-12-13", 40_000_000)

	// Also create a Site B cheque on the same dates to ensure money_account_id / site_id filtering isolates cleanly.
	_ = createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteBBankID, "CAL-SB", "1111000011110008", "2026-12-01", "2026-12-10", 50_000_000)

	cal := decodeChequeJSON[ChequeCalendar](t, h.req(t, "chq-admin", http.MethodGet,
		fmt.Sprintf("/api/v1/cheques/calendar?money_account_id=%s&from=2026-12-10&to=2026-12-13", h.siteABankID), ""), http.StatusOK)

	if cal.From != "2026-12-10" || cal.To != "2026-12-13" || cal.Currency != "IRR" {
		t.Fatalf("calendar header = %+v", cal)
	}
	if cal.CurrentBalanceMinorUnits != 100_000_000 || cal.PriorDueIssuedMinorUnits != 10_000_000 || cal.OpeningBalanceMinorUnits != 90_000_000 {
		t.Fatalf("calendar opening math = current:%d prior:%d opening:%d", cal.CurrentBalanceMinorUnits, cal.PriorDueIssuedMinorUnits, cal.OpeningBalanceMinorUnits)
	}
	if len(cal.Days) != 4 {
		t.Fatalf("len(cal.Days) = %d, want 4", len(cal.Days))
	}

	// Verify each day against hand-calculated fixture:
	// Day 0 (2026-12-10): issued [cDay1Del, cDay1Draft], received [cDay1Rec], issued_due=20M, balance=70M
	if cal.Days[0].Date != "2026-12-10" || len(cal.Days[0].Issued) != 2 || len(cal.Days[0].Received) != 1 ||
		cal.Days[0].IssuedDueMinorUnits != 20_000_000 || cal.Days[0].ReceivedTotalMinorUnits != 12_000_000 ||
		cal.Days[0].BalanceAfterIssuedChequesMinorUnits != 70_000_000 {
		t.Fatalf("day[0] = %+v", cal.Days[0])
	}
	if cal.Days[0].Issued[0].ID != cDay1Del.ID || cal.Days[0].Issued[1].ID != cDay1Draft.ID || cal.Days[0].Received[0].ID != cDay1Rec.ID {
		t.Fatalf("day[0] items = %+v", cal.Days[0])
	}
	// Day 1 (2026-12-11): empty day, balance stays 70M
	if cal.Days[1].Date != "2026-12-11" || len(cal.Days[1].Issued) != 0 || len(cal.Days[1].Received) != 0 ||
		cal.Days[1].IssuedDueMinorUnits != 0 || cal.Days[1].BalanceAfterIssuedChequesMinorUnits != 70_000_000 {
		t.Fatalf("day[1] = %+v", cal.Days[1])
	}
	// Day 2 (2026-12-12): issued [cDay3A, cDay3B, cDay3Cleared], issued_due=45M, balance=25M
	if cal.Days[2].Date != "2026-12-12" || len(cal.Days[2].Issued) != 3 ||
		cal.Days[2].IssuedDueMinorUnits != 45_000_000 || cal.Days[2].BalanceAfterIssuedChequesMinorUnits != 25_000_000 ||
		cal.Days[2].Issued[0].ID != cDay3A.ID || cal.Days[2].Issued[1].ID != cDay3B.ID {
		t.Fatalf("day[2] = %+v", cal.Days[2])
	}
	// Day 3 (2026-12-13): issued [cDay4], issued_due=40M, balance=-15M
	if cal.Days[3].Date != "2026-12-13" || len(cal.Days[3].Issued) != 1 || cal.Days[3].Issued[0].ID != cDay4.ID ||
		cal.Days[3].IssuedDueMinorUnits != 40_000_000 || cal.Days[3].BalanceAfterIssuedChequesMinorUnits != -15_000_000 {
		t.Fatalf("day[3] = %+v", cal.Days[3])
	}

	// Querying by site_id=siteA produces the exact same numbers when siteABank is siteA's only funded account.
	calSite := decodeChequeJSON[ChequeCalendar](t, h.req(t, "chq-admin", http.MethodGet,
		fmt.Sprintf("/api/v1/cheques/calendar?site_id=%s&from=2026-12-10&to=2026-12-13", h.siteA), ""), http.StatusOK)
	if calSite.OpeningBalanceMinorUnits != 90_000_000 || calSite.Days[3].BalanceAfterIssuedChequesMinorUnits != -15_000_000 {
		t.Fatalf("site calendar mismatch = %+v", calSite)
	}

	// Input validation checks.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/calendar?from=bad", ""), http.StatusBadRequest, apierr.InvalidDate)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/calendar?from=2026-12-15&to=2026-12-10", ""), http.StatusBadRequest, apierr.InvalidDateRange)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/calendar?from=2026-01-01&to=2027-02-01", ""), http.StatusBadRequest, apierr.InvalidDateRange)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, fmt.Sprintf("/api/v1/cheques/calendar?money_account_id=%s&site_id=%s", h.siteABankID, h.siteB), ""), http.StatusBadRequest, apierr.InvalidFilter)
}

func TestChequeRemindersAllFourListsAndPermissionOmission(t *testing.T) {
	h := setupGuaranteesHarness(t)
	today := todayTehran(time.Now())
	yesterday, err := addCalendarDaysString(today, -1)
	if err != nil {
		t.Fatal(err)
	}
	tomorrow, err := addCalendarDaysString(today, 1)
	if err != nil {
		t.Fatal(err)
	}
	in2Days, err := addCalendarDaysString(today, 2)
	if err != nil {
		t.Fatal(err)
	}
	in3Days, err := addCalendarDaysString(today, 3)
	if err != nil {
		t.Fatal(err)
	}
	in4Days, err := addCalendarDaysString(today, 4)
	if err != nil {
		t.Fatal(err)
	}

	// List 1 (short balance):
	// siteABank has 40M balance; two delivered issued cheques due today (15M) and in 3 days (30M) = 45M total -> short by 5M.
	// A third cheque on siteABank due in 4 days (10M) is outside the 3-day window and must NOT qualify.
	// siteBBank has 50M balance and one delivered issued cheque due in 2 days (20M) -> NOT short, must NOT qualify.
	seedCalendarFundingEntry(t, h, h.siteABankID, &h.siteA, "4000000")
	seedCalendarFundingEntry(t, h, h.siteBBankID, &h.siteB, "5000000")
	short1 := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "REM-S1", "2222000011110001", yesterday, today, 15_000_000)
	short2 := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "REM-S2", "2222000011110002", yesterday, in3Days, 30_000_000)
	_ = createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "REM-OUTWIN", "2222000011110003", yesterday, in4Days, 10_000_000)
	_ = createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteBBankID, "REM-OKBAL", "2222000011110004", yesterday, in2Days, 20_000_000)

	// List 2 (received due today undeposited):
	// Qualifies: received due today (status received).
	// Does not qualify: received due today already deposited, and received due tomorrow.
	recDueToday := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","serial":"REM-R-TODAY","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":7000000,"issue_date":%q,"due_date":%q}`,
		h.siteABankID, h.partyDrawerID, yesterday, today,
	)), http.StatusCreated)
	recDeposited := decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","serial":"REM-R-DEP","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":8000000,"issue_date":%q,"due_date":%q}`,
		h.siteABankID, h.partyDrawerID, yesterday, today,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+recDeposited.ID+"/transitions",
		`{"kind":"confirm","sayad_id":"2222000011110005"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+recDeposited.ID+"/transitions",
		`{"kind":"deposit"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","serial":"REM-R-TOM","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":9000000,"issue_date":%q,"due_date":%q}`,
		h.siteABankID, h.partyDrawerID, yesterday, tomorrow,
	)), http.StatusCreated)

	// List 3 (delivered issued cheques not yet registered in Sayad):
	// Qualifies: delivered issued cheque missing Sayad registration (sayad_id=NULL, sayad_registered_at=NULL).
	// Does not qualify: short1/short2 above (delivered WITH sayad_id and sayad_registered_at).
	// Note: set due_date far out (2027-06-01) so it doesn't alter List 1 short-balance math.
	deliveredNoSayad := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "REM-NOSAYAD", "2222000011110006", yesterday, "2027-06-01", 5_000_000)
	if _, err := h.db.Exec(`UPDATE expenses.cheques SET sayad_id=NULL, sayad_registered_at=NULL WHERE id=$1`, deliveredNoSayad.ID); err != nil {
		t.Fatal(err)
	}

	// List 4 (held guarantees past expected_return_on):
	// Qualifies: held guarantee with expected_return_on = yesterday.
	// Does not qualify: held guarantee with expected_return_on = today, and returned guarantee with expected_return_on = yesterday.
	gOverdue := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":%q,"issue_date":%q,"serial":"REM-G-OV","bank_code":"MELLAT","site_id":%q,"amount_minor_units":12000000}`,
		h.partyDrawerID, yesterday, yesterday, h.siteA,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":%q,"issue_date":%q,"serial":"REM-G-TOD","bank_code":"MELLAT","site_id":%q,"amount_minor_units":13000000}`,
		h.partyDrawerID, today, yesterday, h.siteA,
	)), http.StatusCreated)
	gReturned := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"employment","expected_return_on":%q,"issue_date":%q,"serial":"REM-G-RET","bank_code":"MELLAT","site_id":%q,"amount_minor_units":14000000}`,
		h.partyDrawerID, yesterday, yesterday, h.siteA,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees/"+gReturned.ID+"/transitions", `{"kind":"return"}`), http.StatusOK)

	// 1) Admin has both finance.cheques.read and finance.guarantees.manage -> all 4 lists populated accurately.
	remAdmin := decodeChequeJSON[ChequeReminders](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques/reminders", ""), http.StatusOK)
	if len(remAdmin.IssuedDueShortBalance) != 2 ||
		remAdmin.IssuedDueShortBalance[0].Cheque.ID != short1.ID ||
		remAdmin.IssuedDueShortBalance[1].Cheque.ID != short2.ID ||
		remAdmin.IssuedDueShortBalance[0].ShortfallMinorUnits != 5_000_000 {
		t.Fatalf("issued_due_short_balance = %+v, want [%s, %s] with shortfall 5000000", remAdmin.IssuedDueShortBalance, short1.ID, short2.ID)
	}
	if len(remAdmin.ReceivedDueTodayUndeposited) != 1 || remAdmin.ReceivedDueTodayUndeposited[0].ID != recDueToday.ID {
		t.Fatalf("received_due_today_undeposited = %+v, want [%s]", remAdmin.ReceivedDueTodayUndeposited, recDueToday.ID)
	}
	if len(remAdmin.DeliveredUnregisteredSayad) != 1 || remAdmin.DeliveredUnregisteredSayad[0].ID != deliveredNoSayad.ID {
		t.Fatalf("delivered_unregistered_sayad = %+v, want [%s]", remAdmin.DeliveredUnregisteredSayad, deliveredNoSayad.ID)
	}
	if !remAdmin.GuaranteesIncluded || remAdmin.GuaranteesOmittedReason != nil || remAdmin.OverdueGuarantees == nil {
		t.Fatalf("guarantees metadata = included:%v reason:%v", remAdmin.GuaranteesIncluded, remAdmin.GuaranteesOmittedReason)
	}
	if len(*remAdmin.OverdueGuarantees) != 1 || (*remAdmin.OverdueGuarantees)[0].ID != gOverdue.ID {
		t.Fatalf("overdue_guarantees = %+v, want [%s]", *remAdmin.OverdueGuarantees, gOverdue.ID)
	}

	// 2) Caller with finance.cheques.read ONLY (no finance.guarantees.manage) gets 200 OK with overdue_guarantees OMITTED and explanatory reason.
	rawRes := h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/reminders", "")
	defer func() { _ = rawRes.Body.Close() }()
	rawBody, err := io.ReadAll(rawRes.Body)
	if err != nil {
		t.Fatal(err)
	}
	if rawRes.StatusCode != http.StatusOK {
		t.Fatalf("reader status = %d, want 200, body = %s", rawRes.StatusCode, rawBody)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(rawBody, &rawMap); err != nil {
		t.Fatal(err)
	}
	if _, exists := rawMap["overdue_guarantees"]; exists {
		t.Fatalf("overdue_guarantees key must be omitted when caller lacks finance.guarantees.manage, got %s", rawBody)
	}
	var remReader ChequeReminders
	if err := json.Unmarshal(rawBody, &remReader); err != nil {
		t.Fatal(err)
	}
	if remReader.GuaranteesIncluded || remReader.GuaranteesOmittedReason == nil || *remReader.GuaranteesOmittedReason == "" {
		t.Fatalf("reader guarantees omission metadata = %+v", remReader)
	}
	if len(remReader.IssuedDueShortBalance) != 2 || len(remReader.ReceivedDueTodayUndeposited) != 1 || len(remReader.DeliveredUnregisteredSayad) != 1 {
		t.Fatalf("reader cheque reminders mismatch = %+v", remReader)
	}
}

func TestChequeCalendarAndRemindersSiteScopeAndCrossOrgIsolation(t *testing.T) {
	h := setupGuaranteesHarness(t)
	today := todayTehran(time.Now())
	yesterday, _ := addCalendarDaysString(today, -1)

	seedCalendarFundingEntry(t, h, h.siteABankID, &h.siteA, "1000000")
	seedCalendarFundingEntry(t, h, h.siteBBankID, &h.siteB, "1000000")
	seedCalendarFundingEntry(t, h, h.orgBankID, nil, "1000000")

	chSiteA := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteABankID, "ISO-SA", "3333000011110001", yesterday, today, 15_000_000)
	chSiteB := createAndDeliverIssuedCheque(t, h, "chq-admin", h.siteBBankID, "ISO-SB", "3333000011110002", yesterday, today, 25_000_000)
	_ = createAndDeliverIssuedCheque(t, h, "chq-admin", h.orgBankID, "ISO-ORG", "3333000011110003", yesterday, today, 35_000_000)

	// Site B overdue guarantee must never be visible to Site A caller even if they hold guarantee perm on Site B only.
	gSiteB := decodeChequeJSON[Guarantee](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/guarantees", fmt.Sprintf(
		`{"direction":"received","party_id":%q,"reason":"contract","expected_return_on":%q,"issue_date":%q,"serial":"ISO-GB","bank_code":"MELLAT","site_id":%q,"amount_minor_units":5000000}`,
		h.partyDrawerID, yesterday, yesterday, h.siteB,
	)), http.StatusCreated)
	_ = gSiteB

	// Mixed subject: finance.cheques.read on Site A + finance.guarantees.manage on Site B.
	if _, err := h.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
		testutil.OrgID, "chq-sitea-guar-siteb", "cheque_reader", "site", h.siteA.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
		testutil.OrgID, "chq-sitea-guar-siteb", "guarantee_mgr", "site", h.siteB.String()); err != nil {
		t.Fatal(err)
	}
	mixedTok, err := orbittoken.SignAccessTokenWithOrg(h.signingKey, "test-key", "chq-sitea-guar-siteb", testutil.OrgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	h.tokens["chq-sitea-guar-siteb"] = mixedTok

	// Site-scope contract: chq-site-a-reader sees ONLY Site A cheques & balances on calendar and reminders.
	calSiteA := decodeChequeJSON[ChequeCalendar](t, h.req(t, "chq-site-a-reader", http.MethodGet,
		fmt.Sprintf("/api/v1/cheques/calendar?from=%s&to=%s", today, today), ""), http.StatusOK)
	if calSiteA.CurrentBalanceMinorUnits != 10_000_000 || len(calSiteA.Days) != 1 || len(calSiteA.Days[0].Issued) != 1 || calSiteA.Days[0].Issued[0].ID != chSiteA.ID {
		t.Fatalf("site A calendar = %+v, want only %s with balance 10000000", calSiteA, chSiteA.ID)
	}
	remSiteA := decodeChequeJSON[ChequeReminders](t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/reminders", ""), http.StatusOK)
	if len(remSiteA.IssuedDueShortBalance) != 1 || remSiteA.IssuedDueShortBalance[0].Cheque.ID != chSiteA.ID {
		t.Fatalf("site A reminders = %+v, want only %s", remSiteA.IssuedDueShortBalance, chSiteA.ID)
	}

	// Filtering reminders by site_id=SiteA as mixed user omits guarantees (since user lacks guarantee perm on Site A).
	remMixedSiteA := decodeChequeJSON[ChequeReminders](t, h.req(t, "chq-sitea-guar-siteb", http.MethodGet,
		"/api/v1/cheques/reminders?site_id="+h.siteA.String(), ""), http.StatusOK)
	if remMixedSiteA.GuaranteesIncluded || remMixedSiteA.OverdueGuarantees != nil {
		t.Fatalf("mixed user querying siteA must omit guarantees, got %+v", remMixedSiteA)
	}

	// Site A reader is denied 403 when requesting Site B or Org-level account/site.
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/calendar?site_id="+h.siteB.String(), ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/calendar?money_account_id="+h.siteBBankID.String(), ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/calendar?money_account_id="+h.orgBankID.String(), ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-site-a-reader", http.MethodGet, "/api/v1/cheques/reminders?site_id="+h.siteB.String(), ""), http.StatusForbidden, apierr.Forbidden)

	// Cashier without finance.cheques.read is denied 403 on both endpoints.
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/cheques/calendar", ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/cheques/reminders", ""), http.StatusForbidden, apierr.Forbidden)

	// Cross-org isolation: Org B admin sees zero Org A cheques/balances/guarantees and cannot target Org A accounts/sites.
	orgBCal := decodeChequeJSON[ChequeCalendar](t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet,
		fmt.Sprintf("/api/v1/cheques/calendar?from=%s&to=%s", today, today), ""), http.StatusOK)
	if orgBCal.CurrentBalanceMinorUnits != 0 || len(orgBCal.Days[0].Issued) != 0 || len(orgBCal.Days[0].Received) != 0 {
		t.Fatalf("org B calendar leaked org A data: %+v", orgBCal)
	}
	orgBRem := decodeChequeJSON[ChequeReminders](t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/reminders", ""), http.StatusOK)
	if len(orgBRem.IssuedDueShortBalance) != 0 || len(orgBRem.ReceivedDueTodayUndeposited) != 0 ||
		len(orgBRem.DeliveredUnregisteredSayad) != 0 || orgBRem.OverdueGuarantees == nil || len(*orgBRem.OverdueGuarantees) != 0 {
		t.Fatalf("org B reminders leaked org A data: %+v", orgBRem)
	}
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/calendar?money_account_id="+h.siteABankID.String(), ""), http.StatusNotFound, apierr.MoneyAccountNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/calendar?site_id="+h.siteA.String(), ""), http.StatusNotFound, apierr.SiteNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheques/reminders?site_id="+h.siteA.String(), ""), http.StatusNotFound, apierr.SiteNotFound)

	// Store contract for the reminder lists: an unrestricted org scope sees the
	// seeded candidates, and a restricted scope with no sites reads nothing.
	storeCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	orgReminders, err := h.store.ListChequeReminderCandidates(storeCtx, ChequeRemindersFilter{
		TodayTehran:        today,
		DueWindowEndTehran: today,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(orgReminders.ShortBalanceCandidates) < 3 {
		t.Fatalf("org-scope short balance candidates = %d, want at least the 3 seeded cheques", len(orgReminders.ShortBalanceCandidates))
	}
	noSiteReminders, err := h.store.ListChequeReminderCandidates(storeCtx, ChequeRemindersFilter{
		TodayTehran:        today,
		DueWindowEndTehran: today,
		SiteScope:          SiteScopeFilter{Restrict: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(noSiteReminders.ShortBalanceCandidates) != 0 || len(noSiteReminders.ReceivedDueTodayUndeposited) != 0 || len(noSiteReminders.DeliveredUnregisteredSayad) != 0 {
		t.Fatalf("restricted scope with no sites must read nothing, got %+v", noSiteReminders)
	}

	_ = chSiteB
	_ = identity.PermFinanceChequesRead
}
