// Package businessday resolves Tehran civil business dates against a
// configurable cut-off hour (Money doc §17, §21; owner answer 25).
package businessday

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	// DefaultCutoff is the organization default business-day cut-off (04:00).
	DefaultCutoff = 4 * time.Hour
	// DefaultCutoffString is the formatted default cut-off ("04:00").
	DefaultCutoffString = "04:00"
)

var (
	// ErrInvalidCutoff reports a cut-off outside [00:00, 24:00) or malformed HH:MM.
	ErrInvalidCutoff = errors.New("business day cutoff must be HH:MM in [00:00, 24:00)")
	// ErrInvalidDate reports a malformed YYYY-MM-DD civil date.
	ErrInvalidDate = errors.New("invalid business date")
)

// TehranLocation returns the Asia/Tehran (+03:30, no DST) time location.
func TehranLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return time.FixedZone("Asia/Tehran", 3*3600+30*60)
	}
	return loc
}

// Date is a calendar civil date (no timezone or time-of-day component).
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// NewDate constructs a Date from year, month, and day.
func NewDate(year int, month time.Month, day int) Date {
	return Date{Year: year, Month: month, Day: day}
}

// ParseDate parses a YYYY-MM-DD civil date string.
func ParseDate(raw string) (Date, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return Date{}, fmt.Errorf("%w: %v", ErrInvalidDate, err)
	}
	return Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}, nil
}

// String formats d as YYYY-MM-DD.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, int(d.Month), d.Day)
}

// IsZero reports whether d is the zero Date.
func (d Date) IsZero() bool {
	return d.Year == 0 && d.Month == 0 && d.Day == 0
}

// Time returns 00:00:00 on d in Asia/Tehran.
func (d Date) Time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, TehranLocation())
}

// AddDays returns the civil date offset by days.
func (d Date) AddDays(days int) Date {
	shifted := d.Time().AddDate(0, 0, days)
	return Date{Year: shifted.Year(), Month: shifted.Month(), Day: shifted.Day()}
}

// EndOfDay returns the latest microsecond-precision instant in Asia/Tehran that
// still belongs to business date d under cutoff.
func (d Date) EndOfDay(cutoff time.Duration) time.Time {
	return d.AddDays(1).Time().Add(cutoff).Add(-time.Microsecond)
}

// BusinessDayRange returns the half-open Tehran time interval [start, end)
// belonging to business date d under cutoff.
func BusinessDayRange(date Date, cutoff time.Duration) (start, end time.Time) {
	start = date.Time().Add(cutoff)
	end = date.AddDays(1).Time().Add(cutoff)
	return start, end
}

// BusinessDayEnd returns the latest microsecond-precision instant belonging to
// business date under cutoff.
func BusinessDayEnd(date Date, cutoff time.Duration) time.Time {
	return date.EndOfDay(cutoff)
}

// ValidateCutoff checks that cutoff is in [0, 24h).
func ValidateCutoff(cutoff time.Duration) error {
	if cutoff < 0 || cutoff >= 24*time.Hour {
		return ErrInvalidCutoff
	}
	return nil
}

// ParseCutoff parses an API cut-off string strictly formatted as "HH:MM" in [00:00, 23:59].
func ParseCutoff(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) != 5 || trimmed[2] != ':' {
		return 0, ErrInvalidCutoff
	}
	hours, err := parseTwoDigits(trimmed[:2])
	if err != nil || hours < 0 || hours > 23 {
		return 0, ErrInvalidCutoff
	}
	minutes, err := parseTwoDigits(trimmed[3:])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, ErrInvalidCutoff
	}
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute, nil
}

// ParsePostgresTime parses a PostgreSQL time string ("HH:MM" or "HH:MM:00").
func ParsePostgresTime(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 8 && trimmed[2] == ':' && trimmed[5] == ':' && trimmed[6:] == "00" {
		return ParseCutoff(trimmed[:5])
	}
	return ParseCutoff(trimmed)
}

// FormatCutoff formats cutoff in [0, 24h) as "HH:MM".
func FormatCutoff(cutoff time.Duration) (string, error) {
	if err := ValidateCutoff(cutoff); err != nil || cutoff%time.Minute != 0 {
		return "", ErrInvalidCutoff
	}
	hours := int(cutoff / time.Hour)
	minutes := int((cutoff % time.Hour) / time.Minute)
	return fmt.Sprintf("%02d:%02d", hours, minutes), nil
}

// FormatPostgresTime formats cutoff as "HH:MM:00" for PostgreSQL time columns.
func FormatPostgresTime(cutoff time.Duration) (string, error) {
	hhmm, err := FormatCutoff(cutoff)
	if err != nil {
		return "", err
	}
	return hhmm + ":00", nil
}

// BusinessDate converts occurredAt to Asia/Tehran, subtracts cutoff, and returns
// the resulting calendar Date. cutoff must be in [0, 24h).
func BusinessDate(occurredAt time.Time, cutoff time.Duration) Date {
	date, err := BusinessDateChecked(occurredAt, cutoff)
	if err != nil {
		panic(err)
	}
	return date
}

// BusinessDateChecked validates cutoff in [0, 24h) and resolves the Tehran
// business date for occurredAt.
func BusinessDateChecked(occurredAt time.Time, cutoff time.Duration) (Date, error) {
	if err := ValidateCutoff(cutoff); err != nil {
		return Date{}, err
	}
	shifted := occurredAt.In(TehranLocation()).Add(-cutoff)
	return Date{
		Year:  shifted.Year(),
		Month: shifted.Month(),
		Day:   shifted.Day(),
	}, nil
}

func parseTwoDigits(s string) (int, error) {
	if len(s) != 2 || s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return 0, ErrInvalidCutoff
	}
	return strconv.Atoi(s)
}
