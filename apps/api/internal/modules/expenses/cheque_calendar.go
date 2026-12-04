package expenses

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultChequeCalendarDays  = 30
	maxChequeCalendarDays      = 366
	chequeReminderWindowDays   = 3
	guaranteesPermissionNotice = "missing finance.guarantees.manage permission"
)

// ChequeCalendarFilter scopes GET /api/v1/cheques/calendar by account, site, and Tehran date range.
type ChequeCalendarFilter struct {
	MoneyAccountID *uuid.UUID
	SiteID         *uuid.UUID
	From           time.Time
	To             time.Time
	SiteScope      SiteScopeFilter
}

// ChequeCalendarData holds the store data needed to assemble a cheque calendar.
type ChequeCalendarData struct {
	Currency                 string
	CurrentBalanceMinorUnits int64
	PriorDeliveredIssued     []DueChequeExposure
	Cheques                  []Cheque
}

// ChequeCalendarBuildInput holds inputs to the pure BuildChequeCalendar function.
type ChequeCalendarBuildInput struct {
	From                     time.Time
	To                       time.Time
	Currency                 string
	MoneyAccountID           *string
	SiteID                   *string
	CurrentBalanceMinorUnits int64
	PriorDeliveredIssued     []DueChequeExposure
	Cheques                  []Cheque
}

// ChequeCalendarDay summarizes one Asia/Tehran calendar day of due cheques and running balance.
type ChequeCalendarDay struct {
	Date                                string   `json:"date"`
	Issued                              []Cheque `json:"issued"`
	Received                            []Cheque `json:"received"`
	IssuedDueMinorUnits                 int64    `json:"issued_due_minor_units"`
	ReceivedTotalMinorUnits             int64    `json:"received_total_minor_units"`
	BalanceAfterIssuedChequesMinorUnits int64    `json:"balance_after_issued_cheques_minor_units"`
}

// ChequeCalendar is the response for GET /api/v1/cheques/calendar (Money §18.6).
type ChequeCalendar struct {
	From                     string              `json:"from"`
	To                       string              `json:"to"`
	Currency                 string              `json:"currency"`
	MoneyAccountID           *string             `json:"money_account_id,omitempty"`
	SiteID                   *string             `json:"site_id,omitempty"`
	CurrentBalanceMinorUnits int64               `json:"current_balance_minor_units"`
	PriorDueIssuedMinorUnits int64               `json:"prior_due_issued_minor_units"`
	OpeningBalanceMinorUnits int64               `json:"opening_balance_minor_units"`
	Days                     []ChequeCalendarDay `json:"days"`
}

// ChequeRemindersFilter scopes GET /api/v1/cheques/reminders by site and Tehran dates.
type ChequeRemindersFilter struct {
	SiteID             *uuid.UUID
	SiteScope          SiteScopeFilter
	TodayTehran        string
	DueWindowEndTehran string
}

// ChequeRemindersData holds the store query results used to assemble ChequeReminders.
type ChequeRemindersData struct {
	ShortBalanceCandidates      []Cheque
	AccountBalances             map[uuid.UUID]int64
	AccountCurrencies           map[uuid.UUID]string
	ReceivedDueTodayUndeposited []Cheque
	DeliveredUnregisteredSayad  []Cheque
}

// ShortBalanceChequeReminder pairs an issued delivered cheque due within 3 days with its short account's balances.
type ShortBalanceChequeReminder struct {
	Cheque                    Cheque `json:"cheque"`
	AccountBalanceMinorUnits  int64  `json:"account_balance_minor_units"`
	AccountTotalDueMinorUnits int64  `json:"account_total_due_minor_units"`
	ShortfallMinorUnits       int64  `json:"shortfall_minor_units"`
}

// ChequeReminders is the response for GET /api/v1/cheques/reminders (Money §18.6).
type ChequeReminders struct {
	AsOfTehran                  string                       `json:"as_of_tehran"`
	DueWindowEndTehran          string                       `json:"due_window_end_tehran"`
	IssuedDueShortBalance       []ShortBalanceChequeReminder `json:"issued_due_short_balance"`
	ReceivedDueTodayUndeposited []Cheque                     `json:"received_due_today_undeposited"`
	DeliveredUnregisteredSayad  []Cheque                     `json:"delivered_unregistered_sayad"`
	GuaranteesIncluded          bool                         `json:"guarantees_included"`
	GuaranteesOmittedReason     *string                      `json:"guarantees_omitted_reason,omitempty"`
	OverdueGuarantees           *[]Guarantee                 `json:"overdue_guarantees,omitempty"`
}

func calendarDayUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func parseCalendarDateString(dateStr string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(dateStr))
	if err != nil {
		return time.Time{}, err
	}
	return calendarDayUTC(parsed), nil
}

func addCalendarDaysString(dateStr string, days int) (string, error) {
	parsed, err := parseCalendarDateString(dateStr)
	if err != nil {
		return "", err
	}
	return parsed.AddDate(0, 0, days).Format("2006-01-02"), nil
}

func isCalendarVisibleStatus(status ChequeStatus) bool {
	switch status {
	case ChequeStatusCancelled, ChequeStatusReturned, ChequeStatusTransferred:
		return false
	default:
		return true
	}
}

func isOpenReceivedStatus(status ChequeStatus) bool {
	switch status {
	case ChequeStatusReceived, ChequeStatusConfirmed, ChequeStatusDeposited:
		return true
	default:
		return false
	}
}

// IsShortBalanceCandidate reports whether ch is an issued delivered payment cheque
// with a linked money account due on or before windowEndTehran.
func IsShortBalanceCandidate(ch Cheque, windowEndTehran string) bool {
	if ch.Purpose != ChequePurposePayment || ch.Direction != ChequeDirectionIssued || ch.Status != ChequeStatusDelivered {
		return false
	}
	if ch.MoneyAccountID == nil || strings.TrimSpace(*ch.MoneyAccountID) == "" {
		return false
	}
	return ch.DueDate != "" && ch.DueDate <= windowEndTehran
}

// IsReceivedDueTodayUndeposited reports whether ch is a received payment cheque
// due on todayTehran that has not yet been deposited (status received or confirmed).
func IsReceivedDueTodayUndeposited(ch Cheque, todayTehran string) bool {
	if ch.Purpose != ChequePurposePayment || ch.Direction != ChequeDirectionReceived {
		return false
	}
	if ch.Status != ChequeStatusReceived && ch.Status != ChequeStatusConfirmed {
		return false
	}
	return ch.DueDate == todayTehran
}

// IsDeliveredUnregisteredSayad reports whether ch is a delivered issued payment
// cheque that has not yet been registered in Sayad.
func IsDeliveredUnregisteredSayad(ch Cheque) bool {
	if ch.Purpose != ChequePurposePayment || ch.Direction != ChequeDirectionIssued || ch.Status != ChequeStatusDelivered {
		return false
	}
	return ch.SayadID == nil || strings.TrimSpace(*ch.SayadID) == "" || ch.SayadRegisteredAt == nil
}

// BuildChequeCalendar groups cheques by ISO calendar date across [From, To] inclusive
// and computes the running balance after delivered issued payment cheques for each day.
func BuildChequeCalendar(in ChequeCalendarBuildInput) ChequeCalendar {
	from := calendarDayUTC(in.From)
	to := calendarDayUTC(in.To)
	fromStr := from.Format("2006-01-02")
	toStr := to.Format("2006-01-02")

	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = "IRR"
	}

	var priorDue int64
	for _, ch := range in.PriorDeliveredIssued {
		if ch.Direction != ChequeDirectionIssued || ch.Purpose != ChequePurposePayment || ch.Status != ChequeStatusDelivered {
			continue
		}
		if ch.AmountMinorUnits <= 0 || ch.DueDate == "" || ch.DueDate >= fromStr {
			continue
		}
		priorDue += ch.AmountMinorUnits
	}

	opening := in.CurrentBalanceMinorUnits - priorDue

	issuedByDay := make(map[string][]Cheque)
	receivedByDay := make(map[string][]Cheque)
	for _, ch := range in.Cheques {
		if ch.Purpose != ChequePurposePayment || !isCalendarVisibleStatus(ch.Status) {
			continue
		}
		if ch.DueDate < fromStr || ch.DueDate > toStr {
			continue
		}
		switch ch.Direction {
		case ChequeDirectionIssued:
			issuedByDay[ch.DueDate] = append(issuedByDay[ch.DueDate], ch)
		case ChequeDirectionReceived:
			receivedByDay[ch.DueDate] = append(receivedByDay[ch.DueDate], ch)
		}
	}

	days := make([]ChequeCalendarDay, 0)
	running := opening
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		dateStr := day.Format("2006-01-02")
		issued := issuedByDay[dateStr]
		if issued == nil {
			issued = []Cheque{}
		}
		received := receivedByDay[dateStr]
		if received == nil {
			received = []Cheque{}
		}

		var issuedDue int64
		for _, ch := range issued {
			if ch.Status == ChequeStatusDelivered && strings.EqualFold(ch.Currency, currency) {
				issuedDue += ch.AmountMinorUnits
			}
		}

		var receivedTotal int64
		for _, ch := range received {
			if isOpenReceivedStatus(ch.Status) && strings.EqualFold(ch.Currency, currency) {
				receivedTotal += ch.AmountMinorUnits
			}
		}

		running -= issuedDue
		days = append(days, ChequeCalendarDay{
			Date:                                dateStr,
			Issued:                              issued,
			Received:                            received,
			IssuedDueMinorUnits:                 issuedDue,
			ReceivedTotalMinorUnits:             receivedTotal,
			BalanceAfterIssuedChequesMinorUnits: running,
		})
	}

	return ChequeCalendar{
		From:                     fromStr,
		To:                       toStr,
		Currency:                 currency,
		MoneyAccountID:           in.MoneyAccountID,
		SiteID:                   in.SiteID,
		CurrentBalanceMinorUnits: in.CurrentBalanceMinorUnits,
		PriorDueIssuedMinorUnits: priorDue,
		OpeningBalanceMinorUnits: opening,
		Days:                     days,
	}
}

// BuildShortBalanceReminders groups qualifying delivered issued cheques by money account
// and returns those whose account balance is strictly less than the total due in the window.
func BuildShortBalanceReminders(
	candidates []Cheque,
	balances map[uuid.UUID]int64,
	currencies map[uuid.UUID]string,
	windowEndTehran string,
) []ShortBalanceChequeReminder {
	totalDueByAccount := make(map[uuid.UUID]int64)
	eligible := make([]Cheque, 0, len(candidates))

	for _, ch := range candidates {
		if !IsShortBalanceCandidate(ch, windowEndTehran) {
			continue
		}
		accID, err := uuid.Parse(*ch.MoneyAccountID)
		if err != nil {
			continue
		}
		accCurrency := currencies[accID]
		if accCurrency != "" && !strings.EqualFold(ch.Currency, accCurrency) {
			continue
		}
		totalDueByAccount[accID] += ch.AmountMinorUnits
		eligible = append(eligible, ch)
	}

	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].DueDate != eligible[j].DueDate {
			return eligible[i].DueDate < eligible[j].DueDate
		}
		if !eligible[i].CreatedAt.Equal(eligible[j].CreatedAt) {
			return eligible[i].CreatedAt.Before(eligible[j].CreatedAt)
		}
		return eligible[i].ID < eligible[j].ID
	})

	out := make([]ShortBalanceChequeReminder, 0)
	for _, ch := range eligible {
		accID, _ := uuid.Parse(*ch.MoneyAccountID)
		bal := balances[accID]
		totalDue := totalDueByAccount[accID]
		if bal >= totalDue {
			continue
		}
		out = append(out, ShortBalanceChequeReminder{
			Cheque:                    ch,
			AccountBalanceMinorUnits:  bal,
			AccountTotalDueMinorUnits: totalDue,
			ShortfallMinorUnits:       totalDue - bal,
		})
	}
	return out
}
