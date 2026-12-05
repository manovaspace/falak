package ledger

import (
	"testing"
	"time"
)

// The expected months come from the Intl Persian calendar in the Asia/Tehran
// zone (bun), not from memory.
func TestJalaliMonthOf(t *testing.T) {
	cases := []struct {
		name string
		at   string
		want JalaliMonth
	}{
		{"last day of Esfand 1399", "2021-03-20T12:00:00Z", JalaliMonth{1399, 12}},
		{"Nowruz 1400", "2021-03-21T12:00:00Z", JalaliMonth{1400, 1}},
		{"Esfand 30 in leap year 1403", "2025-03-20T12:00:00Z", JalaliMonth{1403, 12}},
		{"Nowruz 1404", "2025-03-21T12:00:00Z", JalaliMonth{1404, 1}},
		{"Esfand 29 in year 1404", "2026-03-20T12:00:00Z", JalaliMonth{1404, 12}},
		{"Nowruz 1405", "2026-03-21T12:00:00Z", JalaliMonth{1405, 1}},
		{"Tehran midnight passed, UTC still the 20th", "2026-03-20T20:45:00Z", JalaliMonth{1405, 1}},
		{"Tehran 23:45 on the 20th, UTC not yet the 21st", "2026-03-20T20:15:00Z", JalaliMonth{1404, 12}},
		{"Tehran 23:30 on Dec 5", "2026-12-05T20:00:00Z", JalaliMonth{1405, 9}},
		{"Tehran 00:00 on Dec 6 is the next Tehran day", "2026-12-05T20:30:00Z", JalaliMonth{1405, 9}},
		{"Mehr 1405 starts Sep 23 Tehran", "2026-09-22T21:00:00Z", JalaliMonth{1405, 7}},
		{"Shahrivar 1405 starts Aug 23", "2026-08-23T12:00:00Z", JalaliMonth{1405, 6}},
		{"Bahman 1404 (Feb 18)", "2026-02-18T12:00:00Z", JalaliMonth{1404, 11}},
		{"Dey 1405 (Dec 31)", "2026-12-31T12:00:00Z", JalaliMonth{1405, 10}},
		{"Tir 1404 (June 21)", "2025-06-21T12:00:00Z", JalaliMonth{1404, 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, tc.at)
			if err != nil {
				t.Fatal(err)
			}
			if got := JalaliMonthOf(at); got != tc.want {
				t.Fatalf("JalaliMonthOf(%s) = %+v, want %+v", tc.at, got, tc.want)
			}
		})
	}
}

func TestGregorianToJalaliDayBoundaries(t *testing.T) {
	cases := []struct {
		gy, gm, gd int
		jy, jm, jd int
	}{
		{2021, 3, 21, 1400, 1, 1},
		{2025, 3, 20, 1403, 12, 30},
		{2026, 3, 20, 1404, 12, 29},
		{2026, 3, 21, 1405, 1, 1},
		{2026, 12, 5, 1405, 9, 14},
		{2026, 12, 6, 1405, 9, 15},
		{2026, 12, 31, 1405, 10, 10},
	}
	for _, tc := range cases {
		jy, jm, jd := gregorianToJalali(tc.gy, tc.gm, tc.gd)
		if jy != tc.jy || jm != tc.jm || jd != tc.jd {
			t.Fatalf("gregorianToJalali(%d-%02d-%02d) = %d/%02d/%02d, want %d/%02d/%02d",
				tc.gy, tc.gm, tc.gd, jy, jm, jd, tc.jy, tc.jm, tc.jd)
		}
	}
}
