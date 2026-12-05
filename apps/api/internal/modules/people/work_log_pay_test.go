package people

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// civil parses a YYYY-MM-DD test date.
func civil(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		panic(err)
	}
	return parsed
}

// Fixed ids so a failing case prints the same ids every run.
var (
	workParty   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	workSiteA   = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	workSiteB   = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	workEngHour = uuid.MustParse("00000000-0000-0000-0000-000000000101")
	workEngDay  = uuid.MustParse("00000000-0000-0000-0000-000000000102")
)

// flatRate is one rate in effect from the start of 2026.
func flatRate(minor int64) []WorkRate {
	return []WorkRate{{EffectiveFrom: civil("2026-01-01"), RateMinor: minor}}
}

func hourlyEngagement(id, site uuid.UUID, minor int64) WorkLogEngagement {
	return WorkLogEngagement{ID: id, PartyID: workParty, SiteID: site, Type: WorkEngagementHourly, Rates: flatRate(minor)}
}

func hourLog(engagement uuid.UUID, date string, minutes int64) WorkDay {
	return WorkDay{EngagementID: engagement, Date: civil(date), Minutes: minutes}
}

func TestCalculateWorkPay(t *testing.T) {
	t.Run("hourly rounding is half up to a whole Rial", func(t *testing.T) {
		cases := []struct {
			name    string
			rate    int64
			minutes int64
			want    int64
		}{
			{"exact half hour", 1000, 30, 500},
			{"half Rial rounds up", 1001, 30, 501},
			{"one Rial at half hour rounds up", 1, 30, 1},
			{"below half rounds down", 1, 29, 0},
			{"one third rounds down", 1000, 20, 333},
			{"two thirds rounds up", 1000, 40, 667},
			{"full day", 1000, 1440, 24000},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				engagements := []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, tc.rate)}
				logs := []WorkDay{hourLog(workEngHour, "2026-06-03", tc.minutes)}
				got, err := CalculateWorkPay("1405-03", engagements, logs)
				if err != nil {
					t.Fatalf("CalculateWorkPay() error = %v", err)
				}
				if len(got) != 1 || got[0].AmountMinor != tc.want {
					t.Fatalf("amount = %+v, want %d", got, tc.want)
				}
			})
		}
	})

	t.Run("daily pays rate per shift", func(t *testing.T) {
		engagements := []WorkLogEngagement{{ID: workEngDay, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementDaily, Rates: flatRate(5000)}}
		logs := []WorkDay{
			{EngagementID: workEngDay, Date: civil("2026-06-01"), Shifts: 1},
			{EngagementID: workEngDay, Date: civil("2026-06-02"), Shifts: 3},
		}
		got, err := CalculateWorkPay("1405-03", engagements, logs)
		if err != nil {
			t.Fatalf("CalculateWorkPay() error = %v", err)
		}
		if len(got) != 1 || got[0].AmountMinor != 20000 || got[0].Shifts != 4 || got[0].Minutes != 0 {
			t.Fatalf("got %+v, want one engagement with 4 shifts and 20000", got)
		}
		if len(got[0].Lines) != 2 || got[0].Lines[0].Date != "2026-06-01" || got[0].Lines[1].AmountMinor != 15000 {
			t.Fatalf("lines = %+v, want two lines in date order", got[0].Lines)
		}
	})

	t.Run("several sites are separate and sorted by site", func(t *testing.T) {
		engagements := []WorkLogEngagement{
			hourlyEngagement(workEngHour, workSiteB, 1000),
			{ID: workEngDay, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementDaily, Rates: flatRate(5000)},
		}
		logs := []WorkDay{
			hourLog(workEngHour, "2026-06-04", 60),
			{EngagementID: workEngDay, Date: civil("2026-06-04"), Shifts: 1},
		}
		got, err := CalculateWorkPay("1405-03", engagements, logs)
		if err != nil {
			t.Fatalf("CalculateWorkPay() error = %v", err)
		}
		want := []struct {
			site   uuid.UUID
			amount int64
		}{{workSiteA, 5000}, {workSiteB, 1000}}
		if len(got) != len(want) {
			t.Fatalf("got %d engagements, want %d", len(got), len(want))
		}
		for i := range want {
			if got[i].SiteID != want[i].site || got[i].AmountMinor != want[i].amount {
				t.Fatalf("entry %d = site %s amount %d, want site %s amount %d", i, got[i].SiteID, got[i].AmountMinor, want[i].site, want[i].amount)
			}
		}
	})

	t.Run("rate change mid-period pays each day at the rate in effect", func(t *testing.T) {
		engagements := []WorkLogEngagement{{
			ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementHourly,
			// Listed out of order on purpose: the latest effective rate on or before the day wins.
			Rates: []WorkRate{
				{EffectiveFrom: civil("2026-06-15"), RateMinor: 1200},
				{EffectiveFrom: civil("2026-06-01"), RateMinor: 1000},
			},
		}}
		logs := []WorkDay{
			hourLog(workEngHour, "2026-06-14", 60),
			hourLog(workEngHour, "2026-06-15", 60),
		}
		got, err := CalculateWorkPay("1405-03", engagements, logs)
		if err != nil {
			t.Fatalf("CalculateWorkPay() error = %v", err)
		}
		if len(got) != 1 || got[0].AmountMinor != 2200 || got[0].Lines[0].AmountMinor != 1000 || got[0].Lines[1].AmountMinor != 1200 {
			t.Fatalf("got %+v, want lines 1000 and 1200 totalling 2200", got)
		}
	})

	t.Run("logs outside the period are skipped", func(t *testing.T) {
		engagements := []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)}
		logs := []WorkDay{
			hourLog(workEngHour, "2026-05-21", 60),
			hourLog(workEngHour, "2026-07-01", 60),
			hourLog(workEngHour, "2026-06-21", 60),
		}
		got, err := CalculateWorkPay("1405-03", engagements, logs)
		if err != nil {
			t.Fatalf("CalculateWorkPay() error = %v", err)
		}
		if len(got) != 1 || got[0].AmountMinor != 1000 || len(got[0].Lines) != 1 {
			t.Fatalf("got %+v, want only the 2026-06-21 log", got)
		}
	})

	t.Run("no logs gives no engagements", func(t *testing.T) {
		got, err := CalculateWorkPay("1405-03", []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)}, nil)
		if err != nil || len(got) != 0 {
			t.Fatalf("got %+v, %v; want none", got, err)
		}
	})

	t.Run("invalid period is refused", func(t *testing.T) {
		if _, err := CalculateWorkPay("2026-6", nil, nil); !errors.Is(err, ErrPayslipPeriod) {
			t.Fatalf("error = %v, want ErrPayslipPeriod", err)
		}
	})

	errorCases := []struct {
		name        string
		engagements []WorkLogEngagement
		logs        []WorkDay
		want        error
	}{
		{
			name:        "unknown engagement",
			engagements: nil,
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 60)},
			want:        ErrWorkLogEngagementUnknown,
		},
		{
			name:        "engagement type not paid from logs",
			engagements: []WorkLogEngagement{{ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: "full_time", Rates: flatRate(1000)}},
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 60)},
			want:        ErrWorkLogEngagementType,
		},
		{
			name:        "no rate",
			engagements: []WorkLogEngagement{{ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementHourly}},
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 60)},
			want:        ErrWorkLogRateMissing,
		},
		{
			name: "day before the first rate",
			engagements: []WorkLogEngagement{{ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementHourly,
				Rates: []WorkRate{{EffectiveFrom: civil("2026-06-10"), RateMinor: 1000}}}},
			logs: []WorkDay{hourLog(workEngHour, "2026-06-03", 60)},
			want: ErrWorkLogRateMissing,
		},
		{
			name:        "negative rate",
			engagements: []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, -1)},
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 60)},
			want:        ErrWorkLogRateInvalid,
		},
		{
			name:        "minutes on a daily engagement",
			engagements: []WorkLogEngagement{{ID: workEngDay, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementDaily, Rates: flatRate(5000)}},
			logs:        []WorkDay{{EngagementID: workEngDay, Date: civil("2026-06-03"), Minutes: 60}},
			want:        ErrWorkLogQuantity,
		},
		{
			name:        "shifts on an hourly engagement",
			engagements: []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)},
			logs:        []WorkDay{{EngagementID: workEngHour, Date: civil("2026-06-03"), Shifts: 1}},
			want:        ErrWorkLogQuantity,
		},
		{
			name:        "more than a day of minutes",
			engagements: []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)},
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 1441)},
			want:        ErrWorkLogQuantity,
		},
		{
			name: "log before the engagement starts",
			engagements: []WorkLogEngagement{{ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementHourly,
				StartsOn: ptrDay("2026-06-05"), Rates: flatRate(1000)}},
			logs: []WorkDay{hourLog(workEngHour, "2026-06-04", 60)},
			want: ErrWorkLogOutsideEngagement,
		},
		{
			name: "log after the engagement ends",
			engagements: []WorkLogEngagement{{ID: workEngHour, PartyID: workParty, SiteID: workSiteA, Type: WorkEngagementHourly,
				EndsOn: ptrDay("2026-06-05"), Rates: flatRate(1000)}},
			logs: []WorkDay{hourLog(workEngHour, "2026-06-06", 60)},
			want: ErrWorkLogOutsideEngagement,
		},
		{
			name:        "two logs on the same day",
			engagements: []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)},
			logs:        []WorkDay{hourLog(workEngHour, "2026-06-03", 60), hourLog(workEngHour, "2026-06-03", 30)},
			want:        ErrWorkLogDuplicate,
		},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := CalculateWorkPay("1405-03", tc.engagements, tc.logs)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func ptrDay(value string) *time.Time {
	parsed := civil(value)
	return &parsed
}

// A work day belongs to the Jalali month of its Tehran date. 1 Farvardin 1405 is
// 2026-03-21 and the last day of Esfand 1404 (a non-leap year: 29 days) is 2026-03-20.
func TestWorkDayBelongsToJalaliMonth(t *testing.T) {
	cases := []struct {
		name   string
		date   string
		period string
		inside bool
	}{
		{"1 Farvardin 1405 is in 1405-01", "2026-03-21", "1405-01", true},
		{"1 Farvardin 1405 is not in 1404-12", "2026-03-21", "1404-12", false},
		{"29 Esfand 1404 is in 1404-12", "2026-03-20", "1404-12", true},
		{"29 Esfand 1404 is not in 1405-01", "2026-03-20", "1405-01", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engagements := []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)}
			got, err := CalculateWorkPay(tc.period, engagements, []WorkDay{hourLog(workEngHour, tc.date, 60)})
			if err != nil {
				t.Fatalf("CalculateWorkPay() error = %v", err)
			}
			if inside := len(got) == 1; inside != tc.inside {
				t.Fatalf("log %s in %s: got %+v, want inside = %v", tc.date, tc.period, got, tc.inside)
			}
		})
	}

	// 00:00 Tehran on 1 Farvardin 1405 is 20:30 UTC on Mar 20: the day is still Farvardin.
	tehranMidnight := time.Date(2026, time.March, 20, 20, 30, 0, 0, time.UTC)
	engagements := []WorkLogEngagement{hourlyEngagement(workEngHour, workSiteA, 1000)}
	got, err := CalculateWorkPay("1405-01", engagements, []WorkDay{{EngagementID: workEngHour, Date: tehranMidnight, Minutes: 60}})
	if err != nil {
		t.Fatalf("CalculateWorkPay() error = %v", err)
	}
	if len(got) != 1 || len(got[0].Lines) != 1 || got[0].Lines[0].Date != "2026-03-21" {
		t.Fatalf("Tehran midnight log = %+v, want one line dated 2026-03-21 in 1405-01", got)
	}
}
