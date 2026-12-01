package businessday_test

import (
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
)

func TestBusinessDate(t *testing.T) {
	tehran := businessday.TehranLocation()
	// 2026-11-23 is Monday; 2026-11-24 is Tuesday.
	monday := businessday.NewDate(2026, time.November, 23)
	tuesday := businessday.NewDate(2026, time.November, 24)

	tests := []struct {
		name       string
		occurredAt time.Time
		cutoff     time.Duration
		want       businessday.Date
	}{
		{
			name:       "01:30 Tuesday Tehran with 04:00 cutoff -> Monday",
			occurredAt: time.Date(2026, time.November, 24, 1, 30, 0, 0, tehran),
			cutoff:     4 * time.Hour,
			want:       monday,
		},
		{
			name:       "04:00 exactly Tuesday Tehran with 04:00 cutoff -> Tuesday",
			occurredAt: time.Date(2026, time.November, 24, 4, 0, 0, 0, tehran),
			cutoff:     4 * time.Hour,
			want:       tuesday,
		},
		{
			name:       "03:59 Tuesday Tehran with 04:00 cutoff -> Monday",
			occurredAt: time.Date(2026, time.November, 24, 3, 59, 0, 0, tehran),
			cutoff:     4 * time.Hour,
			want:       monday,
		},
		{
			name:       "03:59:59.999999 Tuesday Tehran with 04:00 cutoff -> Monday",
			occurredAt: time.Date(2026, time.November, 24, 3, 59, 59, 999999000, tehran),
			cutoff:     4 * time.Hour,
			want:       monday,
		},
		{
			name:       "00:00 cutoff -> 00:00 Tuesday Tehran is Tuesday",
			occurredAt: time.Date(2026, time.November, 24, 0, 0, 0, 0, tehran),
			cutoff:     0,
			want:       tuesday,
		},
		{
			name:       "00:00 cutoff -> 23:59 Monday Tehran is Monday",
			occurredAt: time.Date(2026, time.November, 23, 23, 59, 0, 0, tehran),
			cutoff:     0,
			want:       monday,
		},
		{
			name:       "per-site override 02:00 -> 01:59 Tuesday is Monday",
			occurredAt: time.Date(2026, time.November, 24, 1, 59, 0, 0, tehran),
			cutoff:     2 * time.Hour,
			want:       monday,
		},
		{
			name:       "per-site override 02:00 -> 02:00 Tuesday is Tuesday",
			occurredAt: time.Date(2026, time.November, 24, 2, 0, 0, 0, tehran),
			cutoff:     2 * time.Hour,
			want:       tuesday,
		},
		{
			name:       "per-site override 06:00 -> 05:30 Tuesday is Monday",
			occurredAt: time.Date(2026, time.November, 24, 5, 30, 0, 0, tehran),
			cutoff:     6 * time.Hour,
			want:       monday,
		},
		{
			name:       "per-site override 06:00 -> 06:00 Tuesday is Tuesday",
			occurredAt: time.Date(2026, time.November, 24, 6, 0, 0, 0, tehran),
			cutoff:     6 * time.Hour,
			want:       tuesday,
		},
		{
			name:       "UTC timestamp converts to Tehran (+03:30) before cutoff: 2026-11-23 22:00 UTC is 01:30 Tuesday Tehran -> Monday",
			occurredAt: time.Date(2026, time.November, 23, 22, 0, 0, 0, time.UTC),
			cutoff:     4 * time.Hour,
			want:       monday,
		},
		{
			name:       "UTC timestamp converts to Tehran (+03:30) before cutoff: 2026-11-24 00:30 UTC is 04:00 Tuesday Tehran -> Tuesday",
			occurredAt: time.Date(2026, time.November, 24, 0, 30, 0, 0, time.UTC),
			cutoff:     4 * time.Hour,
			want:       tuesday,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := businessday.BusinessDate(tc.occurredAt, tc.cutoff)
			if got != tc.want {
				t.Fatalf("BusinessDate(%s, %v) = %s, want %s", tc.occurredAt, tc.cutoff, got, tc.want)
			}
			checked, err := businessday.BusinessDateChecked(tc.occurredAt, tc.cutoff)
			if err != nil {
				t.Fatalf("BusinessDateChecked(%s, %v) unexpected err: %v", tc.occurredAt, tc.cutoff, err)
			}
			if checked != tc.want {
				t.Fatalf("BusinessDateChecked = %s, want %s", checked, tc.want)
			}
		})
	}
}

func TestCutoffValidationAndParsing(t *testing.T) {
	for _, invalid := range []time.Duration{-time.Minute, -time.Nanosecond, 24 * time.Hour, 25 * time.Hour} {
		if err := businessday.ValidateCutoff(invalid); err == nil {
			t.Errorf("ValidateCutoff(%v) = nil, want error", invalid)
		}
		if _, err := businessday.BusinessDateChecked(time.Now(), invalid); err == nil {
			t.Errorf("BusinessDateChecked(..., %v) = nil, want error", invalid)
		}
	}

	for _, valid := range []time.Duration{0, 30 * time.Minute, 4 * time.Hour, 23*time.Hour + 59*time.Minute} {
		if err := businessday.ValidateCutoff(valid); err != nil {
			t.Errorf("ValidateCutoff(%v) = %v, want nil", valid, err)
		}
	}

	parseOK := []struct {
		raw  string
		want time.Duration
	}{
		{"00:00", 0},
		{"04:00", 4 * time.Hour},
		{"04:30", 4*time.Hour + 30*time.Minute},
		{"23:59", 23*time.Hour + 59*time.Minute},
	}
	for _, tc := range parseOK {
		got, err := businessday.ParseCutoff(tc.raw)
		if err != nil {
			t.Fatalf("ParseCutoff(%q) err = %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("ParseCutoff(%q) = %v, want %v", tc.raw, got, tc.want)
		}
		formatted, err := businessday.FormatCutoff(got)
		if err != nil || formatted != tc.raw {
			t.Fatalf("FormatCutoff(%v) = (%q, %v), want (%q, nil)", got, formatted, err, tc.raw)
		}
	}

	for _, bad := range []string{"", "4:00", "24:00", "-01:00", "04:60", "04:00:00", "ab:cd"} {
		if _, err := businessday.ParseCutoff(bad); err == nil {
			t.Errorf("ParseCutoff(%q) = nil, want error", bad)
		}
	}
}

func TestDateHelpersAndRange(t *testing.T) {
	tehran := businessday.TehranLocation()
	d := businessday.NewDate(2026, time.November, 23)
	if d.String() != "2026-11-23" {
		t.Fatalf("Date.String() = %q, want 2026-11-23", d.String())
	}
	parsed, err := businessday.ParseDate("2026-11-23")
	if err != nil || parsed != d {
		t.Fatalf("ParseDate = (%v, %v), want (%v, nil)", parsed, err, d)
	}

	start, end := businessday.BusinessDayRange(d, 4*time.Hour)
	wantStart := time.Date(2026, time.November, 23, 4, 0, 0, 0, tehran)
	wantEnd := time.Date(2026, time.November, 24, 4, 0, 0, 0, tehran)
	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Fatalf("BusinessDayRange = (%s, %s), want (%s, %s)", start, end, wantStart, wantEnd)
	}

	eod := d.EndOfDay(4 * time.Hour)
	if got := businessday.BusinessDate(eod, 4*time.Hour); got != d {
		t.Fatalf("BusinessDate(EndOfDay) = %s, want %s", got, d)
	}
	if got := businessday.BusinessDate(end, 4*time.Hour); got != d.AddDays(1) {
		t.Fatalf("BusinessDate(exclusive end) = %s, want %s", got, d.AddDays(1))
	}
}
