package people

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

// This file computes work-log pay for hourly and daily engagements (design 10.3,
// manovaspace/falak#545). It is pure: the caller reads the engagements and the logs,
// and this function returns what each engagement earned in one period.
//
// Rounding: each log is priced on its own and rounded half up to a whole Rial minor
// unit, so every line on a payslip is a whole amount that can be checked by hand.
// Hourly: amount = rate per hour * minutes / 60. Daily: amount = rate per shift * shifts.

// Engagement types that are paid from work logs.
const (
	WorkEngagementHourly = "hourly"
	WorkEngagementDaily  = "daily"
)

// maxWorkRateMinor bounds one rate so every product below fits int64 with room.
const maxWorkRateMinor = 1e15

var (
	// ErrWorkLogEngagementUnknown means a log names an engagement that was not passed in.
	ErrWorkLogEngagementUnknown = errors.New("work log names an unknown engagement")
	// ErrWorkLogEngagementType means the engagement is neither hourly nor daily.
	ErrWorkLogEngagementType = errors.New("engagement type is not paid from work logs")
	// ErrWorkLogRateMissing means the engagement has no rate to pay the log at.
	ErrWorkLogRateMissing = errors.New("engagement has no rate")
	// ErrWorkLogRateInvalid means the rate is negative or out of range.
	ErrWorkLogRateInvalid = errors.New("engagement rate is negative or out of range")
	// ErrWorkLogQuantity means the log records minutes on a daily engagement, shifts on
	// an hourly one, both, or neither.
	ErrWorkLogQuantity = errors.New("work log must record minutes for hourly and shifts for daily engagements")
	// ErrWorkLogOutsideEngagement means the log date is outside the engagement's dates.
	ErrWorkLogOutsideEngagement = errors.New("work log date is outside its engagement")
	// ErrWorkLogDuplicate means two logs record the same engagement on the same day.
	ErrWorkLogDuplicate = errors.New("two work logs record the same engagement on the same day")
)

// WorkLogEngagement is the pay terms of one engagement. StartsOn and EndsOn are dates;
// nil means open-ended. Rates is the rate history: a day is paid at the latest rate whose
// EffectiveFrom is on or before it, so a rate change mid-period is a second entry there.
type WorkLogEngagement struct {
	ID       uuid.UUID
	PartyID  uuid.UUID
	SiteID   uuid.UUID
	Type     string
	StartsOn *time.Time
	EndsOn   *time.Time
	Rates    []WorkRate
}

// WorkRate is one rate from a date, in Rial minor units per hour (hourly) or per shift (daily).
type WorkRate struct {
	EffectiveFrom time.Time
	RateMinor     int64
}

// WorkDay is one recorded day of work under an engagement. Exactly one of Minutes
// (hourly) and Shifts (daily) is set.
type WorkDay struct {
	EngagementID uuid.UUID
	Date         time.Time
	Minutes      int64
	Shifts       int64
}

// WorkLogPay is the amount of one log.
type WorkLogPay struct {
	Date        string
	Minutes     int64
	Shifts      int64
	AmountMinor int64
}

// EngagementPay is what one engagement earned in the period, with its logs in date order.
type EngagementPay struct {
	EngagementID uuid.UUID
	PartyID      uuid.UUID
	SiteID       uuid.UUID
	Type         string
	Minutes      int64
	Shifts       int64
	AmountMinor  int64
	Lines        []WorkLogPay
}

// CalculateWorkPay prices the logs that fall in period (YYYY-MM) at the rate of their
// engagement. A log at another period is not part of this period and is skipped. A log
// that breaks a rule above returns its error, so a bad record never pays silently. The
// result is sorted by party, site, engagement id; engagements with no log in the period
// are left out.
func CalculateWorkPay(period string, engagements []WorkLogEngagement, logs []WorkDay) ([]EngagementPay, error) {
	if !ValidPeriod(period) {
		return nil, ErrPayslipPeriod
	}
	byID := make(map[uuid.UUID]WorkLogEngagement, len(engagements))
	for _, engagement := range engagements {
		byID[engagement.ID] = engagement
	}
	type dayKey struct {
		engagement uuid.UUID
		date       string
	}
	seen := make(map[dayKey]bool)
	results := make(map[uuid.UUID]*EngagementPay)
	for _, log := range logs {
		date := civilDay(log.Date)
		if jalali.MonthOf(log.Date).Key() != period {
			continue
		}
		engagement, ok := byID[log.EngagementID]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrWorkLogEngagementUnknown, log.EngagementID)
		}
		amount, err := workLogAmount(engagement, log)
		if err != nil {
			return nil, fmt.Errorf("engagement %s on %s: %w", engagement.ID, date, err)
		}
		key := dayKey{engagement: log.EngagementID, date: date}
		if seen[key] {
			return nil, fmt.Errorf("%w: engagement %s on %s", ErrWorkLogDuplicate, engagement.ID, date)
		}
		seen[key] = true
		pay := results[engagement.ID]
		if pay == nil {
			pay = &EngagementPay{
				EngagementID: engagement.ID,
				PartyID:      engagement.PartyID,
				SiteID:       engagement.SiteID,
				Type:         engagement.Type,
			}
			results[engagement.ID] = pay
		}
		pay.Minutes += log.Minutes
		pay.Shifts += log.Shifts
		pay.AmountMinor += amount
		pay.Lines = append(pay.Lines, WorkLogPay{Date: date, Minutes: log.Minutes, Shifts: log.Shifts, AmountMinor: amount})
	}
	out := make([]EngagementPay, 0, len(results))
	for _, pay := range results {
		sort.Slice(pay.Lines, func(i, j int) bool { return pay.Lines[i].Date < pay.Lines[j].Date })
		out = append(out, *pay)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PartyID != out[j].PartyID {
			return out[i].PartyID.String() < out[j].PartyID.String()
		}
		if out[i].SiteID != out[j].SiteID {
			return out[i].SiteID.String() < out[j].SiteID.String()
		}
		return out[i].EngagementID.String() < out[j].EngagementID.String()
	})
	return out, nil
}

// rateOn returns the rate in effect on day (YYYY-MM-DD): the one with the latest
// EffectiveFrom on or before it. It reports false when no rate is in effect yet.
func rateOn(rates []WorkRate, day string) (int64, bool) {
	rate, ok := rateEntryOn(rates, day)
	return rate.RateMinor, ok
}

// rateEntryOn returns the rate row in effect on day (YYYY-MM-DD), with its date.
func rateEntryOn(rates []WorkRate, day string) (WorkRate, bool) {
	var best *WorkRate
	for i := range rates {
		from := civilDay(rates[i].EffectiveFrom)
		if from > day {
			continue
		}
		if best == nil || from > civilDay(best.EffectiveFrom) {
			best = &rates[i]
		}
	}
	if best == nil {
		return WorkRate{}, false
	}
	return *best, true
}

// civilDay is the Tehran civil day of t, as YYYY-MM-DD: the work day the Jalali period is
// read from. Dates compare as strings.
func civilDay(t time.Time) string { return t.In(jalali.Tehran).Format("2006-01-02") }

// workLogAmount prices one log in Rial minor units, rounded half up.
func workLogAmount(engagement WorkLogEngagement, log WorkDay) (int64, error) {
	if engagement.Type != WorkEngagementHourly && engagement.Type != WorkEngagementDaily {
		return 0, ErrWorkLogEngagementType
	}
	day := civilDay(log.Date)
	rate, ok := rateOn(engagement.Rates, day)
	if !ok {
		return 0, ErrWorkLogRateMissing
	}
	if rate < 0 || rate > maxWorkRateMinor {
		return 0, ErrWorkLogRateInvalid
	}
	if engagement.StartsOn != nil && day < civilDay(*engagement.StartsOn) {
		return 0, ErrWorkLogOutsideEngagement
	}
	if engagement.EndsOn != nil && day > civilDay(*engagement.EndsOn) {
		return 0, ErrWorkLogOutsideEngagement
	}
	switch engagement.Type {
	case WorkEngagementHourly:
		if log.Minutes < 1 || log.Minutes > 1440 || log.Shifts != 0 {
			return 0, ErrWorkLogQuantity
		}
		// rate * minutes / 60, rounded half up: floor((2x + 60) / 120) with x = rate * minutes.
		x := rate * log.Minutes
		return (2*x + 60) / 120, nil
	default:
		if log.Shifts < 1 || log.Shifts > 10 || log.Minutes != 0 {
			return 0, ErrWorkLogQuantity
		}
		return rate * log.Shifts, nil
	}
}
