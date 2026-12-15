package jalali

import (
	"errors"
	"testing"
	"time"
)

// Expected months and dates come from the Intl Persian calendar in the Asia/Tehran zone
// (node), not from memory.
func TestMonthOfTehranDay(t *testing.T) {
	cases := []struct {
		name string
		at   string
		want string
	}{
		{"last day of Esfand 1403 (leap)", "2025-03-20T12:00:00Z", "1403-12"},
		{"Farvardin 1 1405", "2026-03-21T12:00:00Z", "1405-01"},
		{"last day of Esfand 1404 (non-leap, 29 days)", "2026-03-20T12:00:00Z", "1404-12"},
		{"Tehran 00:15 on Farvardin 1, UTC still Mar 20", "2026-03-20T20:45:00Z", "1405-01"},
		{"Tehran 23:45 on Esfand 29, UTC not yet Mar 21", "2026-03-20T20:15:00Z", "1404-12"},
		{"Khordad 31 1405", "2026-06-21T12:00:00Z", "1405-03"},
		{"Tir 1 1405", "2026-06-22T12:00:00Z", "1405-04"},
		{"Azar 9 1405 (Nov 30)", "2026-11-30T12:00:00Z", "1405-09"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, tc.at)
			if err != nil {
				t.Fatal(err)
			}
			if got := MonthOf(at).Key(); got != tc.want {
				t.Fatalf("MonthOf(%s).Key() = %s, want %s", tc.at, got, tc.want)
			}
		})
	}
}

func TestGregorianToJalaliBoundaries(t *testing.T) {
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
		jy, jm, jd := GregorianToJalali(tc.gy, tc.gm, tc.gd)
		if jy != tc.jy || jm != tc.jm || jd != tc.jd {
			t.Fatalf("GregorianToJalali(%d-%02d-%02d) = %d/%02d/%02d, want %d/%02d/%02d",
				tc.gy, tc.gm, tc.gd, jy, jm, jd, tc.jy, tc.jm, tc.jd)
		}
	}
}

func TestMonthStartAndEnd(t *testing.T) {
	day := func(s string) time.Time {
		t.Helper()
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	cases := []struct {
		key       string
		start, to string
	}{
		// Esfand 1403 has 30 days (leap year): it ends the day before Farvardin 1 1404.
		{"1403-12", "2025-02-19", "2025-03-21"},
		// Esfand 1404 has 29 days (non-leap): last day is Mar 20 2026.
		{"1404-12", "2026-02-20", "2026-03-21"},
		{"1405-01", "2026-03-21", "2026-04-21"},
		{"1405-03", "2026-05-22", "2026-06-22"},
		{"1405-07", "2026-09-23", "2026-10-23"},
		{"1405-12", "2027-02-20", "2027-03-21"},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			m, ok := ParseKey(tc.key)
			if !ok {
				t.Fatalf("ParseKey(%q) refused a valid key", tc.key)
			}
			if got := m.Start(); !got.Equal(day(tc.start)) {
				t.Fatalf("Start() = %s, want %s", got.Format("2006-01-02"), tc.start)
			}
			if got := m.EndExclusive(); !got.Equal(day(tc.to)) {
				t.Fatalf("EndExclusive() = %s, want %s", got.Format("2006-01-02"), tc.to)
			}
		})
	}
}

func TestJalaliToGregorianRoundTrip(t *testing.T) {
	start := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 365*8; i++ {
		g := start.AddDate(0, 0, i)
		jy, jm, jd := GregorianToJalali(g.Year(), int(g.Month()), g.Day())
		back, err := JalaliToGregorian(jy, jm, jd)
		if err != nil {
			t.Fatalf("JalaliToGregorian(%d/%02d/%02d): %v", jy, jm, jd, err)
		}
		if !back.Equal(g) {
			t.Fatalf("round trip of %s gave %s", g.Format("2006-01-02"), back.Format("2006-01-02"))
		}
	}
}

func TestJalaliToGregorianRefusesInvalidDates(t *testing.T) {
	for _, tc := range []struct{ jy, jm, jd int }{
		{1405, 13, 1},
		{1405, 0, 1},
		{1404, 12, 30}, // Esfand 1404 has 29 days
		{1403, 12, 31}, // never a day
		{1404, 7, 31},  // Mehr has 30 days
		{1405, 1, 32},
	} {
		if _, err := JalaliToGregorian(tc.jy, tc.jm, tc.jd); !errors.Is(err, ErrInvalidDate) {
			t.Fatalf("JalaliToGregorian(%d/%02d/%02d) err = %v, want ErrInvalidDate", tc.jy, tc.jm, tc.jd, err)
		}
	}
	if _, err := JalaliToGregorian(1403, 12, 30); err != nil {
		t.Fatalf("Esfand 30 1403 (leap) refused: %v", err)
	}
}

func TestParseKey(t *testing.T) {
	for _, ok := range []string{"1405-01", "1405-12", "1300-09"} {
		if _, valid := ParseKey(ok); !valid {
			t.Fatalf("ParseKey(%q) refused", ok)
		}
	}
	for _, bad := range []string{"1405-13", "1405-00", "140501", "1405-1", "1405-01-01", " 1405-01", "", "2026-1x"} {
		if _, valid := ParseKey(bad); valid {
			t.Fatalf("ParseKey(%q) accepted", bad)
		}
	}
}

func TestFoldDigitsParseDateKeyAndWeekBounds(t *testing.T) {
	if got := FoldDigits("۱۴۰۵/۰۹/۲۴-٠١٢"); got != "1405/09/24-012" {
		t.Fatalf("FoldDigits = %q", got)
	}
	d, err := ParseDateKey("۱۴۰۵/۰۹/۲۴")
	if err != nil || d.Key() != "1405-09-24" {
		t.Fatalf("ParseDateKey = %+v, err=%v", d, err)
	}
	g, err := d.Gregorian()
	if err != nil || g.Format("2006-01-02") != "2026-12-15" {
		t.Fatalf("Gregorian(1405-09-24) = %v, err=%v", g, err)
	}
	if _, err := ParseDateKey("1404-12-30"); err == nil {
		t.Fatal("expected error for non-leap 1404-12-30")
	}

	// Tuesday 2026-12-15 in Tehran -> Saturday 2026-12-12 to Friday 2026-12-18.
	at := time.Date(2026, 12, 15, 0, 30, 0, 0, Tehran)
	from, to := WeekBounds(at)
	if from.Format("2006-01-02") != "2026-12-12" || to.Format("2006-01-02") != "2026-12-18" {
		t.Fatalf("WeekBounds = %s..%s, want 2026-12-12..2026-12-18", from.Format("2006-01-02"), to.Format("2006-01-02"))
	}
	if got := FormatDateFA(at); got != "۲۴ آذر ۱۴۰۵" {
		t.Fatalf("FormatDateFA = %q, want ۲۴ آذر ۱۴۰۵", got)
	}
}
